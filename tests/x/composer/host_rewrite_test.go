package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestOverlappingFileNamesKeepUnchangedReference(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "a", Name: "Review Notes.txt", Data: []byte("A")},
		{ID: "b", Name: "Notes.txt", Data: []byte("B")},
	})
	t.Cleanup(files.Close)

	s := composer.NewState()
	t.Cleanup(s.Close)
	s.ReplaceDraft("Review both  and ")

	if !s.InsertAttachmentAnchor(
		"a", "file", "", "Review Notes.txt", "", 12, 12,
	) || !s.InsertAttachmentAnchor(
		"b", "file", "", "Notes.txt", "", -1, -1,
	) {
		t.Fatal("insert")
	}

	var sent []composer.SubmitEvent
	h := testkit.NewToolbar(t, 800, 480, false, func() {
		ui.Button("Keep second").OnClick(func() {
			s.Text = strings.Replace(
				s.Text, "both Review Notes.txt and ", "", 1,
			)
			s.Refresh()
		})

		composer.Composer(s, composer.Options{
			Attachments: composer.AttachmentOptions{
				Enabled:       prop.True,
				Files:         files,
				InlineAnchors: prop.True,
			},
			OnSubmit: func(e composer.SubmitEvent) {
				sent = append(sent, e)
			},
		})
	})

	if s.Text != "Review both Review Notes.txt and Notes.txt" ||
		len(s.References()) != 2 {
		t.Fatal(s.Text, s.References())
	}

	h.MustClick("Keep second")
	h.MustFocus("Message composer")
	h.Key(ui.Cmd, ui.KeyEnter)

	if len(sent) != 1 ||
		len(sent[0].Attachments) != 1 ||
		len(sent[0].References) != 1 {
		t.Fatalf("sent=%+v", sent)
	}

	e := sent[0]
	r := e.References[0]

	if e.Text != "Review Notes.txt" ||
		r.ID != "b" || r.RuneStart != 7 ||
		e.Attachments[0].ID != "b" ||
		files.HasItem("a") || !files.HasItem("b") {
		t.Fatalf(
			"text=%q ref=%s@%d sent=%s A=%v B=%v",
			e.Text, r.ID, r.RuneStart, e.Attachments[0].ID,
			files.HasItem("a"), files.HasItem("b"),
		)
	}
}

func TestHostRewriteDropsStaleSelection(t *testing.T) {
	for _, mode := range []string{"queue", "slot", "remount"} {
		t.Run(mode, func(t *testing.T) {
			s := composer.NewState()
			t.Cleanup(s.Close)
			s.ReplaceDraft("first task\nnext")
			mount := ui.NewSignal(0)

			h := testkit.NewToolbar(t, 800, 480, false, func() {
				ui.Button("Queue selection").OnClick(func() {
					a, b := s.TextSelection()
					if a != 0 || b != 10 {
						t.Fatalf("initial selection %d..%d", a, b)
					}

					block := s.EnqueueBlock(s.Text[a:b], nil, nil)
					s.Text = strings.TrimSpace(s.Text[b:])
					s.Refresh()

					if mode == "remount" {
						mount.Set(1)
					} else if mode == "queue" {
						if !s.CheckoutBlock(block.ID) {
							t.Fatal("checkout")
						}
					} else if !s.SelectDraftSlot(1) {
						t.Fatal("switch")
					}
				})

				ui.DynamicOn(mount.Get, func(int) { composer.Composer(s, composer.Options{}) })
			})

			h.MustFocus("Message composer")
			h.Key(ui.Cmd, ui.KeyHome)
			h.Key(ui.Shift, ui.KeyEnd)
			h.MustClick("Queue selection")

			if mode == "queue" {
				if s.Text != "first task" || !s.CancelCheckout() {
					t.Fatal("cancel", s.Text)
				}
			} else if mode == "slot" && !s.SelectDraftSlot(0) {
				t.Fatal("return")
			}

			h.Frame()
			if s.Text != "next" {
				t.Fatal(s.Text)
			}

			h.MustFocus("Message composer")
			a, b := s.TextSelection()
			h.Type("!")

			if s.Text != "next!" {
				t.Fatalf(
					"restored %d..%d, after typing %q",
					a, b, s.Text,
				)
			}
		})
	}
}

func TestHostEditMatchesWholeFileNames(t *testing.T) {
	for _, tc := range []struct{ mode, prefix, a, b, suffix, edited, want string }{
		{"trailing edit", "Review both ", "Review Notes.txt", "Notes.txt", "", "Review Notes.txt!", "a"},
		{"both ends", "See ", "Review Notes.txt", "Notes.txt", "", "Check Review Notes.txt and Notes.txt!", "ab"},
		{"overlap", "1 ", "foo-bar", "bar-baz", " 2", "foo-bar-baz 3", ""},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			files := mountAttachmentFiles(t, f)
			files.Replace([]dropzone.Item{{ID: "a", Name: tc.a}, {ID: "b", Name: tc.b}})
			st := &f.state
			st.ReplaceDraft(tc.prefix + " and " + tc.suffix)
			st.InsertAttachmentAnchor("a", "file", tc.a, tc.a, "", len(tc.prefix), len(tc.prefix))
			at := len(st.Text) - len(tc.suffix)
			st.InsertAttachmentAnchor("b", "file", tc.b, tc.b, "", at, at)
			f.Frame()
			if len(st.References()) != 2 {
				t.Fatal("initial references", st.Text)
			}
			st.Text = tc.edited
			st.Refresh()
			f.Frame()
			var sent composer.SubmitEvent
			f.onSubmit = func(e composer.SubmitEvent) { sent = e }
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyEnter)
			var ids, refs string
			for _, a := range sent.Attachments {
				ids += a.ID
			}
			for _, r := range sent.References {
				refs += r.ID
			}
			if sent.Text != tc.edited || ids != tc.want || refs != tc.want || files.Len() != len(tc.want) {
				t.Fatalf("sent=%q refs=%s files=%s want=%s", sent.Text, refs, ids, tc.want)
			}
		})
	}
}

func TestHostRewriteDiscardsPendingSelection(t *testing.T) {
	for _, mode := range []string{"queue", "slot", "pill"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			st := &f.state
			if mode == "pill" {
				st.ReplaceDraftWithReferences("hi @alice", []composer.Reference{{Trigger: composer.TriggerMention, ID: "user", Token: "@alice", RuneStart: 3, RuneEnd: 9}})
			} else {
				st.ReplaceDraft("first task\nnext")
			}
			f.Frame()
			f.MustFocus("Message composer")
			if mode == "pill" {
				f.Key(ui.Cmd, ui.KeyEnd)
			} else {
				f.editor.SetTextSelection(0, 10)
			}
			f.batch(func() {
				if mode == "pill" {
					f.Key(0, ui.KeyBackspace)
				} else if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) {
					t.Fatal("prepare")
				}
				if a, b := st.TextSelection(); a == b {
					t.Fatalf("expected selection, got %d", a)
				}
				st.Text = "next"
				st.Refresh()
				if mode == "queue" {
					if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
						t.Fatal("checkout")
					}
				} else if !st.SelectDraftSlot(1) {
					t.Fatal("leave")
				}
			})
			if mode == "queue" && !st.CancelCheckout() || mode != "queue" && !st.SelectDraftSlot(0) {
				t.Fatal("return")
			}
			f.Frame()
			f.MustFocus("Message composer")
			f.Type("!")
			if st.Text != "next!" {
				t.Fatalf("after typing %q", st.Text)
			}
		})
	}
}
