package checkboxcard_test

import (
	"runtime"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCheckboxCardsFocusHandoffOnDisableRemoveAndSignalSwap(t *testing.T) {
	t.Run("disable-in-place-prevents-scroll", func(t *testing.T) {
		a, b, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		disableBeta := ui.NewSignal(false)
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(180)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(260))
					checkboxcard.CheckboxCards(func() []checkboxcard.Option {
						return []checkboxcard.Option{
							{ID: "a", Label: "Alpha", Checked: a},
							{ID: "b", Label: "Beta", Checked: b, Disabled: disableBeta.Get()},
							{ID: "c", Label: "Gamma", Checked: c},
						}
					}, checkboxcard.Options{
						Label:  prop.Str("Channels"),
						Layout: checkboxcard.List,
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

		disableBeta.Set(true)
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("disabling focused Beta did not hand off focus to Gamma")
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("disabled handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}
	})

	t.Run("disable-reason-hands-off", func(t *testing.T) {
		a, b, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		reason := ui.NewSignal("")

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards(func() []checkboxcard.Option {
				return []checkboxcard.Option{
					{ID: "a", Label: "Alpha", Checked: a},
					{ID: "b", Label: "Beta", Checked: b, DisabledReason: reason.Get()},
					{ID: "c", Label: "Gamma", Checked: c},
				}
			}, checkboxcard.Options{Layout: checkboxcard.List})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		reason.Set("Requires setup")
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("setting DisabledReason on focused Beta did not hand off focus to Gamma")
		}
	})

	t.Run("remove-middle-and-skip-disabled-neighbor", func(t *testing.T) {
		a, b, c, d := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		opts := ui.NewSignalFunc([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b},
			{ID: "c", Label: "Gamma", Checked: c, Disabled: true},
			{ID: "d", Label: "Delta", Checked: d},
		}, nil)

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards(opts, checkboxcard.Options{Layout: checkboxcard.List})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "c", Label: "Gamma", Checked: c, Disabled: true},
			{ID: "d", Label: "Delta", Checked: d},
		})
		h.Frame()

		if !h.Focused("Alpha") {
			t.Fatal("removing focused Beta did not hand off to nearest enabled neighbor Alpha")
		}
	})

	t.Run("same-frame-replace-all", func(t *testing.T) {
		a, b := ui.NewSignal(false), ui.NewSignal(false)
		x, y := ui.NewSignal(false), ui.NewSignal(false)
		opts := ui.NewSignalFunc([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b},
		}, nil)

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards(opts, checkboxcard.Options{Layout: checkboxcard.List})
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]checkboxcard.Option{
			{ID: "x", Label: "Xray", Checked: x},
			{ID: "y", Label: "Yankee", Checked: y},
		})
		h.Frame()

		if !h.Focused("Yankee") {
			t.Fatal("same-frame replacement dropped focus instead of focusing Yankee")
		}
	})

	t.Run("swap-checked-signal-preserves-same-id-focus-without-scroll", func(t *testing.T) {
		a, b1, b2, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		opts := ui.NewSignalFunc([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b1},
			{ID: "c", Label: "Gamma", Checked: c},
		}, nil)
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(180)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(260))
					checkboxcard.CheckboxCards(opts, checkboxcard.Options{Layout: checkboxcard.List})
				})
			})
		}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		scroll.ScrollTo(0, 0)
		h.Frame()

		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b2},
			{ID: "c", Label: "Gamma", Checked: c},
		})
		h.Frame()

		if !h.Focused("Beta") {
			t.Fatal("swapping Checked signal did not hand off focus to rebuilt same-ID card Beta")
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("signal-swap handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}

		h.Key(0, ui.KeySpace)
		if !b2.Peek() || b1.Peek() {
			t.Fatalf("Space on rebuilt Beta wrote b1=%v b2=%v, want b1=false b2=true", b1.Peek(), b2.Peek())
		}
	})

	t.Run("swap-checked-signal-disabled-or-readonly-falls-back-to-neighbor", func(t *testing.T) {
		a, b1, b2, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		ro := ui.NewMemo(func() bool { return false })
		opts := ui.NewSignalFunc([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b1},
			{ID: "c", Label: "Gamma", Checked: c},
		}, nil)

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards(opts, checkboxcard.Options{Layout: checkboxcard.List})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b2, Disabled: true},
			{ID: "c", Label: "Gamma", Checked: c},
		})
		h.Frame()
		if !h.Focused("Gamma") {
			t.Fatal("swapping signal onto disabled card did not fall back to Gamma")
		}

		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b2},
			{ID: "c", Label: "Gamma", Checked: c},
		})
		h.Frame()
		h.MustFocus("Beta")
		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: ro},
			{ID: "c", Label: "Gamma", Checked: c},
		})
		h.Frame()
		if !h.Focused("Gamma") {
			t.Fatal("swapping Checked to read-only reader did not fall back to Gamma")
		}
	})

	t.Run("external-focus-and-onchange-redirect-respected", func(t *testing.T) {
		a, b, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		opts := ui.NewSignalFunc([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b},
			{ID: "c", Label: "Gamma", Checked: c},
		}, nil)
		var outside, after ui.Element

		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				outside = ui.Button("Outside")
				checkboxcard.CheckboxCards(opts, checkboxcard.Options{
					Layout: checkboxcard.List,
					OnChange: func(id string, _ bool) {
						if id == "b" {
							opts.Set([]checkboxcard.Option{
								{ID: "a", Label: "Alpha", Checked: a},
								{ID: "c", Label: "Gamma", Checked: c},
							})
							after.Focus()
						}
					},
				})
				after = ui.Button("After")
			})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))

		outside.Focus()
		h.Frame()
		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b, Disabled: true},
			{ID: "c", Label: "Gamma", Checked: c},
		})
		h.Frame()
		if !h.Focused("Outside") {
			t.Fatal("disabling card while Outside had focus stole external focus")
		}

		opts.Set([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b},
			{ID: "c", Label: "Gamma", Checked: c},
		})
		h.Frame()
		h.MustFocus("Beta")
		h.Key(0, ui.KeySpace)
		h.Frame()
		if !h.Focused("After") {
			t.Fatal("removal handoff overrode focus moved in OnChange")
		}
	})
}

func TestCheckboxCardsHeldEnterAndSpaceDoNotRepeatToggle(t *testing.T) {
	t.Run("held-enter-on-same-card-toggles-once", func(t *testing.T) {
		a := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "a", Label: "Alpha", Checked: a},
			}, checkboxcard.Options{
				Layout:   checkboxcard.List,
				OnChange: func(string, bool) { changes++ },
			})
		}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if !a.Peek() || changes != 1 {
			t.Fatalf("held Enter toggled %d times (checked=%v), want 1 (true)", changes, a.Peek())
		}

		h.Key(0, ui.KeyEnter)
		if a.Peek() || changes != 2 {
			t.Fatalf("fresh Enter failed: checked=%v changes=%d", a.Peek(), changes)
		}
	})

	t.Run("held-space-on-same-card-toggles-once", func(t *testing.T) {
		a := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards([]checkboxcard.Option{
				{ID: "a", Label: "Alpha", Checked: a},
			}, checkboxcard.Options{
				Layout:   checkboxcard.List,
				OnChange: func(string, bool) { changes++ },
			})
		}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		h.KeyPress(0, ui.KeySpace)
		h.KeyRepeat(0, ui.KeySpace)
		h.KeyRepeat(0, ui.KeySpace)
		h.KeyRelease(0, ui.KeySpace)

		if !a.Peek() || changes != 1 {
			t.Fatalf("held Space toggled %d times (checked=%v), want 1 (true)", changes, a.Peek())
		}
	})

	t.Run("inherited-repeat-blocked-after-handoff", func(t *testing.T) {
		a, b, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		opts := ui.NewSignalFunc([]checkboxcard.Option{
			{ID: "a", Label: "Alpha", Checked: a},
			{ID: "b", Label: "Beta", Checked: b},
			{ID: "c", Label: "Gamma", Checked: c},
		}, nil)
		changes := 0

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards(opts, checkboxcard.Options{
				Layout: checkboxcard.List,
				OnChange: func(id string, _ bool) {
					changes++
					if id == "b" {
						opts.Set([]checkboxcard.Option{
							{ID: "a", Label: "Alpha", Checked: a},
							{ID: "c", Label: "Gamma", Checked: c},
						})
					}
				},
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		h.KeyPress(0, ui.KeyEnter)
		if !h.Focused("Gamma") || !b.Peek() || changes != 1 {
			t.Fatalf("after Enter press: gammaFocused=%v b=%v changes=%d", h.Focused("Gamma"), b.Peek(), changes)
		}

		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if c.Peek() || changes != 1 {
			t.Fatalf("inherited Enter repeat toggled Gamma: c=%v changes=%d", c.Peek(), changes)
		}

		h.Key(0, ui.KeyEnter)
		if !c.Peek() || changes != 2 {
			t.Fatalf("fresh Enter on Gamma failed: c=%v changes=%d", c.Peek(), changes)
		}
	})
}

func TestCheckboxCardsDisableWhileTargetSwapsSignal(t *testing.T) {
	a, b, c1, c2 := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	opts := ui.NewSignalFunc([]checkboxcard.Option{
		{ID: "a", Label: "Alpha", Checked: a},
		{ID: "b", Label: "Beta", Checked: b},
		{ID: "c", Label: "Gamma", Checked: c1},
	}, nil)

	h := testkit.New(t, func() {
		checkboxcard.CheckboxCards(opts, checkboxcard.Options{Layout: checkboxcard.List})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

	h.MustFocus("Beta")
	opts.Set([]checkboxcard.Option{
		{ID: "a", Label: "Alpha", Checked: a},
		{ID: "b", Label: "Beta", Checked: b, Disabled: true},
		{ID: "c", Label: "Gamma", Checked: c2},
	})
	h.Frame()
	h.Frame()

	if !h.Focused("Gamma") {
		t.Fatal("disabling Beta while replacing Gamma Checked signal dropped focus")
	}
	h.Key(0, ui.KeySpace)
	if !c2.Peek() || c1.Peek() {
		t.Fatalf("activating rebuilt Gamma wrote c1=%v c2=%v, want c1=false c2=true", c1.Peek(), c2.Peek())
	}
}

func TestCheckboxCardsHostWatchBlurAndEnablePriority(t *testing.T) {
	t.Run("host-watch-blur-not-overridden", func(t *testing.T) {
		a, b := ui.NewSignal(false), ui.NewSignal(false)
		change := ui.NewSignal(false)
		var ctx *ui.Context
		sawRootFocusBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				checkboxcard.CheckboxCards(func() []checkboxcard.Option {
					return []checkboxcard.Option{
						{ID: "a", Label: "Alpha", Checked: a, Disabled: change.Get()},
						{ID: "b", Label: "Beta", Checked: b, Disabled: !change.Get()},
					}
				}, checkboxcard.Options{Layout: checkboxcard.List})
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
		a, b, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		change := ui.NewSignal(false)

		h := testkit.New(t, func() {
			checkboxcard.CheckboxCards(func() []checkboxcard.Option {
				return []checkboxcard.Option{
					{ID: "a", Label: "Alpha", Checked: a},
					{ID: "b", Label: "Beta", Checked: b, Disabled: change.Get()},
					{ID: "c", Label: "Gamma", Checked: c, Disabled: !change.Get()},
				}
			}, checkboxcard.Options{Layout: checkboxcard.List})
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

func TestCheckboxCardsWindowInactiveOrHiddenSkipsDisableHandoff(t *testing.T) {
	for _, tc := range []struct {
		name string
		hide func(h *testkit.Harness)
	}{
		{"window-hidden", func(h *testkit.Harness) { h.SetWindowHidden(true) }},
		{"window-inactive", func(h *testkit.Harness) { h.SetWindowActive(false) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b, c := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			disableBeta := ui.NewSignal(false)

			h := testkit.New(t, func() {
				checkboxcard.CheckboxCards(func() []checkboxcard.Option {
					return []checkboxcard.Option{
						{ID: "a", Label: "Alpha", Checked: a},
						{ID: "b", Label: "Beta", Checked: b, Disabled: disableBeta.Get()},
						{ID: "c", Label: "Gamma", Checked: c},
					}
				}, checkboxcard.Options{Layout: checkboxcard.List})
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

func TestCheckboxCardsRemovedCardCheckedSignalCollectedImmediately(t *testing.T) {
	a := ui.NewSignal(false)
	b := ui.NewSignal(false)
	weakB := weak.Make(b)
	opts := ui.NewSignalFunc([]checkboxcard.Option{
		{ID: "a", Label: "Alpha", Checked: a},
		{ID: "b", Label: "Beta", Checked: b},
	}, nil)
	b = nil

	h := testkit.New(t, func() {
		checkboxcard.CheckboxCards(opts, checkboxcard.Options{Layout: checkboxcard.List})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

	// Remove Beta in a single publish without any follow-up republish.
	opts.Set([]checkboxcard.Option{
		{ID: "a", Label: "Alpha", Checked: a},
	})
	h.Frame()
	h.Frame()

	for range 12 {
		runtime.GC()
		if weakB.Value() == nil {
			break
		}
	}
	if weakB.Value() != nil {
		t.Fatal("removed card Checked signal was retained after single removal publish")
	}
}
