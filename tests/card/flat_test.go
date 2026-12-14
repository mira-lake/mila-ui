package card_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFlatSectionFocusRingAndInlineSummary(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%t/rtl=%t", dark, rtl), func(t *testing.T) {
				open := ui.NewSignal(false)
				direction := ui.LeftToRight
				if rtl {
					direction = ui.RightToLeft
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Direction(direction).Children(func() {
						card.ExpandableCard(open, card.ExpandableCardOptions{
							Flat: true, Title: prop.Str("Plan"), Summary: func() { ui.Text("3") },
							Actions: func() {
								button.IconButton("Refresh", icons.RefreshCw(), button.Style{Variant: button.Quiet, Size: button.Small})
							},
						}, func() { ui.Text("Details") })
					})
				}, testkit.WithSize(320, 180), testkit.WithMode(mode))
				tt := h.Tester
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
		open   *ui.Signal[bool]
		scroll *ui.ScrollState
	}
	first := &section{id: "First", open: ui.NewSignal(true), scroll: ui.NewScrollState()}
	second := &section{id: "Second", open: ui.NewSignal(true), scroll: ui.NewScrollState()}
	sectionsSig := ui.NewSignalFunc([]*section{first, second}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(0)).Children(func() {
			ui.For(sectionsSig.Get, func(sec *section) string { return sec.id }, func(sec *section) {
				card.ExpandableCard(sec.open, card.ExpandableCardOptions{Flat: true, Title: prop.Str(sec.id)}, func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(64)).TrackScroll(sec.scroll).Children(func() {
						for i := range 20 {
							ui.Text(fmt.Sprintf("%s entry %d", sec.id, i))
						}
					})
				})
			})
		})
	}, testkit.WithSize(400, 500), testkit.WithReduceMotion(true))
	tt := h.Tester
	first.scroll.ScrollTo(0, 80)
	second.scroll.ScrollTo(0, 24)
	tt.Frame()
	if first.scroll.Y() != 80 || second.scroll.Y() != 24 {
		t.Fatalf("independent scroll positions not applied: %v, %v", first.scroll.Y(), second.scroll.Y())
	}
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if first.open.Peek() || !second.open.Peek() {
		t.Fatal("folding one section changed its neighbor")
	}
	sectionsSig.Set([]*section{second, first})
	tt.Frame()
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !first.open.Peek() || !second.open.Peek() || first.scroll.Y() != 80 || second.scroll.Y() != 24 {
		t.Fatalf("reordering/folding lost keyed scroll state: first=(%v,%v) second=(%v,%v)", first.open.Peek(), first.scroll.Y(), second.open.Peek(), second.scroll.Y())
	}
}

func TestFlatSectionStaticAndNilContent(t *testing.T) {
	closed := ui.NewSignal(false)
	actions := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			card.ExpandableCard(nil, card.ExpandableCardOptions{Flat: true, Title: prop.Str("Static")}, func() { ui.Text("Visible content") })
			card.ExpandableCard(closed, card.ExpandableCardOptions{Flat: true, Title: prop.Str("No body"), Actions: func() {
				button.Button("Refresh empty", button.Options{}).OnClick(func() { actions++ })
			}}, nil)
		})
	}, testkit.WithSize(400, 400))
	tt := h.Tester
	if !tt.HasText("Visible content") {
		t.Fatal("nil expanded pointer did not keep content visible")
	}
	for _, name := range []string{"Static", "No body"} {
		if info, ok := tt.AccessNamed(name); !ok || info.Role == ui.RoleDisclosure || info.Focusable {
			t.Fatalf("static header became an interactive disclosure: %s %+v", name, info)
		}
	}
	if err := tt.Click("Refresh empty"); err != nil {
		t.Fatal(err)
	}
	if closed.Peek() || actions != 1 {
		t.Fatal("nil content changed caller expansion state or disabled independent actions")
	}
}

func TestFlatSectionKeyboardReversalAndFixedWidth(t *testing.T) {
	open := ui.NewSignal(false)
	actions := 0
	var cardEl ui.Element
	draft := ui.NewSignal("Original")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			cardEl = card.ExpandableCard(open, card.ExpandableCardOptions{
				Flat: true, Title: prop.Str("Reference"), Width: 280, ExpandedWidth: 420,
				Actions: func() { button.Button("Refresh", button.Options{}).OnClick(func() { actions++ }) },
			}, func() { ui.TextInput(draft).Label("Editor") })
		})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Reference") {
		t.Fatal("first Tab did not reach disclosure")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(60 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("Enter did not expand the caller value")
	}
	if a, ok := tt.AccessNamed("Reference"); !ok || a.Role != ui.RoleDisclosure || !a.Expanded {
		t.Fatalf("native disclosure state missing: %+v", a)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Refresh") {
		t.Fatal("Tab did not reach independent action")
	}
	tt.Key(0, ui.KeySpace)
	if !open.Peek() || actions != 1 {
		t.Fatal("keyboard action folded the section")
	}
	if err := tt.Click("Reference"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessNamed("Editor"); ok {
		t.Fatal("closing editor remained accessible")
	}
	tt.Type("hidden input")
	if draft.Peek() != "Original" {
		t.Fatal("hidden editor received input")
	}
	tt.Advance(25 * time.Millisecond)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.Frame()
	bounds := cardEl.Bounds()
	if !open.Peek() || bounds.W != 280 || !tt.HasText("Editor") {
		t.Fatalf("reversal or fixed width failed: open=%v bounds=%+v", open.Peek(), bounds)
	}
	tt.SetReduceMotion(true)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	bounds = cardEl.Bounds()
	if open.Peek() || tt.HasText("Editor") || bounds.W != 280 {
		t.Fatal("reduced motion did not close at fixed width")
	}
	tt.Resize(240, 400)
	tt.Frame()
	bounds = cardEl.Bounds()
	if bounds.X < 12 || bounds.X+bounds.W > 228 {
		t.Fatalf("flat width escaped narrow host: %+v", bounds)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("flat disclosure did not settle: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}
