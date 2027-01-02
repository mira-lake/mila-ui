package composer_test

import (
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestGroupedSnippetHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	mountAttachmentFiles(t, f)
	for _, token := range []string{"[One]", "[Two]"} {
		sn := f.state.AddPastedSnippet("log " + token)
		f.state.InsertAttachmentAnchor(sn.ID, "paste", "log", token, "", -1, -1)
	}
	f.Frame()
	f.MustFocus("Message composer")
	before, rows := f.state.Text, f.state.PastedSnippets()
	f.batch(func() {
		for _, sn := range rows {
			f.state.RestorePastedSnippet(sn.ID)
		}
	})
	f.Frame()
	after := f.state.Text
	f.Key(ui.Cmd, ui.KeyZ)
	restored := f.state.PastedSnippets()
	if f.state.Text != before || len(restored) != 2 || restored[0] != rows[0] || restored[1] != rows[1] {
		t.Fatalf("undo %q, rows %+v", f.state.Text, restored)
	}
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if f.state.Text != after || len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("redo %q", f.state.Text)
	}
}

func TestInsertionHistory(t *testing.T) {
	for _, op := range []string{"chooser", "popup", "anchor"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			mountAttachmentFiles(t, f)
			f.MustFocus("Message composer")
			f.Type("before ")
			if op == "popup" {
				f.Type("@a")
			}
			before := f.state.Text
			switch op {
			case "chooser":
				f.openChooser(t)
				click(t, f.Harness, "alpha.go")
			case "popup":
				click(t, f.Harness, "alpha.go")
			case "anchor":
				sn := f.state.AddPastedSnippet("body")
				f.state.InsertAttachmentAnchor(sn.ID, "paste", "log", "[Log]", "", -1, -1)
			}
			f.Frame()
			if len(f.state.References()) != 1 {
				t.Fatalf("missing reference: %q", f.state.Text)
			}
			f.MustFocus("Message composer")
			f.Key(ui.Cmd, ui.KeyZ)
			if f.state.Text != before || len(f.state.References()) != 0 || len(f.state.PastedSnippets()) != 0 {
				t.Fatalf("undo %q, want %q", f.state.Text, before)
			}
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			if len(f.state.References()) != 1 {
				t.Fatalf("redo %q", f.state.Text)
			}
		})
	}
}

func TestPopoverRemovalHistory(t *testing.T) {
	f := newCompletionInputTest(t)
	insertFileAndPaste(t, f)
	f.remount()
	click(t, f.Harness, "Preview pasted text (1 lines)")
	click(t, f.Harness, "Remove")
	if len(f.state.PastedSnippets()) != 0 {
		t.Fatal("did not remove")
	}
	f.Key(ui.Cmd, ui.KeyZ)
	if len(f.state.PastedSnippets()) != 1 || !f.Focused("Message composer") {
		t.Fatalf("undo %q", f.state.Text)
	}
}

func TestHistorySwap(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	var seen []string
	f.opts.Attachments.OnAttachmentsChange = func() {
		seen = append(seen, strings.Repeat("f", files.Len())+strings.Repeat("p", len(f.state.PastedSnippets())))
	}
	f.remount()
	files.Replace([]dropzone.Item{{ID: "a", Name: "notes.txt"}})
	f.state.InsertAttachmentAnchor("a", "file", "notes.txt", "[File]", "", -1, -1)
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	f.SetClipboard(strings.Repeat("log\n", 12))
	f.Key(ui.Cmd, ui.KeyV)
	f.Frame()
	if files.Len() != 0 || len(f.state.PastedSnippets()) != 1 {
		t.Fatalf("replace %q", f.state.Text)
	}
	for _, want := range []string{"f", "p"} {
		seen = nil
		if want == "f" {
			f.Key(ui.Cmd, ui.KeyZ)
		} else {
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		}
		if len(seen) != 1 || seen[0] != want || len(f.state.References()) != 1 {
			t.Fatalf("want %s saw %q, text %q", want, seen, f.state.Text)
		}
	}
}

func TestHistoryIdentity(t *testing.T) {
	for _, mode := range []string{"cut", "overwrite"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			mountAttachmentFiles(t, f)
			f.items = []composer.CompletionItem{{ID: "a", Label: "foo.go", Trigger: composer.TriggerMention, Category: "file", ShortToken: "src/a/foo.go"}}
			f.publish()
			f.MustFocus("Message composer")
			choose := func() {
				f.Type("@foo")
				f.Key(0, ui.KeyEnter)
				f.Frame()
				if len(f.state.References()) != 1 {
					t.Fatalf("choose %q", f.state.Text)
				}
			}
			choose()
			before := f.state.Text
			if mode == "cut" {
				f.SetClipboard(strings.Repeat("log\n", 12))
				f.Key(ui.Cmd, ui.KeyV)
				f.Frame()
				f.Key(ui.Cmd, ui.KeyA)
				f.Key(ui.Cmd, ui.KeyX)
				f.Frame()

			} else {
				f.Key(ui.Cmd, ui.KeyA)
			}
			f.items[0].ID = "b"
			f.items[0].ShortToken = "src/b/foo.go"
			f.publish()
			choose()
			if f.state.Text != before || f.state.References()[0].ID != "b" {
				t.Fatalf("setup %q %+v", f.state.Text, f.state.References())
			}
			f.Type("x")
			f.Key(ui.Cmd, ui.KeyZ)
			var sent composer.SubmitEvent
			f.onSubmit = func(e composer.SubmitEvent) { sent = e }
			f.Key(ui.Cmd, ui.KeyEnter)
			if sent.Text != before || len(sent.References) != 1 || sent.References[0].ID != "b" || !strings.Contains(sent.References[0].FullToken, "src/b/") {
				t.Fatalf("submitted %q with %+v", sent.Text, sent.References)
			}
		})
	}
}

func dropHistoryFile(t *testing.T, f *completionInputTest, files *dropzone.State, name string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(name), 0600); err != nil {
		t.Fatal(err)
	}
	if !f.DropFiles(f.MustFind("Message composer").Center(), path) {
		t.Fatal("drop rejected")
	}
	files.FlushAsync()
	f.Frame()
	f.Frame()
}

func TestMaterialFullSwap(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	limit := 2
	f.opts.Attachments.Dropzone.MaxFiles = func() int { return limit }
	var snapshots [][]dropzone.ItemSummary
	f.opts.Attachments.Dropzone.OnChange = func(rows []dropzone.ItemSummary) { snapshots = append(snapshots, rows) }
	f.remount()
	a := files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Data: []byte("a")}})[0]
	f.state.InsertAttachmentAnchor(a.ID, "file", a.Name, "[A]", "", 0, 0)
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	dropHistoryFile(t, f, files, "b.txt")
	if files.Len() != 1 || files.Summaries()[0].Name != "b.txt" {
		t.Fatalf("setup %q, rows %+v", f.state.Text, files.Items())
	}
	b := files.Summaries()[0]
	limit = 1
	f.publish()
	for _, id := range []string{a.ID, b.ID} {
		snapshots = nil
		if id == a.ID {
			f.Key(ui.Cmd, ui.KeyZ)
		} else {
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		}
		if len(snapshots) != 1 || len(snapshots[0]) != 1 || snapshots[0][0].ID != id || !files.HasItem(id) || len(f.state.References()) != 1 || f.state.References()[0].ID != id {
			t.Fatalf("want %s, got %q with %+v, callbacks %+v", id, f.state.Text, files.Items(), snapshots)
		}
	}
}

func TestHistoryReentry(t *testing.T) {
	for _, op := range []string{"replace", "switch", "close"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			mountAttachmentFiles(t, f)
			if op == "switch" {
				f.state.SelectDraftSlot(1)
				f.state.ReplaceDraft("host")
				f.state.SelectDraftSlot(0)
			}
			changed := false
			f.opts.OnTextChange = func(text string) {
				if text == "one\ntwo" {
					changed = true
					switch op {
					case "replace":
						f.state.ReplaceDraft("host")
					case "switch":
						f.state.SelectDraftSlot(1)
					case "close":
						f.state.Close()
					}
				}
			}
			f.remount()
			sn := f.state.AddPastedSnippet("one\r\ntwo")
			f.state.InsertAttachmentAnchor(sn.ID, "paste", "log", "[Log]", "", 0, 0)
			f.Frame()
			f.MustFocus("Message composer")
			f.state.RestorePastedSnippet(sn.ID)
			f.Frame()
			f.Frame()
			if !changed {
				t.Fatalf("normalization did not invoke the host, draft %q", f.state.Text)
			}
			if op == "close" {
				return
			}
			if op == "switch" {
				f.MustFocus("Message composer")
			}
			if f.state.Text != "host" {
				t.Fatalf("changed to %q", f.state.Text)
			}
			f.Type("!")
			if f.state.Text != "host!" {
				t.Fatalf("lost host draft: %q", f.state.Text)
			}
		})
	}
}

func expectedProjectedDisplay(text string, refs []composer.Reference) string {
	runes := []rune(text)
	var b strings.Builder
	pos := 0
	lastOuter := false
	needsGap := func(r rune) bool { return !unicode.IsSpace(r) && r != '\n' && r != '\r' }
	for _, r := range refs {
		if r.RuneStart < pos || r.RuneEnd > len(runes) || r.RuneStart >= r.RuneEnd {
			continue
		}
		if pos < r.RuneStart {
			b.WriteString(string(runes[pos:r.RuneStart]))
			pos = r.RuneStart
			lastOuter = false
		}
		if pos > 0 && !lastOuter && needsGap(runes[pos-1]) {
			b.WriteByte(' ')
		}
		b.WriteRune('\u00a0')
		for _, ch := range runes[pos:r.RuneEnd] {
			if r.Trigger == composer.TriggerAttachment && ch == ' ' {
				b.WriteRune('\u00a0')
			} else {
				b.WriteRune(ch)
			}
		}
		b.WriteRune('\u00a0')
		pos = r.RuneEnd
		lastOuter = pos < len(runes) && needsGap(runes[pos])
		if lastOuter {
			b.WriteByte(' ')
		}
	}
	if pos < len(runes) {
		b.WriteString(string(runes[pos:]))
	}
	return b.String()
}

func TestHistorySequence(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	f.MustFocus("Message composer")
	rng := rand.New(rand.NewSource(697))
	for step := range 90 {
		op := rng.Intn(8)
		rows := f.state.PastedSnippets()
		f.Key(ui.Cmd, ui.KeyEnd)
		switch op {
		case 0:
			f.Type(" text ")
		case 1:
			f.SetClipboard(strings.Repeat("line\n", 12))
			f.Key(ui.Cmd, ui.KeyV)
		case 2:
			f.Type(" @a")
			click(t, f.Harness, "alpha.go")
		case 3:
			if len(rows) > 0 {
				f.state.RemovePastedSnippet(rows[rng.Intn(len(rows))].ID)
			}
		case 4:
			if len(rows) > 0 {
				f.state.RestorePastedSnippet(rows[rng.Intn(len(rows))].ID)
			}
		case 5:
			f.Key(ui.Cmd, ui.KeyZ)
		case 6:
			f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		case 7:
			if files.Len() == 0 {
				dropHistoryFile(t, f, files, "notes.txt")
			} else {
				click(t, f.Harness, "Remove notes.txt")
			}
		}
		f.Frame()
		text, refs := f.state.Text, f.state.References()
		rows = f.state.PastedSnippets()
		field := f.MustAccessByRole(ui.RoleTextField, "Message composer")
		if wantDisplay := expectedProjectedDisplay(text, refs); field.Value != wantDisplay {
			t.Fatalf("step %d: screen %q want %q draft %q", step, field.Value, wantDisplay, text)
		}
		runes := []rune(text)
		tokens := 0
		for _, r := range refs {
			if r.RuneStart < 0 || r.RuneEnd > len(runes) || string(runes[r.RuneStart:r.RuneEnd]) != r.Token {
				t.Fatalf("step %d op %d stale reference %+v in %q", step, op, r, text)
			}
			if r.Trigger == composer.TriggerAttachment {
				tokens++
				if !files.HasItem(r.ID) && !slices.ContainsFunc(rows, func(sn composer.PastedSnippet) bool { return sn.ID == r.ID }) {
					t.Fatalf("step %d op %d missing %s", step, op, r.ID)
				}
			} else if r.ID != "first" {
				t.Fatalf("step %d wrong reference %+v", step, r)
			}
		}
		if tokens != len(rows)+files.Len() || strings.Count(text, "[") != tokens || strings.ContainsRune(text, '\u00a0') || strings.Count(text, "@alpha.go") != len(refs)-tokens {
			t.Fatalf("step %d op %d text %q refs %+v files %d snippets %d", step, op, text, refs, files.Len(), len(rows))
		}
	}
	var sent composer.SubmitEvent
	f.onSubmit = func(e composer.SubmitEvent) { sent = e }
	f.Key(ui.Cmd, ui.KeyEnter)
	if sent.Text != f.state.Text || len(sent.PastedSnippets) != len(f.state.PastedSnippets()) || len(sent.Attachments) != files.Len() || !slices.EqualFunc(sent.References, f.state.References(), func(a, b composer.Reference) bool {
		return a.ID == b.ID && a.FullToken == b.FullToken && a.Token == b.Token
	}) {
		t.Fatalf("submitted draft differs from %q", f.state.Text)
	}
}

func TestHistoryFailureLocale(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	f.opts.Attachments.Dropzone.OnUpload = func(_ dropzone.Item, a dropzone.UploadAttempt) func() { a.Fail("", true); return nil }
	f.remount()
	item := files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Data: []byte("a")}})[0]
	f.state.InsertAttachmentAnchor(item.ID, "file", item.Name, "[A]", "", 0, 0)
	f.Frame()
	prior := files.Items()[0].Error
	click(t, f.Harness, "Remove a.txt")
	f.SetLocale("zh-Hans")
	f.Frame()
	f.Key(ui.Cmd, ui.KeyZ)
	if rows := files.Items(); len(rows) != 1 || rows[0].Error == prior || rows[0].Error == "" {
		t.Fatalf("expected translated failure, previously %q, got %+v", prior, rows)
	}
}

func TestHistorySwapHostReplacement(t *testing.T) {
	f := newCompletionInputTest(t)
	files := mountAttachmentFiles(t, f)
	replace := false
	f.opts.Attachments.OnAttachmentsChange = func() {
		if replace {
			replace = false
			f.state.ReplaceDraft("new draft")
		}
	}
	f.remount()
	files.Replace([]dropzone.Item{{ID: "a", Name: "a.txt"}})
	f.state.InsertAttachmentAnchor("a", "file", "a.txt", "[A]", "", 0, 0)
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyA)
	f.SetClipboard(strings.Repeat("log\n", 12))
	f.Key(ui.Cmd, ui.KeyV)
	f.Frame()
	replace = true
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if f.state.Text != "new draft" || len(f.state.PastedSnippets()) != 0 || !files.HasItem("a") {
		t.Fatalf("host draft %q snippets %d files %+v", f.state.Text, len(f.state.PastedSnippets()), files.Summaries())
	}
}

func TestReplaceLabelBeforeRebind(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: prop.True, InlineAnchors: prop.True}
	f.state.ReplaceDraft("hello")
	f.state.InsertAttachmentAnchor("a", "file", "a.txt", "[A]", "", 0, 0)
	f.remount()
	if f.state.Text != "[A]hello" {
		t.Fatal(f.state.Text)
	}
	f.batch(func() {
		files.Replace([]dropzone.Item{{ID: "b", Name: "b.txt"}})
		if !f.state.InsertAttachmentAnchor("b", "file", "b.txt", "[B]", "", 0, 3) {
			t.Error("insert")
		}
	})
	if f.state.Text != "[B]hello" {
		t.Fatal(f.state.Text)
	}
}
