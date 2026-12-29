package ui

import (
	"context"
	"strings"
	"time"

	"boku/internal/presentation"
	"boku/internal/tokensci"
)

type Service interface {
	Settings() tokensci.Settings
	Enabled() bool
	Username() string
	Period() tokensci.Period
	RefreshMinutes() int
	Configure(ctx context.Context, enabled bool, username string, refreshMinutes int) error
	SetPeriod(ctx context.Context, period tokensci.Period) error
	HasReadToken(ctx context.Context) bool
	SaveReadToken(ctx context.Context, token string) error
	DeleteReadToken(ctx context.Context) error
	View() (tokensci.Dataset, bool, time.Time, bool, error)
	Refresh(ctx context.Context) error
	RefreshIfNeeded(ctx context.Context) error
}

type State struct {
	svc  Service
	host presentation.Host

	initialized   bool
	usernameInput string
	tokenInput    string
	hasToken      bool
	deleteArmed   bool
	statusText    string
	statusIsErr   bool
}

func New(svc Service, host presentation.Host) *State {
	return &State{svc: svc, host: host}
}

func (s *State) syncFromService() {
	if s.svc == nil || s.initialized {
		return
	}
	s.usernameInput = s.svc.Username()
	s.hasToken = s.svc.HasReadToken(context.Background())
	s.initialized = true
}

func (s *State) ReloadSettings() {
	if s.svc == nil {
		return
	}
	s.usernameInput = s.svc.Username()
	s.hasToken = s.svc.HasReadToken(context.Background())
	s.deleteArmed = false
	s.initialized = true
}

func (s *State) RefreshAsync(force bool) {
	if s.svc == nil {
		return
	}
	if !s.svc.Enabled() || s.svc.Username() == "" {
		return
	}
	_, _, _, loading, _ := s.svc.View()
	if loading {
		return
	}
	svc := s.svc
	host := s.host
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		if force {
			_ = svc.Refresh(ctx)
		} else {
			_ = svc.RefreshIfNeeded(ctx)
		}
		host.OnMain(func() { host.Refresh() })
	}()
	host.Refresh()
}

func (s *State) setPeriod(period tokensci.Period) {
	if s.svc == nil {
		return
	}
	svc, host := s.svc, s.host
	go func() {
		_ = svc.SetPeriod(context.Background(), period)
		host.OnMain(func() { host.Refresh() })
	}()
}

func (s *State) saveConfig(enabled bool, username string, refreshMinutes int) {
	if s.svc == nil {
		return
	}
	cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(username), "@"))
	s.usernameInput = cleaned
	svc, host := s.svc, s.host
	go func() {
		err := svc.Configure(context.Background(), enabled, cleaned, refreshMinutes)
		host.OnMain(func() {
			if err != nil {
				s.statusText = "设置未能保存：" + presentation.FriendlyError(err)
				s.statusIsErr = true
			} else {
				s.statusText = ""
				s.statusIsErr = false
				if enabled && cleaned != "" {
					s.RefreshAsync(true)
				}
			}
			host.Refresh()
		})
	}()
}

func (s *State) saveReadToken() {
	if s.svc == nil {
		return
	}
	token := strings.TrimSpace(s.tokenInput)
	if token == "" {
		return
	}
	svc, host := s.svc, s.host
	go func() {
		err := svc.SaveReadToken(context.Background(), token)
		host.OnMain(func() {
			if err != nil {
				s.statusText = "令牌未能保存：" + presentation.FriendlyError(err)
				s.statusIsErr = true
			} else {
				s.tokenInput = ""
				s.hasToken = true
				s.deleteArmed = false
				s.statusText = "已保存读取令牌。"
				s.statusIsErr = false
				if svc.Enabled() && svc.Username() != "" {
					s.RefreshAsync(true)
				}
			}
			host.Refresh()
		})
	}()
}

func (s *State) deleteReadToken() {
	if s.svc == nil {
		return
	}
	svc, host := s.svc, s.host
	go func() {
		err := svc.DeleteReadToken(context.Background())
		host.OnMain(func() {
			if err != nil {
				s.statusText = "令牌未能删除：" + presentation.FriendlyError(err)
				s.statusIsErr = true
			} else {
				s.hasToken = false
				s.deleteArmed = false
				s.statusText = "已清除读取令牌。"
				s.statusIsErr = false
			}
			host.Refresh()
		})
	}()
}
