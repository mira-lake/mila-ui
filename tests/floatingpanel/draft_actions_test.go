package floatingpanel_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

type draftPanel struct {
	state      floatingpanel.State
	source     floatingpanel.Source
	options    floatingpanel.TextPanelOptions
	afterBuild func()
	changes    []floatingpanel.Change
	closes     int
}

func newDraftPanel() (*draftPanel, *ui.Tester) {
	p := &draftPanel{source: floatingpanel.Source{ID: "doc", Revision: 1, Value: "Original"}}
	p.state.OpenDraft(nil, p.source)
	p.options = floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title: "Edit", ShowCloseButton: true, ReduceMotion: true, OnClose: func() { p.closes++ },
		},
		Label: "Name", ConfirmUnchanged: true,
		OnConfirm: func(ch floatingpanel.Change) error {
			p.changes = append(p.changes, ch)
			return nil
		},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		floatingpanel.TextPanel(c.Key("editor"), &p.state, p.source, p.options)
		if p.afterBuild != nil {
			f := p.afterBuild
			p.afterBuild = nil
			f()
		}
	}, 640, 400)
	tt.SetLocale("en")
	return p, tt
}

func pressAction(t *testing.T, tt *ui.Tester, label string) func() {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q", label)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	tt.Press(x, y)
	return func() { tt.Release(x, y) }
}

func TestHeldTextPanelActionAcrossDraftReplacement(t *testing.T) {
	for _, label := range []string{"Save", "Cancel", "Close panel"} {
		for _, update := range []string{"revision", "set", "replace", "token", "new source"} {
			t.Run(label+"/"+update, func(t *testing.T) {
				p, tt := newDraftPanel()
				tt.Type("First edit")
				token := p.state.DraftToken()
				release := pressAction(t, tt, label)
				const replacement = "Replacement"
				wantCloses := 0
				switch update {
				case "revision":
					p.source.Revision++
					p.source.Value = replacement
				case "set":
					p.state.SetDraft(replacement)
				case "replace":
					if !p.state.ReplaceDraft(p.source.ID, replacement) {
						t.Fatal("matching source rejected")
					}
				case "token":
					if !p.state.ReplaceDraftForToken(token, replacement) {
						t.Fatal("matching token rejected")
					}
				case "new source":
					p.source = floatingpanel.Source{ID: "next", Revision: 1, Value: replacement}
					tt.Frame()
					if p.state.IsOpen() || p.closes != 1 {
						t.Fatal("changing ID must close the old session once")
					}
					wantCloses++
					p.state.OpenDraft(nil, p.source)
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
					want = []floatingpanel.Change{{ID: p.source.ID, Revision: p.source.Revision, Value: replacement}}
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
			p, tt := newDraftPanel()
			replace := func() { p.state.SetDraft("Second edit") }
			switch action {
			case "Enter", "Escape":
				// The previously built editor receives this key before the next build.
				replace()
				key := ui.KeyEnter
				if action == "Escape" {
					key = ui.KeyEscape
				}
				tt.Key(0, key)
			default:
				release := pressAction(t, tt, action)
				// The release builds the buttons, then the host replaces the draft
				// before the queued click runs.
				p.afterBuild = replace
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
	for _, point := range [][2]float32{{5, 5}, {320, 30}, {320, 360}} {
		p, tt := newDraftPanel()
		x, y := point[0], point[1]
		tt.Press(x, y)
		p.state.SetDraft("Replacement")
		tt.Frame()
		tt.Release(x, y)
		if !p.state.IsOpen() || p.closes != 0 {
			t.Fatalf("backdrop press at %v dismissed the replacement draft", point)
		}
		tt.ClickAt(x, y)
		if p.state.IsOpen() || p.closes != 1 || len(p.changes) != 0 {
			t.Fatalf("fresh backdrop click at %v did not cancel once", point)
		}
	}
}

func TestTextPanelKeepsDialogThroughReplacementAndExit(t *testing.T) {
	var state floatingpanel.State
	source := floatingpanel.Source{ID: "doc", Value: "Original"}
	state.OpenDraft(nil, source)
	var dialogID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		dialogID = floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{}).ID()
	}, 640, 400)
	tt.Frame()
	openID := dialogID
	if openID == 0 {
		t.Fatal("missing open dialog")
	}
	state.SetDraft("Replacement")
	tt.Frame()
	if dialogID != openID {
		t.Fatal("draft replacement remounted the dialog")
	}
	state.Close()
	tt.Frame()
	if dialogID != openID {
		t.Fatal("exit animation lost the open dialog")
	}
}

func TestHelperEscapeAcrossDraftChange(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		var state floatingpanel.State
		source := floatingpanel.Source{ID: "doc", Value: "Original"}
		state.OpenDraft(nil, source)
		tt := ui.NewTester(func(c *ui.Context) {
			floatingpanel.TextPanel(c, &state, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{ReduceMotion: true},
				Actions:      func() { ui.Button(c, "Helper").OnClick(func() {}) },
			})
		}, 640, 400)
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
		p, tt := newDraftPanel()
		calls := 0
		p.options.OnConfirm = func(ch floatingpanel.Change) error {
			calls++
			p.state.SetDraft("Replacement")
			return result
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if calls != 1 || !p.state.IsOpen() || p.state.Draft() != "Replacement" || p.state.Error() != "" || p.closes != 0 {
			t.Errorf("callback returning %v: calls=%d open=%v draft=%q error=%q closes=%d", result, calls, p.state.IsOpen(), p.state.Draft(), p.state.Error(), p.closes)
		}
	}
}

func TestHeldSaveAcrossBusy(t *testing.T) {
	p, tt := newDraftPanel()
	release := pressAction(t, tt, "Save")
	p.options.Busy = true
	tt.Frame()
	p.options.Busy = false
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
	inBuild := false
	inPaint := false
	confirmedInBuild := false
	confirmedInPaint := false
	confirmCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		inBuild = true
		defer func() { inBuild = false }()
		ui.Box(c).Fill().Draw(func(*ui.Painter, ui.Rect) {
			inPaint = true
			defer func() { inPaint = false }()
		}).Children(func() {
			floatingpanel.TextPanel(c.Key("editor"), &state, source, floatingpanel.TextPanelOptions{
				PanelOptions:     floatingpanel.PanelOptions{Title: "Edit", ReduceMotion: true},
				Label:            "Name",
				ConfirmUnchanged: true,
				OnConfirm: func(ch floatingpanel.Change) error {
					confirmCalls++
					confirmedInBuild = inBuild
					confirmedInPaint = inPaint
					return nil
				},
			})
		})
	}, 640, 400)
	tt.SetLocale("en")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if confirmCalls != 1 {
		t.Fatalf("expected 1 confirm call, got %d", confirmCalls)
	}
	if confirmedInBuild {
		t.Fatal("OnConfirm ran synchronously during TextPanel build instead of post-build action phase")
	}
	if confirmedInPaint {
		t.Fatal("OnConfirm ran during paint")
	}
}

func TestTextPanelReadyFrameLateDisableSuppressesConfirm(t *testing.T) {
	for _, cause := range []string{"late route disable", "late anchor disable"} {
		t.Run(cause, func(t *testing.T) {
			var state floatingpanel.State
			var anchor ui.Handle
			source := floatingpanel.Source{ID: "doc", Revision: 1, Value: "Initial"}
			state.OpenDraft(&anchor, source)
			confirms, closes := 0, 0
			paintsAfterRelease := 0
			tracking := false
			blockOnReady := false

			tt := ui.NewTester(func(c *ui.Context) {
				route := ui.Column(c).Size(400, 200)
				route.Children(func() {
					floatingpanel.TextPanel(c.Key("editor"), &state, source, floatingpanel.TextPanelOptions{
						PanelOptions: floatingpanel.PanelOptions{
							Title:        "Edit",
							ReduceMotion: true,
							OnClose:      func() { closes++ },
						},
						Label:            "Name",
						ConfirmUnchanged: true,
						OnConfirm: func(ch floatingpanel.Change) error {
							confirms++
							return nil
						},
					})
				})
				if cause == "late route disable" && blockOnReady {
					route.Disabled(true)
				}
				origin := ui.Button(c.Key("anchor"), "Anchor").Bind(&anchor)
				if cause == "late anchor disable" && blockOnReady {
					origin.Disabled(true)
				}
				ui.Box(c).Size(1, 1).Draw(func(*ui.Painter, ui.Rect) {
					if tracking {
						paintsAfterRelease++
						// Frame 1 = actionQueued paint -> actionArmed;
						// Frame 2 = actionArmed paint -> actionReady.
						// Arm the late block right after the armed paint succeeds.
						if paintsAfterRelease == 2 {
							blockOnReady = true
						}
					}
				})
			}, 640, 400)
			tt.SetLocale("en")
			release := pressAction(t, tt, "Save")
			tracking = true
			release()
			tt.Frame()
			if !blockOnReady {
				t.Fatalf("expected armed paint to complete before ready build (paints=%d)", paintsAfterRelease)
			}
			if confirms != 0 || state.IsOpen() || closes != 1 {
				t.Fatalf("%s: confirms=%d open=%v closes=%d, want confirms=0 open=false closes=1",
					cause, confirms, state.IsOpen(), closes)
			}
		})
	}
}

func TestPanelOwnerHandleSurvivesUnmountAndRemount(t *testing.T) {
	var state floatingpanel.State
	var anchor ui.Handle
	mounted := true
	closes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c.Key("anchor"), "Anchor").Bind(&anchor)
		if !mounted {
			return
		}
		ui.Box(c.Key("host")).Size(400, 200).Children(func() {
			floatingpanel.Panel(c.Key("panel"), &state, floatingpanel.PanelOptions{
				Title:        "Editor",
				ReduceMotion: true,
				OnClose:      func() { closes++ },
			}, func() { ui.Text(c, "Body") }, nil)
		})
	}, 640, 400)
	tt.SetLocale("en")
	state.Open(&anchor)
	tt.Frame()
	if !state.IsOpen() {
		t.Fatal("panel failed to open")
	}
	mounted = false
	tt.Frame()
	if state.IsOpen() || closes != 1 {
		t.Fatalf("unmount did not close cleanly: open=%v closes=%d", state.IsOpen(), closes)
	}
	mounted = true
	state.Open(&anchor)
	tt.Frame()
	if !state.IsOpen() {
		t.Fatal("panel failed to reopen after remount")
	}
}
