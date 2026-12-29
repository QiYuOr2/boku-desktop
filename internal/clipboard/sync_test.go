package clipboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/platform/httpc"
)

type stubSecretStore struct {
	values map[string]string
}

func (s stubSecretStore) Get(_ context.Context, key string) (domain.Secret, error) {
	v, ok := s.values[key]
	if !ok {
		return domain.Secret{}, domain.ErrSecretNotFound
	}
	return domain.Secret{Name: key, Value: []byte(v)}, nil
}
func (s stubSecretStore) Put(context.Context, string, []byte, domain.SecretMeta) error { return nil }
func (s stubSecretStore) Delete(context.Context, string) error                         { return nil }
func (s stubSecretStore) List(context.Context) ([]string, error)                       { return nil, nil }
func (s stubSecretStore) Meta(context.Context, string) (domain.SecretMeta, error) {
	return domain.SecretMeta{}, nil
}
func (s stubSecretStore) Unlock(context.Context, string) error { return nil }
func (s stubSecretStore) Lock()                                {}
func (s stubSecretStore) Unlocked() bool                       { return true }

func TestCloudSyncPushAndPullTextAndImage(t *testing.T) {
	pngBytes := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3, 4}
	sum := sha256.Sum256(pngBytes)
	pngSHA := hex.EncodeToString(sum[:])

	var uploadedBlob []byte
	var completedID string
	var storedItems []wireClipboardItem

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/clipboard/items":
			if r.Header.Get("Authorization") != "Bearer bkd_test" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			var req wireClipboardCreateRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			item := wireClipboardItem{
				ID:          req.ID,
				Kind:        req.Kind,
				ContentHash: req.ContentHash,
				Text:        req.Text,
				Display:     req.Display,
				Image:       req.Image,
				CopiedAt:    req.CopiedAt,
				ExpiresAt:   req.CopiedAt.Add(7 * 24 * time.Hour),
			}
			if req.Kind == "image" {
				storedItems = append(storedItems, item)
				_ = json.NewEncoder(w).Encode(wireClipboardCreateResponse{
					Status: "upload_required",
					Item:   item,
					Upload: &wireSignedUpload{
						URL:       srv.URL + "/r2/upload",
						Method:    "PUT",
						Headers:   map[string]string{"Content-Type": "image/png"},
						ExpiresAt: time.Now().Add(15 * time.Minute),
					},
				})
				return
			}
			storedItems = append(storedItems, item)
			_ = json.NewEncoder(w).Encode(wireClipboardCreateResponse{Status: "ready", Item: item})

		case r.Method == "PUT" && r.URL.Path == "/r2/upload":
			data, _ := io.ReadAll(r.Body)
			uploadedBlob = data
			w.WriteHeader(http.StatusOK)

		case r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/complete"):
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/clipboard/items/"), "/")
			completedID = parts[0]
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))

		case r.Method == "GET" && r.URL.Path == "/v1/clipboard/items":
			_ = json.NewEncoder(w).Encode(wireClipboardItemsResponse{Items: storedItems})

		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/image-url"):
			_ = json.NewEncoder(w).Encode(wireClipboardImageURLResponse{
				ItemID:    completedID,
				URL:       srv.URL + "/r2/download",
				ExpiresAt: time.Now().Add(10 * time.Minute),
				SHA256:    pngSHA,
				Size:      int64(len(pngBytes)),
				MimeType:  "image/png",
			})

		case r.Method == "GET" && r.URL.Path == "/r2/download":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(uploadedBlob)

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := httpc.New(httpc.Options{HTTPClient: srv.Client()})
	cs := NewCloudSync(
		func() (string, bool) { return srv.URL, true },
		stubSecretStore{values: map[string]string{syncDeviceCredentialKey: "bkd_test"}},
		client,
		client,
	)

	// 1. Push text
	textEntry := domain.ClipboardEntry{
		ID:          "0196a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b",
		Kind:        domain.ClipKindURL,
		Content:     "https://boku.example",
		Display:     "https://boku.example",
		ContentHash: "h-url",
		CopiedAt:    time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC),
	}
	if err := cs.PushEntry(context.Background(), textEntry, nil); err != nil {
		t.Fatalf("push text: %v", err)
	}

	// 2. Push image (presign -> PUT -> complete)
	imgEntry := domain.ClipboardEntry{
		ID:          "0196a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5c",
		Kind:        domain.ClipKindImage,
		Display:     "图片",
		ContentHash: "img:" + pngSHA,
		ImageRef:    pngSHA,
		ImageBytes:  len(pngBytes),
		CopiedAt:    time.Date(2026, 12, 28, 10, 5, 0, 0, time.UTC),
	}
	if err := cs.PushEntry(context.Background(), imgEntry, pngBytes); err != nil {
		t.Fatalf("push image: %v", err)
	}
	if completedID != imgEntry.ID || len(uploadedBlob) != len(pngBytes) {
		t.Fatalf("image upload incomplete: completedID=%q blobLen=%d", completedID, len(uploadedBlob))
	}

	// 3. Reject local file path push
	if err := cs.PushEntry(context.Background(), domain.ClipboardEntry{Kind: domain.ClipKindFile, Files: []string{"C:\\a.txt"}}, nil); err == nil {
		t.Fatal("expected error pushing local file list")
	}

	// 4. Pull both items and verify image bytes downloaded & verified.
	entries, images, err := cs.Pull(context.Background(), 30, nil)
	if err != nil {
		t.Fatalf("pull: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("pulled %d entries, want 2", len(entries))
	}
	if got := images[pngSHA]; len(got) != len(pngBytes) {
		t.Fatalf("downloaded image bytes len = %d, want %d", len(got), len(pngBytes))
	}
}

func TestCloudSyncPullIgnores404FromLegacyServer(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer ts.Close()

	secrets := stubSecretStore{values: map[string]string{
		syncDeviceCredentialKey: `{"deviceId":"d1","deviceToken":"tok"}`,
	}}
	rawClient := httpc.New(httpc.Options{HTTPClient: ts.Client()})
	cs := NewCloudSync(func() (string, bool) { return ts.URL, true }, secrets, rawClient, nil)

	entries, images, err := cs.Pull(context.Background(), 10, nil)
	if err != nil {
		t.Fatalf("Pull on 404 = %v, want nil", err)
	}
	if len(entries) != 0 || len(images) != 0 {
		t.Fatalf("Pull on 404 returned entries=%d images=%d, want empty", len(entries), len(images))
	}
}

func TestCloudSyncProgressMaxItemsAndPrune(t *testing.T) {
	pngBytes := append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, make([]byte, 64*1024)...)
	sum := sha256.Sum256(pngBytes)
	pngSHA := hex.EncodeToString(sum[:])

	var gotCreateMaxItems int
	var gotCompleteMaxItems string
	var gotPruneMaxItems int
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/clipboard/items":
			var req wireClipboardCreateRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			gotCreateMaxItems = req.MaxItems
			_ = json.NewEncoder(w).Encode(wireClipboardCreateResponse{
				Status: "upload_required",
				Item: wireClipboardItem{
					ID:          req.ID,
					Kind:        req.Kind,
					ContentHash: req.ContentHash,
					Image:       req.Image,
					CopiedAt:    req.CopiedAt,
					ExpiresAt:   req.CopiedAt.Add(7 * 24 * time.Hour),
				},
				Upload: &wireSignedUpload{
					URL:       srv.URL + "/r2/upload",
					Method:    "PUT",
					Headers:   map[string]string{"Content-Type": "image/png"},
					ExpiresAt: time.Now().Add(15 * time.Minute),
				},
			})
		case r.Method == "PUT" && r.URL.Path == "/r2/upload":
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		case r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/complete"):
			gotCompleteMaxItems = r.URL.Query().Get("maxItems")
			_, _ = w.Write([]byte(`{}`))
		case r.Method == "POST" && r.URL.Path == "/v1/clipboard/prune":
			var req wireClipboardPruneRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			gotPruneMaxItems = req.MaxItems
			_, _ = w.Write([]byte(`{"deleted":2}`))
		case r.Method == "GET" && r.URL.Path == "/v1/clipboard/items":
			_ = json.NewEncoder(w).Encode(wireClipboardItemsResponse{
				Items: []wireClipboardItem{{
					ID:          "0196a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5c",
					Kind:        "image",
					ContentHash: "img:" + pngSHA,
					Image:       &wireClipboardImageMeta{SHA256: pngSHA, Size: int64(len(pngBytes)), MimeType: "image/png"},
					CopiedAt:    time.Date(2026, 12, 28, 10, 5, 0, 0, time.UTC),
					ExpiresAt:   time.Date(2027, 1, 4, 10, 5, 0, 0, time.UTC),
				}},
			})
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/image-url"):
			_ = json.NewEncoder(w).Encode(wireClipboardImageURLResponse{
				ItemID:    "0196a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5c",
				URL:       srv.URL + "/r2/download",
				ExpiresAt: time.Now().Add(10 * time.Minute),
				SHA256:    pngSHA,
				Size:      int64(len(pngBytes)),
				MimeType:  "image/png",
			})
		case r.Method == "GET" && r.URL.Path == "/r2/download":
			_, _ = w.Write(pngBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := httpc.New(httpc.Options{HTTPClient: srv.Client()})
	cs := NewCloudSync(
		func() (string, bool) { return srv.URL, true },
		stubSecretStore{values: map[string]string{syncDeviceCredentialKey: "bkd_test"}},
		client,
		nil,
	)

	var upDone, upTotal int64
	imgEntry := domain.ClipboardEntry{
		ID:          "0196a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5c",
		Kind:        domain.ClipKindImage,
		Display:     "图片",
		ContentHash: "img:" + pngSHA,
		ImageRef:    pngSHA,
		ImageBytes:  len(pngBytes),
		CopiedAt:    time.Date(2026, 12, 28, 10, 5, 0, 0, time.UTC),
	}
	if err := cs.PushEntryWithOptions(context.Background(), imgEntry, pngBytes, 10, func(done, total int64) {
		upDone, upTotal = done, total
	}); err != nil {
		t.Fatalf("PushEntryWithOptions: %v", err)
	}
	if gotCreateMaxItems != 10 || gotCompleteMaxItems != "10" {
		t.Fatalf("maxItems create=%d complete=%q, want 10", gotCreateMaxItems, gotCompleteMaxItems)
	}
	if upDone != int64(len(pngBytes)) || upTotal != int64(len(pngBytes)) {
		t.Fatalf("upload progress = %d/%d, want %d", upDone, upTotal, len(pngBytes))
	}

	if err := cs.Prune(context.Background(), 30); err != nil {
		t.Fatalf("Prune: %v", err)
	}
	if gotPruneMaxItems != 30 {
		t.Fatalf("prune maxItems = %d, want 30", gotPruneMaxItems)
	}

	var dlDone, dlTotal int64
	entries, images, err := cs.PullWithProgress(context.Background(), 10, nil, func(done, total int64) {
		dlDone, dlTotal = done, total
	})
	if err != nil || len(entries) != 1 || len(images[pngSHA]) != len(pngBytes) {
		t.Fatalf("PullWithProgress: err=%v entries=%d", err, len(entries))
	}
	if dlDone != int64(len(pngBytes)) || dlTotal != int64(len(pngBytes)) {
		t.Fatalf("download progress = %d/%d, want %d", dlDone, dlTotal, len(pngBytes))
	}
}
