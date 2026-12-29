package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestDraftSelectionRestore(t *testing.T) {
	for _, op := range []string{"backward", "pill", "all", "batched"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			text := "abc אבג def"
			at, wantA, wantB := 6, 11, 11
			switch op {
			case "backward":
				text = "hello @alice"
				at, wantA, wantB = 5, 3, 5
			case "pill":
				text = "hi @alice end"
				at, wantA, wantB = 3, 3, 9
			case "batched":
				wantA, wantB = 9, 9
			}
			if op == "backward" || op == "pill" {
				start := 3
				if op == "backward" {
					start = 6
				}
				f.state.ReplaceDraftWithReferences(text, []composer.Reference{{Trigger: composer.TriggerMention, ID: "user", Token: "@alice", RuneStart: start, RuneEnd: start + 6}})
			} else {
				f.state.ReplaceDraft(text)
			}
			f.Frame()
			f.MustFocus("Message composer")
			f.editor.SetTextSelection(at, at)
			f.Frame()
			switch op {
			case "backward":
				f.Key(ui.Shift, ui.KeyLeft)
				f.Key(ui.Shift, ui.KeyLeft)
			case "pill":
				f.Key(ui.Shift, ui.KeyRight)
			case "all":
				for range 3 {
					f.Key(ui.Shift, ui.KeyRight)
				}
				f.Key(ui.Cmd, ui.KeyA)
			case "batched":
				f.batch(func() {
					for range 4 {
						f.Key(ui.Shift, ui.KeyRight)
					}
				})
			}
			a, b := f.state.TextSelection()
			if b != wantB || (op == "pill" || op == "backward") && a != wantA {
				t.Fatalf("before=%d..%d", a, b)
			}
			if !f.state.SelectDraftSlot(1) {
				t.Fatal("leave")
			}
			f.Frame()
			if !f.state.SelectDraftSlot(0) {
				t.Fatal("return")
			}
			f.Frame()
			if x, y := f.state.TextSelection(); x != wantA || y != wantB {
				t.Fatalf("before=%d..%d after=%d..%d", a, b, x, y)
			}
		})
	}
}
func TestReferenceDraftFirstLabel(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	f.MustFocus("Message composer")
	f.batch(func() {
		f.state.ReplaceDraftWithReferences("@alice ", []composer.Reference{{Trigger: composer.TriggerMention, ID: "user", Token: "@alice", RuneEnd: 6}})
		sn := f.state.AddPastedSnippet("body")
		f.state.InsertAttachmentAnchor(sn.ID, "paste", "body", "[Log]", "", -1, -1)
	})
	f.Frame()
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if f.state.Text != "@alice " || len(f.state.References()) != 1 {
		t.Fatalf("undo=%q refs=%v", f.state.Text, f.state.References())
	}
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	f.Frame()
	if f.state.Text != "@alice [Log]" || len(f.state.References()) != 2 {
		t.Fatalf("redo=%q refs=%v", f.state.Text, f.state.References())
	}
}
