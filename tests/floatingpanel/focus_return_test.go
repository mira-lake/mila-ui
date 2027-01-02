package floatingpanel_test

import (
	"errors"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

var errValidationRejected = errors.New("value rejected")

func motionCases() []struct {
	name    string
	reduced bool
} {
	return []struct {
		name    string
		reduced bool
	}{
		{name: "reduced_motion", reduced: true},
		{name: "normal_motion", reduced: false},
	}
}

func settleClosedPanel(t *testing.T, tt *testkit.Harness, reduced bool) {
	t.Helper()
	if reduced {
		tt.Frame()
		return
	}
	tt.Advance(400 * time.Millisecond)
	if tt.MotionPending() {
		t.Fatalf("closed panel left pending motion: anim=%t req=%t timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

func settleClosedPanelWithEditorFocused(t *testing.T, tt *testkit.Harness, reduced bool) {
	t.Helper()
	if reduced {
		tt.Frame()
		return
	}
	tt.Advance(400 * time.Millisecond)
	// A focused text input keeps its native caret blink timer active; verify
	// that the closed panel itself left no animations or frame requests.
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("closed panel left pending animation/frame: anim=%t req=%t", tt.Animating(), tt.FrameRequested())
	}
}

func TestPanelOnCloseAndTextPanelOnConfirmPreserveHostFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, asyncPost := range []bool{false, true} {
				mode := "sync"
				if asyncPost {
					mode = "post"
				}

				t.Run("panel_onclose_"+mode, func(t *testing.T) {
					var st floatingpanel.State
					var destEl ui.Element
					var ctx *ui.Context

					tt := testkit.New(t, func() {
						ctx = ui.Current()
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							floatingpanel.Trigger(&st, "Open panel", floatingpanel.TriggerOptions{})
							destEl = ui.Button("Destination")
						})
						floatingpanel.Panel(&st, floatingpanel.PanelOptions{
							Title: prop.Str("Settings"),
							OnClose: func() {
								if asyncPost {
									ctx.Post(func() { destEl.Focus() })
									return
								}
								destEl.Focus()
							},
						}, func() {
							ui.Button("Inside").AutoFocus()
						}, nil)
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					if err := tt.Click("Open panel"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Inside") {
						t.Fatalf("panel did not open focused: open=%t inside=%t", st.IsOpen(), tt.Focused("Inside"))
					}

					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if st.IsOpen() {
						t.Fatal("Escape did not close panel")
					}
					if !tt.Focused("Destination") || tt.Focused("Open panel") {
						t.Fatalf("Panel OnClose (%s) host focus clobbered immediately: dest=%t trigger=%t",
							mode, tt.Focused("Destination"), tt.Focused("Open panel"))
					}
					settleClosedPanel(t, tt, mc.reduced)
					if !tt.Focused("Destination") || tt.Focused("Open panel") {
						t.Fatalf("Panel OnClose (%s) host focus clobbered after settle: dest=%t trigger=%t",
							mode, tt.Focused("Destination"), tt.Focused("Open panel"))
					}
				})

				t.Run("textpanel_onconfirm_"+mode, func(t *testing.T) {
					var st floatingpanel.State
					var destEl ui.Element
					var ctx *ui.Context
					src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

					tt := testkit.New(t, func() {
						ctx = ui.Current()
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							floatingpanel.Trigger(&st, "Rename", floatingpanel.TriggerOptions{
								OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
							})
							destEl = ui.Button("Destination")
						})
						floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title: prop.Str("Rename item"),
							},
							Label:            prop.Str("Item name"),
							ConfirmUnchanged: true,
							OnConfirm: func(floatingpanel.Change) error {
								if asyncPost {
									ctx.Post(func() { destEl.Focus() })
									return nil
								}
								destEl.Focus()
								return nil
							},
						})
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					if err := tt.Click("Rename"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Item name") {
						t.Fatalf("TextPanel did not open focused: open=%t input=%t", st.IsOpen(), tt.Focused("Item name"))
					}

					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					if st.IsOpen() {
						t.Fatal("Enter did not confirm and close TextPanel")
					}
					if !tt.Focused("Destination") || tt.Focused("Rename") {
						t.Fatalf("TextPanel OnConfirm (%s) host focus clobbered immediately: dest=%t trigger=%t",
							mode, tt.Focused("Destination"), tt.Focused("Rename"))
					}
					settleClosedPanel(t, tt, mc.reduced)
					if !tt.Focused("Destination") || tt.Focused("Rename") {
						t.Fatalf("TextPanel OnConfirm (%s) host focus clobbered after settle: dest=%t trigger=%t",
							mode, tt.Focused("Destination"), tt.Focused("Rename"))
					}
				})
			}
		})
	}
}

func TestKeepFocusTriggerAndToolbarRestoreEditorFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, toolbarInherited := range []bool{false, true} {
				scope := "direct_keepfocus"
				if toolbarInherited {
					scope = "toolbar_row_keepfocus"
				}

				t.Run("panel_"+scope, func(t *testing.T) {
					var st floatingpanel.State
					editorVal := ui.NewSignal("hello")

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							bar := ui.Row().Style(s.Gap(8))
							if toolbarInherited {
								bar.KeepFocus()
							}
							bar.Children(func() {
								trig := floatingpanel.Trigger(&st, "Format", floatingpanel.TriggerOptions{})
								if !toolbarInherited {
									trig.KeepFocus()
								}
							})
							input.Input(editorVal, input.Options{Label: prop.Str("Editor")})
						})
						floatingpanel.Panel(&st, floatingpanel.PanelOptions{
							Title: prop.Str("Format options"),
						}, func() {
							ui.Button("Bold").AutoFocus()
						}, nil)
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					// Pointer click on KeepFocus trigger while editor is focused: Esc returns focus to editor.
					tt.MustFocus("Editor")
					tt.Frame()
					if !tt.Focused("Editor") {
						t.Fatal("setup: editor did not take focus")
					}
					if err := tt.Click("Format"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Bold") {
						t.Fatalf("panel did not open: open=%t bold=%t", st.IsOpen(), tt.Focused("Bold"))
					}
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if st.IsOpen() || !tt.Focused("Editor") || tt.Focused("Format") {
						t.Fatalf("KeepFocus trigger stole editor focus on Esc: open=%t editor=%t trigger=%t",
							st.IsOpen(), tt.Focused("Editor"), tt.Focused("Format"))
					}
					tt.Type("!")
					if got := editorVal.Peek(); got != "hello!" {
						t.Fatalf("editor did not accept typing after Esc: got %q, want %q", got, "hello!")
					}
					settleClosedPanelWithEditorFocused(t, tt, mc.reduced)

					// Keyboard Tab to trigger -> Enter -> Esc returns focus to trigger.
					tt.Key(ui.Shift, ui.KeyTab)
					tt.Frame()
					if !tt.Focused("Format") {
						t.Fatalf("setup: Shift+Tab did not focus Format trigger")
					}
					tt.Key(0, ui.KeyEnter)
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() {
						t.Fatal("Enter on focused trigger did not open panel")
					}
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if st.IsOpen() || !tt.Focused("Format") {
						t.Fatalf("keyboard-opened trigger did not regain focus on Esc: open=%t trigger=%t editor=%t",
							st.IsOpen(), tt.Focused("Format"), tt.Focused("Editor"))
					}
					settleClosedPanel(t, tt, mc.reduced)
				})

				t.Run("textpanel_"+scope, func(t *testing.T) {
					var st floatingpanel.State
					editorVal := ui.NewSignal("body")
					src := floatingpanel.Source{ID: "title", Revision: 1, Value: "Draft"}

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							bar := ui.Row().Style(s.Gap(8))
							if toolbarInherited {
								bar.KeepFocus()
							}
							bar.Children(func() {
								trig := floatingpanel.Trigger(&st, "Rename", floatingpanel.TriggerOptions{
									OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
								})
								if !toolbarInherited {
									trig.KeepFocus()
								}
							})
							input.Input(editorVal, input.Options{Label: prop.Str("Editor")})
						})
						floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title: prop.Str("Rename doc"),
							},
							Label: prop.Str("Document title"),
						})
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					tt.MustFocus("Editor")
					tt.Frame()
					if err := tt.Click("Rename"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Document title") {
						t.Fatalf("TextPanel did not open: open=%t field=%t", st.IsOpen(), tt.Focused("Document title"))
					}
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if st.IsOpen() || !tt.Focused("Editor") || tt.Focused("Rename") {
						t.Fatalf("KeepFocus TextPanel trigger stole editor focus on Esc: open=%t editor=%t trigger=%t",
							st.IsOpen(), tt.Focused("Editor"), tt.Focused("Rename"))
					}
					tt.Type("2")
					if got := editorVal.Peek(); got != "body2" {
						t.Fatalf("editor did not accept typing after TextPanel Esc: got %q, want %q", got, "body2")
					}
					settleClosedPanelWithEditorFocused(t, tt, mc.reduced)
				})
			}
		})
	}
}

func TestOpenNilCenteredPanelReturnsFocusToOpener(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			var st floatingpanel.State

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
					ui.Button("Open centered").OnClick(func() {
						st.Open(nil)
					})
				})
				floatingpanel.Panel(&st, floatingpanel.PanelOptions{
					Title: prop.Str("Centered panel"),
				}, func() {
					ui.Button("Panel action").AutoFocus()
				}, nil)
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
			tt.SetLocale("en")

			if err := tt.Click("Open centered"); err != nil {
				t.Fatal(err)
			}
			if !mc.reduced {
				tt.Advance(300 * time.Millisecond)
			}
			if !st.IsOpen() || !tt.Focused("Panel action") {
				t.Fatalf("centered panel did not open focused: open=%t action=%t", st.IsOpen(), tt.Focused("Panel action"))
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if st.IsOpen() {
				t.Fatal("Escape did not close centered panel")
			}
			if !tt.Focused("Open centered") {
				t.Fatalf("Open(nil) panel dropped focus immediately on Esc: opener=%t inside=%t",
					tt.Focused("Open centered"), tt.Focused("Panel action"))
			}
			settleClosedPanel(t, tt, mc.reduced)
			if !tt.Focused("Open centered") {
				t.Fatalf("Open(nil) panel dropped focus after exit settle: opener=%t", tt.Focused("Open centered"))
			}
		})
	}
}

func TestNonFocusableBoxAnchorDoesNotReceiveDeadFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			t.Run("returns_to_opener_button", func(t *testing.T) {
				var st floatingpanel.State
				var boxAnchor floatingpanel.Anchor
				var boxEl ui.Element

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
						ui.Button("Open beside box").OnClick(func() {
							st.Open(&boxAnchor)
						})
						boxEl = boxAnchor.Bind(ui.Box().Style(s.Width(160), s.Height(36)).Children(func() {
							ui.Text("Position target")
						}))
					})
					floatingpanel.Panel(&st, floatingpanel.PanelOptions{
						Title: prop.Str("Anchored panel"),
					}, func() {
						ui.Button("Inside action").AutoFocus()
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open beside box"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				if !st.IsOpen() || !tt.Focused("Inside action") {
					t.Fatalf("panel did not open focused: open=%t inside=%t", st.IsOpen(), tt.Focused("Inside action"))
				}

				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if st.IsOpen() {
					t.Fatal("Escape did not close panel")
				}
				if ui.Untrack(boxEl.Focused) || !tt.Focused("Open beside box") {
					t.Fatalf("non-focusable Box anchor stole dead focus: boxFocused=%t openerFocused=%t",
						ui.Untrack(boxEl.Focused), tt.Focused("Open beside box"))
				}
				settleClosedPanel(t, tt, mc.reduced)
				if ui.Untrack(boxEl.Focused) || !tt.Focused("Open beside box") {
					t.Fatalf("after settle: boxFocused=%t openerFocused=%t",
						ui.Untrack(boxEl.Focused), tt.Focused("Open beside box"))
				}
			})

			t.Run("opener_unmounted_uses_fallback_not_box", func(t *testing.T) {
				var st floatingpanel.State
				var boxAnchor, fallback floatingpanel.Anchor
				var boxEl ui.Element
				showOpener := ui.NewSignal(true)

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
						ui.Show(showOpener.Get, func() {
							ui.Button("Transient opener").OnClick(func() {
								st.Open(&boxAnchor)
							})
						})
						fallback.Bind(ui.Button("Safe fallback"))
						boxEl = boxAnchor.Bind(ui.Box().Style(s.Width(160), s.Height(36)).Children(func() {
							ui.Text("Position target")
						}))
					})
					floatingpanel.Panel(&st, floatingpanel.PanelOptions{
						Title:         prop.Str("Anchored panel"),
						FallbackFocus: &fallback,
					}, func() {
						ui.Button("Inside action").AutoFocus()
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Transient opener"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				showOpener.Set(false)
				tt.Frame()

				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if st.IsOpen() {
					t.Fatal("Escape did not close panel")
				}
				if ui.Untrack(boxEl.Focused) || !tt.Focused("Safe fallback") {
					t.Fatalf("unmounted opener fell back to non-focusable Box instead of FallbackFocus: boxFocused=%t fallbackFocused=%t",
						ui.Untrack(boxEl.Focused), tt.Focused("Safe fallback"))
				}
				settleClosedPanel(t, tt, mc.reduced)
			})
		})
	}
}

func TestFallbackFocusOnTriggerUnmountAndSyncDialogInOnClose(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			t.Run("trigger_unmount_uses_fallback", func(t *testing.T) {
				var st floatingpanel.State
				var trigAnchor, fallback floatingpanel.Anchor
				showTrig := ui.NewSignal(true)

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						ui.Show(showTrig.Get, func() {
							floatingpanel.Trigger(&st, "Ephemeral trigger", floatingpanel.TriggerOptions{
								Anchor: &trigAnchor,
							})
						})
						fallback.Bind(ui.Button("Fallback target"))
					})
					floatingpanel.Panel(&st, floatingpanel.PanelOptions{
						Title:         prop.Str("Details"),
						FallbackFocus: &fallback,
					}, func() {
						ui.Button("Inside").AutoFocus()
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Ephemeral trigger"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				showTrig.Set(false)
				tt.Frame()
				if st.IsOpen() || !tt.Focused("Fallback target") {
					t.Fatalf("unmounted trigger did not focus FallbackFocus: open=%t fallback=%t",
						st.IsOpen(), tt.Focused("Fallback target"))
				}
				settleClosedPanel(t, tt, mc.reduced)
			})

			t.Run("onclose_opens_surface_dialog", func(t *testing.T) {
				var st floatingpanel.State
				dlgOpen := ui.NewSignal(false)

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&st, "Open panel", floatingpanel.TriggerOptions{})
					})
					floatingpanel.Panel(&st, floatingpanel.PanelOptions{
						Title: prop.Str("Step one"),
						OnClose: func() {
							dlgOpen.Set(true)
						},
					}, func() {
						ui.Button("Continue").AutoFocus().OnClick(func() {
							st.Dismiss()
						})
					}, nil)
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Step two"),
					}, func() {
						ui.Text("Confirm action")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open panel"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				if err := tt.Click("Continue"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if st.IsOpen() || !dlgOpen.Peek() || !tt.Focused("Done") {
					t.Fatalf("Dialog opened from OnClose did not receive focus: panelOpen=%t dlgOpen=%t doneFocused=%t",
						st.IsOpen(), dlgOpen.Peek(), tt.Focused("Done"))
				}

				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if dlgOpen.Peek() || !tt.Focused("Open panel") {
					t.Fatalf("closing Dialog opened from OnClose did not restore trigger focus: dlgOpen=%t triggerFocused=%t",
						dlgOpen.Peek(), tt.Focused("Open panel"))
				}
				settleClosedPanel(t, tt, mc.reduced)
			})
		})
	}
}

func TestHostExplicitFocusOnValidAnchorSurvivesFallbackFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, where := range []string{"onclose", "onconfirm"} {
				t.Run(where, func(t *testing.T) {
					var st floatingpanel.State
					var fallback floatingpanel.Anchor
					var trigEl ui.Element
					src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}
					focusedInCallback := false

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							ui.Button("Other")
							trigEl = floatingpanel.Trigger(&st, "Rename", floatingpanel.TriggerOptions{
								OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
							}).KeepFocus()
							fallback.Bind(ui.Button("Fallback"))
						})
						floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title:         prop.Str("Rename item"),
								FallbackFocus: &fallback,
								OnClose: func() {
									if where == "onclose" {
										trigEl.Focus()
										focusedInCallback = ui.Untrack(trigEl.Focused)
									}
								},
							},
							Label:            prop.Str("Item name"),
							ConfirmUnchanged: true,
							OnConfirm: func(floatingpanel.Change) error {
								if where == "onconfirm" {
									trigEl.Focus()
									focusedInCallback = ui.Untrack(trigEl.Focused)
								}
								return nil
							},
						})
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					tt.MustFocus("Other")
					tt.Frame()
					if err := tt.Click("Rename"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Item name") {
						t.Fatalf("TextPanel did not open focused: open=%t input=%t", st.IsOpen(), tt.Focused("Item name"))
					}

					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					if !focusedInCallback {
						t.Fatalf("%s: trigger did not take focus synchronously inside callback", where)
					}
					if st.IsOpen() || !tt.Focused("Rename") || tt.Focused("Fallback") {
						t.Fatalf("%s: FallbackFocus overwrote host-selected trigger immediately: open=%t trigger=%t fallback=%t other=%t",
							where, st.IsOpen(), tt.Focused("Rename"), tt.Focused("Fallback"), tt.Focused("Other"))
					}
					settleClosedPanel(t, tt, mc.reduced)
					if !tt.Focused("Rename") || tt.Focused("Fallback") {
						t.Fatalf("%s: FallbackFocus overwrote host-selected trigger after settle: trigger=%t fallback=%t other=%t",
							where, tt.Focused("Rename"), tt.Focused("Fallback"), tt.Focused("Other"))
					}
				})
			}
		})
	}
}

func TestSyncReopenAnchorSwapFromFocusedAnchorReturnsToNewAnchor(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, where := range []string{"reopen_in_onclose", "reopen_in_onconfirm"} {
				t.Run(where, func(t *testing.T) {
					var st floatingpanel.State
					var anchorA, anchorB floatingpanel.Anchor
					srcA := floatingpanel.Source{ID: "item-a", Revision: 1, Value: "Alpha"}
					srcB := floatingpanel.Source{ID: "item-b", Revision: 1, Value: "Beta"}
					srcSig := ui.NewSignal(srcA)
					reopened := false

					tt := testkit.New(t, func() {
						ui.Row().Style(s.Gap(12), s.Padding(12)).Children(func() {
							anchorA.Bind(ui.Button("Anchor A"))
							anchorB.Bind(ui.Button("Anchor B"))
						})
						floatingpanel.TextPanel(&st, srcSig.Get, floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title: prop.Str("Rename"),
								OnClose: func() {
									if where == "reopen_in_onclose" && !reopened {
										reopened = true
										srcSig.Set(srcB)
										st.OpenDraft(&anchorB, srcB)
									}
								},
							},
							Label:            prop.Str("Item name"),
							ConfirmUnchanged: true,
							OnConfirm: func(floatingpanel.Change) error {
								if where == "reopen_in_onconfirm" && !reopened {
									reopened = true
									srcSig.Set(srcB)
									st.OpenDraft(&anchorB, srcB)
								}
								return nil
							},
						})
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					tt.MustFocus("Anchor A")
					tt.Frame()
					st.OpenDraft(&anchorA, srcA)
					tt.Frame()
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Item name") {
						t.Fatalf("session A did not open focused: open=%t input=%t", st.IsOpen(), tt.Focused("Item name"))
					}

					if where == "reopen_in_onclose" {
						if err := tt.Click("Cancel"); err != nil {
							t.Fatal(err)
						}
					} else {
						tt.Key(0, ui.KeyEnter)
					}
					tt.Frame()
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || st.Draft() != "Beta" || !tt.Focused("Item name") {
						t.Fatalf("%s: session B did not reopen cleanly: open=%t draft=%q input=%t",
							where, st.IsOpen(), st.Draft(), tt.Focused("Item name"))
					}

					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if st.IsOpen() || !tt.Focused("Anchor B") || tt.Focused("Anchor A") {
						t.Fatalf("%s: closing reopened session B returned wrong focus: open=%t anchorA=%t anchorB=%t",
							where, st.IsOpen(), tt.Focused("Anchor A"), tt.Focused("Anchor B"))
					}
					settleClosedPanel(t, tt, mc.reduced)
					if !tt.Focused("Anchor B") || tt.Focused("Anchor A") {
						t.Fatalf("%s: after settle wrong focus: anchorA=%t anchorB=%t",
							where, tt.Focused("Anchor A"), tt.Focused("Anchor B"))
					}
				})
			}
		})
	}
}

func TestKeepFocusTriggerUnmountUsesFallbackFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, hostOverride := range []bool{false, true} {
				sub := "default_fallback"
				if hostOverride {
					sub = "onclose_overrides_fallback"
				}
				t.Run(sub, func(t *testing.T) {
					var st floatingpanel.State
					var fallback floatingpanel.Anchor
					var destEl ui.Element
					showTrig := ui.NewSignal(true)

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							ui.Button("Other")
							ui.Show(showTrig.Get, func() {
								floatingpanel.Trigger(&st, "KeepFocus trigger", floatingpanel.TriggerOptions{}).KeepFocus()
							})
							fallback.Bind(ui.Button("Fallback"))
							destEl = ui.Button("Destination")
						})
						floatingpanel.Panel(&st, floatingpanel.PanelOptions{
							Title:         prop.Str("Details"),
							FallbackFocus: &fallback,
							OnClose: func() {
								if hostOverride {
									destEl.Focus()
								}
							},
						}, func() {
							ui.Button("Inside").AutoFocus()
						}, nil)
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					tt.MustFocus("Other")
					tt.Frame()
					if err := tt.Click("KeepFocus trigger"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Inside") {
						t.Fatalf("panel did not open focused: open=%t inside=%t", st.IsOpen(), tt.Focused("Inside"))
					}

					showTrig.Set(false)
					tt.Frame()
					if st.IsOpen() {
						t.Fatal("unmounting KeepFocus trigger did not close panel")
					}
					if hostOverride {
						if !tt.Focused("Destination") || tt.Focused("Fallback") || tt.Focused("Other") {
							t.Fatalf("OnClose override lost on KeepFocus trigger unmount: dest=%t fallback=%t other=%t",
								tt.Focused("Destination"), tt.Focused("Fallback"), tt.Focused("Other"))
						}
					} else {
						if !tt.Focused("Fallback") || tt.Focused("Other") {
							t.Fatalf("unmounting KeepFocus trigger skipped FallbackFocus: fallback=%t other=%t",
								tt.Focused("Fallback"), tt.Focused("Other"))
						}
					}
					settleClosedPanel(t, tt, mc.reduced)
				})
			}
		})
	}
}

func TestOnConfirmSyncNextLayerReturnsFocusToOriginTrigger(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			t.Run("next_panel", func(t *testing.T) {
				var first, second floatingpanel.State
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&first, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { first.OpenDraft(first.Anchor(), src) },
						})
					})
					floatingpanel.TextPanel(&first, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							second.Open(nil)
							return nil
						},
					})
					floatingpanel.Panel(&second, floatingpanel.PanelOptions{
						Title: prop.Str("Second"),
					}, func() {
						ui.Button("Second action").AutoFocus()
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if first.IsOpen() || !second.IsOpen() || !tt.Focused("Second action") {
					t.Fatalf("second panel did not take focus: firstOpen=%t secondOpen=%t secondFocused=%t",
						first.IsOpen(), second.IsOpen(), tt.Focused("Second action"))
				}
				tt.Advance(400 * time.Millisecond)

				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if second.IsOpen() || !tt.Focused("Open first") {
					t.Fatalf("closing second panel opened from OnConfirm dropped focus: secondOpen=%t triggerFocused=%t",
						second.IsOpen(), tt.Focused("Open first"))
				}
			})

			t.Run("next_dialog", func(t *testing.T) {
				var st floatingpanel.State
				dlgOpen := ui.NewSignal(false)
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
						})
					})
					floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							dlgOpen.Set(true)
							return nil
						},
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm step"),
					}, func() {
						ui.Text("Review")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if st.IsOpen() || !dlgOpen.Peek() || !tt.Focused("Done") {
					t.Fatalf("Dialog did not take focus: panelOpen=%t dlgOpen=%t doneFocused=%t",
						st.IsOpen(), dlgOpen.Peek(), tt.Focused("Done"))
				}
				tt.Advance(400 * time.Millisecond)

				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if dlgOpen.Peek() || !tt.Focused("Open first") {
					t.Fatalf("closing Dialog opened from OnConfirm dropped focus: dlgOpen=%t triggerFocused=%t",
						dlgOpen.Peek(), tt.Focused("Open first"))
				}
			})

			t.Run("validation_error_after_focus_move_keeps_open_and_refocuses_draft", func(t *testing.T) {
				var st floatingpanel.State
				var destEl ui.Element
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}
				closes := 0

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
						})
						destEl = ui.Button("Destination")
					})
					floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:   prop.Str("First"),
							OnClose: func() { closes++ },
						},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							destEl.Focus()
							return errValidationRejected
						},
					})
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if !st.IsOpen() || closes != 0 || !tt.Focused("Item name") || tt.Focused("Destination") {
					t.Fatalf("validation error did not keep open and refocus draft: open=%t closes=%d input=%t dest=%t",
						st.IsOpen(), closes, tt.Focused("Item name"), tt.Focused("Destination"))
				}
			})
		})
	}
}

func TestCustomBoundButtonAnchorWithNoPriorFocusReturnsToButton(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			var st floatingpanel.State
			var btnAnchor, fallback floatingpanel.Anchor
			src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					btnAnchor.Bind(ui.Button("Anchor B"))
					fallback.Bind(ui.Button("Fallback"))
				})
				floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title:         prop.Str("Edit item"),
						FallbackFocus: &fallback,
					},
					Label:            prop.Str("Item name"),
					ConfirmUnchanged: true,
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
			tt.SetLocale("en")

			st.OpenDraft(&btnAnchor, src)
			tt.Frame()
			if !mc.reduced {
				tt.Advance(300 * time.Millisecond)
			}
			if !st.IsOpen() || !tt.Focused("Item name") {
				t.Fatalf("TextPanel did not open focused: open=%t input=%t", st.IsOpen(), tt.Focused("Item name"))
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if st.IsOpen() || !tt.Focused("Anchor B") || tt.Focused("Fallback") {
				t.Fatalf("custom bound button anchor skipped in favor of FallbackFocus: open=%t anchorB=%t fallback=%t",
					st.IsOpen(), tt.Focused("Anchor B"), tt.Focused("Fallback"))
			}
			settleClosedPanel(t, tt, mc.reduced)
			if !tt.Focused("Anchor B") || tt.Focused("Fallback") {
				t.Fatalf("after settle: anchorB=%t fallback=%t",
					tt.Focused("Anchor B"), tt.Focused("Fallback"))
			}
		})
	}
}

func TestOnConfirmDoesNotTriggerPrematureOnFocusLeaveOrStaleSubmit(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, action := range []string{"swap_source", "set_busy", "dismiss", "unmount", "dismiss_with_error"} {
				t.Run(action, func(t *testing.T) {
					var st floatingpanel.State
					srcA := floatingpanel.Source{ID: "doc-a", Revision: 1, Value: "Alpha"}
					srcB := floatingpanel.Source{ID: "doc-b", Revision: 1, Value: "Beta"}
					srcSig := ui.NewSignal(srcA)
					busySig := ui.NewSignal(false)
					mountedSig := ui.NewSignal(true)
					leaveFired := false
					leaveBeforeConfirm := false
					confirmCalls := 0
					closeCount := 0
					var confirmedID string
					var activeAtConfirm string
					var busyAtConfirm bool
					var openAtConfirm bool

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							floatingpanel.Trigger(&st, "Open edit", floatingpanel.TriggerOptions{
								OnOpen: func() { st.OpenDraft(st.Anchor(), srcSig.Peek()) },
							})
						})
						ui.Show(mountedSig.Get, func() {
							floatingpanel.TextPanel(&st, srcSig.Get, floatingpanel.TextPanelOptions{
								PanelOptions: floatingpanel.PanelOptions{
									Title: prop.Str("Edit doc"),
									Configure: func(dlg ui.Element) {
										dlg.OnFocusLeave(func() {
											if leaveFired || !st.IsOpen() {
												return
											}
											leaveFired = true
											if confirmCalls == 0 {
												leaveBeforeConfirm = true
											}
											switch action {
											case "swap_source":
												srcSig.Set(srcB)
												st.OpenDraft(st.Anchor(), srcB)
											case "set_busy":
												busySig.Set(true)
											case "dismiss", "dismiss_with_error":
												st.Dismiss()
											case "unmount":
												mountedSig.Set(false)
												ui.Flush()
											}
										})
									},
									OnClose: func() { closeCount++ },
								},
								Label:            prop.Str("Doc name"),
								Busy:             busySig.Get,
								ConfirmUnchanged: true,
								OnConfirm: func(ch floatingpanel.Change) error {
									confirmCalls++
									confirmedID = ch.ID
									activeAtConfirm = st.Source().ID
									busyAtConfirm = busySig.Peek()
									openAtConfirm = st.IsOpen()
									if action == "dismiss_with_error" {
										return errValidationRejected
									}
									return nil
								},
							})
						})
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					if err := tt.Click("Open edit"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					if !st.IsOpen() || !tt.Focused("Doc name") {
						t.Fatalf("panel did not open focused: open=%t input=%t", st.IsOpen(), tt.Focused("Doc name"))
					}

					tt.Key(0, ui.KeyEnter)
					tt.Frame()

					if leaveBeforeConfirm {
						t.Fatalf("%s: OnFocusLeave fired prematurely before OnConfirm", action)
					}
					if confirmCalls != 1 || confirmedID != "doc-a" || activeAtConfirm != "doc-a" || busyAtConfirm || !openAtConfirm {
						t.Fatalf("%s: unexpected OnConfirm state: calls=%d confirmed=%q active=%q busy=%t open=%t",
							action, confirmCalls, confirmedID, activeAtConfirm, busyAtConfirm, openAtConfirm)
					}
					if action == "dismiss_with_error" {
						if !st.IsOpen() || closeCount != 0 || !tt.Focused("Doc name") || leaveFired {
							t.Fatalf("%s: validation error disturbed open dialog focus scope: open=%t closes=%d field=%t leaveFired=%t",
								action, st.IsOpen(), closeCount, tt.Focused("Doc name"), leaveFired)
						}
					} else {
						if st.IsOpen() || closeCount != 1 {
							t.Fatalf("%s: accepted confirm did not close cleanly once: open=%t closes=%d",
								action, st.IsOpen(), closeCount)
						}
						settleClosedPanel(t, tt, mc.reduced)
					}
				})
			}
		})
	}
}

func TestRelaySurvivesWindowActivityRefreshAndTriggerUnmount(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			t.Run("next_panel_window_inactive_active", func(t *testing.T) {
				var first, second floatingpanel.State
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&first, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { first.OpenDraft(first.Anchor(), src) },
						})
					})
					floatingpanel.TextPanel(&first, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							second.Open(nil)
							return nil
						},
					})
					floatingpanel.Panel(&second, floatingpanel.PanelOptions{
						Title: prop.Str("Second"),
					}, func() {
						ui.Button("Second action").AutoFocus()
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if !second.IsOpen() || !tt.Focused("Second action") {
					t.Fatalf("second panel did not take focus: open=%t focused=%t", second.IsOpen(), tt.Focused("Second action"))
				}

				tt.SetWindowActive(false)
				tt.Frame()
				tt.SetWindowActive(true)
				tt.Frame()

				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if second.IsOpen() || !tt.Focused("Open first") {
					t.Fatalf("window activity refresh broke next_panel relay focus return: secondOpen=%t triggerFocused=%t",
						second.IsOpen(), tt.Focused("Open first"))
				}
			})

			t.Run("next_dialog_window_inactive_active", func(t *testing.T) {
				var st floatingpanel.State
				dlgOpen := ui.NewSignal(false)
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
						})
					})
					floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							dlgOpen.Set(true)
							return nil
						},
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm step"),
					}, func() {
						ui.Text("Review")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if !dlgOpen.Peek() || !tt.Focused("Done") {
					t.Fatalf("Dialog did not take focus: open=%t focused=%t", dlgOpen.Peek(), tt.Focused("Done"))
				}

				tt.SetWindowActive(false)
				tt.Frame()
				tt.SetWindowActive(true)
				tt.Frame()

				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if dlgOpen.Peek() || !tt.Focused("Open first") {
					t.Fatalf("window activity refresh broke next_dialog relay focus return: dlgOpen=%t triggerFocused=%t",
						dlgOpen.Peek(), tt.Focused("Open first"))
				}
			})

			t.Run("next_dialog_trigger_unmount_uses_fallback", func(t *testing.T) {
				var st floatingpanel.State
				var fallback floatingpanel.Anchor
				showTrig := ui.NewSignal(true)
				dlgOpen := ui.NewSignal(false)
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						ui.Show(showTrig.Get, func() {
							floatingpanel.Trigger(&st, "Ephemeral trigger", floatingpanel.TriggerOptions{
								OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
							})
						})
						fallback.Bind(ui.Button("Fallback"))
					})
					floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:         prop.Str("First"),
							FallbackFocus: &fallback,
						},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							dlgOpen.Set(true)
							return nil
						},
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm step"),
					}, func() {
						ui.Text("Review")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Ephemeral trigger"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if !dlgOpen.Peek() || !tt.Focused("Done") {
					t.Fatalf("Dialog did not take focus: open=%t focused=%t", dlgOpen.Peek(), tt.Focused("Done"))
				}

				showTrig.Set(false)
				tt.Frame()

				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if dlgOpen.Peek() || !tt.Focused("Fallback") {
					t.Fatalf("unmounting first trigger during Dialog relay did not fall back: dlgOpen=%t fallbackFocused=%t",
						dlgOpen.Peek(), tt.Focused("Fallback"))
				}
			})
		})
	}
}

func TestAnchorSwapPersistsAcrossRelayAndSameAnchorReopen(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			t.Run("swap_then_relay_dialog", func(t *testing.T) {
				var st floatingpanel.State
				var anchorA, anchorB floatingpanel.Anchor
				srcA := floatingpanel.Source{ID: "item-a", Revision: 1, Value: "Alpha"}
				srcB := floatingpanel.Source{ID: "item-b", Revision: 1, Value: "Beta"}
				srcSig := ui.NewSignal(srcA)
				dlgOpen := ui.NewSignal(false)
				step := 0

				tt := testkit.New(t, func() {
					ui.Row().Style(s.Gap(12), s.Padding(12)).Children(func() {
						floatingpanel.Trigger(&st, "Trigger A", floatingpanel.TriggerOptions{
							Anchor: &anchorA,
							OnOpen: func() {
								srcSig.Set(srcA)
								st.OpenDraft(&anchorA, srcA)
							},
						})
						anchorB.Bind(ui.Button("Anchor B"))
					})
					floatingpanel.TextPanel(&st, srcSig.Get, floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("Rename")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							step++
							if step == 1 {
								srcSig.Set(srcB)
								st.OpenDraft(&anchorB, srcB)
								return nil
							}
							dlgOpen.Set(true)
							return nil
						},
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm B"),
					}, func() {
						ui.Text("Review B")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Trigger A"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				if !st.IsOpen() || st.Draft() != "Beta" {
					t.Fatalf("swap to B failed: open=%t draft=%q", st.IsOpen(), st.Draft())
				}

				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if st.IsOpen() || !dlgOpen.Peek() || !tt.Focused("Done") {
					t.Fatalf("Dialog relay from B failed: panelOpen=%t dlgOpen=%t doneFocused=%t",
						st.IsOpen(), dlgOpen.Peek(), tt.Focused("Done"))
				}

				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if !tt.Focused("Anchor B") || tt.Focused("Trigger A") {
					t.Fatalf("closing Dialog after A->B swap did not return to B: anchorB=%t triggerA=%t",
						tt.Focused("Anchor B"), tt.Focused("Trigger A"))
				}
			})

			t.Run("swap_then_same_anchor_reopen", func(t *testing.T) {
				var st floatingpanel.State
				var anchorA, anchorB floatingpanel.Anchor
				srcA := floatingpanel.Source{ID: "item-a", Revision: 1, Value: "Alpha"}
				srcB1 := floatingpanel.Source{ID: "item-b", Revision: 1, Value: "Beta"}
				srcB2 := floatingpanel.Source{ID: "item-b", Revision: 2, Value: "Beta 2"}
				srcSig := ui.NewSignal(srcA)
				step := 0

				tt := testkit.New(t, func() {
					ui.Row().Style(s.Gap(12), s.Padding(12)).Children(func() {
						floatingpanel.Trigger(&st, "Trigger A", floatingpanel.TriggerOptions{
							Anchor: &anchorA,
							OnOpen: func() {
								srcSig.Set(srcA)
								st.OpenDraft(&anchorA, srcA)
							},
						})
						anchorB.Bind(ui.Button("Anchor B"))
					})
					floatingpanel.TextPanel(&st, srcSig.Get, floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("Rename")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							step++
							if step == 1 {
								srcSig.Set(srcB1)
								st.OpenDraft(&anchorB, srcB1)
							} else if step == 2 {
								srcSig.Set(srcB2)
								st.OpenDraft(&anchorB, srcB2)
							}
							return nil
						},
					})
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Trigger A"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				if !st.IsOpen() || st.Draft() != "Beta 2" {
					t.Fatalf("same-anchor reopen on B failed: open=%t draft=%q", st.IsOpen(), st.Draft())
				}

				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if st.IsOpen() || !tt.Focused("Anchor B") || tt.Focused("Trigger A") {
					t.Fatalf("Esc after A->B->B did not return to B: open=%t anchorB=%t triggerA=%t",
						st.IsOpen(), tt.Focused("Anchor B"), tt.Focused("Trigger A"))
				}
			})
		})
	}
}

func TestRelayExitsCleanlyWhenHostTakesPageFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			t.Run("onconfirm_dest_focus_then_dialog", func(t *testing.T) {
				var st floatingpanel.State
				var destEl ui.Element
				dlgOpen := ui.NewSignal(false)
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
						})
						destEl = ui.Button("Destination")
					})
					floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							destEl.Focus()
							dlgOpen.Set(true)
							return nil
						},
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm step"),
					}, func() {
						ui.Text("Review")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if !dlgOpen.Peek() || !tt.Focused("Done") {
					t.Fatalf("Dialog did not take focus: open=%t focused=%t", dlgOpen.Peek(), tt.Focused("Done"))
				}

				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if !tt.Focused("Destination") || tt.Focused("Open first") {
					t.Fatalf("closing Dialog did not keep host Destination focus: dest=%t trigger=%t",
						tt.Focused("Destination"), tt.Focused("Open first"))
				}

				// Reopening and closing afterward must work cleanly.
				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if !tt.Focused("Open first") {
					t.Fatal("reopen/close cycle after host focus takeover failed")
				}
			})

			t.Run("dialog_done_dest_focus_before_close", func(t *testing.T) {
				var st floatingpanel.State
				var destEl ui.Element
				dlgOpen := ui.NewSignal(false)
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
						})
						destEl = ui.Button("Destination")
					})
					floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							dlgOpen.Set(true)
							return nil
						},
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{
						Title: prop.Str("Confirm step"),
					}, func() {
						ui.Text("Review")
					}, func() {
						ui.Button("Done").AutoFocus().OnClick(func() {
							destEl.Focus()
							dlgOpen.Set(false)
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if !tt.Focused("Destination") || tt.Focused("Open first") {
					t.Fatalf("Dialog Done dest.Focus() did not hold: dest=%t trigger=%t",
						tt.Focused("Destination"), tt.Focused("Open first"))
				}
			})

			t.Run("second_panel_dest_focus_before_dismiss", func(t *testing.T) {
				var first, second floatingpanel.State
				var destEl ui.Element
				src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
						floatingpanel.Trigger(&first, "Open first", floatingpanel.TriggerOptions{
							OnOpen: func() { first.OpenDraft(first.Anchor(), src) },
						})
						destEl = ui.Button("Destination")
					})
					floatingpanel.TextPanel(&first, constSource(src), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
						Label:            prop.Str("Item name"),
						ConfirmUnchanged: true,
						OnConfirm: func(floatingpanel.Change) error {
							second.Open(nil)
							return nil
						},
					})
					floatingpanel.Panel(&second, floatingpanel.PanelOptions{
						Title: prop.Str("Second"),
					}, func() {
						ui.Button("Finish").AutoFocus().OnClick(func() {
							destEl.Focus()
							second.Dismiss()
						})
					}, nil)
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
				tt.SetLocale("en")

				if err := tt.Click("Open first"); err != nil {
					t.Fatal(err)
				}
				if !mc.reduced {
					tt.Advance(300 * time.Millisecond)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				if err := tt.Click("Finish"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				settleClosedPanel(t, tt, mc.reduced)
				if second.IsOpen() || !tt.Focused("Destination") || tt.Focused("Open first") {
					t.Fatalf("second panel dest.Focus() before Dismiss did not hold: secondOpen=%t dest=%t trigger=%t",
						second.IsOpen(), tt.Focused("Destination"), tt.Focused("Open first"))
				}
			})
		})
	}
}

func TestOnConfirmFlushedNextLayerReturnsFocusToOriginTrigger(t *testing.T) {
	submitModes := []struct {
		name      string
		clickSave bool
	}{
		{name: "enter", clickSave: false},
		{name: "save_click", clickSave: true},
	}

	submitConfirm := func(t *testing.T, tt *testkit.Harness, clickSave bool) {
		t.Helper()
		if clickSave {
			if err := tt.Click("Save"); err != nil {
				t.Fatal(err)
			}
		} else {
			tt.Key(0, ui.KeyEnter)
		}
		tt.Frame()
	}

	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, sm := range submitModes {
				t.Run(sm.name, func(t *testing.T) {
					t.Run("next_dialog_flushed", func(t *testing.T) {
						var st floatingpanel.State
						dlgOpen := ui.NewSignal(false)
						src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

						tt := testkit.New(t, func() {
							ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
								floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
									OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
								})
							})
							floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
								PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
								Label:            prop.Str("Item name"),
								ConfirmUnchanged: true,
								OnConfirm: func(floatingpanel.Change) error {
									dlgOpen.Set(true)
									ui.Flush()
									return nil
								},
							})
							surface.Dialog(dlgOpen, surface.DialogOptions{
								Title: prop.Str("Confirm step"),
							}, func() {
								ui.Text("Review")
							}, func() {
								ui.Button("Done").AutoFocus().OnClick(func() {
									dlgOpen.Set(false)
								})
							}, nil)
						}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
						tt.SetLocale("en")

						if err := tt.Click("Open first"); err != nil {
							t.Fatal(err)
						}
						if !mc.reduced {
							tt.Advance(300 * time.Millisecond)
						}
						submitConfirm(t, tt, sm.clickSave)
						tt.Advance(400 * time.Millisecond)
						if st.IsOpen() || !dlgOpen.Peek() || !tt.Focused("Done") {
							t.Fatalf("flushed Dialog did not take focus: panelOpen=%t dlgOpen=%t done=%t",
								st.IsOpen(), dlgOpen.Peek(), tt.Focused("Done"))
						}

						if err := tt.Click("Done"); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						settleClosedPanel(t, tt, mc.reduced)
						if dlgOpen.Peek() || !tt.Focused("Open first") {
							t.Fatalf("closing flushed Dialog dropped focus: dlgOpen=%t trigger=%t",
								dlgOpen.Peek(), tt.Focused("Open first"))
						}

						if err := tt.Click("Open first"); err != nil {
							t.Fatal(err)
						}
						if !mc.reduced {
							tt.Advance(300 * time.Millisecond)
						}
						tt.Key(0, ui.KeyEscape)
						tt.Frame()
						settleClosedPanel(t, tt, mc.reduced)
						if !tt.Focused("Open first") {
							t.Fatal("reopen/close cycle after flushed Dialog relay failed")
						}
					})

					t.Run("next_panel_flushed", func(t *testing.T) {
						var first, second floatingpanel.State
						src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

						tt := testkit.New(t, func() {
							ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
								floatingpanel.Trigger(&first, "Open first", floatingpanel.TriggerOptions{
									OnOpen: func() { first.OpenDraft(first.Anchor(), src) },
								})
							})
							floatingpanel.TextPanel(&first, constSource(src), floatingpanel.TextPanelOptions{
								PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
								Label:            prop.Str("Item name"),
								ConfirmUnchanged: true,
								OnConfirm: func(floatingpanel.Change) error {
									second.Open(nil)
									ui.Flush()
									return nil
								},
							})
							floatingpanel.Panel(&second, floatingpanel.PanelOptions{
								Title: prop.Str("Second"),
							}, func() {
								ui.Button("Second action").AutoFocus()
							}, nil)
						}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
						tt.SetLocale("en")

						if err := tt.Click("Open first"); err != nil {
							t.Fatal(err)
						}
						if !mc.reduced {
							tt.Advance(300 * time.Millisecond)
						}
						submitConfirm(t, tt, sm.clickSave)
						tt.Advance(400 * time.Millisecond)
						if first.IsOpen() || !second.IsOpen() || !tt.Focused("Second action") {
							t.Fatalf("flushed second panel did not take focus: firstOpen=%t secondOpen=%t secondFocused=%t",
								first.IsOpen(), second.IsOpen(), tt.Focused("Second action"))
						}

						tt.Key(0, ui.KeyEscape)
						tt.Frame()
						settleClosedPanel(t, tt, mc.reduced)
						if second.IsOpen() || !tt.Focused("Open first") {
							t.Fatalf("closing flushed second panel dropped focus: secondOpen=%t trigger=%t",
								second.IsOpen(), tt.Focused("Open first"))
						}
					})

					t.Run("next_dialog_flushed_dest_focus_before_close", func(t *testing.T) {
						var st floatingpanel.State
						var destEl ui.Element
						dlgOpen := ui.NewSignal(false)
						src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

						tt := testkit.New(t, func() {
							ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
								floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
									OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
								})
								destEl = ui.Button("Destination")
							})
							floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
								PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
								Label:            prop.Str("Item name"),
								ConfirmUnchanged: true,
								OnConfirm: func(floatingpanel.Change) error {
									dlgOpen.Set(true)
									ui.Flush()
									return nil
								},
							})
							surface.Dialog(dlgOpen, surface.DialogOptions{
								Title: prop.Str("Confirm step"),
							}, func() {
								ui.Text("Review")
							}, func() {
								ui.Button("Done").AutoFocus().OnClick(func() {
									destEl.Focus()
									dlgOpen.Set(false)
								})
							}, nil)
						}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
						tt.SetLocale("en")

						if err := tt.Click("Open first"); err != nil {
							t.Fatal(err)
						}
						if !mc.reduced {
							tt.Advance(300 * time.Millisecond)
						}
						submitConfirm(t, tt, sm.clickSave)
						tt.Advance(400 * time.Millisecond)
						if err := tt.Click("Done"); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						settleClosedPanel(t, tt, mc.reduced)
						if dlgOpen.Peek() || !tt.Focused("Destination") || tt.Focused("Open first") {
							t.Fatalf("flushed Dialog Done dest.Focus() did not hold: dlgOpen=%t dest=%t trigger=%t",
								dlgOpen.Peek(), tt.Focused("Destination"), tt.Focused("Open first"))
						}
					})

					t.Run("onconfirm_dest_focus_then_flushed_dialog", func(t *testing.T) {
						var st floatingpanel.State
						var destEl ui.Element
						dlgOpen := ui.NewSignal(false)
						src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

						tt := testkit.New(t, func() {
							ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
								floatingpanel.Trigger(&st, "Open first", floatingpanel.TriggerOptions{
									OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
								})
								destEl = ui.Button("Destination")
							})
							floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
								PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("First")},
								Label:            prop.Str("Item name"),
								ConfirmUnchanged: true,
								OnConfirm: func(floatingpanel.Change) error {
									destEl.Focus()
									dlgOpen.Set(true)
									ui.Flush()
									return nil
								},
							})
							surface.Dialog(dlgOpen, surface.DialogOptions{
								Title: prop.Str("Confirm step"),
							}, func() {
								ui.Text("Review")
							}, func() {
								ui.Button("Done").AutoFocus().OnClick(func() {
									dlgOpen.Set(false)
								})
							}, nil)
						}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
						tt.SetLocale("en")

						if err := tt.Click("Open first"); err != nil {
							t.Fatal(err)
						}
						if !mc.reduced {
							tt.Advance(300 * time.Millisecond)
						}
						submitConfirm(t, tt, sm.clickSave)
						tt.Advance(400 * time.Millisecond)
						if err := tt.Click("Done"); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						settleClosedPanel(t, tt, mc.reduced)
						if dlgOpen.Peek() || !tt.Focused("Destination") || tt.Focused("Open first") {
							t.Fatalf("dest.Focus() before flushed Dialog did not hold: dlgOpen=%t dest=%t trigger=%t",
								dlgOpen.Peek(), tt.Focused("Destination"), tt.Focused("Open first"))
						}
					})
				})
			}
		})
	}
}

func TestKeepFocusTriggerUnmountDuringRelayUsesFallbackFocus(t *testing.T) {
	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, flushInConfirm := range []bool{false, true} {
				suffix := "batched"
				if flushInConfirm {
					suffix = "flushed"
				}
				t.Run("next_dialog_"+suffix, func(t *testing.T) {
					var st floatingpanel.State
					var fallback floatingpanel.Anchor
					showTrig := ui.NewSignal(true)
					dlgOpen := ui.NewSignal(false)
					src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							ui.Button("Destination")
							ui.Show(showTrig.Get, func() {
								floatingpanel.Trigger(&st, "KeepFocus A", floatingpanel.TriggerOptions{
									OnOpen: func() { st.OpenDraft(st.Anchor(), src) },
								}).KeepFocus()
							})
							fallback.Bind(ui.Button("Fallback"))
						})
						floatingpanel.TextPanel(&st, constSource(src), floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title:         prop.Str("First"),
								FallbackFocus: &fallback,
							},
							Label:            prop.Str("Item name"),
							ConfirmUnchanged: true,
							OnConfirm: func(floatingpanel.Change) error {
								dlgOpen.Set(true)
								if flushInConfirm {
									ui.Flush()
								}
								return nil
							},
						})
						surface.Dialog(dlgOpen, surface.DialogOptions{
							Title: prop.Str("Confirm step"),
						}, func() {
							ui.Text("Review")
						}, func() {
							ui.Button("Done").AutoFocus().OnClick(func() {
								dlgOpen.Set(false)
							})
						}, nil)
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					tt.MustFocus("Destination")
					tt.Frame()
					if err := tt.Click("KeepFocus A"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					tt.Advance(400 * time.Millisecond)
					if st.IsOpen() || !dlgOpen.Peek() || !tt.Focused("Done") {
						t.Fatalf("Dialog did not take focus: panelOpen=%t dlgOpen=%t done=%t",
							st.IsOpen(), dlgOpen.Peek(), tt.Focused("Done"))
					}

					showTrig.Set(false)
					tt.Frame()

					if err := tt.Click("Done"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					settleClosedPanel(t, tt, mc.reduced)
					if dlgOpen.Peek() || !tt.Focused("Fallback") || tt.Focused("Destination") {
						t.Fatalf("unmounting KeepFocus trigger during Dialog relay skipped FallbackFocus: dlgOpen=%t fallback=%t dest=%t",
							dlgOpen.Peek(), tt.Focused("Fallback"), tt.Focused("Destination"))
					}
				})

				t.Run("next_panel_"+suffix, func(t *testing.T) {
					var first, second floatingpanel.State
					var fallback floatingpanel.Anchor
					showTrig := ui.NewSignal(true)
					src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}

					tt := testkit.New(t, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							ui.Button("Destination")
							ui.Show(showTrig.Get, func() {
								floatingpanel.Trigger(&first, "KeepFocus A", floatingpanel.TriggerOptions{
									OnOpen: func() { first.OpenDraft(first.Anchor(), src) },
								}).KeepFocus()
							})
							fallback.Bind(ui.Button("Fallback"))
						})
						floatingpanel.TextPanel(&first, constSource(src), floatingpanel.TextPanelOptions{
							PanelOptions: floatingpanel.PanelOptions{
								Title:         prop.Str("First"),
								FallbackFocus: &fallback,
							},
							Label:            prop.Str("Item name"),
							ConfirmUnchanged: true,
							OnConfirm: func(floatingpanel.Change) error {
								second.Open(nil)
								if flushInConfirm {
									ui.Flush()
								}
								return nil
							},
						})
						floatingpanel.Panel(&second, floatingpanel.PanelOptions{
							Title: prop.Str("Second"),
						}, func() {
							ui.Button("Second action").AutoFocus()
						}, nil)
					}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
					tt.SetLocale("en")

					tt.MustFocus("Destination")
					tt.Frame()
					if err := tt.Click("KeepFocus A"); err != nil {
						t.Fatal(err)
					}
					if !mc.reduced {
						tt.Advance(300 * time.Millisecond)
					}
					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					tt.Advance(400 * time.Millisecond)
					if first.IsOpen() || !second.IsOpen() || !tt.Focused("Second action") {
						t.Fatalf("second panel did not take focus: firstOpen=%t secondOpen=%t secondFocused=%t",
							first.IsOpen(), second.IsOpen(), tt.Focused("Second action"))
					}

					showTrig.Set(false)
					tt.Frame()

					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					settleClosedPanel(t, tt, mc.reduced)
					if second.IsOpen() || !tt.Focused("Fallback") || tt.Focused("Destination") {
						t.Fatalf("unmounting KeepFocus trigger during Panel relay skipped FallbackFocus: secondOpen=%t fallback=%t dest=%t",
							second.IsOpen(), tt.Focused("Fallback"), tt.Focused("Destination"))
					}
				})
			}
		})
	}
}

func TestOwnerHideDuringRelayCancelsRelayAndReleasesLayers(t *testing.T) {
	submitModes := []struct {
		name      string
		clickSave bool
	}{
		{name: "enter", clickSave: false},
		{name: "save_click", clickSave: true},
	}
	hideTargets := []struct {
		name       string
		hideParent bool
	}{
		{name: "hide_self", hideParent: false},
		{name: "hide_parent", hideParent: true},
	}
	nextLayers := []struct {
		name   string
		dialog bool
	}{
		{name: "next_dialog", dialog: true},
		{name: "next_panel", dialog: false},
	}

	for _, mc := range motionCases() {
		t.Run(mc.name, func(t *testing.T) {
			for _, sm := range submitModes {
				t.Run(sm.name, func(t *testing.T) {
					for _, ht := range hideTargets {
						t.Run(ht.name, func(t *testing.T) {
							for _, nl := range nextLayers {
								t.Run(nl.name, func(t *testing.T) {
									for _, flushInConfirm := range []bool{true, false} {
										mode := "batched"
										if flushInConfirm {
											mode = "flushed"
										}
										t.Run(mode, func(t *testing.T) {
											var first, second floatingpanel.State
											hideSig := ui.NewSignal(false)
											dlgOpen := ui.NewSignal(false)
											src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Alpha"}
											var parkedDlg ui.Element
											leaveCount := 0

											mountFirst := func() ui.Element {
												return floatingpanel.TextPanel(&first, constSource(src), floatingpanel.TextPanelOptions{
													PanelOptions: floatingpanel.PanelOptions{
														Title: prop.Str("First"),
														Configure: func(dlg ui.Element) {
															parkedDlg = dlg
															dlg.OnFocusLeave(func() {
																leaveCount++
															})
														},
													},
													Label:            prop.Str("Item name"),
													ConfirmUnchanged: true,
													OnConfirm: func(floatingpanel.Change) error {
														if nl.dialog {
															dlgOpen.Set(true)
														} else {
															second.Open(nil)
														}
														if flushInConfirm {
															ui.Flush()
														}
														return nil
													},
												})
											}

											tt := testkit.New(t, func() {
												ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
													floatingpanel.Trigger(&first, "Open first", floatingpanel.TriggerOptions{
														OnOpen: func() { first.OpenDraft(first.Anchor(), src) },
													})
													ui.Button("Outside")
												})
												if ht.hideParent {
													ui.Column().Hidden(hideSig.Get).Children(func() {
														mountFirst()
													})
												} else {
													mountFirst().Hidden(hideSig.Get)
												}
												if nl.dialog {
													surface.Dialog(dlgOpen, surface.DialogOptions{
														Title: prop.Str("Confirm step"),
													}, func() {
														ui.Text("Review")
													}, func() {
														ui.Button("Done").AutoFocus().OnClick(func() {
															dlgOpen.Set(false)
														})
													}, nil)
												} else {
													floatingpanel.Panel(&second, floatingpanel.PanelOptions{
														Title: prop.Str("Second"),
													}, func() {
														ui.Button("Second action").AutoFocus()
													}, nil)
												}
											}, testkit.WithSize(640, 400), testkit.WithReduceMotion(mc.reduced))
											tt.SetLocale("en")

											if err := tt.Click("Open first"); err != nil {
												t.Fatal(err)
											}
											if !mc.reduced {
												tt.Advance(300 * time.Millisecond)
											}
											if !parkedDlg.Valid() {
												t.Fatal("first panel dialog handle not captured on open")
											}
											if sm.clickSave {
												if err := tt.Click("Save"); err != nil {
													t.Fatal(err)
												}
											} else {
												tt.Key(0, ui.KeyEnter)
											}
											tt.Frame()
											tt.Advance(400 * time.Millisecond)
											if nl.dialog {
												if !dlgOpen.Peek() || !tt.Focused("Done") {
													t.Fatalf("Dialog did not take focus: open=%t done=%t", dlgOpen.Peek(), tt.Focused("Done"))
												}
											} else {
												if !second.IsOpen() || !tt.Focused("Second action") {
													t.Fatalf("second panel did not take focus: open=%t focused=%t", second.IsOpen(), tt.Focused("Second action"))
												}
											}

											// Hide owner or parent container while the successor overlay is active.
											hideSig.Set(true)
											tt.Frame()
											tt.Advance(500 * time.Millisecond)
											if parkedDlg.Valid() {
												t.Fatalf("parked dialog remained mounted after hiding owner/parent")
											}
											leavesAfterHide := leaveCount

											if nl.dialog {
												if err := tt.Click("Done"); err != nil {
													t.Fatal(err)
												}
											} else {
												tt.Key(0, ui.KeyEscape)
											}
											tt.Frame()
											settleClosedPanel(t, tt, mc.reduced)

											// Restore visibility and navigate with Shift+Tab / Tab; closed panel must stay torn down.
											hideSig.Set(false)
											tt.Frame()
											tt.Advance(500 * time.Millisecond)
											tt.Key(ui.Shift, ui.KeyTab)
											tt.Frame()
											tt.Key(0, ui.KeyTab)
											tt.Frame()

											if parkedDlg.Valid() {
												t.Fatalf("parked dialog still valid after restore and Shift+Tab")
											}
											if tt.Focused("Item name") {
												t.Fatalf("Tab navigation re-entered closed panel editor")
											}
											if leaveCount != leavesAfterHide {
												t.Fatalf("closed panel OnFocusLeave fired again after restore: before=%d after=%d",
													leavesAfterHide, leaveCount)
											}
											if tt.MotionPending() {
												t.Fatalf("pending motion left after relay abort: anim=%t req=%t timers=%d",
													tt.Animating(), tt.FrameRequested(), tt.Timers())
											}
										})
									}
								})
							}
						})
					}
				})
			}
		})
	}
}
