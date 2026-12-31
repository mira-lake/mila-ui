package split_test

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWindowControlsLabelsCallbacksAndDisabled(t *testing.T) {
	var minCalls, maxCalls, closeCalls int
	maximized := ui.NewSignal(false)
	minDisabled := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(240), s.Height(38), s.Justify(s.End)).Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				Maximized:        maximized.Get,
				MinimizeDisabled: minDisabled.Get,
				OnMinimize:       func() { minCalls++ },
				OnToggleMaximize: func() { maxCalls++; maximized.Set(!maximized.Peek()) },
				OnClose:          func() { closeCalls++ },
			})
		})
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))

	// Toggle the host state without moving the pointer. Only the icon changes.
	initial := h.Image()
	h.AssertBudget("caption icon", testkit.Budget{Made: testkit.Zero}, func() {
		maximized.Set(true)
		h.Frame()
		if bytes.Equal(initial.Pix, h.Image().Pix) {
			t.Error("Restore kept the Maximize icon")
		}
		maximized.Set(false)
		h.Frame()
		if !bytes.Equal(initial.Pix, h.Image().Pix) {
			t.Error("Maximize did not regain its original icon")
		}
	})

	h.MustClick("最小化")
	h.MustClick("最大化")
	h.MustClick("关闭")
	if minCalls != 1 || maxCalls != 1 || closeCalls != 1 || !maximized.Peek() {
		t.Fatalf("calls min=%d max=%d close=%d maximized=%v", minCalls, maxCalls, closeCalls, maximized.Peek())
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "还原"); !ok {
		t.Fatal("expected Restore label after maximizing")
	}

	// Disabling Minimize disables the corresponding caption button cleanly.
	minDisabled.Set(true)
	h.Frame()
	minBtn, ok := h.AccessByRole(ui.RoleButton, "最小化")
	if !ok || !minBtn.Disabled {
		t.Fatalf("expected disabled Minimize button, got %+v", minBtn)
	}
	_ = h.Click("最小化")
	if minCalls != 1 {
		t.Fatalf("disabled Minimize button fired callback (%d)", minCalls)
	}
}

func TestWindowControlsLateDisabledAndNonFiniteWidth(t *testing.T) {
	var closeCalls int
	lateDisabled := ui.NewSignal(false)
	var barEl ui.Element

	h := testkit.New(t, func() {
		host := ui.Row().Style(s.Width(240), s.Height(38), s.Justify(s.End))
		host.Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				ButtonWidth: float32(math.NaN()),
				CloseLabel:  prop.Str("Close"),
				OnClose:     func() { closeCalls++ },
			}).Ref(&barEl)
		})
		host.Disabled(lateDisabled)
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	// NaN ButtonWidth falls back to 3 * 46 = 138 DIP.
	barBounds := barEl.Bounds()
	if !(math.Abs(float64(barBounds.W-138)) <= 0.5) {
		t.Fatalf("NaN ButtonWidth total width = %v, want 138", barBounds.W)
	}
	h.MustClick("Close")
	if closeCalls != 1 {
		t.Fatalf("enabled closeCalls = %d, want 1", closeCalls)
	}

	// Late-disabling the enclosing host during click release suppresses OnClose.
	closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close")
	if !ok || closeBtn.Disabled {
		t.Fatalf("expected enabled Close button before press, got ok=%v %+v", ok, closeBtn)
	}
	cx := closeBtn.Bounds.X + closeBtn.Bounds.W/2
	cy := closeBtn.Bounds.Y + closeBtn.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	lateDisabled.Set(true)
	h.Frame()
	h.Release(ui.Point{X: cx, Y: cy})
	h.Frame()
	if closeCalls != 1 {
		t.Fatalf("late-disabled Close fired callback on release: closeCalls=%d", closeCalls)
	}
	closeBtn, ok = h.AccessByRole(ui.RoleButton, "Close")
	if !ok || !closeBtn.Disabled {
		t.Fatalf("expected late-disabled Close button to remain accessible and disabled, got ok=%v %+v", ok, closeBtn)
	}
}

func TestWindowControlsOffButtonDisabledReleasePreservesFirstEnterAndSpace(t *testing.T) {
	type btnCase struct {
		name string
		hits *int
	}
	var minHits, maxHits, closeHits int
	cases := []btnCase{
		{name: "Minimize", hits: &minHits},
		{name: "Maximize", hits: &maxHits},
		{name: "Close", hits: &closeHits},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			minHits, maxHits, closeHits = 0, 0, 0
			lateDisabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Row().
					Style(s.Width(260), s.Height(38), s.Justify(s.End)).
					Disabled(lateDisabled).
					Children(func() {
						split.WindowControls(split.WindowControlsOptions{
							OnMinimize:       func() { minHits++ },
							OnToggleMaximize: func() { maxHits++ },
							OnClose:          func() { closeHits++ },
						})
					})
			}, testkit.WithSize(280, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			focusButton := func() {
				t.Helper()
				for range 6 {
					if h.Focused(tc.name) {
						return
					}
					h.Key(0, ui.KeyTab)
				}
				t.Fatalf("could not focus %q via Tab", tc.name)
			}

			for i, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
				btn, ok := h.AccessByRole(ui.RoleButton, tc.name)
				if !ok || btn.Disabled {
					t.Fatalf("step %d: expected enabled %q button, got ok=%v %+v", i, tc.name, ok, btn)
				}
				inside := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				outside := ui.Point{X: 8, Y: 90}

				// Press inside, disable ancestor and paint, move outside and release.
				h.Press(inside, 0)
				lateDisabled.Set(true)
				h.Frame()
				h.MoveTo(outside)
				h.Release(outside)
				h.Frame()
				if *tc.hits != i {
					t.Fatalf("step %d: off-button disabled release fired %q (%d)", i, tc.name, *tc.hits)
				}

				// Re-enable, focus button via Tab, and verify the VERY FIRST Enter/Space fires once.
				lateDisabled.Set(false)
				h.Frame()
				focusButton()
				h.Key(0, key)
				h.Frame()
				if *tc.hits != i+1 {
					t.Fatalf("step %d (%v): first keyboard activation on %q swallowed: got %d, want %d", i, key, tc.name, *tc.hits, i+1)
				}
			}
		})
	}
}

func TestWindowControlsPrimaryPressOwnership(t *testing.T) {
	var calls [3]int
	var observed int
	h := testkit.New(t, func() {
		ui.Row().Style(s.Height(40), s.Scale(0.8)).Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				OnMinimize:       func() { calls[0]++ },
				OnToggleMaximize: func() { calls[1]++ },
				OnClose:          func() { calls[2]++ },
			}).ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp {
					observed++
				}
			})
		})
	}, testkit.WithSize(260, 80))
	h.SetLocale("en")
	labels := []string{"Minimize", "Maximize", "Close"}
	for _, from := range labels {
		a := h.MustFind(from).Center()
		for i, to := range labels {
			b := h.MustFind(to).Center()
			for _, button := range []int{1, 2} {
				calls, observed = [3]int{}, 0
				h.Press(a, 0)
				h.PressButton(b, button, 1)
				h.Release(b)
				h.ReleaseButton(b, button)
				if calls != [3]int{} || observed != 4 || !h.Focused(from) {
					t.Errorf("%s to %s via button %d: calls=%v, observed=%d, original focus=%t", from, to, button, calls, observed, h.Focused(from))
				}

				calls = [3]int{}
				var want [3]int
				check := func(action string) {
					t.Helper()
					want[i]++
					if calls != want {
						t.Fatalf("%s after %s to %s via button %d: calls=%v, want %v", action, from, to, button, calls, want)
					}
				}
				h.MustFocus(to)
				h.Key(0, ui.KeyEnter)
				check("Enter")
				h.Key(0, ui.KeySpace)
				check("Space")
				h.ClickAt(b)
				check("click")
			}
		}
	}
}

func TestWindowControlsCanceledClose(t *testing.T) {
	var calls int
	h := testkit.New(t, func() {
		ui.Row().Style(s.Height(40)).Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				CloseLabel:    prop.Str("Close"),
				OnClose:       func() { calls++ },
				MinimizeLabel: prop.Str("Minimize"),
				OnMinimize:    func() { t.Error("unexpected minimize") },
			})
		})
	}, testkit.WithSize(260, 80))
	closeAt, minAt := h.MustFind("Close").Center(), h.MustFind("Minimize").Center()
	x, y := int(closeAt.X)-12, int(closeAt.Y)
	rest := h.Image().RGBAAt(x, y)
	h.Press(closeAt, 0)
	pressed := h.Image().RGBAAt(x, y)
	if rest == pressed {
		t.Fatal("missing pressed appearance")
	}
	h.PressButton(minAt, 2, 1)
	h.ReleaseButton(minAt, 2)
	h.Release(closeAt)
	h.MoveTo(ui.Point{X: 4, Y: 70})
	if got := h.Image().RGBAAt(x, y); got != rest {
		t.Errorf("Close after capture loss = %v, want resting %v", got, rest)
	}
	h.Press(closeAt, 0)
	if got := h.Image().RGBAAt(x, y); got != pressed {
		t.Errorf("fresh Close press = %v, want %v", got, pressed)
	}
	h.CancelPress()
	h.Press(closeAt, 0)
	h.Release(minAt)
	if calls != 0 {
		t.Fatalf("canceled Close ran %d times", calls)
	}
	h.KeyPress(0, ui.KeySpace)
	h.PressButton(closeAt, 1, 1)
	h.ReleaseButton(closeAt, 1)
	h.KeyRelease(0, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("held Space after secondary press: calls=%d, want 1", calls)
	}
	h.FingerDown(closeAt)
	h.FingerUp(closeAt)
	if calls != 2 {
		t.Fatalf("touch after cancellation: calls=%d, want 2", calls)
	}
}

func TestWindowControlsDisabledDuringPress(t *testing.T) {
	ancestor, chain, local := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	var calls int
	var disableOnRelease, disableOnReturn bool
	h := testkit.New(t, func() {
		ui.Row().Style(s.Height(40)).KeepFocus().Disabled(ancestor).Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				CloseLabel:    prop.Str("Close"),
				OnClose:       func() { calls++ },
				CloseDisabled: local.Get,
			}).Disabled(chain).OnHover(func(over bool) {
				if over && disableOnReturn {
					chain.Set(true)
				}
			}).ObserveInput(func(ev ui.InputEvent) {
				if disableOnRelease && ev.Kind == ui.InputPointerUp {
					ancestor.Set(true)
				}
			})
		})
	}, testkit.WithSize(260, 80))
	at := h.MustFind("Close").Center()
	for _, layer := range []struct {
		name string
		lock *ui.Signal[bool]
	}{{"ancestor", ancestor}, {"chain", chain}, {"button", local}} {
		lock := layer.lock
		h.Press(at, 0)
		lock.Set(true)
		h.Release(at)
		if calls != 0 || !h.MustAccessByRole(ui.RoleButton, "Close").Disabled {
			t.Fatalf("%s disabled before paint: calls=%d, want disabled Close without activation", layer.name, calls)
		}
		lock.Set(false)
		h.ClickAt(at)
		if calls != 1 {
			t.Fatalf("first click after %s unlock: calls=%d, want 1", layer.name, calls)
		}
		calls = 0
		h.Press(at, 0)
		lock.Set(true)
		h.Frame()
		lock.Set(false)
		h.Frame()
		h.Release(at)
		if calls != 0 {
			t.Fatalf("%s unlock revived a canceled press: calls=%d", layer.name, calls)
		}
	}
	disableOnRelease = true
	h.ClickAt(at)
	if calls != 0 || !ancestor.Peek() {
		t.Fatal("host disabling Close during release did not prevent activation")
	}
	disableOnRelease = false
	ancestor.Set(false)
	// The release itself can move the pointer back inside after capture
	// observers have run, before the button receives its click.
	h.Press(at, 0)
	h.MoveTo(ui.Point{X: 4, Y: 70})
	disableOnReturn = true
	h.Release(at)
	if calls != 0 || !chain.Peek() {
		t.Fatalf("Close disabled by hover on release: calls=%d, chain=%t", calls, chain.Peek())
	}
	disableOnReturn = false
	local.Set(true)
	local.Set(false)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleButton, "Close").Disabled {
		t.Fatal("local unlock cleared the chained lock")
	}
	chain.Set(false)
	h.Frame()
	h.MustClick("Close")
	if calls != 1 {
		t.Fatalf("fresh click after unlock: calls=%d, want 1", calls)
	}
}

func TestWindowControlsCloseUnmountsOnce(t *testing.T) {
	open := ui.NewSignal(true)
	var calls int
	h := testkit.New(t, func() {
		ui.Show(open, func() {
			split.TitleBar(split.TitleBarOptions{
				Chrome: split.ChromeWindows,
				WindowControls: &split.WindowControlsOptions{
					OnClose: func() {
						calls++
						open.Set(false)
					},
				},
			})
		})
	}, testkit.WithSize(260, 80))
	h.SetLocale("en")
	for _, label := range []string{"Minimize", "Maximize"} {
		if !h.MustAccessByRole(ui.RoleButton, label).Disabled {
			t.Fatalf("%s enabled without a callback", label)
		}
	}
	h.MustClick("Close")
	if _, ok := h.Find("Close"); ok || calls != 1 || h.Timers() != 0 || h.Animating() || h.FrameRequested() {
		t.Fatalf("after Close: visible=%t calls=%d timers=%d animating=%t frame=%t", ok, calls, h.Timers(), h.Animating(), h.FrameRequested())
	}
}

func TestWindowControlsFocusFitsClippedTitleBar(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Justify(s.End), s.Overflow(s.Clip)).Children(func() {
			split.WindowControls(split.WindowControlsOptions{
				OnMinimize: func() {}, OnToggleMaximize: func() {}, OnClose: func() {},
			})
		})
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceLight))
	for _, name := range []string{"最小化", "最大化", "关闭"} {
		r := h.MustAccessByRole(ui.RoleButton, name).Bounds
		h.MustFocus(name)
		img := h.Image()
		x, y := int(r.Center().X), int(r.Center().Y)
		var edges [4]bool
		for i := range 4 {
			for j, pt := range [][2]int{{x, int(r.Y) + i}, {x, int(r.Y+r.H) - 1 - i}, {int(r.X) + i, y}, {int(r.X+r.W) - 1 - i, y}} {
				p := img.RGBAAt(pt[0], pt[1])
				edges[j] = edges[j] || int(p.B)-int(p.R) > 30
			}
		}
		if edges != [4]bool{true, true, true, true} || h.MustAccessByRole(ui.RoleButton, name).Bounds != r {
			t.Errorf("%s focus ring inside %v: top/bottom/left/right %v", name, r, edges)
		}
	}
}
