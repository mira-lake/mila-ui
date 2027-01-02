package segmented_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func testSegMenuRenderer(onPick func()) func(*ui.MenuParts) {
	return func(parts *ui.MenuParts) {
		parts.Popup(func(panel ui.Element) {
			panel.Style(testMenuPanelStyle(140)).Label("Segment menu")
			parts.Item().Style(testMenuItemStyle()).Label("Action").OnClick(func() {
				if onPick != nil {
					onPick()
				}
			}).Children(func() { ui.Text("Action") })
		}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
	}
}

func TestSegmentedDisabledHandoffPreventsScroll(t *testing.T) {
	sel := ui.NewSignal("a")
	disableBeta := ui.NewSignal(false)
	scroll := ui.NewScrollState()

	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(160)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(240))
				segmented.Segmented(sel, func() []segmented.SegmentOption {
					return []segmented.SegmentOption{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta", Disabled: disableBeta.Get()},
						{ID: "c", Label: "Gamma"},
					}
				}, segmented.Options{Label: prop.Str("Mode")})
			})
		})
	}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))

	h.MustFocus("Beta")
	scroll.ScrollTo(0, 0)
	h.Frame()
	if y := scroll.Y(); y != 0 {
		t.Fatalf("setup scroll Y = %.1f, want 0", y)
	}

	disableBeta.Set(true)
	h.Frame()

	if !h.Focused("Gamma") {
		t.Fatal("disabled Beta did not hand off focus to Gamma")
	}
	if y := scroll.Y(); y != 0 {
		t.Fatalf("disabled handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
	}
}

func TestSegmentedRemoveFocusedOptionHandsOff(t *testing.T) {
	t.Run("remove-plain-middle-prevents-scroll", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		})
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(160)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(240))
					segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
				})
			})
		}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		scroll.ScrollTo(0, 0)
		h.Frame()

		opts.Set([]segmented.SegmentOption{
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
	})

	t.Run("remove-skips-disabled-right-neighbor", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma", Disabled: true},
			{ID: "d", Label: "Delta"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(460, 120), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "c", Label: "Gamma", Disabled: true},
			{ID: "d", Label: "Delta"},
		})
		h.Frame()
		if !h.Focused("Alpha") {
			t.Fatal("expected focus on nearest enabled neighbor Alpha")
		}
	})

	t.Run("same-frame-replace-all", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]segmented.SegmentOption{
			{ID: "x", Label: "Xray"},
			{ID: "y", Label: "Yankee"},
		})
		h.Frame()
		if !h.Focused("Yankee") {
			t.Fatal("same-frame list replacement dropped focus instead of focusing Yankee")
		}
	})

	t.Run("external-focus-and-onchange-redirect-respected", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		})
		var outside, after ui.Element

		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				outside = ui.Button("Outside")
				segmented.Segmented(sel, opts, segmented.Options{
					Label: prop.Str("Mode"),
					OnChange: func(id string) {
						if id == "b" {
							opts.Set([]segmented.SegmentOption{
								{ID: "a", Label: "Alpha"},
								{ID: "c", Label: "Gamma"},
							})
							after.Focus()
						}
					},
				})
				after = ui.Button("After")
			})
		}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))

		outside.Focus()
		h.Frame()
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma", Disabled: true},
		})
		h.Frame()
		if !h.Focused("Outside") {
			t.Fatal("updating options while Outside was focused stole focus")
		}

		h.MustFocus("Alpha")
		h.Key(0, ui.KeyRight)
		h.Frame()
		if !h.Focused("After") {
			t.Fatal("removal handoff overrode focus moved in OnChange")
		}
	})

	t.Run("inherited-repeat-blocked-after-handoff", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		})
		changes := 0

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{
				Label: prop.Str("Mode"),
				OnChange: func(id string) {
					changes++
					if id == "b" {
						opts.Set([]segmented.SegmentOption{
							{ID: "a", Label: "Alpha"},
							{ID: "c", Label: "Gamma"},
						})
					}
				},
			})
		}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))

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
			t.Fatalf("fresh Space on Gamma failed: sel=%q changes=%d", sel.Peek(), changes)
		}
	})
}

func TestSegmentedMenuTriggerDisableAndRemoveHandsOffFocus(t *testing.T) {
	t.Run("disable-menu-trigger-prevents-scroll", func(t *testing.T) {
		sel := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		disableBeta := ui.NewSignal(false)
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(420), s.Height(160)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(240))
					segmented.Segmented(sel, func() []segmented.SegmentOption {
						return []segmented.SegmentOption{
							{ID: "a", Label: "Alpha"},
							{
								ID:         "b",
								Label:      "Beta",
								Disabled:   disableBeta.Get(),
								MenuOpen:   menuOpen,
								MenuLabel:  "Beta menu",
								RenderMenu: testSegMenuRenderer(nil),
							},
							{ID: "c", Label: "Gamma"},
						}
					}, segmented.Options{Label: prop.Str("Mode")})
				})
			})
		}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))

		h.MustFocus("Beta menu")
		scroll.ScrollTo(0, 0)
		h.Frame()

		disableBeta.Set(true)
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("disabling segment with focused menu trigger did not hand off focus to Gamma")
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("menu trigger disable handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}
	})

	t.Run("remove-menu-trigger", func(t *testing.T) {
		sel := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{
				ID:         "b",
				Label:      "Beta",
				MenuOpen:   menuOpen,
				MenuLabel:  "Beta menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
			{ID: "c", Label: "Gamma"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(460, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Beta menu")
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "c", Label: "Gamma"},
		})
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("removing segment with focused menu trigger did not hand off focus to Gamma")
		}
	})

	t.Run("disable-while-menu-open", func(t *testing.T) {
		sel := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		disableBeta := ui.NewSignal(false)

		h := testkit.New(t, func() {
			segmented.Segmented(sel, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:         "b",
						Label:      "Beta",
						Disabled:   disableBeta.Get(),
						MenuOpen:   menuOpen,
						MenuLabel:  "Beta menu",
						RenderMenu: testSegMenuRenderer(nil),
					},
					{ID: "c", Label: "Gamma"},
				}
			}, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))

		h.MustClick("Beta menu")
		if !menuOpen.Peek() {
			t.Fatal("expected menu open")
		}

		disableBeta.Set(true)
		h.Frame()
		h.Frame()

		if menuOpen.Peek() {
			t.Fatal("disabling segment did not close open menu")
		}
		if !h.Focused("Gamma") {
			t.Fatal("disabling segment while menu open dropped focus instead of handing off to Gamma")
		}
	})

	t.Run("remove-menu-from-focused-trigger-and-swap-signal", func(t *testing.T) {
		sel := ui.NewSignal("a")
		open1 := ui.NewSignal(false)
		open2 := ui.NewSignal(false)
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{
				ID:         "b",
				Label:      "Beta",
				MenuOpen:   open1,
				MenuLabel:  "Beta menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
			{ID: "c", Label: "Gamma"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(460, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Beta menu")
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{
				ID:         "b",
				Label:      "Beta",
				MenuOpen:   open2,
				MenuLabel:  "Beta menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
			{ID: "c", Label: "Gamma"},
		})
		h.Frame()
		if !h.Focused("Beta menu") {
			t.Fatal("swapping MenuOpen signal dropped focus from Beta menu trigger")
		}

		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		})
		h.Frame()
		if !h.Focused("Beta") {
			t.Fatal("removing menu from focused trigger did not hand off focus to Beta radio")
		}
	})
}

func TestSegmentedMenuHeldEscapeIsolatedFromDialog(t *testing.T) {
	openCases := []struct {
		name string
		open func(h *testkit.Harness, sel *ui.Signal[string], menuOpen *ui.Signal[bool])
	}{
		{
			name: "menu-trigger",
			open: func(h *testkit.Harness, _ *ui.Signal[string], _ *ui.Signal[bool]) {
				h.MustClick("Beta menu")
			},
		},
		{
			name: "selected-radio-body",
			open: func(h *testkit.Harness, sel *ui.Signal[string], _ *ui.Signal[bool]) {
				sel.Set("b")
				h.Frame()
				h.MustClick("Beta")
			},
		},
		{
			name: "programmatic-focus-trigger-while-open",
			open: func(h *testkit.Harness, _ *ui.Signal[string], _ *ui.Signal[bool]) {
				h.MustClick("Beta menu")
				h.MustFocus("Beta menu")
			},
		},
		{
			name: "programmatic-focus-radio-while-open",
			open: func(h *testkit.Harness, _ *ui.Signal[string], _ *ui.Signal[bool]) {
				h.MustClick("Beta menu")
				h.MustFocus("Beta")
			},
		},
	}

	for _, tc := range openCases {
		t.Run(tc.name, func(t *testing.T) {
			dlgOpen := ui.NewSignal(true)
			sel := ui.NewSignal("a")
			menuOpen := ui.NewSignal(false)

			h := testkit.New(t, func() {
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
					segmented.Segmented(sel, []segmented.SegmentOption{
						{ID: "a", Label: "Alpha"},
						{
							ID:         "b",
							Label:      "Beta",
							MenuOpen:   menuOpen,
							MenuLabel:  "Beta menu",
							RenderMenu: testSegMenuRenderer(nil),
						},
						{ID: "c", Label: "Gamma"},
					}, segmented.Options{Label: prop.Str("Mode")})
				}, nil, nil)
			}, testkit.WithSize(540, 380), testkit.WithReduceMotion(true))

			tc.open(h, sel, menuOpen)
			if !menuOpen.Peek() || !dlgOpen.Peek() {
				t.Fatalf("setup failed: menuOpen=%v dlgOpen=%v", menuOpen.Peek(), dlgOpen.Peek())
			}

			h.KeyPress(0, ui.KeyEscape)
			if menuOpen.Peek() || !dlgOpen.Peek() {
				t.Fatalf("first Escape wrong: menuOpen=%v dlgOpen=%v", menuOpen.Peek(), dlgOpen.Peek())
			}

			h.Advance(200 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if !dlgOpen.Peek() {
				t.Fatal("held Escape repeat leaked and closed enclosing Dialog")
			}

			// A fresh Escape press while menu is closed must still close the Dialog.
			h.Key(0, ui.KeyEscape)
			if dlgOpen.Peek() {
				t.Fatal("fresh Escape while menu closed did not close enclosing Dialog")
			}
		})
	}

	t.Run("reopen-while-escape-held", func(t *testing.T) {
		dlgOpen := ui.NewSignal(true)
		sel := ui.NewSignal("b")
		menuOpen := ui.NewSignal(false)

		h := testkit.New(t, func() {
			surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
				segmented.Segmented(sel, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:         "b",
						Label:      "Beta",
						MenuOpen:   menuOpen,
						MenuLabel:  "Beta menu",
						RenderMenu: testSegMenuRenderer(nil),
					},
				}, segmented.Options{Label: prop.Str("Mode")})
			}, nil, nil)
		}, testkit.WithSize(540, 380), testkit.WithReduceMotion(true))

		h.MustClick("Beta menu")
		if !menuOpen.Peek() {
			t.Fatal("expected menu open")
		}

		h.KeyPress(0, ui.KeyEscape)
		if menuOpen.Peek() || !dlgOpen.Peek() {
			t.Fatalf("first Escape wrong: menuOpen=%v dlgOpen=%v", menuOpen.Peek(), dlgOpen.Peek())
		}

		// Reopen while Escape is still held down.
		menuOpen.Set(true)
		h.Frame()
		if !menuOpen.Peek() {
			t.Fatal("menu did not reopen while Escape held")
		}

		h.KeyRepeat(0, ui.KeyEscape)
		if !menuOpen.Peek() || !dlgOpen.Peek() {
			t.Fatalf("repeat Escape closed reopened menu or Dialog: menuOpen=%v dlgOpen=%v", menuOpen.Peek(), dlgOpen.Peek())
		}

		h.KeyRelease(0, ui.KeyEscape)
		h.Key(0, ui.KeyEscape)
		if menuOpen.Peek() || !dlgOpen.Peek() {
			t.Fatalf("fresh Escape after release should close only menu: menuOpen=%v dlgOpen=%v", menuOpen.Peek(), dlgOpen.Peek())
		}

		h.Key(0, ui.KeyEscape)
		if dlgOpen.Peek() {
			t.Fatal("second fresh Escape did not close Dialog")
		}
	})

	t.Run("closed-menu-single-escape-closes-dialog", func(t *testing.T) {
		dlgOpen := ui.NewSignal(true)
		sel := ui.NewSignal("b")
		menuOpen := ui.NewSignal(false)

		h := testkit.New(t, func() {
			surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
				segmented.Segmented(sel, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:         "b",
						Label:      "Beta",
						MenuOpen:   menuOpen,
						MenuLabel:  "Beta menu",
						RenderMenu: testSegMenuRenderer(nil),
					},
				}, segmented.Options{Label: prop.Str("Mode")})
			}, nil, nil)
		}, testkit.WithSize(540, 380), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		h.Key(0, ui.KeyEscape)
		if dlgOpen.Peek() {
			t.Fatal("single Escape with closed menu did not close enclosing Dialog")
		}
	})

	t.Run("real-tab-closes-menu-then-escape-closes-dialog", func(t *testing.T) {
		dlgOpen := ui.NewSignal(true)
		sel := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)

		h := testkit.New(t, func() {
			surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, func() {
				segmented.Segmented(sel, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:         "b",
						Label:      "Beta",
						MenuOpen:   menuOpen,
						MenuLabel:  "Beta menu",
						RenderMenu: testSegMenuRenderer(nil),
					},
				}, segmented.Options{Label: prop.Str("Mode")})
			}, nil, nil)
		}, testkit.WithSize(540, 380), testkit.WithReduceMotion(true))

		h.MustClick("Beta menu")
		if !menuOpen.Peek() {
			t.Fatal("expected menu open")
		}

		h.Key(0, ui.KeyTab)
		if menuOpen.Peek() || !dlgOpen.Peek() || !h.Focused("Beta menu") {
			t.Fatalf("Tab did not dismiss menu and return to Beta menu: open=%v dlg=%v focused=%v", menuOpen.Peek(), dlgOpen.Peek(), h.Focused("Beta menu"))
		}

		h.Key(0, ui.KeyEscape)
		if dlgOpen.Peek() {
			t.Fatal("fresh Escape after Tab menu dismissal did not close Dialog")
		}
	})
}
