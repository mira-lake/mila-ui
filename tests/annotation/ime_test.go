package annotation_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

type commentEditor struct {
	*testkit.Harness
	doc           *annotation.Document
	state         annotation.State
	field, button string
	review        bool
	readOnly      *ui.Signal[bool]
	unclaimed     int
}

func openComment(t *testing.T, surface string) *commentEditor {
	t.Helper()
	d := document(t, "v1")
	f := &commentEditor{
		doc:      d,
		field:    "Annotation comment",
		button:   "Add annotation",
		review:   surface == "review",
		readOnly: ui.NewSignal(false),
	}
	if err := f.state.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	f.state.SetDraft("Draft")
	if f.review {
		f.field, f.button = "Annotation 1", "Done"
		if _, err := f.state.Collect(); err != nil {
			t.Fatal(err)
		}
	}
	f.Harness = testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			if f.review {
				annotation.Review(&f.state, d, annotation.ReviewOptions{
					ReadOnly: f.readOnly.Get,
				})
			} else {
				annotation.Reader(&f.state, d, annotation.ReaderOptions{
					Embedded: surface == "embedded",
					ReadOnly: f.readOnly.Get,
				})
			}
			handle := ui.Box().Style(s.Width(80), s.Height(30)).KeepFocus().Label("Drag item").Drag("item").OnClick(func() {})
			handle.OverlayShortcut(ui.Ctrl|ui.Alt, ui.KeyEnter, func() {
				f.unclaimed++
			})
		})
		unhandled := func() {
			if !f.readOnly.Peek() {
				t.Fatal("annotation shortcut reached the window")
			}
		}
		ui.Shortcut(ui.Ctrl, ui.KeyEnter, unhandled)
		ui.Shortcut(ui.Super, ui.KeyEnter, unhandled)
		ui.Shortcut(0, ui.KeyEscape, unhandled)
	}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
	f.SetLocale("en")
	if err := f.Click(f.field); err != nil {
		t.Fatal(err)
	}
	f.Key(ui.Ctrl, ui.KeyEnd)
	return f
}

func (f *commentEditor) batch(events ...func()) {
	for _, send := range events {
		send()
	}
}

func (f *commentEditor) start()  { f.Compose("中文", 2) }
func (f *commentEditor) end()    { f.Compose("", 0) }
func (f *commentEditor) commit() { f.Type("中") }

func (f *commentEditor) checkEditing(t *testing.T, text string) {
	t.Helper()
	if _, ok := f.AccessByRole(ui.RoleTextField, f.field); !ok || !f.Focused(f.field) {
		t.Fatal("composition lost the focused editor")
	}
	if f.review {
		if notes := f.state.Notes(); len(notes) != 1 || notes[0].Comment != text {
			t.Fatalf("editing notes = %+v, want a single comment %q", notes, text)
		}
	} else if f.state.Draft() != text || len(f.state.Notes()) != 0 {
		t.Fatalf("editing draft = %q, notes = %+v", f.state.Draft(), f.state.Notes())
	}
}

func (f *commentEditor) checkFinished(t *testing.T, text string, collect bool) {
	t.Helper()
	if _, ok := f.AccessByRole(ui.RoleTextField, f.field); ok {
		t.Fatal("editor still open after explicit action")
	}
	focus := "Same text."
	if f.review {
		focus = f.field
	}
	if !f.Focused(focus) {
		t.Fatalf("focus did not return to %q", focus)
	}
	notes := f.state.Notes()
	if f.review || collect {
		if len(notes) != 1 || notes[0].Comment != text {
			t.Fatalf("notes = %+v, want a single comment %q", notes, text)
		}
	} else if len(notes) != 0 || f.state.Draft() != "" {
		t.Fatalf("cancel left notes = %+v, draft = %q", notes, f.state.Draft())
	}
}

func TestCommentCompositionShortcuts(t *testing.T) {
	for _, surface := range []string{"floating", "embedded", "review"} {
		for _, chord := range []struct {
			name string
			mods ui.Modifiers
			key  ui.Key
		}{
			{"Ctrl+Enter", ui.Ctrl, ui.KeyEnter},
			{"Super+Enter", ui.Super, ui.KeyEnter},
			{"Escape", 0, ui.KeyEscape},
		} {
			t.Run(surface+"/"+chord.name+"/start_and_end", func(t *testing.T) {
				f := openComment(t, surface)
				key := func() { f.Key(chord.mods, chord.key) }
				f.batch(f.start, key)
				f.checkEditing(t, "Draft")
				key()
				f.checkEditing(t, "Draft")
				f.batch(f.end, key)
				f.checkFinished(t, "Draft", chord.key == ui.KeyEnter)
			})
			t.Run(surface+"/"+chord.name+"/before_start", func(t *testing.T) {
				f := openComment(t, surface)
				f.batch(func() { f.Key(chord.mods, chord.key) }, f.start)
				f.checkFinished(t, "Draft", chord.key == ui.KeyEnter)
			})
			t.Run(surface+"/"+chord.name+"/after_candidate_key", func(t *testing.T) {
				f := openComment(t, surface)
				f.start()
				f.batch(func() { f.Key(ui.Ctrl, ui.KeyEnter) }, f.commit, func() { f.Key(chord.mods, chord.key) })
				f.checkFinished(t, "Draft中", chord.key == ui.KeyEnter)
			})
		}
	}
}

func TestCommentCompositionButtons(t *testing.T) {
	for _, surface := range []string{"floating", "embedded", "review"} {
		for _, finish := range []string{"clear", "commit", "candidate_key_and_commit", "click_before_commit", "click_before_start", "commit_while_pressed"} {
			t.Run(surface+"/"+finish, func(t *testing.T) {
				f := openComment(t, surface)
				click := func() {
					if err := f.Click(f.button); err != nil {
						t.Fatal(err)
					}
				}
				if finish == "click_before_start" {
					f.batch(click, f.start)
					f.checkFinished(t, "Draft", true)
					return
				}
				switch finish {
				case "clear":
					f.batch(f.start, click)
					f.checkEditing(t, "Draft")
					f.batch(f.end, click)
					f.checkFinished(t, "Draft", true)
				case "commit":
					f.start()
					f.batch(f.commit, click)
					f.checkFinished(t, "Draft中", true)
				case "candidate_key_and_commit":
					f.start()
					f.batch(func() { f.Key(ui.Ctrl, ui.KeyEnter) }, f.commit)
					f.checkEditing(t, "Draft中")
					click()
					f.checkFinished(t, "Draft中", true)
				case "click_before_commit":
					f.batch(f.start, click, f.commit)
					f.checkEditing(t, "Draft中")
				case "commit_while_pressed":
					f.start()
					r, ok := f.Find(f.button)
					if !ok {
						t.Fatalf("missing %q", f.button)
					}
					pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					f.Press(pt, 0)
					f.commit()
					f.Release(pt)
					f.checkEditing(t, "Draft中")
					click()
					f.checkFinished(t, "Draft中", true)
				}
			})
		}
	}
}

func TestCommentCompositionButtonsAfterSelectionReplacement(t *testing.T) {
	for _, surface := range []string{"floating", "embedded"} {
		for _, mode := range []string{"compose_click", "commit_while_pressed"} {
			t.Run(surface+"/"+mode, func(t *testing.T) {
				f := openComment(t, surface)
				if err := f.state.Select(f.doc, selected("first", 5, 10)); err != nil {
					t.Fatal(err)
				}
				f.Frame()
				f.Type("Draft")
				click := func() {
					if err := f.Click(f.button); err != nil {
						t.Fatal(err)
					}
				}
				switch mode {
				case "compose_click":
					f.batch(f.start, click)
					f.checkEditing(t, "Draft")
					f.batch(f.end, click)
					f.checkFinished(t, "Draft", true)
				case "commit_while_pressed":
					f.start()
					r, ok := f.Find(f.button)
					if !ok {
						t.Fatalf("missing %q", f.button)
					}
					pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					f.Press(pt, 0)
					f.commit()
					f.Release(pt)
					f.checkEditing(t, "Draft中")
					click()
					f.checkFinished(t, "Draft中", true)
				}
			})
		}
	}
}

func TestCommentUnclaimedTextKeyDuringComposition(t *testing.T) {
	f := openComment(t, "embedded")
	key := func() { f.Key(ui.Ctrl|ui.Alt, ui.KeyEnter) }
	f.batch(f.start, key)
	f.checkEditing(t, "Draft")
	if f.unclaimed != 0 {
		t.Fatal("candidate key reached the overlay")
	}
	f.batch(f.end, key)
	if f.unclaimed != 1 {
		t.Fatal("editor kept an unrelated chord after composition ended")
	}
}

func TestCommentShortcutAfterDragCancel(t *testing.T) {
	for _, mods := range []ui.Modifiers{ui.Ctrl, ui.Super, 0} {
		f := openComment(t, "embedded")
		r, ok := f.Find("Drag item")
		if !ok {
			t.Fatal("missing drag source")
		}
		f.Press(ui.Point{X: r.X + 4, Y: r.Y + 4}, 0)
		f.MoveTo(ui.Point{X: r.X + 24, Y: r.Y + 4})
		f.Key(0, ui.KeyEscape)
		f.Release(ui.Point{X: r.X + 24, Y: r.Y + 4})
		f.checkEditing(t, "Draft")
		key := ui.KeyEnter
		if mods == 0 {
			key = ui.KeyEscape
		}
		f.batch(func() { f.Key(mods, key) }, f.start)
		f.checkFinished(t, "Draft", mods != 0)
	}
}

func TestReadOnlyDiscardsPendingCommentAction(t *testing.T) {
	for _, surface := range []string{"floating", "embedded", "review"} {
		for _, gesture := range []string{"shortcut", "button"} {
			t.Run(surface+"/"+gesture, func(t *testing.T) {
				f := openComment(t, surface)
				f.start()
				f.commit()
				if gesture == "button" {
					r, ok := f.Find(f.button)
					if !ok {
						t.Fatalf("missing %q", f.button)
					}
					pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
					f.Press(pt, 0)
					f.readOnly.Set(true)
					f.Release(pt)
				} else {
					f.readOnly.Set(true)
					f.Key(ui.Ctrl, ui.KeyEnter)
				}
				f.readOnly.Set(false)
				f.Frame()
				if f.review {
					notes := f.state.Notes()
					if len(notes) != 1 || notes[0].Comment != "Draft中" || f.Focused(f.field) {
						t.Fatalf("read-only transition changed notes or focus: %+v", notes)
					}
				} else if f.state.Draft() != "Draft中" || len(f.state.Notes()) != 0 {
					t.Fatalf("unavailable reader accepted stale action: draft=%q notes=%+v", f.state.Draft(), f.state.Notes())
				}
			})
		}
	}
}

func TestCommentContentLayerCandidateKeysWithArrivalCount(t *testing.T) {
	for _, surface := range []string{"floating", "embedded", "review"} {
		t.Run(surface, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Draft")
			field := "Annotation comment"
			review := surface == "review"
			if review {
				field = "Annotation 1"
				if _, err := st.Collect(); err != nil {
					t.Fatal(err)
				}
			}

			arrived := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape) {
						arrived++
					}
				}).Children(func() {
					if review {
						annotation.Review(&st, d, annotation.ReviewOptions{})
					} else {
						annotation.Reader(&st, d, annotation.ReaderOptions{
							Embedded: surface == "embedded",
						})
					}
				})
			}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if err := tt.Click(field); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyEnd)
			if !tt.Focused(field) {
				t.Fatalf("precondition: %q not focused", field)
			}

			// Start IME composition and send unmodified Enter & Escape directly
			// through KeyPress/KeyRelease (bypassing Tester.Key's platform filter).
			tt.Compose("中文", 2)
			for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
				prev := arrived
				tt.KeyPress(0, key)
				tt.KeyRelease(0, key)
				// Floating popovers live in an overlay layer above the root Column, so
				// verify arrival via the non-floating surfaces and verify full state guard
				// across all three surfaces.
				if surface != "floating" && arrived != prev+1 {
					t.Fatalf("unmodified %v did not reach content layer: arrived %d->%d", key, prev, arrived)
				}
				if _, ok := tt.AccessByRole(ui.RoleTextField, field); !ok || !tt.Focused(field) {
					t.Fatalf("content-layer candidate %v lost focused editor", key)
				}
				if review {
					if notes := st.Notes(); len(notes) != 1 || notes[0].Comment != "Draft" {
						t.Fatalf("candidate %v mutated review comment: %+v", key, notes)
					}
				} else if st.Draft() != "Draft" || len(st.Notes()) != 0 {
					t.Fatalf("candidate %v mutated draft or collected: draft=%q notes=%+v", key, st.Draft(), st.Notes())
				}
			}

			// End composition: unmodified Enter must insert a newline, then Escape must finish/cancel.
			tt.Compose("", 0)
			tt.KeyPress(0, ui.KeyEnter)
			tt.KeyRelease(0, ui.KeyEnter)
			if review {
				if notes := st.Notes(); len(notes) != 1 || notes[0].Comment != "Draft\n" {
					t.Fatalf("post-composition Enter did not insert newline in review: %+v", notes)
				}
			} else if st.Draft() != "Draft\n" {
				t.Fatalf("post-composition Enter did not insert newline in reader draft: %q", st.Draft())
			}

			tt.KeyPress(0, ui.KeyEscape)
			tt.KeyRelease(0, ui.KeyEscape)
			if _, ok := tt.AccessByRole(ui.RoleTextField, field); ok {
				t.Fatal("post-composition Escape did not close comment editor")
			}
		})
	}
}

func TestCommentSingleHandlerNoFrameCompositionSequencing(t *testing.T) {
	for _, tc := range []struct {
		name           string
		startBeforeKey bool
		wantEditing    bool
	}{
		{"compose_then_escape_same_handler", true, true},
		{"end_compose_then_escape_same_handler", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			st.SetDraft("Draft")
			order := make([]string, 0, 2)
			arrived := 0
			var tt *testkit.Harness
			tt = testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputCompose {
						order = append(order, "compose")
					}
					if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
						order = append(order, "escape")
						arrived++
					}
				}).Children(func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{
						Embedded: true,
					})
					ui.Button("Drive").KeepFocus().OnClick(func() {
						if tc.startBeforeKey {
							tt.Compose("中文", 2)
						} else {
							tt.Compose("", 0)
						}
						tt.KeyPress(0, ui.KeyEscape)
						tt.KeyRelease(0, ui.KeyEscape)
					})
				})
			}, testkit.WithSize(460, 720), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if err := tt.Click("Annotation comment"); err != nil {
				t.Fatal(err)
			}
			if !tc.startBeforeKey {
				tt.Compose("中文", 2)
			}
			order = order[:0]
			arrived = 0
			if err := tt.Click("Drive"); err != nil {
				t.Fatal(err)
			}
			if arrived != 1 || len(order) < 2 || order[0] != "compose" || order[1] != "escape" {
				t.Fatalf("single-handler event order mismatch: arrived=%d order=%v", arrived, order)
			}
			_, stillOpen := tt.AccessByRole(ui.RoleTextField, "Annotation comment")
			if stillOpen != tc.wantEditing {
				t.Fatalf("single-handler editing=%t, want %t (draft=%q)", stillOpen, tc.wantEditing, st.Draft())
			}
		})
	}
}
