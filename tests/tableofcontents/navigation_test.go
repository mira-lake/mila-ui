package tableofcontents_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProgressBoundaries(t *testing.T) {
	items := []tableofcontents.Item{{ID: "a", Position: 100}, {ID: "b", Position: 500}, {ID: "tail", Position: 950}}
	for _, tc := range []struct {
		y     float32
		index int
	}{{0, -1}, {100, 0}, {500, 1}, {800, 2}} {
		i, f := tableofcontents.Progress(items, tableofcontents.Reading{Y: tc.y, Max: 800, Height: 200})
		if i != tc.index || f < 0 || f > 1 {
			t.Fatalf("y=%g got %d %g", tc.y, i, f)
		}
	}
	if i, _ := tableofcontents.Progress(nil, tableofcontents.Reading{}); i != -1 {
		t.Fatal(i)
	}
}

func TestNavigationIdentityKeyboardAndIdle(t *testing.T) {
	var state tableofcontents.State
	var chosen string
	initial := []tableofcontents.Item{
		{ID: "a", Label: "Repeated", Level: 1},
		{ID: "b", Label: "重复 Unicode 中文 heading wraps across multiple lines", Level: 3, Position: 400},
		{ID: "c", Label: "Repeated", Level: 2, Position: 800},
	}
	itemsSig := ui.NewSignalFunc(initial, slices.Equal)
	reading := ui.NewSignal(tableofcontents.Reading{Max: 900, Height: 200})
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, itemsSig, reading.Get, tableofcontents.Options{
			Height:     150,
			OnNavigate: func(id string) { chosen = id },
		})
	}, testkit.WithSize(180, 220))

	if err := h.Click(initial[1].Label); err != nil {
		t.Fatal(err)
	}
	if chosen != "b" {
		t.Fatal(chosen)
	}
	// Reordering the live headings preserves focus by ID.
	swapped := slices.Clone(itemsSig.Peek())
	swapped[1], swapped[2] = swapped[2], swapped[1]
	swapped[1].Position, swapped[2].Position = 400, 800
	itemsSig.Set(swapped)
	h.Frame()
	chosen = ""
	h.Key(0, ui.KeyEnter)
	if chosen != "b" {
		t.Fatalf("focus followed the previous index: activated %q", chosen)
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyEnter)
	if chosen != "a" {
		t.Fatal(chosen)
	}
	cur := reading.Peek()
	cur.Y = 650
	reading.Set(cur)
	h.Frame()
	h.Advance(time.Second)
	h.Advance(time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("static navigation keeps animating: pending=%v timers=%d", h.FrameRequested(), h.Timers())
	}
	itemsSig.Set([]tableofcontents.Item{{ID: "new", Label: "Replacement"}})
	h.Frame()
	h.Advance(time.Second)
	if err := h.Click("Replacement"); err != nil {
		t.Fatal(err)
	}
	if chosen != "new" {
		t.Fatal(chosen)
	}
}

func TestRowTurnoverKeepsElementsBounded(t *testing.T) {
	var state tableofcontents.State
	itemsSig := ui.NewSignalFunc([]tableofcontents.Item{{ID: "Initial row", Label: "Initial row"}}, slices.Equal)
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, itemsSig, tableofcontents.Reading{}, tableofcontents.Options{})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))

	h.Frame()
	wantNodes := len(h.AccessAll())
	for i := range 10 {
		id := fmt.Sprintf("Replacement %d", i)
		itemsSig.Set([]tableofcontents.Item{{ID: id, Label: id}})
		h.Frame()
		if !h.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		if got := len(h.AccessAll()); got != wantNodes {
			t.Fatalf("replacement %d produced %d access nodes, want %d", i, got, wantNodes)
		}
	}
}

func TestNavigationHoverAndPressUseSemanticSurfaces(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			var state tableofcontents.State
			var activated string
			h := testkit.New(t, func() {
				tableofcontents.Navigation(&state, []tableofcontents.Item{{ID: "intro", Label: "Introduction"}},
					tableofcontents.Reading{ActiveID: "intro"},
					tableofcontents.Options{OnNavigate: func(id string) { activated = id }})
			}, testkit.WithSize(320, 140), testkit.WithAppearanceOptions(options))

			tok := h.Tokens().Peek()
			row, ok := h.AccessByRole(ui.RoleButton, "Introduction")
			if !ok {
				t.Fatal("heading button is missing")
			}
			pt := ui.Point{X: row.Bounds.X + row.Bounds.W - 16, Y: row.Bounds.Y + row.Bounds.H/2}
			check := func(phase string, want s.Color) {
				t.Helper()
				got := h.Image().RGBAAt(int(pt.X), int(pt.Y))
				if got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
					t.Fatalf("%s heading face = %v, want %v", phase, got, want)
				}
			}
			h.MoveTo(pt)
			check("hovered", tok.Surface.Hover)
			h.Press(pt, 0)
			check("pressed", tok.Surface.Pressed)
			h.Release(pt)
			if activated != "intro" {
				t.Fatalf("heading activated %q, want intro", activated)
			}
		})
	}

	t.Run("live-theme-switch-preserves-focus", func(t *testing.T) {
		var state tableofcontents.State
		var activated string
		h := testkit.New(t, func() {
			tableofcontents.Navigation(&state, []tableofcontents.Item{
				{ID: "intro", Label: "Introduction", Position: 0},
				{ID: "body", Label: "Body", Position: 100},
			}, tableofcontents.Reading{Y: 200, Max: 200, Height: 50}, tableofcontents.Options{
				OnNavigate: func(id string) { activated = id },
			})
		}, testkit.WithSize(320, 140), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithReduceMotion(true))

		if err := h.Focus("Body"); err != nil {
			t.Fatal(err)
		}
		for _, next := range []theme.AppearanceOptions{
			{Mode: theme.AppearanceDark},
			{Mode: theme.AppearanceBlack},
			{Mode: theme.AppearanceBlack, HighContrast: true},
			{Mode: theme.AppearanceLight},
		} {
			h.SetAppearanceOptions(next)
			if !h.Focused("Body") {
				t.Fatalf("theme switch %+v dropped keyboard focus", next)
			}
			row := directoryButton(t, h, "Body").Bounds
			pt := ui.Point{X: row.X + row.W - 16, Y: row.Y + row.H/2}
			h.MoveTo(pt)
			want := h.Tokens().Peek().Surface.Hover
			got := h.Image().RGBAAt(int(pt.X), int(pt.Y))
			if got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
				t.Fatalf("after theme switch %+v hover = %v, want %v", next, got, want)
			}
			checkDot(t, h.Image(), row.X+4, row.Y+row.H-5, markColor(h))
		}
		h.Key(0, ui.KeyEnter)
		if activated != "body" {
			t.Fatalf("activated %q after theme switches, want body", activated)
		}
	})
}

func TestNavigationRetiresStateOnUnmountAndStateReplacement(t *testing.T) {
	// Close must be nil-safe and idempotent.
	var nilState *tableofcontents.State
	nilState.Reset()

	for _, unmount := range []bool{false, true} {
		t.Run(fmt.Sprintf("unmount=%t", unmount), func(t *testing.T) {
			items := []tableofcontents.Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}
			mounted := ui.NewSignal(true)
			stateSig := ui.NewSignal(new(tableofcontents.State))
			h := testkit.New(t, func() {
				ui.Show(mounted.Get, func() {
					ui.Dynamic(func() {
						st := stateSig.Get()
						tableofcontents.Navigation(st, items, tableofcontents.Reading{}, tableofcontents.Options{})
					})
				})
			}, testkit.WithSize(500, 260), testkit.WithReduceMotion(true))

			wantNodes := len(h.AccessAll())
			for range 12 {
				prev := stateSig.Peek()
				if unmount {
					mounted.Set(false)
					h.Frame()
				}
				stateSig.Set(new(tableofcontents.State))
				mounted.Set(true)
				h.Frame()
				prev.Reset()
				prev.Reset()
				if !h.HasText("Third") || len(h.AccessAll()) != wantNodes {
					t.Fatalf("access nodes = %d after turnover, want %d", len(h.AccessAll()), wantNodes)
				}
			}
		})
	}
}

func TestNavigationMirrorsNestedPaddingAndProgressLane(t *testing.T) {
	items := []tableofcontents.Item{
		{ID: "first", Label: "Chapter", Level: 1},
		{ID: "nested", Label: "Section", Level: 3, Position: 80},
		{ID: "end", Label: "End", Level: 2, Position: 160},
	}
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(dir), func(t *testing.T) {
			var state tableofcontents.State
			reading := ui.NewSignal(tableofcontents.Reading{Y: 115, Max: 180, Height: 30})
			h := testkit.New(t, func() {
				tableofcontents.Navigation(&state, items, reading.Get, tableofcontents.Options{
					Height: 120,
				})
			}, testkit.WithSize(156, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetDirection(dir)
			h.Frame()
			img := h.Image()
			inkInset := func(label string, laneClearance int) int {
				t.Helper()
				btn, ok := h.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("heading %q missing", label)
				}
				for x := laneClearance; x < int(btn.Bounds.W); x++ {
					at := int(btn.Bounds.X) + x
					if dir == ui.RightToLeft {
						at = int(btn.Bounds.X+btn.Bounds.W) - 1 - x
					}
					for y := int(btn.Bounds.Y) + 6; y < int(btn.Bounds.Y+btn.Bounds.H)-5; y++ {
						pixel := img.RGBAAt(at, y)
						if pixel.R < 175 && pixel.G < 175 && pixel.B < 175 {
							return x
						}
					}
				}
				t.Fatalf("heading %q did not paint", label)
				return 0
			}
			if p, q := inkInset("Chapter", 16), inkInset("Section", 36); p < 24 || p > 27 || q < 48 || q > 51 {
				t.Fatalf("logical start ink insets are %v and %v, want close to 24 and 48", p, q)
			}
			first := directoryButton(t, h, "Chapter").Bounds
			nested := directoryButton(t, h, "Section").Bounds
			end := directoryButton(t, h, "End").Bounds
			laneX := func(inset float32) float32 {
				if dir == ui.RightToLeft {
					return first.X + first.W - inset
				}
				return first.X + inset
			}
			_, fraction := tableofcontents.Progress(items, reading.Peek())
			checkDot(t, img, laneX(28), nested.Y+fraction*(end.Y-nested.Y), markColor(h))
			// Compare the read stroke against the same lane before reading starts.
			x, y := int(laneX(4)), int(first.Y+first.H/2)
			stroke := img.RGBAAt(x, y)
			next := reading.Peek()
			next.Y = 0
			reading.Set(next)
			h.Frame()
			if h.Image().RGBAAt(x, y) == stroke {
				t.Fatal("missing mirrored read stroke")
			}
		})
	}
}

func TestNavigationFocusForRepeatedAndEmptyIDs(t *testing.T) {
	items := []tableofcontents.Item{
		{ID: "part", Label: "Overview"},
		{Label: "First untitled section"},
		{ID: "part", Label: "Details"},
		{Label: "Second untitled section"},
		{ID: "part#2", Label: "Appendix"},
	}
	var state tableofcontents.State
	var chosen []string
	itemsSig := ui.NewSignalFunc(items, slices.Equal)
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, itemsSig, tableofcontents.Reading{}, tableofcontents.Options{
			Height:     210,
			OnNavigate: func(id string) { chosen = append(chosen, id) },
		})
	}, testkit.WithSize(320, 280))

	if err := h.Click("Overview"); err != nil {
		t.Fatal(err)
	}
	for i, item := range items {
		if i > 0 {
			h.Key(0, ui.KeyDown)
		}
		chosen = nil
		h.Key(0, ui.KeyEnter)
		if !h.Focused(item.Label) || len(chosen) != 1 || chosen[0] != item.ID {
			t.Fatalf("row %q: focused=%v, navigation=%q", item.Label, h.Focused(item.Label), chosen)
		}
	}
	// Move an unrelated heading before the focused second occurrence.
	h.Key(0, ui.KeyUp)
	reordered := append([]tableofcontents.Item{items[4]}, items[:4]...)
	itemsSig.Set(reordered)
	h.Frame()
	if !h.Focused("Second untitled section") {
		t.Fatal("moving a different ID lost the focused heading")
	}
	h.Key(0, ui.KeyHome)
	if !h.Focused("Appendix") {
		t.Fatal("Home did not follow the new order")
	}
}

func TestReplacedHeadingDoesNotReceivePendingClick(t *testing.T) {
	var state tableofcontents.State
	itemsSig := ui.NewSignalFunc([]tableofcontents.Item{{ID: "start", Label: "Introduction"}}, slices.Equal)
	var chosen []string
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, itemsSig, tableofcontents.Reading{}, tableofcontents.Options{
			OnNavigate: func(id string) { chosen = append(chosen, id) },
		})
	}, testkit.WithSize(260, 180))

	box := directoryButton(t, h, "Introduction").Bounds
	pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
	h.Press(pt, 0)
	itemsSig.Set([]tableofcontents.Item{{ID: "end", Label: "Conclusion"}})
	h.Frame()
	h.Release(pt)
	if len(chosen) != 0 {
		t.Fatalf("replacing a pressed heading navigated to %q", chosen)
	}
}

func TestNavigationWithoutCallerState(t *testing.T) {
	chosen := ""
	h := testkit.New(t, func() {
		tableofcontents.Navigation(nil, []tableofcontents.Item{{ID: "first", Label: "First"}}, tableofcontents.Reading{}, tableofcontents.Options{
			OnNavigate: func(id string) { chosen = id },
		})
	}, testkit.WithSize(200, 140))

	h.Frame()
	if err := h.Click("First"); err != nil || chosen != "first" {
		t.Fatalf("activation = %q, %v", chosen, err)
	}
}

func TestNavigationTypedNilSourcesAndCallerCallbacksPreserved(t *testing.T) {
	var (
		nilItems   *ui.Signal[[]tableofcontents.Item]
		nilReading func() tableofcontents.Reading
	)
	drawOverCount := 0
	observed := 0
	chosen := ""
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			tableofcontents.Navigation(nil, nilItems, nilReading, tableofcontents.Options{})
			tableofcontents.Navigation(nil, []tableofcontents.Item{
				{ID: "one", Label: "One"},
				{ID: "two", Label: "Two", Position: 100},
			}, tableofcontents.Reading{Y: 100, Max: 200, Height: 40}, tableofcontents.Options{
				Label:      prop.Str("Guide"),
				Height:     140,
				OnNavigate: func(id string) { chosen = id },
			}).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				drawOverCount++
			}).ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					observed++
				}
			})
		})
	}, testkit.WithSize(220, 260), testkit.WithReduceMotion(true))

	if drawOverCount == 0 {
		t.Fatal("caller DrawOver on Navigation root was clobbered")
	}
	if _, ok := h.AccessByRole(ui.RoleNavigation, "Guide"); !ok {
		t.Fatal("static Label prop.Str was not applied")
	}
	if err := h.Click("Two"); err != nil {
		t.Fatal(err)
	}
	if chosen != "two" {
		t.Fatalf("chosen = %q, want two", chosen)
	}
	if observed == 0 {
		t.Fatal("caller ObserveInput on Navigation root was clobbered")
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("static navigation with typed-nil sources did not stay idle: pending=%v timers=%d",
			h.FrameRequested(), h.Timers())
	}
}

func TestDirectoryFocusShowsBothSides(t *testing.T) {
	var state tableofcontents.State
	items := []tableofcontents.Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}
	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, tableofcontents.Reading{}, tableofcontents.Options{Height: 120, OnNavigate: func(string) {}})
	}, testkit.WithSize(220, 180))
	h.MustFocus("First")
	before := h.Image()
	h.Key(0, ui.KeyDown)
	row := directoryButton(t, h, "Second")
	after := h.Image()
	y := int(row.Bounds.Y + row.Bounds.H/2)
	for _, edge := range []int{int(row.Bounds.X), int(row.Bounds.X + row.Bounds.W)} {
		visible := false
		for x := edge - 4; x <= edge+4; x++ {
			visible = visible || before.RGBAAt(x, y) != after.RGBAAt(x, y)
		}
		if !row.Focused || !visible {
			t.Errorf("missing focus at %d on %v", edge, row.Bounds)
		}
	}
}
