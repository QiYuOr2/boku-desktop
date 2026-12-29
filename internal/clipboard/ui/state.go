package ui

import (
	"bytes"
	"context"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"boku/internal/clipboard"
	"boku/internal/domain"
	"boku/internal/presentation"

	"github.com/egoist/mygo/ui"
)

type clipPreviewImage struct {
	bitmap *ui.Bitmap
	width  int
	height int
}

// State 持有剪贴板展示状态（含临时的行内反馈与历史图片的异步解码缓存）。
// 原生历史窗口由 Shell 持有，并通过 openHistory 回调提供打开动作。
type State struct {
	clipboard        *clipboard.Clipboard
	design           presentation.ClipboardDesign
	host             presentation.Host
	openHistory      func()
	copiedEntry      string
	copiedAt         time.Time
	sendingEntry     string
	uploadStage      string
	uploadDone       int64
	uploadTotal      int64
	uploadTargetPct  float64
	uploadCeilingPct float64
	uploadDisplayPct float64
	dlDisplayPct     float64
	sentEntry        string
	sentAt           time.Time
	sendError        string
	clipboardStatus  string
	selectedID       string

	masonryWidth     float32
	images           map[string]*clipPreviewImage
	imageLoading     map[string]bool
	imageFailed      map[string]bool
	fileImages       map[string]*clipPreviewImage
	fileImageLoading map[string]bool
	fileImageFailed  map[string]bool
}

func New(service *clipboard.Clipboard, host presentation.Host, open func()) *State {
	return &State{clipboard: service, host: host, openHistory: open}
}

// previewImage 按需在后台加载并解码剪贴板图片，绘制帧内永不做磁盘 I/O 或 PNG 解码。
func (s *State) previewImage(ref string) *clipPreviewImage {
	if s == nil || ref == "" || s.clipboard == nil {
		return nil
	}
	if img, ok := s.images[ref]; ok {
		return img
	}
	if s.imageLoading[ref] || s.imageFailed[ref] {
		return nil
	}
	if s.imageLoading == nil {
		s.imageLoading = make(map[string]bool)
	}
	s.imageLoading[ref] = true
	go func() {
		data, err := s.clipboard.Image(context.Background(), ref)
		var loaded *clipPreviewImage
		if err == nil && len(data) > 0 {
			cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data))
			bmp, decErr := ui.DecodeBitmap(data)
			if decErr == nil && bmp != nil {
				w, h := 0, 0
				if cfgErr == nil {
					w, h = cfg.Width, cfg.Height
				}
				loaded = &clipPreviewImage{bitmap: bmp, width: w, height: h}
			} else {
				err = decErr
			}
		}
		apply := func() {
			delete(s.imageLoading, ref)
			if err != nil || loaded == nil {
				if s.imageFailed == nil {
					s.imageFailed = make(map[string]bool)
				}
				s.imageFailed[ref] = true
			} else {
				if s.images == nil {
					s.images = make(map[string]*clipPreviewImage)
				}
				s.images[ref] = loaded
			}
			s.host.Refresh()
		}
		s.host.OnMain(apply)
	}()
	return nil
}

const maxPreviewFileImageBytes = 32 << 20

// isImageFilePath 报告本地路径扩展名是否属于常见可渲染图片格式。
func isImageFilePath(path string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(path))) {
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp":
		return true
	default:
		return false
	}
}

// previewFileImage 按需在后台读取并解码剪贴板文件列表中的本地图片，绘制帧内不做磁盘 I/O。
func (s *State) previewFileImage(path string) *clipPreviewImage {
	clean := strings.TrimSpace(path)
	if s == nil || clean == "" || !isImageFilePath(clean) {
		return nil
	}
	if img, ok := s.fileImages[clean]; ok {
		return img
	}
	if s.fileImageLoading[clean] || s.fileImageFailed[clean] {
		return nil
	}
	if s.fileImageLoading == nil {
		s.fileImageLoading = make(map[string]bool)
	}
	s.fileImageLoading[clean] = true
	go func() {
		var loaded *clipPreviewImage
		info, err := os.Stat(clean)
		if err == nil && info.Mode().IsRegular() && info.Size() > 0 && info.Size() <= maxPreviewFileImageBytes {
			var data []byte
			data, err = os.ReadFile(clean)
			if err == nil && len(data) > 0 {
				cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data))
				bmp, decErr := ui.DecodeBitmap(data)
				if decErr == nil && bmp != nil {
					w, h := 0, 0
					if cfgErr == nil {
						w, h = cfg.Width, cfg.Height
					}
					loaded = &clipPreviewImage{bitmap: bmp, width: w, height: h}
				} else {
					err = decErr
				}
			}
		} else if err == nil {
			err = os.ErrInvalid
		}
		apply := func() {
			delete(s.fileImageLoading, clean)
			if err != nil || loaded == nil {
				if s.fileImageFailed == nil {
					s.fileImageFailed = make(map[string]bool)
				}
				s.fileImageFailed[clean] = true
			} else {
				if s.fileImages == nil {
					s.fileImages = make(map[string]*clipPreviewImage)
				}
				s.fileImages[clean] = loaded
			}
			s.host.Refresh()
		}
		s.host.OnMain(apply)
	}()
	return nil
}

func (s *State) pruneImageCache(entries []domain.ClipboardEntry) {
	if s == nil || (len(s.images) == 0 && len(s.imageFailed) == 0 && len(s.fileImages) == 0 && len(s.fileImageFailed) == 0) {
		return
	}
	keep := make(map[string]bool, len(entries))
	keepFiles := make(map[string]bool)
	for _, entry := range entries {
		if entry.ImageRef != "" {
			keep[entry.ImageRef] = true
		}
		for _, f := range entry.Files {
			if clean := strings.TrimSpace(f); clean != "" {
				keepFiles[clean] = true
			}
		}
	}
	for ref := range s.images {
		if !keep[ref] {
			delete(s.images, ref)
		}
	}
	for ref := range s.imageFailed {
		if !keep[ref] {
			delete(s.imageFailed, ref)
		}
	}
	for f := range s.fileImages {
		if !keepFiles[f] {
			delete(s.fileImages, f)
		}
	}
	for f := range s.fileImageFailed {
		if !keepFiles[f] {
			delete(s.fileImageFailed, f)
		}
	}
}
