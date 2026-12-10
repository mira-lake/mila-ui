package tabs_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
				selected := "first"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
						tabs.Tabs(c, &selected, []tabs.Item{
							{ID: "first", Label: "Overview"},
							{ID: "second", Label: "History"},
							{ID: "third", Label: "Archived", Disabled: true},
						}, tabs.Options{Variant: tabs.Plucked})
					})
				}, 400, 160)
				// Let initial strip measurement settle and ensure initial mount is idle.
				tt.Advance(20 * time.Millisecond)
				_ = tt.Image()
				if tt.FramePending() {
					t.Fatal("initial mounted plucked tabs kept scheduling frames while idle")
				}

				tab := func(label string) ui.AccessInfo {
					t.Helper()
					entry, ok := tt.AccessByRole(ui.RoleTab, label)
					if !ok {
						t.Fatalf("missing tab %q", label)
					}
					return entry
				}
				first, second, third := tab("Overview"), tab("History"), tab("Archived")
				if !first.Selected || second.Selected || !third.Disabled {
					t.Fatal("initial tab accessibility semantics lost")
				}

				img := tt.Image()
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
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Overview") {
					t.Fatal("native Tab did not focus selected tab")
				}
				tt.Advance(800 * time.Millisecond)
				img = tt.Image()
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
				tt.Move(second.Bounds.X+second.Bounds.W*0.35, second.Bounds.Y+second.Bounds.H*0.4)
				tt.Advance(160 * time.Millisecond)
				img = tt.Image()
				if got := img.RGBAAt(sx, int(second.Bounds.Y)+4); got != hostRGBA {
					t.Fatalf("hovered unselected tab painted background block %v, want transparent host %v", got, hostRGBA)
				}
				if countStringPixelsInBand(img, int(second.Bounds.X)+12, int(second.Bounds.X+second.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) == 0 {
					t.Fatal("hovered unselected tab did not render underline string")
				}

				// Hovering disabled tab renders no string.
				tt.Move(third.Bounds.X+third.Bounds.W/2, third.Bounds.Y+third.Bounds.H/2)
				tt.Advance(220 * time.Millisecond)
				img = tt.Image()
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
	selected := "bio"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appearance.Theme)
		ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
			tabs.Tabs(c, &selected, []tabs.Item{
				{ID: "bio", Label: "Bio"},
				{ID: "go", Label: "Go"},
				{ID: "arch", Label: "Architecture and Release Notes"},
			}, tabs.Options{Variant: tabs.Plucked})
		})
	}, 640, 160)
	tt.Advance(20 * time.Millisecond)
	_ = tt.Image()

	shortTab, ok := tt.AccessByRole(ui.RoleTab, "Go")
	if !ok {
		t.Fatal("missing short tab")
	}
	longTab, ok := tt.AccessByRole(ui.RoleTab, "Architecture and Release Notes")
	if !ok {
		t.Fatal("missing long tab")
	}
	bioTab, ok := tt.AccessByRole(ui.RoleTab, "Bio")
	if !ok {
		t.Fatal("missing selected tab")
	}

	restY := int(longTab.Bounds.Y + longTab.Bounds.H)

	// Pluck the long tab near its left side (30%): should bend downward at attack peak and stay unclipped.
	tt.Move(longTab.Bounds.X+longTab.Bounds.W*0.30, longTab.Bounds.Y+longTab.Bounds.H*0.35)
	tt.Advance(55 * time.Millisecond)
	peakImg := tt.Image()
	if !tt.FramePending() {
		t.Fatal("expected active animation frame during plucked oscillation")
	}
	belowRest := countNonHostInBand(peakImg, int(longTab.Bounds.X)+14, int(longTab.Bounds.X+longTab.Bounds.W)-14, restY+2, restY+5, hostRGBA)
	if belowRest == 0 {
		t.Fatal("expected downward plucked curve below resting line at peak")
	}

	// Pluck the short tab right after so we can compare settlement times.
	tt.Move(shortTab.Bounds.X+shortTab.Bounds.W*0.5, shortTab.Bounds.Y+shortTab.Bounds.H*0.4)
	tt.Advance(500 * time.Millisecond)
	_ = tt.Image()
	// By 500ms after plucking the short tab, its ~400ms ring has already settled completely.
	if tt.FramePending() {
		t.Fatalf("short tab did not settle and stop scheduling frames within 500ms")
	}

	// Pluck the long tab again and check that at 550ms it is still ringing (longer duration than short tab).
	tt.Move(longTab.Bounds.X+longTab.Bounds.W*0.6, longTab.Bounds.Y+longTab.Bounds.H*0.4)
	tt.Advance(550 * time.Millisecond)
	_ = tt.Image()
	if !tt.FramePending() {
		t.Fatal("long tab settled too early; expected longer ring duration than short tab")
	}
	// After 1300ms total, even the longest string must settle and stop requesting frames.
	tt.Advance(800 * time.Millisecond)
	settledImg := tt.Image()
	if tt.FramePending() {
		t.Fatal("long tab kept scheduling frames after full ring duration")
	}
	// Leaving the unselected tab retracts the string and returns to zero idle frames.
	tt.Move(4, 4)
	tt.Advance(45 * time.Millisecond)
	_ = tt.Image()
	if !tt.FramePending() {
		t.Fatal("expected retracting animation frame after pointer leaves unselected tab")
	}
	tt.Advance(200 * time.Millisecond)
	clearedImg := tt.Image()
	if tt.FramePending() {
		t.Fatal("retracted tab kept scheduling frames")
	}
	if countStringPixelsInBand(clearedImg, int(longTab.Bounds.X)+12, int(longTab.Bounds.X+longTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
		t.Fatal("unselected tab left visible pixels after retracting")
	}
	if countStringPixelsInBand(settledImg, int(longTab.Bounds.X)+14, int(longTab.Bounds.X+longTab.Bounds.W)-14, restY-1, restY+1, restY, hostRGBA, seamRGBA) == 0 {
		t.Fatal("settled hovered string was not flat on the resting line")
	}

	// Sweeping across the already-selected tab plucks its persistent mark lightly, then settles flat.
	tt.Move(bioTab.Bounds.X+bioTab.Bounds.W*0.5, bioTab.Bounds.Y+bioTab.Bounds.H*0.4)
	tt.Advance(25 * time.Millisecond)
	_ = tt.Image()
	if !tt.FramePending() {
		t.Fatal("sweeping across selected tab did not pluck its active string")
	}
	tt.Advance(600 * time.Millisecond)
	_ = tt.Image()
	if tt.FramePending() {
		t.Fatal("selected tab did not return to idle after sweep pluck")
	}

	// Re-entering from outside along the bottom edge plucks upward above the resting line.
	tt.Move(4, 150)
	tt.Advance(20 * time.Millisecond)
	_ = tt.Image()
	tt.Move(longTab.Bounds.X+longTab.Bounds.W*0.5, longTab.Bounds.Y+longTab.Bounds.H*0.86)
	tt.Advance(55 * time.Millisecond)
	upImg := tt.Image()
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
		selected := "a"
		reduce := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Architecture Overview"},
				}, tabs.Options{Variant: tabs.Plucked, ReduceMotion: reduce})
			})
		}, 500, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()

		bTab, _ := tt.AccessByRole(ui.RoleTab, "Architecture Overview")
		restY := int(bTab.Bounds.Y + bTab.Bounds.H)

		// Start motion, then enable ReduceMotion mid-flight: must settle immediately.
		tt.Move(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4)
		tt.Advance(40 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("expected active motion before ReduceMotion cutoff")
		}
		reduce = true
		tt.Frame()
		img := tt.Image()
		if tt.FramePending() {
			t.Fatal("enabling ReduceMotion mid-flight did not stop animation frames immediately")
		}
		if countNonHostInBand(img, int(bTab.Bounds.X)+14, int(bTab.Bounds.X+bTab.Bounds.W)-14, restY+2, restY+5, hostRGBA) != 0 {
			t.Fatal("ReduceMotion left curved pixels below resting line")
		}
		if countStringPixelsInBand(img, int(bTab.Bounds.X)+14, int(bTab.Bounds.X+bTab.Bounds.W)-14, restY-1, restY+1, restY, hostRGBA, seamRGBA) == 0 {
			t.Fatal("ReduceMotion did not display flat hover indicator")
		}

		// Leaving under ReduceMotion clears immediately with zero animation frames.
		tt.Move(4, 4)
		img = tt.Image()
		if tt.FramePending() {
			t.Fatal("leaving under ReduceMotion scheduled animation frames")
		}
		if countStringPixelsInBand(img, int(bTab.Bounds.X)+12, int(bTab.Bounds.X+bTab.Bounds.W)-12, restY-2, restY+2, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("leaving under ReduceMotion did not clear static indicator immediately")
		}

		// System preference ReduceMotion also disables animation even when option is false.
		reduce = false
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Move(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("system ReduceMotion preference still scheduled animation frames")
		}
	})

	t.Run("window hidden stops motion and does not resurrect on show", func(t *testing.T) {
		selected := "a"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Long Tab Title Here"},
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, 480, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()
		bTab, _ := tt.AccessByRole(ui.RoleTab, "Long Tab Title Here")
		tt.Move(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4)
		tt.Advance(40 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("expected active animation before hiding window")
		}
		tt.SetWindowHidden(true)
		tt.Frame()
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("hidden window continued scheduling plucked animation frames")
		}
		// Move pointer off the tab while hidden, then re-show: the old ring must remain cleared.
		tt.Move(4, 4)
		tt.SetWindowHidden(false)
		tt.Frame()
		img := tt.Image()
		if tt.FramePending() {
			t.Fatal("re-showing window resurrected an old plucked ring")
		}
		restY := int(bTab.Bounds.Y + bTab.Bounds.H)
		if countStringPixelsInBand(img, int(bTab.Bounds.X)+12, int(bTab.Bounds.X+bTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("re-showing window left stale hover underline pixels")
		}
	})

	t.Run("disabled option and ancestor keep muted selected mark and seed hover on re-enable", func(t *testing.T) {
		for _, modeName := range []string{"option", "ancestor"} {
			t.Run(modeName, func(t *testing.T) {
				selected := "a"
				disabled := false
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					col := ui.Column(c).Fill().Background(host).Padding(16)
					optDisabled := false
					if modeName == "ancestor" {
						col.Disabled(disabled)
					} else {
						optDisabled = disabled
					}
					col.Children(func() {
						tabs.Tabs(c, &selected, []tabs.Item{
							{ID: "a", Label: "Alpha"},
							{ID: "b", Label: "Long Tab Title"},
						}, tabs.Options{Variant: tabs.Plucked, Disabled: optDisabled})
					})
				}, 480, 160)
				tt.Advance(20 * time.Millisecond)
				_ = tt.Image()

				aTab, _ := tt.AccessByRole(ui.RoleTab, "Alpha")
				bTab, _ := tt.AccessByRole(ui.RoleTab, "Long Tab Title")
				restY := int(aTab.Bounds.Y + aTab.Bounds.H)

				disabled = true
				tt.Frame()
				img := tt.Image()
				disabledSeam := img.RGBAAt(int(bTab.Bounds.X)+2, restY)
				if countStringPixelsInBand(img, int(aTab.Bounds.X)+14, int(aTab.Bounds.X+aTab.Bounds.W)-14, restY-1, restY+1, restY, hostRGBA, disabledSeam) == 0 {
					t.Fatal("disabled TabsPlucked lost its muted selected string")
				}
				if countStringPixelsInBand(img, int(bTab.Bounds.X)+12, int(bTab.Bounds.X+bTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, disabledSeam) != 0 {
					t.Fatal("disabled unselected tab painted unexpected underline pixels")
				}
				if tt.FramePending() {
					t.Fatal("disabled TabsPlucked scheduled animation frames")
				}

				// Park pointer over unselected B while disabled, then re-enable:
				// the stationary pointer must not trigger a fresh entrance pluck.
				tt.Move(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4)
				disabled = false
				tt.Frame()
				tt.Advance(30 * time.Millisecond)
				_ = tt.Image()
				if tt.FramePending() {
					t.Fatal("re-enabling TabsPlucked plucked under an already-stationary pointer")
				}
				// Genuine movement over B now plucks normally.
				tt.Move(bTab.Bounds.X+bTab.Bounds.W*0.5+6, bTab.Bounds.Y+bTab.Bounds.H*0.4)
				tt.Advance(30 * time.Millisecond)
				_ = tt.Image()
				if !tt.FramePending() {
					t.Fatal("moving pointer after re-enable did not pluck")
				}
			})
		}
	})

	t.Run("custom accent RTL closable and drag reorder", func(t *testing.T) {
		accent := ui.Hex("#C84B31")
		selected := "one"
		pages := []tabs.Item{
			{ID: "one", Label: "One", Closable: true},
			{ID: "two", Label: "Two", Closable: true},
			{ID: "three", Label: "Three", Closable: true},
		}
		move := func(id string, to int) {
			from := slices.IndexFunc(pages, func(p tabs.Item) bool { return p.ID == id })
			if from < 0 || to < 0 || to >= len(pages) || from == to {
				return
			}
			item := pages[from]
			pages = slices.Delete(pages, from, from+1)
			pages = slices.Insert(pages, to, item)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, pages, tabs.Options{
					Variant:   tabs.Plucked,
					Accent:    accent,
					OnReorder: move,
					OnClose: func(id string) {
						pages = slices.DeleteFunc(pages, func(p tabs.Item) bool { return p.ID == id })
					},
				})
			})
		}, 500, 160)
		tt.Advance(20 * time.Millisecond)
		img := tt.Image()
		one, _ := tt.AccessByRole(ui.RoleTab, "One")
		restY := int(one.Bounds.Y + one.Bounds.H)
		if !hasColorNearY(img, int(one.Bounds.X+one.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("custom accent was not applied to selected plucked string")
		}

		// Drag "One" past "Two": verify mid-drag lifts cleanly and drop settles at index 1.
		two, _ := tt.AccessByRole(ui.RoleTab, "Two")
		tt.Press(one.Bounds.X+one.Bounds.W*0.3, one.Bounds.Y+one.Bounds.H*0.5)
		tt.Move(two.Bounds.X+two.Bounds.W*0.8, one.Bounds.Y+one.Bounds.H*0.5)
		midImg := tt.Image()
		// Mid-drag should hide the resting plucked string behind the lifted tab across the full vertical window.
		if hasColorNearY(midImg, int(one.Bounds.X+one.Bounds.W*0.5), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("selected tab left a stationary plucked string behind while lifted in drag")
		}
		tt.Release(two.Bounds.X+two.Bounds.W*0.8, one.Bounds.Y+one.Bounds.H*0.5)
		tt.Advance(500 * time.Millisecond)
		if pages[1].ID != "one" || selected != "one" {
			t.Fatalf("drag reorder under TabsPlucked failed: order=%v selected=%q", []string{pages[0].ID, pages[1].ID, pages[2].ID}, selected)
		}
		img = tt.Image()
		oneMoved, _ := tt.AccessByRole(ui.RoleTab, "One")
		if !hasColorNearY(img, int(oneMoved.Bounds.X+oneMoved.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("reordered selected tab did not restore its resting accent string after drop")
		}

		// Dragging the selected tab and pressing Esc while still holding must restore
		// its selected string immediately on the next frame without waiting for release or re-plucking.
		tt.Press(oneMoved.Bounds.X+oneMoved.Bounds.W*0.3, oneMoved.Bounds.Y+oneMoved.Bounds.H*0.5)
		tt.Move(oneMoved.Bounds.X+oneMoved.Bounds.W*0.3+24, oneMoved.Bounds.Y+oneMoved.Bounds.H*0.5)
		_ = tt.Image()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		escImg := tt.Image()
		oneAfterEsc, _ := tt.AccessByRole(ui.RoleTab, "One")
		if !hasColorNearY(escImg, int(oneAfterEsc.Bounds.X+oneAfterEsc.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("selected tab lost its resting string immediately after Esc cancel while pointer was still held")
		}
		tt.Advance(250 * time.Millisecond)
		tt.Release(oneAfterEsc.Bounds.X+oneAfterEsc.Bounds.W*0.3+24, oneAfterEsc.Bounds.Y+oneAfterEsc.Bounds.H*0.5)
		tt.Advance(30 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("releasing after Esc-canceled drag falsely triggered a selection pluck")
		}

		// RTL renders without panic or lost selection mark.
		tt.SetDirection(ui.RightToLeft)
		tt.Advance(50 * time.Millisecond)
		img = tt.Image()
		one, _ = tt.AccessByRole(ui.RoleTab, "One")
		if !hasColorNearY(img, int(one.Bounds.X+one.Bounds.W/2), restY-1, restY+1, tabPixel(accent)) {
			t.Fatal("RTL plucked tab lost its selected accent string")
		}
	})

	t.Run("scrolling under stationary pointer does not pluck", func(t *testing.T) {
		selected := "p0"
		items := make([]tabs.Item, 14)
		for i := range items {
			items[i] = tabs.Item{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("Section %02d", i)}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Plucked})
			})
		}, 480, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()

		p1, ok := tt.AccessByRole(ui.RoleTab, "Section 01")
		if !ok {
			t.Fatal("missing Section 01 tab")
		}
		px, py := p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.4
		tt.Move(px, py)
		tt.Advance(900 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("initial hovered tab did not settle before scroll test")
		}

		// Horizontal wheel scroll moves another tab beneath the stationary pointer.
		// Allow the scrolled-away tab's short retract to finish, then confirm the
		// newly arrived tab underneath the unmoved pointer was never plucked.
		tt.Wheel(px, py, 140, 0)
		tt.Advance(180 * time.Millisecond)
		img := tt.Image()
		if tt.FramePending() {
			t.Fatal("scrolling tabs under a stationary pointer unexpectedly triggered a pluck")
		}
		var under ui.AccessInfo
		for _, a := range tt.AccessAll() {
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

		// A genuine pointer move now plucks the tab currently under the pointer.
		tt.Move(px+6, py)
		tt.Advance(30 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("real pointer movement after scroll did not trigger pluck")
		}
	})

	t.Run("keyboard switch touch cancel variant switch and close while ringing", func(t *testing.T) {
		selected := "a"
		variant := tabs.Plucked
		items := []tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true},
			{ID: "b", Label: "Longer Release Notes", Closable: true},
			{ID: "c", Label: "Notes", Closable: true},
		}
		var closedIDs []string
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, items, tabs.Options{
					Variant: variant,
					OnClose: func(id string) {
						closedIDs = append(closedIDs, id)
						items = slices.DeleteFunc(items, func(it tabs.Item) bool { return it.ID == id })
					},
				})
			})
		}, 560, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()

		// Keyboard Right arrow selects the next tab, lightly plucks its string, and settles idle.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if selected != "b" {
			t.Fatalf("keyboard right did not select b, got %q", selected)
		}
		tt.Advance(40 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("keyboard selection change did not trigger plucked string motion")
		}
		tt.Advance(1300 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("keyboard selection pluck did not settle idle")
		}

		// Touch press on an unselected tab followed by cancel retracts cleanly without switching selection.
		cTab, ok := tt.AccessByRole(ui.RoleTab, "Notes")
		if !ok {
			t.Fatal("missing Notes tab")
		}
		tt.FingerDown(cTab.Bounds.X+cTab.Bounds.W*0.5, cTab.Bounds.Y+cTab.Bounds.H*0.5)
		tt.Advance(30 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("touch press did not start pluck animation")
		}
		tt.FingerCancel()
		tt.Advance(220 * time.Millisecond)
		img := tt.Image()
		if selected != "b" {
			t.Fatalf("canceled touch switched selection to %q", selected)
		}
		if tt.FramePending() {
			t.Fatal("canceled touch kept animation frames running")
		}
		restY := int(cTab.Bounds.Y + cTab.Bounds.H)
		if countStringPixelsInBand(img, int(cTab.Bounds.X)+12, int(cTab.Bounds.X+cTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("canceled touch left stray underline pixels")
		}

		// Switching variant away from TabsPlucked mid-ring immediately clears state and stops frames.
		tt.Move(cTab.Bounds.X+cTab.Bounds.W*0.5, cTab.Bounds.Y+cTab.Bounds.H*0.4)
		tt.Advance(30 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("expected active pluck before switching variant")
		}
		variant = tabs.Line
		tt.Frame()
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("switching from TabsPlucked to TabsLine left pending animation frames")
		}

		// Switching back and closing an actively ringing tab via its real close button
		// delivers the original ID and cleans up immediately (far below 1100ms).
		variant = tabs.Plucked
		tt.Frame()
		tt.Move(cTab.Bounds.X+cTab.Bounds.W*0.4, cTab.Bounds.Y+cTab.Bounds.H*0.4)
		tt.Advance(30 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("expected active ring before closing hovered tab")
		}
		if err := tt.Click("关闭Notes"); err != nil {
			t.Fatalf("clicking real close button failed: %v", err)
		}
		if !slices.Equal(closedIDs, []string{"c"}) || slices.ContainsFunc(items, func(it tabs.Item) bool { return it.ID == "c" }) {
			t.Fatalf("clicking real close button did not deliver original ID c: closed=%v", closedIDs)
		}
		tt.Advance(40 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("closing an actively ringing tab via close button leaked animation frames")
		}
	})

	t.Run("touch panning without OnReorder works for quick and held swipes", func(t *testing.T) {
		for _, hold := range []time.Duration{0, 140 * time.Millisecond} {
			t.Run(fmt.Sprintf("hold=%v", hold), func(t *testing.T) {
				selected := "p0"
				items := make([]tabs.Item, 14)
				for i := range items {
					items[i] = tabs.Item{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("Section %02d", i)}
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
						tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Plucked})
					})
				}, 340, 160)
				tt.Advance(20 * time.Millisecond)
				_ = tt.Image()

				p0Before, _ := tt.AccessByRole(ui.RoleTab, "Section 00")
				p1, _ := tt.AccessByRole(ui.RoleTab, "Section 01")
				sx, sy := p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.5
				tt.FingerDown(sx, sy)
				if hold > 0 {
					tt.Advance(hold)
				}
				for step := 1; step <= 4; step++ {
					tt.FingerMove(sx-float32(step)*22, sy)
				}
				tt.FingerUp(sx-88, sy)
				tt.Advance(200 * time.Millisecond)

				p0After, _ := tt.AccessByRole(ui.RoleTab, "Section 00")
				if p0After.Bounds.X >= p0Before.Bounds.X-20 {
					t.Fatalf("horizontal touch pan with hold=%v did not scroll TabsPlucked strip: beforeX=%v afterX=%v", hold, p0Before.Bounds.X, p0After.Bounds.X)
				}
			})
		}
	})

	t.Run("rapid overflow tap reverse sweep disabled press and upward cross-tab entry", func(t *testing.T) {
		selected := "p0"
		disablePressed := false
		items := make([]tabs.Item, 14)
		for i := range items {
			items[i] = tabs.Item{ID: fmt.Sprintf("p%d", i), Label: fmt.Sprintf("Section %02d", i)}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			items[2].Disabled = disablePressed
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.Plucked})
			})
		}, 560, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()

		p0, _ := tt.AccessByRole(ui.RoleTab, "Section 00")
		p1, _ := tt.AccessByRole(ui.RoleTab, "Section 01")
		p2, _ := tt.AccessByRole(ui.RoleTab, "Section 02")
		p3, _ := tt.AccessByRole(ui.RoleTab, "Section 03")
		restY := int(p2.Bounds.Y + p2.Bounds.H)

		// Rapid 0ms touch tap inside scrollable strip (press+release in same gesture)
		// must arm the strip-level touch guard for both forward (p2) and reverse (p0) neighbors.
		tt.FingerDown(p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.5)
		tt.FingerUp(p1.Bounds.X+p1.Bounds.W*0.5, p1.Bounds.Y+p1.Bounds.H*0.5)
		if selected != "p1" {
			t.Fatalf("rapid tap on overflow strip did not select p1, got %q", selected)
		}
		// Immediately emulate mouse hover onto higher-index neighbor p2 and lower-index neighbor p0.
		tt.Move(p2.Bounds.X+p2.Bounds.W*0.5, p2.Bounds.Y+p2.Bounds.H*0.4)
		tt.Advance(20 * time.Millisecond)
		img := tt.Image()
		if got := countStringPixelsInBand(img, int(p2.Bounds.X)+12, int(p2.Bounds.X+p2.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA); got != 0 {
			t.Fatalf("emulated mouse hover onto p2 after rapid 0ms touch tap unexpectedly plucked: pixels=%d p2=%+v pending=%v", got, p2.Bounds, tt.FramePending())
		}
		tt.Move(p0.Bounds.X+p0.Bounds.W*0.5, p0.Bounds.Y+p0.Bounds.H*0.4)
		tt.Advance(15 * time.Millisecond)
		img = tt.Image()
		if countStringPixelsInBand(img, int(p0.Bounds.X)+12, int(p0.Bounds.X+p0.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("emulated mouse hover onto lower-index p0 after rapid touch tap unexpectedly plucked")
		}

		// Touch press on unselected p2, disable p2 mid-press, then release and move onto unselected p3 within guard:
		// strip-level guard must still suppress the emulated mouse pluck while selection stays on p1.
		tt.Advance(1200 * time.Millisecond)
		_ = tt.Image()
		tt.FingerDown(p2.Bounds.X+p2.Bounds.W*0.5, p2.Bounds.Y+p2.Bounds.H*0.5)
		tt.Advance(120 * time.Millisecond)
		disablePressed = true
		tt.Frame()
		tt.FingerUp(p2.Bounds.X+p2.Bounds.W*0.5, p2.Bounds.Y+p2.Bounds.H*0.5)
		if selected != "p1" {
			t.Fatalf("disabling pressed unselected tab p2 changed selection to %q", selected)
		}
		tt.Move(p3.Bounds.X+p3.Bounds.W*0.5, p3.Bounds.Y+p3.Bounds.H*0.4)
		tt.Advance(20 * time.Millisecond)
		img = tt.Image()
		if countStringPixelsInBand(img, int(p3.Bounds.X)+12, int(p3.Bounds.X+p3.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("disabling pressed tab mid-touch lost strip-level emulated mouse guard")
		}
		disablePressed = false
		tt.Frame()

		// Cross-tab upward sweep: enter p0 top-left, settle, move to p0 bottom-right,
		// then sweep right +6 DIP and upward -7 DIP into unselected p2? Here p1 is selected;
		// test into unselected p2 from p1 bottom-right so both bends are cleanly isolated.
		tt.Advance(1200 * time.Millisecond)
		tt.Move(p1.Bounds.X+10, p1.Bounds.Y+6)
		tt.Advance(1200 * time.Millisecond)
		_ = tt.Image()
		tt.Move(p1.Bounds.X+p1.Bounds.W-2, p1.Bounds.Y+p1.Bounds.H-6)
		tt.Advance(10 * time.Millisecond)
		tt.Move(p1.Bounds.X+p1.Bounds.W+4, p1.Bounds.Y+p1.Bounds.H-13)
		tt.Advance(55 * time.Millisecond)
		upImg := tt.Image()
		above := countNonHostInBand(upImg, int(p2.Bounds.X)+12, int(p2.Bounds.X+p2.Bounds.W)-12, restY-5, restY-2, hostRGBA)
		below := countNonHostInBand(upImg, int(p2.Bounds.X)+12, int(p2.Bounds.X+p2.Bounds.W)-12, restY+2, restY+5, hostRGBA)
		if above == 0 || below != 0 {
			t.Fatalf("cross-tab upward sweep did not bend upward: above=%d below=%d", above, below)
		}
	})

	t.Run("same-gesture press release does not restart pluck on selection", func(t *testing.T) {
		selected := "a"
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Go"},
				}, tabs.Options{Variant: tabs.Plucked})
			})
		}, 420, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()

		bTab, _ := tt.AccessByRole(ui.RoleTab, "Go")
		bx, by := bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.5
		// Hover and let the hover ring settle, then press and hold past the short
		// press ring (~400ms), then release to select b: releasing must NOT restart a fresh ring.
		tt.Move(bx, by)
		tt.Advance(500 * time.Millisecond)
		_ = tt.Image()
		tt.Press(bx, by)
		tt.Advance(500 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("press ring did not settle before release")
		}
		tt.Release(bx, by)
		if selected != "b" {
			t.Fatalf("release did not select b, got %q", selected)
		}
		tt.Advance(30 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("releasing same press gesture falsely restarted a second selection pluck")
		}
	})

	t.Run("touch pen dedupe and steady hover avoids pointer-move rebuilds", func(t *testing.T) {
		selected := "a"
		reduce := false
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Longer Release Notes"},
					{ID: "c", Label: "History"},
				}, tabs.Options{Variant: tabs.Plucked, ReduceMotion: reduce})
			})
		}, 560, 160)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()

		bTab, _ := tt.AccessByRole(ui.RoleTab, "Longer Release Notes")
		cTab, _ := tt.AccessByRole(ui.RoleTab, "History")

		// Touch tap selects b without restarting a second pluck on FingerUp or
		// within the emulated mouse guard window on an adjacent tab.
		bx, by := bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.5
		tt.FingerDown(bx, by)
		tt.Advance(20 * time.Millisecond)
		_ = tt.Image()
		if !tt.FramePending() {
			t.Fatal("touch press on unselected tab did not start pluck")
		}
		tt.FingerUp(bx, by)
		if selected != "b" {
			t.Fatalf("touch tap did not select b, got %q", selected)
		}
		// Emulated mouse move onto c within 20ms (< 60ms touch guard) must not pluck c.
		cx, cy := cTab.Bounds.X+cTab.Bounds.W*0.5, cTab.Bounds.Y+cTab.Bounds.H*0.4
		tt.Advance(20 * time.Millisecond)
		tt.Move(cx, cy)
		tt.Advance(20 * time.Millisecond)
		img := tt.Image()
		restY := int(cTab.Bounds.Y + cTab.Bounds.H)
		if countStringPixelsInBand(img, int(cTab.Bounds.X)+12, int(cTab.Bounds.X+cTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("emulated mouse hover inside touch guard window unexpectedly plucked adjacent tab")
		}

		// Pen press + release records the same non-mouse guard.
		tt.Advance(1200 * time.Millisecond)
		_ = tt.Image()
		aTab, _ := tt.AccessByRole(ui.RoleTab, "Alpha")
		tt.UsePointer(ui.PointerPen, 0.5)
		tt.Press(aTab.Bounds.X+aTab.Bounds.W*0.5, aTab.Bounds.Y+aTab.Bounds.H*0.5)
		tt.Advance(20 * time.Millisecond)
		tt.Release(aTab.Bounds.X+aTab.Bounds.W*0.5, aTab.Bounds.Y+aTab.Bounds.H*0.5)
		tt.UsePointer(ui.PointerMouse, 0)
		if selected != "a" {
			t.Fatalf("pen tap did not select a, got %q", selected)
		}
		tt.Advance(20 * time.Millisecond)
		tt.Move(cTab.Bounds.X+cTab.Bounds.W*0.4, cy)
		tt.Advance(20 * time.Millisecond)
		img = tt.Image()
		if countStringPixelsInBand(img, int(cTab.Bounds.X)+12, int(cTab.Bounds.X+cTab.Bounds.W)-12, restY-3, restY+4, restY, hostRGBA, seamRGBA) != 0 {
			t.Fatal("emulated mouse hover right after pen release unexpectedly plucked adjacent tab")
		}

		// After the guard expires, steady hover over a tab settles cleanly and
		// intra-tab pointer moves do not re-trigger plucking or extra rebuilds
		// beyond baseline TabsLine behavior.
		tt.Advance(1200 * time.Millisecond)
		tt.Move(bx, by)
		tt.Advance(1300 * time.Millisecond)
		_ = tt.Image()
		if tt.FramePending() {
			t.Fatal("steady hover tab did not settle idle")
		}
		buildsBefore := builds
		for dx := float32(2); dx <= 10; dx += 2 {
			tt.Move(bx+dx, by)
			_ = tt.Image()
			if tt.FramePending() {
				t.Fatal("intra-tab pointer move during steady hover unexpectedly re-plucked")
			}
		}
		pluckedMoves := builds - buildsBefore

		// Under ReduceMotion, intra-tab pointer motion also causes zero animation
		// frames and matches baseline build cadence.
		reduce = true
		tt.Frame()
		buildsBefore = builds
		for dx := float32(-2); dx >= -10; dx -= 2 {
			tt.Move(bx+dx, by)
			_ = tt.Image()
			if tt.FramePending() {
				t.Fatal("ReduceMotion intra-tab pointer move scheduled animation frames")
			}
		}
		reducedMoves := builds - buildsBefore

		baseSelected := "a"
		baseBuilds := 0
		baseTT := ui.NewTester(func(c *ui.Context) {
			baseBuilds++
			c.SetTheme(appearance.Theme)
			ui.Column(c).Fill().Background(host).Padding(16).Children(func() {
				tabs.Tabs(c, &baseSelected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Longer Release Notes"},
					{ID: "c", Label: "History"},
				}, tabs.Options{Variant: tabs.Line})
			})
		}, 560, 160)
		baseTT.Advance(20 * time.Millisecond)
		baseB, _ := baseTT.AccessByRole(ui.RoleTab, "Longer Release Notes")
		baseTT.Move(baseB.Bounds.X+baseB.Bounds.W*0.5, baseB.Bounds.Y+baseB.Bounds.H*0.5)
		baseTT.Advance(50 * time.Millisecond)
		baseBefore := baseBuilds
		for dx := float32(2); dx <= 10; dx += 2 {
			baseTT.Move(baseB.Bounds.X+baseB.Bounds.W*0.5+dx, baseB.Bounds.Y+baseB.Bounds.H*0.5)
		}
		baselineMoves := baseBuilds - baseBefore
		if pluckedMoves > baselineMoves || reducedMoves > baselineMoves {
			t.Fatalf("intra-tab moves caused extra rebuilds: plucked=%d reduced=%d baseline=%d", pluckedMoves, reducedMoves, baselineMoves)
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
