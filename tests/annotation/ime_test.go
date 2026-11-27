package annotation_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

type commentEditor struct {
	*ui.Tester
	state         annotation.State
	field, button string
	review        bool
	next          []func()
	readOnly      bool
	unclaimed     int
}

func openComment(t *testing.T, surface string) *commentEditor {
	t.Helper()
	d := document(t, "v1")
	f := &commentEditor{field: "Annotation comment", button: "Add annotation", review: surface == "review"}
	if err := f.state.Select(d, selected("first", 0, 4)); err != nil {
		t.Fatal(err)
	}
	f.state.Draft = "Draft"
	if f.review {
		f.field, f.button = "Annotation 1", "Done"
		if _, err := f.state.Collect(); err != nil {
			t.Fatal(err)
		}
	}
	build := 0
	f.Tester = ui.NewTester(func(c *ui.Context) {
		build++
		if f.review {
			annotation.Review(c, &f.state, d, annotation.ReviewOptions{ReadOnly: f.readOnly, ReduceMotion: true})
		} else {
			annotation.Reader(c, &f.state, d, annotation.ReaderOptions{Embedded: surface == "embedded", ReadOnly: f.readOnly, ReduceMotion: true})
		}
		handle := ui.Box(c).Size(80, 30).KeepFocus().Label("Drag item").Drag("item")
		if handle.OverlayShortcut(ui.Ctrl|ui.Alt, ui.KeyEnter) {
			f.unclaimed++
		}
		if !f.readOnly {
			unhandled := func() { t.Fatal("annotation shortcut reached the window") }
			c.OnWindowShortcut(ui.Ctrl, ui.KeyEnter, unhandled)
			c.OnWindowShortcut(ui.Super, ui.KeyEnter, unhandled)
			c.OnWindowShortcut(0, ui.KeyEscape, unhandled)
		}
		// Clipboard completions dispatch these events against one built view.
		frame := build
		for _, send := range f.next {
			c.WriteClipboardThen("", func(err error) {
				if err != nil || frame != build {
					t.Fatalf("input batch interrupted: builds %d, %d, error %v", frame, build, err)
				}
				send()
			})
		}
		f.next = nil
	}, 460, 720)
	f.SetLocale("en")
	if err := f.Click(f.field); err != nil {
		t.Fatal(err)
	}
	f.Key(ui.Ctrl, ui.KeyEnd)
	return f
}

func (f *commentEditor) batch(events ...func()) {
	f.next = events
	f.Frame()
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
	} else if f.state.Draft != text || len(f.state.Notes()) != 0 {
		t.Fatalf("editing draft = %q, notes = %+v", f.state.Draft, f.state.Notes())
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
	} else if len(notes) != 0 || f.state.Draft != "" {
		t.Fatalf("cancel left notes = %+v, draft = %q", notes, f.state.Draft)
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
					x, y := r.X+r.W/2, r.Y+r.H/2
					f.Press(x, y)
					f.commit()
					f.Release(x, y)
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
		f.Press(r.X+4, r.Y+4)
		f.Move(r.X+24, r.Y+4)
		f.Key(0, ui.KeyEscape)
		f.Release(r.X+24, r.Y+4)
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
				f.batch(func() {
					if gesture == "shortcut" {
						f.Key(ui.Ctrl, ui.KeyEnter)
					} else if err := f.Click(f.button); err != nil {
						t.Fatal(err)
					}
				}, func() { f.readOnly = true })
				f.readOnly = false
				f.Frame()
				if f.review {
					notes := f.state.Notes()
					if len(notes) != 1 || notes[0].Comment != "Draft中" || f.Focused(f.field) {
						t.Fatalf("read-only transition changed notes or focus: %+v", notes)
					}
				} else if f.state.Draft != "Draft中" || len(f.state.Notes()) != 0 {
					t.Fatalf("unavailable reader accepted stale action: draft=%q notes=%+v", f.state.Draft, f.state.Notes())
				}
			})
		}
	}
}
