package filetree_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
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

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, oled)
		filetree.FileTree(c, &state, filetree.Options{Height: 160})
	}, 360, 180)
	tt.Frame()

	if !tt.HasText("ThemeTokens.go") {
		t.Fatal("case-insensitive trimmed substring query did not keep ThemeTokens.go")
	}
	if tt.HasText("button.go") {
		t.Fatal("non-matching sibling button.go was not filtered out")
	}
	// Verify OLED search highlight painted a crisp visible blue-tinted match box.
	img := tt.Image()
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
	state.Query = "go /workspace"
	tt.Frame()
	if tt.HasText("ThemeTokens.go") {
		t.Fatal("substring filter matched across artificial name/path boundary")
	}
}
