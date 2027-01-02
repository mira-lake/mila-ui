package segmented_test

import (
	"fmt"
	"runtime"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestSegmentedHandoffWhenTargetGainsMenuSameFrame(t *testing.T) {
	t.Run("delete-focused-menu-trigger-while-target-gains-menu", func(t *testing.T) {
		sel := ui.NewSignal("a")
		openB := ui.NewSignal(false)
		openC := ui.NewSignal(false)
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{
				ID:         "b",
				Label:      "Beta",
				MenuOpen:   openB,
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
				ID:         "c",
				Label:      "Gamma",
				MenuOpen:   openC,
				MenuLabel:  "Gamma menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
		})
		h.Frame()
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("deleting Beta while Gamma gained a menu dropped focus")
		}
		h.Key(0, ui.KeySpace)
		if sel.Peek() != "c" {
			t.Fatalf("activating rebuilt Gamma selected %q, want c", sel.Peek())
		}
	})

	t.Run("disable-focused-radio-while-target-gains-menu", func(t *testing.T) {
		sel := ui.NewSignal("a")
		openB := ui.NewSignal(false)
		openC := ui.NewSignal(false)
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{
				ID:         "b",
				Label:      "Beta",
				MenuOpen:   openB,
				MenuLabel:  "Beta menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
			{ID: "c", Label: "Gamma"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(460, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{
				ID:         "b",
				Label:      "Beta",
				Disabled:   true,
				MenuOpen:   openB,
				MenuLabel:  "Beta menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
			{
				ID:         "c",
				Label:      "Gamma",
				MenuOpen:   openC,
				MenuLabel:  "Gamma menu",
				RenderMenu: testSegMenuRenderer(nil),
			},
		})
		h.Frame()
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatal("disabling Beta radio while Gamma gained a menu dropped focus")
		}
		h.Key(0, ui.KeySpace)
		if sel.Peek() != "c" {
			t.Fatalf("activating rebuilt Gamma selected %q, want c", sel.Peek())
		}
	})
}

func TestSegmentedHostWatchBlurNotOverridden(t *testing.T) {
	t.Run("radio-focused", func(t *testing.T) {
		sel := ui.NewSignal("a")
		change := ui.NewSignal(false)
		var ctx *ui.Context
		sawRootFocusBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				segmented.Segmented(sel, func() []segmented.SegmentOption {
					return []segmented.SegmentOption{
						{ID: "a", Label: "Alpha", Disabled: change.Get()},
						{ID: "b", Label: "Beta", Disabled: !change.Get()},
					}
				}, segmented.Options{Label: prop.Str("Mode")})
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
		}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))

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

	t.Run("open-menu-disabled", func(t *testing.T) {
		sel := ui.NewSignal("a")
		openA := ui.NewSignal(false)
		change := ui.NewSignal(false)
		var ctx *ui.Context
		sawOverlayFocusBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				segmented.Segmented(sel, func() []segmented.SegmentOption {
					return []segmented.SegmentOption{
						{
							ID:         "a",
							Label:      "Alpha",
							Disabled:   change.Get(),
							MenuOpen:   openA,
							MenuLabel:  "Alpha menu",
							RenderMenu: testSegMenuRenderer(nil),
						},
						{ID: "b", Label: "Beta", Disabled: !change.Get()},
					}
				}, segmented.Options{Label: prop.Str("Mode")})
				m1 := ui.NewMemo(func() bool { return change.Get() })
				m2 := ui.NewMemo(func() bool { return m1.Get() })
				m3 := ui.NewMemo(func() bool { return m2.Get() })
				ui.Watch(m3.Get, func(on, _ bool) {
					if on {
						sawOverlayFocusBeforeBlur = ctx.FocusInOverlay()
						ctx.Blur()
					}
				})
			})
		}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

		h.MustClick("Alpha menu")
		if !openA.Peek() {
			t.Fatal("expected Alpha menu open")
		}
		change.Set(true)
		h.Frame()
		h.Frame()

		if !sawOverlayFocusBeforeBlur {
			t.Fatal("expected overlay focus before host Watch Blur")
		}
		if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() || h.Focused("Beta") {
			t.Fatalf("host Watch Blur with open menu was overridden: root=%v overlay=%v beta=%v", ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay(), h.Focused("Beta"))
		}
	})
}

func TestSegmentedSimultaneousReorderAndEnablePriority(t *testing.T) {
	t.Run("disable-with-reorder-uses-old-order-right-neighbor", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		opts.Set([]segmented.SegmentOption{
			{ID: "c", Label: "Gamma"},
			{ID: "b", Label: "Beta", Disabled: true},
			{ID: "a", Label: "Alpha"},
		})
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatalf("expected old right neighbor Gamma to take focus (alpha=%v)", h.Focused("Alpha"))
		}
	})

	t.Run("simultaneous-disable-prefers-enabling-right-neighbor", func(t *testing.T) {
		sel := ui.NewSignal("a")
		change := ui.NewSignal(false)

		h := testkit.New(t, func() {
			segmented.Segmented(sel, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta", Disabled: change.Get()},
					{ID: "c", Label: "Gamma", Disabled: !change.Get()},
				}
			}, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Beta")
		change.Set(true)
		h.Frame()
		h.Frame()

		if !h.Focused("Gamma") {
			t.Fatalf("expected higher-priority enabling neighbor Gamma to take focus (alpha=%v)", h.Focused("Alpha"))
		}
	})
}

func TestSegmentedWindowInactiveOrHiddenSkipsDisableHandoff(t *testing.T) {
	for _, target := range []string{"Beta", "Beta menu"} {
		for _, tc := range []struct {
			name string
			hide func(h *testkit.Harness)
		}{
			{"window-hidden", func(h *testkit.Harness) { h.SetWindowHidden(true) }},
			{"window-inactive", func(h *testkit.Harness) { h.SetWindowActive(false) }},
		} {
			t.Run(target+"/"+tc.name, func(t *testing.T) {
				sel := ui.NewSignal("a")
				openB := ui.NewSignal(false)
				disableBeta := ui.NewSignal(false)

				h := testkit.New(t, func() {
					segmented.Segmented(sel, func() []segmented.SegmentOption {
						return []segmented.SegmentOption{
							{ID: "a", Label: "Alpha"},
							{
								ID:         "b",
								Label:      "Beta",
								Disabled:   disableBeta.Get(),
								MenuOpen:   openB,
								MenuLabel:  "Beta menu",
								RenderMenu: testSegMenuRenderer(nil),
							},
							{ID: "c", Label: "Gamma"},
						}
					}, segmented.Options{Label: prop.Str("Mode")})
				}, testkit.WithSize(460, 160), testkit.WithReduceMotion(true))

				h.MustFocus(target)
				tc.hide(h)
				disableBeta.Set(true)
				h.Frame()
				h.Frame()

				if h.Focused("Gamma") || h.Focused("Alpha") {
					t.Fatalf("%s/%s unexpectedly handed off focus: gamma=%v alpha=%v", target, tc.name, h.Focused("Gamma"), h.Focused("Alpha"))
				}
			})
		}
	}
}

func TestSegmentedHeldEscapeAcrossTwoGroups(t *testing.T) {
	for _, inDialog := range []bool{false, true} {
		name := "window"
		if inDialog {
			name = "dialog"
		}
		t.Run(name, func(t *testing.T) {
			dlgOpen := ui.NewSignal(true)
			sel1 := ui.NewSignal("a")
			sel2 := ui.NewSignal("c")
			openB := ui.NewSignal(false)
			openD := ui.NewSignal(false)

			buildGroups := func() {
				ui.Column().Style(s.Gap(12), s.Padding(12)).Children(func() {
					segmented.Segmented(sel1, []segmented.SegmentOption{
						{ID: "a", Label: "Alpha"},
						{
							ID:         "b",
							Label:      "Beta",
							MenuOpen:   openB,
							MenuLabel:  "Beta menu",
							RenderMenu: testSegMenuRenderer(nil),
						},
					}, segmented.Options{Label: prop.Str("First")})
					segmented.Segmented(sel2, []segmented.SegmentOption{
						{ID: "c", Label: "Gamma"},
						{
							ID:         "d",
							Label:      "Delta",
							MenuOpen:   openD,
							MenuLabel:  "Delta menu",
							RenderMenu: testSegMenuRenderer(nil),
						},
					}, segmented.Options{Label: prop.Str("Second")})
				})
			}

			h := testkit.New(t, func() {
				if inDialog {
					surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Dialog")}, buildGroups, nil, nil)
				} else {
					buildGroups()
				}
			}, testkit.WithSize(540, 420), testkit.WithReduceMotion(true))

			h.MustClick("Beta menu")
			if !openB.Peek() {
				t.Fatal("expected first menu open")
			}

			h.KeyPress(0, ui.KeyEscape)
			if openB.Peek() || (inDialog && !dlgOpen.Peek()) {
				t.Fatalf("first Escape wrong: openB=%v dlg=%v", openB.Peek(), dlgOpen.Peek())
			}

			// Keep Escape held and click to open the second group's menu.
			h.MustClick("Delta menu")
			if !openD.Peek() {
				t.Fatal("expected second menu to open while Escape held")
			}

			h.KeyRepeat(0, ui.KeyEscape)
			if !openD.Peek() || (inDialog && !dlgOpen.Peek()) {
				t.Fatalf("repeat Escape closed second group menu or Dialog: openD=%v dlg=%v", openD.Peek(), dlgOpen.Peek())
			}

			h.KeyRelease(0, ui.KeyEscape)
			h.Key(0, ui.KeyEscape)
			if openD.Peek() || (inDialog && !dlgOpen.Peek()) {
				t.Fatalf("fresh Escape after release did not close only second menu: openD=%v dlg=%v", openD.Peek(), dlgOpen.Peek())
			}

			if inDialog {
				h.Key(0, ui.KeyEscape)
				if dlgOpen.Peek() {
					t.Fatal("second fresh Escape did not close Dialog")
				}
			}
		})
	}
}

func TestSegmentedMenuIDRotationAndStaleClosureCleanup(t *testing.T) {
	t.Run("rotate-100-menu-ids-cleans-up-and-collects-retired-state", func(t *testing.T) {
		sel := ui.NewSignal("a")
		opts := newOptionSignal([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
		})

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Rotate")})
		}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))

		type sentinel struct{ data [64]byte }
		weakOpens := make([]weak.Pointer[ui.Signal[bool]], 0, 100)
		weakCaps := make([]weak.Pointer[sentinel], 0, 100)

		for i := range 100 {
			open := ui.NewSignal(false)
			capObj := &sentinel{}
			weakOpens = append(weakOpens, weak.Make(open))
			weakCaps = append(weakCaps, weak.Make(capObj))
			opts.Set([]segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{
					ID:        fmt.Sprintf("m-%d", i),
					Label:     "Dynamic",
					MenuOpen:  open,
					MenuLabel: "Dynamic menu",
					RenderMenu: func(parts *ui.MenuParts) {
						_ = capObj.data[0]
						parts.Popup(func(ui.Element) {})
					},
				},
			})
			h.Frame()
		}
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
		})
		h.Frame()

		for range 12 {
			runtime.GC()
		}
		for i, wp := range weakOpens {
			if wp.Value() != nil {
				t.Fatalf("retired menu signal m-%d was retained after rotation", i)
			}
		}
		for i, wp := range weakCaps {
			if wp.Value() != nil {
				t.Fatalf("retired RenderMenu closure m-%d was retained after rotation", i)
			}
		}
	})

	t.Run("equivalent-option-update-drops-stale-render-menu-closure", func(t *testing.T) {
		sel := ui.NewSignal("a")
		open := ui.NewSignal(false)

		type sentinel struct{ data [64]byte }
		makeOpts := func(capture *sentinel) []segmented.SegmentOption {
			return []segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{
					ID:        "b",
					Label:     "Beta",
					MenuOpen:  open,
					MenuLabel: "Beta menu",
					RenderMenu: func(parts *ui.MenuParts) {
						_ = capture.data[0]
						parts.Popup(func(ui.Element) {})
					},
				},
			}
		}

		first := &sentinel{}
		weakOld := weak.Make(first)
		opts := newOptionSignal(makeOpts(first))
		first = nil

		h := testkit.New(t, func() {
			segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))

		opts.Set(makeOpts(&sentinel{}))
		h.Frame()

		for range 12 {
			runtime.GC()
			if weakOld.Value() == nil {
				break
			}
		}
		if weakOld.Value() != nil {
			t.Fatal("stale RenderMenu closure capture was retained after equivalent option update")
		}
	})
}

func TestSegmentedHostWatchBlurOnSourceKeySwapAndMenuClose(t *testing.T) {
	t.Run("plain-focused-disable-and-gain-menu-with-blur", func(t *testing.T) {
		sel := ui.NewSignal("a")
		change := ui.NewSignal(false)
		openA := ui.NewSignal(false)
		var ctx *ui.Context
		sawRootBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				segmented.Segmented(sel, func() []segmented.SegmentOption {
					optA := segmented.SegmentOption{ID: "a", Label: "Alpha", Disabled: change.Get()}
					if change.Get() {
						optA.MenuOpen = openA
						optA.MenuLabel = "Alpha menu"
						optA.RenderMenu = testSegMenuRenderer(nil)
					}
					return []segmented.SegmentOption{
						optA,
						{ID: "b", Label: "Beta", Disabled: !change.Get()},
					}
				}, segmented.Options{Label: prop.Str("Mode")})
				m1 := ui.NewMemo(func() bool { return change.Get() })
				m2 := ui.NewMemo(func() bool { return m1.Get() })
				m3 := ui.NewMemo(func() bool { return m2.Get() })
				ui.Watch(m3.Get, func(on, _ bool) {
					if on {
						sawRootBeforeBlur = ui.Untrack(ctx.Root().FocusWithin)
						ctx.Blur()
					}
				})
			})
		}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		change.Set(true)
		h.Frame()
		h.Frame()

		if !sawRootBeforeBlur {
			t.Fatal("expected root focus before host Watch Blur")
		}
		if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() || h.Focused("Beta") || h.Focused("Alpha") {
			t.Fatalf("host Watch Blur on source key swap was overridden: root=%v overlay=%v beta=%v alpha=%v",
				ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay(), h.Focused("Beta"), h.Focused("Alpha"))
		}
	})

	t.Run("plain-focused-enabled-and-gain-menu-with-blur", func(t *testing.T) {
		sel := ui.NewSignal("a")
		change := ui.NewSignal(false)
		openA := ui.NewSignal(false)
		var ctx *ui.Context
		sawRootBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				segmented.Segmented(sel, func() []segmented.SegmentOption {
					optA := segmented.SegmentOption{ID: "a", Label: "Alpha"}
					if change.Get() {
						optA.MenuOpen = openA
						optA.MenuLabel = "Alpha menu"
						optA.RenderMenu = testSegMenuRenderer(nil)
					}
					return []segmented.SegmentOption{
						optA,
						{ID: "b", Label: "Beta"},
					}
				}, segmented.Options{Label: prop.Str("Mode")})
				m1 := ui.NewMemo(func() bool { return change.Get() })
				m2 := ui.NewMemo(func() bool { return m1.Get() })
				m3 := ui.NewMemo(func() bool { return m2.Get() })
				ui.Watch(m3.Get, func(on, _ bool) {
					if on {
						sawRootBeforeBlur = ui.Untrack(ctx.Root().FocusWithin)
						ctx.Blur()
					}
				})
			})
		}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		change.Set(true)
		h.Frame()
		h.Frame()

		if !sawRootBeforeBlur {
			t.Fatal("expected root focus before host Watch Blur")
		}
		if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() || h.Focused("Alpha") {
			t.Fatalf("host Watch Blur on enabled source key swap was overridden: root=%v overlay=%v alpha=%v",
				ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay(), h.Focused("Alpha"))
		}
	})

	for _, keepEnabled := range []bool{false, true} {
		name := "open-menu-swap-signal-disable-with-blur"
		if keepEnabled {
			name = "open-menu-swap-signal-enabled-with-blur"
		}
		t.Run(name, func(t *testing.T) {
			sel := ui.NewSignal("a")
			change := ui.NewSignal(false)
			open1 := ui.NewSignal(false)
			open2 := ui.NewSignal(false)
			var ctx *ui.Context
			sawOverlayBeforeBlur := false

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Children(func() {
					segmented.Segmented(sel, func() []segmented.SegmentOption {
						mo := open1
						if change.Get() {
							mo = open2
						}
						return []segmented.SegmentOption{
							{
								ID:         "a",
								Label:      "Alpha",
								Disabled:   !keepEnabled && change.Get(),
								MenuOpen:   mo,
								MenuLabel:  "Alpha menu",
								RenderMenu: testSegMenuRenderer(nil),
							},
							{ID: "b", Label: "Beta", Disabled: !keepEnabled && !change.Get()},
						}
					}, segmented.Options{Label: prop.Str("Mode")})
					m1 := ui.NewMemo(func() bool { return change.Get() })
					m2 := ui.NewMemo(func() bool { return m1.Get() })
					m3 := ui.NewMemo(func() bool { return m2.Get() })
					ui.Watch(m3.Get, func(on, _ bool) {
						if on {
							sawOverlayBeforeBlur = ctx.FocusInOverlay()
							ctx.Blur()
						}
					})
				})
			}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

			h.MustClick("Alpha menu")
			if !open1.Peek() {
				t.Fatal("expected Alpha menu open")
			}
			change.Set(true)
			h.Frame()
			h.Frame()

			if !sawOverlayBeforeBlur {
				t.Fatal("expected overlay focus before host Watch Blur")
			}
			if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() || h.Focused("Beta") || h.Focused("Alpha menu") || h.Focused("Alpha") {
				t.Fatalf("host Watch Blur on open-menu signal swap was overridden: root=%v overlay=%v beta=%v trig=%v alpha=%v",
					ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay(), h.Focused("Beta"), h.Focused("Alpha menu"), h.Focused("Alpha"))
			}
		})
	}

	t.Run("watch-open-signal-close-blur-not-overridden", func(t *testing.T) {
		sel := ui.NewSignal("a")
		openA := ui.NewSignal(false)
		change := ui.NewSignal(false)
		var ctx *ui.Context
		sawOverlayBeforeBlur := false

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Children(func() {
				segmented.Segmented(sel, func() []segmented.SegmentOption {
					return []segmented.SegmentOption{
						{
							ID:         "a",
							Label:      "Alpha",
							Disabled:   change.Get(),
							MenuOpen:   openA,
							MenuLabel:  "Alpha menu",
							RenderMenu: testSegMenuRenderer(nil),
						},
						{ID: "b", Label: "Beta", Disabled: !change.Get()},
					}
				}, segmented.Options{Label: prop.Str("Mode")})
				ui.Watch(openA.Get, func(cur, prev bool) {
					if prev && !cur {
						sawOverlayBeforeBlur = ctx.FocusInOverlay()
						ctx.Blur()
					}
				})
			})
		}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

		h.MustClick("Alpha menu")
		if !openA.Peek() {
			t.Fatal("expected Alpha menu open")
		}
		change.Set(true)
		h.Frame()
		h.Frame()

		if !sawOverlayBeforeBlur {
			t.Fatal("expected overlay focus before host Watch(openA) Blur")
		}
		if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() || h.Focused("Beta") {
			t.Fatalf("host Watch(openA) Blur was overridden: root=%v overlay=%v beta=%v",
				ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay(), h.Focused("Beta"))
		}
	})

	t.Run("normal-open-menu-disable-and-enable-still-hands-off", func(t *testing.T) {
		sel := ui.NewSignal("a")
		openA := ui.NewSignal(false)
		change := ui.NewSignal(false)

		h := testkit.New(t, func() {
			segmented.Segmented(sel, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{
						ID:         "a",
						Label:      "Alpha",
						Disabled:   change.Get(),
						MenuOpen:   openA,
						MenuLabel:  "Alpha menu",
						RenderMenu: testSegMenuRenderer(nil),
					},
					{ID: "b", Label: "Beta", Disabled: !change.Get()},
				}
			}, segmented.Options{Label: prop.Str("Mode")})
		}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

		h.MustClick("Alpha menu")
		if !openA.Peek() {
			t.Fatal("expected Alpha menu open")
		}
		change.Set(true)
		h.Frame()
		h.Frame()

		if openA.Peek() || !h.Focused("Beta") {
			t.Fatalf("expected menu closed and focus on Beta: openA=%v beta=%v", openA.Peek(), h.Focused("Beta"))
		}
	})
}

func TestSegmentedSourceAndTargetTransitionMatrix48(t *testing.T) {
	sourceKinds := []string{
		"open-menu-disable-keep-menu",
		"open-menu-delete",
		"open-menu-disable-swap-signal",
		"open-menu-disable-remove-menu",
		"trigger-disable-swap-signal",
		"plain-disable-add-menu",
	}

	for _, srcKind := range sourceKinds {
		for _, targetLeft := range []bool{false, true} {
			for _, targetInitDisabled := range []bool{false, true} {
				for _, targetGainsMenu := range []bool{false, true} {
					pos := "right"
					if targetLeft {
						pos = "left"
					}
					initState := "en"
					if targetInitDisabled {
						initState = "dis"
					}
					menuChange := "plain"
					if targetGainsMenu {
						menuChange = "gainmenu"
					}
					name := fmt.Sprintf("%s/%s/%s/%s", srcKind, pos, initState, menuChange)
					t.Run(name, func(t *testing.T) {
						sel := ui.NewSignal("a")
						openA1 := ui.NewSignal(false)
						openA2 := ui.NewSignal(false)
						openB := ui.NewSignal(false)

						initA := segmented.SegmentOption{ID: "a", Label: "Alpha"}
						if srcKind != "plain-disable-add-menu" {
							initA.MenuOpen = openA1
							initA.MenuLabel = "Alpha menu"
							initA.RenderMenu = testSegMenuRenderer(nil)
						}
						initB := segmented.SegmentOption{
							ID:       "b",
							Label:    "Beta",
							Disabled: targetInitDisabled,
						}
						buildOrder := func(a, b segmented.SegmentOption, keepA bool) []segmented.SegmentOption {
							if !keepA {
								return []segmented.SegmentOption{b}
							}
							if targetLeft {
								return []segmented.SegmentOption{b, a}
							}
							return []segmented.SegmentOption{a, b}
						}

						opts := newOptionSignal(buildOrder(initA, initB, true))
						h := testkit.New(t, func() {
							segmented.Segmented(sel, opts, segmented.Options{Label: prop.Str("Matrix")})
						}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))

						switch srcKind {
						case "plain-disable-add-menu":
							h.MustFocus("Alpha")
						case "trigger-disable-swap-signal":
							h.MustFocus("Alpha menu")
						default:
							h.MustClick("Alpha menu")
							if !openA1.Peek() {
								t.Fatal("expected Alpha menu open")
							}
						}

						nextB := segmented.SegmentOption{ID: "b", Label: "Beta", Disabled: false}
						if targetGainsMenu {
							nextB.MenuOpen = openB
							nextB.MenuLabel = "Beta menu"
							nextB.RenderMenu = testSegMenuRenderer(nil)
						}

						keepA := srcKind != "open-menu-delete"
						nextA := segmented.SegmentOption{ID: "a", Label: "Alpha", Disabled: true}
						switch srcKind {
						case "open-menu-disable-keep-menu":
							nextA.MenuOpen = openA1
							nextA.MenuLabel = "Alpha menu"
							nextA.RenderMenu = testSegMenuRenderer(nil)
						case "open-menu-disable-swap-signal", "trigger-disable-swap-signal", "plain-disable-add-menu":
							nextA.MenuOpen = openA2
							nextA.MenuLabel = "Alpha menu"
							nextA.RenderMenu = testSegMenuRenderer(nil)
						case "open-menu-disable-remove-menu":
							// Menu removed on disabled Alpha.
						}

						opts.Set(buildOrder(nextA, nextB, keepA))
						h.Frame()
						h.Frame()

						if !h.Focused("Beta") {
							t.Fatalf("expected Beta focused after transition (sel=%q)", sel.Peek())
						}
						h.Key(0, ui.KeySpace)
						if sel.Peek() != "b" {
							t.Fatalf("Space on handed-off Beta selected %q, want b", sel.Peek())
						}
					})
				}
			}
		}
	}
}
