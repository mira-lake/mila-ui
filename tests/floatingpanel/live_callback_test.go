package floatingpanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestTextPanelEnterAndEscapeBlockedAfterSessionReopen(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		name := "Enter"
		if key == ui.KeyEscape {
			name = "Escape"
		}
		t.Run(name, func(t *testing.T) {
			var state floatingpanel.State
			initSrc := floatingpanel.Source{ID: "doc", Revision: 1, Value: "First"}
			srcSig := ui.NewSignal(initSrc)
			state.OpenDraft(nil, initSrc)
			confirms, closes := 0, 0
			tt := testkit.New(t, func() {
				floatingpanel.TextPanel(&state, initSrc, floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title:        "Edit",
						ReduceMotion: true,
						OnClose:      func() { closes++ },
					},
					SourceFunc:       srcSig.Get,
					Label:            "Name",
					ConfirmUnchanged: true,
					OnConfirm: func(floatingpanel.Change) error {
						confirms++
						return nil
					},
				}).Key("editor")
			}, testkit.WithSize(640, 400))
			tt.SetLocale("en")
			if !tt.Focused("Name") {
				t.Fatal("editor did not open focused")
			}

			// Reopen with a new draft before the next frame; key callback must reject
			// the un-painted generation/epoch.
			nextSrc := floatingpanel.Source{ID: "doc", Revision: 2, Value: "Second"}
			srcSig.Set(nextSrc)
			state.OpenDraft(nil, nextSrc)
			tt.Key(0, key)
			if !state.IsOpen() || confirms != 0 || closes != 0 || state.Draft() != "Second" {
				t.Fatalf("stale %s acted on reopened session: open=%v confirms=%d closes=%d draft=%q",
					name, state.IsOpen(), confirms, closes, state.Draft())
			}

			// Fresh key after the new frame acts normally.
			tt.Frame()
			tt.Key(0, key)
			wantConfirms := 0
			if key == ui.KeyEnter {
				wantConfirms = 1
			}
			if state.IsOpen() || confirms != wantConfirms || closes != 1 {
				t.Fatalf("fresh %s: open=%v confirms=%d closes=%d", name, state.IsOpen(), confirms, closes)
			}
		})
	}
}

func TestTextPanelEnterRevalidatesLiveHostStateWithoutFrame(t *testing.T) {
	t.Run("switch source ID without Frame", func(t *testing.T) {
		var state floatingpanel.State
		initSrc := floatingpanel.Source{ID: "doc-a", Revision: 1, Value: "Alpha"}
		srcSig := ui.NewSignal(initSrc)
		state.OpenDraft(nil, initSrc)
		staleConfirms, closes := 0, 0
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, initSrc, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Edit",
					ReduceMotion: true,
					OnClose:      func() { closes++ },
				},
				SourceFunc:       srcSig.Get,
				Label:            "Name",
				ConfirmUnchanged: true,
				OnConfirm: func(floatingpanel.Change) error {
					staleConfirms++
					return nil
				},
			}).Key("editor")
		}, testkit.WithSize(640, 400))
		tt.SetLocale("en")
		if !tt.Focused("Name") {
			t.Fatal("editor did not open focused")
		}

		// Switch host source ID without calling Frame() before pressing Enter.
		srcSig.Set(floatingpanel.Source{ID: "doc-b", Revision: 1, Value: "Beta"})
		tt.Key(0, ui.KeyEnter)
		if staleConfirms != 0 || state.IsOpen() || closes != 1 || state.Draft() != "Beta" {
			t.Fatalf("Enter committed against switched source: confirms=%d open=%v closes=%d draft=%q",
				staleConfirms, state.IsOpen(), closes, state.Draft())
		}
	})

	t.Run("bump source Revision without Frame", func(t *testing.T) {
		var state floatingpanel.State
		initSrc := floatingpanel.Source{ID: "doc-a", Revision: 1, Value: "Alpha"}
		srcSig := ui.NewSignal(initSrc)
		state.OpenDraft(nil, initSrc)
		confirms, closes := 0, 0
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, initSrc, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Edit",
					ReduceMotion: true,
					OnClose:      func() { closes++ },
				},
				SourceFunc:       srcSig.Get,
				Label:            "Name",
				ConfirmUnchanged: true,
				OnConfirm: func(floatingpanel.Change) error {
					confirms++
					return nil
				},
			}).Key("editor")
		}, testkit.WithSize(640, 400))
		tt.SetLocale("en")

		srcSig.Set(floatingpanel.Source{ID: "doc-a", Revision: 2, Value: "External update"})
		tt.Key(0, ui.KeyEnter)
		if confirms != 0 || !state.IsOpen() || closes != 0 || state.Draft() != "External update" {
			t.Fatalf("Enter committed against superseded revision: confirms=%d open=%v closes=%d draft=%q",
				confirms, state.IsOpen(), closes, state.Draft())
		}
	})

	t.Run("set Busy true without Frame", func(t *testing.T) {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "doc-a", Revision: 1, Value: "Alpha"}
		state.OpenDraft(nil, source)
		busySig := ui.NewSignal(false)
		confirms, closes := 0, 0
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Edit",
					ReduceMotion: true,
					OnClose:      func() { closes++ },
				},
				Label:            "Name",
				BusyFunc:         busySig.Get,
				ConfirmUnchanged: true,
				OnConfirm: func(floatingpanel.Change) error {
					confirms++
					return nil
				},
			}).Key("editor")
		}, testkit.WithSize(640, 400))
		tt.SetLocale("en")

		busySig.Set(true)
		tt.Key(0, ui.KeyEnter)
		if confirms != 0 || !state.IsOpen() || closes != 0 {
			t.Fatalf("Enter committed after Busy=true without Frame: confirms=%d open=%v closes=%d",
				confirms, state.IsOpen(), closes)
		}
	})

	t.Run("swap OnConfirm without Frame", func(t *testing.T) {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "doc-a", Revision: 1, Value: "Alpha"}
		state.OpenDraft(nil, source)
		staleCalls, liveCalls := 0, 0
		var liveGot floatingpanel.Change
		onConfirmSig := ui.NewSignalFunc[func(floatingpanel.Change) error](func(floatingpanel.Change) error {
			staleCalls++
			return nil
		}, nil)
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Edit",
					ReduceMotion: true,
				},
				Label:            "Name",
				ConfirmUnchanged: true,
				OnConfirmFunc:    onConfirmSig.Get,
			}).Key("editor")
		}, testkit.WithSize(640, 400))
		tt.SetLocale("en")
		tt.Type("Renamed")

		onConfirmSig.Set(func(ch floatingpanel.Change) error { liveCalls++; liveGot = ch; return nil })
		tt.Key(0, ui.KeyEnter)
		if staleCalls != 0 || liveCalls != 1 || liveGot.Value != "Renamed" || state.IsOpen() {
			t.Fatalf("Enter used stale OnConfirm: stale=%d live=%d got=%+v open=%v",
				staleCalls, liveCalls, liveGot, state.IsOpen())
		}
	})

	t.Run("multiline Ctrl+Enter with Busy true without Frame preserves plain Enter", func(t *testing.T) {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "note", Revision: 1, Value: "Line 1"}
		state.OpenDraft(nil, source)
		busySig := ui.NewSignal(false)
		confirms := 0
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:        "Note",
					ReduceMotion: true,
				},
				Label:            "Note",
				Multiline:        true,
				BusyFunc:         busySig.Get,
				ConfirmUnchanged: true,
				OnConfirm: func(floatingpanel.Change) error {
					confirms++
					return nil
				},
			}).Key("editor")
		}, testkit.WithSize(640, 400))
		tt.SetLocale("en")

		tt.Key(0, ui.KeyEnter)
		tt.Type("Line 2")
		if !state.IsOpen() || !strings.Contains(state.Draft(), "\n") {
			t.Fatalf("plain Enter in multiline failed: open=%v draft=%q", state.IsOpen(), state.Draft())
		}

		busySig.Set(true)
		tt.Key(ui.Ctrl, ui.KeyEnter)
		if confirms != 0 || !state.IsOpen() {
			t.Fatalf("Ctrl+Enter committed after Busy=true without Frame: confirms=%d open=%v", confirms, state.IsOpen())
		}
	})
}

func TestTextPanelLiveOptionsRevalidatedAcrossSave(t *testing.T) {
	var state floatingpanel.State
	source := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
	state.OpenDraft(nil, source)

	handler1Calls, handler2Calls := 0, 0
	confirmUnchanged := ui.NewSignal(true)
	onConfirmSig := ui.NewSignalFunc[func(floatingpanel.Change) error](func(floatingpanel.Change) error {
		handler1Calls++
		return nil
	}, nil)
	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(&state, source, floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				Title:        "Edit",
				ReduceMotion: true,
			},
			Label:                "Name",
			ConfirmUnchangedFunc: confirmUnchanged.Get,
			OnConfirmFunc:        onConfirmSig.Get,
		}).Key("editor")
	}, testkit.WithSize(640, 400))
	tt.SetLocale("en")

	release := pressAction(t, tt, "Save")
	onConfirmSig.Set(func(floatingpanel.Change) error { handler2Calls++; return nil })
	release()
	if handler1Calls != 0 || handler2Calls != 1 || state.IsOpen() {
		t.Fatalf("live OnConfirm swap: h1=%d h2=%d open=%v, want h1=0 h2=1 open=false",
			handler1Calls, handler2Calls, state.IsOpen())
	}

	state.OpenDraft(nil, source)
	tt.Frame()
	release = pressAction(t, tt, "Save")
	confirmUnchanged.Set(false)
	release()
	if handler2Calls != 1 || state.IsOpen() {
		t.Fatalf("live ConfirmUnchanged=false: h2=%d open=%v, want h2=1 open=false",
			handler2Calls, state.IsOpen())
	}
}

func TestTriggerLateDisabledSuppressesClick(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	disabled := ui.NewSignal(false)
	opens := 0
	tt := testkit.New(t, func() {
		floatingpanel.Trigger(&state, "Open", floatingpanel.TriggerOptions{
			Anchor: &anchor,
			OnOpen: func() { opens++; state.Open(&anchor) },
		}).Key("trigger").Disabled(disabled)
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{
			Title:        "Editor",
			ReduceMotion: true,
		}, nil, nil).Key("panel")
	}, testkit.WithSize(480, 320))

	release := pressAction(t, tt, "Open")
	disabled.Set(true)
	release()
	if opens != 0 || state.IsOpen() {
		t.Fatalf("late disabled trigger opened panel: opens=%d open=%v", opens, state.IsOpen())
	}
}

func TestPanelDismissalIgnoresReopenedGeneration(t *testing.T) {
	var state floatingpanel.State
	state.Open(nil)
	closes := 0
	tt := testkit.New(t, func() {
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{
			Title:           "Editor",
			ShowCloseButton: true,
			ReduceMotion:    true,
			OnClose:         func() { closes++ },
		}, func() { ui.Button("Inside").AutoFocus() }, nil).Key("panel")
	}, testkit.WithSize(640, 400))
	tt.SetLocale("en")

	release := pressAction(t, tt, "Close panel")
	state.Open(nil)
	release()
	if !state.IsOpen() || closes != 0 {
		t.Fatalf("stale header close dismissed reopened generation: open=%v closes=%d", state.IsOpen(), closes)
	}
}
