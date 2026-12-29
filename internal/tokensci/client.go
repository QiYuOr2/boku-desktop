package tokensci

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	contract "boku/internal/contract/tokensci"
	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

// Client 经由内部统一 httpc 代理客户端调用 Tokens.ci 只读接口。
type Client struct {
	http    *httpc.Client
	baseURL string
}

func NewClient(httpClient *httpc.Client, baseURL string) *Client {
	if httpClient == nil {
		httpClient = httpc.New(httpc.Options{})
	}
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = contract.BaseURL
	}
	return &Client{http: httpClient, baseURL: base}
}

// FetchDaily 拉取指定 GitHub 用户的全部活跃日用量；readToken 为空时按公开账号查询，非空时附带 Bearer 令牌。
func (c *Client) FetchDaily(ctx context.Context, username, readToken string) (Dataset, error) {
	user := strings.TrimSpace(username)
	if user == "" {
		return Dataset{}, fmt.Errorf("%w: tokens.ci username is empty", domain.ErrCredentialMissing)
	}
	endpoint := c.baseURL + "/api/v1/users/" + url.PathEscape(user) + "/daily?period=all"
	headers := map[string]string{
		"Accept": "application/json",
	}
	if tok := strings.TrimSpace(readToken); tok != "" {
		headers["Authorization"] = "Bearer " + tok
	}
	res, err := c.http.GetBytes(ctx, endpoint, headers)
	if err != nil {
		return Dataset{}, err
	}
	return ParseDailyResponse(res.Payload, endpoint, res.HTTPStatus, time.Now().UTC())
}

// FetchModels 拉取指定 GitHub 用户的全量模型消耗分布。
func (c *Client) FetchModels(ctx context.Context, username, readToken string) ([]ModelUsage, error) {
	user := strings.TrimSpace(username)
	if user == "" {
		return nil, fmt.Errorf("%w: tokens.ci username is empty", domain.ErrCredentialMissing)
	}
	endpoint := c.baseURL + "/api/v1/users/" + url.PathEscape(user) + "/models?period=all"
	headers := map[string]string{
		"Accept": "application/json",
	}
	if tok := strings.TrimSpace(readToken); tok != "" {
		headers["Authorization"] = "Bearer " + tok
	}
	res, err := c.http.GetBytes(ctx, endpoint, headers)
	if err != nil {
		return nil, err
	}
	return ParseModelsResponse(res.Payload, endpoint, res.HTTPStatus)
}
