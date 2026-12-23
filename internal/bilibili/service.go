// Package bilibili 监视用户显式配置的公开 UP 主页，维护本地缓存、轮询调度与关注列表状态。
// 底层 Bilibili Web 接口协议由零依赖通用请求库 pkg/bilibiliclient 封装。
package bilibili

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/webp"

	contract "boku/internal/contract/bilibili"
	"boku/internal/domain"
	"boku/internal/platform/httpc"
	"boku/pkg/bilibiliclient"
)

type Service struct {
	api     *bilibiliclient.Client
	section *Section
	store   StoreSettings
	now     func() time.Time
	// cache 保存每个关注 UP 最近一次动态行、基础名片与头像字节，跨运行保留。
	cache     *Cache
	mu        sync.RWMutex
	items     []domain.FollowedUpdate
	profiles  map[int64]domain.FollowedCreator
	fetchedAt time.Time
	loading   bool
	err       error
	stop      context.CancelFunc
	emit      func(previous, current []domain.FollowedUpdate)
	// covers 保存已抓取的每个 UP 头像字节，coverURLs 记录对应头像 URL，避免重复下载未变更头像。
	covers    map[int64][]byte
	coverURLs map[int64]string
}

func New(client *httpc.Client, section *Section, store StoreSettings) (*Service, error) {
	if client == nil || section == nil {
		return nil, fmt.Errorf("%w: bilibili needs client and settings", domain.ErrInvalidArgument)
	}
	api := bilibiliclient.New(bilibiliclient.Options{
		HTTPClient:  client.StandardClient(),
		APIBaseURL:  contract.APIBaseURL,
		LiveBaseURL: contract.LiveBaseURL,
	})
	return NewWithClient(api, section, store, nil)
}

// NewWithCache 是带磁盘记录的 New。
func NewWithCache(client *httpc.Client, section *Section, store StoreSettings, cache *Cache) (*Service, error) {
	if client == nil || section == nil {
		return nil, fmt.Errorf("%w: bilibili needs client and settings", domain.ErrInvalidArgument)
	}
	api := bilibiliclient.New(bilibiliclient.Options{
		HTTPClient:  client.StandardClient(),
		APIBaseURL:  contract.APIBaseURL,
		LiveBaseURL: contract.LiveBaseURL,
	})
	return NewWithClient(api, section, store, cache)
}

// NewWithClient 允许注入已配置的零依赖 bilibiliclient.Client（便于复用或离线测试）。
func NewWithClient(api *bilibiliclient.Client, section *Section, store StoreSettings, cache *Cache) (*Service, error) {
	if api == nil || section == nil {
		return nil, fmt.Errorf("%w: bilibili needs api client and settings", domain.ErrInvalidArgument)
	}
	service := &Service{
		api:       api,
		section:   section,
		store:     store,
		now:       time.Now,
		cache:     cache,
		profiles:  make(map[int64]domain.FollowedCreator),
		covers:    make(map[int64][]byte),
		coverURLs: make(map[int64]string),
	}
	service.restore()
	return service, nil
}

func (s *Service) restore() {
	settings := s.section.Settings()
	if len(settings.UIDs) == 0 {
		return
	}
	items, profiles, avatars, fetchedAt, ok := s.cache.LoadSnapshot(settings.UIDs)
	if !ok || (len(items) == 0 && len(profiles) == 0) {
		return
	}
	s.mu.Lock()
	s.items = items
	s.fetchedAt = fetchedAt
	for uid, prof := range profiles {
		s.profiles[uid] = prof
	}
	for uid, raw := range avatars {
		s.covers[uid] = raw
		if prof, exists := s.profiles[uid]; exists && prof.AvatarURL != "" {
			s.coverURLs[uid] = prof.AvatarURL
		}
	}
	s.mu.Unlock()
}

func (s *Service) persist(items []domain.FollowedUpdate, at time.Time) error {
	s.mu.RLock()
	profiles := make(map[int64]domain.FollowedCreator, len(s.profiles))
	for uid, prof := range s.profiles {
		profiles[uid] = prof
	}
	avatars := make(map[int64][]byte, len(s.covers))
	for uid, raw := range s.covers {
		avatars[uid] = append([]byte(nil), raw...)
	}
	s.mu.RUnlock()
	return s.cache.SaveSnapshot(items, profiles, avatars, at)
}

func (s *Service) Avatar(uid int64) []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]byte(nil), s.covers[uid]...)
}

func (s *Service) Creator(uid int64) (domain.FollowedCreator, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if prof, ok := s.profiles[uid]; ok && strings.TrimSpace(prof.Name) != "" {
		return prof, true
	}
	for _, item := range s.items {
		if item.CreatorID == uid && strings.TrimSpace(item.CreatorName) != "" {
			return domain.FollowedCreator{
				ID:        item.CreatorID,
				Name:      item.CreatorName,
				AvatarURL: item.AvatarURL,
			}, true
		}
	}
	return domain.FollowedCreator{}, false
}

func (s *Service) Settings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.section.Settings()
}

func (s *Service) SetEmit(emit func(previous, current []domain.FollowedUpdate)) {
	s.mu.Lock()
	s.emit = emit
	s.mu.Unlock()
}

func (s *Service) Enabled() bool       { return s.Settings().Enabled }
func (s *Service) UIDs() []int64       { return append([]int64(nil), s.Settings().UIDs...) }
func (s *Service) RefreshMinutes() int { return s.Settings().RefreshMinutes }
func (s *Service) DynamicCount() int   { return s.Settings().DynamicCount }
func (s *Service) Notifications() (bool, bool) {
	v := s.Settings()
	return v.LiveNotifications, v.DynamicNotifications
}

func (s *Service) Configure(ctx context.Context, enabled bool, ids []int64, minutes, dynamics int, liveNotice, dynamicNotice bool) error {
	return s.ConfigureSettings(ctx, Settings{
		Enabled:              enabled,
		UIDs:                 ids,
		RefreshMinutes:       minutes,
		DynamicCount:         dynamics,
		LiveNotifications:    liveNotice,
		DynamicNotifications: dynamicNotice,
	})
}

func (s *Service) ConfigureSettings(ctx context.Context, settings Settings) error {
	var err error
	if s.store != nil {
		err = s.store.Update(ctx, sectionName, func() error {
			s.mu.Lock()
			s.section.Set(settings)
			s.mu.Unlock()
			return nil
		})
	} else {
		s.mu.Lock()
		s.section.Set(settings)
		s.mu.Unlock()
	}
	if err != nil {
		return err
	}
	s.applyFollowedList(settings.UIDs)
	return nil
}

func (s *Service) applyFollowedList(uids []int64) {
	followed := make(map[int64]bool, len(uids))
	for _, uid := range uids {
		followed[uid] = true
	}
	s.mu.Lock()
	kept := make([]domain.FollowedUpdate, 0, len(s.items))
	for _, item := range s.items {
		if followed[item.CreatorID] {
			kept = append(kept, item)
		}
	}
	s.items = kept
	for uid := range s.profiles {
		if !followed[uid] {
			delete(s.profiles, uid)
		}
	}
	for uid := range s.covers {
		if !followed[uid] {
			delete(s.covers, uid)
			delete(s.coverURLs, uid)
		}
	}
	hasKept := len(kept) > 0 || len(s.profiles) > 0
	fetchedAt := s.fetchedAt
	s.mu.Unlock()
	if err := s.cache.Forget(uids); err != nil {
		slog.Warn("the followed-UP record could not be pruned", "event", "bilibili_cache_unprunable", "error", err)
	}
	if hasKept {
		_ = s.persist(kept, fetchedAt)
	}
}

func (s *Service) View() ([]domain.FollowedUpdate, time.Time, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.FollowedUpdate(nil), s.items...), s.fetchedAt, s.loading, s.err
}

func (s *Service) NeedsRefresh() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v := s.section.Settings()
	return v.Enabled && len(v.UIDs) > 0 && !s.loading && (s.fetchedAt.IsZero() || s.now().Sub(s.fetchedAt) >= time.Duration(v.RefreshMinutes)*time.Minute || s.err != nil)
}

func (s *Service) RefreshIfNeeded(ctx context.Context) error {
	if s.NeedsRefresh() {
		return s.Refresh(ctx)
	}
	if err := s.refreshMissingCreators(ctx); err != nil {
		return err
	}
	s.backfillMissingAvatars(ctx)
	return nil
}

// EnsureProfiles 仅为尚无本地名片缓存的 UID 拉取一次基础资料与头像。
func (s *Service) EnsureProfiles(ctx context.Context, uids []int64) error {
	missing := s.missingUIDs(uids)
	if len(missing) == 0 {
		return nil
	}
	statuses, err := s.api.FetchLiveStatuses(ctx, missing)
	if err != nil {
		return translateClientError(err)
	}
	avatarTargets := make(map[int64]string, len(missing))
	updated := false
	for _, uid := range missing {
		prof := statuses[uid].Profile
		if !prof.HasInfo() {
			if card, cardErr := s.api.FetchCreatorCard(ctx, uid); cardErr == nil && card.HasInfo() {
				prof = card
			}
		}
		if prof.HasInfo() {
			s.rememberProfile(toDomainCreator(prof))
			updated = true
			if prof.AvatarURL != "" {
				avatarTargets[uid] = prof.AvatarURL
			}
		}
	}
	if len(avatarTargets) > 0 {
		s.refreshAvatarMap(ctx, avatarTargets)
	}
	if updated {
		s.mu.RLock()
		items := append([]domain.FollowedUpdate(nil), s.items...)
		fetchedAt := s.fetchedAt
		s.mu.RUnlock()
		if err := s.persist(items, fetchedAt); err != nil {
			slog.Warn("the followed-UP profile cache could not be written", "event", "bilibili_cache_unwritable", "error", err)
		}
	}
	return nil
}

func (s *Service) missingUIDs(uids []int64) []int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	have := make(map[int64]bool, len(s.items)+len(s.profiles))
	for _, item := range s.items {
		have[item.CreatorID] = true
	}
	for uid, prof := range s.profiles {
		if strings.TrimSpace(prof.Name) != "" {
			have[uid] = true
		}
	}
	var missing []int64
	for _, uid := range uids {
		if uid > 0 && !have[uid] {
			missing = append(missing, uid)
		}
	}
	return missing
}

func (s *Service) refreshMissingCreators(ctx context.Context) error {
	v := s.Settings()
	if !v.Enabled || len(v.UIDs) == 0 {
		return nil
	}
	missing := s.missingUIDs(v.UIDs)
	if len(missing) == 0 {
		return nil
	}
	s.mu.Lock()
	if s.loading {
		s.mu.Unlock()
		return nil
	}
	s.loading = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.loading = false; s.mu.Unlock() }()

	statuses, err := s.api.FetchLiveStatuses(ctx, missing)
	if err != nil {
		return translateClientError(err)
	}
	s.mu.RLock()
	previous := append([]domain.FollowedUpdate(nil), s.items...)
	fetchedAt := s.fetchedAt
	s.mu.RUnlock()

	avatarTargets := make(map[int64]string, len(missing))
	merged := append([]domain.FollowedUpdate(nil), previous...)
	for _, uid := range missing {
		row, prof, ok, err := s.fetchCreatorWithStatus(ctx, uid, v.DynamicCount, statuses[uid])
		if err != nil {
			return err
		}
		if prof.Name != "" {
			s.rememberProfile(prof)
			if prof.AvatarURL != "" {
				avatarTargets[uid] = prof.AvatarURL
			}
		}
		if ok {
			merged = append(merged, row)
			if row.AvatarURL != "" {
				avatarTargets[uid] = row.AvatarURL
			}
		}
	}
	sortRows(merged)
	s.refreshAvatarMap(ctx, avatarTargets)

	s.mu.Lock()
	prevSnapshot, emit := append([]domain.FollowedUpdate(nil), s.items...), s.emit
	s.items = append([]domain.FollowedUpdate(nil), merged...)
	s.err = nil
	s.mu.Unlock()
	if emit != nil {
		emit(prevSnapshot, append([]domain.FollowedUpdate(nil), merged...))
	}
	if err := s.persist(merged, fetchedAt); err != nil {
		slog.Warn("the followed-UP record could not be written", "event", "bilibili_cache_unwritable", "error", err)
	}
	return nil
}

func (s *Service) backfillMissingAvatars(ctx context.Context) {
	s.mu.RLock()
	wanted := make(map[int64]string)
	for _, item := range s.items {
		if item.AvatarURL != "" && len(s.covers[item.CreatorID]) == 0 {
			wanted[item.CreatorID] = item.AvatarURL
		}
	}
	for uid, prof := range s.profiles {
		if prof.AvatarURL != "" && len(s.covers[uid]) == 0 {
			if _, exists := wanted[uid]; !exists {
				wanted[uid] = prof.AvatarURL
			}
		}
	}
	items := append([]domain.FollowedUpdate(nil), s.items...)
	fetchedAt := s.fetchedAt
	beforeCount := len(s.covers)
	s.mu.RUnlock()
	if len(wanted) == 0 {
		return
	}
	s.refreshAvatarMap(ctx, wanted)
	s.mu.RLock()
	afterCount := len(s.covers)
	hasData := len(items) > 0 || len(s.profiles) > 0
	s.mu.RUnlock()
	if afterCount > beforeCount && hasData {
		_ = s.persist(items, fetchedAt)
	}
}

func (s *Service) Start(ctx context.Context) {
	s.mu.Lock()
	if s.stop != nil {
		s.mu.Unlock()
		return
	}
	ctx, s.stop = context.WithCancel(ctx)
	s.mu.Unlock()
	go func() {
		_ = s.RefreshIfNeeded(ctx)
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				_ = s.RefreshIfNeeded(ctx)
			}
		}
	}()
}

func (s *Service) Stop() {
	s.mu.Lock()
	stop := s.stop
	s.stop = nil
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (s *Service) Refresh(ctx context.Context) error {
	v := s.Settings()
	if !v.Enabled || len(v.UIDs) == 0 {
		return nil
	}
	s.mu.Lock()
	if s.loading {
		s.mu.Unlock()
		return nil
	}
	s.loading = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.loading = false; s.mu.Unlock() }()

	s.mu.RLock()
	previous := append([]domain.FollowedUpdate(nil), s.items...)
	s.mu.RUnlock()

	liveStatuses, err := s.api.FetchLiveStatuses(ctx, v.UIDs)
	if err != nil {
		err = translateClientError(err)
		s.record(nil, err)
		return err
	}

	items := make([]domain.FollowedUpdate, 0, len(v.UIDs))
	avatarTargets := make(map[int64]string, len(v.UIDs))
	for _, uid := range v.UIDs {
		row, prof, ok, err := s.fetchCreatorWithStatus(ctx, uid, v.DynamicCount, liveStatuses[uid])
		if err != nil {
			s.record(nil, err)
			return err
		}
		if prof.Name != "" {
			s.rememberProfile(prof)
			if prof.AvatarURL != "" {
				avatarTargets[uid] = prof.AvatarURL
			}
		}
		if !ok {
			row, ok = previousPost(previous, uid)
		}
		if ok {
			items = append(items, row)
			if row.AvatarURL != "" {
				avatarTargets[uid] = row.AvatarURL
			}
		}
	}
	sortRows(items)
	s.refreshAvatarMap(ctx, avatarTargets)
	s.record(items, nil)
	if err := s.persist(items, s.now().UTC()); err != nil {
		slog.Warn("the followed-UP record could not be written", "event", "bilibili_cache_unwritable", "error", err)
	}
	return nil
}

func (s *Service) fetchCreatorWithStatus(ctx context.Context, uid int64, dynamicCount int, liveStatus bilibiliclient.LiveRoomStatus) (domain.FollowedUpdate, domain.FollowedCreator, bool, error) {
	posts, err := s.api.FetchDynamics(ctx, uid, dynamicCount)
	if err != nil {
		return domain.FollowedUpdate{}, domain.FollowedCreator{}, false, translateClientError(err)
	}
	var prof domain.FollowedCreator
	if liveStatus.Profile.HasInfo() {
		prof = toDomainCreator(liveStatus.Profile)
	}
	if liveStatus.Live {
		row := toDomainLiveUpdate(liveStatus, s.now())
		if prof.Name == "" && row.CreatorName != "" {
			prof = domain.FollowedCreator{ID: uid, Name: row.CreatorName, AvatarURL: row.AvatarURL}
		}
		return row, prof, true, nil
	}
	if len(posts) > 0 {
		newest := posts[0]
		for _, post := range posts[1:] {
			if post.PublishedAt.After(newest.PublishedAt) {
				newest = post
			}
		}
		row := toDomainDynamicUpdate(newest)
		if row.CreatorName != "" {
			prof = domain.FollowedCreator{ID: uid, Name: row.CreatorName, AvatarURL: row.AvatarURL}
		}
		return row, prof, true, nil
	}
	if prof.Name == "" {
		if existing, ok := s.Creator(uid); ok {
			prof = existing
		} else if card, cardErr := s.api.FetchCreatorCard(ctx, uid); cardErr == nil && card.HasInfo() {
			prof = toDomainCreator(card)
		}
	}
	return domain.FollowedUpdate{}, prof, false, nil
}

func (s *Service) rememberProfile(prof domain.FollowedCreator) {
	if prof.ID <= 0 || strings.TrimSpace(prof.Name) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.profiles[prof.ID]
	if prof.AvatarURL == "" {
		prof.AvatarURL = prev.AvatarURL
	}
	s.profiles[prof.ID] = prof
}

func previousPost(items []domain.FollowedUpdate, uid int64) (domain.FollowedUpdate, bool) {
	for _, item := range items {
		if item.CreatorID == uid && !item.Live {
			return item, true
		}
	}
	return domain.FollowedUpdate{}, false
}

func (s *Service) record(items []domain.FollowedUpdate, err error) {
	s.mu.Lock()
	previous, emit := append([]domain.FollowedUpdate(nil), s.items...), s.emit
	if err == nil {
		s.items = append([]domain.FollowedUpdate(nil), items...)
		s.fetchedAt = s.now().UTC()
	}
	s.err = err
	s.mu.Unlock()
	if err == nil && emit != nil {
		emit(previous, append([]domain.FollowedUpdate(nil), items...))
	}
}

func (s *Service) refreshAvatarMap(ctx context.Context, wanted map[int64]string) {
	for uid, endpoint := range wanted {
		endpoint = strings.TrimSpace(endpoint)
		if endpoint == "" {
			continue
		}
		s.mu.RLock()
		loaded := len(s.covers[uid]) > 0 && (s.coverURLs[uid] == "" || s.coverURLs[uid] == endpoint)
		s.mu.RUnlock()
		if loaded {
			continue
		}
		payload, err := s.api.FetchAvatar(ctx, endpoint)
		if err != nil {
			continue
		}
		if _, _, err := image.DecodeConfig(bytes.NewReader(payload)); err != nil {
			continue
		}
		s.mu.Lock()
		s.covers[uid] = payload
		s.coverURLs[uid] = endpoint
		s.mu.Unlock()
	}
}

func toDomainCreator(p bilibiliclient.CreatorProfile) domain.FollowedCreator {
	return domain.FollowedCreator{
		ID:        p.UID,
		Name:      strings.TrimSpace(p.Name),
		AvatarURL: strings.TrimSpace(p.AvatarURL),
	}
}

func toDomainLiveUpdate(s bilibiliclient.LiveRoomStatus, now time.Time) domain.FollowedUpdate {
	summary := strings.TrimSpace(s.Title)
	if summary == "" {
		summary = "正在直播"
	}
	published := s.StartedAt
	if published.IsZero() {
		published = now.UTC()
	}
	return domain.FollowedUpdate{
		CreatorID:    s.Profile.UID,
		CreatorName:  s.Profile.Name,
		AvatarURL:    s.Profile.AvatarURL,
		Kind:         "直播中",
		Summary:      summary,
		URL:          s.URL,
		PublishedAt:  published.UTC(),
		Live:         true,
		LiveRoomID:   s.RoomID,
		LiveTitle:    strings.TrimSpace(s.Title),
		LiveAudience: fmt.Sprint(s.Online),
	}
}

func toDomainDynamicUpdate(p bilibiliclient.DynamicPost) domain.FollowedUpdate {
	return domain.FollowedUpdate{
		CreatorID:   p.Author.UID,
		CreatorName: p.Author.Name,
		AvatarURL:   p.Author.AvatarURL,
		Kind:        p.Kind,
		Summary:     p.Summary,
		URL:         p.URL,
		PublishedAt: p.PublishedAt.UTC(),
	}
}

func translateClientError(err error) error {
	if err == nil {
		return nil
	}
	var badErr *bilibiliclient.BadResponseError
	if errors.As(err, &badErr) {
		return &domain.BadResponseError{
			ProviderID: contract.ProviderID,
			Endpoint:   badErr.Endpoint,
			HTTPStatus: badErr.StatusCode,
			Reason:     badErr.Reason,
			Snippet:    badErr.Snippet,
		}
	}
	switch {
	case errors.Is(err, bilibiliclient.ErrUnauthorized):
		return fmt.Errorf("%w: %v", domain.ErrProviderUnauthorized, err)
	case errors.Is(err, bilibiliclient.ErrRateLimited):
		return fmt.Errorf("%w: %v", domain.ErrProviderRateLimited, err)
	case errors.Is(err, bilibiliclient.ErrTimeout):
		return fmt.Errorf("%w: %v", domain.ErrProviderTimeout, err)
	case errors.Is(err, bilibiliclient.ErrUnavailable):
		return fmt.Errorf("%w: %v", domain.ErrProviderUnavailable, err)
	case errors.Is(err, bilibiliclient.ErrBadResponse):
		return &domain.BadResponseError{ProviderID: contract.ProviderID, Reason: err.Error()}
	case errors.Is(err, bilibiliclient.ErrInvalidArgument):
		return fmt.Errorf("%w: %v", domain.ErrInvalidArgument, err)
	default:
		return err
	}
}
