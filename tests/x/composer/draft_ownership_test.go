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

func TestCheckoutRejectsHostBatch(t *testing.T) {
	for _, mode := range []string{"single", "multiple"} {
		t.Run(mode, func(t *testing.T) {
			single := mode == "single"
			s := composer.NewState()
			f := dropzone.NewStateWithItems([]dropzone.Item{
				{ID: "home", Name: "home.txt"},
			})
			t.Cleanup(f.Close)
			t.Cleanup(s.Close)

			enabled := ui.NewSignal(true)

			image := tinyTestPNG(t)
			h := testkit.NewToolbar(t, 720, 440, false, func() {
				composer.Composer(s, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled: enabled.Get,
						Files:   f,
						Dropzone: dropzone.Options{
							SingleFile: func() bool { return single },
						},
					},
				})

				ui.Text("switch").Label("switch").OnClick(func() {
					enabled.Set(false)
					f.Configure(dropzone.Rules{
						SingleFile: single,
						Accept:     ".png",
					})

					if !f.EnqueuePNGBytes(
						ui.Current(), "host.png", image,
						dropzone.BatchOptions{},
					) {
						t.Error("enqueue failed")
						return
					}
					f.FlushAsync()
				})
			})

			s.ReplaceDraft("home")
			if !s.CheckoutBlock(s.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout")
			}
			h.Frame()

			h.ClickAt(h.MustFind("switch").Center())
			h.Frame()

			if f.Len() != 1 || f.Items()[0].Name != "host.png" {
				t.Fatal("host delivery missing")
			}

			saved := s.CommitCheckout()
			atts := s.OrchestrationBlocks()[0].Messages[0].Attachments

			if saved || len(atts) != 0 ||
				f.Len() != 1 || f.Items()[0].Name != "host.png" {
				t.Fatalf("saved=%t queued=%v live=%v",
					saved, atts, f.Summaries())
			}
		})
	}
}

func TestHiddenCheckoutRemoval(t *testing.T) {
	s := composer.NewState()
	f := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "home", Name: "home.txt"},
	})
	t.Cleanup(f.Close)
	t.Cleanup(s.Close)

	enabled := ui.NewSignal(true)
	var edits []string
	changes := 0

	h := testkit.NewToolbar(t, 720, 440, false, func() {
		composer.Composer(s, composer.Options{
			Attachments: composer.AttachmentOptions{
				Enabled:       enabled.Get,
				Files:         f,
				InlineAnchors: prop.True,
			},
			OnTextChange: func(v string) {
				edits = append(edits, v)
			},
			Orchestration: composer.OrchestrationOptions{
				Enabled: true,
				OnChange: func() {
					changes++
				},
			},
		})
	})

	s.ReplaceDraft("home")
	if !s.CheckoutBlock(s.EnqueueBlock("edit", nil, nil).ID) {
		t.Fatal("checkout")
	}

	f.Replace([]dropzone.Item{
		{ID: "a", Name: "a.txt"},
		{ID: "b", Name: "b.txt"},
	})
	h.Frame()

	if !s.InsertAttachmentAnchor(
		"b", "file", "b.txt", "[b]", "", -1, -1,
	) {
		t.Fatal("anchor")
	}
	h.Frame()

	want := s.Text
	edits = nil

	enabled.Set(false)
	h.Frame()

	if !f.Remove("a") {
		t.Fatal("remove")
	}
	h.Frame()

	enabled.Set(true)
	h.Frame()

	if !f.HasItem("b") || s.Text != want ||
		len(s.References()) != 1 || len(edits) != 0 {
		t.Errorf("want %q got %q refs=%d edits=%q b=%t",
			want, s.Text, len(s.References()), edits,
			f.HasItem("b"))
	}

	changes = 0
	h.MustFocus("Message composer")
	h.Key(0, ui.KeyEscape)
	h.Frame()

	if changes != 1 || s.HasActiveCheckout() ||
		s.Text != "home" || !f.HasItem("home") {
		t.Errorf("active=%v text=%q changes=%d home=%v",
			s.HasActiveCheckout(), s.Text, changes,
			f.HasItem("home"))
	}
}

func TestUndoDraftBoundary(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments.Enabled = prop.True
	f.opts.Attachments.InlineAnchors = prop.True

	var edits []string
	f.opts.OnTextChange = func(v string) {
		edits = append(edits, v)
	}

	f.state.ReplaceDraft("earlier")
	f.remount()
	f.MustFocus("Message composer")

	f.batch(func() {
		f.state.ReplaceDraft("public")
		sn := f.state.AddPastedSnippet("log")
		f.state.InsertAttachmentAnchor(
			sn.ID, "paste", "log", "[Log]", "", -1, -1,
		)
	})

	if f.state.Text != "public[Log]" {
		t.Fatal(f.state.Text)
	}

	edits = nil
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()

	for _, v := range append(edits, f.state.Text) {
		if v != "public" {
			t.Fatalf("draft=%q changes=%q", f.state.Text, edits)
		}
	}
}

func TestVisualSelectionAcrossMounts(t *testing.T) {
	for _, mode := range []string{"slot", "remount"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.state.ReplaceDraft("abc אבג def")
			f.Frame()
			f.MustFocus("Message composer")

			f.editor.SetTextSelection(6, 6)
			for range 3 {
				f.Key(ui.Shift, ui.KeyRight)
			}

			f.Key(ui.Cmd, ui.KeyC)
			if f.Clipboard() != "אב " {
				t.Fatalf("copy=%q", f.Clipboard())
			}

			if mode == "slot" {
				if !f.state.SelectDraftSlot(1) {
					t.Fatal("leave")
				}
				f.Frame()

				if !f.state.SelectDraftSlot(0) {
					t.Fatal("return")
				}
				f.Frame()
			} else {
				f.remount()
			}

			f.MustFocus("Message composer")
			f.Type("Z")

			if !strings.Contains(f.state.Text, "ג") ||
				!strings.Contains(f.state.Text, "Z") {
				t.Fatalf("text=%q", f.state.Text)
			}
		})
	}
}

func TestVisualSelectionAcrossCheckout(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	s.ReplaceDraft("abc אבג def")

	var ed *ui.TextAreaElement
	h := testkit.NewToolbar(t, 720, 440, false, func() {
		composer.Composer(s, composer.Options{
			OnEditor: func(e *ui.TextAreaElement) {
				ed = e
			},
		})
	})

	h.MustFocus("Message composer")
	ed.SetTextSelection(6, 6)
	h.Frame()

	for range 3 {
		h.Key(ui.Shift, ui.KeyRight)
	}

	h.Command("copy")
	start, end := s.TextSelection()
	if h.Clipboard() != "אב " {
		t.Fatalf("before %q range %d..%d", h.Clipboard(), start, end)
	}

	if !s.CheckoutBlock(s.EnqueueBlock("queued", nil, nil).ID) {
		t.Fatal("checkout")
	}
	h.Frame()

	if !s.CancelCheckout() {
		t.Fatal("cancel")
	}
	h.Frame()

	a, z := s.TextSelection()
	h.SetClipboard("")
	h.Command("copy")

	h.Type("Z")
	h.Frame()

	if !strings.Contains(s.Text, "ג") ||
		(a != z && h.Clipboard() != "אב ") {
		t.Errorf("range %d..%d => %d..%d copied=%q text=%q",
			start, end, a, z, h.Clipboard(), s.Text)
	}
}

func TestCheckoutFileAdmission(t *testing.T) {
	for _, mode := range []string{"host", "async host", "save", "cancel", "queue label"} {
		t.Run(mode, func(t *testing.T) {
			f, files := draftWithSelectedFile(t)
			shown := ui.NewSignal(true)
			f.opts.Attachments.Enabled = shown.Get
			f.remount()
			st := &f.state
			if mode == "queue label" {
				id := st.EnqueueSubmission(composer.SubmitEvent{Text: "edit", Attachments: []dropzone.ItemSummary{{ID: "y", Name: "y.txt"}}}).ID
				f.batch(func() {
					if !st.CheckoutBlock(id) {
						t.Fatal("checkout")
					}
					st.QueueAttachmentAnchor("y", "file", "y.txt")
				})
				f.Frame()
				f.Frame()
				f.MustFocus("Message composer")
				if len(st.References()) != 1 {
					t.Fatalf("missing label %q", st.Text)
				}
				f.Key(ui.Cmd, ui.KeyZ)
				f.Frame()
				if !files.HasItem("y") || st.Text != "edit" {
					t.Fatalf("undo=%q files=%v", st.Text, files.Summaries())
				}
				return
			}
			if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout")
			}
			f.Frame()
			host := strings.Contains(mode, "host")
			f.batch(func() {
				if host {
					shown.Set(false)
				}
				if mode == "async host" {
					if !files.EnqueuePNGBytes(nil, "host.png", tinyTestPNG(t), dropzone.BatchOptions{}) {
						t.Fatal("enqueue")
					}
					files.FlushAsync()
				} else {
					files.AddCandidates([]dropzone.Candidate{{Name: "edit.txt", Data: []byte("data")}})
				}
				if !host {
					shown.Set(false)
					files.Configure(dropzone.Rules{})
				}
			})
			if host {
				if st.CommitCheckout() || !st.CancelCheckout() || files.Len() != 1 || files.HasItem("x") || len(st.OrchestrationBlocks()[0].Messages[0].Attachments) != 0 {
					t.Fatalf("host lost %v", files.Summaries())
				}
			} else {
				shown.Set(true)
				f.Frame()
				var ok bool
				if mode == "cancel" {
					ok = st.CancelCheckout()
				} else {
					ok = st.CommitCheckout()
				}
				if !ok || !files.HasItem("x") || mode == "save" && len(st.OrchestrationBlocks()[0].Messages[0].Attachments) != 1 {
					t.Fatalf("ok=%t files=%v", ok, files.Summaries())
				}
			}
		})
	}
}

func TestCheckoutRejectsFilesFromAnotherDraft(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	a, b := composer.NewState(), composer.NewState()
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	active := ui.NewSignal(a)
	h := testkit.NewDeferred(t, func() {
		ui.DynamicOn(active.Get, func(s *composer.State) {
			composer.Composer(s, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files}})
		})
	}, 640, 360)
	h.Frame()
	if !a.CheckoutBlock(a.EnqueueBlock("edit", nil, nil).ID) {
		t.Fatal("checkout")
	}
	h.Frame()
	active.Set(b)
	h.Frame()
	files.AddCandidates([]dropzone.Candidate{{Name: "other.txt", Data: []byte("other")}})
	active.Set(a)
	h.Frame()
	if a.CommitCheckout() || !a.CancelCheckout() || files.Len() != 1 {
		t.Fatal("checkout adopted a file from another draft")
	}
}
