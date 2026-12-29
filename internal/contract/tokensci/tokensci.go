// Package tokensci 定义 Tokens.ci 跨端共享的数据源身份与凭据键名。
package tokensci

import "net/url"

const (
	ProviderID          = "tokensci"
	ReadTokenCredential = "readToken"
	BaseURL             = "https://tokens.ci"
	DocsURL             = "https://tokens.ci/zh-CN/docs"
)

// ProfileURL 返回公开用户的 Tokens.ci 主页地址。
func ProfileURL(username string) string {
	if username == "" {
		return BaseURL
	}
	return BaseURL + "/u/" + url.PathEscape(username)
}
