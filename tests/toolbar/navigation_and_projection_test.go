package toolbar_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarOverflowGroupKeyDoesNotMaskMergedItems(t *testing.T) {
	merged := ui.NewSignal(false)
	var calls []string

	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			if merged.Get() {
				return []toolbar.Group{{
					ID:    "g",
					Label: "Merged",
					Items: []toolbar.Item{
						{ID: "a", Label: "Alpha command", ShowLabel: true},
						{ID: "x", Label: "Xray command", ShowLabel: true},
						{ID: "y", Label: "Yankee command", ShowLabel: true},
					},
				}}
			}
			return []toolbar.Group{
				{
					ID:    "g",
					Label: "First",
					Items: []toolbar.Item{
						{ID: "a", Label: "Alpha command", ShowLabel: true},
					},
				},
				{
					ID:    "item:x",
					Label: "Second",
					Items: []toolbar.Item{
						{ID: "y", Label: "Yankee command", ShowLabel: true},
					},
				},
			}
		}, toolbar.Options{
			Width:     36,
			MoreLabel: prop.Str("More"),
			OnAction:  func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	mustClick(t, tt, "More")
	mustAccess(t, tt, ui.RoleMenuItem, "Alpha command")
	mustAccess(t, tt, ui.RoleMenuItem, "Yankee command")

	merged.Set(true)
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenuItem, "Xray command")
	mustAccess(t, tt, ui.RoleMenuItem, "Yankee command")

	// Reverse split back into two groups must also unmount the removed command.
	merged.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Xray command"); ok {
		t.Fatal("removed command remained mounted after reverse group split")
	}
	mustAccess(t, tt, ui.RoleGroup, "Second")
	mustClick(t, tt, "Yankee command")
	if !slices.Equal(calls, []string{"y"}) {
		t.Fatalf("calls = %v, want [y]", calls)
	}
}

func TestToolbarNonASCIIDigitBadgeDescription(t *testing.T) {
	items := []toolbar.Item{
		{
			ID:        "fw",
			Label:     "队列１２",
			ShowLabel: true,
			Badge:     &badge.Item{Text: "２", Label: "队列１２"},
		},
		{
			ID:        "fw-dedup",
			Label:     "队列２项",
			ShowLabel: true,
			Badge:     &badge.Item{Text: "２", Label: "队列２项"},
		},
		{
			ID:        "ar",
			Label:     "صف ١٢",
			ShowLabel: true,
			Badge:     &badge.Item{Text: "٢", Label: "صف ١٢"},
		},
	}

	for _, width := range []float32{480, 36} {
		t.Run(fmt.Sprintf("w=%g", width), func(t *testing.T) {
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, []toolbar.Group{{ID: "g", Items: items}}, toolbar.Options{
					Width:     width,
					MoreLabel: prop.Str("More"),
				})
			}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))
			tt := h.Tester
			role := ui.RoleButton
			if width == 36 {
				mustClick(t, tt, "More")
				role = ui.RoleMenuItem
			}
			fw := mustAccess(t, tt, role, "队列１２")
			if fw.Description != "队列１２: ２" {
				t.Fatalf("fullwidth description = %q, want %q", fw.Description, "队列１２: ２")
			}
			dedup := mustAccess(t, tt, role, "队列２项")
			if dedup.Description != "队列２项" {
				t.Fatalf("fullwidth dedup description = %q, want %q", dedup.Description, "队列２项")
			}
			ar := mustAccess(t, tt, role, "صف ١٢")
			if ar.Description != "صف ١٢: ٢" {
				t.Fatalf("arabic description = %q, want %q", ar.Description, "صف ١٢: ٢")
			}
		})
	}
}

func TestToolbarPureIconBadgeRemainsTrailing(t *testing.T) {
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{
			ID: "g",
			Items: []toolbar.Item{
				{ID: "icon-only", Label: "Icon badge", Icon: icons.Play(), Badge: &badge.Item{Icon: icons.Bell()}},
				{ID: "dot-over-icon", Label: "Dot over icon", Icon: icons.Play(), Badge: &badge.Item{Dot: true, Icon: icons.Bell()}},
				{ID: "presence", Label: "Presence", Icon: icons.Play(), Badge: &badge.Item{Presence: badge.PresenceOnline}},
			},
		}}, toolbar.Options{Width: 360})
	}, testkit.WithSize(400, 120), testkit.WithReduceMotion(true))
	tt := h.Tester

	iconBadge := mustAccess(t, tt, ui.RoleButton, "Icon badge")
	dotOverIcon := mustAccess(t, tt, ui.RoleButton, "Dot over icon")
	presence := mustAccess(t, tt, ui.RoleButton, "Presence")

	if iconBadge.Bounds.W <= iconBadge.Bounds.H {
		t.Fatalf("pure-icon trailing badge collapsed into square button: %+v", iconBadge.Bounds)
	}
	if dotOverIcon.Bounds.W != dotOverIcon.Bounds.H {
		t.Fatalf("dot-over-icon badge lost square corner placement: %+v", dotOverIcon.Bounds)
	}
	if presence.Bounds.W != presence.Bounds.H {
		t.Fatalf("presence-only badge lost square corner placement: %+v", presence.Bounds)
	}
}

func TestToolbarArrowNavigationSkipsBusyInlineItems(t *testing.T) {
	t.Run("middle-busy", func(t *testing.T) {
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{
				ID: "g",
				Items: []toolbar.Item{
					{ID: "a", Label: "First", ShowLabel: true},
					{ID: "b", Label: "Second", ShowLabel: true, Busy: true},
					{ID: "c", Label: "Third", ShowLabel: true},
				},
			}}, toolbar.Options{Width: 400})
		}, testkit.WithSize(440, 120), testkit.WithReduceMotion(true))
		tt := h.Tester

		tt.Key(0, ui.KeyTab)
		if !tt.Focused("First") {
			t.Fatal("Tab did not focus First")
		}
		tt.Key(0, ui.KeyRight)
		if !tt.Focused("Third") {
			t.Fatalf("Right across Busy item did not focus Third (First=%v Second=%v Third=%v)",
				tt.Focused("First"), tt.Focused("Second"), tt.Focused("Third"))
		}
		tt.Key(0, ui.KeyLeft)
		if !tt.Focused("First") {
			t.Fatal("Left across Busy item did not focus First")
		}
	})

	t.Run("endpoint-busy-home-end", func(t *testing.T) {
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{
				ID: "g",
				Items: []toolbar.Item{
					{ID: "a", Label: "BusyStart", ShowLabel: true, Busy: true},
					{ID: "b", Label: "ReadyMid", ShowLabel: true},
					{ID: "c", Label: "ReadyTwo", ShowLabel: true},
					{ID: "d", Label: "BusyEnd", ShowLabel: true, Busy: true},
				},
			}}, toolbar.Options{Width: 480})
		}, testkit.WithSize(520, 120), testkit.WithReduceMotion(true))
		tt := h.Tester

		tt.Key(0, ui.KeyTab)
		if !tt.Focused("ReadyMid") {
			t.Fatal("Tab did not land on ReadyMid")
		}
		tt.Key(0, ui.KeyEnd)
		if !tt.Focused("ReadyTwo") {
			t.Fatal("End did not skip trailing Busy item")
		}
		tt.Key(0, ui.KeyHome)
		if !tt.Focused("ReadyMid") {
			t.Fatal("Home did not skip leading Busy item")
		}
	})

	t.Run("rtl-skips-busy", func(t *testing.T) {
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{
				ID: "g",
				Items: []toolbar.Item{
					{ID: "a", Label: "First", ShowLabel: true},
					{ID: "b", Label: "Second", ShowLabel: true, Busy: true},
					{ID: "c", Label: "Third", ShowLabel: true},
				},
			}}, toolbar.Options{Width: 400})
		}, testkit.WithSize(440, 120), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()

		tt.Key(0, ui.KeyTab)
		if !tt.Focused("First") {
			t.Fatal("RTL Tab did not focus First")
		}
		tt.Key(0, ui.KeyLeft)
		if !tt.Focused("Third") {
			t.Fatal("RTL Left did not advance past Busy item to Third")
		}
		tt.Key(0, ui.KeyRight)
		if !tt.Focused("First") {
			t.Fatal("RTL Right did not return past Busy item to First")
		}
	})
}

func TestToolbarReplacedCheckedBindingCancelsInFlightPress(t *testing.T) {
	for _, placement := range []struct {
		name  string
		width float32
	}{
		{"inline", 260},
		{"overflow", 36},
	} {
		for _, isSwitch := range []bool{false, true} {
			for _, withFrame := range []bool{false, true} {
				name := fmt.Sprintf("%s/switch=%t/frame=%t", placement.name, isSwitch, withFrame)
				t.Run(name, func(t *testing.T) {
					sigA := ui.NewSignal(false)
					sigB := ui.NewSignal(false)
					currentSig := ui.NewSignal(sigA)
					var calls []string

					h := testkit.New(t, func() {
						toolbar.Toolbar(nil, func() []toolbar.Group {
							return []toolbar.Group{{
								ID: "g",
								Items: []toolbar.Item{{
									ID:        "sync",
									Label:     "Sync",
									ShowLabel: true,
									Checked:   currentSig.Get(),
									Switch:    isSwitch,
									OnClick:   func() { calls = append(calls, "click") },
								}},
							}}
						}, toolbar.Options{
							Width:     placement.width,
							MoreLabel: prop.Str("More"),
							OnAction:  func(id string) { calls = append(calls, id) },
						})
					}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
					tt := h.Tester

					role := ui.RoleToggleButton
					if isSwitch {
						role = ui.RoleSwitch
					}
					if placement.width == 36 {
						mustClick(t, tt, "More")
						role = ui.RoleMenuItemCheckBox
					}

					pt := mustAccess(t, tt, role, "Sync").Bounds.Center()
					tt.Press(pt, 0)
					currentSig.Set(sigB)
					if withFrame {
						tt.Frame()
					}
					tt.Release(pt)

					if sigA.Peek() || sigB.Peek() || len(calls) > 0 {
						t.Fatalf("replaced binding activated: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
					}
				})
			}
		}
	}
}

func TestToolbarUnrelatedUpdatePreservesNestedSubmenuPressAndClick(t *testing.T) {
	for _, withFrame := range []bool{true, false} {
		t.Run(fmt.Sprintf("frame=%t", withFrame), func(t *testing.T) {
			rev := ui.NewSignal(0)
			var calls []string

			children := []menu.MenuGroup{{
				ID: "sub",
				Items: []menu.Entry{
					{
						ID:    "a",
						Label: "Branch A",
						Children: []menu.MenuGroup{{
							Items: []menu.Entry{{Label: "Foo"}},
						}},
					},
					{
						ID:    "b",
						Label: "Branch B",
						Children: []menu.MenuGroup{{
							Items: []menu.Entry{{Label: "Bar"}},
						}},
					},
				},
			}}

			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, func() []toolbar.Group {
					n := rev.Get()
					return []toolbar.Group{{
						ID: "g",
						Items: []toolbar.Item{
							{ID: "ping", Label: "Ping", ShowLabel: true, Badge: &badge.Item{Count: n + 1}},
							{ID: "tools", Label: "Tools", ShowLabel: true, Children: children},
						},
					}}
				}, toolbar.Options{
					Width:    360,
					OnAction: func(id string) { calls = append(calls, id) },
				})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
			tt := h.Tester

			mustClick(t, tt, "Tools")
			// Expand Branch A first so a history-dependent counter would assign a different ID to Branch B.
			tt.MoveTo(mustAccess(t, tt, ui.RoleMenuItem, "Branch A").Bounds.Center())
			tt.Key(0, ui.KeyRight)
			mustAccess(t, tt, ui.RoleMenuItem, "Foo")
			tt.Key(0, ui.KeyLeft)

			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyRight)
			barPt := mustAccess(t, tt, ui.RoleMenuItem, "Bar").Bounds.Center()
			tt.Press(barPt, 0)
			rev.Set(1)
			if withFrame {
				tt.Frame()
			}
			tt.Release(barPt)

			if len(calls) != 1 || calls[0] != "" {
				t.Fatalf("nested submenu click lost after unrelated toolbar update: calls=%q", calls)
			}
		})
	}
}

func TestToolbarSharedStateUnmountDoesNotDismissSupersedingMount(t *testing.T) {
	st := toolbar.NewState()
	showB := ui.NewSignal(false)
	showA := ui.NewSignal(true)
	groups := []toolbar.Group{{
		ID: "g",
		Items: []toolbar.Item{
			{ID: "a", Label: "Alpha command", ShowLabel: true},
			{ID: "b", Label: "Beta command", ShowLabel: true},
		},
	}}

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Show(showB.Get, func() {
				toolbar.Toolbar(st, groups, toolbar.Options{Width: 36, MoreLabel: prop.Str("More B")})
			})
			ui.Show(showA.Get, func() {
				toolbar.Toolbar(st, groups, toolbar.Options{Width: 36, MoreLabel: prop.Str("More A")})
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	tt := h.Tester

	showB.Set(true)
	tt.Frame()
	st.SetMoreOpen(true)
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenu, "More B")

	// Unmounting the superseded mount A must not dismiss B's active menu.
	showA.Set(false)
	tt.Frame()
	if !st.IsMoreOpen() {
		t.Fatal("unmounting superseded Toolbar dismissed shared State")
	}
	mustAccess(t, tt, ui.RoleMenu, "More B")

	// Unmounting the active owner B still dismisses shared State cleanly.
	showB.Set(false)
	tt.Frame()
	if st.IsMoreOpen() {
		t.Fatal("unmounting last active Toolbar left shared State open")
	}
}

func TestToolbarMoreTriggerScopedOLEDThemeNoDoubleFocusRing(t *testing.T) {
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme

	capture := func(initial, switched *ui.Theme) []byte {
		cur := ui.NewSignal(initial)
		h := testkit.New(t, func() {
			ui.Themed(cur).Children(func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(20), s.Dynamic(func() s.Attr {
					return s.Background(theme.TokensFor(cur.Get()).Surface.Canvas)
				})).Children(func() {
					toolbar.Toolbar(nil, []toolbar.Group{{
						ID: "g",
						Items: []toolbar.Item{
							{ID: "a", Label: "Alpha command", ShowLabel: true},
							{ID: "b", Label: "Beta command", ShowLabel: true},
						},
					}}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")})
				})
			})
		}, testkit.WithSize(200, 120), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("More") {
			t.Fatal("Tab did not focus More")
		}
		if switched != nil {
			cur.Set(switched)
			h.SettleFrames(3)
		} else {
			h.SettleFrames(2)
		}
		return bytes.Clone(tt.Image().Pix)
	}

	wantBlack := capture(black, nil)
	gotSwitchedBlack := capture(dark, black)
	if !bytes.Equal(gotSwitchedBlack, wantBlack) {
		t.Fatal("More trigger focus ring after scoped Dark->OLED switch diverged from native OLED rendering (double focus ring)")
	}
	wantDark := capture(dark, nil)
	gotSwitchedDark := capture(black, dark)
	if !bytes.Equal(gotSwitchedDark, wantDark) {
		t.Fatal("More trigger focus ring after scoped OLED->Dark switch diverged from native Dark rendering")
	}
}

func TestToolbarOverflowStructuralEditRetainsPanelFocus(t *testing.T) {
	t.Run("only-disabled-remaining", func(t *testing.T) {
		includeRun := ui.NewSignal(true)
		var st toolbar.State
		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				toolbar.Toolbar(&st, func() []toolbar.Group {
					items := []toolbar.Item{}
					if includeRun.Get() {
						items = append(items, toolbar.Item{ID: "run", Label: "Run", ShowLabel: true})
					}
					items = append(items, toolbar.Item{ID: "locked", Label: "Locked", ShowLabel: true, Disabled: true})
					return []toolbar.Group{{ID: "g", Items: items}}
				}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")})
				ui.Button("Outside")
			})
		}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
		tt := h.Tester

		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		if !tt.Focused("Run") {
			t.Fatal("More did not focus Run")
		}
		includeRun.Set(false)
		tt.Frame()

		panel := mustAccess(t, tt, ui.RoleMenu, "More")
		if !panel.Focused {
			t.Fatalf("focus did not fall back to More panel when only disabled items remained: panel=%+v", panel)
		}
		tt.Key(0, ui.KeyTab)
		if st.IsMoreOpen() {
			t.Fatal("Tab did not close More when panel held fallback focus")
		}
		if tt.Focused("Outside") {
			t.Fatal("Tab leaked focus to Outside instead of closing More cleanly")
		}
	})

	t.Run("submenu-open-during-structural-edit", func(t *testing.T) {
		includeAlpha := ui.NewSignal(true)
		var st toolbar.State
		h := testkit.New(t, func() {
			toolbar.Toolbar(&st, func() []toolbar.Group {
				items := []toolbar.Item{}
				if includeAlpha.Get() {
					items = append(items, toolbar.Item{ID: "a", Label: "Alpha", ShowLabel: true})
				}
				items = append(items, toolbar.Item{
					ID:        "tools",
					Label:     "Tools",
					ShowLabel: true,
					Children: []menu.MenuGroup{{
						Items: []menu.Entry{{ID: "leaf", Label: "Leaf"}},
					}},
				})
				return []toolbar.Group{{ID: "g", Items: items}}
			}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
		}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
		tt := h.Tester

		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyRight)
		if !tt.Focused("Leaf") {
			t.Fatal("submenu did not focus Leaf")
		}

		includeAlpha.Set(false)
		tt.Frame()
		if !st.IsMoreOpen() {
			t.Fatal("More closed unexpectedly")
		}
		toolsRow := mustAccess(t, tt, ui.RoleMenuItem, "Tools")
		panel := mustAccess(t, tt, ui.RoleMenu, "More")
		if !toolsRow.Focused && !panel.Focused {
			t.Fatalf("focus dropped after structural edit closed folded submenu: tools=%v panel=%v", toolsRow.Focused, panel.Focused)
		}
	})
}

func TestToolbarSubmenuReopenReflectsInPlaceChildMutations(t *testing.T) {
	childGroups := []menu.MenuGroup{{
		ID:    "sub",
		Items: []menu.Entry{{ID: "leaf", Label: "Original"}},
	}}
	groups := []toolbar.Group{{
		ID: "g",
		Items: []toolbar.Item{{
			ID:        "tools",
			Label:     "Tools",
			ShowLabel: true,
			Children: []menu.MenuGroup{{
				ID: "root",
				Items: []menu.Entry{
					{ID: "mutate", Label: "Mutate", KeepOpen: true},
					{ID: "branch", Label: "Branch", Children: childGroups},
				},
			}},
		}},
	}}

	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, groups, toolbar.Options{
			Width: 260,
			OnAction: func(id string) {
				if id == "mutate" {
					childGroups[0].Items[0].Label = "Updated"
					childGroups[0].Items = append(childGroups[0].Items, menu.Entry{ID: "added", Label: "Added"})
				}
			},
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	mustClick(t, tt, "Tools")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Original")
	tt.Key(0, ui.KeyLeft)

	mustClick(t, tt, "Mutate")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Updated")
	mustAccess(t, tt, ui.RoleMenuItem, "Added")
}

func TestToolbarUnclonedBranchMutationsAndDynamicCycles(t *testing.T) {
	leafGroups := []menu.MenuGroup{{
		ID:    "leaf-g",
		Items: []menu.Entry{{ID: "leaf", Label: "Deep leaf"}},
	}}
	midGroups := []menu.MenuGroup{{
		ID:    "mid-g",
		Items: []menu.Entry{{ID: "inner", Label: "Inner branch", Children: leafGroups}},
	}}
	var calls []string
	var rootGroups []menu.MenuGroup
	rootGroups = []menu.MenuGroup{{
		ID: "root",
		Items: []menu.Entry{
			{ID: "mutate", Label: "Mutate", KeepOpen: true},
			{ID: "cycle", Label: "Introduce cycle", KeepOpen: true},
			{ID: "outer", Label: "Outer branch", Children: midGroups},
		},
	}}

	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{
			ID:    "g",
			Items: []toolbar.Item{{ID: "tools", Label: "Tools", ShowLabel: true, Children: rootGroups}},
		}}, toolbar.Options{
			Width: 260,
			OnAction: func(id string) {
				calls = append(calls, id)
				switch id {
				case "mutate":
					midGroups[0].Items[0].Label = "Renamed branch"
					midGroups[0].Items = append(midGroups[0].Items, menu.Entry{ID: "new-leaf", Label: "Sibling leaf"})
				case "cycle":
					midGroups[0].Items[0].Children = rootGroups
				}
			},
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	// Prime the branch-only midGroups level.
	mustClick(t, tt, "Tools")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Inner branch")
	tt.Key(0, ui.KeyLeft)

	// Mutating midGroups in place (rename + append leaf) must invalidate the uncloned cache.
	mustClick(t, tt, "Mutate")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Renamed branch")
	mustAccess(t, tt, ui.RoleMenuItem, "Sibling leaf")
	tt.Key(0, ui.KeyLeft)

	// Introducing a cycle back-edge into an existing branch must be caught without looping.
	mustClick(t, tt, "Introduce cycle")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Introduce cycle"); !ok {
		t.Fatal("root menu unexpectedly dismissed")
	}
	if !slices.Equal(calls, []string{"mutate", "cycle"}) {
		t.Fatalf("calls = %v, want [mutate cycle]", calls)
	}
}

func TestToolbarProgrammaticMoreOpenSurvivesBlockedTrigger(t *testing.T) {
	var st toolbar.State
	disabled := ui.NewSignal(false)
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Box().Disabled(disabled).Children(func() {
			toolbar.Toolbar(&st, []toolbar.Group{{
				ID: "g",
				Items: []toolbar.Item{
					{ID: "a", Label: "Alpha command", ShowLabel: true},
					{ID: "b", Label: "Beta command", ShowLabel: true},
				},
			}}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")})
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	tt := h.Tester

	morePt := mustAccess(t, tt, ui.RoleMenuButton, "More").Bounds.Center()
	// Queue programmatic reopen ahead of blockTrigger's posted reset so it runs
	// while trigBlock is still true inside the same frame drain.
	ctx.Post(func() {
		disabled.Set(false)
		st.SetMoreOpen(true)
	})
	disabled.Set(true)
	tt.Press(morePt, 0)
	tt.Frame()

	if !st.IsMoreOpen() {
		t.Fatal("programmatic SetMoreOpen(true) was cancelled by pending trigger block")
	}
	mustAccess(t, tt, ui.RoleMenu, "More")
}

func TestToolbarOverflowRowExposesAccessBusy(t *testing.T) {
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{
			ID: "g",
			Items: []toolbar.Item{
				{ID: "run", Label: "Run checks", ShowLabel: true, Busy: true},
			},
		}}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")})
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
	tt := h.Tester

	mustClick(t, tt, "More")
	row := mustAccess(t, tt, ui.RoleMenuItem, "Run checks")
	if !row.Disabled || !row.Busy {
		t.Fatalf("folded Busy row access = {Disabled:%v Busy:%v}, want both true", row.Disabled, row.Busy)
	}
}

func TestToolbarFoldedSubmenuChecksLiveParentAvailabilityOnDispatch(t *testing.T) {
	var st toolbar.State
	parentDisabled := ui.NewSignal(false)
	var calls []string

	h := testkit.New(t, func() {
		ui.Watch(st.IsMoreOpen, func(open, prev bool) {
			if prev && !open {
				parentDisabled.Set(true)
			}
		})
		toolbar.Toolbar(&st, func() []toolbar.Group {
			return []toolbar.Group{{
				ID: "g",
				Items: []toolbar.Item{{
					ID:        "tools",
					Label:     "Tools",
					ShowLabel: true,
					Disabled:  parentDisabled.Get(),
					Children: []menu.MenuGroup{{
						Items: []menu.Entry{{ID: "run", Label: "Run leaf"}},
					}},
				}},
			}}
		}, toolbar.Options{
			Width:     36,
			MoreLabel: prop.Str("More"),
			OnAction:  func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
	tt := h.Tester

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	mustClick(t, tt, "Run leaf")

	if len(calls) != 0 {
		t.Fatalf("disabled folded submenu parent still dispatched leaf action: calls=%v", calls)
	}
}

func BenchmarkToolbarSingleItemUpdate(b *testing.B) {
	const count = 64
	icon := icons.Play()
	for _, tc := range []struct {
		name   string
		width  float32
		chrome bool
		open   bool
	}{
		{"OpenOverflow64", 76, false, true},
		{"WideChrome64", 2600, true, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			tick := ui.NewSignal(0)
			h := testkit.New(b, func() {
				toolbar.Toolbar(nil, func() []toolbar.Group {
					n := tick.Get()
					items := make([]toolbar.Item, count)
					for i := range count {
						items[i] = toolbar.Item{
							ID:        fmt.Sprintf("cmd-%d", i),
							Label:     fmt.Sprintf("Command %d", i),
							Icon:      icon,
							ShowLabel: tc.open,
						}
					}
					items[0].Badge = &badge.Item{Count: n + 1}
					return []toolbar.Group{{ID: "g", Items: items}}
				}, toolbar.Options{
					Width:     tc.width,
					Chrome:    tc.chrome,
					MoreLabel: prop.Str("More"),
				})
			}, testkit.WithSize(float32(max(360, int(tc.width))), 320), testkit.WithReduceMotion(true))
			tt := h.Tester
			if tc.open {
				if err := tt.Click("More"); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				tick.Set(i)
				tt.Frame()
			}
		})
	}
}

func BenchmarkToolbarZeroBudgetUpdate(b *testing.B) {
	const count = 64
	tick := ui.NewSignal(0)
	h := testkit.New(b, func() {
		ui.Box().Style(s.Width(0)).Children(func() {
			toolbar.Toolbar(nil, func() []toolbar.Group {
				n := tick.Get()
				items := make([]toolbar.Item, count)
				for i := range count {
					items[i] = toolbar.Item{
						ID:        fmt.Sprintf("cmd-%d", i),
						Label:     fmt.Sprintf("Command label %d-%d", i, n),
						ShowLabel: true,
					}
				}
				return []toolbar.Group{{ID: "g", Items: items}}
			}, toolbar.Options{})
		})
	}, testkit.WithSize(0, 120), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		tick.Set(i)
		tt.Frame()
	}
}

func BenchmarkToolbarDeepSubmenuSearch(b *testing.B) {
	const depth = 250
	leaf := []menu.MenuGroup{{
		ID:    "leaf-g",
		Items: []menu.Entry{{ID: "leaf", Label: "Target leaf"}},
	}}
	cur := leaf
	for d := depth - 1; d >= 0; d-- {
		cur = []menu.MenuGroup{{
			ID: fmt.Sprintf("g-%d", d),
			Items: []menu.Entry{{
				ID:       fmt.Sprintf("b-%d", d),
				Label:    fmt.Sprintf("Branch %d", d),
				Children: cur,
			}},
		}}
	}
	rootGroups := []menu.MenuGroup{{
		ID: "root",
		Items: []menu.Entry{{
			ID:                "search-root",
			Label:             "Deep",
			SearchPlaceholder: "Filter commands",
			Children:          cur,
		}},
	}}

	h := testkit.New(b, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{
			ID:    "g",
			Items: []toolbar.Item{{ID: "tools", Label: "Tools", ShowLabel: true, Children: rootGroups}},
		}}, toolbar.Options{Width: 260})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("Branch 0") {
		b.Fatal("deep searchable submenu did not open")
	}

	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		tt.Key(ui.Ctrl, ui.KeyA)
		if i%2 == 0 {
			tt.Type("zzz-none-a")
		} else {
			tt.Type("zzz-none-b")
		}
		tt.Frame()
	}
}
