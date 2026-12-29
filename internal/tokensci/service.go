package tokensci

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	contract "boku/internal/contract/tokensci"
	"boku/internal/domain"
)

type Options struct {
	Client    *Client
	Section   *Section
	Settings  StoreSettings
	Secrets   domain.SecretStore
	CachePath string
	Now       func() time.Time
}

type Service struct {
	client    *Client
	section   *Section
	saver     StoreSettings
	secrets   domain.SecretStore
	cachePath string
	now       func() time.Time

	mu        sync.Mutex
	data      Dataset
	hasData   bool
	fetchedAt time.Time
	loading   bool
	lastErr   error
	inflight  chan struct{}
}

func NewService(opts Options) *Service {
	client := opts.Client
	if client == nil {
		client = NewClient(nil, "")
	}
	sec := opts.Section
	if sec == nil {
		sec = NewSection()
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	svc := &Service{
		client:    client,
		section:   sec,
		saver:     opts.Settings,
		secrets:   opts.Secrets,
		cachePath: opts.CachePath,
		now:       now,
	}
	if cached, ok, err := loadCache(opts.CachePath); err == nil && ok {
		if strings.EqualFold(cached.Username, sec.Settings().Username) {
			svc.data = cached
			svc.hasData = true
			svc.fetchedAt = cached.FetchedAt
		}
	}
	return svc
}

func (s *Service) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.section.Settings()
}

func (s *Service) Enabled() bool       { return s.Settings().Enabled }
func (s *Service) Username() string    { return s.Settings().Username }
func (s *Service) Period() Period      { return s.Settings().Period }
func (s *Service) RefreshMinutes() int { return s.Settings().RefreshMinutes }

func (s *Service) Configure(ctx context.Context, enabled bool, username string, refreshMinutes int) error {
	s.mu.Lock()
	cur := s.section.Settings()
	next := cur
	next.Enabled = enabled
	next.Username = username
	next.RefreshMinutes = refreshMinutes
	s.section.Set(next)
	normalized := s.section.Settings()
	userChanged := !strings.EqualFold(cur.Username, normalized.Username)
	if userChanged {
		s.data = Dataset{}
		s.hasData = false
		s.fetchedAt = time.Time{}
		s.lastErr = nil
	}
	saver := s.saver
	s.mu.Unlock()

	if saver != nil {
		if err := saver.Update(ctx, sectionName, func() error {
			s.section.Set(normalized)
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) SetPeriod(ctx context.Context, period Period) error {
	if !period.Valid() {
		return domain.ErrInvalidArgument
	}
	s.mu.Lock()
	next := s.section.Settings()
	if next.Period == period {
		s.mu.Unlock()
		return nil
	}
	next.Period = period
	s.section.Set(next)
	normalized := s.section.Settings()
	saver := s.saver
	s.mu.Unlock()

	if saver != nil {
		return saver.Update(ctx, sectionName, func() error {
			s.section.Set(normalized)
			return nil
		})
	}
	return nil
}

func (s *Service) readTokenKey() string {
	return domain.CredentialKey(contract.ProviderID, contract.ReadTokenCredential)
}

func (s *Service) HasReadToken(ctx context.Context) bool {
	if s.secrets == nil {
		return false
	}
	sec, err := s.secrets.Get(ctx, s.readTokenKey())
	return err == nil && len(strings.TrimSpace(string(sec.Value))) > 0
}

func (s *Service) SaveReadToken(ctx context.Context, token string) error {
	if s.secrets == nil {
		return domain.ErrCredentialMissing
	}
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return s.DeleteReadToken(ctx)
	}
	return s.secrets.Put(ctx, s.readTokenKey(), []byte(trimmed), domain.SecretMeta{})
}

func (s *Service) DeleteReadToken(ctx context.Context) error {
	if s.secrets == nil {
		return nil
	}
	err := s.secrets.Delete(ctx, s.readTokenKey())
	if errors.Is(err, domain.ErrSecretNotFound) {
		return nil
	}
	return err
}

func (s *Service) readToken(ctx context.Context) string {
	if s.secrets == nil {
		return ""
	}
	sec, err := s.secrets.Get(ctx, s.readTokenKey())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(sec.Value))
}

func (s *Service) View() (Dataset, bool, time.Time, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data, s.hasData, s.fetchedAt, s.loading, s.lastErr
}

func (s *Service) RefreshIfNeeded(ctx context.Context) error {
	s.mu.Lock()
	cfg := s.section.Settings()
	fresh := s.hasData && s.lastErr == nil && s.data.ModelsFetched && s.now().Sub(s.fetchedAt) < time.Duration(cfg.RefreshMinutes)*time.Minute
	loading := s.loading
	s.mu.Unlock()

	if !cfg.Enabled || cfg.Username == "" || fresh || loading {
		return nil
	}
	return s.Refresh(ctx)
}

func (s *Service) Refresh(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	s.mu.Lock()
	cfg := s.section.Settings()
	if !cfg.Enabled || cfg.Username == "" {
		s.mu.Unlock()
		return nil
	}
	if s.inflight != nil {
		ch := s.inflight
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.lastErr
	}
	done := make(chan struct{})
	s.inflight = done
	s.loading = true
	s.mu.Unlock()

	token := s.readToken(ctx)

	var (
		dataset   Dataset
		dailyErr  error
		models    []ModelUsage
		modelsErr error
		wg        sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		dataset, dailyErr = s.client.FetchDaily(ctx, cfg.Username, token)
	}()
	go func() {
		defer wg.Done()
		models, modelsErr = s.client.FetchModels(ctx, cfg.Username, token)
	}()
	wg.Wait()

	if dailyErr == nil {
		if modelsErr == nil {
			dataset.Models = models
			dataset.ModelsFetched = true
		} else {
			slog.Warn("tokens.ci models fetch failed", "error", modelsErr)
		}
	}

	s.mu.Lock()
	s.loading = false
	s.inflight = nil
	if dailyErr != nil {
		s.lastErr = dailyErr
	} else {
		// 模型排行接口偶发失败时保留同用户上次缓存的模型分布，避免「全部」视图回退丢失。
		if modelsErr != nil && strings.EqualFold(s.data.Username, dataset.Username) && len(s.data.Models) > 0 {
			dataset.Models = append([]ModelUsage(nil), s.data.Models...)
			dataset.ModelsFetched = s.data.ModelsFetched
		}
		s.data = dataset
		s.hasData = true
		s.fetchedAt = s.now()
		s.lastErr = nil
	}
	cachePath := s.cachePath
	close(done)
	s.mu.Unlock()

	if dailyErr != nil {
		slog.Warn("tokens.ci refresh failed", "error", dailyErr)
		return dailyErr
	}
	if saveErr := saveCache(cachePath, dataset); saveErr != nil {
		slog.Warn("tokens.ci cache save failed", "error", saveErr)
	}
	return nil
}
