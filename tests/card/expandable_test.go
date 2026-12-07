package card_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestExpandableCardIndependentActionsKeysAndRetainedEditor(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			open, other, actions := false, false, 0
			draft := "first"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(360).Gap(12).Children(func() {
					c.Key("first")
					card.ExpandableCard(c, &open, card.ExpandableCardOptions{Flat: flat, Title: "First", Actions: func() {
						button.Button(c, "Refresh", button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { actions++ })
					}}, func() { ui.TextInput(c, &draft).Label("Draft") })
					c.Key("second")
					card.ExpandableCard(c, &other, card.ExpandableCardOptions{Flat: flat, Title: "Second"}, func() { ui.Text(c, "Other details") })
				})
			}, 500, 500)
			if tt.HasText("Draft") {
				t.Fatal("folded details are exposed")
			}
			if err := tt.Click("Refresh"); err != nil {
				t.Fatal(err)
			}
			if open || actions != 1 {
				t.Fatal("independent action also changed the disclosure")
			}
			if err := tt.Click("First"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !open || other || !tt.HasText("Draft") {
				t.Fatal("disclosure crossed card identities or failed to open")
			}
			if err := tt.Click("Draft"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("edited")
			if draft != "edited" {
				t.Fatal("native editor did not receive input")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if open || !tt.Focused("First") || tt.HasText("Draft") {
				t.Fatal("Escape did not fold details and return native focus")
			}
			tt.Key(0, ui.KeySpace)
			tt.Advance(time.Second)
			if err := tt.Click("Draft"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if draft != "first" {
				t.Fatal("folding discarded native undo state")
			}
			if err := tt.Click("Second"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !open || !other {
				t.Fatal("opening another card closed its neighbor")
			}
		})
	}
}

func TestExpandableCardFixedWidthOverviewAndReducedMotion(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			open, count := false, 2
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(360).Children(func() {
					e := card.ExpandableCard(c, &open, card.ExpandableCardOptions{Flat: flat, Title: "Plan", Summary: func() { ui.Text(c, "Summary") }, Overview: func() { ui.Text(c, "Always visible") }}, func() {
						ui.Text(c, "Details")
						ui.Text(c, fmt.Sprint(count))
					})
					bounds = e.Bounds()
				})
			}, 500, 400)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			before := bounds
			if !tt.HasText("Always visible") || tt.HasText("Details") {
				t.Fatal("overview and details have the same lifetime")
			}
			if err := tt.Click("Plan"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
			if bounds.X != before.X || bounds.W != before.W || !tt.HasText("Details") {
				t.Fatalf("fixed-width reduced-motion expansion: before=%+v after=%+v details=%v pending=%v", before, bounds, tt.HasText("Details"), tt.FramePending())
			}
			// Native reduced motion still permits a finite hover-color transition.
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("reduced-motion panel did not settle")
			}
			count = 3
			tt.Frame()
			if !open || !tt.HasText("3") {
				t.Fatal("snapshot update replaced the open preference")
			}
		})
	}
}

func TestExpandableCardMorphClampsAndReverses(t *testing.T) {
	open := false
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(12).Children(func() {
			e := card.ExpandableCard(c, &open, card.ExpandableCardOptions{Title: "Morph", Width: 260, ExpandedWidth: 420}, func() { ui.Text(c, "Details") })
			bounds = e.Bounds()
		})
	}, 500, 400)
	tt.Advance(time.Second)
	tt.Frame()
	before := bounds.W
	if err := tt.Click("Morph"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if bounds.W <= before || bounds.W >= 420 {
		t.Fatalf("missing native intermediate width: %v", bounds)
	}
	if err := tt.Click("Morph"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if open || bounds.W != before || tt.FramePending() {
		t.Fatal("reversal did not settle at its closed size")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open = true
	tt.Frame()
	tt.SetSize(240, 400)
	tt.Frame()
	if bounds.X < 12 || bounds.X+bounds.W > 228 || bounds.W <= 0 {
		t.Fatalf("morph escaped its narrow host: %+v", bounds)
	}
}

func TestExpandableCardLeadingSlot(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() {
			card.ExpandableCard(c, &open, card.ExpandableCardOptions{
				Title: "Execution Plan",
				Leading: func() {
					progressring.Ring(c, progressring.Options{
						Total: 5, Completed: 3, InProgress: 1,
						Size: progressring.Large, Center: "3",
					})
				},
			}, func() { ui.Text(c, "Details") })
		})
	}, 420, 300)
	if !tt.HasText("3") || !tt.HasText("Execution Plan") {
		t.Fatal("leading progress ring center numeral or title missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleMeter, "Progress"); ok {
		t.Fatal("leading slot leaked nested meter role inside disclosure button")
	}
	if err := tt.Click("Execution Plan"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Fatal("header with custom leading slot failed to toggle")
	}
}

func BenchmarkExpandableCardRebuild(b *testing.B) {
	for _, open := range []bool{false, true} {
		name := "closed"
		if open {
			name = "open"
		}
		b.Run(name, func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(360).Children(func() {
					card.ExpandableCard(c, &open, card.ExpandableCardOptions{Title: "Environment", Description: "Local node"}, func() {
						ui.Text(c, "Model")
						ui.Text(c, "CLI")
						ui.Text(c, "Workspace")
					})
				})
			}, 500, 400)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestExpandableCardFoldStopsHiddenBodySpinner(t *testing.T) {
	open := true
	items := []checklist.TodoItem{
		{ID: "run", Title: "Running step", Status: checklist.TodoInProgress},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		card.ExpandableCard(c.Key("plan"), &open, card.ExpandableCardOptions{Title: "Plan"}, func() {
			checklist.TodoList(c, checklist.TodoOptions{Title: "Steps", Items: items})
		})
	}, 360, 220)
	if !tt.FramePending() {
		t.Fatal("open card with running TodoList did not schedule spinner frames")
	}
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("folded card retained running body spinner while task stayed in progress")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, "Steps"); ok {
		t.Fatal("folded card still mounted TodoList rows")
	}
}

func TestExpandableCardClicksThroughHeaderGlyphs(t *testing.T) {
	var open [2]bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Gap(12).Children(func() {
			for i, title := range []string{"With action", "Without action"} {
				o := card.ExpandableCardOptions{Flat: true, Icon: icons.FileText(), Title: title}
				if i == 0 {
					o.Actions = func() { button.Button(c, "Refresh", button.Options{}) }
				}
				card.ExpandableCard(c.Key(title), &open[i], o, func() { ui.Text(c, "Details") })
			}
		})
	}, 400, 320)
	var priorX int
	for i, title := range []string{"With action", "Without action"} {
		row, ok := tt.AccessByRole(ui.RoleDisclosure, title)
		if !ok {
			t.Fatal(title)
		}
		cy := int(row.Bounds.Y + row.Bounds.H/2)
		// Locate painted glyphs inside the leading and trailing padding.
		glyphX := func(start, end int) int {
			img := tt.Image()
			for x := start; x < end; x++ {
				for y := cy - 5; y <= cy+5; y++ {
					if img.RGBAAt(x, y) != img.RGBAAt(x, cy-8) {
						return x
					}
				}
			}
			t.Fatalf("missing glyph in [%d,%d)", start, end)
			return 0
		}
		left, right := int(row.Bounds.X), int(row.Bounds.X+row.Bounds.W)
		arrow := glyphX(right-21, right-6)
		if i > 0 && arrow != priorX {
			t.Fatalf("chevron x %d, want %d", arrow, priorX)
		}
		priorX = arrow
		icon := glyphX(left+8, left+22)
		tt.ClickAt(float32(arrow), float32(cy))
		if !open[i] {
			t.Fatal("chevron swallowed click", title)
		}
		tt.ClickAt(float32(icon), float32(cy))
		if open[i] {
			t.Fatal("leading icon swallowed click", title)
		}
		tt.Move(0, 0)
		tt.Advance(time.Second)
	}
}
