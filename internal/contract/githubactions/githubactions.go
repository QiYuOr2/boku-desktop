// Package githubactions 定义 GitHub Actions 额度数据源的身份：注册名、凭据 key 名和申请页。
package githubactions

// ProviderID 是 GitHub Actions 额度面板注册的 provider id。
const ProviderID = "github_actions"

// TokenCredential 是凭据 key（不含 provider 前缀）：存储里保存为
// CredentialKey(ProviderID, TokenCredential)，即 "github_actions.token"。
const TokenCredential = "token"

// DocsURL 是用户创建 Fine-grained Personal Access Token 的页面（仅需 Plan 只读权限）。
const DocsURL = "https://github.com/settings/personal-access-tokens/new"
