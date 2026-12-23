// 本文件是面板功能在 settings.json 中的一侧：用户关闭了哪些可选面板，以及 CLI 面板的可选自定义路径。
package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// keyPanels 是存储开关选择所用的设置键。
const keyPanels = "panels"

// keyPanelCLIPaths 保存基于本机 CLI 的面板（如 Antigravity）可选自定义可执行文件路径，缺省表示自动扫描。
const keyPanelCLIPaths = "panelCLIPaths"

// sectionName 是错误信息中称呼本功能设置的名字。
const sectionName = "panel"

type StoreSettings interface {
	Load(ctx context.Context) error
	Update(ctx context.Context, section string, change func() error) error
}

type Section struct {
	choices  map[string]bool
	cliPaths map[string]string
}

func NewSection() *Section { return &Section{} }

func (s *Section) Name() string { return sectionName }

func (s *Section) On(panelID string) bool {
	on, chosen := s.choices[strings.TrimSpace(panelID)]
	return !chosen || on
}

func (s *Section) Choices() map[string]bool {
	if len(s.choices) == 0 {
		return nil
	}
	copied := make(map[string]bool, len(s.choices))
	for id, on := range s.choices {
		copied[id] = on
	}
	return copied
}

func (s *Section) Set(panelID string, on bool) {
	id := strings.TrimSpace(panelID)
	if id == "" {
		return
	}
	choices := s.Choices()
	if choices == nil {
		choices = make(map[string]bool, 1)
	}
	choices[id] = on
	s.choices = choices
}

// CLIPath 返回某个 provider 已保存的自定义 CLI 路径（空串表示自动扫描）。
func (s *Section) CLIPath(providerID string) string {
	return strings.TrimSpace(s.cliPaths[strings.TrimSpace(providerID)])
}

// CLIPaths 返回所有已配置的自定义 CLI 路径副本。
func (s *Section) CLIPaths() map[string]string {
	if len(s.cliPaths) == 0 {
		return nil
	}
	copied := make(map[string]string, len(s.cliPaths))
	for id, p := range s.cliPaths {
		copied[id] = p
	}
	return copied
}

// SetCLIPath 记录或清除某个 provider 的自定义 CLI 路径。
func (s *Section) SetCLIPath(providerID, path string) {
	id := strings.TrimSpace(providerID)
	if id == "" {
		return
	}
	cleaned := strings.Trim(strings.TrimSpace(path), `"'`)
	paths := s.CLIPaths()
	if cleaned == "" {
		if paths != nil {
			delete(paths, id)
		}
		if len(paths) == 0 {
			s.cliPaths = nil
			return
		}
		s.cliPaths = paths
		return
	}
	if paths == nil {
		paths = make(map[string]string, 1)
	}
	paths[id] = cleaned
	s.cliPaths = paths
}

func (s *Section) Decode(values map[string]json.RawMessage) error {
	if raw, present := values[keyPanels]; present {
		var choices map[string]bool
		if err := json.Unmarshal(raw, &choices); err != nil {
			return fmt.Errorf("%s: %w", keyPanels, err)
		}
		if len(choices) == 0 {
			s.choices = nil
		} else {
			s.choices = choices
		}
	}
	if raw, present := values[keyPanelCLIPaths]; present {
		var paths map[string]string
		if err := json.Unmarshal(raw, &paths); err != nil {
			return fmt.Errorf("%s: %w", keyPanelCLIPaths, err)
		}
		cleaned := make(map[string]string, len(paths))
		for id, p := range paths {
			id = strings.TrimSpace(id)
			p = strings.Trim(strings.TrimSpace(p), `"'`)
			if id != "" && p != "" {
				cleaned[id] = p
			}
		}
		if len(cleaned) == 0 {
			s.cliPaths = nil
		} else {
			s.cliPaths = cleaned
		}
	}
	return nil
}

func (s *Section) Encode() (map[string]any, error) {
	out := make(map[string]any)
	if choices := s.Choices(); choices != nil {
		out[keyPanels] = choices
	}
	if paths := s.CLIPaths(); paths != nil {
		out[keyPanelCLIPaths] = paths
	}
	return out, nil
}
