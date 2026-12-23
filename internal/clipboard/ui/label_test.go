package ui

import (
	"testing"

	"boku/internal/domain"
)

func TestLabelUsesImageSizeAndKind(t *testing.T) {
	if got := Label(domain.ClipboardEntry{Kind: domain.ClipKindImage, ImageBytes: 2048}); got != "图片 2 KB" {
		t.Fatalf("image label = %q", got)
	}
	if got := Label(domain.ClipboardEntry{Kind: domain.ClipKindJSON}); got != "JSON" {
		t.Fatalf("JSON label = %q", got)
	}
}

func TestIsImageFilePath(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{`C:\Users\demo\shot.png`, true},
		{`C:\PROGRA~2\Steam\20452B~1.JPG`, true},
		{`/tmp/photo.JPEG`, true},
		{`/tmp/anim.gif`, true},
		{`/tmp/cover.webp`, true},
		{`/tmp/icon.bmp`, true},
		{`C:\Users\demo\archive.zip`, false},
		{`C:\Users\demo\notes.txt`, false},
		{`C:\Users\demo\README`, false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isImageFilePath(tc.path); got != tc.want {
			t.Errorf("isImageFilePath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}
