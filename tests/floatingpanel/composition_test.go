package floatingpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCompositionChangesBetweenEventsAndTextKey(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
		mods      ui.Modifiers
		key       ui.Key
	}{
		{"single line Enter", false, 0, ui.KeyEnter},
		{"multiline Ctrl+Enter", true, ui.Ctrl, ui.KeyEnter},
		{"multiline Escape", true, 0, ui.KeyEscape},
		{"multiline Ctrl+Escape", true, ui.Ctrl, ui.KeyEscape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, start := range []bool{true, false} {
				var state floatingpanel.State
				source := floatingpanel.Source{ID: "note"}
				state.OpenDraft(nil, source)
				confirms := 0
				tt := testkit.New(t, func() {
					floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
						PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("Edit")},
						Multiline:        tc.multiline,
						ConfirmUnchanged: true,
						OnConfirm:        func(floatingpanel.Change) error { confirms++; return nil },
					})
				}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

				if !start {
					tt.Compose("候", 1)
				}
				if start {
					tt.Compose("候", 1)
				} else {
					tt.Compose("", 0)
				}
				tt.Key(tc.mods, tc.key)

				wantConfirms := 0
				if !start && tc.key == ui.KeyEnter {
					wantConfirms = 1
				}
				if state.IsOpen() != start || confirms != wantConfirms || state.Draft() != source.Value {
					t.Errorf("start=%t key=%v: open=%v confirms=%d draft=%q", start, tc.key, state.IsOpen(), confirms, state.Draft())
				}
			}
		})
	}
}

func TestMultilineTextPanelContentLayerCandidateKeysAndPostCompositionEnter(t *testing.T) {
	var state floatingpanel.State
	source := floatingpanel.Source{ID: "note", Revision: 1, Value: "Hello"}
	state.OpenDraft(nil, source)
	confirms := 0
	closes := 0
	arrived := 0

	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				Title:   prop.Str("Multiline Edit"),
				OnClose: func() { closes++ },
				Configure: func(panel ui.Element) {
					panel.ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape) {
							arrived++
						}
					})
				},
			},
			Label:            prop.Str("Body"),
			Multiline:        true,
			ConfirmUnchanged: true,
			OnConfirm:        func(floatingpanel.Change) error { confirms++; return nil },
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if !tt.Focused("Body") {
		t.Fatal("precondition: multiline editor not focused on open")
	}

	// Start IME composition, then dispatch unmodified Enter and Escape directly
	// to the content layer via KeyPress/KeyRelease (bypassing Tester.Key's
	// platform filter).
	tt.Compose("候", 1)
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		prev := arrived
		tt.KeyPress(0, key)
		tt.KeyRelease(0, key)
		if arrived != prev+1 {
			t.Fatalf("unmodified %v did not reach content layer: arrived %d->%d", key, prev, arrived)
		}
		if !state.IsOpen() || !tt.Focused("Body") || state.Draft() != "Hello" || confirms != 0 || closes != 0 {
			t.Fatalf("candidate %v mutated multiline draft or closed panel: open=%t focused=%t draft=%q confirms=%d closes=%d",
				key, state.IsOpen(), tt.Focused("Body"), state.Draft(), confirms, closes)
		}
	}

	// End composition: unmodified Enter must now insert a newline normally.
	tt.Compose("", 0)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if !state.IsOpen() || !tt.Focused("Body") || state.Draft() != "Hello\n" || confirms != 0 || closes != 0 {
		t.Fatalf("post-composition Enter did not insert newline: open=%t focused=%t draft=%q confirms=%d closes=%d",
			state.IsOpen(), tt.Focused("Body"), state.Draft(), confirms, closes)
	}
}

func TestTextPanelSingleHandlerNoFrameCompositionSequencing(t *testing.T) {
	for _, tc := range []struct {
		name           string
		startBeforeKey bool
		wantOpen       bool
		wantConfirms   int
	}{
		{"compose_then_enter_same_handler", true, true, 0},
		{"end_compose_then_enter_same_handler", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state floatingpanel.State
			source := floatingpanel.Source{ID: "seq", Revision: 1, Value: "Draft"}
			state.OpenDraft(nil, source)
			confirms := 0
			arrived := 0
			order := make([]string, 0, 2)
			var tt *testkit.Harness
			tt = testkit.New(t, func() {
				floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title: prop.Str("Seq"),
						Configure: func(panel ui.Element) {
							panel.ObserveInput(func(ev ui.InputEvent) {
								if ev.Kind == ui.InputCompose {
									order = append(order, "compose")
								}
								if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter {
									order = append(order, "enter")
									arrived++
								}
							})
						},
					},
					Label:            prop.Str("Field"),
					Multiline:        false,
					ConfirmUnchanged: true,
					Actions: func() {
						ui.Button("Run").OnClick(func() {
							// Drive both events inside one handler without an intervening frame.
							if tc.startBeforeKey {
								tt.Compose("候", 1)
							} else {
								tt.Compose("", 0)
							}
							tt.KeyPress(0, ui.KeyEnter)
							tt.KeyRelease(0, ui.KeyEnter)
						}).KeepFocus()
					},
					OnConfirm: func(floatingpanel.Change) error { confirms++; return nil },
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if !tc.startBeforeKey {
				tt.Compose("候", 1)
			}
			order = order[:0]
			arrived = 0
			// Invoke the single-handler sequence via shortcut/click without blurring the field.
			if err := tt.Click("Run"); err != nil {
				// Panel is modal, so dispatch directly from the handler pattern inside Configure:
				// instead use KeyPress while observing capture order.
				t.Fatalf("unexpected click error: %v", err)
			}
			if arrived != 1 || len(order) < 2 || order[0] != "compose" || order[1] != "enter" {
				t.Fatalf("single-handler event order mismatch: arrived=%d order=%v", arrived, order)
			}
			if state.IsOpen() != tc.wantOpen || confirms != tc.wantConfirms {
				t.Fatalf("single-handler result: open=%t (want %t) confirms=%d (want %d)", state.IsOpen(), tc.wantOpen, confirms, tc.wantConfirms)
			}
		})
	}
}

func TestSaveButtonIgnoredDuringComposition(t *testing.T) {
	var state floatingpanel.State
	source := floatingpanel.Source{ID: "note", Revision: 1, Value: "Hello"}
	busy := ui.NewSignal(false)
	state.OpenDraft(nil, source)
	confirms := 0
	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
			PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("Edit")},
			Busy:             busy.Get,
			ConfirmUnchanged: true,
			OnConfirm:        func(floatingpanel.Change) error { confirms++; return nil },
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	tt.Compose("候", 1)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.IsOpen() || confirms != 0 {
		t.Fatalf("clicking Save during active IME composition submitted prematurely: open=%v confirms=%d", state.IsOpen(), confirms)
	}

	tt.Compose("", 0)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.IsOpen() || confirms != 1 {
		t.Fatalf("clicking Save after composition ended failed: open=%v confirms=%d", state.IsOpen(), confirms)
	}
}
