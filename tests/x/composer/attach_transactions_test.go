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

func attachHarness(t testing.TB, st *composer.State, o composer.Options) *testkit.Harness {
	t.Helper()
	t.Cleanup(st.Close)
	o.Attachments.Enabled, o.Attachments.InlineAnchors = prop.True, prop.True
	return testkit.NewToolbar(t, 860, 480, false, func() { composer.Composer(st, o) })
}

func TestAttachPasteTransaction(t *testing.T) {
	for _, replacement := range []string{"", "[Old]", "new draft"} {
		t.Run("replace-"+replacement, func(t *testing.T) {
			st := composer.NewState()
			first := st.AddPastedSnippet("first")
			st.InsertAttachmentAnchor(first.ID, "paste", "", "[Old]", "", 0, 0)
			var sent composer.SubmitEvent
			tt := attachHarness(t, st, composer.Options{SubmitShortcut: composer.SubmitEnter, OnSubmit: func(ev composer.SubmitEvent) { sent = ev }, Attachments: composer.AttachmentOptions{OnAttachmentsChange: func() {
				if replacement != "" {
					st.ReplaceDraft(replacement)
				}
			}}})
			click(t, tt, "Message composer")
			tt.Key(ui.Cmd, ui.KeyA)
			text := strings.Repeat("Q", 700)
			tt.SetClipboard(text)
			tt.Key(ui.Cmd, ui.KeyV)
			tt.Frame()
			tt.Frame()
			if replacement != "" {
				a, b := st.TextSelection()
				if st.Text != replacement || a != len(replacement) || a != b || len(st.References()) != 0 {
					t.Fatalf("new draft %q selection %d:%d refs %v", st.Text, a, b, st.References())
				}
				return
			}
			tt.Key(0, ui.KeyEnter)
			if len(sent.PastedSnippets) != 1 || sent.PastedSnippets[0].Text != text || len(sent.References) != 1 {
				t.Fatalf("submitted %d cards and %v", len(sent.PastedSnippets), sent.References)
			}
		})
	}
}

func TestAttachAnchorReplacement(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	st.InsertAttachmentAnchor("a", "file", "", "[X]", "", 0, 0)
	st.InsertAttachmentAnchor("b", "file", "", "[X]", "", -1, -1)
	st.InsertAttachmentAnchor("c", "file", "", "[X]", "", 0, 3)
	if refs := st.References(); len(refs) != 2 || refs[0].ID != "c" || refs[1].ID != "b" || st.AnchorToken("a") != "" {
		t.Fatalf("refs %v", refs)
	}
}

func TestAttachLegacyCategory(t *testing.T) {
	st := composer.NewState()
	sn := st.AddPastedSnippet("payload")
	st.ReplaceDraftWithReferences("[P]", []composer.Reference{{ID: sn.ID, Trigger: composer.TriggerAttachment, Token: "[P]", RuneEnd: 3, Meta: map[string]string{"anchor_kind": "paste"}}})
	tt := attachHarness(t, st, composer.Options{})
	st.Text = ""
	st.Refresh()
	tt.Frame()
	if len(st.PastedSnippets()) != 0 {
		t.Fatal("orphaned snippet")
	}
}

func TestAttachSourceOwnership(t *testing.T) {
	for _, mode := range []string{"same", "other", "offline", "foreign stash"} {
		t.Run(mode, func(t *testing.T) {
			a, b := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(a.Close)
			t.Cleanup(b.Close)
			a.Replace([]dropzone.Item{{ID: "1", Name: "old.txt"}})
			b.Replace([]dropzone.Item{{ID: "1", Name: "new.txt"}})
			st := composer.NewState()
			t.Cleanup(st.Close)
			source := ui.NewSignal(a)
			tt := testkit.NewToolbar(t, 800, 480, false, func() {
				ui.DynamicOn(source.Get, func(files *dropzone.State) {
					if files != nil {
						composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}})
					}
				})
			})
			st.InsertAttachmentAnchor("1", "file", "", "[Old]", "", 0, 0)
			tt.Frame()
			if mode == "offline" || mode == "foreign stash" {
				if !st.SelectDraftSlot(1) {
					t.Fatal("setup switch failed")
				}
				st.ReplaceDraft("second")
				tt.Frame()
				if mode == "offline" {
					source.Set(nil)
				} else {
					source.Set(b)
				}
				tt.Frame()
				if st.SelectDraftSlot(0) || st.Text != "second" || st.DraftSlotSummaries(2)[0].AttachmentCount != 1 || b.Len() != 1 {
					t.Fatal("lost stash or changed unrelated files")
				}
				source.Set(a)
				tt.Frame()
				if !st.SelectDraftSlot(0) || !a.HasItem("1") {
					t.Fatal("could not restore original selection")
				}
				return
			}
			source.Set(nil)
			tt.Frame()
			if mode == "same" {
				source.Set(a)
			} else {
				source.Set(b)
			}
			tt.Frame()
			if (len(st.References()) == 1) != (mode == "same") {
				t.Errorf("refs after remount %v", st.References())
			}
			st.Text = ""
			st.Refresh()
			tt.Frame()
			if b.Len() != 1 || a.HasItem("1") != (mode == "other") {
				t.Fatalf("wrong file removed a=%d b=%d", a.Len(), b.Len())
			}
		})
	}
}

func TestAttachStashReentry(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	files.Replace([]dropzone.Item{{ID: "orig", Name: "old"}})
	st := composer.NewState()
	armed := true
	attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Dropzone: dropzone.Options{OnChange: func(items []dropzone.ItemSummary) {
		if armed && len(items) == 0 {
			armed = false
			files.Replace([]dropzone.Item{{ID: "new", Name: "new"}})
		}
	}}}})
	if st.SelectDraftSlot(1) || !files.HasItem("new") || st.DraftSlotIndex() != 0 {
		t.Fatal("slot switch overwrote replacement")
	}
}

func TestAttachClearAllReentry(t *testing.T) {
	st := composer.NewState()
	var slots []int
	attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{OnAttachmentsChange: func() { slots = append(slots, st.DraftSlotIndex()); st.AddPastedSnippet("new") }}})
	st.SelectDraftSlot(1)
	slots = nil
	st.ClearAllDraftSlots()
	if len(slots) != 1 || slots[0] != 0 || len(st.PastedSnippets()) != 1 {
		t.Fatalf("callbacks %v snippets %v", slots, st.PastedSnippets())
	}
}

func TestAttachFileRemoveReentry(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	files.Replace([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	st.InsertAttachmentAnchor("x", "file", "", "[x]", "", 0, 0)
	var edits []string
	tt := attachHarness(t, st, composer.Options{OnTextChange: func(v string) { edits = append(edits, v) }, Attachments: composer.AttachmentOptions{Files: files, Dropzone: dropzone.Options{OnRemove: func(dropzone.Item) { st.ReplaceDraft("host") }}}})
	click(t, tt, "Remove x.txt")
	if st.Text != "host" || len(edits) > 0 {
		t.Fatalf("draft %q edits %v", st.Text, edits)
	}
}

func TestAttachCardIdentity(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	st.ToggleDraftAttachmentIncluded("da-1")
	card := st.AddDraftAttachment(composer.QueuedAttachment{Name: "first"})
	st.AddDraftAttachment(composer.QueuedAttachment{ID: card.ID, Name: "second"})
	if len(st.DraftAttachments()) != 1 || st.IsDraftAttachmentIncluded("unknown") || st.DraftEmpty(false) || len(st.IncludedDraftAttachments()) != 1 {
		t.Fatalf("cards %v included %v", st.DraftAttachments(), st.IncludedDraftAttachments())
	}
}

func TestAttachScopeAndChanges(t *testing.T) {
	st := composer.NewState()
	for _, i := range []int{0, 1} {
		st.SelectDraftSlot(i)
		st.AddDraftAttachment(composer.QueuedAttachment{ID: "a", Name: "a.txt"})
	}
	var counts []int
	tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{OnAttachmentsChange: func() { counts = append(counts, len(st.IncludedDraftAttachments())) }}})
	const scope = "Select attachments and references for next send"
	click(t, tt, scope)
	st.SelectDraftSlot(0)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Toggle all") {
		t.Error("scope leaked across slots")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	click(t, tt, "a.txt")
	tt.Frame()
	click(t, tt, scope)
	click(t, tt, "Toggle all")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	click(t, tt, "Remove a.txt")
	if len(counts) != 3 || counts[0] != 0 || counts[1] != 1 || counts[2] != 0 {
		t.Fatalf("attachment callbacks %v", counts)
	}
}

func TestAttachPreviewChange(t *testing.T) {
	st := composer.NewState()
	tt := attachHarness(t, st, composer.Options{})
	click(t, tt, "Message composer")
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Frame()
	a := st.AddDraftAttachment(composer.QueuedAttachment{Name: "item"})
	tt.Frame()
	tt.Frame()
	if !tt.HasText("1 attachments") {
		t.Errorf("missing attachment in preview %v", tt.Texts())
	}
	st.RemoveDraftAttachment(a.ID)
	tt.Frame()
	if tt.HasText("1 attachments") {
		t.Fatal("preview retains removed card")
	}
	st.ReplaceDraft("abc\rdef")
	if got := st.DraftSlotSummaries(2)[1].Preview; got != "abc" {
		t.Fatalf("preview %q", got)
	}
}

func TestAttachPlanAction(t *testing.T) {
	st := composer.NewState()
	var actions []string
	tt := attachHarness(t, st, composer.Options{Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{{ID: "plan", Label: "Plan toggle", IsPlanMode: true}}), OnAction: func(id string) { actions = append(actions, id) }}})
	click(t, tt, "More actions")
	st.SetPlanMode(true)
	tt.Frame()
	tt.Frame()
	if row, ok := tt.AccessNamed("Plan toggle"); !ok || !row.Selected {
		t.Error("open menu did not select plan")
	}
	click(t, tt, "Plan toggle")
	if st.PlanMode || len(actions) != 0 {
		t.Fatalf("plan=%t actions=%v", st.PlanMode, actions)
	}
}

func TestAttachPendingAnchorIdentity(t *testing.T) {
	st := composer.NewState()
	tt := attachHarness(t, st, composer.Options{})
	st.ReplaceDraft("same")
	card := st.AddDraftAttachment(composer.QueuedAttachment{Name: "card"})
	st.QueueAttachmentAnchor(card.ID, "file", "card")
	st.ReplaceDraft("same")
	tt.Frame()
	tt.Frame()
	if st.Text != "same" {
		t.Errorf("queued anchor crossed replacement: %q", st.Text)
	}
	st.ReplaceDraft("原稿")
	for _, name := range []string{"alpha", "beta", "gamma"} {
		sn := st.AddPastedSnippet(name)
		st.QueueAttachmentAnchor(sn.ID, "paste", name)
	}
	tt.Frame()
	tt.Frame()
	refs := st.References()
	if len(refs) != 3 || refs[0].RuneStart != 2 || refs[1].RuneStart != refs[0].RuneEnd+1 || refs[2].RuneStart != refs[1].RuneEnd+1 {
		t.Fatalf("batch %q refs %v", st.Text, refs)
	}
	if a, b := st.TextSelection(); a != b || b != refs[2].RuneEnd {
		t.Errorf("caret %d:%d", a, b)
	}
}

func TestAttachHiddenReferenceRetainsPress(t *testing.T) {
	st := composer.NewState()
	st.ReplaceDraftWithReferences("@x", []composer.Reference{{ID: "x", Trigger: composer.TriggerMention, Token: "@x", RuneEnd: 2}})
	st.AddDraftAttachment(composer.QueuedAttachment{ID: "doc", Name: "doc.txt"})
	tt := attachHarness(t, st, composer.Options{})
	r, ok := tt.Find("doc.txt")
	if !ok {
		t.Fatal("no card")
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.MoveTo(p)
	tt.Press(p, 0)
	st.Text = "prefix @x"
	st.Refresh()
	tt.Frame()
	tt.Release(p)
	tt.Frame()
	if st.IsDraftAttachmentIncluded("doc") {
		t.Error("moving a hidden reference interrupted a card press")
	}
}

func TestAttachDockResize(t *testing.T) {
	st := composer.NewState()
	for _, name := range []string{"one", "two", "three"} {
		st.AddDraftAttachment(composer.QueuedAttachment{Name: name})
	}
	tt := attachHarness(t, st, composer.Options{})
	measure := func(w int) float32 {
		tt.Resize(float32(w), 480)
		tt.Frame()
		tt.Frame()
		r, _ := tt.Find("Select attachments and references for next send")
		return r.W
	}
	widths := map[int]float32{}
	for w := 300; w >= 220; w -= 10 {
		widths[w] = measure(w)
	}
	for w := 220; w <= 300; w += 10 {
		if got := measure(w); got != widths[w] {
			t.Fatalf("at %d scope width %g vs %g", w, got, widths[w])
		}
	}
}

func TestClearDraftInAttachmentChange(t *testing.T) {
	for _, op := range []string{"current", "all"} {
		t.Run(op, func(t *testing.T) {
			st := composer.NewState()
			calls := 0
			clearDraft := st.ClearDraft
			if op == "all" {
				clearDraft = st.ClearAllDraftSlots
			}
			attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{OnAttachmentsChange: func() {
				calls++
				if calls < 3 {
					clearDraft()
				}
			}}})
			st.ClearAttachments(nil)
			if calls != 1 {
				t.Fatalf("nested clears triggered %d notifications", calls)
			}
		})
	}
}
