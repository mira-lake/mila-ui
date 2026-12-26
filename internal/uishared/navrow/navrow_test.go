package navrow

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStyleNavigationRowAppearancesRTLAndPreservesCallerHooks(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"black", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{"black-hc", theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			appOpts := ui.NewSignal(tc.opts)
			selected := ui.NewSignal(false)
			callerDrawOverCount := 0
			rowClicks := 0
			tt := ui.NewTester(func() {
				theme.AdoptOptions(appOpts)
				ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
					row := ui.Row().Focusable().Label("Workspace").OnClick(func() { rowClicks++ })
					row.DrawOver(func(_ *ui.Painter, _ ui.Rect) { callerDrawOverCount++ })
					StyleNavigationRow(row, 2, selected).Children(func() {
						ui.Text("WorkspaceLabel")
					})
				})
			}, 320, 120)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			rowNode, ok := tt.AccessNamed("Workspace")
			if !ok {
				t.Fatal("missing Workspace row")
			}
			if rowNode.Bounds.H != 34 {
				t.Fatalf("row height = %.1f, want 34", rowNode.Bounds.H)
			}
			if callerDrawOverCount == 0 {
				t.Fatal("StyleNavigationRow clobbered caller DrawOver")
			}

			// Verify depth=2 indentation (8 + 32 = 40 DIP from leading edge).
			txtRect, ok := tt.Find("WorkspaceLabel")
			if !ok {
				t.Fatal("missing Workspace text")
			}
			if txtRect.X-rowNode.Bounds.X < 38 {
				t.Fatalf("expected depth=2 indent >= 40 DIP: row=%+v text=%+v", rowNode.Bounds, txtRect)
			}

			// Toggle selection and verify selected surface pixel + live theme switch.
			selected.Set(true)
			tt.Frame()
			tok := theme.ResolveOptions(tc.opts, false)
			wantFill := Fill(*tok, true, false, false)
			px := tt.Image().RGBAAt(int(rowNode.Bounds.X+6), int(rowNode.Bounds.Y+rowNode.Bounds.H/2))
			wantRGBA := color.RGBA{R: wantFill.R, G: wantFill.G, B: wantFill.B, A: 255}
			if tc.opts.Mode != theme.AppearanceLight {
				// Non-light or opaque fills should match closely (composited over canvas).
				comp := theme.Composite(wantFill, tok.Surface.Canvas)
				wantRGBA = color.RGBA{R: comp.R, G: comp.G, B: comp.B, A: 255}
			} else {
				comp := theme.Composite(wantFill, tok.Surface.Canvas)
				wantRGBA = color.RGBA{R: comp.R, G: comp.G, B: comp.B, A: 255}
			}
			if absU8(px.R, wantRGBA.R) > 2 || absU8(px.G, wantRGBA.G) > 2 || absU8(px.B, wantRGBA.B) > 2 {
				t.Fatalf("selected row fill = %v, want ~%v", px, wantRGBA)
			}

			// Focus with Tab -> keyboard focus ring paints without error; click still reaches row.
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Workspace") {
				t.Fatal("Tab did not focus Workspace row")
			}
			if err := tt.Click("Workspace"); err != nil || rowClicks != 1 {
				t.Fatalf("row click failed: clicks=%d err=%v", rowClicks, err)
			}

			// RTL flips logical padding start to right edge.
			tt.SetDirection(ui.RightToLeft)
			rtlTxt, ok := tt.Find("WorkspaceLabel")
			if !ok {
				t.Fatal("missing RTL Workspace text")
			}
			rightInset := (rowNode.Bounds.X + rowNode.Bounds.W) - (rtlTxt.X + rtlTxt.W)
			if rightInset < 38 {
				t.Fatalf("RTL depth=2 right inset = %.1f, want >= 40", rightInset)
			}

			// Live theme switch updates row cleanly with zero reactivity issues.
			nextMode := theme.AppearanceDark
			if tc.opts.Mode == theme.AppearanceDark {
				nextMode = theme.AppearanceLight
			}
			appOpts.Set(theme.AppearanceOptions{Mode: nextMode})
			tt.Frame()
		})
	}
}

func TestStyleNavigationRowStaticAndConstantClosureNoStaticEffects(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
			r1 := ui.Row().Label("StaticTrue")
			StyleNavigationRow(r1, 0, true).Children(func() { ui.Text("StaticTrue") })

			r2 := ui.Row().Label("ConstClosure")
			StyleNavigationRow(r2, 1, func() bool { return false }).Children(func() { ui.Text("ConstClosure") })

			var nilSig *ui.Signal[bool]
			r3 := ui.Row().Label("TypedNil")
			StyleNavigationRow(r3, 0, nilSig).Children(func() { ui.Text("TypedNil") })

			r4 := ui.Row().Label("SelectedClosure")
			StyleNavigationRow(r4, 0, func() bool { return true }).Children(func() { ui.Text("SelectedClosure") })
		})
	}, 320, 200)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
	tt.Frame()
}

func TestRowActionHoverFocusTabAndDisabledGuard(t *testing.T) {
	ui.TakeTurn(t)
	active := ui.NewSignal(false)
	actionDisabled := ui.NewSignal(false)
	rowClicks := 0
	actionClicks := 0
	var hub *overlay.HoverHub

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			hub = overlay.NewHoverHub()
			ui.Box().OnHover(hub.Dispatch).Children(func() {
				row := ui.Row().Focusable().Label("Item").OnClick(func() { rowClicks++ })
				StyleNavigationRow(row, 0, false).Children(func() {
					ui.Text("Item").Style(s.Grow(1))
					act := RowAction(row, "Open item", icons.ArrowUpRight(), RowActionOptions{
						Active:   active,
						HoverHub: hub,
						Disabled: actionDisabled,
					})
					act.Disabled(actionDisabled).OnClick(func() { actionClicks++ })
				})
			})
			ui.Button("After")
		})
	}, 360, 160)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	rowInfo, ok := tt.AccessNamed("Item")
	if !ok {
		t.Fatal("missing Item row")
	}
	actInfo, ok := tt.AccessByRole(ui.RoleButton, "Open item")
	if !ok {
		t.Fatal("missing Open item action")
	}

	// At rest, clicking where the hidden action sits hits the row instead of the action.
	tt.ClickAt(ui.Point{X: actInfo.Bounds.X + actInfo.Bounds.W/2, Y: actInfo.Bounds.Y + actInfo.Bounds.H/2})
	if actionClicks != 0 || rowClicks != 1 {
		t.Fatalf("at-rest click intercepted by hidden action: row=%d action=%d", rowClicks, actionClicks)
	}

	// Hovering row reveals action and allows clicking it.
	tt.MoveTo(ui.Point{X: rowInfo.Bounds.X + 10, Y: rowInfo.Bounds.Y + rowInfo.Bounds.H/2})
	if err := tt.Click("Open item"); err != nil || actionClicks != 1 {
		t.Fatalf("hovered action click failed: clicks=%d err=%v", actionClicks, err)
	}

	// Move pointer away, focus row via Tab, then Tab enters action and Shift+Tab returns to row.
	tt.MoveTo(ui.Point{X: 350, Y: 150})
	tt.Click("After")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Item") {
		t.Fatal("expected focus on Item row")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open item") {
		t.Fatal("Tab from focused row did not enter RowAction")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Item") {
		t.Fatal("Shift+Tab from RowAction did not return focus to row")
	}

	// Disabled action is skipped by Tab from row.
	actionDisabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatalf("Tab did not skip disabled RowAction; focused After=%v", tt.Focused("After"))
	}

	// Active signal keeps action interactive without hover or focus.
	actionDisabled.Set(false)
	active.Set(true)
	tt.Frame()
	if err := tt.Click("Open item"); err != nil || actionClicks != 2 {
		t.Fatalf("active RowAction click failed: clicks=%d err=%v", actionClicks, err)
	}
}

func TestRowActionWithoutHoverHubUsesPassiveProbes(t *testing.T) {
	ui.TakeTurn(t)
	rowClicks := 0
	actionClicks := 0
	callerHoverCalls := 0
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			row := ui.Row().Focusable().Label("PlainRow").
				OnClick(func() { rowClicks++ }).
				OnHover(func(bool) { callerHoverCalls++ })
			StyleNavigationRow(row, 0, false).Children(func() {
				ui.Text("PlainRow").Style(s.Grow(1))
				RowAction(row, "Pin", icons.Pin()).OnClick(func() { actionClicks++ })
			})
		})
	}, 320, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	rowInfo, ok := tt.AccessNamed("PlainRow")
	if !ok {
		t.Fatal("missing PlainRow")
	}
	tt.MoveTo(ui.Point{X: rowInfo.Bounds.X + 12, Y: rowInfo.Bounds.Y + rowInfo.Bounds.H/2})
	if callerHoverCalls == 0 {
		t.Fatal("RowAction clobbered caller row.OnHover")
	}
	if err := tt.Click("Pin"); err != nil || actionClicks != 1 {
		t.Fatalf("passive-probe RowAction click failed: clicks=%d err=%v", actionClicks, err)
	}
}

func absU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestStyleRowActionLeafTextDoesNotPanic(t *testing.T) {
	for _, withReader := range []bool{false, true} {
		name := "no-hub"
		if withReader {
			name = "explicit-reader"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			extHover := ui.NewSignal(false)
			btnClicks := 0
			siblingClicks := 0
			textActionClicks := 0
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					var opts []RowActionOptions
					if withReader {
						opts = append(opts, RowActionOptions{Hovered: extHover})
					}
					// Leaf ui.Text row + container button action.
					textRow := ui.Text("LeafRow").Focusable()
					btn := ui.Button("LeafRowBtn").OnClick(func() { btnClicks++ })
					StyleRowAction(textRow, btn, false, opts...)

					// Container row + leaf ui.Text action.
					containerRow := ui.Row().Focusable().Label("ContainerRow")
					leafAct := ui.Text("LeafAction").Focusable().OnClick(func() { textActionClicks++ })
					StyleRowAction(containerRow, leafAct, true, opts...)

					// Sibling button created after leaf helpers must mount cleanly.
					ui.Button("SiblingBtn").OnClick(func() { siblingClicks++ })
				})
			}, 360, 200)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			if err := tt.Click("SiblingBtn"); err != nil || siblingClicks != 1 {
				t.Fatalf("sibling button failed after leaf StyleRowAction: clicks=%d err=%v", siblingClicks, err)
			}
			if err := tt.Click("LeafAction"); err != nil || textActionClicks != 1 {
				t.Fatalf("leaf text action failed: clicks=%d err=%v", textActionClicks, err)
			}
			if withReader {
				extHover.Set(true)
				tt.Frame()
				if err := tt.Click("LeafRowBtn"); err != nil || btnClicks != 1 {
					t.Fatalf("explicit reader revealed button failed: clicks=%d err=%v", btnClicks, err)
				}
			}
		})
	}
}

func TestRowActionTabSkipsUnfocusableDisabledOrHiddenAction(t *testing.T) {
	ui.TakeTurn(t)
	actDis := ui.NewSignal(false)
	actHidden := ui.NewSignal(false)
	rowDis := ui.NewSignal(false)
	active := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Before")
			row := ui.Row().Focusable().Label("NavItem").Disabled(rowDis)
			StyleNavigationRow(row, 0, false).Children(func() {
				ui.Text("NavItem").Style(s.Grow(1))
				// Intentionally omit RowActionOptions.Disabled to verify Tab
				// never eats focus even before a repaint updates paintedDisabled.
				RowAction(row, "InlineAct", icons.Pin(), RowActionOptions{Active: active}).
					Disabled(actDis).
					Hidden(actHidden)
			})
			ui.Button("After")
		})
	}, 360, 180)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Key(0, ui.KeyTab) // Before
	tt.Key(0, ui.KeyTab) // NavItem
	if !tt.Focused("NavItem") {
		t.Fatal("expected focus on NavItem")
	}

	// Disable action with NO intermediate frame and NO Disabled reader -> Tab must reach After immediately.
	actDis.Set(true)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatalf("Tab was eaten when action was disabled without reader; focused After=%v", tt.Focused("After"))
	}

	// Re-enable action, hide action with NO intermediate frame -> Tab must reach After immediately.
	actDis.Set(false)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("NavItem") {
		t.Fatal("expected Shift+Tab to return to NavItem")
	}
	actHidden.Set(true)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatalf("Tab was eaten when action was hidden; focused After=%v", tt.Focused("After"))
	}

	// Verify Shift+Tab from focused action when row is disabled does not eat Shift+Tab.
	actHidden.Set(false)
	active.Set(true)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab) // lands on InlineAct or NavItem
	if tt.Focused("NavItem") {
		tt.Key(0, ui.KeyTab) // enters InlineAct
	}
	if !tt.Focused("InlineAct") {
		t.Fatal("expected focus on InlineAct")
	}
	// When row is enabled, Shift+Tab returns to NavItem.
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("NavItem") {
		t.Fatal("Shift+Tab from InlineAct did not return to NavItem")
	}
	tt.Key(0, ui.KeyTab)
	rowDis.Set(true)
	if tt.Focused("InlineAct") {
		t.Fatal("disabled action retained focus")
	}
	// Native disablement clears focus, so reverse traversal starts at the end.
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("failed to resume traversal")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Before") {
		t.Fatalf("disabled row focus: after=%v row=%v action=%v", tt.Focused("After"), tt.Focused("NavItem"), tt.Focused("InlineAct"))
	}
}

func TestRowActionReleaseGuardAncestorDisabledAndFocusShift(t *testing.T) {
	for _, keepFocus := range []bool{false, true} {
		name := "normal"
		if keepFocus {
			name = "keep-focus"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			parentDis := ui.NewSignal(false)
			active := ui.NewSignal(true)
			clicks := 0
			var other ui.Element

			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					other = ui.Button("Other")
					container := ui.Column().Disabled(parentDis)
					if keepFocus {
						container.KeepFocus()
					}
					container.Children(func() {
						row := ui.Row().Focusable().Label("GuardRow")
						StyleNavigationRow(row, 0, false).Children(func() {
							ui.Text("GuardRow").Style(s.Grow(1))
							RowAction(row, "GuardAct", icons.Pin(), RowActionOptions{
								Active:  active,
								OnClick: func() { clicks++ },
							})
						})
					})
				})
			}, 360, 180)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			if keepFocus {
				other.Focus()
			}
			actInfo, ok := tt.AccessByRole(ui.RoleButton, "GuardAct")
			if !ok {
				t.Fatal("missing GuardAct")
			}
			pt := ui.Point{X: actInfo.Bounds.X + actInfo.Bounds.W/2, Y: actInfo.Bounds.Y + actInfo.Bounds.H/2}

			// 1. Press -> disable ancestor (no intermediate frame!) -> release: must NOT fire.
			tt.Press(pt, 0)
			parentDis.Set(true)
			tt.Release(pt)
			if clicks != 0 {
				t.Fatalf("ancestor-disabled release fired RowAction OnClick (%d)", clicks)
			}

			// 2. Re-enable -> normal click succeeds.
			parentDis.Set(false)
			tt.Frame()
			if err := tt.Click("GuardAct"); err != nil || clicks != 1 {
				t.Fatalf("re-enabled RowAction click failed: clicks=%d err=%v", clicks, err)
			}

			// 3. Legitimate programmatic focus shift while enabled -> release MUST still fire.
			tt.Press(pt, 0)
			other.Focus()
			tt.Release(pt)
			if clicks != 2 {
				t.Fatalf("legitimate focus shift mid-press was misclassified as disabled: clicks=%d", clicks)
			}
		})
	}
}

func TestRowActionsFollowLocalRTL(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		row := ui.Row().Direction(ui.RightToLeft).Focusable().Label("Actions")
		StyleNavigationRow(row, 0, false).Children(func() {
			RowAction(row, "Pin", icons.Pin())
			RowAction(row, "Open", icons.ArrowUpRight())
		})
	}, 300, 80)
	defer tt.Close()
	for _, label := range []string{"Actions", "Pin", "Open"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(label) {
			t.Fatalf("Tab did not reach %s in local reading order", label)
		}
	}
	internaltest.AssertClean(t, tt)
}

func TestRowActionsResumeReverseInReadingOrder(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		ui.TakeTurn(t)
		showFirst := ui.NewSignal(false)
		var first, last ui.Element
		tt := ui.NewTester(func() {
			row := ui.Row().Direction(dir).Focusable()
			var group *rowActions
			row.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyF9 {
					group.resumeReverse()
					return true
				}
				return false
			}).Children(func() {
				add := func() ui.Element {
					b := ui.ButtonBase().Style(s.Size(32, 24))
					group = bindActionKeys(row, &rowAction{el: b, input: ui.NewSignal(true), returning: ui.NewSignal(false)})
					return b
				}
				ui.Show(showFirst, func() { first = add() })
				last = add()
			})
		}, 180, 70)
		showFirst.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Key(ui.Shift, ui.KeyF9)
		if !last.Focused() {
			t.Errorf("direction %v, first x=%v last x=%v, reverse entry missed last action", dir, first.LayoutBounds().X, last.LayoutBounds().X)
		}
		tt.Close()
	}
}

func TestRowActionGuardsCapturedRelease(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	unavailable := false
	source := readers.Pair[bool]{Read: disabled.Get, Sample: func() bool { return unavailable || disabled.Peek() }}
	var b ui.Element
	clicks := 0
	tt := ui.NewTester(func() {
		row := ui.Row().Style(s.Padding(12))
		row.Children(func() {
			b = ui.ButtonBase().Style(s.Size(48, 24), s.HitSlop(8))
			StyleRowAction(row, b, true, RowActionOptions{Disabled: source, OnClick: func() { clicks++ }})
		})
	}, 180, 80)
	defer tt.Close()
	pt := b.Bounds().Center()
	edge := ui.Point{X: b.Bounds().X - 3, Y: pt.Y}
	tt.PressButton(pt, 0, 1)
	tt.PressButton(pt, 1, 1)
	tt.ReleaseButton(pt, 0)
	tt.ReleaseButton(pt, 1)
	if clicks != 0 {
		t.Errorf("secondary capture activated action %d times", clicks)
	}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.Release(edge)
	if clicks != 0 {
		t.Errorf("interrupted press activated action %d times", clicks)
	}
	b.Focus()
	tt.KeyPress(0, ui.KeySpace)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.KeyUp(0, ui.KeySpace)
	if clicks != 0 {
		t.Errorf("interrupted Space activated action %d times", clicks)
	}
	tt.Press(pt, 0)
	unavailable = true
	tt.Release(edge)
	unavailable = false
	if clicks != 0 {
		t.Errorf("release missed synchronous disabled state, clicks=%d", clicks)
	}
	tt.Press(pt, 0)
	tt.Release(edge)
	if clicks != 1 {
		t.Errorf("fresh hit slop release: clicks=%d", clicks)
	}
}

func TestRowRetainsScopedSelectionWhenDimmingChanges(t *testing.T) {
	ui.TakeTurn(t)
	tok := *theme.Resolve(theme.AppearanceLight, false)
	tok.Selection.Surface = tok.Action.Primary
	var native *ui.Signal[*ui.Theme]
	tt := ui.NewTester(func() {
		theme.WithTokens(ui.NewSignal(&tok), func() {
			native = ui.NewSignal(ui.Untrack(ui.Current().Theme))
			ui.Themed(native).Style(s.Size(s.Fill)).Children(func() {
				StyleNavigationRow(ui.Row(), 0, true)
			})
		}).Style(s.Size(s.Fill))
	}, 200, 80)
	defer tt.Close()
	base := tt.Image().RGBAAt(40, 16)
	adjusted := *native.Peek()
	adjusted.DisableAutoDimming = !adjusted.DisableAutoDimming
	native.Set(&adjusted)
	tt.Frame()
	tt.Frame()
	if got := tt.Image().RGBAAt(40, 16); got != base {
		t.Fatalf("row lost selected color after dimming adjustment: %v -> %v", base, got)
	}
}

func TestReverseTabAfterLastActionRemoved(t *testing.T) {
	ui.TakeTurn(t)
	show := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Button("Start")
			ui.Column().FocusGroup(ui.Vertical).Children(func() {
				row := ui.Row().Focusable().Label("Row")
				row.Children(func() {
					StyleRowAction(row, ui.Button("First"), true)
					ui.Show(show, func() { StyleRowAction(row, ui.Button("Last"), true) })
				})
			})
			ui.Button("After")
		})
	}, 320, 200)
	defer tt.Close()
	for _, label := range []string{"Start", "Row", "First", "Last", "After"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(label) {
			t.Fatal(label)
		}
	}
	show.Set(false)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("First") {
		t.Fatal("missed surviving action")
	}
}

func TestNonfiniteIndent(t *testing.T) {
	ui.TakeTurn(t)
	var child ui.Element
	tt := ui.NewTester(func() {
		StyleIndented(ui.Row(), float32(math.NaN()), false).Children(func() { child = ui.Text("Item") })
	}, 300, 80)
	defer tt.Close()
	if !(child.LayoutBounds().W > 0) {
		t.Fatal(child.LayoutBounds())
	}
}

func TestRowActionReturnUsesTabModifiers(t *testing.T) {
	for _, reverse := range []bool{true, false} {
		ui.TakeTurn(t)
		last := ui.NewSignal(true)
		var c *ui.Context
		tt := ui.NewTester(func() {
			c = ui.Current()
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Column().FocusGroup(ui.Vertical).Children(func() {
				row := ui.Row().Label("Row").Focusable()
				row.Children(func() {
					RowAction(row, "Open", icons.AppWindow())
					ui.Show(last, func() { RowAction(row, "New", icons.Plus()) })
				})
			})
			ui.Button("After")
		}, 320, 140)
		for _, want := range []string{"Row", "Open", "New", "After"} {
			tt.Key(0, ui.KeyTab)
			if !tt.Focused(want) {
				t.Fatalf("Tab missed %s", want)
			}
		}
		last.Set(false)
		tt.Frame()
		// Change Shift after Tab has moved focus, before the row's posted redirect.
		var mods ui.Modifiers
		want := "Row"
		if reverse {
			mods, want = ui.Shift, "Open"
			c.Post(func() { tt.CodeUp(0, ui.CodeShiftLeft) })
		} else {
			c.Post(func() { tt.CodeDown(ui.Shift, ui.CodeShiftLeft) })
		}
		tt.Key(mods, ui.KeyTab)
		if !tt.Focused(want) {
			t.Errorf("reverse=%v: expected focus on %s", reverse, want)
		}
		internaltest.AssertClean(t, tt)
		tt.Close()
	}
}
