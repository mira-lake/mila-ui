package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func TestVisualSelectionAfterProjectionChange(t *testing.T) {
	for _, mode := range []string{"shorten", "wrap"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			full := ui.NewSignal(true)
			f.opts.Completion.DisableShortRefs = full.Get
			f.opts.VerbatimWrap = prop.True
			f.remount()
			steps := 4
			if mode == "wrap" {
				f.state.ReplaceDraft("abc אבג [[x]]")
			} else {
				const token = "@dir/file.go"
				f.state.ReplaceDraftWithReferences("abc אבג def "+token, []composer.Reference{{ID: "file", Trigger: composer.TriggerMention, Token: token, FullToken: token, RuneStart: 12, RuneEnd: 24}})
				steps = 3
			}
			f.Frame()
			f.MustFocus("Message composer")
			f.editor.SetTextSelection(6, 6)
			for range steps {
				f.Key(ui.Shift, ui.KeyRight)
			}
			if mode == "wrap" {
				f.state.WrapSelectionVerbatim()
			} else {
				full.Set(false)
			}
			f.Frame()
			a, b := f.state.TextSelection()
			f.Type("Z")
			if a != b || !strings.Contains(f.state.Text, "אבג") || !strings.Contains(f.state.Text, "Z") || mode == "shorten" && !strings.HasSuffix(f.state.Text, "@file.go") {
				t.Fatalf("selection=%d..%d text=%q", a, b, f.state.Text)
			}
		})
	}
}
func TestUndoPillPublishesSelectionBeforeSlotSwitch(t *testing.T) {
	f := newCompletionInputTest(t)
	const text = "hi @alice world"
	st := &f.state
	st.ReplaceDraftWithReferences(text, []composer.Reference{{ID: "u", Trigger: composer.TriggerMention, Token: "@alice", RuneStart: 3, RuneEnd: 9}})
	var a, b int
	f.opts.OnTextChange = func(v string) {
		if v == text {
			a, b = st.TextSelection()
			if !st.SelectDraftSlot(1) {
				t.Fatal("leave")
			}
		}
	}
	f.remount()
	f.MustFocus("Message composer")
	f.editor.SetTextSelection(3, 11)
	f.Key(0, ui.KeyBackspace)
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if !st.SelectDraftSlot(0) {
		t.Fatalf("undo did not switch slots: %q", st.Text)
	}
	f.Frame()
	if x, y := st.TextSelection(); a != 3 || b != 9 || x != 3 || y != 9 {
		t.Fatalf("callback=%d..%d restored=%d..%d", a, b, x, y)
	}
}

func TestArmedReferenceInMixedDirectionDraft(t *testing.T) {
	f := newCompletionInputTest(t)
	f.state.ReplaceDraftWithReferences("אבג hi @alice", []composer.Reference{{ID: "u", Trigger: composer.TriggerMention, Token: "@alice", RuneStart: 7, RuneEnd: 13}})
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyEnd)
	f.Key(0, ui.KeyBackspace)
	f.Frame()
	if a, b := f.state.TextSelection(); a != 7 || b != 13 {
		t.Fatalf("not armed: %d..%d", a, b)
	}
	if !f.state.SelectDraftSlot(1) || !f.state.SelectDraftSlot(0) {
		t.Fatal("switch")
	}
	f.Frame()
	if a, b := f.state.TextSelection(); a != 7 || b != 13 {
		t.Fatalf("lost armed reference: %d..%d", a, b)
	}
}

func TestCompletionSelectionBeforeQueuedPaste(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True}
	a, b := -1, -1
	f.onSelect = func(composer.Reference) { a, b = f.state.TextSelection() }
	f.remount()
	f.MustFocus("Message composer")
	f.state.ReplaceDraft("@a")
	f.Frame()
	f.Key(0, ui.KeyEnter)
	x, y := f.state.TextSelection()
	if f.state.Text != "@alpha.go " || a != 10 || b != 10 || x != 10 || y != 10 {
		t.Errorf("text=%q OnSelect=%d,%d after=%d,%d", f.state.Text, a, b, x, y)
	}
	sn := f.state.AddPastedSnippet("payload")
	f.state.QueueAttachmentAnchor(sn.ID, "paste", "payload")
	f.Frame()
	f.Frame()
	if len(f.state.References()) != 2 {
		t.Fatalf("text=%q refs=%v", f.state.Text, f.state.References())
	}
}
