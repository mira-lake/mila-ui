package card_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestExpandableCardIndependentActionsKeysAndRetainedEditor(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			open := ui.NewSignal(false)
			other := ui.NewSignal(false)
			actions := 0
			draft := ui.NewSignal("first")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Gap(12)).Children(func() {
					card.ExpandableCard(open, card.ExpandableCardOptions{Flat: flat, Title: prop.Str("First"), Actions: func() {
						button.Button("Refresh", button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { actions++ })
					}}, func() { ui.TextInput(draft).Label("Draft") })
					card.ExpandableCard(other, card.ExpandableCardOptions{Flat: flat, Title: prop.Str("Second")}, func() { ui.Text("Other details") })
				})
			}, testkit.WithSize(500, 500))
			tt := h.Tester
			if tt.HasText("Draft") {
				t.Fatal("folded details are exposed")
			}
			if err := tt.Click("Refresh"); err != nil {
				t.Fatal(err)
			}
			if open.Peek() || actions != 1 {
				t.Fatal("independent action also changed the disclosure")
			}
			if err := tt.Click("First"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !open.Peek() || other.Peek() || !tt.HasText("Draft") {
				t.Fatal("disclosure crossed card identities or failed to open")
			}
			if err := tt.Click("Draft"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("edited")
			if draft.Peek() != "edited" {
				t.Fatal("native editor did not receive input")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if open.Peek() || !tt.Focused("First") || tt.HasText("Draft") {
				t.Fatal("Escape did not fold details and return native focus")
			}
			tt.Key(0, ui.KeySpace)
			tt.Advance(time.Second)
			if err := tt.Click("Draft"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if draft.Peek() != "first" {
				t.Fatal("folding discarded native undo state")
			}
			if err := tt.Click("Second"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if !open.Peek() || !other.Peek() {
				t.Fatal("opening another card closed its neighbor")
			}
		})
	}
}

func TestExpandableCardFixedWidthOverviewAndReducedMotion(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			open := ui.NewSignal(false)
			count := ui.NewSignal(2)
			var cardEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360)).Children(func() {
					cardEl = card.ExpandableCard(open, card.ExpandableCardOptions{
						Flat:     flat,
						Title:    prop.Str("Plan"),
						Summary:  func() { ui.Text("Summary") },
						Overview: func() { ui.Text("Always visible") },
					}, func() {
						ui.Text("Details")
						ui.Text(func() string { return fmt.Sprint(count.Get()) })
					})
				})
			}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			before := cardEl.Bounds()
			if !tt.HasText("Always visible") || tt.HasText("Details") {
				t.Fatal("overview and details have the same lifetime")
			}
			if err := tt.Click("Plan"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
			afterBounds := cardEl.Bounds()
			if afterBounds.X != before.X || afterBounds.W != before.W || !tt.HasText("Details") {
				t.Fatalf("fixed-width reduced-motion expansion: before=%+v after=%+v details=%v req=%v", before, afterBounds, tt.HasText("Details"), tt.FrameRequested())
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("reduced-motion panel did not settle: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
			}
			count.Set(3)
			tt.Frame()
			if !open.Peek() || !tt.HasText("3") {
				t.Fatal("snapshot update replaced the open preference")
			}
		})
	}
}

func TestExpandableCardMorphClampsAndReverses(t *testing.T) {
	open := ui.NewSignal(false)
	var cardEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			cardEl = card.ExpandableCard(open, card.ExpandableCardOptions{Title: prop.Str("Morph"), Width: 260, ExpandedWidth: 420}, func() { ui.Text("Details") })
		})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	tt.Advance(time.Second)
	tt.Frame()
	before := cardEl.Bounds().W
	if err := tt.Click("Morph"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	mid := cardEl.Bounds()
	if mid.W <= before || mid.W >= 420 {
		t.Fatalf("missing native intermediate width: %v (before=%v)", mid, before)
	}
	if err := tt.Click("Morph"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	closed := cardEl.Bounds()
	if open.Peek() || closed.W != before || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("reversal did not settle at its closed size: open=%v w=%v before=%v req=%v timers=%d", open.Peek(), closed.W, before, tt.FrameRequested(), tt.Timers())
	}
	tt.SetReduceMotion(true)
	open.Set(true)
	tt.Frame()
	tt.Resize(240, 400)
	tt.Frame()
	narrow := cardEl.Bounds()
	if narrow.X < 12 || narrow.X+narrow.W > 228 || narrow.W <= 0 {
		t.Fatalf("morph escaped its narrow host: %+v", narrow)
	}
}

func TestExpandableCardLeadingSlot(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Execution Plan"),
				Leading: func() {
					progressring.Ring(5, 3, progressring.Options{
						InProgress: func() int { return 1 },
						Size:       progressring.Large,
						Center:     prop.Str("3"),
					})
				},
			}, func() { ui.Text("Details") })
		})
	}, testkit.WithSize(420, 300))
	tt := h.Tester
	if !tt.HasText("3") || !tt.HasText("Execution Plan") {
		t.Fatal("leading progress ring center numeral or title missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleMeter, "Progress"); ok {
		t.Fatal("leading slot leaked nested meter role inside disclosure button")
	}
	if err := tt.Click("Execution Plan"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("header with custom leading slot failed to toggle")
	}
}

func benchmarkExpandableCard(b *testing.B, expanded bool) (*testkit.Harness, *ui.Signal[bool]) {
	open := ui.NewSignal(expanded)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{Title: prop.Str("Environment"), Description: prop.Str("Local node")}, func() {
				ui.Text("Model")
				ui.Text("CLI")
				ui.Text("Workspace")
			})
		})
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	h.Frame()

	return h, open
}

func BenchmarkExpandableCardWarmFrame(b *testing.B) {
	for _, name := range []string{"closed", "open"} {
		b.Run(name, func(b *testing.B) {
			h, _ := benchmarkExpandableCard(b, name == "open")
			b.ReportAllocs()
			for b.Loop() {
				h.Frame()
			}
		})
	}
}

func BenchmarkExpandableCardToggle(b *testing.B) {
	h, open := benchmarkExpandableCard(b, false)
	pt := h.MustAccessByRole(ui.RoleDisclosure, "Environment").Bounds.Center()
	for _, want := range []bool{true, false} {
		h.ClickAt(pt)
		if h.HasText("Model") != want || open.Peek() != want {
			b.Fatalf("expected expanded=%t", want)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		want := !open.Peek()
		h.ClickAt(pt)
		if open.Peek() != want {
			b.Fatalf("expected expanded=%t", want)
		}
	}
}

func TestExpandableCardFoldStopsHiddenBodySpinner(t *testing.T) {
	open := ui.NewSignal(true)
	items := []todo.Item{
		{ID: "run", Title: "Running step", Status: todo.InProgress},
	}
	h := testkit.New(t, func() {
		card.ExpandableCard(open, card.ExpandableCardOptions{Title: prop.Str("Plan")}, func() {
			todo.List(items, todo.Options{Title: prop.Str("Steps")})
		})
	}, testkit.WithSize(360, 220), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("open card with running todo.List did not schedule spinner frames")
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("folded card retained running body spinner while task stayed in progress: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	if _, ok := tt.AccessByRole(ui.RoleList, "Steps"); ok {
		t.Fatal("folded card still mounted todo.List rows")
	}
}

func TestExpandableCardClicksThroughHeaderGlyphs(t *testing.T) {
	open := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(12)).Children(func() {
			for i, title := range []string{"With action", "Without action"} {
				o := card.ExpandableCardOptions{Flat: true, Icon: icons.FileText(), Title: prop.Str(title)}
				if i == 0 {
					o.Actions = func() { button.Button("Refresh", button.Options{}) }
				}
				card.ExpandableCard(open[i], o, func() { ui.Text("Details") })
			}
		})
	}, testkit.WithSize(400, 320))
	tt := h.Tester
	var priorX int
	for i, title := range []string{"With action", "Without action"} {
		row, ok := tt.AccessByRole(ui.RoleDisclosure, title)
		if !ok {
			t.Fatal(title)
		}
		cy := int(row.Bounds.Y + row.Bounds.H/2)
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
		tt.ClickAt(ui.Point{X: float32(arrow), Y: float32(cy)})
		if !open[i].Peek() {
			t.Fatal("chevron swallowed click", title)
		}
		tt.ClickAt(ui.Point{X: float32(icon), Y: float32(cy)})
		if open[i].Peek() {
			t.Fatal("leading icon swallowed click", title)
		}
		tt.MoveTo(ui.Point{X: 0, Y: 0})
		tt.Advance(time.Second)
	}
}

func TestExpandableCardExplicitReduceMotionInstantWithoutSystemPref(t *testing.T) {
	for _, flat := range []bool{false, true} {
		t.Run(fmt.Sprintf("flat=%t", flat), func(t *testing.T) {
			open := ui.NewSignal(false)
			var cardEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
					theme.WithReducedMotion(ui.NewSignal(true), func() {
						o := card.ExpandableCardOptions{
							Flat:              flat,
							LeadingDisclosure: flat,
							Title:             prop.Str("Section"),
						}
						if !flat {
							o.Width = 260
							o.ExpandedWidth = 380
						}
						cardEl = card.ExpandableCard(open, o, func() {
							ui.Text("Detail line 1").Style(s.Height(24))
							ui.Text("Detail line 2").Style(s.Height(24))
						})
					})
				})
			}, testkit.WithSize(460, 320), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(false))
			tt := h.Tester
			tt.Frame()
			tt.Frame()
			closedH := cardEl.Bounds().H

			// Click to expand: must settle immediately on the click frame with
			// zero pending disclosure/arrow animation frames or timers.
			if err := tt.Click("Section"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !open.Peek() {
				t.Fatal("explicit ReduceMotion disclosure did not open on click")
			}
			if !tt.HasText("Detail line 1") || !tt.HasText("Detail line 2") {
				t.Fatal("details were not immediately visible after click")
			}
			immediateBounds := cardEl.Bounds()
			immediateImg := *tt.Image()
			immediatePixels := append([]uint8(nil), immediateImg.Pix...)
			if immediateBounds.H <= closedH+30 {
				t.Fatalf("expected immediate full open height > %.1f, got %.1f", closedH+30, immediateBounds.H)
			}
			if !flat && immediateBounds.W != 380 {
				t.Fatalf("expected immediate expanded width 380, got %.1f", immediateBounds.W)
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("explicit ReduceMotion disclosure scheduled pending work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
			}
			before := tt.Stats()
			tt.Advance(60 * time.Millisecond)
			after := tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured {
				t.Fatalf("explicit ReduceMotion triggered intermediate layout/element work: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
			}
			tt.Advance(time.Second)
			tt.Frame()
			if settledBounds := cardEl.Bounds(); settledBounds != immediateBounds {
				t.Fatalf("bounds changed after settling: immediate=%+v settled=%+v", immediateBounds, settledBounds)
			}
			settledPix := tt.Image().Pix
			if len(settledPix) != len(immediatePixels) {
				t.Fatalf("image size mismatch: %d vs %d", len(immediatePixels), len(settledPix))
			}
			for i := range settledPix {
				if settledPix[i] != immediatePixels[i] {
					t.Fatalf("pixel mismatch at byte %d: immediate frame differed from settled frame", i)
				}
			}

			// Keyboard Space and accessibility role/expanded must remain intact.
			disc, ok := tt.AccessByRole(ui.RoleDisclosure, "Section")
			if !ok || !disc.Expanded {
				t.Fatalf("expected expanded RoleDisclosure, got ok=%v expanded=%v", ok, disc.Expanded)
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if open.Peek() || tt.HasText("Detail line 1") {
				t.Fatalf("Space did not immediately close disclosure: open=%v", open.Peek())
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("closing under explicit ReduceMotion scheduled work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
			}
			disc, ok = tt.AccessByRole(ui.RoleDisclosure, "Section")
			if !ok || disc.Expanded {
				t.Fatalf("expected collapsed RoleDisclosure after Space, got ok=%v expanded=%v", ok, disc.Expanded)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !open.Peek() || !tt.HasText("Detail line 1") {
				t.Fatalf("Enter did not immediately reopen disclosure: open=%v", open.Peek())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if open.Peek() || !tt.Focused("Section") {
				t.Fatalf("Escape did not close and focus disclosure: open=%v focused=%v", open.Peek(), tt.Focused("Section"))
			}
		})
	}
}

func TestExpandableCardPendingDescription(t *testing.T) {
	open := ui.NewSignal(true)
	var src *ui.AsyncSource[string]
	h := testkit.New(t, func() {
		desc, supply := ui.NewAsyncSource[string]()
		src = supply
		card.ExpandableCard(open, card.ExpandableCardOptions{
			Title: prop.Str("Details"), Description: desc.Get,
		}, func() { ui.Text("Body") })
	}, testkit.WithReduceMotion(true))
	if !h.HasText("Body") {
		t.Fatal("pending description hid expanded body")
	}
	open.Set(false)
	h.Frame()
	if h.HasText("Body") {
		t.Fatal("pending description blocked collapse")
	}
	src.Resolve("Summary")
	h.Frame()
	if !h.HasText("Summary") || h.HasText("Body") {
		t.Fatal("description did not update independently")
	}
}

func TestFlatCardPendingDescriptionHeight(t *testing.T) {
	var src *ui.AsyncSource[string]
	h := testkit.New(t, func() {
		desc, supply := ui.NewAsyncSource[string]()
		src = supply
		ui.Column().Children(func() {
			for _, title := range []string{"Plain", "Pending"} {
				opts := card.ExpandableCardOptions{Flat: true, Title: prop.Str(title)}
				if title == "Pending" {
					opts.Description = desc.Get
				}
				card.ExpandableCard(ui.NewSignal(false), opts, func() { ui.Text("Body") })
			}
		})
	})
	height := func(title string) float32 { return h.MustAccessByRole(ui.RoleDisclosure, title).Bounds.H }
	plain := height("Plain")
	if got := height("Pending"); got != plain {
		t.Errorf("pending header height = %v, want %v", got, plain)
	}
	src.Resolve("Summary")
	h.Frame()
	if !h.HasText("Summary") || height("Pending") <= plain {
		t.Fatal("resolved description did not take its own line")
	}
}
