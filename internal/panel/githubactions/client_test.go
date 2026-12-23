package githubactions_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"boku/internal/domain"
	"boku/internal/panel/githubactions"
	"boku/internal/platform/httpc"
)

func TestClientFetchesUserUsageAndPublicRepos(t *testing.T) {
	var sawUsage, sawRepos bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/user":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"login":"octocat","plan":{"name":"free"}}`))
		case "/users/octocat/settings/billing/usage":
			sawUsage = true
			if r.URL.Query().Get("year") == "" || r.URL.Query().Get("month") == "" {
				t.Errorf("missing year/month query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"usageItems":[{"product":"Actions","sku":"Actions Linux","unitType":"Minutes","repositoryName":"boku","date":"2026-12-21T00:00:00Z","quantity":100,"pricePerUnit":0.006,"discountAmount":0.6,"grossAmount":0.6,"netAmount":0}]}`))
		case "/users/octocat/repos":
			sawRepos = true
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"name":"boku-desktop","full_name":"octocat/boku-desktop","private":false},{"name":"boku","full_name":"octocat/boku","private":true}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	provider := githubactions.NewWithBaseURL(httpc.New(httpc.Options{UserAgent: "Boku/test"}), server.URL)
	creds := domain.Credentials{
		ProviderID: githubactions.ProviderID,
		Secrets:    map[string]string{githubactions.TokenCredential: "test-token"},
	}

	res, err := provider.Fetch(context.Background(), creds)
	if err != nil {
		t.Fatalf("Fetch returned error: %v", err)
	}
	if !sawUsage || !sawRepos {
		t.Fatalf("expected both usage (%v) and repos (%v) endpoints to be called", sawUsage, sawRepos)
	}

	var merged struct {
		Plan        string   `json:"plan"`
		PublicRepos []string `json:"publicRepos"`
	}
	if err := json.Unmarshal(res.Payload, &merged); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if merged.Plan != "free" {
		t.Errorf("plan = %q, want free", merged.Plan)
	}
	if len(merged.PublicRepos) != 2 || merged.PublicRepos[0] != "boku-desktop" {
		t.Errorf("publicRepos = %v, want public repo only", merged.PublicRepos)
	}
}

func TestClientTranslatesBilling404ToUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"login":"octocat"}`))
		case "/users/octocat/settings/billing/usage":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	provider := githubactions.NewWithBaseURL(httpc.New(httpc.Options{UserAgent: "Boku/test"}), server.URL)
	creds := domain.Credentials{
		ProviderID: githubactions.ProviderID,
		Secrets:    map[string]string{githubactions.TokenCredential: "test-token"},
	}
	_, err := provider.Fetch(context.Background(), creds)
	if !errors.Is(err, domain.ErrProviderUnauthorized) {
		t.Fatalf("Fetch err = %v, want ErrProviderUnauthorized", err)
	}
}
