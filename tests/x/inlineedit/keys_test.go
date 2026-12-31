package inlineedit_test

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestDeleteSuggestionDefaultsToDiscard(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		t.Run(layout, func(t *testing.T) {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 0, 5)
			r := begin(t, &f.state)
			tt := f.tester(t, layout == "embedded")
			resolve(t, &f.state, r, "")
			tt.Frame()
			if !tt.Focused("Discard") {
				t.Error("deletion did not focus Discard")
			}
			// The floating bar can wrap the longer deletion label.
			if layout == "embedded" {
				discard, _ := tt.AccessByRole(ui.RoleButton, "Discard")
				deleteBtn, _ := tt.AccessByRole(ui.RoleButton, "Delete selection")
				testkit.AssertButtonOrder(t, ui.LeftToRight, discard.Bounds, deleteBtn.Bounds)
				begin(t, &f.state)
				tt.Frame()
				if _, ok := f.state.Stop(); !ok {
					t.Fatal("retry did not stop")
				}
				tt.Frame()
				if !tt.Focused("Discard") {
					t.Error("restored deletion did not focus Discard")
				}
			}
			tt.Key(0, ui.KeyEnter)
			if len(f.changes) != 0 || f.state.Phase() != inlineedit.Idle {
				t.Fatalf("Enter on deletion: changes=%v phase=%v", f.changes, f.state.Phase())
			}
		})
	}
}

func TestEscapeDoesNotDismissReplyDeliveredAfterView(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		for _, result := range []string{"resolve", "fail"} {
			t.Run(layout+"/"+result, func(t *testing.T) {
				var f actionFixture
				selectText(t, &f.state, actionDocument, 0, 5)
				r := begin(t, &f.state)
				tt := f.tester(t, layout == "embedded")
				if !tt.Focused("Stop") {
					t.Fatal("generating bar did not take focus")
				}
				want := inlineedit.Review
				f.inputBatch(t, tt, func() {
					if result == "resolve" {
						resolve(t, &f.state, r, "One")
					} else {
						want = inlineedit.Failed
						if !f.state.Fail(r, "Try again") {
							t.Fatal("current failure rejected")
						}
					}
				}, func() { tt.Key(0, ui.KeyEscape) })
				if f.state.Phase() != want || len(f.canceled) != 0 {
					t.Fatalf("Escape retired the reply: phase=%v canceled=%v", f.state.Phase(), f.canceled)
				}
				tt.Key(0, ui.KeyEscape)
				if f.state.Phase() != inlineedit.Idle {
					t.Fatal("fresh Escape did not dismiss the reply")
				}
			})
		}
	}
}

func TestInstructionCompositionPreservesCompletedProposal(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		for _, key := range []struct {
			name string
			mods ui.Modifiers
			key  ui.Key
			want inlineedit.Phase
		}{{"Escape", 0, ui.KeyEscape, inlineedit.Idle}, {"CtrlEnter", ui.Ctrl, ui.KeyEnter, inlineedit.Idle}, {"SuperEnter", ui.Super, ui.KeyEnter, inlineedit.Idle}, {"Enter", 0, ui.KeyEnter, inlineedit.Generating}} {
			t.Run(layout+"/"+key.name, func(t *testing.T) {
				var f actionFixture
				s := &f.state
				selectText(t, s, actionDocument, 0, 5)
				resolve(t, s, begin(t, s), "One")
				if !s.Fail(begin(t, s), "Try again") {
					t.Fatal("current failure rejected")
				}
				proposal := s.Proposal()
				tt := f.tester(t, layout == "embedded")
				if !tt.Focused("Rewrite instruction") {
					t.Fatal("failed prompt did not focus the instruction")
				}
				mark := func() { tt.Compose("pin", 3) }
				unmark := func() { tt.Compose("", 0) }
				press := func() { tt.Key(key.mods, key.key) }
				for _, events := range [][]func(){{mark, press, unmark}, {mark, press}, {press, unmark}} {
					f.inputBatch(t, tt, events...)
					if s.Phase() != inlineedit.Failed || s.Proposal() != proposal || len(f.requests)+len(f.changes) != 0 || !tt.Focused("Rewrite instruction") {
						t.Fatalf("composition triggered action: phase=%v requests=%v changes=%v", s.Phase(), f.requests, f.changes)
					}
				}
				mark()
				f.inputBatch(t, tt, unmark, press)
				wantChanges, wantRequests := 0, 0
				if key.mods != 0 {
					wantChanges = 1
				} else if key.key == ui.KeyEnter {
					wantRequests = 1
				}
				if s.Phase() != key.want || len(f.changes) != wantChanges || len(f.requests) != wantRequests {
					t.Fatalf("post-composition action: phase=%v requests=%v changes=%v", s.Phase(), f.requests, f.changes)
				}
			})
		}
	}
}

func TestEnterKeepsSelectionReplacedDuringBuild(t *testing.T) {
	var f actionFixture
	s := &f.state
	selectText(t, s, actionDocument, 0, 5)
	tt := f.tester(t, true)
	f.inputBatch(t, tt, func() {
		selectText(t, s, actionDocument, 6, 12)
		s.SetInstruction("New instruction")
	}, func() { tt.Key(0, ui.KeyEnter) })
	if s.Phase() != inlineedit.Prompt || s.Instruction() != "New instruction" || len(f.requests) != 0 {
		t.Fatalf("old Enter reached new selection: phase=%v instruction=%q requests=%v", s.Phase(), s.Instruction(), f.requests)
	}
}

func TestEmbeddedFieldOwnsEnclosingShortcuts(t *testing.T) {
	for _, key := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
	}{{"Escape", 0, ui.KeyEscape}, {"CtrlEnter", ui.Ctrl, ui.KeyEnter}, {"SuperEnter", ui.Super, ui.KeyEnter}} {
		t.Run(key.name, func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, actionDocument, 0, 5)
			resolve(t, &s, begin(t, &s), "One")
			s.Fail(begin(t, &s), "Try again")
			outer, accepted := 0, 0
			tt := testkit.New(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).OnShortcut(key.mods, key.key, func() { outer++ }).Children(func() {
					inlineedit.View(&s, actionDocument, inlineedit.Options{Embedded: true,
						OnAccept: func(inlineedit.Change) { accepted++ },
					})
				})
			}, testkit.WithSize(540, 480)).Tester
			tt.Compose("pin", 3)
			tt.Key(key.mods, key.key)
			if s.Phase() != inlineedit.Failed || outer != 0 || accepted != 0 {
				t.Fatalf("composing: phase=%v outer=%d accepted=%d", s.Phase(), outer, accepted)
			}
			tt.Compose("", 0)
			tt.Key(key.mods, key.key)
			if s.Phase() != inlineedit.Idle || outer != 0 || (accepted == 1) != (key.mods != 0) {
				t.Fatalf("after composition: phase=%v outer=%d accepted=%d", s.Phase(), outer, accepted)
			}
		})
	}
}

func TestReviewShortcutKeepsProposalReplacedBeforeView(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		for _, key := range []struct {
			name string
			mods ui.Modifiers
			key  ui.Key
		}{{"Escape", 0, ui.KeyEscape}, {"CtrlEnter", ui.Ctrl, ui.KeyEnter}, {"SuperEnter", ui.Super, ui.KeyEnter}} {
			t.Run(layout+"/"+key.name, func(t *testing.T) {
				var s inlineedit.State
				selectText(t, &s, actionDocument, 0, 5)
				resolve(t, &s, begin(t, &s), "One")
				var ctx *ui.Context
				accepted := 0
				replace := func() { selectText(t, &s, actionDocument, 6, 12); resolve(t, &s, begin(t, &s), "Two") }
				tt := testkit.New(t, func() {
					ctx = ui.Current()
					inlineedit.View(&s, actionDocument, inlineedit.Options{
						Embedded: layout == "embedded",
						OnAccept: func(inlineedit.Change) { accepted++ },
					})
				}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true)).Tester
				tt.SetLocale("en")
				ctx.Post(func() { replace(); tt.Key(key.mods, key.key) })
				tt.Frame()
				if s.Phase() != inlineedit.Review || s.Proposal().Replacement() != "Two" || accepted != 0 {
					t.Fatalf("old shortcut reached new proposal: phase=%v accepted=%d", s.Phase(), accepted)
				}
			})
		}
	}
}

func TestHeldKeyDoesNotActivateReplacementControl(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		t.Run(layout, func(t *testing.T) {
			var f actionFixture
			selectText(t, &f.state, actionDocument, 0, 5)
			tt := f.tester(t, layout == "embedded")
			tt.KeyPress(0, ui.KeyEnter)
			tt.Frame()
			if f.state.Phase() != inlineedit.Generating || !tt.Focused("Stop") {
				t.Fatal("Enter did not start the request and focus Stop")
			}
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.KeyUp(0, ui.KeyEnter)
			if f.state.Phase() != inlineedit.Generating || len(f.requests) != 1 || len(f.canceled) != 0 {
				t.Fatalf("held Enter activated Stop: phase=%v requests=%v canceled=%v", f.state.Phase(), f.requests, f.canceled)
			}
			tt.KeyPress(0, ui.KeyEscape)
			tt.Frame()
			tt.KeyRepeat(0, ui.KeyEscape)
			tt.KeyUp(0, ui.KeyEscape)
			if f.state.Phase() != inlineedit.Prompt || len(f.canceled) != 1 || !tt.Focused("Rewrite instruction") {
				t.Fatalf("held Escape closed the restored prompt: phase=%v canceled=%v", f.state.Phase(), f.canceled)
			}
		})
	}
}

func TestInstructionKeyBeforeBlurKeepsHostFocus(t *testing.T) {
	for _, layout := range []string{"floating", "embedded"} {
		for _, mods := range []ui.Modifiers{0, ui.Ctrl} {
			name := "submit"
			if mods != 0 {
				name = "accept"
			}
			t.Run(layout+"/"+name, func(t *testing.T) {
				var s inlineedit.State
				selectText(t, &s, actionDocument, 0, 5)
				resolve(t, &s, begin(t, &s), "One")
				s.Fail(begin(t, &s), "Retry")
				var other ui.Element
				requests, changes := 0, 0
				host := ui.NewSignal("")
				tt := testkit.New(t, func() {
					ui.Column().Style(st.Width(st.Fill)).Children(func() {
						other = ui.TextInput(host).Label("Other field")

						inlineedit.View(&s, actionDocument, inlineedit.Options{
							Embedded:  layout == "embedded",
							OnRequest: func(inlineedit.Request) { requests++; other.Focus() },
							OnAccept:  func(inlineedit.Change) { changes++; other.Focus() },
						})
					})
				}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true)).Tester
				tt.SetLocale("en")

				tt.Key(mods, ui.KeyEnter)
				tt.Frame()
				wantRequests, wantChanges := 1, 0
				if mods != 0 {
					wantRequests, wantChanges = 0, 1
				}
				if requests != wantRequests || changes != wantChanges || !tt.Focused("Other field") {
					t.Fatalf("focus moved after key: requests=%d changes=%d other focused=%t", requests, changes, tt.Focused("Other field"))
				}
			})
		}
	}
}
