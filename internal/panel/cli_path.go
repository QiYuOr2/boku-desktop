package panel

import (
	"context"
	"fmt"
	"strings"

	"boku/internal/domain"
)

// CLIPathSource 是可选接口，供依赖本机 CLI 工具的 CredentialSource 暴露路径扫描与自定义路径配置。
type CLIPathSource interface {
	CLIPath() string
	SetCLIPath(path string)
	ResolvedCLIPath() (string, bool)
	ResetCLICooldown()
}

func (p *Panels) cliPathSource(providerID string) (CLIPathSource, bool) {
	src, ok := p.sources[providerID]
	if !ok {
		return nil, false
	}
	cli, ok := src.(CLIPathSource)
	return cli, ok
}

// HasCLIPath 报告该 provider 是否支持 CLI 路径扫描与自定义路径设置。
func (p *Panels) HasCLIPath(providerID string) bool {
	_, ok := p.cliPathSource(providerID)
	return ok
}

// CLIPath 返回该 provider 当前已配置的自定义路径以及解析/扫描到的实际可执行文件路径。
func (p *Panels) CLIPath(providerID string) (custom string, resolved string, ok bool) {
	cli, exists := p.cliPathSource(providerID)
	if !exists {
		return "", "", false
	}
	resolved, ok = cli.ResolvedCLIPath()
	return cli.CLIPath(), resolved, ok
}

// SetCLIPath 持久化某个 provider 的自定义 CLI 路径（留空恢复自动扫描），并立刻重新解析与重置冷却。
func (p *Panels) SetCLIPath(ctx context.Context, providerID, path string) (string, bool, error) {
	cli, exists := p.cliPathSource(providerID)
	if !exists {
		return "", false, fmt.Errorf("%w: provider %s does not support CLI path configuration", domain.ErrInvalidArgument, providerID)
	}
	cleaned := strings.Trim(strings.TrimSpace(path), `"'`)
	var saveErr error
	if p.saver != nil {
		saveErr = p.saver.Update(ctx, sectionName, func() error {
			p.section.SetCLIPath(providerID, cleaned)
			return nil
		})
	} else {
		p.section.SetCLIPath(providerID, cleaned)
	}
	cli.SetCLIPath(cleaned)
	resolved, ok := cli.ResolvedCLIPath()
	return resolved, ok, saveErr
}

// ScanCLIPath 触发重新扫描并重置冷却退避，返回最新检测到的 CLI 路径。
func (p *Panels) ScanCLIPath(providerID string) (string, bool) {
	cli, exists := p.cliPathSource(providerID)
	if !exists {
		return "", false
	}
	cli.ResetCLICooldown()
	return cli.ResolvedCLIPath()
}

func (p *Panels) applySavedCLIPaths() {
	for providerID, saved := range p.section.CLIPaths() {
		if cli, ok := p.cliPathSource(providerID); ok {
			cli.SetCLIPath(saved)
		}
	}
}
