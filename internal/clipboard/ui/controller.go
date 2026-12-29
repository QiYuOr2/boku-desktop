package ui

import (
	"boku/internal/domain"
	"context"
	"log/slog"
	"time"
)

func (s *State) sendEntryToCloud(entry domain.ClipboardEntry) {
	if s.clipboard == nil || s.sendingEntry == entry.ID {
		return
	}
	s.sendingEntry = entry.ID
	s.uploadStage = "正在准备上传…"
	s.uploadDone = 0
	s.uploadTotal = int64(entry.ImageBytes)
	s.uploadDisplayPct = 4
	s.uploadTargetPct = 8
	s.uploadCeilingPct = 14
	s.sendError = ""
	host := s.host
	host.Refresh()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 65*time.Second)
		defer cancel()
		var lastReport time.Time
		err := s.clipboard.SendToCloudWithProgress(ctx, entry, func(done, total int64) {
			now := time.Now()
			if !lastReport.IsZero() && now.Sub(lastReport) < 40*time.Millisecond && (total <= 0 || done < total) {
				return
			}
			lastReport = now
			host.OnMain(func() {
				if s.sendingEntry != entry.ID {
					return
				}
				s.uploadDone = done
				if total > 0 {
					s.uploadTotal = total
				}
				// 套接字发送缓冲区写满后仍需等待 R2 确认与 /complete 校验，字节写入阶段映射到 14%..82%。
				raw := float64(0)
				if s.uploadTotal > 0 {
					raw = float64(done) / float64(s.uploadTotal)
					if raw > 1 {
						raw = 1
					}
				}
				mapped := 14 + raw*68
				if mapped > s.uploadTargetPct {
					s.uploadTargetPct = mapped
				}
				if raw >= 0.98 {
					s.uploadStage = "等待云端确认…"
					s.uploadCeilingPct = 95
				} else {
					s.uploadStage = "正在上传图片"
					s.uploadCeilingPct = 82
				}
				host.Refresh()
			})
		})
		host.OnMain(func() {
			if err != nil {
				if s.sendingEntry == entry.ID {
					s.sendingEntry = ""
					s.uploadStage = ""
					s.uploadDone = 0
					s.uploadTotal = 0
					s.uploadDisplayPct = 0
					s.uploadTargetPct = 0
					s.uploadCeilingPct = 0
				}
				slog.Warn("clipboard manual send to cloud failed", "error", err)
				s.sendError = "发送失败：" + s.design.FriendlyError(err)
				host.Refresh()
				return
			}
			s.sendError = ""
			if entry.Kind == domain.ClipKindImage && s.sendingEntry == entry.ID {
				s.uploadStage = "上传完成"
				s.uploadDone = s.uploadTotal
				s.uploadTargetPct = 100
				s.uploadCeilingPct = 100
				s.uploadDisplayPct = 100
				host.Refresh()
				time.AfterFunc(220*time.Millisecond, func() {
					host.OnMain(func() {
						if s.sendingEntry == entry.ID {
							s.sendingEntry = ""
							s.uploadStage = ""
							s.uploadDone = 0
							s.uploadTotal = 0
							s.uploadDisplayPct = 0
							s.uploadTargetPct = 0
							s.uploadCeilingPct = 0
						}
						s.markEntrySent(entry.ID)
						host.Refresh()
					})
				})
				return
			}
			if s.sendingEntry == entry.ID {
				s.sendingEntry = ""
				s.uploadStage = ""
			}
			s.markEntrySent(entry.ID)
			host.Refresh()
		})
	}()
}

func (s *State) markEntrySent(id string) {
	host := s.host
	s.sentEntry = id
	s.sentAt = time.Now()
	deadline := s.sentAt
	time.AfterFunc(1500*time.Millisecond, func() {
		host.OnMain(func() {
			if s.sentAt.Equal(deadline) {
				s.sentEntry = ""
				s.sentAt = time.Time{}
				host.Refresh()
			}
		})
	})
}

func (s *State) copyEntry(entry domain.ClipboardEntry) {
	if s.clipboard == nil {
		return
	}
	s.copiedEntry, s.copiedAt = entry.ID, time.Now()
	host := s.host
	host.Refresh()
	s.clipboard.CopyAsync(entry, func(err error) {
		if err == nil {
			return
		}
		slog.Warn("the clipboard entry could not be written back", "error", err)
		host.OnMain(func() {
			if s.copiedEntry == entry.ID {
				s.clearCopied()
			}
		})
	})
	deadline := s.copiedAt
	time.AfterFunc(700*time.Millisecond, func() {
		host.OnMain(func() {
			if s.copiedAt.Equal(deadline) {
				s.clearCopied()
			}
		})
	})
}

func (s *State) clearCopied() { s.copiedEntry = ""; s.copiedAt = time.Time{} }

func (s *State) copyFilePath(path string) {
	if s.clipboard == nil || path == "" {
		return
	}
	entry := domain.ClipboardEntry{Kind: domain.ClipKindText, Content: path, Display: path}
	s.clipboard.CopyAsync(entry, func(err error) {
		if err != nil {
			slog.Warn("the clipboard file path could not be copied", "error", err)
		}
	})
}
