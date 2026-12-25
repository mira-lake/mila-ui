package pathcore

import (
	"math"
	"testing"
	"unicode/utf8"
)

func TestSplitDisplayPath(t *testing.T) {
	cases := []struct {
		raw      string
		wantName string
		wantDir  string
	}{
		{raw: "", wantName: "", wantDir: ""},
		{raw: "   ", wantName: "", wantDir: ""},
		{raw: "/", wantName: "", wantDir: ""},
		{raw: "///", wantName: "", wantDir: ""},
		{raw: `\\\`, wantName: "", wantDir: ""},
		{raw: "README.md", wantName: "README.md", wantDir: ""},
		{raw: "  README.md  ", wantName: "README.md", wantDir: ""},
		{raw: "/top.go", wantName: "top.go", wantDir: ""},
		{raw: "ui/diffviewer/viewer.go", wantName: "viewer.go", wantDir: "ui/diffviewer"},
		{raw: "ui/diffviewer/dir/", wantName: "dir", wantDir: "ui/diffviewer"},
		{raw: "ui/diffviewer/dir///", wantName: "dir", wantDir: "ui/diffviewer"},
		{raw: "ui/diffviewer//viewer.go", wantName: "viewer.go", wantDir: "ui/diffviewer"},
		{raw: `internal\gallery\nested\file.go`, wantName: "file.go", wantDir: "internal/gallery/nested"},
		{raw: `internal\gallery\`, wantName: "gallery", wantDir: "internal"},
		{raw: `C:\work\app\main.go`, wantName: "main.go", wantDir: "C:/work/app"},
		{raw: `C:\main.go`, wantName: "main.go", wantDir: "C:"},
	}
	for _, tc := range cases {
		name, dir := SplitDisplayPath(tc.raw)
		if name != tc.wantName || dir != tc.wantDir {
			t.Errorf("SplitDisplayPath(%q) = (%q, %q), want (%q, %q)", tc.raw, name, dir, tc.wantName, tc.wantDir)
		}
	}
}

func TestCompactDirectory(t *testing.T) {
	runeWidth := func(s string) float32 {
		return float32(utf8.RuneCountInString(s)) * 10
	}

	dir := "internal/gallery/nested/very/deep"
	cases := []struct {
		name     string
		dir      string
		maxWidth float32
		measure  func(string) float32
		want     string
	}{
		{name: "empty", dir: "", maxWidth: 50, measure: runeWidth, want: ""},
		{name: "nil measure", dir: dir, maxWidth: 50, measure: nil, want: dir},
		{name: "zero width", dir: dir, maxWidth: 0, measure: runeWidth, want: dir},
		{name: "negative width", dir: dir, maxWidth: -10, measure: runeWidth, want: dir},
		{name: "nan width", dir: dir, maxWidth: float32(math.NaN()), measure: runeWidth, want: dir},
		{name: "inf width", dir: dir, maxWidth: float32(math.Inf(1)), measure: runeWidth, want: dir},
		{name: "already fits", dir: dir, maxWidth: 330, measure: runeWidth, want: dir},
		{name: "single segment exceeds budget", dir: "components", maxWidth: 40, measure: runeWidth, want: "components"},
		{name: "tight falls back to last segment", dir: dir, maxWidth: 30, measure: runeWidth, want: "…/deep"},
		{name: "fits one trailing segment", dir: dir, maxWidth: 60, measure: runeWidth, want: "…/deep"},
		{name: "fits two trailing segments", dir: dir, maxWidth: 110, measure: runeWidth, want: "…/very/deep"},
		{name: "fits three trailing segments", dir: dir, maxWidth: 180, measure: runeWidth, want: "…/nested/very/deep"},
		{name: "fits four trailing segments", dir: dir, maxWidth: 260, measure: runeWidth, want: "…/gallery/nested/very/deep"},
		{name: "two segments truncates first", dir: "alpha/beta", maxWidth: 80, measure: runeWidth, want: "…/beta"},
		{name: "rooted path skips bare leading slash", dir: "/alpha/beta/gamma", maxWidth: 130, measure: runeWidth, want: "…/beta/gamma"},
		{name: "single rooted segment stays unchanged", dir: "/verylongsegment", maxWidth: 40, measure: runeWidth, want: "/verylongsegment"},
		{name: "trailing slash normalized before compacting", dir: "alpha/beta/", maxWidth: 80, measure: runeWidth, want: "…/beta"},
		{name: "single segment with trailing slash stays unchanged", dir: "verylongsegment/", maxWidth: 40, measure: runeWidth, want: "verylongsegment/"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CompactDirectory(tc.dir, tc.maxWidth, tc.measure)
			if got != tc.want {
				t.Fatalf("CompactDirectory(%q, %v) = %q, want %q", tc.dir, tc.maxWidth, got, tc.want)
			}
		})
	}
}
