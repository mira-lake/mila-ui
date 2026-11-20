package codeblock_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBlackCodeBlockHighlightsUseNativeGutter(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var s codeblock.CodeBlockState
	o := codeblock.CodeBlockOptions{
		Title: "sample.go", Language: "go", Controls: true, Height: 140,
		Highlights: []codeblock.CodeLineRange{{First: 0, Last: 1}, {First: 2, Last: 3}, {First: 4, Last: 99}, {First: 5, Last: 5}},
	}
	const source = "package sample\r\n\r\nvar answer = 42\r\n"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		codeblock.CodeBlock(c, &s, source, o)
	}, 440, 190)
	e := s.Editor()
	if len(e.LineBackgrounds) != 0 || len(e.GutterMarks) != 3 {
		t.Fatalf("OLED emphasis: row fills %v, marks %v", e.LineBackgrounds, e.GutterMarks)
	}
	for i, mark := range e.GutterMarks {
		if mark.Line != i+1 || mark.Color != parent.Focus {
			t.Errorf("mark %d = %v", i, mark)
		}
	}
	inset := theme.PaletteFor(parent).Inset
	surface := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
	img := tt.Image()
	for _, p := range [][2]int{{200, 19}, {340, 68}, {340, 86}} {
		if got := img.RGBAAt(p[0], p[1]); got != surface {
			t.Errorf("pixel %v = %v, want shared inset %v", p, got, inset)
		}
	}
	markPainted := false
	markInk := color.RGBA{R: parent.Focus.R, G: parent.Focus.G, B: parent.Focus.B, A: 255}
	for y := 57; y < 81; y++ {
		for x := 3; x < 14; x++ {
			markPainted = markPainted || img.RGBAAt(x, y) == markInk
		}
	}
	if !markPainted {
		t.Error("native gutter mark did not paint on the blank line with line numbers hidden")
	}
	s.Select(0, len(source))
	o.Style = codeblock.CodeStyleClassic
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 2 || s.SelectedSource() != source {
		t.Fatalf("named style: row fills %v, marks %v, selection %q", e.LineBackgrounds, e.GutterMarks, s.SelectedSource())
	}
	o.Style = codeblock.CodeStyleMila
	o.Theme = &editor.Theme{Background: ui.Hex("#121315")}
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 2 || e.Theme != o.Theme {
		t.Fatalf("custom style: row fills %v, marks %v, theme %p", e.LineBackgrounds, e.GutterMarks, e.Theme)
	}
	o.Theme = nil
	o.Highlights = nil
	tt.Frame()
	if len(e.GutterMarks) != 0 || len(e.LineBackgrounds) != 0 {
		t.Fatal("switching back to OLED with no highlights left stale emphasis")
	}
}
