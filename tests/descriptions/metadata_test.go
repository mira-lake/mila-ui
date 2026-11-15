package descriptions_test

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompactIconsAndSingleLineRetainReadingEdges(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{280, 720} {
			for _, vertical := range []bool{false, true} {
				for _, bordered := range []bool{false, true} {
					t.Run(fmt.Sprintf("dark=%v/width=%d/vertical=%v/bordered=%v", dark, width, vertical, bordered), func(t *testing.T) {
						long := "长中文元信息名称与 English metadata containing a very long value"
						tt := ui.NewTester(func(c *ui.Context) {
							c.SetTheme(theme.Theme(dark))
							ui.Column(c).Fill().Padding(12).Children(func() {
								descriptions.Descriptions(c, descriptions.DescriptionsOptions{Compact: true, Vertical: vertical, Bordered: bordered, Items: []descriptions.DescriptionItem{
									{ID: "icon", Label: "图标", Icon: icons.Folder(), Value: long, SingleLine: true},
									{ID: "plain", Label: "无图", Value: "Available", SingleLine: true},
									{ID: "wrap", Label: "正文", Value: long + long},
								}})
							})
						}, width, 700)
						icon, _ := tt.AccessByRole(ui.RoleText, "图标")
						plain, _ := tt.AccessByRole(ui.RoleText, "无图")
						if math.Abs(float64(icon.Bounds.X-plain.Bounds.X)) > .5 {
							t.Fatal("icon-free label lost shared text edge")
						}
						value, ok := tt.AccessByRole(ui.RoleText, long)
						wrap, _ := tt.Find(long + long)
						if !ok || value.Bounds.H > 21 || value.Bounds.X+value.Bounds.W > float32(width-11) || wrap.H <= value.Bounds.H {
							t.Fatalf("single-line/wrapping contract: single=%v prose=%v", value.Bounds, wrap)
						}
						for range 3 {
							tt.ClickAt(value.Bounds.X+5, value.Bounds.Y+value.Bounds.H/2)
						}
						tt.Key(ui.Cmd, ui.KeyA)
						tt.Key(ui.Cmd, ui.KeyC)
						if tt.Clipboard() != long {
							t.Fatalf("copied display instead of original: %q", tt.Clipboard())
						}
					})
				}
			}
		}
	}
}

func TestPathValuePaintsTailAndKeepsOriginalName(t *testing.T) {
	cases := []struct{ path, tail string }{
		{"/collections/observations/reference-index.md", "…reference-index.md"},
		{"/collections/observations/reference-index.md", "…/reference-index.md"},
		{`C:\collections\observations\reference-index.md`, `…\reference-index.md`},
		{"/资料/季节观测/参考目录.md", "…/参考目录.md"},
	}
	for _, test := range cases {
		path, tail := test.path, test.tail
		for _, dark := range []bool{false, true} {
			var width float32
			view := func(expected bool) func(*ui.Context) {
				return func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					width, _ = c.MeasureText(0, ui.Span{Text: tail, Font: c.Theme().Font, Size: 13})
					ui.Column(c).Fill().Children(func() {
						if !expected {
							descriptions.PathValue(c, path, descriptions.PathValueOptions{Compact: true}).Width(width)
						} else {
							font, color := c.Theme().Font, c.Theme().Text
							ui.Box(c).Width(width).Height(19.5).Draw(func(p *ui.Painter, r ui.Rect) {
								span := ui.Span{Text: tail, Font: font, Size: 13, Color: color}
								_, h := p.MeasureText(0, span)
								p.RichText(r.X, r.Y+(r.H-h)/2, 0, span)
							})
						}
					})
				}
			}
			actual, expected := ui.NewTester(view(false), 240, 50), ui.NewTester(view(true), 240, 50)
			if _, ok := actual.AccessByRole(ui.RoleText, path); !ok {
				t.Fatal("path lost original accessible name")
			}
			var a, b bytes.Buffer
			if err := png.Encode(&a, actual.Image()); err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(&b, expected.Image()); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(a.Bytes(), b.Bytes()) {
				t.Fatalf("ending not preserved at suffix-sized width: %q", path)
			}
		}
	}
}

func TestRichValuesKeepIndependentNativeActionsThroughRebuilds(t *testing.T) {
	path, selected := "/collections/field-notes/reference-index.md", "a"
	changes := 0
	reverse, visible := false, true
	var copyHandle ui.Handle
	focused := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(300).Children(func() {
			if visible {
				items := []descriptions.DescriptionItem{
					{ID: "link", Label: "Object", Content: func() { link.Link(c, "Northstar", "https://example.com/northstar", link.LinkOptions{}) }},
					{ID: "path", Label: "Path", SingleLine: true, Content: func() {
						ui.Row(c).MinWidth(0).FillWidth().Children(func() {
							descriptions.PathValue(c, path, descriptions.PathValueOptions{Compact: true}).Grow(1)
							button.CopyButton(c, "Copy original", path, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Bind(&copyHandle).Shrink(0)
						})
					}},
					{ID: "select", Label: "Channel", SingleLine: true, Content: func() {
						picker.Select(c, &selected, []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: "Choose channel", OnChange: func() { changes++ }})
					}},
				}
				if reverse {
					// Move the focused path slot as well as its siblings.
					items[0], items[1], items[2] = items[2], items[0], items[1]
				}
				descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: "Metadata", Compact: true, Items: items})
			}
		})
		focused = copyHandle.Focused(c)
	}, 320, 400)
	if err := tt.Click("Path"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "" || changes != 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatal("read-only row invoked an action")
	}
	if err := tt.Click("Copy original"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != path || changes != 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatal("copy action crossed control boundaries")
	}
	reverse = true
	path = "/collections/updated/修订\u2028目录.md"
	tt.Frame()
	if !focused {
		t.Fatal("reordering stable item IDs lost action focus")
	}
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != path {
		t.Fatal("copy retained an old original after refresh")
	}
	if err := tt.Click("Northstar"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 1 || changes != 0 {
		t.Fatal("link did not remain independent")
	}
	node, _ := tt.AccessByRole(ui.RolePopUpButton, "Choose channel")
	tt.ClickAt(node.Bounds.X+10, node.Bounds.Y+node.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "b" || changes != 1 {
		t.Fatal("embedded select lost native confirmation")
	}
	visible = false
	for range 3 {
		tt.Frame()
	}
	visible = true
	for range 3 {
		tt.Frame()
	}
	if selected != "b" || changes != 1 {
		t.Fatal("remount changed host-owned data")
	}
}
