package composer_test

import (
	"reflect"
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestOrchestrationSnapshotOwnsMergedMessages(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)

	head := s.EnqueueBlock("first", nil, nil)
	ref := composer.Reference{
		ID: "doc", Trigger: composer.TriggerMention, Token: "@doc", RuneEnd: 4,
		Meta: map[string]string{"path": "guide.md"},
	}
	attachment := composer.QueuedAttachment{ID: "note", Kind: "file", Name: "note.txt"}
	other := s.EnqueueBlock("@doc details", []composer.Reference{ref}, []composer.QueuedAttachment{attachment})
	if !s.MergeBlocks(other.ID, head.ID) {
		t.Fatal("could not merge turns")
	}
	ref.Meta["path"] = "edited input"
	other.Messages[0].Attachments[0].Name = "edited enqueue result"

	first := s.OrchestrationBlocks()
	second := s.OrchestrationBlocks()
	peek, ok := s.NextDispatchableBlock()
	if !ok || len(first) != 1 || len(first[0].Messages) != 2 {
		t.Fatalf("merged queue = %+v, dispatchable = %v", first, ok)
	}
	m := &first[0].Messages[1]
	if len(m.References) != 1 || len(m.Attachments) != 1 {
		t.Fatalf("second merged message = %+v", m)
	}
	m.Text = "edited snapshot"
	m.References[0].Token = "@changed"
	m.References[0].Meta["path"] = "changed.md"
	m.Attachments[0].Name = "changed.txt"
	first[0] = composer.TurnBlock{}

	ref.Meta = map[string]string{"path": "guide.md"}
	want := composer.TurnBlock{
		ID: head.ID, Kind: composer.TurnBlockMessage,
		Messages: []composer.QueuedMessage{
			{ID: head.Messages[0].ID, Text: "first"},
			{
				ID: other.Messages[0].ID, Text: "@doc details",
				References: []composer.Reference{ref}, Attachments: []composer.QueuedAttachment{attachment},
			},
		},
	}
	if !reflect.DeepEqual(peek, want) {
		t.Fatalf("dispatch snapshot = %+v, want %+v", peek, want)
	}
	peek.Messages[1].References[0].Meta["path"] = "edited dispatch snapshot"
	popped, ok := s.PopNextBlock()
	if !ok || !reflect.DeepEqual(popped, want) || !reflect.DeepEqual(second, []composer.TurnBlock{want}) {
		t.Fatalf("popped = %+v (%v), second snapshot = %+v, want %+v", popped, ok, second, want)
	}
}

func TestOrchestrationSnapshotEmptyCollections(t *testing.T) {
	var absent *composer.State
	var s composer.State
	t.Cleanup(s.Close)
	if absent.OrchestrationBlocks() != nil || s.OrchestrationBlocks() != nil {
		t.Fatal("an empty queue should return a nil snapshot")
	}
	s.EnqueueBlock("plain", []composer.Reference{}, []composer.QueuedAttachment{})
	s.EnqueueBarrier("")
	blocks := s.OrchestrationBlocks()
	if len(blocks) != 2 || len(blocks[0].Messages) != 1 {
		t.Fatalf("queue = %+v", blocks)
	}
	message, barrier := blocks[0].Messages[0], blocks[1]
	if message.References != nil || message.Attachments != nil {
		t.Fatalf("empty message collections = %+v", message)
	}
	if barrier.Kind != composer.TurnBlockBarrier || barrier.Label != "/compact" ||
		barrier.Messages == nil || len(barrier.Messages) != 0 {
		t.Fatalf("barrier = %#v", barrier)
	}
}

func TestOrchestrationRequeueRetainsAttachmentPayloads(t *testing.T) {
	var source, destination composer.State
	t.Cleanup(source.Close)
	t.Cleanup(destination.Close)
	paste := composer.PastedSnippet{ID: "lines", Preview: "first", Text: "first\nsecond"}
	block := source.EnqueueSubmission(composer.SubmitEvent{
		Text:           "review",
		Attachments:    []dropzone.ItemSummary{{ID: "file", Name: "note.txt", Path: "docs/note.txt"}},
		PastedSnippets: []composer.PastedSnippet{paste},
	})
	removed, ok := source.RemoveBlock(block.ID)
	if !ok || len(removed.Messages) != 1 || len(removed.Messages[0].Attachments) != 2 {
		t.Fatalf("removed = %+v (%v)", removed, ok)
	}
	message := removed.Messages[0]
	requeued := destination.EnqueueBlock(message.Text, message.References, message.Attachments)
	message.Attachments[0] = composer.QueuedAttachment{}
	message.Attachments[1] = composer.QueuedAttachment{}

	steered, ok := destination.SteerBlock(requeued.ID)
	if !ok || len(steered.Messages) != 1 || len(steered.Messages[0].Attachments) != 2 {
		t.Fatalf("steered = %+v (%v)", steered, ok)
	}
	atts := steered.Messages[0].Attachments
	if file, ok := atts[0].File(); !ok || file.Path != "docs/note.txt" {
		t.Fatalf("queued file = %+v (%v)", file, ok)
	}
	if got, ok := atts[1].PastedSnippet(); !ok || got != paste {
		t.Fatalf("queued paste = %+v (%v), want %+v", got, ok, paste)
	}
}

func TestPolicySubmissionRetainsAttachments(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	paste := composer.PastedSnippet{ID: "paste", Preview: "first", Text: "first\nsecond"}
	ev := composer.SubmitEvent{
		Text:             "review",
		DraftAttachments: []composer.QueuedAttachment{{ID: "doc", Kind: "file", Name: "document"}},
		Attachments:      []dropzone.ItemSummary{{ID: "file", Name: "note.txt", Path: "docs/note.txt"}},
		PastedSnippets:   []composer.PastedSnippet{paste},
	}
	block := s.EnqueueSubmissionWithPolicy(ev, composer.TurnSourceUser, composer.QueuePriorityAgentFirst, true)
	atts := block.Messages[0].Attachments
	if len(atts) != 3 || atts[0].ID != "doc" {
		t.Fatalf("queued attachments = %+v, want draft, file, and paste", atts)
	}
	for _, a := range []composer.QueuedAttachment{atts[0], atts[2]} {
		if _, ok := a.FileSummary(); ok {
			t.Fatalf("unexpected file payload for %q", a.ID)
		}
	}
	if summary, ok := atts[1].FileSummary(); !ok || summary.Path != "docs/note.txt" || summary.HasData {
		t.Fatalf("queued path summary = %+v (%v)", summary, ok)
	}
	if file, ok := atts[1].File(); !ok || file.Path != "docs/note.txt" {
		t.Fatalf("queued file = %+v", file)
	}
	if got, ok := atts[2].PastedSnippet(); !ok || got != paste {
		t.Fatalf("queued paste = %+v", got)
	}
}
