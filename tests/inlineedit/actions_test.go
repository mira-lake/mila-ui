package inlineedit_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
)

const actionDocument = "First second"

type actionFixture struct {
	state     inlineedit.State
	doc       string
	afterView func(*ui.Context)
	builds    int
	requests  []inlineedit.Request
	changes   []inlineedit.Change
	canceled  []inlineedit.Request
}

func (f *actionFixture) tester(embedded bool) *ui.Tester {
	f.doc = actionDocument
	tt := ui.NewTester(func(c *ui.Context) {
		f.builds++
		inlineedit.View(c, &f.state, inlineedit.Options{
			Text: f.doc, Embedded: embedded, ReduceMotion: true,
			OnRequest: func(r inlineedit.Request) { f.requests = append(f.requests, r) },
			OnCancel:  func(r inlineedit.Request) { f.canceled = append(f.canceled, r) },
			OnAccept:  func(change inlineedit.Change) { f.changes = append(f.changes, change) },
		})
		if fn := f.afterView; fn != nil {
			f.afterView = nil
			fn(c)
		}
	}, 540, 480)
	tt.SetLocale("en")
	return tt
}

// The tester drains clipboard completions before rendering any input they
// send. Count builds so these events exercise one committed set of handlers.
func (f *actionFixture) inputBatch(t *testing.T, tt *ui.Tester, events ...func()) {
	t.Helper()
	build := 0
	f.afterView = func(c *ui.Context) {
		for _, event := range events {
			c.WriteClipboardThen("", func(error) {
				if build == 0 {
					build = f.builds
				} else if f.builds != build {
					t.Fatal("unexpected render between input events")
				}
				event()
			})
		}
	}
	tt.Frame()
	tt.Frame()
}

func resolve(t *testing.T, s *inlineedit.State, r inlineedit.Request, replacement string) {
	t.Helper()
	if err := s.Resolve(r, comparison(t, r.Text, replacement)); err != nil {
		t.Fatal(err)
	}
}

func releaseButton(t *testing.T, tt *ui.Tester, label string, whileHeld func()) {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || b.Disabled {
		t.Fatalf("missing enabled button %q", label)
	}
	x, y := b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	tt.Press(x, y)
	whileHeld()
	tt.Release(x, y)
}

func TestReleasedActionKeepsHostInteraction(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		for _, tc := range []struct {
			name, label string
			from, to    inlineedit.Phase
		}{
			{"discarded preset", "Make shorter", inlineedit.Prompt, inlineedit.Idle},
			{"reselected preset", "Make shorter", inlineedit.Prompt, inlineedit.Prompt},
			{"submit", "Rewrite", inlineedit.Prompt, inlineedit.Prompt},
			{"close", "Close rewrite", inlineedit.Prompt, inlineedit.Prompt},
			{"edit", "Edit instruction", inlineedit.Review, inlineedit.Review},
			{"accept", "Accept", inlineedit.Review, inlineedit.Review},
			{"discard", "Discard", inlineedit.Review, inlineedit.Review},
			{"retry after edit", "Try again", inlineedit.Review, inlineedit.Prompt},
			{"stop", "Stop", inlineedit.Generating, inlineedit.Generating},
		} {
			t.Run(layout+"/"+tc.name, func(t *testing.T) {
				var f actionFixture
				s := &f.state
				selectText(t, s, actionDocument, 0, 5)
				switch tc.from {
				case inlineedit.Review:
					resolve(t, s, begin(t, s), "One")
				case inlineedit.Generating:
					begin(t, s)
				}
				tt := f.tester(layout == "embedded")
				wantInstruction := "New instruction"
				wantSelection := inlineedit.Selection{Start: 6, End: 12}
				releaseButton(t, tt, tc.label, func() {
					f.afterView = func(*ui.Context) {
						switch {
						case tc.to == inlineedit.Idle:
							s.Discard()
							wantInstruction, wantSelection = "", inlineedit.Selection{}
						case tc.label == "Try again":
							// Editing changes phase within this attempt.
							s.EditInstruction()
							wantSelection = inlineedit.Selection{End: 5}
							s.Instruction = wantInstruction
						default:
							selectText(t, s, actionDocument, 6, 12)
							s.Instruction = wantInstruction
							switch tc.to {
							case inlineedit.Review:
								resolve(t, s, begin(t, s), "Two")
							case inlineedit.Generating:
								begin(t, s)
							}
						}
					}
				})
				sel, open := s.Selection()
				if s.Phase() != tc.to || s.Instruction != wantInstruction || sel != wantSelection || open != (tc.to != inlineedit.Idle) {
					t.Fatalf("phase=%v instruction=%q selection=%+v open=%t", s.Phase(), s.Instruction, sel, open)
				}
				if len(f.requests)+len(f.changes)+len(f.canceled) != 0 {
					t.Fatalf("old action reached host: requests=%v changes=%v canceled=%v", f.requests, f.changes, f.canceled)
				}
			})
		}
	}
}

func TestSourceChangedAfterViewRetiresAction(t *testing.T) {
	for _, label := range []string{"Make shorter", "Accept"} {
		t.Run(label, func(t *testing.T) {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 0, 5)
			if label == "Accept" {
				resolve(t, &f.state, begin(t, &f.state), "One")
			}
			tt := f.tester(true)
			releaseButton(t, tt, label, func() {
				f.afterView = func(*ui.Context) { f.doc = "New source" }
			})
			if len(f.requests)+len(f.changes)+len(f.canceled) != 0 || f.state.Phase() != inlineedit.Idle || !tt.HasText(f.doc) {
				t.Fatalf("phase=%v requests=%v changes=%v canceled=%v", f.state.Phase(), f.requests, f.changes, f.canceled)
			}
		})
	}
}

func TestOutsidePressKeepsSelectionReplacedDuringBuild(t *testing.T) {
	var f actionFixture
	s := &f.state
	selectText(t, s, actionDocument, 0, 5)
	tt := f.tester(false)
	f.afterView = func(*ui.Context) { selectText(t, s, actionDocument, 6, 12) }
	tt.Press(520, 450)
	tt.Release(520, 450)
	tt.Frame()
	if sel, ok := s.Selection(); !ok || sel != (inlineedit.Selection{Start: 6, End: 12}) {
		t.Fatalf("outside press discarded the new selection: %+v, open=%t", sel, ok)
	}
}

func TestSelectionDragCannotReopenAfterHostReplacement(t *testing.T) {
	for _, next := range []string{"discard", "select"} {
		t.Run(next, func(t *testing.T) {
			var f actionFixture
			tt := f.tester(true)
			body, ok := tt.Find(actionDocument)
			if !ok {
				t.Fatal("missing prose")
			}
			x, y := body.X+1, body.Y+body.H/2
			tt.Press(x, y)
			tt.Move(x+35, y)
			want := inlineedit.Selection{}
			if next == "select" {
				want = inlineedit.Selection{Start: 6, End: 12}
				selectText(t, &f.state, actionDocument, want.Start, want.End)
			} else {
				f.state.Discard()
			}
			tt.Frame()
			tt.Release(x+35, y)
			tt.Frame()
			if got, ok := f.state.Selection(); got != want || ok != (next == "select") {
				t.Fatalf("old drag captured %+v, open=%t", got, ok)
			}
		})
	}
}

func TestReviewFocusWhenAcceptIsUnavailable(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	r := begin(t, &s)
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &s, inlineedit.Options{Text: actionDocument, Embedded: true})
	}, 500, 400)
	tt.SetLocale("en")
	resolve(t, &s, r, "One")
	tt.Frame()
	if !tt.Focused("Edit instruction") {
		t.Fatal("review did not focus the enabled edit action")
	}
	tt.Key(0, ui.KeyEnter)
	if s.Phase() != inlineedit.Prompt || !tt.Focused("Rewrite instruction") {
		t.Fatalf("edit did not return focus to the instruction: phase=%v", s.Phase())
	}
}

func TestProseDragReplacesOpenFloatingSelection(t *testing.T) {
	for _, timing := range []string{"before redraw", "during dismissal", "after redraw"} {
		t.Run(timing, func(t *testing.T) {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 6, 12)
			tt := f.tester(false)
			prose, ok := tt.Find(actionDocument)
			if !ok {
				t.Fatal("missing unselected prose")
			}
			x, y := prose.X+1, prose.Y+prose.H/2
			press := func() { tt.Press(x, y) }
			move := func() { tt.Move(x+26, y) }
			release := func() { tt.Release(x+26, y) }
			switch timing {
			case "before redraw":
				f.inputBatch(t, tt, press, move, release)
			case "during dismissal":
				f.afterView = func(*ui.Context) {
					move()
					release()
				}
				press()
				tt.Frame()
			default:
				press()
				tt.Frame()
				move()
				release()
				tt.Frame()
			}
			sel, open := f.state.Selection()
			if !open || f.state.Phase() != inlineedit.Prompt || sel.Start != 0 || sel.End <= sel.Start || sel.End > 5 {
				t.Fatalf("prose drag lost: phase=%v selection=%+v", f.state.Phase(), sel)
			}
		})
	}
}
