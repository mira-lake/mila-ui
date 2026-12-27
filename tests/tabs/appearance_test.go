package tabs_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func assertZeroComponentTimersAndIdle(t *testing.T, h *testkit.Harness, baselineTimers int) {
	t.Helper()
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("expected immediate idle state without animation/frame request: %s", framePendingDesc(h))
	}
	if got := h.Timers(); got > baselineTimers {
		t.Fatalf("component leaked timers above baseline: timers=%d baseline=%d (%s)", got, baselineTimers, framePendingDesc(h))
	}
	before := h.Stats().Frames
	h.Advance(2 * time.Second)
	if after := h.Stats().Frames; after != before || h.Animating() || h.FrameRequested() || h.Timers() > baselineTimers {
		t.Fatalf("expected zero frames across 2s advance: frames=%d timers=%d baseline=%d (%s)",
			after-before, h.Timers(), baselineTimers, framePendingDesc(h))
	}
}

func framePendingDesc(h *testkit.Harness) string {
	d, ok := h.NextTimer()
	return fmt.Sprintf("anim=%v req=%v timers=%d nextTimer=(%v,%v)", h.Animating(), h.FrameRequested(), h.Timers(), d, ok)
}

// shortMotionPending reports active animation frames or short animation/auto-scroll
// timers (<= 40ms), excluding longer hover tooltip delay timers.
func shortMotionPending(h *testkit.Harness) bool {
	if h.Animating() || h.FrameRequested() {
		return true
	}
	if d, ok := h.NextTimer(); ok && d <= 40*time.Millisecond {
		return true
	}
	return false
}

func tabPixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func moveSliceItem[T any](items []T, from, to int) []T {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return items
	}
	next := slices.Clone(items)
	item := next[from]
	next = append(next[:from], next[from+1:]...)
	next = append(next[:to], append([]T{item}, next[to:]...)...)
	return next
}

func indexOfString(items []string, target string) int {
	for i, v := range items {
		if v == target {
			return i
		}
	}
	return -1
}

func tabCenter(t *testing.T, h *testkit.Harness, label string) (float32, float32, ui.Rect) {
	t.Helper()
	info, ok := h.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("missing tab %q", label)
	}
	b := info.Bounds
	return b.X + b.W/2, b.Y + b.H/2, b
}

func rectContains(outer, inner ui.Rect, tol float32) bool {
	return inner.X >= outer.X-tol &&
		inner.Y >= outer.Y-tol &&
		inner.X+inner.W <= outer.X+outer.W+tol &&
		inner.Y+inner.H <= outer.Y+outer.H+tol
}

func accessInRect(h *testkit.Harness, container ui.Rect, role ui.AccessRole, name string) (ui.AccessInfo, bool) {
	for _, a := range h.AccessAll() {
		if a.Role == role && a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 && rectContains(container, a.Bounds, 1) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func clickAccess(h *testkit.Harness, a ui.AccessInfo) {
	h.ClickAt(pt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2))
}

func assertNoScrollArrows(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to earlier tabs"); ok {
		t.Fatal("unexpected backward scroll arrow in TabOverflowCompress mode")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
		t.Fatal("unexpected forward scroll arrow in TabOverflowCompress mode")
	}
}

func assertNoIdleFrames(t *testing.T, h *testkit.Harness) {
	t.Helper()
	h.Advance(200 * time.Millisecond)
	before := h.Stats().Frames
	h.Advance(2 * time.Second)
	if after := h.Stats().Frames; after != before || h.MotionPending() {
		t.Fatalf("expected zero idle frames, got %d frames (%s)", after-before, framePendingDesc(h))
	}
}

func TestTabsSemanticSurfacesAndFocus(t *testing.T) {
	variants := []struct {
		name string
		kind tabs.Variant
	}{
		{"line", tabs.Line}, {"card", tabs.Card}, {"deck", tabs.Deck},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			for _, variant := range variants {
				t.Run(fmt.Sprintf("%v/highContrast=%t/%s", mode, highContrast, variant.name), func(t *testing.T) {
					appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
					tok := appearance.Tokens()
					host := tok.Surface.Canvas
					if mode == theme.AppearanceBlack {
						host = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens().Surface.Base
					}
					selected := ui.NewSignal("first")
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
							tabs.Tabs(selected, []tabs.Item{
								{ID: "first", Label: "Overview"},
								{ID: "second", Label: "History"},
								{ID: "third", Label: "Archived", Disabled: true},
							}, tabs.Options{Variant: variant.kind})
						})
					}, testkit.WithSize(320, 150), testkit.WithMode(mode), testkit.WithHighContrast(highContrast))

					tab := func(label string) ui.AccessInfo {
						t.Helper()
						entry, ok := h.AccessByRole(ui.RoleTab, label)
						if !ok {
							t.Fatalf("missing tab %q", label)
						}
						return entry
					}
					first, second := tab("Overview"), tab("History")
					b := first.Bounds
					if !first.Selected || second.Selected || !tab("Archived").Disabled {
						t.Fatal("initial tab semantics lost")
					}
					x, y := int(b.X+b.W/2), int(b.Y)
					assertPixel := func(part string, px, py int, want color.RGBA) {
						t.Helper()
						if got := h.Image().RGBAAt(px, py); got != want {
							t.Errorf("%s pixel at (%d,%d) = %v, want %v", part, px, py, got, want)
						}
					}
					if variant.kind != tabs.Deck {
						assertPixel("selection mark", x, int(b.Y+b.H)-1, tabPixel(tok.Selection.Mark))
					} else {
						// The inset rail extends beyond the tabs.
						assertPixel("deck rail", 295, y+8, tabPixel(tok.Surface.Inset))
					}
					if variant.kind == tabs.Card {
						sb := second.Bounds
						assertPixel("inactive control border", int(sb.X+sb.W/2), int(sb.Y), tabPixel(tok.Border.Control))
					}
					if variant.kind != tabs.Line {
						if mode == theme.AppearanceBlack {
							assertPixel("OLED selection boundary", x, y, tabPixel(tok.Selection.Border))
						} else {
							assertPixel("raised selection face", x, y+7, tabPixel(tok.Surface.Raised))
						}
					}
					if mode == theme.AppearanceBlack {
						if variant.kind == tabs.Line {
							assertPixel("OLED line selection face", x, y+7, tabPixel(host))
						} else {
							assertPixel("OLED selection face", x, y+7, tabPixel(tok.Selection.Surface))
						}
						assertPixel("outside OLED strip", x, int(b.Y+b.H)+6, tabPixel(host))
					}
					h.Key(0, ui.KeyTab)
					if !h.Focused("Overview") {
						t.Fatal("native Tab did not focus the selected page")
					}
					img := h.Image()
					var focusedPixels int
					for py := y + 1; py < y+7; py++ {
						if img.RGBAAt(x, py) == tabPixel(tok.Focus.Ring) {
							focusedPixels++
						}
					}
					if focusedPixels != int(tok.Focus.Width) {
						t.Errorf("focus ring painted %d pixels, want %v", focusedPixels, tok.Focus.Width)
					}
					if variant.kind != tabs.Deck {
						assertPixel("selection mark with keyboard focus", x, int(b.Y+b.H)-1, tabPixel(tok.Selection.Mark))
					}
					h.Key(0, ui.KeyRight)
					if selected.Peek() != "second" || !h.Focused("History") || !tab("History").Selected {
						t.Fatal("arrow navigation lost selection or keyboard focus")
					}
					sb := first.Bounds
					h.MoveTo(pt(sb.X+sb.W/2, sb.Y+sb.H/2))
					wantHoverFace := tok.Surface.Hover
					if variant.kind == tabs.Line && mode != theme.AppearanceLight {
						wantHoverFace = host
					}
					assertPixel("unselected hover face", int(sb.X+sb.W/2), int(sb.Y)+7, tabPixel(wantHoverFace))
					h.Press(pt(sb.X+sb.W/2, sb.Y+sb.H/2), 0)
					assertPixel("unselected pressed face", int(sb.X+sb.W/2), int(sb.Y)+7, tabPixel(tok.Surface.Pressed))
					h.Release(pt(sb.X+sb.W/2, sb.Y+sb.H/2))
					if selected.Peek() != "first" {
						t.Fatal("pointer activation did not select the tab")
					}
				})
			}
		}
	}
}

func TestTabsDeckDividerFollowsDisabledState(t *testing.T) {
	selected := ui.NewSignal("first")
	disabled := ui.NewSignal(false)
	tok := theme.Resolve(theme.AppearanceLight, false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).
			Disabled(disabled).
			DimDisabled(false).
			Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "first", Label: "Overview"},
					{ID: "second", Label: "History"},
					{ID: "third", Label: "Details"},
				}, tabs.Options{Variant: tabs.Deck})
			})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	history := h.MustAccessByRole(ui.RoleTab, "History").Bounds
	details := h.MustAccessByRole(ui.RoleTab, "Details").Bounds
	divY := int(history.Y + history.H/2)
	hasDivider := func() bool {
		img := h.Image()
		rail := tabPixel(tok.Surface.Inset)
		// Exclude pixels partially covered by either tab's border.
		for x := int(math.Ceil(float64(history.X + history.W))); x < int(details.X); x++ {
			if img.RGBAAt(x, divY) != rail {
				return true
			}
		}
		return false
	}

	if !hasDivider() {
		t.Fatal("expected inactive Deck divider between History and Details at rest")
	}

	// Hovering an enabled inactive tab suppresses its adjacent divider.
	h.MoveTo(history.Center())
	if hasDivider() {
		t.Fatal("expected Deck divider to hide while hovering enabled History tab")
	}

	// Disabling the strip restores the divider from live Painter.Disabled state.
	disabled.Set(true)
	h.Frame()
	if !hasDivider() {
		t.Fatal("expected Deck divider to reappear when strip becomes disabled")
	}
	assertNoIdleFrames(t, h)
}

func TestTabsDeckUnselectedPointerBordersAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				selected := ui.NewSignal("first")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						tabs.Tabs(selected, []tabs.Item{
							{ID: "first", Label: "Overview"},
							{ID: "second", Label: "History"},
						}, tabs.Options{Variant: tabs.Deck})
					})
				}, testkit.WithSize(320, 140), testkit.WithMode(mode), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))

				tok := h.Tokens().Peek()
				second := h.MustAccessByRole(ui.RoleTab, "History").Bounds
				midX := int(second.X + second.W/2)
				topY := int(second.Y)
				center := pt(second.X+second.W/2, second.Y+second.H/2)

				wantHoverEdge := tok.Surface.Hover
				wantPressEdge := tok.Action.GhostBorderPressed
				if mode == theme.AppearanceBlack {
					if hc {
						wantHoverEdge = tok.Action.GhostBorderHover
						wantPressEdge = tok.Action.GhostBorderPressed
					} else {
						wantHoverEdge = tok.Surface.Hover
						wantPressEdge = tok.Surface.Pressed
					}
				} else if hc {
					wantHoverEdge = tok.Action.GhostBorderHover
				}

				h.MoveTo(center)
				if got, want := h.Image().RGBAAt(midX, topY), tabPixel(wantHoverEdge); got != want {
					t.Errorf("hover top edge = %v, want %v", got, want)
				}
				h.Press(center, 0)
				if got, want := h.Image().RGBAAt(midX, topY), tabPixel(wantPressEdge); got != want {
					t.Errorf("pressed top edge = %v, want %v", got, want)
				}
				h.Release(pt(4, 4))
			})
		}
	}
}

func TestTabsLineFocusRingRoundedAndUnderlineDecoupledFromFocus(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
			// Override only the ring. Native focus seeds can also change the
			// selection palette, which would mask a borrowed focus color.
			if mode == theme.AppearanceDark {
				tok.Focus.Ring = tok.Status.Warning.Text
			}
			selected := ui.NewSignal("plan")
			h := testkit.New(t, func() {
				theme.WithTokens(ui.NewSignal(&tok), func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						tabs.Tabs(selected, []tabs.Item{
							{ID: "overview", Label: "Overview"},
							{ID: "plan", Label: "Plan"},
							{ID: "notes", Label: "Notes"},
						}, tabs.Options{Variant: tabs.Line})
					})
				})
			}, testkit.WithSize(400, 140), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()

			plan := h.MustAccessByRole(ui.RoleTab, "Plan").Bounds
			notes := h.MustAccessByRole(ui.RoleTab, "Notes").Bounds
			ulX, ulY := int(plan.X+plan.W/2), int(plan.Y+plan.H)-1
			unfocusedUL := h.Image().RGBAAt(ulX, ulY)
			if unfocusedUL != tabPixel(tok.Selection.Mark) {
				t.Fatalf("unfocused underline = %v, want Selection.Mark %v", unfocusedUL, tok.Selection.Mark)
			}

			// Focus selected tab via keyboard and hover an unselected neighbor.
			h.Key(0, ui.KeyTab)
			h.MoveTo(pt(notes.X+notes.W/2, notes.Y+notes.H/2))
			h.Frame()
			img := h.Image()

			if !h.Focused("Plan") || img.RGBAAt(ulX, int(plan.Y)+1) != tabPixel(tok.Focus.Ring) {
				t.Fatal("selected tab did not paint its keyboard focus ring")
			}
			if focusedUL := img.RGBAAt(ulX, ulY); focusedUL != unfocusedUL {
				t.Fatalf("focused underline = %v, want unchanged Selection.Mark %v", focusedUL, unfocusedUL)
			}
			// Outer corner pixel must remain canvas (rounded focus ring, not sharp 90-degree corner).
			if corner := img.RGBAAt(int(plan.X), int(plan.Y+1)); corner == tabPixel(tok.Focus.Ring) {
				t.Fatalf("focus ring top-left corner at (%d,%d) is square (%v), expected rounded corner", int(plan.X), int(plan.Y+1), corner)
			}
			// Bottom gap above underline must remain canvas.
			if gapPx := img.RGBAAt(ulX, int(plan.Y+plan.H)-3); gapPx != tabPixel(tok.Surface.Canvas) {
				t.Fatalf("gap above underline at (%d,%d) = %v, want canvas %v", ulX, int(plan.Y+plan.H)-3, gapPx, tok.Surface.Canvas)
			}
		})
	}
}
