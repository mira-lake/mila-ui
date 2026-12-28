package composer_test

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestMergedCheckoutPreservesMessages(t *testing.T) {
	for _, action := range []string{"save", "switch"} {
		t.Run(action, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			a := st.EnqueueBlock("one\n\n二\n", nil, nil)
			b := st.EnqueueBlock("\nthree\n四", nil, nil)
			next := st.EnqueueBlock("next", nil, nil)
			if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
				t.Fatal("cannot open merged turn")
			}
			if action == "switch" {
				if !st.CheckoutBlock(next.ID) {
					t.Fatal("cannot switch to next turn")
				}
			} else if !st.CommitCheckout() {
				t.Fatal("cannot save merged turn")
			}
			got, ok := st.NextDispatchableBlock()
			want := []composer.QueuedMessage{a.Messages[0], b.Messages[0]}
			if !ok || got.ID != a.ID || !reflect.DeepEqual(got.Messages, want) {
				t.Fatalf("next turn = %+v, want %s with %+v", got, a.ID, want)
			}
		})
	}
}

func TestMergedCheckoutOverviewAndSplit(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.ReplaceDraft("unsent")
		f.state.EnqueueBlock("one\n\n二\n", nil, nil)
		f.state.EnqueueBlock("two", nil, nil)
		f.state.EnqueueBlock("三\nthree", nil, nil)
	})
	st := f.state
	t.Cleanup(st.Close)
	blocks := st.OrchestrationBlocks()
	want := []composer.QueuedMessage{blocks[0].Messages[0], blocks[1].Messages[0], blocks[2].Messages[0]}
	click(t, tt, "Manage queue and batch merge")
	for _, label := range []string{"#3 三", "#1 one", "#2 two"} {
		tt.MustClickRole(ui.RoleCheckBox, label)
	}
	click(t, tt, "Merge selected")
	tt.MustFocus("#1 one")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if st.Text != want[0].Text || !tt.HasText("Message 1/3") || !tt.MustAccessByRole(ui.RoleButton, "Previous message").Disabled {
		t.Fatalf("first message = %q, banner %v", st.Text, tt.Texts())
	}
	st.SetSubmitShortcut(composer.SubmitModEnter)
	tt.Frame()
	click(t, tt, "Next message")
	if st.Text != "two" || !tt.Focused("Message composer") || !tt.HasText("Message 2/3") {
		t.Fatalf("second message = %q, banner %v", st.Text, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("改过 📝")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	tt.Type("e\u0301 中")
	click(t, tt, "Next message")
	if st.Text != want[2].Text || !tt.HasText("Message 3/3") || !tt.MustAccessByRole(ui.RoleButton, "Next message").Disabled {
		t.Fatalf("third message = %q, banner %v", st.Text, tt.Texts())
	}
	if _, ok := st.NextDispatchableBlock(); ok || st.SplitBlock(blocks[0].ID) || !reflect.DeepEqual(st.OrchestrationBlocks()[0].Messages, want) {
		t.Fatal("uncommitted changes escaped the checkout")
	}
	click(t, tt, "Previous message")
	want[1].Text = "改过 📝\n\ne\u0301 中"
	if !st.CheckoutBlock(blocks[0].ID) || st.Text != want[1].Text || f.changes != 2 {
		t.Fatalf("revisited edit = %q, queue changes = %d", st.Text, f.changes)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	got, ok := st.NextDispatchableBlock()
	if !ok || got.ID != blocks[0].ID || !reflect.DeepEqual(got.Messages, want) || st.Text != "unsent" || len(f.submits) != 0 || f.changes != 3 {
		t.Fatalf("turn = %+v, draft = %q, submits=%v changes=%d", got, st.Text, f.submits, f.changes)
	}
	if !st.SplitBlock(got.ID) {
		t.Fatal("cannot split edited messages")
	}
	for _, msg := range want {
		got, ok := st.PopNextBlock()
		if !ok || !reflect.DeepEqual(got.Messages, []composer.QueuedMessage{msg}) {
			t.Fatalf("split dispatch = %+v, want %+v", got, msg)
		}
	}
}

func TestMergedCheckoutReverseDragAndCancel(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, nil)
		f.state.EnqueueBlock("beta", nil, nil)
		f.state.ReplaceDraft("main")
	})
	st := f.state
	t.Cleanup(st.Close)
	blocks := st.OrchestrationBlocks()
	src, dst := queuePillBounds(t, tt, "#1 alpha"), queuePillBounds(t, tt, "#2 beta")
	tt.Press(ui.Point{X: src.X + 12, Y: src.Center().Y}, 0)
	tt.MoveTo(dst.Center())
	tt.Release(dst.Center())
	want := []composer.QueuedMessage{blocks[1].Messages[0], blocks[0].Messages[0]}
	if !st.CheckoutBlock(blocks[1].ID) || st.Text != "beta" {
		t.Fatalf("reverse merge checkout: %+v", st.OrchestrationBlocks())
	}
	tt.Frame()
	tt.Type(" pending")
	click(t, tt, "Next message")
	tt.Type(" unsaved")
	other := st.EnqueueBlock("other", nil, nil)
	if !st.ReorderBlock(other.ID, 0) || st.MergeBlocks(other.ID, blocks[1].ID) {
		t.Fatal("incorrect queue protection")
	}
	tt.Frame()
	if !tt.HasText("Editing queue item #2") || !tt.HasText("Message 2/2") {
		t.Fatalf("lost active position: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if st.HasActiveCheckout() || st.Text != "main" {
		t.Fatalf("cancel left draft %q", st.Text)
	}
	if next, ok := st.PopNextBlock(); !ok || next.ID != other.ID {
		t.Fatalf("reordered turn = %+v", next)
	}
	if got, ok := st.PopNextBlock(); !ok || got.ID != blocks[1].ID || !reflect.DeepEqual(got.Messages, want) {
		t.Fatalf("cancel changed merged messages: %+v, want %+v", got, want)
	}
}

func TestMergedCheckoutClearMessage(t *testing.T) {
	for _, end := range []string{"save", "switch"} {
		t.Run(end, func(t *testing.T) {
			f, tt := setupOrchestration(t, 420, 480, nil)
			st := f.state
			t.Cleanup(st.Close)
			st.ReplaceDraft("unsent")
			a, b, next := st.EnqueueBlock("a", nil, nil), st.EnqueueBlock("b", nil, nil), st.EnqueueBlock("c", nil, nil)
			if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
				t.Fatal("cannot open merged turn")
			}
			st.ReplaceDraft("edited")
			tt.Frame()
			click(t, tt, "Next message")
			st.ReplaceDraft(" \n")
			tt.Frame()
			want := []composer.QueuedMessage{{ID: a.Messages[0].ID, Text: "edited"}}
			if end == "save" {
				click(t, tt, "Enter · Save")
			} else {
				if !st.CheckoutBlock(next.ID) || !st.CancelCheckout() {
					t.Fatal("cannot switch and cancel")
				}
				want = append(want, b.Messages[0])
			}
			if st.HasActiveCheckout() || st.Text != "unsent" {
				t.Fatalf("%s did not restore the draft: %q", end, st.Text)
			}
			if got, ok := st.PopNextBlock(); !ok || got.ID != a.ID || !reflect.DeepEqual(got.Messages, want) {
				t.Fatalf("%s = %+v, want %+v", end, got, want)
			}
		})
	}
}

func TestMergedCheckoutFilePreparation(t *testing.T) {
	st, files := composer.NewState(), dropzone.NewState()
	t.Cleanup(files.Close)
	tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files}})
	a := st.EnqueueBlock("a", nil, nil)
	b := st.EnqueueBlock("b", nil, nil)
	extra := st.EnqueueBlock("other", nil, nil)
	if !st.MergeBlocks(b.ID, a.ID) || !st.CheckoutBlock(a.ID) {
		t.Fatal("cannot open merged turn")
	}
	tt.Frame()
	click(t, tt, "Next message")
	prev := tt.MustAccessByRole(ui.RoleButton, "Previous message").Bounds.Center()
	tt.Press(prev, 0)
	if !files.EnqueuePNGBytes(nil, "new.png", makeTestPNG(t, 64, 64, color.RGBA{A: 255}), dropzone.BatchOptions{}) {
		t.Fatal("cannot start file preparation")
	}
	if !files.PendingAsync() || st.CommitCheckout() || st.CheckoutBlock(extra.ID) {
		t.Fatal("pending attachment did not protect the checkout")
	}
	tt.Release(prev)
	if st.Text != "b" {
		t.Fatalf("navigated away from pending file to %q", st.Text)
	}
	files.FlushAsync()
	tt.Frame()
	click(t, tt, "Previous message")
	if st.Text != "a" || files.Len() != 0 || !st.CommitCheckout() {
		t.Fatal("prepared file moved to first message or prevented saving")
	}
	got, ok := st.PopNextBlock()
	if !ok || len(got.Messages) != 2 || len(got.Messages[0].Attachments) != 0 || len(got.Messages[1].Attachments) != 1 {
		t.Fatalf("after preparation: %+v", got)
	}
	if file, ok := got.Messages[1].Attachments[0].File(); !ok || file.Name != "new.png" || len(file.Data) == 0 {
		t.Fatalf("prepared file = %q, %d bytes", file.Name, len(file.Data))
	}
}

func TestMergedCheckoutAnchoredFileBytes(t *testing.T) {
	st, files := composer.NewState(), dropzone.NewState()
	t.Cleanup(files.Close)
	var blocks []composer.TurnBlock
	tt := attachHarness(t, st, composer.Options{
		Attachments:    composer.AttachmentOptions{Files: files},
		SubmitShortcut: composer.SubmitEnter,
		OnSubmit: func(event composer.SubmitEvent) {
			blocks = append(blocks, st.EnqueueSubmission(event))
			st.ClearDraft()
			files.Clear()
		},
	})
	// Same name, ID and token, distinct file bytes and reference metadata.
	for _, text := range []string{"猫", "📝二"} {
		files.Replace([]dropzone.Item{{ID: "file", Name: "file.txt", Data: []byte(text)}})
		st.ReplaceDraft(text + "\n")
		if !st.InsertAttachmentAnchor("file", "file", text, "[file]", "file", -1, -1) {
			t.Fatal("cannot insert anchor")
		}
		tt.Frame()
		tt.MustFocus("Message composer")
		tt.Key(0, ui.KeyEnter)
	}
	files.Replace([]dropzone.Item{{ID: "file", Name: "home.txt", Data: []byte("home")}})
	st.ReplaceDraft("home")
	if len(blocks) != 2 || !st.MergeBlocks(blocks[1].ID, blocks[0].ID) || !st.CheckoutBlock(blocks[0].ID) {
		t.Fatalf("cannot open turns: %+v", blocks)
	}
	tt.Frame()
	click(t, tt, "Next message")
	if data, ok := files.ItemData("file"); !ok || string(data) != "📝二" || st.AnchorToken("file") != "[file]" {
		t.Fatalf("second message has %q with anchor %q", data, st.AnchorToken("file"))
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("updated")
	click(t, tt, "Previous message")
	if data, ok := files.ItemData("file"); !ok || string(data) != "猫" || st.AnchorToken("file") != "[file]" {
		t.Fatalf("first message has %q with anchor %q", data, st.AnchorToken("file"))
	}
	tt.Key(0, ui.KeyEnter)
	if data, ok := files.ItemData("file"); !ok || string(data) != "home" || st.Text != "home" || st.HasActiveCheckout() {
		t.Fatalf("restored %q with %q", st.Text, data)
	}
	want := []composer.QueuedMessage{blocks[0].Messages[0], blocks[1].Messages[0]}
	want[1].Text += "\nupdated"
	got, ok := st.NextDispatchableBlock()
	if !ok || !reflect.DeepEqual(got.Messages, want) {
		t.Fatalf("dispatch = %+v, want %+v", got, want)
	}
	for i, text := range []string{"猫", "📝二"} {
		msg := got.Messages[i]
		file, ok := msg.Attachments[0].File()
		if !ok || string(file.Data) != text || len(msg.References) != 1 || msg.References[0].ID != file.ID || msg.References[0].Label != text {
			t.Fatalf("message %d: file=%q, references=%+v", i, file.Data, msg.References)
		}
	}

	// A new selection can reuse the ID and name, but the old anchor
	// belongs to the retired selection.
	if !st.CheckoutBlock(got.ID) {
		t.Fatal("cannot reopen merged turn")
	}
	tt.Frame()
	click(t, tt, "Next message")
	files.Replace([]dropzone.Item{{ID: "file", Name: "file.txt", Data: []byte("new")}})
	tt.Frame()
	click(t, tt, "Previous message")
	if !st.CommitCheckout() {
		t.Fatal("cannot save file replacement")
	}
	got, ok = st.PopNextBlock()
	if !ok || len(got.Messages) != 2 || !reflect.DeepEqual(got.Messages[0], want[0]) || len(got.Messages[1].Attachments) != 1 {
		t.Fatalf("replacing a file changed the wrong message: %+v", got)
	}
	if file, ok := got.Messages[1].Attachments[0].File(); !ok || string(file.Data) != "new" || len(got.Messages[1].References) != 0 {
		t.Fatalf("replacement file=%q, references=%+v", file.Data, got.Messages[1].References)
	}
}

func TestMergedCheckoutDirection(t *testing.T) {
	f, tt := setupOrchestration(t, 800, 480, func(f *orchFixture) {
		a := f.state.EnqueueBlock("one", nil, nil)
		for _, text := range []string{"two", "three"} {
			b := f.state.EnqueueBlock(text, nil, nil)
			if !f.state.MergeBlocks(b.ID, a.ID) {
				t.Fatal("merge failed")
			}
		}
		if !f.state.CheckoutBlock(a.ID) {
			t.Fatal("checkout failed")
		}
	})
	t.Cleanup(f.state.Close)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	click(t, tt, "Next message")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("draft")
	tt.MoveTo(ui.Point{})
	const scale = 3
	tt.SetScale(scale)
	prev := tt.MustAccessByRole(ui.RoleButton, "Previous message")
	next := tt.MustAccessByRole(ui.RoleButton, "Next message")
	editor := tt.MustAccessByRole(ui.RoleTextField, "Message composer")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		tt.SetDirection(dir)
		rtl := dir == ui.RightToLeft
		p, n := tt.MustAccessByRole(ui.RoleButton, prev.Name), tt.MustAccessByRole(ui.RoleButton, next.Name)
		e := tt.MustAccessByRole(ui.RoleTextField, editor.Name)
		if p.ID != prev.ID || n.ID != next.ID || e.ID != editor.ID {
			t.Errorf("direction %v replaced controls: previous=%d/%d next=%d/%d editor=%d/%d", dir, p.ID, prev.ID, n.ID, next.ID, e.ID, editor.ID)
		}
		if !e.Focused || f.state.Text != "draft" || e.Value != "draft" || !tt.HasText("Message 2/3") {
			t.Fatalf("direction %v disrupted checkout: focused=%t draft=%q editor=%q", dir, e.Focused, f.state.Text, e.Value)
		}
		if p.Disabled || n.Disabled || (p.Bounds.X > n.Bounds.X) != rtl ||
			p.Description != "Previous message · one" || n.Description != "Next message · three" {
			t.Fatalf("direction %v: previous=%q at %v, next=%q at %v", dir, p.Description, p.Bounds, n.Description, n.Bounds)
		}
		// The chevron tip is the ink at the vertical middle of the button.
		img := tt.Image()
		for _, btn := range []ui.AccessInfo{p, n} {
			cx, cy := int(btn.Bounds.Center().X*scale), int(btn.Bounds.Center().Y*scale)
			bg := img.RGBAAt(cx-17, cy)
			left, right := 0, 0
			for _, y := range []int{cy - 1, cy} {
				for dx := range 14 {
					left += testkit.ColorDist(img.RGBAAt(cx-1-dx, y), bg)
					right += testkit.ColorDist(img.RGBAAt(cx+dx, y), bg)
				}
			}
			wantLeft := (btn.Name == prev.Name) != rtl
			if left == right || (left > right) != wantLeft {
				t.Errorf("direction %v %q: left/right ink %d/%d, want left=%t", dir, btn.Name, left, right, wantLeft)
			}
		}
	}
	tt.SetDirection(ui.RightToLeft)
	tt.ClickAt(tt.MustAccessByRole(ui.RoleButton, next.Name).Bounds.Center())
	if f.state.Text != "three" || !tt.MustAccessByRole(ui.RoleButton, next.Name).Disabled {
		t.Fatal("next no longer selects last message")
	}
	click(t, tt, prev.Name)
	if f.state.Text != "draft" || !tt.Focused(editor.Name) {
		t.Fatal("lost pending draft on return")
	}
}
