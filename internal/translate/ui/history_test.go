package ui

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/translate"
)

func TestQRRecognitionRecordsHistoryOnSuccessOnly(t *testing.T) {
	qrStore := translate.NewQRHistoryStore(filepath.Join(t.TempDir(), translate.QRHistoryFileName), nil)

	state, _, card := qrState(t)
	state.qrHistory = qrStore
	state.screenshot = &testScreenshot{png: qrPNG(t)}
	state.qrDecode = func([]byte) (string, error) { return "https://example.com/qr", nil }

	state.startQRRecognition()
	select {
	case <-card.shown:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for QR card")
	}

	entries, err := qrStore.List()
	if err != nil {
		t.Fatalf("qrStore.List: %v", err)
	}
	if len(entries) != 1 || entries[0].Text != "https://example.com/qr" {
		t.Fatalf("got entries %+v, want single QR record", entries)
	}

	// 空文本或未识别到二维码不应写入记录。
	emptyState, _, emptyCard := qrState(t)
	emptyState.qrHistory = qrStore
	emptyState.screenshot = &testScreenshot{png: qrPNG(t)}
	emptyState.qrDecode = func([]byte) (string, error) { return "", nil }
	emptyState.startQRRecognition()
	select {
	case <-emptyCard.shown:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for empty QR card")
	}

	entries, err = qrStore.List()
	if err != nil {
		t.Fatalf("qrStore.List after empty: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("len(entries) = %d, want 1", len(entries))
	}
}

func TestHistoryFilteringAndTwoStepDeletion(t *testing.T) {
	dir := t.TempDir()
	trStore := translate.NewHistoryStore(filepath.Join(dir, translate.HistoryFileName), nil)
	first, err := trStore.Record(translate.HistoryKindText, translate.Result{
		SourceText:     "hello world",
		TranslatedText: "你好世界",
		SourceLang:     domain.LangEnglish,
		TargetLang:     domain.LangChinese,
		ProviderName:   "DeepSeek",
		At:             time.Date(2026, 12, 3, 2, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Record first: %v", err)
	}
	second, err := trStore.Record(translate.HistoryKindImage, translate.Result{
		SourceText:     "コンパイラ",
		TranslatedText: "编译器",
		SourceLang:     domain.LangJapanese,
		TargetLang:     domain.LangChinese,
		ProviderName:   "B站",
		At:             time.Date(2026, 12, 3, 2, 1, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Record second: %v", err)
	}

	reg := translate.NewRegistry()
	service, err := translate.NewTranslate(translate.TranslateOptions{
		Translators: reg,
		Secrets:     &fakeSecretStore{},
		History:     trStore,
	})
	if err != nil {
		t.Fatalf("NewTranslate: %v", err)
	}

	qrStore := translate.NewQRHistoryStore(filepath.Join(dir, translate.QRHistoryFileName), nil)
	qr1, err := qrStore.Record("https://boku.example/docs")
	if err != nil {
		t.Fatalf("Record qr1: %v", err)
	}
	if _, err := qrStore.Record("plain-token-123"); err != nil {
		t.Fatalf("Record qr2: %v", err)
	}

	state := New(Config{Service: service, QRHistory: qrStore})
	state.ReloadTranslationHistory()
	state.ReloadQRHistory()

	state.historyQuery = "编译"
	if got := state.visibleTranslationHistory(); len(got) != 1 || got[0].ID != second.ID {
		t.Fatalf("filtered translation history = %+v, want only second", got)
	}
	state.historyQuery = ""

	// 第一次点击删除仅进入确认态，不删除。
	state.deleteTranslationHistory(first.ID)
	if state.historyConfirmDel != first.ID {
		t.Fatalf("historyConfirmDel = %q, want %q", state.historyConfirmDel, first.ID)
	}
	if len(state.visibleTranslationHistory()) != 2 {
		t.Fatalf("first click deleted entry prematurely")
	}
	// 第二次点击确认删除。
	state.deleteTranslationHistory(first.ID)
	if got := state.visibleTranslationHistory(); len(got) != 1 || got[0].ID != second.ID {
		t.Fatalf("after confirmed delete got %+v, want only second", got)
	}

	// 二维码筛选与两步清空。
	state.qrQuery = "boku.example"
	if got := state.visibleQRHistory(); len(got) != 1 || got[0].ID != qr1.ID {
		t.Fatalf("filtered qr history = %+v, want only qr1", got)
	}
	state.qrQuery = ""
	state.clearQRHistory()
	if !state.qrConfirmClr || len(state.visibleQRHistory()) != 2 {
		t.Fatalf("first clear click should arm confirmation without deleting")
	}
	state.clearQRHistory()
	if len(state.visibleQRHistory()) != 0 {
		t.Fatalf("second clear click should clear all QR entries")
	}
}

type fakeSecretStore struct{}

func (*fakeSecretStore) Get(context.Context, string) (domain.Secret, error) {
	return domain.Secret{}, domain.ErrSecretNotFound
}
func (*fakeSecretStore) Put(context.Context, string, []byte, domain.SecretMeta) error { return nil }
func (*fakeSecretStore) Delete(context.Context, string) error                         { return nil }
func (*fakeSecretStore) List(context.Context) ([]string, error)                       { return nil, nil }
func (*fakeSecretStore) Meta(context.Context, string) (domain.SecretMeta, error) {
	return domain.SecretMeta{}, domain.ErrSecretNotFound
}
func (*fakeSecretStore) Unlock(context.Context, string) error { return nil }
func (*fakeSecretStore) Lock()                                {}
func (*fakeSecretStore) Unlocked() bool                       { return true }

func TestQRPayloadClassificationAndMasonry(t *testing.T) {
	urlInfo := classifyQRPayload("https://github.com/QiYuOr2/boku/pull/121")
	if urlInfo.kind != "链接" || urlInfo.primary != "github.com" || !urlInfo.isURL {
		t.Fatalf("unexpected url classification: %+v", urlInfo)
	}
	wifiInfo := classifyQRPayload("WIFI:T:WPA;S:Studio_5G;P:secret;;")
	if wifiInfo.kind != "Wi-Fi" || wifiInfo.primary != "Studio_5G" || wifiInfo.isURL {
		t.Fatalf("unexpected wifi classification: %+v", wifiInfo)
	}
	otpInfo := classifyQRPayload("otpauth://totp/GitHub:QiYuOr2?secret=ABC&issuer=GitHub")
	if otpInfo.kind != "验证器" || otpInfo.primary != "GitHub" || otpInfo.secondary != "QiYuOr2" {
		t.Fatalf("unexpected otp classification: %+v", otpInfo)
	}
	plainInfo := classifyQRPayload("访客签入码 8492")
	if plainInfo.kind != "文本" || plainInfo.primary != "访客签入码 8492" {
		t.Fatalf("unexpected plain classification: %+v", plainInfo)
	}

	wrapped := wrapQRPayload("WIFI:T:WPA;S:Studio_5G;P:ceramic2026;;")
	if wrapped == "WIFI:T:WPA;S:Studio_5G;P:ceramic2026;;" {
		t.Fatalf("expected zero-width break points to be inserted")
	}

	if got := translationMasonryColumns(1020); got != 3 {
		t.Fatalf("translation width 1020 cols = %d, want 3", got)
	}
	if got := translationMasonryColumns(820); got != 2 {
		t.Fatalf("translation width 820 cols = %d, want 2", got)
	}
	if got := qrMasonryColumns(900); got != 3 {
		t.Fatalf("width 900 cols = %d, want 3", got)
	}
	if got := qrMasonryColumns(600); got != 2 {
		t.Fatalf("width 600 cols = %d, want 2", got)
	}
	if got := qrMasonryColumns(360); got != 1 {
		t.Fatalf("width 360 cols = %d, want 1", got)
	}
}
