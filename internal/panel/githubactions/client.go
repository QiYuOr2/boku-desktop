// 本文件向 GitHub REST API 查询当前账号当月的 GitHub Actions 用量明细与公开仓库名单。
// 只做 HTTP 与错误翻译；数字聚合与配额换算属于 adapter.go。
package githubactions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	contract "boku/internal/contract/githubactions"
	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

const (
	defaultBaseURL    = "https://api.github.com"
	apiVersion        = "2022-11-28"
	acceptHeader      = "application/vnd.github+json"
	minRefreshSeconds = 60
	maxPublicRepoPage = 5
	reposPerPage      = 100
)

// Provider 请求 GitHub 当前用户身份、公开仓库列表与当月 Actions 账单明细。
type Provider struct {
	client  *httpc.Client
	baseURL string
	now     func() time.Time
}

// New 返回访问正式 GitHub API 的 provider。
func New(client *httpc.Client) *Provider {
	return NewWithBaseURL(client, defaultBaseURL)
}

// NewWithBaseURL 返回指向指定地址的 provider，测试用它指向 httptest 服务器。
func NewWithBaseURL(client *httpc.Client, baseURL string) *Provider {
	return &Provider{
		client:  client,
		baseURL: strings.TrimRight(baseURL, "/"),
		now:     func() time.Time { return time.Now().UTC() },
	}
}

func (p *Provider) ID() string { return ProviderID }

func (p *Provider) Descriptor() domain.ProviderDescriptor {
	return domain.ProviderDescriptor{
		ID:                ProviderID,
		DisplayName:       "GitHub Actions",
		CredentialKeys:    []string{TokenCredential},
		DocsURL:           contract.DocsURL,
		UsageURL:          UsageURL,
		Endpoint:          p.baseURL + "/users/{username}/settings/billing/usage",
		MinRefreshSeconds: minRefreshSeconds,
	}
}

type userResponse struct {
	Login string    `json:"login"`
	Plan  *userPlan `json:"plan"`
}

type userPlan struct {
	Name string `json:"name"`
}

type publicRepo struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Private  bool   `json:"private"`
}

// Fetch 先通过 GET /user 确定当前账号 login 与套餐，再查询当月账单明细，
// 并尽力拉取当前账号的公开仓库名单供 adapter 排除公开仓库免费 runner 用量。
func (p *Provider) Fetch(ctx context.Context, creds domain.Credentials) (domain.FetchResult, error) {
	token, err := creds.Secret(TokenCredential)
	if err != nil {
		return domain.FetchResult{}, err
	}
	headers := map[string]string{
		"Authorization":        "Bearer " + token,
		"Accept":               acceptHeader,
		"X-GitHub-Api-Version": apiVersion,
	}

	userRes, err := p.client.GetJSON(ctx, p.baseURL+"/user", headers)
	if err != nil {
		return userRes, err
	}
	var user userResponse
	if err := json.Unmarshal(userRes.Payload, &user); err != nil {
		return domain.FetchResult{}, badResponse(userRes, "the user endpoint did not return JSON: %v", err)
	}
	login := strings.TrimSpace(user.Login)
	if login == "" {
		return domain.FetchResult{}, badResponse(userRes, "the user endpoint returned no login")
	}

	now := p.now().UTC()
	query := url.Values{}
	query.Set("year", strconv.Itoa(now.Year()))
	query.Set("month", strconv.Itoa(int(now.Month())))
	usageURL := fmt.Sprintf("%s/users/%s/settings/billing/usage?%s",
		p.baseURL, url.PathEscape(login), query.Encode())

	result, err := p.client.GetJSON(ctx, usageURL, headers)
	if err != nil {
		// GitHub 在 token 缺少 Plan(read) 或 user scope 时对账单接口返回 404，而非 403。
		var bad *domain.BadResponseError
		if errors.As(err, &bad) && bad.HTTPStatus == 404 {
			return domain.FetchResult{}, fmt.Errorf("%w: token lacks Plan (read) or user billing permission", domain.ErrProviderUnauthorized)
		}
		return result, err
	}

	result.ProviderID = ProviderID
	result.FetchedAt = now

	planName := ""
	if user.Plan != nil {
		planName = strings.TrimSpace(user.Plan.Name)
	}
	publicRepos := p.fetchPublicRepos(ctx, login, headers)

	if planName != "" || len(publicRepos) > 0 {
		merged, mergeErr := attachMetadata(result.Payload, planName, publicRepos)
		if mergeErr != nil {
			return domain.FetchResult{}, badResponse(result, "the billing usage report is not a JSON object: %v", mergeErr)
		}
		result.Payload = merged
	}
	return result, nil
}

// fetchPublicRepos 尽力查询该用户的公开仓库名；失败时不阻断主账单刷新。
func (p *Provider) fetchPublicRepos(ctx context.Context, login string, headers map[string]string) []string {
	var names []string
	seen := make(map[string]struct{})
	add := func(raw string) {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return
		}
		lower := strings.ToLower(trimmed)
		if _, ok := seen[lower]; ok {
			return
		}
		seen[lower] = struct{}{}
		names = append(names, trimmed)
	}

	for page := 1; page <= maxPublicRepoPage; page++ {
		repoURL := fmt.Sprintf("%s/users/%s/repos?type=owner&per_page=%d&page=%d",
			p.baseURL, url.PathEscape(login), reposPerPage, page)
		res, err := p.client.GetJSON(ctx, repoURL, headers)
		if err != nil {
			break
		}
		var repos []publicRepo
		if err := json.Unmarshal(res.Payload, &repos); err != nil {
			break
		}
		for _, repo := range repos {
			if repo.Private {
				continue
			}
			add(repo.Name)
			add(repo.FullName)
		}
		if len(repos) < reposPerPage {
			break
		}
	}
	return names
}

func attachMetadata(raw []byte, plan string, publicRepos []string) ([]byte, error) {
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if plan != "" {
		encoded, err := json.Marshal(plan)
		if err != nil {
			return nil, err
		}
		body["plan"] = encoded
	}
	if len(publicRepos) > 0 {
		encoded, err := json.Marshal(publicRepos)
		if err != nil {
			return nil, err
		}
		body["publicRepos"] = encoded
	}
	return json.Marshal(body)
}

var _ domain.Provider = (*Provider)(nil)
