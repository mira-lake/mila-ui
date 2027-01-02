package button_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestMenuAndSplitButtonHeldEscapeStaysInsideDialog(t *testing.T) {
	for _, kind := range []string{"menu-popup-focus", "menu-trigger-focus", "split-popup-focus", "split-trigger-focus", "split-main-focus"} {
		t.Run(kind, func(t *testing.T) {
			dlg := ui.NewSignal(true)
			open := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Button("Outside")
					surface.Dialog(dlg, surface.DialogOptions{
						Title: prop.Str("Settings"),
					}, func() {
						var m *ui.MenuParts
						if kind == "menu-popup-focus" || kind == "menu-trigger-focus" {
							m = button.MenuButton(open, "Actions", button.Options{})
						} else {
							_, m = button.SplitButton(open, "Run", button.SplitOptions{
								MenuLabel: prop.Str("More actions"),
							})
						}
						m.Popup(func(ui.Element) {
							m.Item().Label("Export").OnClick(func() {}).Children(func() { ui.Text("Export") })
						})
					}, nil, nil)
				})
			}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			switch kind {
			case "menu-popup-focus":
				h.MustFocus("Actions")
				h.Key(0, ui.KeyDown)
				if !open.Peek() || !h.Focused("Export") {
					t.Fatalf("setup: open=%v focusedExport=%v", open.Peek(), h.Focused("Export"))
				}
			case "menu-trigger-focus":
				h.MustFocus("Actions")
				open.Set(true)
				h.Frame()
				h.MustFocus("Actions")
			case "split-popup-focus":
				h.MustFocus("More actions")
				h.Key(0, ui.KeyDown)
				if !open.Peek() || !h.Focused("Export") {
					t.Fatalf("setup: open=%v focusedExport=%v", open.Peek(), h.Focused("Export"))
				}
			case "split-trigger-focus":
				h.MustFocus("More actions")
				open.Set(true)
				h.Frame()
				h.MustFocus("More actions")
			case "split-main-focus":
				open.Set(true)
				h.Frame()
				h.MustFocus("Run")
			}

			h.KeyPress(0, ui.KeyEscape)
			h.Advance(400 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.Advance(50 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.Advance(50 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)

			if open.Peek() {
				t.Fatalf("%s: menu did not close on Escape", kind)
			}
			if !dlg.Peek() {
				t.Fatalf("%s: held Escape leaked and closed outer surface.Dialog", kind)
			}

			// Fresh Escape after release closes outer surface.Dialog (after
			// dismissing a visible focus tooltip if one is currently shown).
			_, tipShown := h.AccessByRole(ui.RoleTooltip, "More actions")
			h.Key(0, ui.KeyEscape)
			if tipShown {
				if !dlg.Peek() {
					t.Fatalf("%s: single Escape dismissed both visible tooltip and outer surface.Dialog", kind)
				}
				h.Key(0, ui.KeyEscape)
			}
			if dlg.Peek() {
				t.Fatalf("%s: fresh Escape after menu closed did not dismiss outer surface.Dialog", kind)
			}
		})
	}
}

func TestMenuAndSplitButtonReopenWhileEscapeHeld(t *testing.T) {
	for _, tc := range []struct {
		name   string
		split  bool
		reopen string
	}{
		{"menu-reopen-down", false, "down"},
		{"menu-reopen-signal", false, "signal"},
		{"split-reopen-down", true, "down"},
		{"split-reopen-signal", true, "signal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dlg := ui.NewSignal(true)
			open := ui.NewSignal(false)
			trigLabel := "Actions"
			if tc.split {
				trigLabel = "More actions"
			}

			h := testkit.New(t, func() {
				surface.Dialog(dlg, surface.DialogOptions{
					Title: prop.Str("Settings"),
				}, func() {
					var m *ui.MenuParts
					if tc.split {
						_, m = button.SplitButton(open, "Run", button.SplitOptions{
							MenuLabel: prop.Str("More actions"),
						})
					} else {
						m = button.MenuButton(open, "Actions", button.Options{})
					}
					m.Popup(func(ui.Element) {
						m.Item().Label("Export").OnClick(func() {}).Children(func() { ui.Text("Export") })
					})
				}, nil, nil)
			}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			h.MustFocus(trigLabel)
			h.Key(0, ui.KeyDown)
			if !open.Peek() || !h.Focused("Export") {
				t.Fatalf("setup: open=%v focusedExport=%v", open.Peek(), h.Focused("Export"))
			}

			// First Escape closes menu while keeping Escape held down.
			h.KeyPress(0, ui.KeyEscape)
			if open.Peek() || !dlg.Peek() {
				t.Fatalf("after first Escape press: open=%v dlg=%v", open.Peek(), dlg.Peek())
			}

			// Reopen menu while Escape is still held.
			if tc.reopen == "down" {
				h.MustFocus(trigLabel)
				h.Key(0, ui.KeyDown)
			} else {
				open.Set(true)
				h.Frame()
				h.MustFocus("Export")
			}
			if !open.Peek() || !h.Focused("Export") {
				t.Fatalf("reopen while Escape held failed: open=%v focusedExport=%v", open.Peek(), h.Focused("Export"))
			}

			// Inherited Escape repeats must not close the reopened menu or the outer dialog.
			h.Advance(400 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			if !open.Peek() {
				t.Fatalf("%s: held Escape repeat closed reopened menu", tc.name)
			}
			if !dlg.Peek() {
				t.Fatalf("%s: held Escape repeat closed outer surface.Dialog", tc.name)
			}

			// Release Escape; fresh Escape closes the menu, next fresh Escape closes Dialog.
			h.KeyRelease(0, ui.KeyEscape)
			h.Key(0, ui.KeyEscape)
			if open.Peek() || !dlg.Peek() {
				t.Fatalf("%s: first fresh Escape after release: open=%v dlg=%v, want false/true", tc.name, open.Peek(), dlg.Peek())
			}
			_, tipShown := h.AccessByRole(ui.RoleTooltip, trigLabel)
			h.Key(0, ui.KeyEscape)
			if tipShown {
				h.Key(0, ui.KeyEscape)
			}
			if dlg.Peek() {
				t.Fatalf("%s: next fresh Escape did not close outer surface.Dialog", tc.name)
			}
		})
	}
}

func TestToggleControlsHeldEnterDoesNotRepeat(t *testing.T) {
	t.Run("toggle-button-and-mode-button", func(t *testing.T) {
		tog := ui.NewSignal(false)
		mode := ui.NewSignal(false)
		togChanges, modeChanges := 0, 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				button.ToggleButton(tog, "Bold", button.Options{}).OnChange(func() { togChanges++ })
				button.ModeButton(mode, [2]button.ButtonMode{
					{Label: prop.Str("Preview")},
					{Label: prop.Str("Code")},
				}, button.Style{}).OnChange(func() { modeChanges++ })
			})
		}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Bold")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if togChanges != 1 || !tog.Peek() {
			t.Fatalf("ToggleButton held Enter: changes=%d on=%v, want 1/true", togChanges, tog.Peek())
		}
		h.Key(0, ui.KeyEnter)
		if togChanges != 2 || tog.Peek() {
			t.Fatalf("ToggleButton fresh Enter: changes=%d on=%v, want 2/false", togChanges, tog.Peek())
		}

		_ = h.MustAccessByRole(ui.RoleToggleButton, "Preview, switch to Code")
		h.MustFocus("Preview, switch to Code")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if modeChanges != 1 || !mode.Peek() {
			t.Fatalf("ModeButton held Enter: changes=%d second=%v, want 1/true", modeChanges, mode.Peek())
		}
		h.Key(0, ui.KeyEnter)
		if modeChanges != 2 || mode.Peek() {
			t.Fatalf("ModeButton fresh Enter: changes=%d second=%v, want 2/false", modeChanges, mode.Peek())
		}
	})

	t.Run("toggle-group-held-enter-and-removal-handoff", func(t *testing.T) {
		bold, italic, under := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		items := ui.NewSignalFunc([]button.ToggleItem{
			{ID: "bold", Label: "Bold", On: bold},
			{ID: "italic", Label: "Italic", On: italic},
			{ID: "under", Label: "Underline", On: under},
		}, nil)
		scroll := ui.NewScrollState()
		changes := 0

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(360), s.Height(160)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(220))
					button.ToggleGroup(items, button.ToggleGroupOptions{
						Label: prop.Str("Formatting"),
						OnChange: func(string, bool) {
							changes++
						},
					})
				})
			})
		}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))

		h.MustFocus("Bold")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if changes != 1 || !bold.Peek() {
			t.Fatalf("ToggleGroup held Enter: changes=%d bold=%v, want 1/true", changes, bold.Peek())
		}

		// Remove focused item while scrolled to top; handoff must not scroll and must ignore inherited repeat.
		scroll.ScrollTo(0, 0)
		h.Frame()
		h.KeyPress(0, ui.KeyEnter) // toggles bold off -> changes=2
		items.Set([]button.ToggleItem{
			{ID: "italic", Label: "Italic", On: italic},
			{ID: "under", Label: "Underline", On: under},
		})
		h.Frame()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if !h.Focused("Italic") {
			t.Fatal("removing focused Bold did not hand off focus to Italic")
		}
		if italic.Peek() || changes != 2 {
			t.Fatalf("inherited Enter repeat flipped Italic: italic=%v changes=%d", italic.Peek(), changes)
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("removal handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}

		// Replace all items with a fresh key while focused: handoff reaches the new item synchronously.
		strike := ui.NewSignal(false)
		items.Set([]button.ToggleItem{
			{ID: "strike", Label: "Strike", On: strike},
		})
		h.Frame()
		if !h.Focused("Strike") {
			t.Fatal("replacing focused ToggleGroup item with new key did not hand off focus to Strike")
		}
	})

	t.Run("toggle-group-removal-respects-disabled-external-and-host-blur", func(t *testing.T) {
		for _, mode := range []string{"skip-disabled", "external", "blur-before-flush", "blur-after-flush", "redirect", "inactive"} {
			t.Run(mode, func(t *testing.T) {
				a, b, d := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
				items := ui.NewSignalFunc([]button.ToggleItem{
					{ID: "a", Label: "Alpha", On: a},
					{ID: "b", Label: "Beta", On: b, Disabled: mode == "skip-disabled"},
					{ID: "d", Label: "Delta", On: d},
				}, nil)
				var c *ui.Context
				var outside ui.Element

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Gap(8)).Children(func() {
						outside = ui.Button("Outside")
						button.ToggleGroup(items, button.ToggleGroupOptions{
							Label: prop.Str("Tools"),
						})
					})
				}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
				h.Frame()

				next := []button.ToggleItem{
					{ID: "b", Label: "Beta", On: b, Disabled: mode == "skip-disabled"},
					{ID: "d", Label: "Delta", On: d},
				}

				switch mode {
				case "skip-disabled":
					h.MustFocus("Alpha")
					items.Set(next)
					h.Frame()
					if !h.Focused("Delta") {
						t.Fatal("removal handoff did not skip disabled Beta to focus Delta")
					}
				case "external":
					outside.Focus()
					h.Frame()
					items.Set(next)
					h.Frame()
					if !outside.Focused() {
						t.Fatal("unfocused ToggleGroup removal stole external focus")
					}
				case "blur-before-flush":
					h.MustFocus("Alpha")
					items.Set(next)
					c.Blur()
					h.Frame()
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("removal handoff overrode host c.Blur() before flush")
					}
				case "blur-after-flush":
					h.MustFocus("Alpha")
					items.Set(next)
					ui.Flush()
					c.Blur()
					h.Frame()
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("removal handoff overrode host c.Blur() after flush")
					}
				case "redirect":
					h.MustFocus("Alpha")
					items.Set(next)
					outside.Focus()
					h.Frame()
					if !outside.Focused() {
						t.Fatal("removal handoff overrode explicit host focus redirect")
					}
				case "inactive":
					h.MustFocus("Alpha")
					h.SetWindowActive(false)
					items.Set(next)
					h.Frame()
					if h.Focused("Beta") || h.Focused("Delta") {
						t.Fatal("removal handoff focused sibling while window inactive")
					}
				}
			})
		}
	})
}

func TestToggleGroupSameFlushRemoveAndMutateRetainedItem(t *testing.T) {
	for _, tc := range []struct {
		name      string
		initBDis  bool
		initBNil  bool
		withExtra bool
	}{
		{"disabled-B-only-becomes-enabled", true, false, false},
		{"disabled-B-with-Z-becomes-enabled", true, false, true},
		{"nil-on-B-only-gets-signal", false, true, false},
		{"nil-on-B-with-Z-gets-signal", false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := ui.NewSignal(false)
			bOld := ui.NewSignal(false)
			bNew := ui.NewSignal(false)
			z := ui.NewSignal(false)

			initItems := []button.ToggleItem{
				{ID: "a", Label: "Alpha", On: a},
				{ID: "b", Label: "Beta", On: bOld, Disabled: tc.initBDis},
			}
			if tc.initBNil {
				initItems[1].On = nil
			}
			if tc.withExtra {
				initItems = append(initItems, button.ToggleItem{ID: "z", Label: "Zeta", On: z})
			}

			items := ui.NewSignalFunc(initItems, nil)
			h := testkit.New(t, func() {
				button.ToggleGroup(items, button.ToggleGroupOptions{
					Label: prop.Str("Tools"),
				})
			}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Alpha")

			next := []button.ToggleItem{
				{ID: "b", Label: "Beta", On: bNew, Disabled: false},
			}
			if tc.withExtra {
				next = append(next, button.ToggleItem{ID: "z", Label: "Zeta", On: z})
			}
			items.Set(next)
			h.Frame()
			h.Frame()

			if !h.Focused("Beta") {
				t.Fatalf("%s: expected Beta to take focus after same-flush remove+enable (zetaFocused=%v)", tc.name, h.Focused("Zeta"))
			}
		})
	}
}

func TestToggleGroupMidWaitHostBlurAndRedirect(t *testing.T) {
	for _, action := range []string{"blur", "redirect", "handoff"} {
		t.Run(action, func(t *testing.T) {
			phase := ui.NewSignal(0)
			a, b, z := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			var c *ui.Context
			var outside ui.Element

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Gap(8)).Children(func() {
					outside = ui.Button("Outside")
					button.ToggleGroup(func() []button.ToggleItem {
						if phase.Get() == 0 {
							return []button.ToggleItem{
								{ID: "a", Label: "Alpha", On: a},
								{ID: "b", Label: "Beta", On: b, Disabled: true},
								{ID: "z", Label: "Zeta", On: z},
							}
						}
						return []button.ToggleItem{
							{ID: "b", Label: "Beta", On: b, Disabled: false},
							{ID: "z", Label: "Zeta", On: z},
						}
					}, button.ToggleGroupOptions{Label: prop.Str("Tools")})
				})
				m := ui.NewMemo(phase.Get)
				n := ui.NewMemo(m.Get)
				ui.Watch(n.Get, func(v, _ int) {
					if v == 1 {
						switch action {
						case "blur":
							c.Blur()
						case "redirect":
							outside.Focus()
						}
					}
				})
			}, testkit.WithSize(400, 180), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Alpha")
			phase.Set(1)
			ui.Flush()
			h.Frame()
			h.Frame()

			switch action {
			case "blur":
				if ui.Untrack(c.Root().FocusWithin) || h.Focused("Beta") || h.Focused("Zeta") {
					t.Fatalf("mid-wait host c.Blur() overridden: rootFocus=%v beta=%v zeta=%v",
						ui.Untrack(c.Root().FocusWithin), h.Focused("Beta"), h.Focused("Zeta"))
				}
			case "redirect":
				if !outside.Focused() {
					t.Fatal("mid-wait host redirect to Outside overridden")
				}
			case "handoff":
				if !h.Focused("Beta") {
					t.Fatalf("expected normal handoff to newly-enabled Beta (zetaFocused=%v)", h.Focused("Zeta"))
				}
			}
		})
	}
}

func TestExpandingIconButtonUnmountMidAnimationStopsCleanly(t *testing.T) {
	show := ui.NewSignal(true)
	selected := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Show(show, func() {
				button.ExpandingIconButton("Refresh", icons.RefreshCw(), button.Style{
					Selected: selected.Get,
				})
			})
		})
	}, testkit.WithSize(320, 120))
	h.Frame()

	selected.Set(true)
	h.Advance(40 * time.Millisecond)
	h.Frame()

	show.Set(false)
	h.Frame()
	h.Frame()

	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("unmounted ExpandingIconButton left pending work: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}
