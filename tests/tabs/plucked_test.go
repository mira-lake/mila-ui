package tabs_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsPluckedSurfacesFocusAndNoHoverFill(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v/highContrast=%t", mode, highContrast), func(t *testing.T) {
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
						}, tabs.Options{Variant: tabs.Plucked})
					})
				}, testkit.WithSize(400, 160), testkit.WithMode(mode), testkit.WithHighContrast(highContrast))

				// Let initial strip measurement settle and ensure initial mount is idle.
				h.Advance(20 * time.Millisecond)
				_ = h.Image()
				if h.MotionPending() {
					t.Fatal("initial mounted plucked tabs kept scheduling frames while idle")
				}

				tab := func(label string) ui.AccessInfo {
					t.Helper()
					entry, ok := h.AccessByRole(ui.RoleTab, label)
					if !ok {
						t.Fatalf("missing tab %q", label)
					}
					return entry
				}
				first, second, third := tab("Overview"), tab("History"), tab("Archived")
				if !first.Selected || second.Selected || !third.Disabled {
					t.Fatal("initial tab accessibility semantics lost")
				}

				img := h.Image()
				hostRGBA := tabPixel(host)
				seamCol := tok.Border.Subtle
				if mode == theme.AppearanceBlack {
					seamCol = tok.Border.Hairline
				}
				seamRGBA := tabPixel(theme.Composite(seamCol, host))
				markRGBA := tabPixel(tok.Selection.Mark)
				cx := int(first.Bounds.X + first.Bounds.W/2)
				restY := int(first.Bounds.Y + first.Bounds.H)

				// Selected tab keeps a transparent surface (no filled selection block) and a crisp
				// 2px integer-aligned mark line resting directly on top of the 1px seam (y=restY-1..restY).
				if got := img.RGBAAt(cx, int(first.Bounds.Y)+4); got != hostRGBA {
					t.Fatalf("selected tab painted unexpected surface fill %v, want host %v", got, hostRGBA)
				}
				if img.RGBAAt(cx, restY-1) != markRGBA || img.RGBAAt(cx, restY) != markRGBA {
					t.Fatalf("selected tab resting mark line not crisp 2px at y=%d..%d: got %v and %v, want %v",
						restY-1, restY, img.RGBAAt(cx, restY-1), img.RGBAAt(cx, restY), markRGBA)
				}
				if !highContrast && (img.RGBAAt(cx, restY-2) != hostRGBA || img.RGBAAt(cx, restY+1) != hostRGBA) {
					t.Fatalf("selected tab resting mark line blurred onto neighboring rows at 1x: y-2=%v y+1=%v host=%v",
						img.RGBAAt(cx, restY-2), img.RGBAAt(cx, restY+1), hostRGBA)
				}

				// Unselected resting tab shows only the 1px baseline seam at y=restY with zero extra string pixels.
				sx := int(second.Bounds.X + second.Bounds.W/2)
				if !pixelNear(img.RGBAAt(sx, restY), seamRGBA, 2) {
					t.Fatalf("unselected tab missing resting seam pixel at y=%d: got %v, want ~%v", restY, img.RGBAAt(sx, restY), seamRGBA)
				}
				if countStringPixelsInBand(img, int(second.Bounds.X)+12, int(second.Bounds.X+second.Bounds.W)-12, restY-2, restY+2, restY, hostRGBA, seamRGBA) != 0 {
					t.Fatal("unselected resting tab painted unexpected underline pixels")
				}

				// Keyboard focus ring stays clear of the resting string line.
				h.Key(0, ui.KeyTab)
				if !h.Focused("Overview") {
					t.Fatal("native Tab did not focus selected tab")
				}
				h.Advance(800 * time.Millisecond)
				img = h.Image()
				var topFocusPixels int
				for py := int(first.Bounds.Y) + 1; py < int(first.Bounds.Y)+7; py++ {
					if img.RGBAAt(cx, py) == tabPixel(tok.Focus.Ring) {
						topFocusPixels++
					}
				}
				if topFocusPixels != int(tok.Focus.Width) {
					t.Fatalf("focus ring painted %d top pixels, want %v", topFocusPixels, tok.Focus.Width)
				}
				if !hasColorNearY(img, cx, restY-1, restY+1, markRGBA) {
					t.Fatal("focus ring overwrote resting selected string")
				}

				// Hovering unselected tab shows string feedback with zero hover fill rectangle.
				h.MoveTo(pt(second.Bounds.X+second.Bounds.W*0.35, second.Bounds.Y+second.Bounds.H*0.4))
				h.Advance(160 * time.Millisecond)
				img = h.Image()
				if got := img.RGBAAt(sx, int(second.Bounds.Y)+4); got != hostRGBA {
					t.Fatalf("hovered unselected tab painted background block %v, want transparent host %v", got, hostRGBA)
				}
				if countStringPixelsInBand(img, int(second.Bounds.X)+12, int(second.Bounds.X+second.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) == 0 {
					t.Fatal("hovered unselected tab did not render underline string")
				}

				// Hovering disabled tab renders no string.
				h.MoveTo(pt(third.Bounds.X+third.Bounds.W/2, third.Bounds.Y+third.Bounds.H/2))
				h.Advance(220 * time.Millisecond)
				img = h.Image()
				if countStringPixelsInBand(img, int(third.Bounds.X)+12, int(third.Bounds.X+third.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
					t.Fatal("disabled tab rendered hover string")
				}
			})
		}
	}
}

func TestTabsPluckedMotionWidthTunedUpwardAndIdleStop(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := appearance.Tokens()
	host := tok.Surface.Canvas
	hostRGBA := tabPixel(host)
	seamRGBA := tabPixel(theme.Composite(tok.Border.Subtle, host))
	selected := ui.NewSignal("bio")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "bio", Label: "Bio"},
				{ID: "go", Label: "Go"},
				{ID: "arch", Label: "Architecture and Release Notes"},
			}, tabs.Options{Variant: tabs.Plucked})
		})
	}, testkit.WithSize(640, 160), testkit.WithMode(theme.AppearanceLight))
	h.Advance(20 * time.Millisecond)
	_ = h.Image()

	shortTab, ok := h.AccessByRole(ui.RoleTab, "Go")
	if !ok {
		t.Fatal("missing short tab")
	}
	longTab, ok := h.AccessByRole(ui.RoleTab, "Architecture and Release Notes")
	if !ok {
		t.Fatal("missing long tab")
	}
	bioTab, ok := h.AccessByRole(ui.RoleTab, "Bio")
	if !ok {
		t.Fatal("missing selected tab")
	}

	restY := int(longTab.Bounds.Y + longTab.Bounds.H)

	// Pluck the long tab near its left side (30%): should bend downward at attack peak and stay unclipped.
	h.MoveTo(pt(longTab.Bounds.X+longTab.Bounds.W*0.30, longTab.Bounds.Y+longTab.Bounds.H*0.35))
	h.Advance(55 * time.Millisecond)
	peakImg := h.Image()
	if !h.MotionPending() {
		t.Fatal("expected active animation frame during plucked oscillation")
	}
	belowRest := countNonHostInBand(peakImg, int(longTab.Bounds.X)+14, int(longTab.Bounds.X+longTab.Bounds.W)-14, restY+2, restY+5, hostRGBA)
	if belowRest == 0 {
		t.Fatal("expected downward plucked curve below resting line at peak")
	}

	// Pluck the short tab right after so we can compare settlement times.
	h.MoveTo(pt(shortTab.Bounds.X+shortTab.Bounds.W*0.5, shortTab.Bounds.Y+shortTab.Bounds.H*0.4))
	h.Advance(500 * time.Millisecond)
	_ = h.Image()
	// By 500ms after plucking the short tab, its ~400ms ring has already settled completely.
	if h.MotionPending() {
		t.Fatalf("short tab did not settle and stop scheduling frames within 500ms")
	}

	// Pluck the long tab again and check that at 550ms it is still ringing (longer duration than short tab).
	h.MoveTo(pt(longTab.Bounds.X+longTab.Bounds.W*0.6, longTab.Bounds.Y+longTab.Bounds.H*0.4))
	h.Advance(550 * time.Millisecond)
	_ = h.Image()
	if !h.MotionPending() {
		t.Fatal("long tab settled too early; expected longer ring duration than short tab")
	}
	// After 1300ms total, even the longest string must settle and stop requesting frames.
	h.Advance(800 * time.Millisecond)
	settledImg := h.Image()
	if h.MotionPending() {
		t.Fatal("long tab kept scheduling frames after full ring duration")
	}
	// Leaving the unselected tab retracts the string and returns to zero idle frames.
	h.MoveTo(pt(4, 4))
	h.Advance(45 * time.Millisecond)
	_ = h.Image()
	if !h.MotionPending() {
		t.Fatal("expected retracting animation frame after pointer leaves unselected tab")
	}
	h.Advance(200 * time.Millisecond)
	clearedImg := h.Image()
	if h.MotionPending() {
		t.Fatal("retracted tab kept scheduling frames")
	}
	if countStringPixelsInBand(clearedImg, int(longTab.Bounds.X)+12, int(longTab.Bounds.X+longTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
		t.Fatal("unselected tab left visible pixels after retracting")
	}
	if countStringPixelsInBand(settledImg, int(longTab.Bounds.X)+14, int(longTab.Bounds.X+longTab.Bounds.W)-14, restY-1, restY+1, restY, hostRGBA, seamRGBA) == 0 {
		t.Fatal("settled hovered string was not flat on the resting line")
	}

	// Sweeping across the already-selected tab plucks its persistent mark lightly, then settles flat.
	h.MoveTo(pt(bioTab.Bounds.X+bioTab.Bounds.W*0.5, bioTab.Bounds.Y+bioTab.Bounds.H*0.4))
	h.Advance(25 * time.Millisecond)
	_ = h.Image()
	if !h.MotionPending() {
		t.Fatal("sweeping across selected tab did not pluck its active string")
	}
	h.Advance(600 * time.Millisecond)
	_ = h.Image()
	if h.MotionPending() {
		t.Fatal("selected tab did not return to idle after sweep pluck")
	}

	// Re-entering from outside along the bottom edge plucks upward above the resting line.
	h.MoveTo(pt(4, 150))
	h.Advance(20 * time.Millisecond)
	_ = h.Image()
	h.MoveTo(pt(longTab.Bounds.X+longTab.Bounds.W*0.5, longTab.Bounds.Y+longTab.Bounds.H*0.86))
	h.Advance(55 * time.Millisecond)
	upImg := h.Image()
	aboveRest := countNonHostInBand(upImg, int(longTab.Bounds.X)+14, int(longTab.Bounds.X+longTab.Bounds.W)-14, restY-5, restY-2, hostRGBA)
	if aboveRest == 0 {
		t.Fatal("bottom-edge entry did not bend the string upward above resting line")
	}
}

func TestTabsPluckedReduceMotionHiddenDragAndScrollGuard(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := appearance.Tokens()
	host := tok.Surface.Canvas
	hostRGBA := tabPixel(host)
	seamRGBA := tabPixel(theme.Composite(tok.Border.Subtle, host))

	t.Run("reduce motion static and mid-flight cutoff", func(t *testing.T) {
		selected := ui.NewSignal("a")
		reduce := ui.NewSignal(false)
		h := testkit.New(t, func() {
			motion.Adopt(func() motion.Policy {
				return motion.Policy{ReduceMotion: reduce.Get()}
			})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Architecture Overview"},
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, testkit.WithSize(500, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()

		bTab, _ := h.AccessByRole(ui.RoleTab, "Architecture Overview")
		restY := int(bTab.Bounds.Y + bTab.Bounds.H)

		// Start motion, then enable ReduceMotion mid-flight: must settle immediately.
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(40 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("expected active motion before ReduceMotion cutoff")
		}
		reduce.Set(true)
		h.Frame()
		img := h.Image()
		if h.MotionPending() {
			t.Fatal("enabling ReduceMotion mid-flight did not stop animation frames immediately")
		}
		if countNonHostInBand(img, int(bTab.Bounds.X)+14, int(bTab.Bounds.X+bTab.Bounds.W)-14, restY+2, restY+5, hostRGBA) != 0 {
			t.Fatal("ReduceMotion left curved pixels below resting line")
		}
		if countStringPixelsInBand(img, int(bTab.Bounds.X)+14, int(bTab.Bounds.X+bTab.Bounds.W)-14, restY-1, restY+1, restY, hostRGBA, seamRGBA) == 0 {
			t.Fatal("ReduceMotion did not display flat hover indicator")
		}

		// Leaving under ReduceMotion clears immediately with zero animation frames.
		h.MoveTo(pt(4, 4))
		img = h.Image()
		if h.MotionPending() {
			t.Fatal("leaving under ReduceMotion scheduled animation frames")
		}
		if countStringPixelsInBand(img, int(bTab.Bounds.X)+12, int(bTab.Bounds.X+bTab.Bounds.W)-12, restY-2, restY+2, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("leaving under ReduceMotion did not clear static indicator immediately")
		}

		// System preference ReduceMotion also disables animation even when option is false.
		reduce.Set(false)
		h.SetReduceMotion(true)
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("system ReduceMotion preference still scheduled animation frames")
		}
	})

	t.Run("window hidden stops motion and does not resurrect on show", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Long Tab Title Here"},
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, testkit.WithSize(480, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()
		bTab, _ := h.AccessByRole(ui.RoleTab, "Long Tab Title Here")
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(40 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("expected active animation before hiding window")
		}
		h.SetWindowHidden(true)
		h.Frame()
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("hidden window continued scheduling plucked animation frames")
		}
		// Move pointer off the tab while hidden, then re-show: the old ring must remain cleared.
		h.MoveTo(pt(4, 4))
		h.SetWindowHidden(false)
		h.Frame()
		img := h.Image()
		if h.MotionPending() {
			t.Fatal("re-showing window resurrected an old plucked ring")
		}
		restY := int(bTab.Bounds.Y + bTab.Bounds.H)
		if countStringPixelsInBand(img, int(bTab.Bounds.X)+12, int(bTab.Bounds.X+bTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("re-showing window left stale hover underline pixels")
		}
	})

	t.Run("chained disabled and ancestor keep muted selected mark and seed hover on re-enable", func(t *testing.T) {
		for _, modeName := range []string{"chained", "ancestor"} {
			t.Run(modeName, func(t *testing.T) {
				selected := ui.NewSignal("a")
				disabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					col := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16))
					if modeName == "ancestor" {
						col.Disabled(disabled)
					}
					col.Children(func() {
						el := tabs.Tabs(selected, []tabs.Item{
							{ID: "a", Label: "Alpha"},
							{ID: "b", Label: "Long Tab Title"},
						}, tabs.Options{Variant: tabs.Plucked})
						if modeName == "chained" {
							el.Disabled(disabled)
						}
					})
				}, testkit.WithSize(480, 160), testkit.WithMode(theme.AppearanceLight))
				h.Advance(20 * time.Millisecond)
				_ = h.Image()

				aTab, _ := h.AccessByRole(ui.RoleTab, "Alpha")
				bTab, _ := h.AccessByRole(ui.RoleTab, "Long Tab Title")
				restY := int(aTab.Bounds.Y + aTab.Bounds.H)

				disabled.Set(true)
				h.Frame()
				img := h.Image()
				disabledSeam := img.RGBAAt(int(bTab.Bounds.X)+2, restY)
				if countStringPixelsInBand(img, int(aTab.Bounds.X)+14, int(aTab.Bounds.X+aTab.Bounds.W)-14, restY-1, restY+1, restY, hostRGBA, disabledSeam) == 0 {
					t.Fatal("disabled TabsPlucked lost its muted selected string")
				}
				if countStringPixelsInBand(img, int(bTab.Bounds.X)+12, int(bTab.Bounds.X+bTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, disabledSeam) != 0 {
					t.Fatal("disabled unselected tab painted unexpected underline pixels")
				}
				if h.MotionPending() {
					t.Fatal("disabled TabsPlucked scheduled animation frames")
				}

				// Park pointer over unselected B while disabled, then re-enable:
				// the stationary pointer must not trigger a fresh entrance pluck.
				h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
				disabled.Set(false)
				h.Frame()
				h.Advance(30 * time.Millisecond)
				_ = h.Image()
				if h.MotionPending() {
					t.Fatal("re-enabling TabsPlucked plucked under an already-stationary pointer")
				}
				// Genuine movement over B now plucks normally.
				h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5+6, bTab.Bounds.Y+bTab.Bounds.H*0.4))
				h.Advance(30 * time.Millisecond)
				_ = h.Image()
				if !h.MotionPending() {
					t.Fatal("moving pointer after re-enable did not pluck")
				}
			})
		}
	})

	t.Run("custom accent RTL closable and drag reorder", func(t *testing.T) {
		accent := s.Hex("#C84B31")
		selected := ui.NewSignal("one")
		pages := ui.NewSignalFunc([]tabs.Item{
			{ID: "one", Label: "One", Closable: true},
			{ID: "two", Label: "Two", Closable: true},
			{ID: "three", Label: "Three", Closable: true},
		}, nil)
		move := func(id string, to int) {
			cur := slices.Clone(pages.Peek())
			from := slices.IndexFunc(cur, func(p tabs.Item) bool { return p.ID == id })
			if from < 0 || to < 0 || to >= len(cur) || from == to {
				return
			}
			item := cur[from]
			cur = slices.Delete(cur, from, from+1)
			cur = slices.Insert(cur, to, item)
			pages.Set(cur)
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, pages, tabs.Options{
					Variant:   tabs.Plucked,
					Accent:    accent,
					OnReorder: move,
					OnClose: func(id string) {
						cur := slices.Clone(pages.Peek())
						pages.Set(slices.DeleteFunc(cur, func(p tabs.Item) bool { return p.ID == id }))
					},
				})
			})
		}, testkit.WithSize(500, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		img := h.Image()
		one, _ := h.AccessByRole(ui.RoleTab, "One")
		restY := int(one.Bounds.Y + one.Bounds.H)
		if !hasColorNearY(img, int(one.Bounds.X+one.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("custom accent was not applied to selected plucked string")
		}

		// Drag "One" past "Two": verify mid-drag lifts cleanly and drop settles at index 1.
		two, _ := h.AccessByRole(ui.RoleTab, "Two")
		h.Press(pt(one.Bounds.X+one.Bounds.W*0.3, one.Bounds.Y+one.Bounds.H*0.5), 0)
		h.MoveTo(pt(two.Bounds.X+two.Bounds.W*0.8, one.Bounds.Y+one.Bounds.H*0.5))
		midImg := h.Image()
		if hasColorNearY(midImg, int(one.Bounds.X+one.Bounds.W*0.5), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("selected tab left a stationary plucked string behind while lifted in drag")
		}
		h.Release(pt(two.Bounds.X+two.Bounds.W*0.8, one.Bounds.Y+one.Bounds.H*0.5))
		h.Advance(500 * time.Millisecond)
		cur := pages.Peek()
		if cur[1].ID != "one" || selected.Peek() != "one" {
			t.Fatalf("drag reorder under TabsPlucked failed: order=%v selected=%q", []string{cur[0].ID, cur[1].ID, cur[2].ID}, selected.Peek())
		}
		img = h.Image()
		oneMoved, _ := h.AccessByRole(ui.RoleTab, "One")
		if !hasColorNearY(img, int(oneMoved.Bounds.X+oneMoved.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("reordered selected tab did not restore its resting accent string after drop")
		}

		// Dragging the selected tab and pressing Esc while still holding must restore
		// its selected string immediately on the next frame without waiting for release or re-plucking.
		h.Press(pt(oneMoved.Bounds.X+oneMoved.Bounds.W*0.3, oneMoved.Bounds.Y+oneMoved.Bounds.H*0.5), 0)
		h.MoveTo(pt(oneMoved.Bounds.X+oneMoved.Bounds.W*0.3+24, oneMoved.Bounds.Y+oneMoved.Bounds.H*0.5))
		_ = h.Image()
		h.Key(0, ui.KeyEscape)
		h.Frame()
		escImg := h.Image()
		oneAfterEsc, _ := h.AccessByRole(ui.RoleTab, "One")
		if !hasColorNearY(escImg, int(oneAfterEsc.Bounds.X+oneAfterEsc.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("selected tab lost its resting string immediately after Esc cancel while pointer was still held")
		}
		h.Advance(250 * time.Millisecond)
		h.Release(pt(oneAfterEsc.Bounds.X+oneAfterEsc.Bounds.W*0.3+24, oneAfterEsc.Bounds.Y+oneAfterEsc.Bounds.H*0.5))
		h.Advance(30 * time.Millisecond)
		_ = h.Image()
		if shortMotionPending(h) {
			t.Fatalf("releasing after Esc-canceled drag falsely triggered a selection pluck: %s", framePendingDesc(h))
		}

		// RTL renders without panic or lost selection mark.
		h.SetDirection(ui.RightToLeft)
		h.Advance(50 * time.Millisecond)
		img = h.Image()
		one, _ = h.AccessByRole(ui.RoleTab, "One")
		if !hasColorNearY(img, int(one.Bounds.X+one.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("RTL plucked tab lost its selected accent string")
		}
	})

	t.Run("scrolling under stationary pointer does not pluck", func(t *testing.T) {
		selected := ui.NewSignal("p0")
		items := make([]tabs.Item, 14)
		for i := range items {
			items[i] = tabs.Item{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("Section %02d", i)}
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Plucked})
			})
		}, testkit.WithSize(480, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()

		p1, ok := h.AccessByRole(ui.RoleTab, "Section 01")
		if !ok {
			t.Fatal("missing Section 01 tab")
		}
		px, py := p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.4
		h.MoveTo(pt(px, py))
		h.Advance(900 * time.Millisecond)
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("initial hovered tab did not settle before scroll test")
		}

		// Horizontal wheel scroll moves another tab beneath the stationary pointer.
		h.Scroll(pt(px, py), 140, 0)
		h.Advance(180 * time.Millisecond)
		img := h.Image()
		if h.MotionPending() {
			t.Fatal("scrolling tabs under a stationary pointer unexpectedly triggered a pluck")
		}
		var under ui.AccessInfo
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleTab && px >= a.Bounds.X && px <= a.Bounds.X+a.Bounds.W && py >= a.Bounds.Y && py <= a.Bounds.Y+a.Bounds.H {
				under = a
				break
			}
		}
		if under.Name == "" || under.Name == "Section 01" {
			t.Fatalf("expected another tab beneath stationary pointer after scroll, got %q", under.Name)
		}
		restY := int(under.Bounds.Y + under.Bounds.H)
		if countStringPixelsInBand(img, int(under.Bounds.X)+12, int(under.Bounds.X+under.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatalf("tab %q scrolled under stationary pointer painted a hover string before pointer moved", under.Name)
		}

		// A genuine pointer move inside the tab now plucks the tab currently under the pointer.
		nextX := px + 6
		if nextX >= under.Bounds.X+under.Bounds.W-2 {
			nextX = px - 6
		}
		h.MoveTo(pt(nextX, py))
		h.Advance(30 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("real pointer movement after scroll did not trigger pluck")
		}
	})

	t.Run("keyboard switch touch cancel unmount and close while ringing", func(t *testing.T) {
		selected := ui.NewSignal("a")
		mounted := ui.NewSignal(true)
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true},
			{ID: "b", Label: "Longer Release Notes", Closable: true},
			{ID: "c", Label: "Notes", Closable: true},
		}, nil)
		var closedIDs []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					tabs.Tabs(selected, items, tabs.Options{
						Variant: tabs.Plucked,
						OnClose: func(id string) {
							closedIDs = append(closedIDs, id)
							cur := slices.Clone(items.Peek())
							items.Set(slices.DeleteFunc(cur, func(it tabs.Item) bool { return it.ID == id }))
						},
					})
				})
			})
		}, testkit.WithSize(560, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()

		// Keyboard Right arrow selects the next tab, lightly plucks its string, and settles idle.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyRight)
		if selected.Peek() != "b" {
			t.Fatalf("keyboard right did not select b, got %q", selected.Peek())
		}
		h.Advance(40 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("keyboard selection change did not trigger plucked string motion")
		}
		h.Advance(1300 * time.Millisecond)
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("keyboard selection pluck did not settle idle")
		}

		// Touch press on an unselected tab followed by cancel retracts cleanly without switching selection.
		cTab, ok := h.AccessByRole(ui.RoleTab, "Notes")
		if !ok {
			t.Fatal("missing Notes tab")
		}
		h.FingerDown(pt(cTab.Bounds.X+cTab.Bounds.W*0.5, cTab.Bounds.Y+cTab.Bounds.H*0.5))
		h.Advance(30 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("touch press did not start pluck animation")
		}
		h.FingerCancel()
		h.Advance(220 * time.Millisecond)
		img := h.Image()
		if selected.Peek() != "b" {
			t.Fatalf("canceled touch switched selection to %q", selected.Peek())
		}
		if h.MotionPending() {
			t.Fatal("canceled touch kept animation frames running")
		}
		restY := int(cTab.Bounds.Y + cTab.Bounds.H)
		if countStringPixelsInBand(img, int(cTab.Bounds.X)+12, int(cTab.Bounds.X+cTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("canceled touch left stray underline pixels")
		}

		// Unmounting TabsPlucked mid-ring immediately clears state and stops frames.
		h.MoveTo(pt(cTab.Bounds.X+cTab.Bounds.W*0.5, cTab.Bounds.Y+cTab.Bounds.H*0.4))
		h.Advance(30 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("expected active pluck before unmount")
		}
		mounted.Set(false)
		h.Frame()
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("unmounting TabsPlucked left pending animation frames")
		}

		// Remounting and closing an actively ringing tab via its real close button
		// delivers the original ID and cleans up immediately (far below 1100ms).
		mounted.Set(true)
		h.Frame()
		h.MoveTo(pt(4, 4))
		h.Frame()
		h.MoveTo(pt(cTab.Bounds.X+cTab.Bounds.W*0.4, cTab.Bounds.Y+cTab.Bounds.H*0.4))
		h.Advance(30 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("expected active ring before closing hovered tab")
		}
		if err := h.Click("关闭Notes"); err != nil {
			t.Fatalf("clicking real close button failed: %v", err)
		}
		if !slices.Equal(closedIDs, []string{"c"}) || slices.ContainsFunc(items.Peek(), func(it tabs.Item) bool { return it.ID == "c" }) {
			t.Fatalf("clicking real close button did not deliver original ID c: closed=%v", closedIDs)
		}
		h.Advance(40 * time.Millisecond)
		_ = h.Image()
		if h.MotionPending() {
			t.Fatalf("closing an actively ringing tab via close button leaked animation frames: %s", framePendingDesc(h))
		}
	})

	t.Run("touch panning without OnReorder works for quick and held swipes", func(t *testing.T) {
		for _, hold := range []time.Duration{0, 140 * time.Millisecond} {
			t.Run(fmt.Sprintf("hold=%v", hold), func(t *testing.T) {
				selected := ui.NewSignal("p0")
				items := make([]tabs.Item, 14)
				for i := range items {
					items[i] = tabs.Item{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("Section %02d", i)}
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
						tabs.Tabs(selected, items, tabs.Options{Variant: tabs.Plucked})
					})
				}, testkit.WithSize(340, 160), testkit.WithMode(theme.AppearanceLight))
				h.Advance(20 * time.Millisecond)
				_ = h.Image()

				p0Before, _ := h.AccessByRole(ui.RoleTab, "Section 00")
				p1, _ := h.AccessByRole(ui.RoleTab, "Section 01")
				sx, sy := p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.5
				h.FingerDown(pt(sx, sy))
				if hold > 0 {
					h.Advance(hold)
				}
				for step := 1; step <= 4; step++ {
					h.FingerMove(pt(sx-float32(step)*22, sy))
				}
				h.FingerUp(pt(sx-88, sy))
				h.Advance(200 * time.Millisecond)

				p0After, _ := h.AccessByRole(ui.RoleTab, "Section 00")
				if p0After.Bounds.X >= p0Before.Bounds.X-20 {
					t.Fatalf("horizontal touch pan with hold=%v did not scroll TabsPlucked strip: beforeX=%v afterX=%v", hold, p0Before.Bounds.X, p0After.Bounds.X)
				}
			})
		}
	})

	t.Run("rapid overflow tap reverse sweep disabled press and upward cross-tab entry", func(t *testing.T) {
		selected := ui.NewSignal("p0")
		disablePressed := ui.NewSignal(false)
		baseItems := make([]tabs.Item, 14)
		for i := range baseItems {
			baseItems[i] = tabs.Item{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("Section %02d", i)}
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, func() []tabs.Item {
					cur := slices.Clone(baseItems)
					cur[2].Disabled = disablePressed.Get()
					return cur
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, testkit.WithSize(560, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()

		p0, _ := h.AccessByRole(ui.RoleTab, "Section 00")
		p1, _ := h.AccessByRole(ui.RoleTab, "Section 01")
		p2, _ := h.AccessByRole(ui.RoleTab, "Section 02")
		p3, _ := h.AccessByRole(ui.RoleTab, "Section 03")
		restY := int(p2.Bounds.Y + p2.Bounds.H)

		// Rapid 0ms touch tap inside scrollable strip (press+release in same gesture)
		// must arm the strip-level touch guard for both forward (p2) and reverse (p0) neighbors.
		h.FingerDown(pt(p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.5))
		h.FingerUp(pt(p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.5))
		if selected.Peek() != "p1" {
			t.Fatalf("rapid tap on overflow strip did not select p1, got %q", selected.Peek())
		}
		// Immediately emulate mouse hover onto higher-index neighbor p2 and lower-index neighbor p0.
		h.MoveTo(pt(p2.Bounds.X+p2.Bounds.W*0.5, p2.Bounds.Y+p2.Bounds.H*0.4))
		h.Advance(20 * time.Millisecond)
		img := h.Image()
		if got := countStringPixelsInBand(img, int(p2.Bounds.X)+12, int(p2.Bounds.X+p2.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA); got != 0 {
			t.Fatalf("emulated mouse hover onto p2 after rapid 0ms touch tap unexpectedly plucked: pixels=%d p2=%+v pending=%v", got, p2.Bounds, h.MotionPending())
		}
		h.MoveTo(pt(p0.Bounds.X+p0.Bounds.W*0.5, p0.Bounds.Y+p0.Bounds.H*0.4))
		h.Advance(15 * time.Millisecond)
		img = h.Image()
		if countStringPixelsInBand(img, int(p0.Bounds.X)+12, int(p0.Bounds.X+p0.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("emulated mouse hover onto lower-index p0 after rapid touch tap unexpectedly plucked")
		}

		// Touch press on unselected p2, disable p2 mid-press, then release and move onto unselected p3 within guard:
		h.Advance(1200 * time.Millisecond)
		_ = h.Image()
		h.FingerDown(pt(p2.Bounds.X+p2.Bounds.W*0.5, p2.Bounds.Y+p2.Bounds.H*0.5))
		h.Advance(120 * time.Millisecond)
		disablePressed.Set(true)
		h.Frame()
		h.FingerUp(pt(p2.Bounds.X+p2.Bounds.W*0.5, p2.Bounds.Y+p2.Bounds.H*0.5))
		if selected.Peek() != "p1" {
			t.Fatalf("disabling pressed unselected tab p2 changed selection to %q", selected.Peek())
		}
		h.MoveTo(pt(p3.Bounds.X+p3.Bounds.W*0.5, p3.Bounds.Y+p3.Bounds.H*0.4))
		h.Advance(20 * time.Millisecond)
		img = h.Image()
		if countStringPixelsInBand(img, int(p3.Bounds.X)+12, int(p3.Bounds.X+p3.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("disabling pressed tab mid-touch lost strip-level emulated mouse guard")
		}
		disablePressed.Set(false)
		h.Frame()

		// Cross-tab upward sweep into unselected p2 from p1 bottom-right.
		h.Advance(1200 * time.Millisecond)
		h.MoveTo(pt(p1.Bounds.X+10, p1.Bounds.Y+6))
		h.Advance(1200 * time.Millisecond)
		_ = h.Image()
		h.MoveTo(pt(p1.Bounds.X+p1.Bounds.W-2, p1.Bounds.Y+p1.Bounds.H-6))
		h.Advance(10 * time.Millisecond)
		h.MoveTo(pt(p1.Bounds.X+p1.Bounds.W+4, p1.Bounds.Y+p1.Bounds.H-13))
		h.Advance(55 * time.Millisecond)
		upImg := h.Image()
		above := countNonHostInBand(upImg, int(p2.Bounds.X)+12, int(p2.Bounds.X+p2.Bounds.W)-12, restY-5, restY-2, hostRGBA)
		below := countNonHostInBand(upImg, int(p2.Bounds.X)+12, int(p2.Bounds.X+p2.Bounds.W)-12, restY+2, restY+5, hostRGBA)
		if above == 0 || below != 0 {
			t.Fatalf("cross-tab upward sweep did not bend upward: above=%d below=%d", above, below)
		}
	})

	t.Run("same-gesture press release does not restart pluck on selection", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Go"},
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()

		bTab, _ := h.AccessByRole(ui.RoleTab, "Go")
		bx, by := bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.5
		h.MoveTo(pt(bx, by))
		h.Advance(500 * time.Millisecond)
		_ = h.Image()
		h.Press(pt(bx, by), 0)
		h.Advance(500 * time.Millisecond)
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("press ring did not settle before release")
		}
		h.Release(pt(bx, by))
		if selected.Peek() != "b" {
			t.Fatalf("release did not select b, got %q", selected.Peek())
		}
		h.Advance(30 * time.Millisecond)
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("releasing same press gesture falsely restarted a second selection pluck")
		}
	})

	t.Run("touch pen dedupe and steady hover avoids pointer-move rebuilds", func(t *testing.T) {
		selected := ui.NewSignal("a")
		reduce := ui.NewSignal(false)
		h := testkit.New(t, func() {
			motion.Adopt(func() motion.Policy {
				return motion.Policy{ReduceMotion: reduce.Get()}
			})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Longer Release Notes"},
					{ID: "c", Label: "History"},
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, testkit.WithSize(560, 160), testkit.WithMode(theme.AppearanceLight))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()

		bTab, _ := h.AccessByRole(ui.RoleTab, "Longer Release Notes")
		cTab, _ := h.AccessByRole(ui.RoleTab, "History")

		// Touch tap selects b without restarting a second pluck on FingerUp or
		// within the emulated mouse guard window on an adjacent tab.
		bx, by := bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.5
		h.FingerDown(pt(bx, by))
		h.Advance(20 * time.Millisecond)
		_ = h.Image()
		if !h.MotionPending() {
			t.Fatal("touch press on unselected tab did not start pluck")
		}
		h.FingerUp(pt(bx, by))
		if selected.Peek() != "b" {
			t.Fatalf("touch tap did not select b, got %q", selected.Peek())
		}
		// Emulated mouse move onto c within 20ms (< 60ms touch guard) must not pluck c.
		cx, cy := cTab.Bounds.X+cTab.Bounds.W*0.5, cTab.Bounds.Y+cTab.Bounds.H*0.4
		h.Advance(20 * time.Millisecond)
		h.MoveTo(pt(cx, cy))
		h.Advance(20 * time.Millisecond)
		img := h.Image()
		restY := int(cTab.Bounds.Y + cTab.Bounds.H)
		if countStringPixelsInBand(img, int(cTab.Bounds.X)+12, int(cTab.Bounds.X+cTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("emulated mouse hover inside touch guard window unexpectedly plucked adjacent tab")
		}

		// Pen press + release records the same non-mouse guard.
		h.Advance(1200 * time.Millisecond)
		_ = h.Image()
		aTab, _ := h.AccessByRole(ui.RoleTab, "Alpha")
		h.UsePointer(ui.PointerPen, 0.5)
		h.Press(pt(aTab.Bounds.X+aTab.Bounds.W*0.5, aTab.Bounds.Y+aTab.Bounds.H*0.5), 0)
		h.Advance(20 * time.Millisecond)
		h.Release(pt(aTab.Bounds.X+aTab.Bounds.W*0.5, aTab.Bounds.Y+aTab.Bounds.H*0.5))
		h.UsePointer(ui.PointerMouse, 0)
		if selected.Peek() != "a" {
			t.Fatalf("pen tap did not select a, got %q", selected.Peek())
		}
		h.Advance(20 * time.Millisecond)
		h.MoveTo(pt(cTab.Bounds.X+cTab.Bounds.W*0.4, cy))
		h.Advance(20 * time.Millisecond)
		img = h.Image()
		if countStringPixelsInBand(img, int(cTab.Bounds.X)+12, int(cTab.Bounds.X+cTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("emulated mouse hover right after pen release unexpectedly plucked adjacent tab")
		}

		// After the guard expires, steady hover settles cleanly and intra-tab pointer moves
		// trigger zero allocations, zero layout, and zero animation frames.
		h.Advance(1200 * time.Millisecond)
		h.MoveTo(pt(bx, by))
		h.Advance(1300 * time.Millisecond)
		_ = h.Image()
		if h.MotionPending() {
			t.Fatal("steady hover tab did not settle idle")
		}
		before := h.Stats()
		for dx := float32(2); dx <= 10; dx += 2 {
			h.MoveTo(pt(bx+dx, by))
			_ = h.Image()
			if h.MotionPending() {
				t.Fatal("intra-tab pointer move during steady hover unexpectedly re-plucked")
			}
		}
		after := h.Stats()
		if after.Made != before.Made || after.Measured != before.Measured {
			t.Fatalf("steady intra-tab moves caused element/layout work: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
		}

		// Under ReduceMotion, intra-tab pointer motion also causes zero animation frames.
		reduce.Set(true)
		h.Frame()
		beforeRed := h.Stats()
		for dx := float32(-2); dx >= -10; dx -= 2 {
			h.MoveTo(pt(bx+dx, by))
			_ = h.Image()
			if h.MotionPending() {
				t.Fatal("ReduceMotion intra-tab pointer move scheduled animation frames")
			}
		}
		afterRed := h.Stats()
		if afterRed.Made != beforeRed.Made || afterRed.Measured != beforeRed.Measured {
			t.Fatalf("ReduceMotion intra-tab moves caused element/layout work: made=%d measured=%d", afterRed.Made-beforeRed.Made, afterRed.Measured-beforeRed.Measured)
		}
	})
}

func hasColorNearY(img *image.RGBA, x, yMin, yMax int, want color.RGBA) bool {
	b := img.Bounds()
	if x < b.Min.X || x >= b.Max.X {
		return false
	}
	for y := max(b.Min.Y, yMin); y <= min(b.Max.Y-1, yMax); y++ {
		if img.RGBAAt(x, y) == want {
			return true
		}
	}
	return false
}

func countNonHostInBand(img *image.RGBA, xMin, xMax, yMin, yMax int, host color.RGBA) int {
	b := img.Bounds()
	count := 0
	for y := max(b.Min.Y, yMin); y <= min(b.Max.Y-1, yMax); y++ {
		for x := max(b.Min.X, xMin); x <= min(b.Max.X-1, xMax); x++ {
			if img.RGBAAt(x, y) != host {
				count++
			}
		}
	}
	return count
}

func pixelNear(a, b color.RGBA, tol int) bool {
	diff := func(u, v uint8) int {
		if u > v {
			return int(u - v)
		}
		return int(v - u)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && diff(a.A, b.A) <= tol
}

func countStringPixelsInBand(img *image.RGBA, xMin, xMax, yMin, yMax, seamY int, host, seam color.RGBA) int {
	b := img.Bounds()
	count := 0
	for y := max(b.Min.Y, yMin); y <= min(b.Max.Y-1, yMax); y++ {
		for x := max(b.Min.X, xMin); x <= min(b.Max.X-1, xMax); x++ {
			px := img.RGBAAt(x, y)
			if px == host || (y == seamY && pixelNear(px, seam, 2)) {
				continue
			}
			count++
		}
	}
	return count
}

func TestTabsSearchKeyboardActivatePreservesFocusVisibleAndPlucked(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := appearance.Tokens()
	host := tok.Surface.Canvas
	hostRGBA := tabPixel(host)
	seamRGBA := tabPixel(theme.Composite(tok.Border.Subtle, host))

	t.Run("search_enter_plucks_selected_tab_and_delete_preserves_focus_vis", func(t *testing.T) {
		selected := ui.NewSignal("a")
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true},
			{ID: "b", Label: "Beta", Closable: true},
			{ID: "c", Label: "Gamma", Closable: true},
		}, nil)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant: tabs.Plucked,
					Search:  &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), EnableShortcut: true},
					OnClose: func(id string) {
						cur := slices.Clone(items.Peek())
						cur = slices.DeleteFunc(cur, func(it tabs.Item) bool { return it.ID == id })
						items.Set(cur)
					},
				})
			})
		}, testkit.WithSize(560, 320), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		// Keep pointer off the tab strip so hover never contaminates string samples.
		h.MoveTo(pt(2, 2))
		h.Advance(60 * time.Millisecond)
		_ = h.Image()

		alphaTab := h.MustAccessByRole(ui.RoleTab, "Alpha")
		restY := int(alphaTab.Bounds.Y + alphaTab.Bounds.H)
		axMin, axMax := int(alphaTab.Bounds.X)+10, int(alphaTab.Bounds.X+alphaTab.Bounds.W)-10
		if n := countNonHostInBand(h.Image(), axMin, axMax, restY+1, restY+6, hostRGBA); n != 0 {
			t.Fatalf("resting Alpha string unexpectedly deflected below restY (%d px)", n)
		}

		// Open search via trigger click, park pointer off-strip, and press Enter to re-activate selected Alpha.
		clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
		h.MoveTo(pt(2, 2))
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.Advance(48 * time.Millisecond)
		if !h.Focused("Alpha") {
			t.Fatal("Enter from search did not focus Alpha")
		}
		if n := countNonHostInBand(h.Image(), axMin, axMax, restY+1, restY+6, hostRGBA); n == 0 {
			t.Fatal("Enter from search suppressed Plucked keyboard focus pluck on already-selected Alpha")
		}
		h.Advance(1500 * time.Millisecond)
		if n := countNonHostInBand(h.Image(), axMin, axMax, restY+1, restY+6, hostRGBA); n != 0 || h.MotionPending() {
			t.Fatalf("Alpha plucked string did not settle back to resting baseline (below=%d pending=%t)", n, h.MotionPending())
		}

		// Closing keyboard-focused Alpha via Delete must NOT pollute focusedTabVis -> Beta keeps
		// its Plucked focus underline even when programmatically deselected while still focused.
		h.Key(0, ui.KeyDelete)
		h.Advance(1500 * time.Millisecond)
		if !h.Focused("Beta") || selected.Peek() != "b" {
			t.Fatalf("Delete did not move focus/selection to Beta: selected=%q focused=%t", selected.Peek(), h.Focused("Beta"))
		}
		betaTab := h.MustAccessByRole(ui.RoleTab, "Beta")
		selected.Set("c")
		h.Advance(1500 * time.Millisecond)
		if !h.Focused("Beta") {
			t.Fatal("programmatic selection change should not move focus away from Beta")
		}
		bxMin, bxMax := int(betaTab.Bounds.X)+12, int(betaTab.Bounds.X+betaTab.Bounds.W)-12
		if n := countStringPixelsInBand(h.Image(), bxMin, bxMax, restY-2, restY+2, restY, hostRGBA, seamRGBA); n == 0 {
			t.Fatal("Delete after search Enter propagated suppressed focusVis to Beta, hiding its Plucked focus underline")
		}
	})

	t.Run("tab_plus_enter_on_result_row_keeps_plucked_focus_vis_unlike_pointer_click", func(t *testing.T) {
		runPath := func(keyboard bool) int {
			selected := ui.NewSignal("a")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
					tabs.Tabs(selected, []tabs.Item{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
						{ID: "c", Label: "Gamma"},
					}, tabs.Options{
						Variant: tabs.Plucked,
						Search:  &tabs.TabSearchOptions{Label: prop.Str("Search tabs"), EnableShortcut: true},
					})
				})
			}, testkit.WithSize(560, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MoveTo(pt(2, 2))
			h.Frame()

			if keyboard {
				clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
				h.MoveTo(pt(2, 2))
				h.Frame()
				for range 8 {
					h.Key(0, ui.KeyTab)
					if h.Focused("Beta") {
						break
					}
				}
				if !h.Focused("Beta") {
					t.Fatal("could not Tab to Beta option in search popover")
				}
				h.Key(0, ui.KeyEnter)
			} else {
				clickAccess(h, h.MustAccessByRole(ui.RoleButton, "Search tabs"))
				h.Frame()
				dlg := h.MustAccessByRole(ui.RoleDialog, "Search tabs")
				betaOpt, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Beta")
				if !ok {
					t.Fatal("missing Beta search option")
				}
				clickAccess(h, betaOpt)
				h.MoveTo(pt(2, 2))
			}
			h.Frame()
			if selected.Peek() != "b" || !h.Focused("Beta") {
				t.Fatalf("keyboard=%t: search activation failed: selected=%q focused=%t", keyboard, selected.Peek(), h.Focused("Beta"))
			}
			betaTab := h.MustAccessByRole(ui.RoleTab, "Beta")
			selected.Set("c")
			h.Frame()
			if !h.Focused("Beta") {
				t.Fatalf("keyboard=%t: Beta lost focus on programmatic switch", keyboard)
			}
			restY := int(betaTab.Bounds.Y + betaTab.Bounds.H)
			return countStringPixelsInBand(h.Image(), int(betaTab.Bounds.X)+12, int(betaTab.Bounds.X+betaTab.Bounds.W)-12, restY-2, restY+2, restY, hostRGBA, seamRGBA)
		}

		if pointerPx := runPath(false); pointerPx != 0 {
			t.Fatalf("pointer search result click unexpectedly drew Plucked focus underline (%d px)", pointerPx)
		}
		if keyPx := runPath(true); keyPx == 0 {
			t.Fatal("Tab+Enter on search result row did not preserve Plucked focus underline")
		}
	})
}

func TestTabsClickFocusedTabThenPointerCloseDoesNotResurrectFocusRing(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := appearance.Tokens()
	host := tok.Surface.Canvas
	hostRGBA := tabPixel(host)
	seamRGBA := tabPixel(theme.Composite(tok.Border.Subtle, host))
	ringRGBA := tabPixel(tok.Focus.Ring)

	for _, tc := range []struct {
		name    string
		variant tabs.Variant
	}{
		{"line", tabs.Line},
		{"plucked", tabs.Plucked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runClose := func(clickBeforePointerClose bool) (ringPx, stringPx int) {
				selected := ui.NewSignal("a")
				items := ui.NewSignalFunc([]tabs.Item{
					{ID: "a", Label: "Alpha", Closable: true},
					{ID: "b", Label: "Beta", Closable: true},
					{ID: "c", Label: "Gamma", Closable: true},
				}, nil)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
						tabs.Tabs(selected, items, tabs.Options{
							Variant: tc.variant,
							OnClose: func(id string) {
								cur := slices.Clone(items.Peek())
								cur = slices.DeleteFunc(cur, func(it tabs.Item) bool { return it.ID == id })
								items.Set(cur)
							},
						})
					})
				}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.MoveTo(pt(2, 2))
				h.Frame()

				// Focus Alpha with Tab (FocusVisible=true).
				h.Key(0, ui.KeyTab)
				h.Frame()
				if !h.Focused("Alpha") {
					t.Fatal("Tab did not focus Alpha")
				}

				if clickBeforePointerClose {
					// Mouse-click the already-focused Alpha (clears FocusVisible to false),
					// then click Alpha's KeepFocus close button.
					alphaTab := h.MustAccessByRole(ui.RoleTab, "Alpha")
					h.ClickAt(pt(alphaTab.Bounds.X+16, alphaTab.Bounds.Center().Y))
					h.Frame()
					closeBtn := h.MustAccessByRole(ui.RoleButton, "Close Alpha")
					clickAccess(h, closeBtn)
					h.MoveTo(pt(2, 2))
				} else {
					// Control: pure keyboard Delete keeps FocusVisible=true.
					h.Key(0, ui.KeyDelete)
				}
				h.Frame()
				if !h.Focused("Beta") || selected.Peek() != "b" {
					t.Fatalf("close did not recover focus to Beta: selected=%q focused=%t", selected.Peek(), h.Focused("Beta"))
				}

				betaTab := h.MustAccessByRole(ui.RoleTab, "Beta")
				img := h.Image()
				cx := int(betaTab.Bounds.X + betaTab.Bounds.W/2)
				for py := int(betaTab.Bounds.Y); py < int(betaTab.Bounds.Y)+8; py++ {
					if img.RGBAAt(cx, py) == ringRGBA {
						ringPx++
					}
				}
				if tc.variant == tabs.Plucked {
					selected.Set("c")
					h.Frame()
					restY := int(betaTab.Bounds.Y + betaTab.Bounds.H)
					stringPx = countStringPixelsInBand(h.Image(), int(betaTab.Bounds.X)+12, int(betaTab.Bounds.X+betaTab.Bounds.W)-12, restY-2, restY+2, restY, hostRGBA, seamRGBA)
				}
				return ringPx, stringPx
			}

			keyRing, keyStr := runClose(false)
			if keyRing == 0 {
				t.Fatalf("%s: pure keyboard Delete did not paint focus ring on recovered Beta", tc.name)
			}
			if tc.variant == tabs.Plucked && keyStr == 0 {
				t.Fatal("plucked: pure keyboard Delete did not preserve Plucked focus underline on recovered Beta")
			}

			ptrRing, ptrStr := runClose(true)
			if ptrRing != 0 {
				t.Fatalf("%s: clicking focused Alpha then clicking Close resurrected keyboard focus ring on Beta (%d ring px)", tc.name, ptrRing)
			}
			if tc.variant == tabs.Plucked && ptrStr != 0 {
				t.Fatalf("plucked: clicking focused Alpha then clicking Close resurrected Plucked keyboard focus underline on Beta (%d px)", ptrStr)
			}
		})
	}
}

func TestTabsPluckedNeighborUnderlineSyncsEveryFrameUnderLowFPS(t *testing.T) {
	accent := s.RGB(210, 40, 80)
	markRGBA := tabPixel(accent)
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	host := appearance.Tokens().Surface.Canvas

	selected := ui.NewSignal("b")
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "a", Label: "Alpha Tab"},
		{ID: "b", Label: "Beta Tab"},
		{ID: "c", Label: "Gamma Tab"},
	}, nil)

	h := testkit.New(t, func() {
		motion.Adopt(motion.Policy{MaxFPS: 10})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(host), s.Padding(16)).Children(func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant:   tabs.Plucked,
				Accent:    accent,
				OnReorder: func(string, int) {},
			})
		})
	}, testkit.WithSize(560, 180), testkit.WithMode(theme.AppearanceLight))
	h.Advance(120 * time.Millisecond)
	_ = h.Image()

	aStart := h.MustAccessByRole(ui.RoleTab, "Alpha Tab")
	bStart := h.MustAccessByRole(ui.RoleTab, "Beta Tab")
	cStart := h.MustAccessByRole(ui.RoleTab, "Gamma Tab")
	restY := int(bStart.Bounds.Y + bStart.Bounds.H)

	underlineSpan := func(img *image.RGBA) (minX, maxX int, ok bool) {
		b := img.Bounds()
		minX, maxX = b.Max.X, b.Min.X
		for y := max(b.Min.Y, restY-2); y <= min(b.Max.Y-1, restY+1); y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if img.RGBAAt(x, y) == markRGBA {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					ok = true
				}
			}
		}
		return minX, maxX, ok
	}

	assertSynced := func(stage string) (float32, int, int) {
		t.Helper()
		img := h.Image()
		aNow := h.MustAccessByRole(ui.RoleTab, "Alpha Tab")
		bNow := h.MustAccessByRole(ui.RoleTab, "Beta Tab")
		minX, maxX, ok := underlineSpan(img)
		if !ok {
			t.Fatalf("%s: selected Beta underline disappeared", stage)
		}
		wantLeft := int(bNow.Bounds.X + theme.SpaceControl)
		wantRight := int(bNow.Bounds.X + bNow.Bounds.W - theme.SpaceControl)
		// The lifted Alpha card (ZIndex 10) may overlap one edge of Beta while crossing;
		// assert both boundaries whenever unoccluded and always assert the unoccluded boundary.
		leftOccluded := aNow.Bounds.X <= float32(wantLeft)+4 && aNow.Bounds.X+aNow.Bounds.W >= float32(wantLeft)-4
		rightOccluded := aNow.Bounds.X <= float32(wantRight)+4 && aNow.Bounds.X+aNow.Bounds.W >= float32(wantRight)-4
		if leftOccluded && rightOccluded {
			t.Fatalf("%s: Alpha unexpectedly occluded both edges of Beta underline", stage)
		}
		if (!leftOccluded && absInt(minX-wantLeft) > 3) || (!rightOccluded && absInt(maxX-wantRight) > 3) {
			t.Fatalf("%s: Beta underline [%d..%d] lagged behind LivePose bounds [%d..%d] (tab X=%.1f, alpha=[%.1f..%.1f])",
				stage, minX, maxX, wantLeft, wantRight, bNow.Bounds.X, aNow.Bounds.X, aNow.Bounds.X+aNow.Bounds.W)
		}
		return bNow.Bounds.X, minX, maxX
	}

	// Verify resting alignment first.
	assertSynced("rest")

	// Start dragging Alpha past Beta to Gamma so Beta springs left while MaxFPS=10 (100ms step).
	ax, ay := aStart.Bounds.Center().X, aStart.Bounds.Center().Y
	h.PressButton(pt(ax, ay), 0, 1)
	h.MoveTo(pt(cStart.Bounds.Center().X, ay))
	h.Frame()

	// Step short 16ms frames strictly inside the 100ms 10-FPS window; Beta moves on every frame
	// and its Plucked underline edges must stay frame-locked with Beta's LivePose displacement.
	movedAny := false
	for step := 1; step <= 4; step++ {
		h.Advance(16 * time.Millisecond)
		bx, _, _ := assertSynced(fmt.Sprintf("forward_%dms", step*16))
		if bStart.Bounds.X-bx > 10 {
			movedAny = true
		}
	}
	if !movedAny {
		t.Fatal("precondition failed: Beta did not visibly displace during forward short frames")
	}

	// Drag Alpha back left so Beta springs back toward its original slot; check short intermediate frames.
	h.MoveTo(pt(ax, ay))
	h.Frame()
	for step := 1; step <= 4; step++ {
		h.Advance(16 * time.Millisecond)
		assertSynced(fmt.Sprintf("reverse_%dms", step*16))
	}

	// Release and verify underline stays synced through settle back to home and stops scheduling frames.
	h.ReleaseButton(pt(ax, ay), 0)
	h.Frame()
	for step := 1; step <= 4; step++ {
		h.Advance(16 * time.Millisecond)
		assertSynced(fmt.Sprintf("release_%dms", step*16))
	}
	h.Advance(1200 * time.Millisecond)
	bxFinal, _, _ := assertSynced("settled")
	if bStart.Bounds.X-bxFinal > 1 || bxFinal-bStart.Bounds.X > 1 {
		t.Fatalf("Beta did not return to home X=%.1f, got %.1f", bStart.Bounds.X, bxFinal)
	}
	if h.MotionPending() {
		t.Fatal("Plucked canvas kept scheduling frames after LivePose settle completed")
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
