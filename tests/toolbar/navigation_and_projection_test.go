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
			for _, inputMode := range []string{"pointer", "space", "space-repeat", "space-aba", "space-intervening-key", "space-interleaved-click", "space-swap-then-click", "space-surface-blur", "space-surface-blur-enter", "space-surface-blur-pointer", "space-unpaired-drag-release"} {
				if (inputMode == "space-interleaved-click" || inputMode == "space-swap-then-click") && placement.width == 36 && !isSwitch {
					// Non-KeepOpen overflow toggles close More on the pointer click itself.
					continue
				}
				if inputMode == "space-unpaired-drag-release" && placement.width != 36 {
					continue
				}
				for _, withFrame := range []bool{false, true} {
					name := fmt.Sprintf("%s/switch=%t/%s/frame=%t", placement.name, isSwitch, inputMode, withFrame)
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
							role = ui.RoleMenuItemCheckBox
							if inputMode != "space-unpaired-drag-release" {
								tt.Key(0, ui.KeyTab)
								tt.Key(0, ui.KeyEnter)
							}
						} else if inputMode != "pointer" {
							tt.Key(0, ui.KeyTab)
						}

						var dragReleasePt ui.Point
						switch inputMode {
						case "pointer":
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
						case "space-interleaved-click":
							if !tt.Focused("Sync") {
								t.Fatal("Sync did not hold keyboard focus")
							}
							tt.KeyPress(0, ui.KeySpace)
							mustClick(t, tt, "Sync")
							if !sigA.Peek() || sigB.Peek() || len(calls) != 2 {
								t.Fatalf("interleaved pointer click failed: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
							}
							calls = nil
							currentSig.Set(sigB)
							if withFrame {
								tt.Frame()
							}
							tt.KeyRelease(0, ui.KeySpace)
							if sigB.Peek() || len(calls) > 0 {
								t.Fatalf("stale Space release flipped replaced binding after interleaved click: sigB=%v calls=%v", sigB.Peek(), calls)
							}
						case "space-swap-then-click":
							if !tt.Focused("Sync") {
								t.Fatal("Sync did not hold keyboard focus")
							}
							tt.KeyPress(0, ui.KeySpace)
							currentSig.Set(sigB)
							if withFrame {
								tt.Frame()
							}
							mustClick(t, tt, "Sync")
							if sigA.Peek() || !sigB.Peek() || len(calls) != 2 {
								t.Fatalf("independent pointer click on B failed: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
							}
							calls = nil
							tt.KeyRelease(0, ui.KeySpace)
							if !sigB.Peek() || len(calls) > 0 {
								t.Fatalf("stale Space release toggled B a second time: sigB=%v calls=%v", sigB.Peek(), calls)
							}
							// Reset sigB to false for the trailing clean-activation check.
							sigB.Set(false)
						case "space-surface-blur", "space-surface-blur-enter", "space-surface-blur-pointer":
							if !tt.Focused("Sync") {
								t.Fatal("Sync did not hold keyboard focus")
							}
							tt.KeyPress(0, ui.KeySpace)
							currentSig.Set(sigB)
							if withFrame {
								tt.Frame()
							}
							tt.SetFocused(false)
							tt.SetFocused(true)
							if !tt.Focused("Sync") {
								t.Fatal("Sync lost keyboard focus after surface focus returned")
							}
							tt.KeyRelease(0, ui.KeySpace)
							if sigA.Peek() || sigB.Peek() || len(calls) > 0 {
								t.Fatalf("blur unexpectedly activated: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
							}
						case "space-unpaired-drag-release":
							morePt := mustAccess(t, tt, ui.RoleMenuButton, "More").Bounds.Center()
							tt.Press(morePt, 0)
							dragReleasePt = mustAccess(t, tt, role, "Sync").Bounds.Center()
							tt.MoveTo(dragReleasePt)
							if !tt.Focused("Sync") {
								t.Fatal("Sync did not take focus during menu drag")
							}
							currentSig.Set(sigB)
							if withFrame {
								tt.Frame()
							}
							tt.KeyRelease(0, ui.KeySpace)
							if sigA.Peek() || sigB.Peek() || len(calls) > 0 {
								t.Fatalf("unpaired Space release activated: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
							}
						default:
							if !tt.Focused("Sync") {
								t.Fatal("Sync did not hold keyboard focus")
							}
							tt.KeyPress(0, ui.KeySpace)
							currentSig.Set(sigB)
							if withFrame {
								tt.Frame()
							}
							switch inputMode {
							case "space-repeat":
								tt.KeyRepeat(0, ui.KeySpace)
							case "space-aba":
								tt.Frame()
								currentSig.Set(sigA)
								if withFrame {
									tt.Frame()
								}
							case "space-intervening-key":
								tt.Key(ui.Ctrl, ui.KeyK)
							}
							tt.KeyRelease(0, ui.KeySpace)
							if sigA.Peek() || sigB.Peek() || len(calls) > 0 {
								t.Fatalf("replaced binding activated: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
							}
						}

						// A subsequent clean activation must still work on the current binding.
						wantSig := currentSig.Peek()
						if placement.width == 36 {
							if _, ok := tt.AccessByRole(ui.RoleMenu, "More"); !ok {
								tt.Key(0, ui.KeyEnter)
							}
						}
						switch inputMode {
						case "pointer", "space-surface-blur-pointer":
							mustClick(t, tt, "Sync")
						case "space-surface-blur-enter":
							tt.Key(0, ui.KeyEnter)
						case "space-unpaired-drag-release":
							tt.Release(dragReleasePt)
						default:
							tt.Key(0, ui.KeySpace)
						}
						if !wantSig.Peek() || len(calls) != 2 {
							t.Fatalf("subsequent clean activation failed: checked=%v calls=%v", wantSig.Peek(), calls)
						}
					})
				}
			}
		}
	}
}

func TestToolbarOverflowToggleReplacedOnCloseDoesNotFlipNewBinding(t *testing.T) {
	for _, inputMode := range []string{"pointer", "space", "enter", "drag-release"} {
		for _, swapOnClose := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/swap=%t", inputMode, swapOnClose), func(t *testing.T) {
				var st toolbar.State
				sigA := ui.NewSignal(false)
				sigB := ui.NewSignal(false)
				currentSig := ui.NewSignal(sigA)
				var calls []string

				h := testkit.New(t, func() {
					ui.Watch(st.IsMoreOpen, func(open, prev bool) {
						if prev && !open && swapOnClose {
							currentSig.Set(sigB)
						}
					})
					toolbar.Toolbar(&st, func() []toolbar.Group {
						return []toolbar.Group{{
							ID: "g",
							Items: []toolbar.Item{{
								ID:        "sync",
								Label:     "Sync",
								ShowLabel: true,
								Checked:   currentSig.Get(),
								OnClick:   func() { calls = append(calls, "click") },
							}},
						}}
					}, toolbar.Options{
						Width:     36,
						MoreLabel: prop.Str("More"),
						OnAction:  func(id string) { calls = append(calls, id) },
					})
				}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
				tt := h.Tester

				switch inputMode {
				case "drag-release":
					morePt := mustAccess(t, tt, ui.RoleMenuButton, "More").Bounds.Center()
					tt.Press(morePt, 0)
					tt.Frame()
					syncPt := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Sync").Bounds.Center()
					tt.MoveTo(syncPt)
					tt.Release(syncPt)
				default:
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyEnter)
					switch inputMode {
					case "pointer":
						mustClick(t, tt, "Sync")
					case "space":
						tt.Key(0, ui.KeySpace)
					case "enter":
						tt.Key(0, ui.KeyEnter)
					}
				}

				if st.IsMoreOpen() {
					t.Fatalf("More popup stayed open after %s activation", inputMode)
				}
				if swapOnClose {
					if currentSig.Peek() != sigB {
						t.Fatal("close callback did not replace currentSig with sigB")
					}
					if sigA.Peek() || sigB.Peek() || len(calls) != 0 {
						t.Fatalf("binding swapped during More close activated: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
					}
				} else {
					if !sigA.Peek() || sigB.Peek() || !slices.Equal(calls, []string{"click", "sync"}) {
						t.Fatalf("unchanged toggle failed to dispatch: sigA=%v sigB=%v calls=%v", sigA.Peek(), sigB.Peek(), calls)
					}
				}
			})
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
			{ID: "cycle", Label: "Introduce cycle", KeepOpen: true},
			{ID: "mutate", Label: "Mutate", KeepOpen: true},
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
				case "cycle":
					midGroups[0].Items[0].Children = rootGroups
				case "mutate":
					midGroups[0].Items[0].Children = leafGroups
					midGroups[0].Items[0].Label = "Renamed branch"
					midGroups[0].Items = append(midGroups[0].Items, menu.Entry{ID: "new-leaf", Label: "Sibling leaf"})
				}
			},
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	countByName := func(name string) int {
		n := 0
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleMenuItem && a.Name == name {
				n++
			}
		}
		return n
	}

	// 1. Prime the cached uncloned branch-only midGroups level and verify normal descent.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Inner branch") {
		t.Fatal("opening Outer branch did not focus Inner branch")
	}
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Deep leaf")
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)

	// 2. Introduce a back-edge directly on the cached uncloned branch-only level.
	mustClick(t, tt, "Introduce cycle")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Inner branch") {
		t.Fatal("reopening Outer branch did not focus Inner branch")
	}
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Deep leaf"); ok {
		t.Fatal("stale Deep leaf still opened after replacing Children with back-edge")
	}
	if got := countByName("Introduce cycle"); got != 1 {
		t.Fatalf("cycle back-edge duplicated root entries: Introduce cycle count=%d", got)
	}
	if got := countByName("Outer branch"); got != 1 {
		t.Fatalf("cycle back-edge duplicated root entries: Outer branch count=%d", got)
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Inner branch") {
		t.Fatal("first Left after blocked cycle did not return focus to Inner branch")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Outer branch") {
		t.Fatal("second Left after blocked cycle did not return focus to Outer branch")
	}

	// 3. Mutate midGroups in place (rename + append leaf) and verify uncloned cache invalidates.
	mustClick(t, tt, "Mutate")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Renamed branch")
	mustAccess(t, tt, ui.RoleMenuItem, "Sibling leaf")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Tools") {
		t.Fatal("Escape did not return focus to Tools trigger")
	}
	if !slices.Equal(calls, []string{"cycle", "mutate"}) {
		t.Fatalf("calls = %v, want [cycle mutate]", calls)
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
	for _, mixed := range []bool{false, true} {
		name := "BranchOnly250"
		if mixed {
			name = "MixedLeafAndBranch250"
		}
		b.Run(name, func(b *testing.B) {
			const depth = 250
			leaf := []menu.MenuGroup{{
				ID:    "leaf-g",
				Items: []menu.Entry{{ID: "leaf", Label: "Target leaf"}},
			}}
			cur := leaf
			for d := depth - 1; d >= 0; d-- {
				entries := []menu.Entry{{
					ID:       fmt.Sprintf("b-%d", d),
					Label:    fmt.Sprintf("Branch %d", d),
					Children: cur,
				}}
				if mixed {
					entries = append(entries, menu.Entry{
						ID:    fmt.Sprintf("l-%d", d),
						Label: fmt.Sprintf("Leaf %d", d),
					})
				}
				cur = []menu.MenuGroup{{
					ID:    fmt.Sprintf("g-%d", d),
					Items: entries,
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
		})
	}
}

func TestToolbarPointerFocusChangeCancelsPress(t *testing.T) {
	for _, width := range []float32{260, 36} {
		for _, mode := range []string{"swap", "swap-back", "blur"} {
			t.Run(fmt.Sprintf("%g/%s", width, mode), func(t *testing.T) {
				a, b := ui.NewSignal(false), ui.NewSignal(false)
				current := ui.NewSignal(a)
				armed, changed := false, false
				calls := 0
				h := testkit.New(t, func() {
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).Label("External").Style(s.Width(120)).OnFocus(func(in bool) {
							if !in && armed && mode != "blur" {
								changed = true
								current.Set(b)
								ui.Flush()
								if mode == "swap-back" {
									current.Set(a)
									ui.Flush()
								}
							}
						})
						toolbar.Toolbar(nil, func() []toolbar.Group {
							return []toolbar.Group{{Items: []toolbar.Item{{ID: "sync", Label: "Sync", ShowLabel: true, Checked: current.Get(), KeepOpen: true, OnClick: func() { calls++ }}}}}
						}, toolbar.Options{Width: width, MoreLabel: prop.Str("More"), OnAction: func(string) { calls++ }})
					})
				}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
				tt := h.Tester
				role := ui.RoleToggleButton
				if width == 36 {
					h.MustClick("More")
					role = ui.RoleMenuItemCheckBox
				}
				p := mustAccess(t, tt, role, "Sync").Bounds.Center()
				tt.MoveTo(p)
				h.MustFocus("External")
				armed = true
				tt.Press(p, 0)
				armed = false
				if mode == "blur" {
					h.MustFocus("External")
					h.MustFocus("Sync")
				} else if !changed {
					t.Fatal("press did not trigger blur")
				}
				tt.Release(p)
				if a.Peek() || b.Peek() || calls != 0 {
					t.Fatalf("stale press activated a=%v b=%v calls=%d", a.Peek(), b.Peek(), calls)
				}
				h.MustClick("Sync")
				if !current.Peek().Peek() || calls != 2 {
					t.Fatal("fresh press failed")
				}
			})
		}
	}
}

func TestToolbarKeyFocusChangeCancelsActivation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		key         ui.Key
		late        bool
		submenuOnly bool
	}{
		{"space", ui.KeySpace, false, false},
		{"enter", ui.KeyEnter, false, false},
		{"enter-bubble", ui.KeyEnter, true, false},
		{"submenu-only-enter", ui.KeyEnter, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := tc.key
			busy := ui.NewSignal(false)
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			current := ui.NewSignal(a)
			calls := 0
			h := testkit.New(t, func() {
				move := func(k ui.Key) {
					if k == key && !busy.Peek() {
						busy.Set(true)
						ui.Flush()
					}
				}
				ui.Column().ObserveInput(func(ev ui.InputEvent) {
					if !tc.late && ev.Kind == ui.InputKeyDown {
						move(ev.Key)
					}
				}).OnKey(func(k ui.KeyEvent) bool {
					if tc.late {
						move(k.Key)
					}
					return false
				}).Children(func() {
					toolbar.Toolbar(nil, func() []toolbar.Group {
						if tc.submenuOnly {
							items := []toolbar.Item{{
								ID:    "first",
								Label: "First",
								Busy:  busy.Get(),
								Children: []menu.MenuGroup{{
									Items: []menu.Entry{{ID: "sub", Label: "Sub"}},
								}},
							}}
							if busy.Get() {
								items = append(items, toolbar.Item{ID: "next", Label: "Next", Checked: current.Get()})
							}
							return []toolbar.Group{{Items: items}}
						}
						return []toolbar.Group{{Items: []toolbar.Item{
							{ID: "first", Label: "First", Busy: busy.Get()},
							{ID: "next", Label: "Next", Checked: current.Get()},
						}}}
					}, toolbar.Options{Width: 500, OnAction: func(string) { calls++ }})
				})
			}, testkit.WithSize(560, 240), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("First") {
				t.Fatal("missing initial focus")
			}
			tt.KeyPress(0, key)
			if !tt.Focused("Next") {
				t.Fatal("focus did not recover")
			}
			current.Set(b)
			tt.KeyRelease(0, key)
			if a.Peek() || b.Peek() || calls != 0 {
				t.Fatalf("redirected key activated a=%v b=%v calls=%d", a.Peek(), b.Peek(), calls)
			}
			tt.Key(0, key)
			if !b.Peek() || calls != 1 {
				t.Fatal("fresh key failed")
			}
		})
	}
}

func TestToolbarEnterRepeatRetainsTarget(t *testing.T) {
	for _, width := range []float32{260, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			current := ui.NewSignal(a)
			calls := 0
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, func() []toolbar.Group {
					return []toolbar.Group{{Items: []toolbar.Item{{ID: "sync", Label: "Sync", Checked: current.Get(), KeepOpen: true}}}}
				}, toolbar.Options{Width: width, MoreLabel: prop.Str("More"), OnAction: func(string) { calls++ }})
			}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Key(0, ui.KeyTab)
			if width == 36 {
				tt.Key(0, ui.KeyEnter)
			}
			tt.KeyPress(0, ui.KeyEnter)
			tt.KeyRepeat(0, ui.KeyEnter)
			if a.Peek() || calls != 2 {
				t.Fatalf("stable repeat calls=%d", calls)
			}
			current.Set(b)
			tt.Frame()
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.KeyRelease(0, ui.KeyEnter)
			if a.Peek() || b.Peek() || calls != 2 {
				t.Fatal("repeat activated replacement")
			}
			tt.Key(0, ui.KeyEnter)
			if !b.Peek() || calls != 3 {
				t.Fatal("fresh Enter failed")
			}
		})
	}
}

func TestToolbarOpeningKeyDoesNotChoose(t *testing.T) {
	for _, width := range []float32{260, 36} {
		for _, branch := range []bool{true, false} {
			if !branch && width == 260 {
				continue
			}
			t.Run(fmt.Sprintf("%g/branch=%t", width, branch), func(t *testing.T) {
				var st toolbar.State
				var calls []string
				item := toolbar.Item{ID: "run", Label: "Run"}
				if branch {
					item.Children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}
				}
				h := testkit.New(t, func() {
					toolbar.Toolbar(&st, []toolbar.Group{{Items: []toolbar.Item{item}}}, toolbar.Options{Width: width, MoreLabel: prop.Str("More"), OnAction: func(id string) { calls = append(calls, id) }})
				}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
				h.Key(0, ui.KeyTab)
				if width == 36 && branch {
					h.Key(0, ui.KeyEnter)
				}
				h.KeyPress(0, ui.KeyEnter)
				label := "Run"
				if branch {
					label = "Job"
				}
				mustAccess(t, h.Tester, ui.RoleMenuItem, label)
				h.KeyRepeat(0, ui.KeyEnter)
				h.KeyRelease(0, ui.KeyEnter)
				if len(calls) != 0 || !h.Focused(label) {
					t.Fatalf("repeat calls=%v, focused=%t", calls, h.Focused(label))
				}
				h.Key(0, ui.KeyEnter)
				if len(calls) != 1 {
					t.Fatalf("fresh Enter calls=%v", calls)
				}
			})
		}
	}
}

func TestToolbarSubmenuLeafDisabledOnClose(t *testing.T) {
	var st toolbar.State
	disabled := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Watch(st.IsMoreOpen, func(open, prev bool) {
			if !open && prev {
				disabled.Set(true)
			}
		})
		toolbar.Toolbar(&st, func() []toolbar.Group {
			return []toolbar.Group{{Items: []toolbar.Item{{ID: "run", Label: "Run", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job", Disabled: disabled.Get()}}}}}}}}
		}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More"), OnAction: func(string) { calls++ }})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	mustAccess(t, h.Tester, ui.RoleMenuItem, "Job")
	h.Key(0, ui.KeyEnter)
	if !disabled.Peek() || calls != 0 {
		t.Fatalf("disabled=%t calls=%d", disabled.Peek(), calls)
	}
}

func TestToolbarSubmenuPressLosesFocus(t *testing.T) {
	calls := 0
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "run", Label: "Run", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}, {ID: "task", Label: "Task"}}}}}}}}, toolbar.Options{Width: 260, OnAction: func(string) { calls++ }})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.MustClick("Run")
	pt := mustAccess(t, h.Tester, ui.RoleMenuItem, "Job").Bounds.Center()
	h.Press(pt, 0)
	h.Key(0, ui.KeyDown)
	if !h.Focused("Task") {
		t.Fatal("focus did not move")
	}
	h.Release(pt)
	if calls != 0 {
		t.Fatal("unfocused command ran")
	}
}

func TestToolbarCanceledReleaseKeepsMenuFocus(t *testing.T) {
	for _, space := range []bool{true, false} {
		t.Run(fmt.Sprintf("space=%t", space), func(t *testing.T) {
			var st toolbar.State
			current := ui.NewSignal(ui.NewSignal(false))
			h := testkit.New(t, func() {
				toolbar.Toolbar(&st, func() []toolbar.Group {
					return []toolbar.Group{{Items: []toolbar.Item{{ID: "sync", Label: "Sync", Checked: current.Get()}, {ID: "run", Label: "Run"}}}}
				}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")})
			}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			if space {
				h.KeyPress(0, ui.KeySpace)
				current.Set(ui.NewSignal(false))
				h.Frame()
				h.KeyRelease(0, ui.KeySpace)
			} else {
				pt := mustAccess(t, h.Tester, ui.RoleMenuItemCheckBox, "Sync").Bounds.Center()
				h.Press(pt, 0)
				out := ui.Point{X: 470, Y: 300}
				h.MoveTo(out)
				h.Release(out)
			}
			if !st.IsMoreOpen() || !h.Focused("Sync") {
				t.Fatalf("open=%t focused=%t", st.IsMoreOpen(), h.Focused("Sync"))
			}
			h.Key(0, ui.KeyDown)
			if !h.Focused("Run") {
				t.Fatal("navigation lost")
			}
		})
	}
}

func TestToolbarMoreFocusAfterUpdate(t *testing.T) {
	for _, mode := range []string{"busy", "move", "remove"} {
		t.Run(mode, func(t *testing.T) {
			a := toolbar.Item{ID: "a", Label: "A"}
			b := toolbar.Item{ID: "b", Label: "B"}
			c := toolbar.Item{ID: "c", Label: "C"}
			d := toolbar.Item{ID: "d", Label: "D"}
			groups := ui.NewSignalFunc([]toolbar.Group{{ID: "one", Items: []toolbar.Item{a, b, c}}, {ID: "two", Items: []toolbar.Item{d}}}, nil)
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, groups, toolbar.Options{Width: 36, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
			}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyDown)
			if !h.Focused("B") {
				t.Fatal("B not focused")
			}
			want := "A"
			switch mode {
			case "busy":
				b.Busy = true
				groups.Set([]toolbar.Group{{ID: "one", Items: []toolbar.Item{a, b, c}}, {ID: "two", Items: []toolbar.Item{d}}})
			case "move":
				want = "B"
				groups.Set([]toolbar.Group{{ID: "one", Items: []toolbar.Item{a, c}}, {ID: "two", Items: []toolbar.Item{d, b}}})
			case "remove":
				h.Key(0, ui.KeyDown)
				want = "E"
				b.Disabled = true
				d.Disabled = true
				groups.Set([]toolbar.Group{{ID: "one", Items: []toolbar.Item{a, b}}, {ID: "two", Items: []toolbar.Item{d, {ID: "e", Label: "E"}}}})
			}
			h.Frame()
			if !h.Focused(want) {
				t.Fatalf("expected focus on %s", want)
			}
		})
	}
}

func TestToolbarUnavailableOpenBranch(t *testing.T) {
	for _, busy := range []bool{true, false} {
		t.Run(fmt.Sprintf("busy=%t", busy), func(t *testing.T) {
			unavailable := ui.NewSignal(false)
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, func() []toolbar.Group {
					return []toolbar.Group{{Items: []toolbar.Item{
						{ID: "tools", Label: "Tools", Busy: busy && unavailable.Get(), Disabled: !busy && unavailable.Get(), Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}},
						{ID: "other", Label: "Other"},
					}}}
				}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
			}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyRight)
			if !h.Focused("Job") {
				t.Fatal("child not focused")
			}
			unavailable.Set(true)
			h.Frame()
			if !h.Focused("Other") {
				t.Fatal("More lost keyboard focus")
			}
		})
	}
}

func TestToolbarReopenBranchBeforeReleaseCleanup(t *testing.T) {
	var post func(func())
	h := testkit.New(t, func() {
		post = ui.Current().Post
		toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
			{ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}},
			{ID: "other", Label: "Other"},
		}}}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	pt := h.MustFind("Tools").Center()
	h.Press(pt, 0)
	h.MustFocus("Other")
	post(func() {
		h.ClickAt(pt)
	})
	h.Release(pt)
	h.Frame()
	if !h.Focused("Job") {
		t.Fatal("old release closed new submenu")
	}
}

func TestOverflowSwitchReleaseOnOverhangingContent(t *testing.T) {
	old, next := ui.NewSignal(false), ui.NewSignal(false)
	binding := ui.NewSignal(old)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			return []toolbar.Group{{Items: []toolbar.Item{{ID: "sync", Label: "Sync", Icon: icons.Play(), Checked: binding.Get(), Switch: true}}}}
		}, toolbar.Options{Width: 36, MenuWidth: 80, OnAction: func(string) { t.Error("stale switch activated") }})
	}, testkit.WithSize(500, 300), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	r := h.MustAccessByRole(ui.RoleMenuItemCheckBox, "Sync").Bounds
	h.Press(r.Center(), 0)
	binding.Set(next)
	h.Frame()
	h.Release(ui.Point{X: r.X + r.W + 2, Y: r.Center().Y})
	if next.Peek() {
		t.Fatal("release toggled replacement binding")
	}
}
