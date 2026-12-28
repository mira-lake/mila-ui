package floatingpanel_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPanelEscapeBelongsToTheVisibleSession(t *testing.T) {
	for _, replace := range []bool{false, true} {
		var first, second floatingpanel.State
		stateSig := ui.NewSignal(&first)
		first.Open(nil)
		closes := 0
		tt := testkit.New(t, func() {
			ui.DynamicOn(stateSig.Get, func(st *floatingpanel.State) {
				floatingpanel.Panel(st, floatingpanel.PanelOptions{
					Title:   prop.Str("Editor"),
					OnClose: func() { closes++ },
				}, func() { ui.Button("Inside").AutoFocus() }, nil).Key("panel")
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		if replace {
			second.Open(nil)
			stateSig.Set(&second)
		} else {
			first.Open(nil)
		}
		tt.Key(0, ui.KeyEscape)
		wantCloses := 0
		if replace {
			wantCloses = 1
		}
		cur := stateSig.Peek()
		if !cur.IsOpen() || closes != wantCloses || !tt.Focused("Inside") {
			t.Fatalf("replace=%t: stale Escape left open=%t closes=%d focused=%t", replace, cur.IsOpen(), closes, tt.Focused("Inside"))
		}
		tt.Key(0, ui.KeyEscape)
		if cur.IsOpen() || closes != wantCloses+1 {
			t.Fatalf("replace=%t: fresh Escape left open=%t closes=%d", replace, cur.IsOpen(), closes)
		}
	}
}

func TestHeldTriggerDiscardsReboundTarget(t *testing.T) {
	for _, change := range []string{"state", "anchor", "switch back"} {
		t.Run(change, func(t *testing.T) {
			var first, second floatingpanel.State
			var a, b floatingpanel.Anchor
			stateSig := ui.NewSignal(&first)
			anchorSig := ui.NewSignal(&a)
			opens := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(func() [2]any {
					return [2]any{stateSig.Get(), anchorSig.Get()}
				}, func(pair [2]any) {
					st := pair[0].(*floatingpanel.State)
					anc := pair[1].(*floatingpanel.Anchor)
					floatingpanel.Trigger(st, "Open", floatingpanel.TriggerOptions{
						Anchor: anc,
						OnOpen: func() { opens++; st.Open(anc) },
					}).Key("trigger")
					floatingpanel.Panel(st, floatingpanel.PanelOptions{
						Title: prop.Str("Editor"),
					}, nil, nil).Key("panel")
				})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
			release := pressAction(t, tt, "Open")
			if change == "anchor" {
				anchorSig.Set(&b)
			} else {
				stateSig.Set(&second)
			}
			if change == "switch back" {
				tt.Frame()
				stateSig.Set(&first)
			}
			release()
			if opens != 0 || first.IsOpen() || second.IsOpen() {
				t.Fatal("release opened a rebound trigger")
			}
			if err := tt.Click("Open"); err != nil || opens != 1 || !stateSig.Peek().IsOpen() {
				t.Fatalf("fresh click: err=%v opens=%d open=%t", err, opens, stateSig.Peek().IsOpen())
			}
		})
	}
}

func TestFreshOpenDraftWaitsForCurrentSource(t *testing.T) {
	for _, previouslyBound := range []bool{false, true} {
		name := "first binding"
		if previouslyBound {
			name = "new source after previous binding"
		}
		t.Run(name, func(t *testing.T) {
			var state floatingpanel.State
			source := floatingpanel.Source{ID: "next", Revision: 1, Value: "Host value"}
			if previouslyBound {
				state.OpenDraft(nil, floatingpanel.Source{ID: "previous", Revision: 1, Value: "Previous value"})
				state.SetDraft("Previous unsaved")
				state.SetError("Previous error")
				state.Dismiss()
			}
			state.Open(nil)
			if state.Source() != (floatingpanel.Source{}) || state.Draft() != "" || state.Error() != "" {
				t.Errorf("fresh Open leaked prior session state: source=%+v draft=%q err=%q", state.Source(), state.Draft(), state.Error())
			}
			if token := state.DraftToken(); token.Valid() {
				t.Error("Open exposed a token for a source that has not been bound to this session")
			}
			if state.ReplaceDraft("previous", "Stale helper") {
				t.Error("fresh Open accepted a replacement for the previous source")
			}
			state.SetDraft("Pre-filled draft")
			tt := testkit.New(t, func() {
				floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{Title: prop.Str("Edit")},
					Label:        prop.Str("Name"),
				})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
			if !state.IsOpen() || state.Draft() != "Pre-filled draft" || state.Source() != source {
				t.Fatalf("fresh TextPanel should bind the new source and keep SetDraft: open=%v draft=%q source=%+v", state.IsOpen(), state.Draft(), state.Source())
			}
			token := state.DraftToken()
			if !token.Valid() || !state.ReplaceDraftForToken(token, "Fresh helper") {
				t.Fatal("bound session did not issue a usable draft token")
			}
			tt.Frame()
			if state.Draft() != "Fresh helper" {
				t.Fatalf("matching token update was lost: %q", state.Draft())
			}
		})
	}
}

func TestPanelCloseNotificationSurvivesReopenBetweenBuilds(t *testing.T) {
	var state floatingpanel.State
	closed := 0
	tt := testkit.New(t, func() {
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{
			Title:   prop.Str("Editor"),
			OnClose: func() { closed++ },
		}, func() { ui.Button("Inside").AutoFocus() }, nil)
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	state.Open(nil)
	tt.Frame()
	state.Dismiss()
	state.Open(nil)
	tt.Frame()
	if closed != 1 || !state.IsOpen() || !tt.Focused("Inside") {
		t.Fatalf("close followed by reopen: close callbacks=%d open=%v focus inside=%v", closed, state.IsOpen(), tt.Focused("Inside"))
	}
	tt.Key(0, ui.KeyEscape)
	if closed != 2 || state.IsOpen() {
		t.Fatalf("second session: close callbacks=%d open=%v", closed, state.IsOpen())
	}
}

func TestPanelReturnsFocusWhenAnchorIsDisabled(t *testing.T) {
	var state floatingpanel.State
	var anchor, fallback floatingpanel.Anchor
	disabled := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		floatingpanel.Trigger(&state, "Open", floatingpanel.TriggerOptions{Anchor: &anchor}).Key("anchor").Disabled(disabled)
		fallback.Bind(ui.Button("Fallback").Key("fallback"))
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{
			Title:         prop.Str("Editor"),
			FallbackFocus: &fallback,
		}, func() { ui.Button("Inside").AutoFocus() }, nil).Key("editor")
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.IsOpen() || !tt.Focused("Fallback") {
		t.Fatalf("disabled anchor blocked fallback focus: open=%v fallback focus=%v", state.IsOpen(), tt.Focused("Fallback"))
	}
	disabled.Set(false)
	tt.Frame()
	if !tt.Focused("Fallback") {
		t.Fatal("re-enabled anchor stole focus")
	}
}

func TestPanelAnchorsToInlineStartAndEndInRTL(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement floatingpanel.Placement
	}{
		{"below", floatingpanel.PlacementBelow},
		{"end", floatingpanel.PlacementEnd},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state floatingpanel.State
			var anchor floatingpanel.Anchor
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					anchor.Bind(ui.Button("Open").Style(s.Position(s.Absolute), s.Left(360), s.Top(28), s.Width(100), s.Height(34)))
					floatingpanel.Panel(&state, floatingpanel.PanelOptions{
						Title:     prop.Str("Editor"),
						Width:     220,
						Placement: tc.placement,
					}, func() { ui.Text("Contents") }, nil)
				})
			}, testkit.WithSize(860, 400), testkit.WithReduceMotion(true))
			tt.SetDirection(ui.RightToLeft)
			a, ok := tt.AccessNamed("Open")
			if !ok {
				t.Fatal("missing opener before mounting the modal")
			}
			state.Open(&anchor)
			tt.Frame()
			p, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
			if tc.placement == floatingpanel.PlacementBelow {
				if !ok || p.Bounds.X+p.Bounds.W != a.Bounds.X+a.Bounds.W {
					t.Errorf("below placement should align inline-start edges in RTL: panel=%+v anchor=%+v", p.Bounds, a.Bounds)
				}
			} else {
				if !ok || p.Bounds.X+p.Bounds.W > a.Bounds.X-7 {
					t.Errorf("trailing placement should use the left side in RTL: panel=%+v anchor=%+v", p.Bounds, a.Bounds)
				}
			}
		})
	}
}

func TestTextPanelFooterRemainsReachableDuringNarrowResize(t *testing.T) {
	f, tt := newRenameFixture(t, false)
	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(118, 290)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Rename session")
	if !ok || dialog.Bounds.X < 11.5 || dialog.Bounds.X+dialog.Bounds.W > 106.5 {
		t.Fatalf("dialog did not fit the resized window: %+v", dialog)
	}
	for _, label := range []string{"Save", "Cancel"} {
		btn, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || btn.Offscreen || btn.Bounds.X < dialog.Bounds.X || btn.Bounds.X+btn.Bounds.W > dialog.Bounds.X+dialog.Bounds.W {
			t.Errorf("%s clipped by resized dialog: button=%+v dialog=%+v", label, btn.Bounds, dialog.Bounds)
		}
	}
	if err := tt.Click("Cancel"); err != nil || f.state.IsOpen() {
		t.Fatalf("resized Cancel did not close panel: click error=%v open=%v", err, f.state.IsOpen())
	}
}

func TestTextPanelKeepsDraftWhenResizeMovesAnchorOutsideWindow(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	source := floatingpanel.Source{ID: "note", Revision: 1, Value: "Original"}
	var changes []floatingpanel.Change
	tt := testkit.New(t, func() {
		c := ui.Current()
		winSz := c.Size()
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Width(160),
			s.Height(80),
			s.Dynamic(func() s.Attr {
				top := float32(60)
				if winSz.Get().Width < 400 {
					top = 340
				}
				return s.Top(top)
			}),
		).Children(func() {
			anchor.Bind(ui.Box().Style(s.Width(80), s.Height(24)))
			floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{Title: prop.Str("Edit")},
				Label:        prop.Str("Name"),
				OnConfirm:    func(ch floatingpanel.Change) error { changes = append(changes, ch); return nil },
			})
		})
	}, testkit.WithSize(600, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	state.OpenDraft(&anchor, source)
	tt.Frame()
	tt.Type("Pending")
	tt.Resize(360, 300)
	if !state.IsOpen() || state.Draft() != "Pending" || !tt.Focused("Name") {
		t.Fatalf("responsive layout interrupted the edit on resize: open=%v draft=%q focused=%v", state.IsOpen(), state.Draft(), tt.Focused("Name"))
	}
	tt.Type(" edit")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	want := floatingpanel.Change{ID: source.ID, Revision: source.Revision, Value: "Pending edit"}
	if state.IsOpen() || len(changes) != 1 || changes[0] != want {
		t.Fatalf("resized editor: open=%t changes=%+v, want %+v", state.IsOpen(), changes, want)
	}
}

func TestReopenedPanelDoesNotReuseUnmountedAnchorBounds(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted.Get, func() {
				anchor.Bind(ui.Button("Open").Style(s.Position(s.Absolute), s.Left(28), s.Top(36), s.Width(100), s.Height(34)))
			})
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title: prop.Str("Editor"),
				Width: 220,
			}, func() { ui.Text("Contents") }, nil).Key("panel")
		})
	}, testkit.WithSize(600, 400), testkit.WithReduceMotion(true))
	state.Open(&anchor)
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || first.Bounds.X != 28 {
		t.Fatalf("setup: panel is not aligned to anchor: %+v", first)
	}
	state.Dismiss()
	mounted.Set(false)
	tt.Frame()
	state.Open(&anchor)
	tt.Frame()
	reopened, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || reopened.Bounds.X != 190 {
		t.Fatalf("fresh session reused a vanished anchor's geometry: %+v", reopened)
	}
}

func TestPanelStaysWithinTinyViewport(t *testing.T) {
	var state floatingpanel.State
	state.Open(nil)
	tt := testkit.New(t, func() {
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{Title: prop.Str("Editor")}, nil, nil)
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	tt.Resize(20, 200)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || panel.Bounds.W <= 0 || panel.Bounds.X < 0 || panel.Bounds.X+panel.Bounds.W > 20 {
		t.Fatalf("panel overflowed tiny viewport: %+v", panel)
	}
}

func TestPanelDropsExitWhileHiddenAndRetainsOpenDraft(t *testing.T) {
	f, tt := newRenameFixture(t, false)
	f.reduceMotion.Set(false)
	tt.Frame()
	if err := tt.Click("Rename session"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Unsaved edit")
	tt.SetWindowHidden(true)
	if !f.state.IsOpen() || f.state.Draft() != "Unsaved edit" {
		t.Fatalf("hiding changed the open draft: open=%v draft=%q", f.state.IsOpen(), f.state.Draft())
	}
	f.state.Dismiss()
	tt.Frame()
	tt.SetWindowHidden(false)
	if tt.HasText("Atlas Workspace") || f.closedCount != 1 {
		t.Fatalf("showing the window resumed the already hidden exit: closes=%d texts=%v", f.closedCount, tt.Texts())
	}
}

func TestPanelPlacementRechecksHeightAndFollowsAnchorMovement(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	bodyHeight := ui.NewSignal(float32(130))
	anchorX := ui.NewSignal(float32(28))
	anchorY := ui.NewSignal(float32(230))
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			anchor.Bind(ui.Button("Open").Style(
				s.Position(s.Absolute),
				s.Width(100),
				s.Height(34),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Left(anchorX.Get()), s.Top(anchorY.Get()))
				}),
			))
			floatingpanel.Panel(&state, floatingpanel.PanelOptions{
				Title:     prop.Str("Editor"),
				Placement: floatingpanel.PlacementBelow,
			}, func() {
				ui.Box().Style(s.Dynamic(func() s.Attr { return s.Height(bodyHeight.Get()) }))
			}, nil).Key("panel")
		})
	}, testkit.WithSize(640, 450), testkit.WithReduceMotion(true))
	state.Open(&anchor)
	tt.Frame()
	tt.Frame()
	top, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || top.Bounds.Y+top.Bounds.H >= 230 {
		t.Fatalf("setup: tall panel should be above the trigger: %+v", top)
	}
	bodyHeight.Set(24)
	tt.Frame()
	tt.Frame()
	below, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || below.Bounds.Y < 264 {
		t.Errorf("shortened panel did not return to preferred position below anchor: %+v", below)
	}
	anchorX.Set(180)
	tt.Frame()
	tt.Frame()
	movedX, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || movedX.Bounds.X != 180 {
		t.Errorf("panel did not follow horizontally moved anchor: %+v", movedX)
	}
	// Pure vertical Y movement (no X or size change) must also follow cleanly.
	anchorY.Set(80)
	tt.Frame()
	tt.Frame()
	movedY, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
	if !ok || movedY.Bounds.Y >= movedX.Bounds.Y-100 {
		t.Errorf("panel did not follow pure vertical Y anchor movement: before=%+v after=%+v", movedX.Bounds, movedY.Bounds)
	}
}

func TestDroppingPanelBindingRetiresOpenSessionOnce(t *testing.T) {
	var editor floatingpanel.State
	stateSig := ui.NewSignal(&editor)
	editor.Open(nil)
	closes := 0
	tt := testkit.New(t, func() {
		ui.DynamicOn(stateSig.Get, func(st *floatingpanel.State) {
			floatingpanel.Panel(st, floatingpanel.PanelOptions{
				Title:   prop.Str("Editor"),
				OnClose: func() { closes++ },
			}, func() { ui.Button("Inside").AutoFocus() }, nil).Key("panel")
		})
	}, testkit.WithSize(480, 320))
	if !tt.Focused("Inside") {
		t.Fatal("editor was not focused")
	}
	stateSig.Set(nil)
	tt.Frame()
	tt.Frame()
	if editor.IsOpen() || closes != 1 || tt.Focused("Inside") {
		t.Fatalf("retired session open=%v closes=%d", editor.IsOpen(), closes)
	}
}

func TestTextPanelRestoresEditorFocusAndSelectionAfterWindowHidden(t *testing.T) {
	t.Run("single-line confirms on Enter with close button shown", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
		var changes []floatingpanel.Change
		closes := 0
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Rename"),
					ShowCloseButton: true,
					OnClose:         func() { closes++ },
				},
				Label: prop.Str("Session name"),
				OnConfirm: func(ch floatingpanel.Change) error {
					changes = append(changes, ch)
					return nil
				},
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		if !tt.Focused("Session name") {
			t.Fatal("editor did not receive initial focus")
		}
		tt.Type("Edited title")

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()

		if !state.IsOpen() || state.Draft() != "Edited title" || !tt.Focused("Session name") {
			t.Fatalf("after window restore: open=%t draft=%q focused=%t", state.IsOpen(), state.Draft(), tt.Focused("Session name"))
		}
		tt.Key(0, ui.KeyEnter)
		if state.IsOpen() || closes != 1 || len(changes) != 1 || changes[0].Value != "Edited title" {
			t.Fatalf("Enter after restore: open=%t closes=%d changes=%+v", state.IsOpen(), closes, changes)
		}
	})

	t.Run("preserves caret position across window hide and restore", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Rename"),
					ShowCloseButton: true,
				},
				Label: prop.Str("Session name"),
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		tt.Type("abcdef")
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyLeft)

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()

		if !tt.Focused("Session name") {
			t.Fatal("editor lost focus after window restore")
		}
		tt.Type("XY")
		if state.Draft() != "abcdXYef" {
			t.Fatalf("caret position was not preserved across window restore: draft=%q, want %q", state.Draft(), "abcdXYef")
		}
	})

	t.Run("does not steal focus from auxiliary button focused before hide", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Rename"),
					ShowCloseButton: true,
				},
				Label: prop.Str("Session name"),
				Actions: func() {
					ui.Button("Helper")
				},
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		tt.MustFocus("Helper")
		tt.Frame()
		if tt.Focused("Session name") {
			t.Fatal("setup: focus should have moved to Helper")
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()

		if tt.Focused("Session name") {
			t.Fatal("editor stole focus after window restore when auxiliary button was focused")
		}
	})

	t.Run("explicit SelectDraft while hidden takes precedence over saved caret", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "note", Revision: 1, Value: "Hello"}
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Note"),
					ShowCloseButton: true,
				},
				Label:     prop.Str("Body"),
				Multiline: true,
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		tt.Type(" world")

		tt.SetWindowHidden(true)
		tt.Frame()
		state.SelectDraft()
		tt.SetWindowHidden(false)
		tt.Frame()

		if !tt.Focused("Body") {
			t.Fatal("editor did not receive focus after SelectDraft while hidden")
		}
		tt.Type("Replaced")
		if state.Draft() != "Replaced" {
			t.Fatalf("explicit SelectDraft while hidden did not override saved caret: draft=%q, want %q", state.Draft(), "Replaced")
		}
	})

	t.Run("multiline preserves caret and confirms on Ctrl+Enter", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "note", Revision: 1, Value: "line1"}
		var changes []floatingpanel.Change
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Note"),
					ShowCloseButton: true,
				},
				Label:     prop.Str("Body"),
				Multiline: true,
				OnConfirm: func(ch floatingpanel.Change) error {
					changes = append(changes, ch)
					return nil
				},
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Type("line2")
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyLeft)

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()

		if !tt.Focused("Body") {
			t.Fatal("multiline editor lost focus after window restore")
		}
		tt.Type("X")
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if state.IsOpen() || len(changes) != 1 || changes[0].Value != "line1\nlinXe2" {
			t.Fatalf("multiline confirm after restore: open=%t changes=%+v", state.IsOpen(), changes)
		}
	})

	t.Run("preserves pure LTR non-empty selection across window hide and restore", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "abcdef"}
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Rename"),
					ShowCloseButton: true,
				},
				Label: prop.Str("Session name"),
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		tt.Key(0, ui.KeyLeft)
		for range 2 {
			tt.Key(0, ui.KeyRight)
		}
		for range 2 {
			tt.Key(ui.Shift, ui.KeyRight)
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()

		if !tt.Focused("Session name") {
			t.Fatal("editor lost focus after window restore")
		}
		tt.Type("X")
		if got := state.Draft(); got != "abXef" {
			t.Fatalf("pure LTR non-empty selection was not preserved across window restore: draft=%q, want %q", got, "abXef")
		}
	})

	for _, multiline := range []bool{false, true} {
		name := "single-line bidi selection does not expand over unselected runes on restore"
		if multiline {
			name = "multiline bidi selection does not expand over unselected runes on restore"
		}
		t.Run(name, func(t *testing.T) {
			var state floatingpanel.State
			src := floatingpanel.Source{ID: "bidi", Revision: 1, Value: "abc אבג def"}
			tt := testkit.New(t, func() {
				floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title:           prop.Str("Edit"),
						ShowCloseButton: true,
					},
					Label:     prop.Str("Draft"),
					Multiline: multiline,
				})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			state.OpenDraft(nil, src)
			tt.Frame()
			if multiline {
				for range 6 {
					tt.Key(0, ui.KeyLeft)
				}
			} else {
				tt.Key(0, ui.KeyLeft)
				for range 5 {
					tt.Key(0, ui.KeyRight)
				}
			}
			for range 3 {
				tt.Key(ui.Shift, ui.KeyRight)
			}

			tt.SetWindowHidden(true)
			tt.Frame()
			tt.SetWindowHidden(false)
			tt.Frame()

			if !tt.Focused("Draft") {
				t.Fatal("editor lost focus after window restore")
			}
			tt.Type("X")
			got := state.Draft()
			if !strings.Contains(got, "ג") || got != "abc אבג Xdef" {
				t.Fatalf("bidi restore modified unselected runes: draft=%q, want %q", got, "abc אבג Xdef")
			}
		})
	}

	t.Run("preserves collapsed caret in bidi text across window hide and restore", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "bidi-caret", Revision: 1, Value: "abc אבג def"}
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:           prop.Str("Edit"),
					ShowCloseButton: true,
				},
				Label: prop.Str("Draft"),
			})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		state.OpenDraft(nil, src)
		tt.Frame()
		tt.Key(0, ui.KeyLeft)
		for range 5 {
			tt.Key(0, ui.KeyRight)
		}

		tt.SetWindowHidden(true)
		tt.Frame()
		tt.SetWindowHidden(false)
		tt.Frame()

		if !tt.Focused("Draft") {
			t.Fatal("editor lost focus after window restore")
		}
		tt.Type("X")
		if got := state.Draft(); got != "abc אבXג def" {
			t.Fatalf("collapsed caret in bidi text was not preserved: draft=%q, want %q", got, "abc אבXג def")
		}
	})
}
