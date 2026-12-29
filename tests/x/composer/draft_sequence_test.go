package composer_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

// The host model owns the text and file names for each slot and the
// temporary queue edit. Only generated input updates this model.
type expectedDraft struct {
	text  string
	files []string
}

func TestDraftSequences(t *testing.T) {
	const sequences = 48
	for seed := range sequences {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { walkComposer(t, rand.New(rand.NewPCG(173, uint64(seed)))) })
	}
}

func walkComposer(t *testing.T, r *rand.Rand) {
	f := newCompletionInputTest(t)
	st := &f.state
	enabled := ui.NewSignal(true)
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	var actual, want []string
	var slots [2]expectedDraft
	var edit *expectedDraft
	slot := 0
	var clearOnSubmit, clearOnType, remount bool
	var nested func()
	var trace []string
	t.Cleanup(func() {
		if t.Failed() {
			t.Log(trace)
		}
	})
	names := func(items []dropzone.ItemSummary) []string {
		var list []string
		for _, i := range items {
			list = append(list, i.Name)
		}
		return list
	}
	event := func(kind string, names []string) string { return fmt.Sprintf("%s%v", kind, names) }
	f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, InlineAnchors: prop.True, Files: files, OnAttachmentsChange: func() {
		actual = append(actual, event("files", names(files.Summaries())))
		if nested != nil {
			fn := nested
			nested = nil
			fn()
		}
		if remount {
			remount = false
			f.structID.Set(f.structID.Peek() + 1)
			ui.Flush()
		}
	}}
	f.opts.OnTextChange = func(text string) {
		actual = append(actual, "text "+text)
		if clearOnType {
			clearOnType = false
			st.ClearAttachments(files)
		}
	}
	f.onSubmit = func(e composer.SubmitEvent) {
		actual = append(actual, event("submit "+e.Text, names(e.Attachments)))
		for _, a := range e.Attachments {
			if b, ok := e.AttachmentData(a.ID); !ok || string(b) != a.Name {
				t.Fatalf("payload %s = %q", a.Name, b)
			}
		}
		if len(e.PastedSnippets) != 0 || len(e.References) != 0 {
			t.Fatal("unexpected material")
		}
		if clearOnSubmit {
			files.Clear()
			st.ReplaceDraft("")
		}
	}
	f.remount()
	st.ReplaceDraft("home")
	slots[0].text = "home"
	f.Frame()
	check := func(d *expectedDraft) {
		t.Helper()
		f.Frame()
		if st.Text != d.text || !slices.Equal(names(files.Summaries()), d.files) || st.DraftSlotIndex() != slot || st.HasActiveCheckout() != (edit != nil) || !slices.Equal(actual, want) {
			t.Fatalf("draft=%q files=%v events=%q, want %q %v %q", st.Text, names(files.Summaries()), actual, d.text, d.files, want)
		}
		actual, want = nil, nil
	}
	observe := func(d *expectedDraft) {
		if enabled.Peek() {
			want = append(want, event("files", d.files))
		}
	}
	changed := func(d *expectedDraft) { want = append(want, "text "+d.text) }
	focus := func() { f.MustFocus("Message composer"); f.Key(ui.Cmd, ui.KeyEnd) }
	setFiles := func(d *expectedDraft, names ...string) {
		d.files = names
		var items []dropzone.Item
		for _, name := range names {
			items = append(items, dropzone.Item{ID: name, Name: name, Data: []byte(name)})
		}
		files.Replace(items)
		observe(d)
	}
	const actions = "type select undo add remove label replace-label clear clear-type callback switch draft enter leave toggle source paste submit send enable-label replace-file compose pause reenter bidi"
	choices := strings.Fields(actions)
	for i := range 12 {
		d := &slots[slot]
		if edit != nil {
			d = edit
		}
		word := fmt.Sprintf("s%dv%d", slot, i)
		name := word + ".txt"
		op := choices[r.IntN(len(choices))]
		if !enabled.Peek() && op != "enable-label" && op != "type" && op != "submit" {
			op = "toggle"
		}
		if edit != nil && (op == "enter" || op == "switch" || op == "reenter" || op == "source" || op == "submit" || op == "send") {
			op = "leave"
		}
		if op == "leave" && edit == nil {
			op = "enter"
		}
		if op == "source" && len(slots[1-slot].files) > 0 {
			op = "switch"
		}
		if (op == "submit" || op == "send" || op == "undo") && d.text == "" {
			op = "type"
		}
		trace = append(trace, op)
		focus()
		switch op {
		case "compose", "pause":
			f.Compose(word, len(word))
			if op == "compose" {
				f.Type(word)
			} else {
				f.SetWindowHidden(true)
				f.Frame()
				f.SetWindowHidden(false)
				f.Frame()
			}
			d.text += word
			changed(d)
		case "reenter":
			if len(slots[1-slot].files) == 0 {
				setFiles(d, name)
				break
			}
			nested = func() {
				if !st.SelectDraftSlot(1 - slot) {
					t.Fatal("callback switch")
				}
				st.ClearAttachments(files)
			}
			st.ClearAttachments(files)
			d.files = nil
			observe(d)
			slot = 1 - slot
			d = &slots[slot]
			observe(d)
			d.files = nil
			observe(d)
		case "bidi":
			text := d.text + "abc אבג def"
			st.ReplaceDraft(text)
			f.Frame()
			focus()
			f.editor.SetTextSelection(len(d.text)+6, len(d.text)+6)
			for range 3 {
				f.Key(ui.Shift, ui.KeyRight)
			}
			f.remount()
			f.MustFocus("Message composer")
			f.Type(word)
			d.text += "abc אבג " + word + "def"
			changed(d)
			check(d)
			d.text = word
			st.ReplaceDraft(word)
		case "type", "select", "undo":
			prev := d.text
			a, z := len(prev), len(prev)
			if op == "select" || op == "undo" {
				a = r.IntN(len(prev) + 1)
				z = a + r.IntN(len(prev)-a+1)
				if op == "undo" {
					a, z = 0, len(prev)
				}
				f.editor.SetTextSelection(a, z)
			}
			f.Type(word)
			d.text = prev[:a] + word + prev[z:]
			changed(d)
			if op == "undo" {
				check(d)
				next := d.text
				f.Key(ui.Cmd, ui.KeyZ)
				d.text = prev
				changed(d)
				check(d)
				f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				d.text = next
				changed(d)
			}
		case "add", "callback":
			remount = op == "callback"
			setFiles(d, append(slices.Clone(d.files), name)...)
		case "remove":
			if len(d.files) == 0 {
				setFiles(d, name)
				check(d)
			}
			n := r.IntN(len(d.files))
			files.Remove(d.files[n])
			d.files = slices.Delete(d.files, n, n+1)
			observe(d)
		case "clear", "clear-type":
			if op == "clear-type" {
				if len(d.files) == 0 {
					setFiles(d, name)
					check(d)
					focus()
				}
				clearOnType = true
				f.batch(func() { f.Type("/"); f.Type(word) })
				d.text += "/"
				changed(d)
				d.files = nil
				observe(d)
				d.text += word
				changed(d)
			} else {
				st.ClearAttachments(files)
				d.files = nil
				observe(d)
			}
		case "switch":
			old := d
			slot = 1 - slot
			d = &slots[slot]
			if !st.SelectDraftSlot(slot) {
				t.Fatal("slot")
			}
			if len(old.files)+len(d.files) > 0 {
				observe(d)
			}
		case "draft":
			st.ReplaceDraft(word)
			d.text = word
			f.Frame()
			f.Key(ui.Cmd, ui.KeyZ)
		case "enter":
			if !st.CheckoutBlock(st.EnqueueBlock(word, nil, nil).ID) {
				t.Fatal("checkout")
			}
			edit = &expectedDraft{text: word}
			if len(d.files) > 0 {
				observe(edit)
			}
			d = edit
		case "leave":
			home := &slots[slot]
			if r.IntN(2) == 0 {
				if !st.CommitCheckout() {
					t.Fatal("commit")
				}
				blocks := st.OrchestrationBlocks()
				msg := blocks[len(blocks)-1].Messages[0]
				if msg.Text != d.text || len(msg.Attachments) != len(d.files) {
					t.Fatalf("queue=%+v", msg)
				}
				for i, a := range msg.Attachments {
					item, ok := a.File()
					if !ok || item.Name != d.files[i] || string(item.Data) != d.files[i] {
						t.Fatalf("queued file %d = %q %q, want %q", i, item.Name, item.Data, d.files[i])
					}
				}
			} else if !st.CancelCheckout() {
				t.Fatal("cancel")
			}
			if len(home.files)+len(d.files) > 0 {
				observe(home)
			}
			d = home
			edit = nil
		case "toggle":
			enabled.Set(!enabled.Peek())
		case "source":
			files = dropzone.NewState()
			t.Cleanup(files.Close)
			d.files = nil
			f.opts.Attachments.Files = files
			f.remount()
		case "paste":
			st.ClearAttachments(files)
			d.files = nil
			observe(d)
			check(d)
			focus()
			body := strings.Repeat(word+"\n", 12)
			f.SetClipboard(body)
			f.Key(ui.Cmd, ui.KeyV)
			f.Frame()
			observe(d)
			d.text += "[Paste 1]"
			changed(d)
			check(d)
			rows := st.PastedSnippets()
			if len(rows) != 1 || rows[0].Text != body || !st.RestorePastedSnippet(rows[0].ID) {
				t.Fatal("paste")
			}
			d.text = strings.TrimSuffix(d.text, "[Paste 1]") + body
		case "submit", "send":
			clearOnSubmit = op == "send"
			f.Key(ui.Cmd, ui.KeyEnter)
			sent := d.files
			if !enabled.Peek() {
				sent = nil
			}
			want = append(want, event("submit "+d.text, sent))
			if clearOnSubmit {
				*d = expectedDraft{}
				observe(d)
				f.Frame()
				f.Key(ui.Cmd, ui.KeyZ)
			}
		case "label", "replace-label", "enable-label", "replace-file":
			if !enabled.Peek() {
				enabled.Set(true)
				f.Frame()
			}
			if op == "enable-label" {
				st.ClearAttachments(files)
				d.files = nil
				observe(d)
				check(d)
			}
			if op == "replace-file" {
				setFiles(d, name)
			} else {
				setFiles(d, name, "other.txt")
				check(d)
				focus()
			}
			prev := d.text
			if op == "enable-label" {
				enabled.Set(false)
				f.Frame()
				f.batch(func() { enabled.Set(true); st.QueueAttachmentAnchor(name, "file", name) })
				f.Frame()
				f.Frame()
				if len(st.References()) != 1 {
					t.Fatal("queued label")
				}
				d.text += "[File 1]"
				changed(d)
			} else {
				st.InsertAttachmentAnchor(name, "file", name, "[A]", "", -1, -1)
				d.text += "[A]"
			}
			check(d)
			if op == "replace-label" {
				st.InsertAttachmentAnchor("other.txt", "file", "", "[B]", "", len(prev), len(prev)+3)
				d.text = prev + "[B]"
				check(d)
				f.Key(ui.Cmd, ui.KeyZ)
				d.text = prev + "[A]"
				changed(d)
				check(d)
			}
			f.Key(ui.Cmd, ui.KeyZ)
			d.text = prev
			if op == "replace-file" {
				d.files = nil
				observe(d)
			}
			changed(d)
		}
		check(d)
	}
	switch r.IntN(16) {
	case 0:
		checkAttachmentFocus(t, "overlay")
	case 1:
		checkReplacementObserver(t, "tree")
	}
}
