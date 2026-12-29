package composer_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestGeneratedAttachmentIDsShareTheDraftNamespace(t *testing.T) {
	for _, prefix := range []string{"da-", "paste-"} {
		t.Run(prefix, func(t *testing.T) {
			var s composer.State
			t.Cleanup(s.Close)
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			files.Replace([]dropzone.Item{{ID: prefix + "1", Name: "notes.txt"}})
			testkit.NewToolbar(t, 720, 480, false, func() {
				composer.Composer(&s, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}})
			})
			s.QueueAttachmentAnchor(prefix+"2", "file", "pending")
			s.InsertAttachmentAnchor(prefix+"3", "file", "anchor", "[Bound]", "Bound", -1, -1)
			card := s.AddDraftAttachment(composer.QueuedAttachment{ID: prefix + "4", Name: "supplied"})
			var id string
			if prefix == "paste-" {
				id = s.AddPastedSnippet("new paste").ID
				s.RemovePastedSnippet(id)
			} else {
				id = s.AddDraftAttachment(composer.QueuedAttachment{Name: "new card"}).ID
				s.RemoveDraftAttachment(id)
			}
			cards := s.DraftAttachments()
			if id != prefix+"5" || files.Len() != 1 || s.AnchorToken(prefix+"3") != "[Bound]" || len(cards) != 1 || cards[0].ID != card.ID {
				t.Fatalf("generated %q, file count %d, cards %+v", id, files.Len(), cards)
			}
		})
	}
}

func TestImportedAttachmentSequenceSurvivesRemovalAndRestoration(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	block := s.EnqueueSubmission(composer.SubmitEvent{Text: "queued",
		PastedSnippets:   []composer.PastedSnippet{{ID: "paste-720", Text: "restored"}, {ID: "da-68", Text: "explicit cross-kind ID"}},
		DraftAttachments: []composer.QueuedAttachment{{ID: "da-99"}, {ID: "paste-004"}},
	})
	if !s.CheckoutBlock(block.ID) {
		t.Fatal("could not check out attachments")
	}
	for _, id := range []string{"paste-720", "da-68"} {
		if !s.RemovePastedSnippet(id) {
			t.Fatalf("lost imported snippet %q", id)
		}
	}
	for _, id := range []string{"da-99", "paste-004"} {
		if !s.RemoveDraftAttachment(id) {
			t.Fatalf("lost imported card %q", id)
		}
	}
	for _, want := range []struct{ paste, card string }{{"paste-721", "da-100"}, {"paste-722", "da-101"}} {
		if got := s.AddPastedSnippet("new").ID; got != want.paste {
			t.Fatalf("paste ID %q, want %q", got, want.paste)
		}
		if got := s.AddDraftAttachment(composer.QueuedAttachment{}).ID; got != want.card {
			t.Fatalf("card ID %q, want %q", got, want.card)
		}
		if !s.CancelCheckout() || !s.CheckoutBlock(block.ID) {
			t.Fatal("checkout restoration failed")
		}
	}
}

func TestSnippetPreviewEqualsFoldedFirstLine(t *testing.T) {
	preview := func(text string) string {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
		for line := range strings.SplitSeq(text, "\n") {
			line = strings.Join(strings.Fields(line), " ")
			if line == "" {
				continue
			}
			if utf8.RuneCountInString(line) > 44 {
				n := 0
				for i := range line {
					if n == 43 {
						return line[:i] + "…"
					}
					n++
				}
			}
			return line
		}
		return ""
	}
	pieces := []string{"", "甲", "🦊", "\u00a0", "\t", " ", "\r", "\n", "\xff", "e\u0301", strings.Repeat("a", 42), strings.Repeat("甲", 43), strings.Repeat("🦊", 44), strings.Repeat("z", 45)}
	var s composer.State
	defer s.Close()
	for _, a := range pieces {
		for _, b := range pieces {
			for _, c := range pieces {
				text := a + b + c
				sn := s.AddPastedSnippet(text)
				if sn.Preview != preview(text) || sn.Text != text || sn.CharCount != utf8.RuneCountInString(text) {
					t.Fatalf("text %q: preview=%q, want=%q", text, sn.Preview, preview(text))
				}
				s.RemovePastedSnippet(sn.ID)
			}
		}
	}
}

func TestEditorFileChangeUndo(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
	openDraftTrigger(t, f, "@")
	f.Key(0, ui.KeyEnter)
	if len(f.state.References()) != 1 {
		t.Fatal("no completion")
	}
	f.Key(ui.Cmd, ui.KeyA)
	f.Key(0, ui.KeyBackspace)
	files.Clear()
	f.Frame()
	f.Key(ui.Cmd, ui.KeyZ)
	if f.state.Text != "@alpha.go " || len(f.state.References()) != 1 {
		t.Fatalf("undo %q %v", f.state.Text, f.state.References())
	}
}
