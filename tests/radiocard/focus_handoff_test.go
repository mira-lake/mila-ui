package radiocard_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
)

func TestRadioCardsDisabledHandoffPreventsScroll(t *testing.T) {
	sel := ui.NewSignal("a")
	disableBeta := ui.NewSignal(false)
	scroll := ui.NewScrollState()

	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(180)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(260))
				radiocard.RadioCards(sel, func() []radiocard.Option {
					return []radiocard.Option{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta", Disabled: disableBeta.Get()},
						{ID: "c", Label: "Gamma"},
					}
				}, radiocard.Options{
					Label:  prop.Str("Plans"),
					Layout: radiocard.List,
				})
			})
		})
	}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))

	h.MustFocus("Beta")
	scroll.ScrollTo(0, 0)
	h.Frame()
	if y := scroll.Y(); y != 0 {
		t.Fatalf("setup scroll Y = %.1f, want 0", y)
	}
	if !h.Focused("Beta") {
		t.Fatal("expected focus on Beta before disabling")
	}

	disableBeta.Set(true)
	h.Frame()

	if !h.Focused("Gamma") {
		t.Fatal("expected disabled Beta to hand off focus to Gamma")
	}
	if y := scroll.Y(); y != 0 {
		t.Fatalf("disabled handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
	}
	if sel.Peek() != "a" {
		t.Fatalf("disabled handoff altered selection to %q, want a", sel.Peek())
	}
}

func TestRadioCardsRemoveFocusedOptionHandsOff(t *testing.T) {
	t.Run("remove-middle-prevents-scroll", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(180)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(260))
					radiocard.RadioCards(sel, opts, radiocard.Options{
						Label:  prop.Str("Plans"),
						Layout: radiocard.List,
					})
				})
			})
		}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		scroll.ScrollTo(0, 0)
		h.Frame()

		opts.Set([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "c", Label: "Gamma"},
		})
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("removing focused Beta did not hand off focus to Gamma")
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("removal handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}
		if sel.Peek() != "a" {
			t.Fatalf("removal handoff altered selection to %q, want a", sel.Peek())
		}
	})

	t.Run("remove-middle-skips-disabled-right-neighbor", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma", Disabled: true},
			{ID: "d", Label: "Delta"},
		}, nil)

		h := testkit.New(t, func() {
			radiocard.RadioCards(sel, opts, radiocard.Options{Layout: radiocard.List})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "c", Label: "Gamma", Disabled: true},
			{ID: "d", Label: "Delta"},
		})
		h.Frame()

		if !h.Focused("Alpha") {
			t.Fatal("expected focus on nearest enabled neighbor Alpha")
		}
	})

	t.Run("remove-last-and-first", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)

		h := testkit.New(t, func() {
			radiocard.RadioCards(sel, opts, radiocard.Options{Layout: radiocard.List})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Gamma")
		opts.Set([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		})
		h.Frame()
		if !h.Focused("Beta") {
			t.Fatal("removing last option Gamma did not hand off focus to Beta")
		}

		h.MustFocus("Alpha")
		opts.Set([]radiocard.Option{
			{ID: "b", Label: "Beta"},
		})
		h.Frame()
		if !h.Focused("Beta") {
			t.Fatal("removing first option Alpha did not hand off focus to Beta")
		}
	})

	t.Run("shrink-and-reorder", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)

		h := testkit.New(t, func() {
			radiocard.RadioCards(sel, opts, radiocard.Options{Layout: radiocard.List})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]radiocard.Option{
			{ID: "c", Label: "Gamma"},
			{ID: "a", Label: "Alpha"},
		})
		h.Frame()
		if !h.Focused("Gamma") {
			t.Fatal("removing focused Beta during reorder did not hand off focus to Gamma")
		}
	})

	t.Run("same-frame-replace-all", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)

		h := testkit.New(t, func() {
			radiocard.RadioCards(sel, opts, radiocard.Options{Layout: radiocard.List})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]radiocard.Option{
			{ID: "x", Label: "Xray"},
			{ID: "y", Label: "Yankee"},
		})
		h.Frame()
		if !h.Focused("Yankee") {
			t.Fatal("same-frame list replacement dropped focus instead of focusing Yankee")
		}
	})

	t.Run("empty-or-all-disabled-does-not-steal-external-focus", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)
		var ctx *ui.Context

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				ui.Button("Outside")
				radiocard.RadioCards(sel, opts, radiocard.Options{Layout: radiocard.List})
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Outside")
		opts.Set([]radiocard.Option{{ID: "a", Label: "Alpha"}})
		h.Frame()
		if !h.Focused("Outside") {
			t.Fatal("removing option while Outside was focused stole external focus")
		}

		h.MustFocus("Alpha")
		opts.Set(nil)
		h.Frame()
		if h.Focused("Outside") || ui.Untrack(ctx.Root().FocusWithin) {
			t.Fatal("emptying group unexpectedly focused Outside")
		}
	})

	t.Run("onchange-focus-redirect-respected", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)
		var after ui.Element

		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				radiocard.RadioCards(sel, opts, radiocard.Options{
					Layout: radiocard.List,
					OnChange: func(id string) {
						if id == "b" {
							opts.Set([]radiocard.Option{
								{ID: "a", Label: "Alpha"},
								{ID: "c", Label: "Gamma"},
							})
							after.Focus()
						}
					},
				})
				after = ui.Button("After")
			})
		}, testkit.WithSize(420, 280), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		h.Key(0, ui.KeyRight)
		h.Frame()

		if sel.Peek() != "b" {
			t.Fatalf("selected = %q, want b", sel.Peek())
		}
		if !h.Focused("After") {
			t.Fatal("removal handoff overrode focus moved in OnChange")
		}
	})

	t.Run("inherited-repeat-blocked-after-removal-handoff", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]radiocard.Option{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)
		changes := 0

		h := testkit.New(t, func() {
			radiocard.RadioCards(sel, opts, radiocard.Options{
				Layout: radiocard.List,
				OnChange: func(id string) {
					changes++
					if id == "b" {
						opts.Set([]radiocard.Option{
							{ID: "a", Label: "Alpha"},
							{ID: "c", Label: "Gamma"},
						})
					}
				},
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		h.KeyPress(0, ui.KeyEnter)
		if !h.Focused("Gamma") || sel.Peek() != "b" || changes != 1 {
			t.Fatalf("after Enter press: gammaFocused=%v sel=%q changes=%d", h.Focused("Gamma"), sel.Peek(), changes)
		}

		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if sel.Peek() != "b" || changes != 1 {
			t.Fatalf("inherited Enter repeat activated Gamma: sel=%q changes=%d", sel.Peek(), changes)
		}

		h.Key(0, ui.KeySpace)
		if sel.Peek() != "c" || changes != 2 {
			t.Fatalf("fresh Space on Gamma did not select c: sel=%q changes=%d", sel.Peek(), changes)
		}
	})
}

func TestRadioCardsHostWatchBlurAndEnablePriority(t *testing.T) {
	t.Run("host-watch-blur-not-overridden", func(t *testing.T) {
		sel := ui.NewSignal("a")
		change := ui.NewSignal(false)
		var ctx *ui.Context
		sawRootFocusBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				radiocard.RadioCards(sel, func() []radiocard.Option {
					return []radiocard.Option{
						{ID: "a", Label: "Alpha", Disabled: change.Get()},
						{ID: "b", Label: "Beta", Disabled: !change.Get()},
					}
				}, radiocard.Options{Layout: radiocard.List})
				m1 := ui.NewMemo(func() bool { return change.Get() })
				m2 := ui.NewMemo(func() bool { return m1.Get() })
				m3 := ui.NewMemo(func() bool { return m2.Get() })
				ui.Watch(m3.Get, func(on, _ bool) {
					if on {
						sawRootFocusBeforeBlur = ui.Untrack(ctx.Root().FocusWithin)
						ctx.Blur()
					}
				})
			})
		}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		change.Set(true)
		h.Frame()
		h.Frame()

		if !sawRootFocusBeforeBlur {
			t.Fatal("expected root focus before host Watch Blur")
		}
		if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() || h.Focused("Beta") {
			t.Fatalf("host Watch Blur was overridden: root=%v overlay=%v beta=%v", ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay(), h.Focused("Beta"))
		}
	})

	t.Run("simultaneous-disable-prefers-enabling-right-neighbor", func(t *testing.T) {
		sel := ui.NewSignal("a")
		change := ui.NewSignal(false)

		h := testkit.New(t, func() {
			radiocard.RadioCards(sel, func() []radiocard.Option {
				return []radiocard.Option{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta", Disabled: change.Get()},
					{ID: "c", Label: "Gamma", Disabled: !change.Get()},
				}
			}, radiocard.Options{Layout: radiocard.List})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		change.Set(true)
		h.Frame()
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatalf("expected higher-priority enabling neighbor Gamma to take focus (alpha=%v)", h.Focused("Alpha"))
		}
	})
}

func TestRadioCardsWindowInactiveOrHiddenSkipsDisableHandoff(t *testing.T) {
	for _, tc := range []struct {
		name string
		hide func(h *testkit.Harness)
	}{
		{"window-hidden", func(h *testkit.Harness) { h.SetWindowHidden(true) }},
		{"window-inactive", func(h *testkit.Harness) { h.SetWindowActive(false) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal("a")
			disableBeta := ui.NewSignal(false)

			h := testkit.New(t, func() {
				radiocard.RadioCards(sel, func() []radiocard.Option {
					return []radiocard.Option{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta", Disabled: disableBeta.Get()},
						{ID: "c", Label: "Gamma"},
					}
				}, radiocard.Options{Layout: radiocard.List})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

			h.MustFocus("Beta")
			tc.hide(h)
			disableBeta.Set(true)
			h.Frame()
			h.Frame()

			if h.Focused("Gamma") || h.Focused("Alpha") {
				t.Fatalf("%s unexpectedly handed off focus: gamma=%v alpha=%v", tc.name, h.Focused("Gamma"), h.Focused("Alpha"))
			}
		})
	}
}
