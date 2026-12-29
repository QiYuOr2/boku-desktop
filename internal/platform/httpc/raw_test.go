package httpc

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"boku/internal/domain"
)

func TestRawReturnsNon2xxBodyAndHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("X-Custom") != "ok" {
			t.Errorf("X-Custom = %q", r.Header.Get("X-Custom"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":"device_revoked"}}`))
	}))
	defer server.Close()

	client := New(Options{HTTPClient: server.Client()})
	resp, err := client.Raw(context.Background(), http.MethodPost, server.URL, map[string]string{"X-Custom": "ok"}, []byte(`{}`), RawOptions{})
	if err != nil {
		t.Fatalf("Raw: %v", err)
	}
	if resp.Status != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.Status)
	}
	if !strings.Contains(resp.Headers["content-type"], "application/json") {
		t.Errorf("content-type = %q", resp.Headers["content-type"])
	}
	if !strings.Contains(string(resp.Body), "device_revoked") {
		t.Errorf("body = %q", string(resp.Body))
	}
}

func TestRawEnforcesMaxRedirectsAndMaxBytes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/big":
			_, _ = w.Write([]byte("1234567890"))
		}
	}))
	defer server.Close()

	client := New(Options{HTTPClient: server.Client()})
	if _, err := client.Raw(context.Background(), http.MethodGet, server.URL+"/loop", nil, nil, RawOptions{MaxRedirects: 3}); err == nil {
		t.Fatal("expected redirect limit error")
	}
	if _, err := client.Raw(context.Background(), http.MethodGet, server.URL+"/big", nil, nil, RawOptions{MaxBytes: 5}); !errors.Is(err, domain.ErrProviderBadResponse) {
		t.Fatalf("oversize err = %v, want ErrProviderBadResponse", err)
	}
}

func TestRawExactHeadersSkipsDefaultUserAgent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua == "BokuTest" {
			t.Errorf("unexpected custom default User-Agent: %q", ua)
		}
		if r.ContentLength != 4 {
			t.Errorf("ContentLength = %d, want 4", r.ContentLength)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := New(Options{HTTPClient: server.Client(), UserAgent: "BokuTest"})
	resp, err := client.Raw(context.Background(), http.MethodPut, server.URL, map[string]string{
		"Content-Length": "4",
		"Content-Type":   "image/jpeg",
	}, []byte("abcd"), RawOptions{ExactHeaders: true})
	if err != nil {
		t.Fatalf("Raw: %v", err)
	}
	if resp.Status != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Status)
	}
}

func TestRawReportsUploadAndDownloadProgress(t *testing.T) {
	payload := []byte(strings.Repeat("x", 96*1024))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf [4096]byte
		total := 0
		for {
			n, err := r.Body.Read(buf[:])
			total += n
			if err != nil {
				break
			}
		}
		if total != len(payload) {
			t.Errorf("server received %d bytes, want %d", total, len(payload))
		}
		w.Header().Set("Content-Length", "98304")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	var upLast, upTotal int64
	var downLast, downTotal int64
	upCalls, downCalls := 0, 0
	client := New(Options{HTTPClient: server.Client()})
	resp, err := client.Raw(context.Background(), http.MethodPut, server.URL, nil, payload, RawOptions{
		OnUploadProgress: func(done, total int64) {
			if done < upLast {
				t.Errorf("upload progress regressed: %d < %d", done, upLast)
			}
			upLast, upTotal = done, total
			upCalls++
		},
		OnDownloadProgress: func(done, total int64) {
			if done < downLast {
				t.Errorf("download progress regressed: %d < %d", done, downLast)
			}
			downLast, downTotal = done, total
			downCalls++
		},
	})
	if err != nil {
		t.Fatalf("Raw: %v", err)
	}
	if len(resp.Body) != len(payload) {
		t.Fatalf("resp body = %d bytes, want %d", len(resp.Body), len(payload))
	}
	if upCalls < 2 || upLast != int64(len(payload)) || upTotal != int64(len(payload)) {
		t.Fatalf("upload progress: calls=%d done=%d total=%d", upCalls, upLast, upTotal)
	}
	if downCalls < 2 || downLast != int64(len(payload)) || downTotal != int64(len(payload)) {
		t.Fatalf("download progress: calls=%d done=%d total=%d", downCalls, downLast, downTotal)
	}
}
