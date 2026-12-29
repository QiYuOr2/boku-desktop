package tokensci

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	keyEnabled  = "tokensciEnabled"
	keyUsername = "tokensciUsername"
	keyPeriod   = "tokensciPeriod"
	keyRefresh  = "tokensciRefreshMinutes"
	sectionName = "tokensci"
)

type StoreSettings interface {
	Update(context.Context, string, func() error) error
}

type Settings struct {
	Enabled        bool
	Username       string
	Period         Period
	RefreshMinutes int
}

type Section struct {
	settings Settings
}

func NewSection() *Section {
	return &Section{
		settings: Settings{
			Enabled:        false,
			Period:         PeriodMonth,
			RefreshMinutes: 15,
		},
	}
}

func (s *Section) Name() string       { return sectionName }
func (s *Section) Settings() Settings { return s.settings }

func (s *Section) Set(v Settings) {
	v.Username = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v.Username), "@"))
	if !v.Period.Valid() {
		v.Period = PeriodMonth
	}
	if v.RefreshMinutes < 5 || v.RefreshMinutes > 180 || v.RefreshMinutes%5 != 0 {
		v.RefreshMinutes = 15
	}
	s.settings = v
}

func (s *Section) Decode(values map[string]json.RawMessage) error {
	if raw, ok := values[keyEnabled]; ok {
		if err := json.Unmarshal(raw, &s.settings.Enabled); err != nil {
			return fmt.Errorf("%s: %w", keyEnabled, err)
		}
	}
	if raw, ok := values[keyUsername]; ok {
		if err := json.Unmarshal(raw, &s.settings.Username); err != nil {
			return fmt.Errorf("%s: %w", keyUsername, err)
		}
	}
	if raw, ok := values[keyPeriod]; ok {
		var p string
		if err := json.Unmarshal(raw, &p); err != nil {
			return fmt.Errorf("%s: %w", keyPeriod, err)
		}
		s.settings.Period = Period(strings.TrimSpace(p))
	}
	if raw, ok := values[keyRefresh]; ok {
		if err := json.Unmarshal(raw, &s.settings.RefreshMinutes); err != nil {
			return fmt.Errorf("%s: %w", keyRefresh, err)
		}
	}
	s.Set(s.settings)
	return nil
}

func (s *Section) Encode() (map[string]any, error) {
	return map[string]any{
		keyEnabled:  s.settings.Enabled,
		keyUsername: s.settings.Username,
		keyPeriod:   string(s.settings.Period),
		keyRefresh:  s.settings.RefreshMinutes,
	}, nil
}
