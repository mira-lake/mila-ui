package floatingpanel_test

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type draftPanel struct {
	state     floatingpanel.State
	source    *ui.Signal[floatingpanel.Source]
	busy      *ui.Signal[bool]
	onConfirm *ui.Signal[func(floatingpanel.Change) error]
	changes   []floatingpanel.Change
	closes    int
}

func newDraftPanel(t *testing.T) (*draftPanel, *testkit.Harness) {
	t.Helper()
	initSrc := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
	p := &draftPanel{
		source: ui.NewSignal(initSrc),
		busy:   ui.NewSignal(false),
	}
	p.onConfirm = ui.NewSignalFunc[func(floatingpanel.Change) error](func(ch floatingpanel.Change) error {
		p.changes = append(p.changes, ch)
		return nil
	}, nil)
	p.state.OpenDraft(nil, initSrc)
	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(&p.state, p.source.Get, floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				Title:           prop.Str("Edit"),
				ShowCloseButton: true,
				OnClose:         func() { p.closes++ },
			},
			Label:            prop.Str("Name"),
			Busy:             p.busy.Get,
			ConfirmUnchanged: true,
			OnConfirm: func(ch floatingpanel.Change) error {
				return p.onConfirm.Peek()(ch)
			},
		}).Key("editor")
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	return p, tt
}

func pressAction(t *testing.T, tt *testkit.Harness, label string) func() {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q", label)
	}
	pt := ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
	tt.Press(pt, 0)
	return func() { tt.Release(pt) }
}

func TestHeldTextPanelActionAcrossDraftReplacement(t *testing.T) {
	for _, label := range []string{"Save", "Cancel", "Close panel"} {
		for _, update := range []string{"revision", "set", "replace", "token", "new source"} {
			t.Run(label+"/"+update, func(t *testing.T) {
				p, tt := newDraftPanel(t)
				tt.Type("First edit")
				token := p.state.DraftToken()
				release := pressAction(t, tt, label)
				const replacement = "Replacement"
				wantCloses := 0
				switch update {
				case "revision":
					cur := p.source.Peek()
					cur.Revision++
					cur.Value = replacement
					p.source.Set(cur)
				case "set":
					p.state.SetDraft(replacement)
				case "replace":
					if !p.state.ReplaceDraft(p.source.Peek().ID, replacement) {
						t.Fatal("matching source rejected")
					}
				case "token":
					if !p.state.ReplaceDraftForToken(token, replacement) {
						t.Fatal("matching token rejected")
					}
				case "new source":
					next := floatingpanel.Source{ID: "next", Revision: 1, Value: replacement}
					p.source.Set(next)
					tt.Frame()
					if p.state.IsOpen() || p.closes != 1 {
						t.Fatal("changing ID must close the old session once")
					}
					wantCloses++
					p.state.OpenDraft(nil, next)
				}
				tt.Frame()
				release()
				if !p.state.IsOpen() || p.state.Draft() != replacement || p.closes != wantCloses || len(p.changes) != 0 {
					t.Fatalf("after release: open=%v draft=%q closes=%d changes=%+v", p.state.IsOpen(), p.state.Draft(), p.closes, p.changes)
				}
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				var want []floatingpanel.Change
				if label == "Save" {
					cur := p.source.Peek()
					want = []floatingpanel.Change{{ID: cur.ID, Revision: cur.Revision, Value: replacement}}
				}
				if p.state.IsOpen() || p.closes != wantCloses+1 || !slices.Equal(p.changes, want) {
					t.Fatalf("fresh click: open=%v closes=%d changes=%+v, want %+v", p.state.IsOpen(), p.closes, p.changes, want)
				}
			})
		}
	}
}

func TestTextPanelRechecksDraftAtDispatch(t *testing.T) {
	for _, action := range []string{"Save", "Cancel", "Close panel", "Enter", "Escape"} {
		t.Run(action, func(t *testing.T) {
			p, tt := newDraftPanel(t)
			replace := func() { p.state.SetDraft("Second edit") }
			switch action {
			case "Enter", "Escape":
				replace()
				key := ui.KeyEnter
				if action == "Escape" {
					key = ui.KeyEscape
				}
				tt.Key(0, key)
			default:
				release := pressAction(t, tt, action)
				replace()
				release()
			}
			if !p.state.IsOpen() || p.state.Draft() != "Second edit" || p.closes != 0 || len(p.changes) != 0 {
				t.Fatalf("stale dispatch: open=%v draft=%q closes=%d changes=%+v", p.state.IsOpen(), p.state.Draft(), p.closes, p.changes)
			}
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			want := floatingpanel.Change{ID: "doc", Revision: 1, Value: "Second edit"}
			if p.state.IsOpen() || p.closes != 1 || !slices.Equal(p.changes, []floatingpanel.Change{want}) {
				t.Fatalf("fresh Enter: open=%v closes=%d changes=%+v", p.state.IsOpen(), p.closes, p.changes)
			}
		})
	}
}

func TestBackdropPressCannotDismissReplacement(t *testing.T) {
	for _, point := range []ui.Point{{X: 5, Y: 5}, {X: 320, Y: 30}, {X: 320, Y: 360}} {
		p, tt := newDraftPanel(t)
		tt.Press(point, 0)
		p.state.SetDraft("Replacement")
		tt.Frame()
		tt.Release(point)
		if !p.state.IsOpen() || p.closes != 0 {
			t.Fatalf("backdrop press at %v dismissed the replacement draft", point)
		}
		tt.ClickAt(point)
		if p.state.IsOpen() || p.closes != 1 || len(p.changes) != 0 {
			t.Fatalf("fresh backdrop click at %v did not cancel once", point)
		}
	}

	t.Run("helper blur synchronous ReplaceDraft before PointerPress", func(t *testing.T) {
		var state floatingpanel.State
		src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
		state.OpenDraft(nil, src)
		closes := 0
		armed := true
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:   prop.Str("Edit"),
					OnClose: func() { closes++ },
				},
				Label: prop.Str("Name"),
				Actions: func() {
					ui.Button("Suggest").OnFocus(func(in bool) {
						if !in && armed {
							armed = false
							state.ReplaceDraft(src.ID, "Blur replacement")
						}
					})
				},
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MustFocus("Suggest")
		tt.Frame()

		pt := ui.Point{X: 5, Y: 5}
		tt.ClickAt(pt)
		tt.Frame()
		if !state.IsOpen() || closes != 0 || state.Draft() != "Blur replacement" {
			t.Fatalf("backdrop click after blur-triggered ReplaceDraft dismissed replacement: open=%v closes=%d draft=%q", state.IsOpen(), closes, state.Draft())
		}

		tt.ClickAt(pt)
		tt.Frame()
		if state.IsOpen() || closes != 1 {
			t.Fatalf("fresh backdrop click did not dismiss once: open=%v closes=%d", state.IsOpen(), closes)
		}
	})
}

func TestTextPanelKeepsDialogThroughReplacementAndExit(t *testing.T) {
	var state floatingpanel.State
	source := floatingpanel.Source{ID: "doc", Value: "Original"}
	state.OpenDraft(nil, source)
	var dialogEl ui.Element
	configureCalls := 0
	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				Configure: func(panel ui.Element) {
					configureCalls++
					dialogEl = panel
				},
			},
		})
	}, testkit.WithSize(640, 400))
	tt.Frame()
	openID := dialogEl.ID()
	if openID == 0 || configureCalls != 1 {
		t.Fatalf("missing open dialog: id=%d calls=%d", openID, configureCalls)
	}
	state.SetDraft("Replacement")
	tt.Frame()
	if dialogEl.ID() != openID || !dialogEl.Valid() || configureCalls != 1 {
		t.Fatalf("draft replacement remounted the dialog: id=%d want=%d calls=%d", dialogEl.ID(), openID, configureCalls)
	}
	state.Dismiss()
	tt.Frame()
	if dialogEl.ID() != openID || !dialogEl.Valid() || configureCalls != 1 {
		t.Fatalf("exit animation lost the open dialog: id=%d want=%d valid=%t calls=%d", dialogEl.ID(), openID, dialogEl.Valid(), configureCalls)
	}
}

func TestHelperEscapeAcrossDraftChange(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "doc", Value: "Original"}
		state.OpenDraft(nil, source)
		tt := testkit.New(t, func() {
			floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
				Actions: func() { ui.Button("Helper").OnClick(func() {}) },
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		focusHelper := func() {
			t.Helper()
			if err := tt.Click("Helper"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Helper") {
				t.Fatal("helper did not take focus")
			}
		}
		focusHelper()
		if reopen {
			state.OpenDraft(nil, source)
		} else {
			state.SetDraft("Updated")
		}
		tt.Key(0, ui.KeyEscape)
		if !state.IsOpen() {
			t.Fatalf("old helper Escape dismissed new draft (reopen=%t)", reopen)
		}
		focusHelper()
		tt.Key(0, ui.KeyEscape)
		if state.IsOpen() {
			t.Fatalf("fresh helper Escape did not close (reopen=%t)", reopen)
		}
	}
}

func TestTextPanelConfirmCanReplaceDraft(t *testing.T) {
	for _, result := range []error{nil, errors.New("Previous draft rejected")} {
		p, tt := newDraftPanel(t)
		calls := 0
		p.onConfirm.Set(func(ch floatingpanel.Change) error {
			calls++
			p.state.SetDraft("Replacement")
			return result
		})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if calls != 1 || !p.state.IsOpen() || p.state.Draft() != "Replacement" || p.state.Error() != "" || p.closes != 0 {
			t.Errorf("callback returning %v: calls=%d open=%v draft=%q error=%q closes=%d", result, calls, p.state.IsOpen(), p.state.Draft(), p.state.Error(), p.closes)
		}
	}
}

func TestHeldSaveAcrossBusy(t *testing.T) {
	p, tt := newDraftPanel(t)
	release := pressAction(t, tt, "Save")
	p.busy.Set(true)
	tt.Frame()
	p.busy.Set(false)
	tt.Frame()
	release()
	if !p.state.IsOpen() || p.closes != 0 || len(p.changes) != 0 {
		t.Fatalf("press survived Busy: open=%v closes=%d changes=%+v", p.state.IsOpen(), p.closes, p.changes)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if p.state.IsOpen() || p.closes != 1 || len(p.changes) != 1 {
		t.Fatalf("fresh Save: open=%v closes=%d changes=%+v", p.state.IsOpen(), p.closes, p.changes)
	}
}

func TestTextPanelConfirmRunsOutsidePaint(t *testing.T) {
	var state floatingpanel.State
	source := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Initial"}
	state.OpenDraft(nil, source)
	inPaint := false
	confirmedInPaint := false
	confirmCalls := 0

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(*ui.Painter, ui.Rect) {
			inPaint = true
			defer func() { inPaint = false }()
		}).Children(func() {
			floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
				PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("Edit")},
				Label:            prop.Str("Name"),
				ConfirmUnchanged: true,
				OnConfirm: func(ch floatingpanel.Change) error {
					confirmCalls++
					confirmedInPaint = inPaint
					return nil
				},
			}).Key("editor")
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if confirmCalls != 1 {
		t.Fatalf("expected 1 confirm call, got %d", confirmCalls)
	}
	if confirmedInPaint {
		t.Fatal("OnConfirm ran during paint")
	}
}

func TestTextPanelLateDisableSuppressesConfirm(t *testing.T) {
	for _, cause := range []string{"late route disable", "late anchor disable"} {
		t.Run(cause, func(t *testing.T) {
			var state floatingpanel.State
			var anchor floatingpanel.Anchor
			source := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Initial"}
			state.OpenDraft(&anchor, source)
			confirms, closes := 0, 0
			block := ui.NewSignal(false)

			tt := testkit.New(t, func() {
				route := ui.Column().
					Style(s.Width(400), s.Height(200)).
					Disabled(func() bool { return cause == "late route disable" && block.Get() })
				route.Children(func() {
					floatingpanel.TextPanel(&state, constSource(source), floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:   prop.Str("Edit"),
							OnClose: func() { closes++ },
						},
						Label:            prop.Str("Name"),
						ConfirmUnchanged: true,
						OnConfirm: func(ch floatingpanel.Change) error {
							confirms++
							return nil
						},
					}).Key("editor")
				})
				anchor.Bind(ui.Button("Anchor").Key("anchor").Disabled(func() bool { return cause == "late anchor disable" && block.Get() }))
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			release := pressAction(t, tt, "Save")
			// Disable with zero intermediate frames before release.
			block.Set(true)
			release()
			tt.Frame()
			if confirms != 0 || state.IsOpen() || closes != 1 {
				t.Fatalf("%s: confirms=%d open=%v closes=%d, want confirms=0 open=false closes=1",
					cause, confirms, state.IsOpen(), closes)
			}
		})
	}
}

func TestPanelOwnerSurvivesUnmountAndRemount(t *testing.T) {
	var state floatingpanel.State
	var anchor floatingpanel.Anchor
	mounted := ui.NewSignal(true)
	closes := 0
	tt := testkit.New(t, func() {
		anchor.Bind(ui.Button("Anchor").Key("anchor"))
		ui.Show(mounted.Get, func() {
			ui.Box().Key("host").Style(s.Width(400), s.Height(200)).Children(func() {
				floatingpanel.Panel(&state, floatingpanel.PanelOptions{
					Title:   prop.Str("Editor"),
					OnClose: func() { closes++ },
				}, func() { ui.Text("Body") }, nil).Key("panel")
			})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	state.Open(&anchor)
	tt.Frame()
	if !state.IsOpen() {
		t.Fatal("panel failed to open")
	}
	mounted.Set(false)
	tt.Frame()
	if state.IsOpen() || closes != 1 {
		t.Fatalf("unmount did not close cleanly: open=%v closes=%d", state.IsOpen(), closes)
	}
	mounted.Set(true)
	tt.Frame()
	state.Open(&anchor)
	tt.Frame()
	if !state.IsOpen() {
		t.Fatal("panel failed to reopen after remount")
	}
}

func TestDragOutAndBusyPulsePreservesKeyboardSave(t *testing.T) {
	p, tt := newDraftPanel(t)
	saveBtn, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("missing Save button")
	}
	center := saveBtn.Bounds.Center()
	tt.Press(center, 0)
	outside := ui.Point{X: saveBtn.Bounds.X - 40, Y: saveBtn.Bounds.Y - 40}
	tt.MoveTo(outside)
	tt.Release(outside)
	tt.Frame()

	p.busy.Set(true)
	tt.Frame()
	p.busy.Set(false)
	tt.Frame()

	tt.MustFocus("Save")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(p.changes) != 1 || p.state.IsOpen() {
		t.Fatalf("valid keyboard Save after drag-out and busy pulse failed: open=%v changes=%d", p.state.IsOpen(), len(p.changes))
	}
}

func TestTriggerPreservesCallerObserveInput(t *testing.T) {
	var state floatingpanel.State
	var otherAnchor floatingpanel.Anchor
	observed := 0
	opens := 0
	armed := true
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			other := ui.Button("Other").OnFocus(func(in bool) {
				if !in && armed {
					armed = false
					// Synchronously advance OpenGeneration during Trigger's press
					// focus transition before PointerPress runs on Trigger.
					state.Open(&otherAnchor)
					state.Dismiss()
				}
			})
			otherAnchor.Bind(other)
			trig := floatingpanel.Trigger(&state, "Open", floatingpanel.TriggerOptions{
				OnOpen: func() {
					opens++
					state.Open(nil)
				},
			})
			trig.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					observed++
				}
			})
		})
		floatingpanel.Panel(&state, floatingpanel.PanelOptions{
			Title: prop.Str("Editor"),
		}, func() { ui.Text("Body") }, nil)
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

	tt.MustFocus("Other")
	tt.Frame()

	// Clicking Open blurs Other and advances OpenGeneration synchronously;
	// Trigger's guard must snapshot before blur and reject this stale click
	// while caller ObserveInput still receives the pointer event.
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if opens != 0 || state.IsOpen() {
		t.Fatalf("trigger fired across blur-driven generation advance after caller ObserveInput: opens=%d open=%v", opens, state.IsOpen())
	}
	if observed == 0 {
		t.Fatal("caller ObserveInput on trigger did not receive pointer input")
	}

	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if opens != 1 || !state.IsOpen() {
		t.Fatalf("fresh click on trigger failed to open panel: opens=%d open=%v", opens, state.IsOpen())
	}
}

func TestTextPanelExitAnimationKeepsPreviousDraftAcrossSourceSwitch(t *testing.T) {
	for _, tc := range []struct {
		name          string
		dismissBefore bool
	}{
		{"source switch triggers exit", false},
		{"dismiss then switch during exit", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state floatingpanel.State
			srcA := floatingpanel.Source{ID: "a", Revision: 1, Value: "Alpha"}
			srcB := floatingpanel.Source{ID: "b", Revision: 1, Value: "Beta replacement value"}
			sourceSig := ui.NewSignal(srcA)
			closes := 0
			tt := testkit.New(t, func() {
				floatingpanel.TextPanel(&state, sourceSig.Get, floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title:   prop.Str("Edit"),
						OnClose: func() { closes++ },
					},
					Label: prop.Str("Name"),
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(false))
			tt.SetLocale("en")

			state.OpenDraft(nil, srcA)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			tt.Type("Draft A")
			tt.Frame()

			if tc.dismissBefore {
				state.Dismiss()
				tt.Advance(20 * time.Millisecond)
			}

			beforeMade := tt.Stats().Made
			sourceSig.Set(srcB)
			tt.Advance(20 * time.Millisecond)
			tt.Advance(20 * time.Millisecond)
			afterMade := tt.Stats().Made

			if afterMade != beforeMade {
				t.Fatalf("exiting panel remounted editor for new source: Made grew from %d to %d", beforeMade, afterMade)
			}
			if state.IsOpen() || closes != 1 || state.Source() != srcB || state.Draft() != srcB.Value {
				t.Fatalf("host state did not sync cleanly to B: open=%t closes=%d src=%+v draft=%q",
					state.IsOpen(), closes, state.Source(), state.Draft())
			}

			// Complete exit and verify reopening initializes cleanly from B.
			tt.Advance(200 * time.Millisecond)
			state.Open(nil)
			tt.Frame()
			if !state.IsOpen() || state.Draft() != srcB.Value {
				t.Fatalf("reopened session did not bind B: open=%t draft=%q", state.IsOpen(), state.Draft())
			}
		})
	}
}

func TestTextPanelRepeatedErrorsReuseSingleAlertWithoutGrowth(t *testing.T) {
	var state floatingpanel.State
	src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
	tt := testkit.New(t, func() {
		floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
			PanelOptions: floatingpanel.PanelOptions{
				Title: prop.Str("Edit"),
			},
			Label:            prop.Str("Name"),
			ConfirmUnchanged: true,
			OnConfirm: func(floatingpanel.Change) error {
				return errors.New("Name is invalid")
			},
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.UseScreenReader()

	state.OpenDraft(nil, src)
	tt.Frame()

	dlgClear := tt.MustAccessByRole(ui.RoleDialog, "Edit")
	if _, ok := tt.AccessByRole(ui.RoleAlert, "Name is invalid"); ok {
		t.Fatal("alert should be hidden before any validation error")
	}

	// First error exposes RoleAlert and associates it with the editor.
	tt.Key(0, ui.KeyEnter)
	alert1, ok := tt.AccessByRole(ui.RoleAlert, "Name is invalid")
	if !ok {
		t.Fatal("validation alert missing on first error")
	}
	ed1 := tt.MustAccessByRole(ui.RoleTextField, "Name")
	if !ed1.Invalid || len(ed1.ErrorMessage) != 1 || ed1.ErrorMessage[0] != "Name is invalid" {
		t.Fatalf("editor accessibility on first error: invalid=%t errMsg=%v desc=%q", ed1.Invalid, ed1.ErrorMessage, ed1.Description)
	}
	if alerts := tt.Alerts(); !slices.Contains(alerts, "Name is invalid") {
		t.Fatalf("first error did not emit RoleAlert announcement: %v", alerts)
	}

	// Clearing via typing hides the alert and restores no-error height.
	tt.Type("a")
	if _, ok := tt.AccessByRole(ui.RoleAlert, "Name is invalid"); ok {
		t.Fatal("alert stayed visible after clearing error")
	}
	dlgAfterClear := tt.MustAccessByRole(ui.RoleDialog, "Edit")
	if math.Abs(float64(dlgAfterClear.Bounds.H-dlgClear.Bounds.H)) > 0.5 {
		t.Fatalf("hidden alert row took space: clearH=%.1f initialH=%.1f", dlgAfterClear.Bounds.H, dlgClear.Bounds.H)
	}

	// Repeated error/clear cycles on the same editor create zero new elements
	// and reuse the same alert node ID.
	beforeMade := tt.Stats().Made
	for i := range 50 {
		tt.Key(0, ui.KeyEnter)
		alertN, ok := tt.AccessByRole(ui.RoleAlert, "Name is invalid")
		if !ok || alertN.ID != alert1.ID {
			t.Fatalf("cycle %d: alert ok=%t id=%d, want id=%d", i, ok, alertN.ID, alert1.ID)
		}
		if i == 0 {
			if alerts := tt.Alerts(); !slices.Contains(alerts, "Name is invalid") {
				t.Fatalf("second error did not re-announce RoleAlert: %v", alerts)
			}
		}
		edN := tt.MustAccessByRole(ui.RoleTextField, "Name")
		if !edN.Invalid || len(edN.ErrorMessage) != 1 {
			t.Fatalf("cycle %d: editor invalid=%t errMsg=%v", i, edN.Invalid, edN.ErrorMessage)
		}
		tt.Type("x")
	}
	if afterMade := tt.Stats().Made; afterMade != beforeMade {
		t.Fatalf("repeated validation errors created new elements: Made %d -> %d", beforeMade, afterMade)
	}
}

func BenchmarkTextPanelRepeatedValidationErrors(b *testing.B) {
	for _, tc := range []struct {
		name  string
		prior int
	}{
		{"prior_0", 0},
		{"prior_500", 500},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var state floatingpanel.State
			src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
			tt := testkit.New(b, func() {
				floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
					PanelOptions:     floatingpanel.PanelOptions{Title: prop.Str("Edit")},
					Label:            prop.Str("Name"),
					ConfirmUnchanged: true,
					OnConfirm: func(floatingpanel.Change) error {
						return errors.New("Name is invalid")
					},
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			state.OpenDraft(nil, src)
			tt.Frame()
			tt.Type("a")
			for range tc.prior {
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeyBackspace)
				tt.Type("a")
			}

			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Key(0, ui.KeyEnter)
				_, _ = tt.AccessByRole(ui.RoleTextField, "Name")
				tt.Key(0, ui.KeyBackspace)
				tt.Type("a")
			}
		})
	}
}

func TestTextPanelWhitespaceOverridesFallBackToReadableNames(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		name := "single-line"
		wantSubmit, wantCancel := "Save", "Cancel"
		if multiline {
			name = "multiline"
			wantSubmit, wantCancel = "Submit", "Back"
		}
		t.Run(name, func(t *testing.T) {
			var state floatingpanel.State
			src := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}
			labelSig := ui.NewSignal("")
			submitSig := ui.NewSignal("")
			cancelSig := ui.NewSignal("")
			tt := testkit.New(t, func() {
				floatingpanel.TextPanel(&state, constSource(src), floatingpanel.TextPanelOptions{
					PanelOptions: floatingpanel.PanelOptions{
						Title: prop.Str("Rename"),
					},
					Label:       labelSig.Get,
					SubmitLabel: submitSig.Get,
					CancelLabel: cancelSig.Get,
					Multiline:   multiline,
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			state.OpenDraft(nil, src)
			tt.Frame()

			checkNames := func(phase string) {
				t.Helper()
				if _, ok := tt.AccessByRole(ui.RoleTextField, "Rename"); !ok {
					t.Fatalf("%s: editor lost fallback name Rename", phase)
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, wantSubmit); !ok {
					t.Fatalf("%s: submit button lost localized name %q", phase, wantSubmit)
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, wantCancel); !ok {
					t.Fatalf("%s: cancel button lost localized name %q", phase, wantCancel)
				}
			}
			checkNames("empty")

			labelSig.Set("   ")
			submitSig.Set("\u3000")
			cancelSig.Set("\t")
			tt.Frame()
			checkNames("whitespace")
		})
	}
}
