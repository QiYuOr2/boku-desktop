package githubactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

func TestProviderFetchSuccess(t *testing.T) {
	var seenUserAuth, seenSummaryPath, seenSummaryQuery, seenVersion string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user":
			seenUserAuth = r.Header.Get("Authorization")
			seenVersion = r.Header.Get("X-GitHub-Api-Version")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"login":"octocat","plan":{"name":"pro"}}`))
		case "/users/octocat/settings/billing/usage/summary":
			seenSummaryPath = r.URL.Path
			seenSummaryQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"timePeriod":{"year":2026,"month":12},"user":"octocat","usageItems":[{"product":"Actions","sku":"actions_linux","unitType":"minutes","grossQuantity":600,"netAmount":0}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	provider := NewWithBaseURL(httpc.NewDirect(httpc.Options{}), server.URL)
	fixedNow := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	provider.now = func() time.Time { return fixedNow }

	creds := domain.Credentials{
		ProviderID: ProviderID,
		Secrets:    map[string]string{TokenCredential: "github_pat_fake_test_value"},
	}
	res, err := provider.Fetch(context.Background(), creds)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if seenUserAuth != "Bearer github_pat_fake_test_value" {
		t.Fatalf("Authorization = %q, want Bearer token", seenUserAuth)
	}
	if seenVersion != apiVersion {
		t.Fatalf("X-GitHub-Api-Version = %q, want %q", seenVersion, apiVersion)
	}
	if seenSummaryPath != "/users/octocat/settings/billing/usage/summary" {
		t.Fatalf("summary path = %q", seenSummaryPath)
	}
	if !strings.Contains(seenSummaryQuery, "product=actions") || !strings.Contains(seenSummaryQuery, "year=2026") || !strings.Contains(seenSummaryQuery, "month=12") {
		t.Fatalf("summary query = %q", seenSummaryQuery)
	}
	if !res.FetchedAt.Equal(fixedNow) {
		t.Fatalf("FetchedAt = %v, want %v", res.FetchedAt, fixedNow)
	}
	var merged map[string]any
	if err := json.Unmarshal(res.Payload, &merged); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if merged["plan"] != "pro" {
		t.Fatalf("merged plan = %v, want pro", merged["plan"])
	}
}

func TestProviderFetchErrors(t *testing.T) {
	t.Run("missing credential", func(t *testing.T) {
		provider := NewWithBaseURL(httpc.NewDirect(httpc.Options{}), "http://127.0.0.1:1")
		_, err := provider.Fetch(context.Background(), domain.Credentials{ProviderID: ProviderID})
		if !errors.Is(err, domain.ErrCredentialMissing) {
			t.Fatalf("err = %v, want ErrCredentialMissing", err)
		}
	})

	t.Run("billing 404 maps to unauthorized", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/user" {
				_, _ = w.Write([]byte(`{"login":"octocat"}`))
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		}))
		defer server.Close()

		provider := NewWithBaseURL(httpc.NewDirect(httpc.Options{}), server.URL)
		creds := domain.Credentials{
			ProviderID: ProviderID,
			Secrets:    map[string]string{TokenCredential: "github_pat_missing_plan_scope"},
		}
		_, err := provider.Fetch(context.Background(), creds)
		if !errors.Is(err, domain.ErrProviderUnauthorized) {
			t.Fatalf("err = %v, want ErrProviderUnauthorized", err)
		}
	})

	t.Run("empty login maps to bad response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"login":""}`))
		}))
		defer server.Close()

		provider := NewWithBaseURL(httpc.NewDirect(httpc.Options{}), server.URL)
		creds := domain.Credentials{
			ProviderID: ProviderID,
			Secrets:    map[string]string{TokenCredential: "github_pat_fake"},
		}
		_, err := provider.Fetch(context.Background(), creds)
		if !errors.Is(err, domain.ErrProviderBadResponse) {
			t.Fatalf("err = %v, want ErrProviderBadResponse", err)
		}
	})
}
