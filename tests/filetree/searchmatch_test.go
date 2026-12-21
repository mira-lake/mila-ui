package filetree_test

import (
	"image/color"
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeSearchMatchSubstringAndOLEDBrightHighlight(t *testing.T) {
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := oled.Tokens()
	wantBg := tok.Surface.Canvas.Mix(tok.Accent.Blue.Mark, 0.36)
	wantRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}

	var state filetree.State
	state.Ref = filetree.FileRef{Root: "/workspace", Source: "memory"}
	state.Nodes = []*filetree.FileNode{
		{ID: "theme", Name: "ThemeTokens.go", Path: "/workspace/src/ThemeTokens.go"},
		{ID: "button", Name: "button.go", Path: "/workspace/src/button.go"},
	}
	state.Query = "  themetok  "

	h := testkit.New(t, func() {
		filetree.FileTree(&state, filetree.Options{Height: 160})
	}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceBlack))
	h.Frame()

	if !h.HasText("ThemeTokens.go") {
		t.Fatal("case-insensitive trimmed substring query did not keep ThemeTokens.go")
	}
	if h.HasText("button.go") {
		t.Fatal("non-matching sibling button.go was not filtered out")
	}
	// Verify OLED search highlight painted a crisp visible blue-tinted match box.
	img := h.Image()
	painted := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y) == wantRGBA {
				painted++
			}
		}
	}
	if painted == 0 {
		t.Fatalf("OLED filetree search highlight did not paint expected tint %v", wantRGBA)
	}

	// Query spanning artificial "Name + space + Path" boundary must not match.
	state.SetQuery("go /workspace")
	h.Frame()
	if h.HasText("ThemeTokens.go") {
		t.Fatal("substring filter matched across artificial name/path boundary")
	}
}

func TestFileTreeSearchParentPathTruncatesMiddle(t *testing.T) {
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := oled.Tokens()
	wantBg := tok.Surface.Canvas.Mix(tok.Accent.Blue.Mark, 0.36)
	wantRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}

	var state filetree.State
	state.Ref = filetree.FileRef{Root: "/workspace", Source: "memory"}
	state.Nodes = []*filetree.FileNode{
		{
			ID:   "deep-file",
			Name: "report.go",
			Path: "/workspace/very/deeply/nested/intermediate/directory/segments/tailmatch/report.go",
		},
	}
	// Match ONLY the tail directory of the long parent path so tail-end truncation
	// would clip it out, whereas TruncateMiddle keeps the tail segment and its highlight visible.
	state.Query = "tailmatch"

	h := testkit.New(t, func() {
		filetree.FileTree(&state, filetree.Options{Height: 160})
	}, testkit.WithSize(240, 180), testkit.WithMode(theme.AppearanceBlack))
	h.Frame()

	if !h.HasText("report.go") {
		t.Fatal("expected deep file matched by parent path tail to remain visible")
	}
	img := h.Image()
	painted := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y) == wantRGBA {
				painted++
			}
		}
	}
	if painted == 0 {
		t.Fatalf("middle-truncated search parent path did not keep tailmatch highlight %v visible", wantRGBA)
	}
}
