package inlineedit_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

const actionDocument = "First second"

type actionFixture struct {
	state    inlineedit.State
	doc      string
	ctx      *ui.Context
	source   *ui.Signal[string]
	builds   int
	requests []inlineedit.Request
	changes  []inlineedit.Change
	canceled []inlineedit.Request
}

func (f *actionFixture) tester(t *testing.T, embedded bool) *ui.Tester {
	f.doc = actionDocument
	f.source = ui.NewSignal(f.doc)
	tt := testkit.New(t, func() {
		f.ctx = ui.Current()
		f.builds++
		inlineedit.View(&f.state, f.source, inlineedit.Options{
			Embedded:  embedded,
			OnRequest: func(r inlineedit.Request) { f.requests = append(f.requests, r) },
			OnCancel:  func(r inlineedit.Request) { f.canceled = append(f.canceled, r) },
			OnAccept:  func(change inlineedit.Change) { f.changes = append(f.changes, change) },
		})
	}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	return tt
}

// Deliver the events in one host callback against a single mounted view.
func (f *actionFixture) inputBatch(t *testing.T, tt *ui.Tester, events ...func()) {
	t.Helper()
	build := f.builds
	f.ctx.Post(func() {
		for _, event := range events {
			event()
			if f.builds != build {
				t.Fatal("view remounted between events")
			}
		}
	})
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
	tt.Press(ui.Point{X: x, Y: y}, 0)
	whileHeld()
	tt.Release(ui.Point{X: x, Y: y})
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
				tt := f.tester(t, layout == "embedded")
				wantInstruction := "New instruction"
				wantSelection := inlineedit.Selection{Start: 6, End: 12}
				releaseButton(t, tt, tc.label, func() {
					switch {
					case tc.to == inlineedit.Idle:
						s.Discard()
						wantInstruction, wantSelection = "", inlineedit.Selection{}
					case tc.label == "Try again":
						// Editing changes phase within this attempt.
						s.EditInstruction()
						wantSelection = inlineedit.Selection{End: 5}
						s.SetInstruction(wantInstruction)
					default:
						selectText(t, s, actionDocument, 6, 12)
						s.SetInstruction(wantInstruction)
						switch tc.to {
						case inlineedit.Review:
							resolve(t, s, begin(t, s), "Two")
						case inlineedit.Generating:
							begin(t, s)
						}
					}
				})
				sel, open := s.Selection()
				if s.Phase() != tc.to || s.Instruction() != wantInstruction || sel != wantSelection || open != (tc.to != inlineedit.Idle) {
					t.Fatalf("phase=%v instruction=%q selection=%+v open=%t", s.Phase(), s.Instruction(), sel, open)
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
			tt := f.tester(t, true)
			releaseButton(t, tt, label, func() {
				f.doc = "New source"
				f.source.Set(f.doc)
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
	tt := f.tester(t, false)
	f.inputBatch(t, tt, func() { selectText(t, s, actionDocument, 6, 12) }, func() { tt.Press(ui.Point{X: 520, Y: 450}, 0) })
	tt.Release(ui.Point{X: 520, Y: 450})
	tt.Frame()
	if sel, ok := s.Selection(); !ok || sel != (inlineedit.Selection{Start: 6, End: 12}) {
		t.Fatalf("outside press discarded the new selection: %+v, open=%t", sel, ok)
	}
}

func TestSelectionDragCannotReopenAfterHostReplacement(t *testing.T) {
	for _, next := range []string{"discard", "select"} {
		t.Run(next, func(t *testing.T) {
			var f actionFixture
			tt := f.tester(t, true)
			body, ok := tt.Find(actionDocument)
			if !ok {
				t.Fatal("missing prose")
			}
			x, y := body.X+1, body.Y+body.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x + 35, Y: y})
			want := inlineedit.Selection{}
			if next == "select" {
				want = inlineedit.Selection{Start: 6, End: 12}
				selectText(t, &f.state, actionDocument, want.Start, want.End)
			} else {
				f.state.Discard()
			}
			tt.Frame()
			tt.Release(ui.Point{X: x + 35, Y: y})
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
	tt := testkit.New(t, func() {
		inlineedit.View(&s, actionDocument, inlineedit.Options{Embedded: true})
	}, testkit.WithSize(500, 400)).Tester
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
	resolve(t, &s, begin(t, &s), "")
	tt.Frame()
	if !tt.Focused("Discard") {
		t.Fatal("deletion did not focus Discard with acceptance disabled")
	}
}

func TestProseDragReplacesOpenFloatingSelection(t *testing.T) {
	for _, timing := range []string{"before redraw", "during dismissal", "after redraw"} {
		t.Run(timing, func(t *testing.T) {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 6, 12)
			tt := f.tester(t, false)
			prose, ok := tt.Find(actionDocument)
			if !ok {
				t.Fatal("missing unselected prose")
			}
			x, y := prose.X+1, prose.Y+prose.H/2
			press := func() { tt.Press(ui.Point{X: x, Y: y}, 0) }
			move := func() { tt.MoveTo(ui.Point{X: x + 26, Y: y}) }
			release := func() { tt.Release(ui.Point{X: x + 26, Y: y}) }
			switch timing {
			case "before redraw":
				f.inputBatch(t, tt, press, move, release)
			case "during dismissal":
				press()
				f.inputBatch(t, tt, move, release)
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

func TestBarRejectsMixedPointerButtons(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		for _, secondary := range []int{1, 2} {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 0, 5)
			tt := f.tester(t, embedded)
			point := func(name string) ui.Point {
				b, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok {
					t.Fatal(name)
				}
				return ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
			}
			at := point("Make shorter")
			tt.Press(point("Rewrite"), 0)
			tt.PressButton(at, secondary, 1)
			tt.Release(at)
			tt.ReleaseButton(at, secondary)
			if len(f.requests) != 0 || f.state.Phase() != inlineedit.Prompt {
				t.Fatalf("mixed release submitted a rewrite, secondary=%d embedded=%v", secondary, embedded)
			}
			if err := tt.Click("Make shorter"); err != nil || len(f.requests) != 1 {
				t.Fatalf("fresh press failed: %v", err)
			}
		}
	}
}

func TestStreamUpdatesReuseMountedControls(t *testing.T) {
	var state inlineedit.State
	selectText(t, &state, actionDocument, 0, 5)
	req := begin(t, &state)
	h := testkit.New(t, func() { inlineedit.View(&state, actionDocument, inlineedit.Options{}) }, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	preview := func(value string) {
		if err := state.Preview(req, comparison(t, req.Text, value)); err != nil {
			t.Fatal(err)
		}
		h.Frame()
	}
	preview("part")
	h.AssertBudget("stream replacement", testkit.Budget{Made: testkit.Zero}, func() { preview("partial") })
	if !h.HasText("partial") || !h.Focused("Stop") {
		t.Fatal("preview lost text or focus")
	}
	// Complete into review, then stop a retry into the same review. A prompt
	// would own a blinking native caret while its text input has focus.
	resolve(t, &state, req, "complete")
	h.Frame()
	if h.Timers() != 0 || !h.Focused("Edit instruction") {
		t.Fatal("completed preview retained work or lost focus")
	}
	begin(t, &state)
	h.Frame()
	state.Stop()
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("stopped preview retained %d timers", h.Timers())
	}
}

func TestReentrantOwnerChangeRejectsReplies(t *testing.T) {
	var original, replacement inlineedit.State
	selectText(t, &original, actionDocument, 0, 5)
	owner := ui.NewSignal(&original)
	canceled := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(st *inlineedit.State) {
			inlineedit.View(st, actionDocument, inlineedit.Options{
				OnCancel: func(inlineedit.Request) { canceled++ },
				OnRequest: func(r inlineedit.Request) {
					owner.Set(&replacement)
					if original.Fail(r, "late") || original.Resolve(r, comparison(t, r.Text, "new")) != inlineedit.ErrStaleRequest {
						t.Fatal("retired owner accepted reply")
					}
				},
			})
		})
	})
	h.SetLocale("en")
	h.MustClick("Make shorter")
	if canceled != 1 || original.Phase() != inlineedit.Idle || replacement.Phase() != inlineedit.Idle {
		t.Fatalf("cancellation count %d after replacement", canceled)
	}
}
