package card_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFlatSectionFocusRingAndInlineSummary(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%t/rtl=%t", dark, rtl), func(t *testing.T) {
				open := false
				direction := ui.LeftToRight
				if rtl {
					direction = ui.RightToLeft
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).FillWidth().Padding(16).Direction(direction).Children(func() {
						card.ExpandableCard(c, &open, card.ExpandableCardOptions{
							Flat: true, Title: "Plan", Summary: func() { ui.Text(c, "3") },
							Actions: func() {
								button.IconButton(c, "Refresh", icons.RefreshCw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small})
							},
						}, func() { ui.Text(c, "Details") })
					})
				}, 320, 180)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Plan") {
					t.Fatal("keyboard did not focus the disclosure")
				}
				trigger, _ := tt.Find("Plan")
				count, _ := tt.Find("3")
				if !rtl && count.X > trigger.X+trigger.W/2 || rtl && count.X+count.W < trigger.X+trigger.W/2 {
					t.Fatalf("short title summary moved to the trailing controls: trigger=%+v count=%+v", trigger, count)
				}
				picture := tt.Image()
				focus := theme.Theme(dark).Focus
				for side, point := range map[string][2]int{
					"left":   {int(trigger.X - 3), int(trigger.Y + trigger.H/2)},
					"right":  {int(trigger.X + trigger.W + 3), int(trigger.Y + trigger.H/2)},
					"top":    {int(trigger.X + trigger.W/2), int(trigger.Y - 3)},
					"bottom": {int(trigger.X + trigger.W/2), int(trigger.Y + trigger.H + 3)},
				} {
					pixel := picture.RGBAAt(point[0], point[1])
					if abs(int(pixel.R)-int(focus.R)) > 8 || abs(int(pixel.G)-int(focus.G)) > 8 || abs(int(pixel.B)-int(focus.B)) > 8 {
						t.Fatalf("%s focus ring clipped or missing at %v: got=%v want=%v trigger=%+v", side, point, pixel, focus, trigger)
					}
				}
				if dir := os.Getenv("MILA_CARD_EVIDENCE"); dir != "" {
					file, err := os.Create(filepath.Join(dir, fmt.Sprintf("flat-focus-dark%t-rtl%t.png", dark, rtl)))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(file, picture)
					closeErr := file.Close()
					if err != nil {
						t.Fatal(err)
					}
					if closeErr != nil {
						t.Fatal(closeErr)
					}
				}
			})
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestFlatSectionsRetainIndependentScrollAndOriginalIdentity(t *testing.T) {
	type section struct {
		id     string
		open   bool
		scroll ui.ScrollState
	}
	first, second := &section{id: "First", open: true}, &section{id: "Second", open: true}
	sections := []*section{first, second}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Gap(0).Children(func() {
			for _, s := range sections {
				c.Key(s.id)
				card.ExpandableCard(c, &s.open, card.ExpandableCardOptions{Flat: true, Title: s.id}, func() {
					ui.Scroll(c).FillWidth().Height(64).TrackScroll(&s.scroll).Children(func() {
						for i := range 20 {
							ui.Text(c, fmt.Sprintf("%s entry %d", s.id, i))
						}
					})
				})
			}
		})
	}, 400, 500)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	first.scroll.Y = 80
	second.scroll.Y = 24
	tt.Frame()
	if first.scroll.Y != 80 || second.scroll.Y != 24 {
		t.Fatalf("independent scroll positions not applied: %v, %v", first.scroll.Y, second.scroll.Y)
	}
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if first.open || !second.open {
		t.Fatal("folding one section changed its neighbor")
	}
	sections = []*section{second, first}
	tt.Frame()
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !first.open || !second.open || first.scroll.Y != 80 || second.scroll.Y != 24 {
		t.Fatalf("reordering/folding lost keyed scroll state: first=%+v second=%+v", first, second)
	}
}

func TestFlatSectionStaticAndNilContent(t *testing.T) {
	closed, actions := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			c.Key("static")
			card.ExpandableCard(c, nil, card.ExpandableCardOptions{Flat: true, Title: "Static"}, func() { ui.Text(c, "Visible content") })
			c.Key("empty")
			card.ExpandableCard(c, &closed, card.ExpandableCardOptions{Flat: true, Title: "No body", Actions: func() {
				button.Button(c, "Refresh empty", button.ButtonOptions{}).OnClick(func() { actions++ })
			}}, nil)
		})
	}, 400, 400)
	if !tt.HasText("Visible content") {
		t.Fatal("nil expanded pointer did not keep content visible")
	}
	for _, name := range []string{"Static", "No body"} {
		if info, ok := tt.Access(name); !ok || info.Role == ui.RoleDisclosure || info.Focusable {
			t.Fatalf("static header became an interactive disclosure: %s %+v", name, info)
		}
	}
	if err := tt.Click("Refresh empty"); err != nil {
		t.Fatal(err)
	}
	if closed || actions != 1 {
		t.Fatal("nil content changed caller expansion state or disabled independent actions")
	}
}

func TestFlatSectionKeyboardReversalAndFixedWidth(t *testing.T) {
	open, actions := false, 0
	var bounds ui.Rect
	draft := "Original"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(12).Children(func() {
			e := card.ExpandableCard(c, &open, card.ExpandableCardOptions{
				Flat: true, Title: "Reference", Width: 280, ExpandedWidth: 420,
				Actions: func() { button.Button(c, "Refresh", button.ButtonOptions{}).OnClick(func() { actions++ }) },
			}, func() { ui.TextInput(c, &draft).Label("Editor") })
			bounds = e.Bounds()
		})
	}, 500, 400)
	// Tab follows the native trigger/action order. Neither activation reaches
	// the other sibling's handler.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Reference") {
		t.Fatal("first Tab did not reach disclosure")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(60 * time.Millisecond)
	if !open {
		t.Fatal("Enter did not expand the caller value")
	}
	if a, ok := tt.Access("Reference"); !ok || a.Role != ui.RoleDisclosure || !a.Expanded {
		t.Fatalf("native disclosure state missing: %+v", a)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Refresh") {
		t.Fatal("Tab did not reach independent action")
	}
	tt.Key(0, ui.KeySpace)
	if !open || actions != 1 {
		t.Fatal("keyboard action folded the section")
	}
	if err := tt.Click("Reference"); err != nil {
		t.Fatal(err)
	}
	// Closing descendants leave the accessible/input tree immediately,
	// including the frames still painting the reverse animation.
	if _, ok := tt.Access("Editor"); ok {
		t.Fatal("closing editor remained accessible")
	}
	tt.Type("hidden input")
	if draft != "Original" {
		t.Fatal("hidden editor received input")
	}
	tt.Advance(25 * time.Millisecond)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.Frame()
	if !open || bounds.W != 280 || !tt.HasText("Editor") {
		t.Fatalf("reversal or fixed width failed: open=%v bounds=%+v", open, bounds)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if open || tt.HasText("Editor") || bounds.W != 280 {
		t.Fatal("reduced motion did not close at fixed width")
	}
	tt.SetSize(240, 400)
	tt.Frame()
	if bounds.X < 12 || bounds.X+bounds.W > 228 {
		t.Fatalf("flat width escaped narrow host: %+v", bounds)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("flat disclosure did not settle")
	}
}
