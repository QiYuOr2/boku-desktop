package diary

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	MaxTags              = 20
	MaxURLLength         = 8192
	MaxAttachmentBytes   = 24 * 1024 * 1024
	MaxMetadataHTMLBytes = 512 * 1024
	MaxRemoteImageBytes  = 4 * 1024 * 1024
)

var (
	ErrFutureDate         = errors.New("diary: cannot write an entry for a future date")
	ErrInvalidAttachment  = errors.New("diary: invalid attachment")
	ErrAttachmentTooLarge = errors.New("diary: attachment exceeds 24 MiB")
	ErrMissingEntry       = errors.New("diary: entry does not exist or is deleted")
	ErrUnreadableDB       = errors.New("diary: database is unreadable or has an unsupported schema version")
	ErrSyncNotConfigured  = errors.New("diary: cloud sync is not configured")
	ErrNotLoggedIn        = errors.New("diary: not logged in to cloud sync")
)

var anyCaseUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// PhotoMetadata 是照片结构化拍摄元数据（在剥离原始 EXIF 前提取），
// 字段与 Apple 端 DiaryAttachmentMetadata 和 sync-server 协议完全一致。
type PhotoMetadata struct {
	CapturedAt      *time.Time `json:"capturedAt,omitempty"`
	Place           *string    `json:"place,omitempty"`
	Latitude        *float64   `json:"latitude,omitempty"`
	Longitude       *float64   `json:"longitude,omitempty"`
	CameraMake      *string    `json:"cameraMake,omitempty"`
	CameraModel     *string    `json:"cameraModel,omitempty"`
	LensModel       *string    `json:"lensModel,omitempty"`
	FocalLengthMm   *int       `json:"focalLengthMm,omitempty"`
	Aperture        *float64   `json:"aperture,omitempty"`
	ExposureSeconds *float64   `json:"exposureSeconds,omitempty"`
	ISO             *int       `json:"iso,omitempty"`
}

func (m *PhotoMetadata) IsEmpty() bool {
	if m == nil {
		return true
	}
	return m.CapturedAt == nil &&
		m.Place == nil &&
		m.Latitude == nil &&
		m.Longitude == nil &&
		m.CameraMake == nil &&
		m.CameraModel == nil &&
		m.LensModel == nil &&
		m.FocalLengthMm == nil &&
		m.Aperture == nil &&
		m.ExposureSeconds == nil &&
		m.ISO == nil
}

func (m *PhotoMetadata) HasLocation() bool {
	if m == nil {
		return false
	}
	return (m.Place != nil && strings.TrimSpace(*m.Place) != "") || (m.Latitude != nil && m.Longitude != nil)
}

func (m *PhotoMetadata) Validate() error {
	if m == nil {
		return nil
	}
	if m.Place != nil && len([]rune(*m.Place)) > 120 {
		return errors.New("place too long")
	}
	if m.CameraMake != nil && len([]rune(*m.CameraMake)) > 100 {
		return errors.New("cameraMake too long")
	}
	if m.CameraModel != nil && len([]rune(*m.CameraModel)) > 100 {
		return errors.New("cameraModel too long")
	}
	if m.LensModel != nil && len([]rune(*m.LensModel)) > 120 {
		return errors.New("lensModel too long")
	}
	if (m.Latitude == nil) != (m.Longitude == nil) {
		return errors.New("latitude and longitude must appear together")
	}
	if m.Latitude != nil {
		lat, lon := *m.Latitude, *m.Longitude
		if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
			return errors.New("latitude out of range")
		}
		if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
			return errors.New("longitude out of range")
		}
	}
	if m.FocalLengthMm != nil && (*m.FocalLengthMm < 1 || *m.FocalLengthMm > 10000) {
		return errors.New("focalLengthMm out of range")
	}
	if m.Aperture != nil && (math.IsNaN(*m.Aperture) || math.IsInf(*m.Aperture, 0) || *m.Aperture <= 0 || *m.Aperture > 256) {
		return errors.New("aperture out of range")
	}
	if m.ExposureSeconds != nil && (math.IsNaN(*m.ExposureSeconds) || math.IsInf(*m.ExposureSeconds, 0) || *m.ExposureSeconds <= 0 || *m.ExposureSeconds > 86400) {
		return errors.New("exposureSeconds out of range")
	}
	if m.ISO != nil && (*m.ISO < 1 || *m.ISO > 10000000) {
		return errors.New("iso out of range")
	}
	return nil
}

func (m *PhotoMetadata) Normalized() *PhotoMetadata {
	if m == nil {
		return nil
	}
	copyVal := *m
	if copyVal.CapturedAt != nil {
		t := copyVal.CapturedAt.UTC()
		copyVal.CapturedAt = &t
	}
	copyVal.Place = cleanMetaString(copyVal.Place, 120)
	copyVal.CameraMake = cleanMetaString(copyVal.CameraMake, 100)
	copyVal.CameraModel = cleanMetaString(copyVal.CameraModel, 100)
	copyVal.LensModel = cleanMetaString(copyVal.LensModel, 120)
	if copyVal.Latitude != nil && copyVal.Longitude != nil {
		lat, lon := *copyVal.Latitude, *copyVal.Longitude
		if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 ||
			math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
			copyVal.Latitude = nil
			copyVal.Longitude = nil
		}
	} else {
		copyVal.Latitude = nil
		copyVal.Longitude = nil
	}
	if copyVal.FocalLengthMm != nil && (*copyVal.FocalLengthMm < 1 || *copyVal.FocalLengthMm > 10000) {
		copyVal.FocalLengthMm = nil
	}
	if copyVal.Aperture != nil && (math.IsNaN(*copyVal.Aperture) || math.IsInf(*copyVal.Aperture, 0) || *copyVal.Aperture <= 0 || *copyVal.Aperture > 256) {
		copyVal.Aperture = nil
	}
	if copyVal.ExposureSeconds != nil && (math.IsNaN(*copyVal.ExposureSeconds) || math.IsInf(*copyVal.ExposureSeconds, 0) || *copyVal.ExposureSeconds <= 0 || *copyVal.ExposureSeconds > 86400) {
		copyVal.ExposureSeconds = nil
	}
	if copyVal.ISO != nil && (*copyVal.ISO < 1 || *copyVal.ISO > 10000000) {
		copyVal.ISO = nil
	}
	if copyVal.IsEmpty() {
		return nil
	}
	return &copyVal
}

func (m *PhotoMetadata) ClearingLocation() *PhotoMetadata {
	if m == nil {
		return nil
	}
	copyVal := *m
	copyVal.Place = nil
	copyVal.Latitude = nil
	copyVal.Longitude = nil
	return copyVal.Normalized()
}

func cleanMetaString(raw *string, limit int) *string {
	if raw == nil {
		return nil
	}
	s := strings.TrimSpace(*raw)
	if s == "" {
		return nil
	}
	runes := []rune(s)
	if len(runes) > limit {
		s = string(runes[:limit])
	}
	return &s
}

// Attachment 是日记本地图片附件元数据，与 Apple 端字段保持一致。
type Attachment struct {
	ID           string         `json:"id"`
	Filename     string         `json:"filename"`
	OriginalName *string        `json:"originalName,omitempty"`
	Width        *int           `json:"width,omitempty"`
	Height       *int           `json:"height,omitempty"`
	AddedAt      time.Time      `json:"addedAt"`
	SHA256       *string        `json:"sha256,omitempty"`
	Size         *int64         `json:"size,omitempty"`
	MimeType     *string        `json:"mimeType,omitempty"`
	Metadata     *PhotoMetadata `json:"metadata,omitempty"`
}

// AttachmentUpload 携带尚未落盘的附件字节。
type AttachmentUpload struct {
	ID           string
	Filename     string
	Data         []byte
	OriginalName *string
	Width        *int
	Height       *int
	AddedAt      time.Time
	Metadata     *PhotoMetadata
}

func (u AttachmentUpload) Attachment() Attachment {
	return Attachment{
		ID:           u.ID,
		Filename:     u.Filename,
		OriginalName: u.OriginalName,
		Width:        u.Width,
		Height:       u.Height,
		AddedAt:      u.AddedAt.UTC(),
		Metadata:     u.Metadata.Normalized(),
	}
}

// LocationSnapshot 只保存地名与采集时间，不保存经纬度坐标。
type LocationSnapshot struct {
	Place      string    `json:"place"`
	CapturedAt time.Time `json:"capturedAt"`
}

// WeatherSnapshot 是日记创建时采集的天气快照，不随之后天气变化回写。
type WeatherSnapshot struct {
	Place              string    `json:"place"`
	Description        string    `json:"description"`
	TemperatureCelsius float64   `json:"temperatureCelsius"`
	Unit               string    `json:"unit"`
	SymbolName         string    `json:"symbolName"`
	Kind               string    `json:"kind"`
	ObservedAt         time.Time `json:"observedAt"`
	FetchedAt          time.Time `json:"fetchedAt"`
}

// LinkCard 是日记附带的外链元数据卡片。
type LinkCard struct {
	ID           string     `json:"id"`
	URL          string     `json:"url"`
	Title        string     `json:"title"`
	Summary      string     `json:"summary"`
	Domain       string     `json:"domain"`
	ImageURL     *string    `json:"imageURL,omitempty"`
	FetchedAt    *time.Time `json:"fetchedAt,omitempty"`
	ShowsPreview bool       `json:"showsPreview"`
	FetchFailed  bool       `json:"fetchFailed"`
}

// Entry 是一篇个人日记条目。
type Entry struct {
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	Markdown     string            `json:"markdown"`
	DiaryDateKey DateKey           `json:"diaryDateKey"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
	DeletedAt    *time.Time        `json:"deletedAt,omitempty"`
	Tags         []string          `json:"tags"`
	Attachments  []Attachment      `json:"attachments"`
	LinkCards    []LinkCard        `json:"linkCards"`
	Location     *LocationSnapshot `json:"location,omitempty"`
	Weather      *WeatherSnapshot  `json:"weather,omitempty"`
	SyncVersion  int64             `json:"-"`
}

func (e Entry) IsBlank() bool {
	return strings.TrimSpace(e.Title) == "" &&
		strings.TrimSpace(e.Markdown) == "" &&
		len(e.Tags) == 0 &&
		len(e.Attachments) == 0 &&
		len(e.LinkCards) == 0
}

func (e Entry) Normalize(now time.Time) (Entry, error) {
	out := e
	out.ID = strings.ToLower(strings.TrimSpace(out.ID))
	if !IsID(out.ID) {
		return Entry{}, fmt.Errorf("diary: invalid entry id %q", e.ID)
	}
	if out.DiaryDateKey.IsZero() {
		return Entry{}, fmt.Errorf("diary: missing diary date key")
	}
	out.Title = strings.TrimSpace(out.Title)
	out.Markdown = NormalizeLineEndings(out.Markdown)
	out.Tags = UniqueTags(out.Tags)
	if out.CreatedAt.IsZero() {
		out.CreatedAt = now.UTC()
	} else {
		out.CreatedAt = out.CreatedAt.UTC()
	}
	out.UpdatedAt = now.UTC()

	attachments := make([]Attachment, 0, len(out.Attachments))
	for _, att := range out.Attachments {
		if !IsSafeAttachmentFilename(att.Filename) {
			return Entry{}, ErrInvalidAttachment
		}
		att.ID = strings.ToLower(strings.TrimSpace(att.ID))
		if !IsID(att.ID) {
			return Entry{}, ErrInvalidAttachment
		}
		if att.AddedAt.IsZero() {
			att.AddedAt = out.UpdatedAt
		} else {
			att.AddedAt = att.AddedAt.UTC()
		}
		attachments = append(attachments, att)
	}
	out.Attachments = attachments

	cards := make([]LinkCard, 0, len(out.LinkCards))
	for _, card := range out.LinkCards {
		cleanURL, ok := ValidateWebURL(card.URL)
		if !ok {
			continue
		}
		card.URL = cleanURL
		if card.ImageURL != nil {
			if cleanImg, ok := ValidateImageURL(*card.ImageURL); ok {
				card.ImageURL = &cleanImg
			} else {
				card.ImageURL = nil
			}
		}
		cards = append(cards, card)
	}
	out.LinkCards = cards

	if out.Location != nil {
		place := strings.TrimSpace(out.Location.Place)
		if place == "" {
			out.Location = nil
		} else {
			loc := *out.Location
			loc.Place = place
			if loc.CapturedAt.IsZero() {
				loc.CapturedAt = out.UpdatedAt
			} else {
				loc.CapturedAt = loc.CapturedAt.UTC()
			}
			out.Location = &loc
		}
	}
	if out.Weather != nil {
		w := *out.Weather
		w.Place = strings.TrimSpace(w.Place)
		w.ObservedAt = w.ObservedAt.UTC()
		w.FetchedAt = w.FetchedAt.UTC()
		out.Weather = &w
	}
	return out, nil
}

// NormalizeLineEndings 把 Windows CRLF 与单独 CR 统一为 LF，保证跨端正文一致。
func NormalizeLineEndings(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func UniqueTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	result := make([]string, 0, len(tags))
	for _, raw := range tags {
		value := strings.TrimSpace(raw)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
		if len(result) == MaxTags {
			break
		}
	}
	return result
}

// IsSafeAttachmentFilename 校验本地附件文件名：严格为 <UUID>.<jpg|jpeg|png|heic>，拒绝路径穿越。
func IsSafeAttachmentFilename(filename string) bool {
	if len(filename) == 0 || len(filename) > 64 {
		return false
	}
	if strings.Contains(filename, "/") || strings.Contains(filename, `\`) || strings.Contains(filename, "..") {
		return false
	}
	parts := strings.Split(filename, ".")
	if len(parts) != 2 {
		return false
	}
	if !anyCaseUUID.MatchString(parts[0]) {
		return false
	}
	switch strings.ToLower(parts[1]) {
	case "jpg", "jpeg", "png", "heic":
		return true
	default:
		return false
	}
}

func MimeTypeForFilename(filename string) string {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), ".")) {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "heic":
		return "image/heic"
	default:
		return ""
	}
}

func FileExtForMimeType(mimeType string) string {
	switch mimeType {
	case "image/png":
		return "png"
	case "image/heic":
		return "heic"
	default:
		return "jpg"
	}
}

func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ValidateWebURL 只接受无用户名密码的 HTTP/HTTPS 链接，长度上限 8192。
func ValidateWebURL(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > MaxURLLength || strings.ContainsAny(trimmed, " \t\r\n") {
		return "", false
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return "", false
	}
	return parsed.String(), true
}

// ValidateImageURL 外链图片只接受 HTTPS，不含用户名密码，长度上限 8192。
func ValidateImageURL(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > MaxURLLength || strings.ContainsAny(trimmed, " \t\r\n") {
		return "", false
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}
	if strings.ToLower(parsed.Scheme) != "https" || parsed.Host == "" || parsed.User != nil {
		return "", false
	}
	return parsed.String(), true
}

func ImageCacheKey(raw string) (string, bool) {
	clean, ok := ValidateImageURL(raw)
	if !ok {
		return "", false
	}
	parsed, err := url.Parse(clean)
	if err != nil {
		return "", false
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""
	return parsed.String(), true
}

func DomainOfURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return raw
	}
	return parsed.Host
}

// OutboxRow 是本地 sync_outbox 表的一行。
type OutboxRow struct {
	Seq         int64
	MutationID  string
	EntityID    string
	Operation   string
	CreatedAt   time.Time
	BaseVersion int64
	Payload     *string
	SentAt      *time.Time
	ConflictAt  *time.Time
}

// SyncConflict 是一条待用户处理的同步冲突。
type SyncConflict struct {
	EntityID     string
	Operation    string
	ConflictAt   time.Time
	ServerChange *Change
	LocalTitle   string
	DiaryDate    string
}

// SyncSummary 是一次同步的汇总计数。
type SyncSummary struct {
	Pushed                int
	Pulled                int
	Conflicts             int
	DownloadedAttachments int
}

// SyncStatus 描述当前云同步的汇总状态。
type SyncStatus struct {
	Configured    bool
	LoggedIn      bool
	AccountEmail  string
	OwnDeviceID   string
	PendingCount  int
	ConflictCount int
	LastSyncedAt  *time.Time
}

// MetadataResult 是新建日记自动采集地点 / 天气的结果。
type MetadataResult struct {
	Location        *LocationSnapshot
	Weather         *WeatherSnapshot
	LocationMessage string
	WeatherMessage  string
}
