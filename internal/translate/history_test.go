package translate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
)

type stepClock struct {
	now time.Time
}

func (c *stepClock) Now() time.Time {
	t := c.now
	c.now = c.now.Add(time.Second)
	return t
}

func TestHistoryStoreRecordListDeleteClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), HistoryFileName)
	clock := &stepClock{now: time.Date(2026, 12, 3, 2, 0, 0, 0, time.UTC)}
	store := NewHistoryStore(path, clock)

	changes := 0
	store.SetOnChange(func() { changes++ })

	first, err := store.Record(HistoryKindText, Result{
		SourceText:     "hello",
		TranslatedText: "你好",
		SourceLang:     domain.LangEnglish,
		TargetLang:     domain.LangChinese,
		ProviderID:     "deepseek",
		ProviderName:   "DeepSeek",
	})
	if err != nil {
		t.Fatalf("Record first: %v", err)
	}
	second, err := store.Record(HistoryKindImage, Result{
		SourceText:     "世界",
		TranslatedText: "World",
		SourceLang:     domain.LangChinese,
		TargetLang:     domain.LangEnglish,
		ProviderID:     "deepseek",
		ProviderName:   "DeepSeek",
		Note:           "截图识别",
	})
	if err != nil {
		t.Fatalf("Record second: %v", err)
	}

	got, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(List) = %d, want 2", len(got))
	}
	if got[0].ID != second.ID || got[0].Kind != HistoryKindImage || got[1].ID != first.ID {
		t.Fatalf("unexpected order or kind: %+v", got)
	}

	if err := store.Delete(second.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(second.ID); !errors.Is(err, ErrHistoryMissing) {
		t.Fatalf("second Delete error = %v, want ErrHistoryMissing", err)
	}

	got, err = store.List()
	if err != nil {
		t.Fatalf("List after delete: %v", err)
	}
	if len(got) != 1 || got[0].ID != first.ID {
		t.Fatalf("after delete got %+v, want only first", got)
	}

	if err := store.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	got, err = store.List()
	if err != nil {
		t.Fatalf("List after clear: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("after clear len = %d, want 0", len(got))
	}
	if changes != 4 {
		t.Errorf("onChange called %d times, want 4", changes)
	}
}

func TestHistoryStoreRejectsInvalidInput(t *testing.T) {
	store := NewHistoryStore(filepath.Join(t.TempDir(), HistoryFileName), nil)

	if _, err := store.Record("audio", Result{SourceText: "a", TranslatedText: "b"}); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Errorf("invalid kind error = %v, want ErrInvalidArgument", err)
	}
	if _, err := store.Record(HistoryKindText, Result{SourceText: "   ", TranslatedText: "b"}); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Errorf("empty source error = %v, want ErrInvalidArgument", err)
	}
	if _, err := store.Record(HistoryKindText, Result{SourceText: "a", TranslatedText: ""}); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Errorf("empty translation error = %v, want ErrInvalidArgument", err)
	}
}

func TestHistoryStoreRefusesToOverwriteCorruptOrFutureFile(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"malformed", "{bad"},
		{"future version", `{"version":2,"entries":[]}`},
		{"duplicate id", `{"version":1,"entries":[{"id":"0198a1b2-0000-7000-8000-000000000001","kind":"text","sourceText":"a","translatedText":"b","createdAt":"2026-12-03T02:00:00Z","updatedAt":"2026-12-03T02:00:00Z"},{"id":"0198A1B2-0000-7000-8000-000000000001","kind":"text","sourceText":"c","translatedText":"d","createdAt":"2026-12-03T02:00:01Z","updatedAt":"2026-12-03T02:00:01Z"}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), HistoryFileName)
			if err := os.WriteFile(path, []byte(tc.raw), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			store := NewHistoryStore(path, nil)
			if _, err := store.List(); !errors.Is(err, ErrHistoryUnreadable) {
				t.Errorf("List error = %v, want ErrHistoryUnreadable", err)
			}
			if _, err := store.Record(HistoryKindText, Result{SourceText: "a", TranslatedText: "b"}); !errors.Is(err, ErrHistoryUnreadable) {
				t.Errorf("Record error = %v, want ErrHistoryUnreadable", err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read back: %v", err)
			}
			if string(after) != tc.raw {
				t.Errorf("corrupt file was overwritten: got %q, want %q", string(after), tc.raw)
			}
		})
	}
}

type fakeImageTranslator struct {
	*fakeTranslator
	imageResult domain.TranslationResult
}

func (f *fakeImageTranslator) TranslateImage(context.Context, domain.Credentials, []byte, domain.Language) (domain.TranslationResult, error) {
	return f.imageResult, nil
}

func TestTranslateRecordsTextAndImageHistoryOnly(t *testing.T) {
	reg := NewRegistry()
	base := newFakeTranslator("deepseek", "DeepSeek")
	base.descriptor.SupportsImage = true
	base.descriptor.AllowEmptyCredential = true
	img := &fakeImageTranslator{
		fakeTranslator: base,
		imageResult: domain.TranslationResult{
			SourceText:     "画像テキスト",
			TranslatedText: "图片文本",
			SourceLang:     domain.LangJapanese,
			TargetLang:     domain.LangChinese,
			ProviderID:     "deepseek",
			CreatedAt:      time.Date(2026, 12, 3, 3, 0, 1, 0, time.UTC),
		},
	}
	if err := reg.Register(img); err != nil {
		t.Fatalf("Register: %v", err)
	}
	section := NewSection()
	s := section.Current()
	s.Provider = "deepseek"
	section.Set(s)

	history := NewHistoryStore(filepath.Join(t.TempDir(), HistoryFileName), &stepClock{now: time.Date(2026, 12, 3, 3, 0, 0, 0, time.UTC)})
	service, err := NewTranslate(TranslateOptions{
		Translators: reg,
		Secrets:     newMemoryStore(),
		Section:     section,
		History:     history,
	})
	if err != nil {
		t.Fatalf("NewTranslate: %v", err)
	}

	if _, err := service.Translate(context.Background(), Request{Text: "hello"}); err != nil {
		t.Fatalf("Translate text: %v", err)
	}
	// 注音二次请求不重复写入翻译历史。
	if _, err := service.Translate(context.Background(), Request{Text: "hello", Annotate: true}); err != nil {
		t.Fatalf("Translate annotate: %v", err)
	}
	if _, err := service.TranslateImage(context.Background(), []byte("png")); err != nil {
		t.Fatalf("TranslateImage: %v", err)
	}

	entries, err := service.History()
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("len(History) = %d, want 2 (text + image, excluding annotate)", len(entries))
	}
	if entries[0].Kind != HistoryKindImage || entries[0].TranslatedText != "图片文本" {
		t.Errorf("entries[0] = %+v, want image entry first", entries[0])
	}
	if entries[1].Kind != HistoryKindText || entries[1].TranslatedText != "你好" {
		t.Errorf("entries[1] = %+v, want text entry second", entries[1])
	}
}
