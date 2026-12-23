// Package antigravity 定义 Antigravity（agy CLI）额度数据源的身份常量与文档地址。
package antigravity

const (
	ProviderID   = "antigravity"
	DocsURL      = "https://antigravity.google/docs/cli/reference"
	UsageURL     = "https://antigravity.google/docs/plans"
	Endpoint     = "agy --output-format json --print /usage"
	LoginCommand = "agy login"

	// ExecutableSetting 通过非敏感 settings 传递已定位的 agy 可执行文件路径，不涉及凭据。
	ExecutableSetting = "executable"
)
