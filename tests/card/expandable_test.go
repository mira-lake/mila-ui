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

func TestExpandableCardExplicitReduceMotionInstantWithoutSystemPref(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			open := false
			var bounds ui.Rect
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				ui.Column(c).Width(420).Padding(8).Children(func() {
					o := card.ExpandableCardOptions{
						Flat:              flat,
						LeadingDisclosure: flat,
						Title:             "Section",
						ReduceMotion:      true,
					}
					if !flat {
						o.Width = 260
						o.ExpandedWidth = 380
					}
					e := card.ExpandableCard(c, &open, o, func() {
						ui.Text(c, "Detail line 1").Height(24)
						ui.Text(c, "Detail line 2").Height(24)
					})
					bounds = e.Bounds()
				})
			}, 460, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
			tt.Frame()
			tt.Frame()
			closedH := bounds.H

			// Click to expand: must settle immediately on the click frame with
			// zero pending disclosure/arrow animation frames.
			if err := tt.Click("Section"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !open {
				t.Fatal("explicit ReduceMotion disclosure did not open on click")
			}
			if !tt.HasText("Detail line 1") || !tt.HasText("Detail line 2") {
				t.Fatal("details were not immediately visible after click")
			}
			immediateBounds := bounds
			immediateImg := *tt.Image()
			immediatePixels := append([]uint8(nil), immediateImg.Pix...)
			if immediateBounds.H <= closedH+30 {
				t.Fatalf("expected immediate full open height > %.1f, got %.1f", closedH+30, immediateBounds.H)
			}
			if !flat && immediateBounds.W != 380 {
				t.Fatalf("expected immediate expanded width 380, got %.1f", immediateBounds.W)
			}
			if tt.FramePending() {
				t.Fatal("explicit ReduceMotion disclosure scheduled pending animation frames")
			}
			beforeAdvance := builds
			// Intermediate step (60ms into what would be a 200ms CollapsibleBase animation)
			// must trigger zero animation rebuilds and produce identical pixels/bounds.
			tt.Advance(60 * time.Millisecond)
			if builds != beforeAdvance {
				t.Fatalf("explicit ReduceMotion triggered %d intermediate animation rebuilds", builds-beforeAdvance)
			}
			tt.Advance(time.Second)
			tt.Frame()
			if bounds != immediateBounds {
				t.Fatalf("bounds changed after settling: immediate=%+v settled=%+v", immediateBounds, bounds)
			}
			settledPix := tt.Image().Pix
			if len(settledPix) != len(immediatePixels) {
				t.Fatalf("image size mismatch: %d vs %d", len(immediatePixels), len(settledPix))
			}
			for i := range settledPix {
				if settledPix[i] != immediatePixels[i] {
					t.Fatalf("pixel mismatch at byte %d: immediate frame differed from settled frame (arrow or height still animating)", i)
				}
			}

			// Keyboard Space and accessibility role/expanded must remain intact.
			disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Section")
			if !ok || !disc.Expanded {
				t.Fatalf("expected expanded RoleDisclosure, got ok=%v expanded=%v", ok, disc.Expanded)
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if open || tt.HasText("Detail line 1") {
				t.Fatalf("Space did not immediately close disclosure: open=%v", open)
			}
			if tt.FramePending() {
				t.Fatal("closing under explicit ReduceMotion scheduled pending animation frames")
			}
			disc, ok = tt.AccessByRole(ui.RoleDisclosure, "Section")
			if !ok || disc.Expanded {
				t.Fatalf("expected collapsed RoleDisclosure after Space, got ok=%v expanded=%v", ok, disc.Expanded)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !open || !tt.HasText("Detail line 1") {
				t.Fatalf("Enter did not immediately reopen disclosure: open=%v", open)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if open || !tt.Focused("Section") {
				t.Fatalf("Escape did not close and focus disclosure: open=%v focused=%v", open, tt.Focused("Section"))
			}
		})
	}
}
