package ui

import (
	"bytes"
	"context"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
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
	clipboard       *clipboard.Clipboard
	design          presentation.ClipboardDesign
	host            presentation.Host
	openHistory     func()
	copiedEntry     string
	copiedAt        time.Time
	clipboardStatus string

	masonryWidth float32
	images       map[string]*clipPreviewImage
	imageLoading map[string]bool
	imageFailed  map[string]bool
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

func (s *State) pruneImageCache(entries []domain.ClipboardEntry) {
	if s == nil || (len(s.images) == 0 && len(s.imageFailed) == 0) {
		return
	}
	keep := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.ImageRef != "" {
			keep[entry.ImageRef] = true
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
}
