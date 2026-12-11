package floatingpanel_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestFloatingPanelStateNilZeroAndOffWindowSafeAndFirstReadTracks(t *testing.T) {
	// Nil State and Anchor safety off-window.
	var nilState *floatingpanel.State
	var nilAnchor *floatingpanel.Anchor
	if nilState.IsOpen() || nilState.Draft() != "" || nilState.Error() != "" || nilState.Source() != (floatingpanel.Source{}) || nilState.DraftToken().Valid() {
		t.Fatal("nil State reads returned non-zero values")
	}
	if nilState.Anchor() != nil || nilState.ReplaceDraft("a", "b") || nilState.ReplaceDraftForToken(floatingpanel.DraftToken{}, "b") {
		t.Fatal("nil State mutators unexpectedly succeeded")
	}
	nilState.Open(nil)
	nilState.OpenDraft(nil, floatingpanel.Source{ID: "x"})
	nilState.Close()
	nilState.SetDraft("x")
	nilState.SelectDraft()
	nilState.SetError("e")
	nilState.ClearError()
	if nilAnchor.Valid() || nilAnchor.Element().Valid() || nilAnchor.Bounds() != (ui.Rect{}) || nilAnchor.Focus() {
		t.Fatal("nil Anchor methods returned non-zero values")
	}

	// Zero-value State off-window mutations and reads.
	var st floatingpanel.State
	src := floatingpanel.Source{ID: "doc-1", Revision: 1, Value: "Alpha"}
	st.OpenDraft(nil, src)
	if !st.IsOpen() || st.Draft() != "Alpha" || st.Source() != src || !st.DraftToken().Valid() {
		t.Fatalf("off-window OpenDraft failed: open=%t draft=%q src=%+v", st.IsOpen(), st.Draft(), st.Source())
	}
	st.SetError("bad")
	if st.Error() != "bad" {
		t.Fatalf("off-window SetError = %q", st.Error())
	}
	st.ClearError()
	st.Close()
	if st.IsOpen() {
		t.Fatal("off-window Close did not close")
	}

	// First tracked read inside a memo subscribes on a brand-new zero-value State.
	var reactiveState floatingpanel.State
	observedOpen := false
	observedDraft := ""
	observedErr := ""
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			observedOpen = reactiveState.IsOpen()
			observedDraft = reactiveState.Draft()
			observedErr = reactiveState.Error()
		})
		floatingpanel.TextPanel(&reactiveState, src, floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{Title: "Reactive", ReduceMotion: true},
		})
	}, testkit.WithSize(480, 320))

	reactiveState.OpenDraft(nil, src)
	tt.Frame()
	if !observedOpen || observedDraft != "Alpha" {
		t.Fatalf("first-read subscription missed OpenDraft: open=%t draft=%q", observedOpen, observedDraft)
	}
	reactiveState.SetError("oops")
	tt.Frame()
	if observedErr != "oops" {
		t.Fatalf("first-read subscription missed SetError: err=%q", observedErr)
	}
	reactiveState.SetDraft("Beta")
	tt.Frame()
	if observedDraft != "Beta" || observedErr != "" {
		t.Fatalf("first-read subscription missed SetDraft: draft=%q err=%q", observedDraft, observedErr)
	}
}

func TestFloatingPanelConstantFuncClosuresZeroStaticEffects(t *testing.T) {
	var st floatingpanel.State
	src := floatingpanel.Source{ID: "const", Revision: 1, Value: "Hello"}
	st.OpenDraft(nil, src)
	tt := testkit.New(t, func() {
		floatingpanel.Trigger(&st, "Open", floatingpanel.TriggerOptions{
			DisabledFunc: func() bool { return false },
			AnchorFunc:   func() *floatingpanel.Anchor { return nil },
			OnOpenFunc:   func() func() { return nil },
		})
		floatingpanel.TextPanel(&st, src, floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				TitleFunc:           func() string { return "Static Title" },
				SubtitleFunc:        func() string { return "Sub" },
				WidthFunc:           func() float32 { return 300 },
				PlacementFunc:       func() floatingpanel.Placement { return floatingpanel.PlacementBelow },
				BackdropFunc:        func() floatingpanel.BackdropStyle { return floatingpanel.BackdropScrim },
				ShowCloseButtonFunc: func() bool { return true },
				ReduceMotionFunc:    func() bool { return true },
				DisabledFunc:        func() bool { return false },
			},
			SourceFunc:           func() floatingpanel.Source { return src },
			LabelFunc:            func() string { return "Label" },
			PlaceholderFunc:      func() string { return "Hint" },
			MultilineFunc:        func() bool { return false },
			MinLinesFunc:         func() int { return 3 },
			MaxLinesFunc:         func() int { return 6 },
			SubmitLabelFunc:      func() string { return "OK" },
			CancelLabelFunc:      func() string { return "No" },
			ConfirmUnchangedFunc: func() bool { return true },
			BusyFunc:             func() bool { return false },
			BusyTextFunc:         func() string { return "" },
		})
	}, testkit.WithSize(500, 360))
	if !st.IsOpen() {
		t.Fatal("panel failed to open with constant *Func options")
	}
	tt.Frame()
}

func TestFloatingPanelTriggerOuterDisabledLayerPreserved(t *testing.T) {
	var st floatingpanel.State
	ownDis := ui.NewSignal(true)
	opens := 0
	tt := testkit.New(t, func() {
		floatingpanel.Trigger(&st, "Locked Open", floatingpanel.TriggerOptions{
			DisabledFunc: ownDis.Get,
			OnOpen:       func() { opens++; st.Open(nil) },
		}).Disabled(true)
		floatingpanel.Panel(&st, floatingpanel.PanelOptions{Title: "Panel", ReduceMotion: true}, nil, nil)
	}, testkit.WithSize(400, 260))

	// Flipping internal DisabledFunc true -> false must NOT clear caller .Disabled(true).
	ownDis.Set(false)
	tt.Frame()
	if r, ok := tt.Find("Locked Open"); ok {
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if opens != 0 || st.IsOpen() {
		t.Fatalf("internal DisabledFunc(false) clobbered caller .Disabled(true): opens=%d open=%t", opens, st.IsOpen())
	}
}

func TestFloatingPanelSiblingSecondaryPressDoesNotTriggerAction(t *testing.T) {
	center := func(t *testing.T, tt *testkit.Harness, label string) ui.Point {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %q", label)
		}
		return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	}
	stealPress := func(tt *testkit.Harness, a, b ui.Point, nonPrimary int) {
		tt.PressButton(a, 0, 1)
		tt.PressButton(b, nonPrimary, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, nonPrimary)
		tt.Frame()
	}

	for _, nonPrimary := range []int{1, 2} {
		t.Run(fmt.Sprintf("button_%d", nonPrimary), func(t *testing.T) {
			t.Run("trigger", func(t *testing.T) {
				var st floatingpanel.State
				otherClicks := 0
				tt := testkit.New(t, func() {
					ui.Row().Style(s.Gap(8), s.Padding(12)).Children(func() {
						ui.Button("Other").OnClick(func() { otherClicks++ })
						floatingpanel.Trigger(&st, "Open panel", floatingpanel.TriggerOptions{})
					})
					floatingpanel.Panel(&st, floatingpanel.PanelOptions{
						Title:        "Panel",
						ReduceMotion: true,
					}, func() { ui.Text("Body") }, nil)
				}, testkit.WithSize(520, 320))
				tt.SetLocale("en")

				stealPress(tt, center(t, tt, "Other"), center(t, tt, "Open panel"), nonPrimary)
				if st.IsOpen() || otherClicks != 0 {
					t.Fatalf("stolen capture opened Trigger: open=%t otherClicks=%d", st.IsOpen(), otherClicks)
				}
				if err := tt.Click("Open panel"); err != nil {
					t.Fatal(err)
				}
				if !st.IsOpen() {
					t.Fatal("normal Trigger click did not open panel")
				}
			})

			for _, target := range []struct {
				name         string
				buttonA      string
				buttonB      string
				wantConfirms int
			}{
				{"close", "Save", "Close panel", 0},
				{"submit", "Cancel", "Save", 1},
				{"cancel", "Save", "Cancel", 0},
			} {
				t.Run(target.name, func(t *testing.T) {
					var st floatingpanel.State
					src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}
					st.OpenDraft(nil, src)
					confirms := 0
					tt := testkit.New(t, func() {
						floatingpanel.TextPanel(&st, src, floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title:           "Edit",
								ShowCloseButton: true,
								ReduceMotion:    true,
							},
							Label:            "Name",
							ConfirmUnchanged: true,
							OnConfirm: func(floatingpanel.Change) error {
								confirms++
								return nil
							},
						})
					}, testkit.WithSize(640, 400))
					tt.SetLocale("en")

					stealPress(tt, center(t, tt, target.buttonA), center(t, tt, target.buttonB), nonPrimary)
					if !st.IsOpen() || confirms != 0 {
						t.Fatalf("stolen capture triggered %s: open=%t confirms=%d", target.name, st.IsOpen(), confirms)
					}

					// Normal primary click afterward must work as expected.
					if err := tt.Click(target.buttonB); err != nil {
						t.Fatal(err)
					}
					if st.IsOpen() || confirms != target.wantConfirms {
						t.Fatalf("normal click %s failed: open=%t confirms=%d want=%d", target.name, st.IsOpen(), confirms, target.wantConfirms)
					}
				})
			}
		})
	}
}

func TestFloatingPanelZeroFrameAnchorDisableBlocksHostSlotButtons(t *testing.T) {
	for _, slot := range []string{"body", "footer", "actions"} {
		for _, activation := range []string{"pointer_release", "keyboard_enter"} {
			t.Run(slot+"/"+activation, func(t *testing.T) {
				var st floatingpanel.State
				var anchor floatingpanel.Anchor
				ancDis := ui.NewSignal(false)
				clicks := 0
				closes := 0
				src := floatingpanel.Source{ID: "item", Revision: 1, Value: "Alpha"}
				var hostBtn ui.Element

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						ui.Column().Disabled(ancDis).Children(func() {
							anchor.Bind(ui.Button("Row anchor"))
						})
						makeHostBtn := func() {
							hostBtn = button.Button("Host action", button.Options{}).OnClick(func() { clicks++ })
						}
						if slot == "actions" {
							floatingpanel.TextPanel(&st, src, floatingpanel.TextPanelOptions{
								PanelOptions: floatingpanel.PanelOptions{
									Title:        "Edit",
									ReduceMotion: false,
									OnClose:      func() { closes++ },
								},
								Label:   "Name",
								Actions: makeHostBtn,
							})
						} else {
							var body, footer func()
							if slot == "body" {
								body = makeHostBtn
							} else {
								body = func() { ui.Text("Body copy") }
								footer = makeHostBtn
							}
							floatingpanel.Panel(&st, floatingpanel.PanelOptions{
								Title:        "Panel",
								ReduceMotion: false,
								OnClose:      func() { closes++ },
							}, body, footer)
						}
					})
				}, testkit.WithSize(640, 440))
				tt.SetLocale("en")

				if slot == "actions" {
					st.OpenDraft(&anchor, src)
				} else {
					st.Open(&anchor)
				}
				tt.Frame()
				tt.Frame()

				info, ok := tt.AccessByRole(ui.RoleButton, "Host action")
				if !ok {
					t.Fatal("missing host slot button")
				}
				pt := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}

				if activation == "pointer_release" {
					tt.PressButton(pt, 0, 1)
					ancDis.Set(true) // Zero-frame disable of anchor ancestor (no Frame).
					tt.ReleaseButton(pt, 0)
				} else {
					hostBtn.Focus()
					tt.Frame()
					if !tt.Focused("Host action") {
						t.Fatal("precondition: host button did not take focus")
					}
					ancDis.Set(true) // Zero-frame disable of anchor ancestor (no Frame).
					tt.Key(0, ui.KeyEnter)
				}
				tt.Frame()

				if clicks != 0 {
					t.Fatalf("host slot button %q fired after zero-frame anchor ancestor disable (%s): clicks=%d", slot, activation, clicks)
				}
				if st.IsOpen() {
					t.Fatalf("panel remained open after zero-frame anchor ancestor disable (%s)", activation)
				}
				if tt.Focused("Host action") {
					t.Fatalf("focus stayed inside retired overlay after zero-frame disable (%s)", activation)
				}
				if closes != 1 {
					t.Fatalf("expected OnClose once on anchor loss, got %d", closes)
				}
			})
		}
	}
}

func TestFloatingPanelTriggerSupersededAnchorDoesNotOpen(t *testing.T) {
	for _, mode := range []string{"pointer_release", "keyboard"} {
		t.Run(mode, func(t *testing.T) {
			var st floatingpanel.State
			var sharedAnchor floatingpanel.Anchor
			showOld := ui.NewSignal(true)
			showNew := ui.NewSignal(false)
			opens := 0

			tt := testkit.New(t, func() {
				ui.Row().Style(s.Gap(12), s.Padding(12)).Children(func() {
					ui.Show(showOld.Get, func() {
						floatingpanel.Trigger(&st, "Old trigger", floatingpanel.TriggerOptions{
							Anchor: &sharedAnchor,
							OnOpen: func() {
								opens++
								st.Open(&sharedAnchor)
							},
						})
					})
					ui.Show(showNew.Get, func() {
						sharedAnchor.Bind(ui.Button("New owner"))
					})
				})
				floatingpanel.Panel(&st, floatingpanel.PanelOptions{
					Title:        "Shared Panel",
					ReduceMotion: true,
				}, func() { ui.Text("Body") }, nil)
			}, testkit.WithSize(560, 320))
			tt.SetLocale("en")

			oldBtn, ok := tt.AccessByRole(ui.RoleButton, "Old trigger")
			if !ok {
				t.Fatal("missing old trigger")
			}
			oldPt := ui.Point{X: oldBtn.Bounds.X + oldBtn.Bounds.W/2, Y: oldBtn.Bounds.Y + oldBtn.Bounds.H/2}

			if mode == "pointer_release" {
				tt.PressButton(oldPt, 0, 1)
				showNew.Set(true) // New element takes over sharedAnchor while old trigger stays mounted.
				tt.Frame()
				tt.ReleaseButton(oldPt, 0)
				tt.Frame()
			} else {
				showNew.Set(true)
				tt.Frame()
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Old trigger") {
					t.Fatal("precondition: failed to focus old trigger")
				}
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeySpace)
			}

			if opens != 0 || st.IsOpen() {
				t.Fatalf("superseded trigger opened panel (%s): opens=%d open=%t", mode, opens, st.IsOpen())
			}
			// Now unmount the superseded old trigger; the new owner's anchor binding must stay intact.
			showOld.Set(false)
			tt.Frame()
			if !sharedAnchor.Valid() {
				t.Fatal("unmounting superseded old trigger detached the new anchor owner")
			}
		})
	}
}

func TestFloatingPanelOnCloseSyncReopenAndSourceSwapFocusAndCounts(t *testing.T) {
	var st floatingpanel.State
	var anchorA, anchorB floatingpanel.Anchor
	srcA := floatingpanel.Source{ID: "item-a", Revision: 1, Value: "Alpha"}
	srcB := floatingpanel.Source{ID: "item-b", Revision: 1, Value: "Beta"}
	srcSig := ui.NewSignal(srcA)
	closeCount := 0
	var confirmed []floatingpanel.Change

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Gap(12), s.Padding(12)).Children(func() {
			anchorA.Bind(ui.Button("Anchor A"))
			anchorB.Bind(ui.Button("Anchor B"))
		})
		floatingpanel.TextPanel(&st, srcA, floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				Title:        "Rename",
				ReduceMotion: true,
				OnClose: func() {
					closeCount++
					if closeCount == 1 {
						// Synchronously swap Source and reopen the SAME State on anchorB.
						srcSig.Set(srcB)
						st.OpenDraft(&anchorB, srcB)
					}
				},
			},
			SourceFunc:       srcSig.Get,
			Label:            "Item name",
			ConfirmUnchanged: true,
			OnConfirm: func(ch floatingpanel.Change) error {
				confirmed = append(confirmed, ch)
				return nil
			},
		})
	}, testkit.WithSize(640, 400))
	tt.SetLocale("en")

	st.OpenDraft(&anchorA, srcA)
	tt.Frame()
	if !st.IsOpen() || st.Draft() != "Alpha" || !tt.Focused("Item name") {
		t.Fatalf("initial open failed: open=%t draft=%q focused=%t", st.IsOpen(), st.Draft(), tt.Focused("Item name"))
	}

	// Dismiss session A -> OnClose synchronously reopens session B on the same State.
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if closeCount != 1 {
		t.Fatalf("expected exactly 1 OnClose after synchronous reopen, got %d", closeCount)
	}
	if !st.IsOpen() || st.Source() != srcB || st.Draft() != "Beta" {
		t.Fatalf("synchronous reopen in OnClose failed: open=%t src=%+v draft=%q", st.IsOpen(), st.Source(), st.Draft())
	}
	if !tt.Focused("Item name") || tt.Focused("Anchor A") {
		t.Fatalf("old close stole focus from reopened session B: fieldFocused=%t anchorAFocused=%t", tt.Focused("Item name"), tt.Focused("Anchor A"))
	}

	// Single-line open selects all text in session B ("Beta"), so typing
	// replaces it cleanly; move caret to end first to append, then confirm.
	tt.Key(0, ui.KeyRight)
	tt.Type(" Updated")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.IsOpen() || closeCount != 2 {
		t.Fatalf("confirming reopened session B failed: open=%t closeCount=%d", st.IsOpen(), closeCount)
	}
	if len(confirmed) != 1 || confirmed[0].ID != "item-b" || confirmed[0].Value != "Beta Updated" {
		t.Fatalf("unexpected confirmed changes: %+v", confirmed)
	}
	if !tt.Focused("Anchor B") {
		t.Fatal("closing reopened session B did not return focus to Anchor B")
	}
}

func TestFloatingPanelCallbackSyncSessionSwapDoesNotCloseNewSession(t *testing.T) {
	var stA, stB floatingpanel.State
	srcA := floatingpanel.Source{ID: "doc-a", Revision: 1, Value: "Alpha"}
	srcB := floatingpanel.Source{ID: "doc-b", Revision: 1, Value: "Beta"}
	stateSig := ui.NewSignal(&stA)
	srcSig := ui.NewSignal(srcA)
	stA.OpenDraft(nil, srcA)

	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(nil, srcA, floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				StateFunc:    stateSig.Get,
				Title:        "Swap Panel",
				ReduceMotion: true,
			},
			SourceFunc:       srcSig.Get,
			Label:            "Field",
			ConfirmUnchanged: true,
			OnConfirm: func(ch floatingpanel.Change) error {
				// Synchronously switch to state B and open session B + ui.Flush()
				// inside OnConfirm. Returning nil must NOT close session B.
				srcSig.Set(srcB)
				stB.OpenDraft(nil, srcB)
				stateSig.Set(&stB)
				ui.Flush()
				return nil
			},
		})
	}, testkit.WithSize(640, 400))
	tt.SetLocale("en")

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !stB.IsOpen() || stB.Draft() != "Beta" {
		t.Fatalf("returning from old OnConfirm closed or clobbered new session B: open=%t draft=%q", stB.IsOpen(), stB.Draft())
	}
}

func TestFloatingPanelDynamicNativeThemedSubtreeUpdatesSurface(t *testing.T) {
	var st floatingpanel.State
	st.Open(nil)
	light := ui.LightTheme()
	dark := ui.DarkTheme()
	subTheme := ui.NewSignal(light)

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			floatingpanel.Panel(&st, floatingpanel.PanelOptions{
				Title:        "Themed Panel",
				Backdrop:     floatingpanel.BackdropNone,
				ReduceMotion: true,
			}, func() {
				ui.Box().Style(s.Height(60))
			}, nil)
		})
	}, testkit.WithSize(520, 360), testkit.WithPreferences(ui.Preferences{ReduceTransparency: true}))

	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Themed Panel")
	if !ok {
		t.Fatal("missing panel in light themed subtree")
	}
	sample := func() color.RGBA {
		return tt.Image().RGBAAt(int(dlg.Bounds.X+dlg.Bounds.W/2), int(dlg.Bounds.Y+dlg.Bounds.H-16))
	}
	lightPx := sample()
	subTheme.Set(dark)
	tt.Frame()
	tt.Frame()
	darkPx := sample()
	if lightPx == darkPx {
		t.Fatalf("dynamic ui.Themed switch did not update floating panel face: light=%v dark=%v", lightPx, darkPx)
	}
}

func TestFloatingPanelSteadyStateZeroIdleTimersOverLongWindow(t *testing.T) {
	var st floatingpanel.State
	st.Open(nil)
	tt := testkit.New(t, func() {
		floatingpanel.Panel(&st, floatingpanel.PanelOptions{
			Title:        "Steady",
			ReduceMotion: false,
		}, func() { ui.Text("Hello") }, nil)
	}, testkit.WithSize(520, 360))

	tt.Advance(600 * time.Millisecond)
	if framePending(tt) {
		t.Fatalf("settled open panel left pending frame/timer: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	tt.AssertBudget("settled open panel 2s idle", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Advance(2 * time.Second)
	})

	st.Close()
	tt.Advance(500 * time.Millisecond)
	if framePending(tt) {
		t.Fatalf("settled closed panel left pending frame/timer: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	tt.AssertBudget("settled closed panel 2s idle", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Advance(2 * time.Second)
	})
}
