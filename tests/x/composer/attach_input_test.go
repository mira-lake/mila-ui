package composer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAttachVerbatimDeletion(t *testing.T) {
	for _, tc := range []struct {
		draft  string
		pos    int
		key    ui.Key
		atomic bool
		want   string
	}{
		{"12312[[1231]]", 16, ui.KeyBackspace, true, "12312"},
		{"[[1231]]12312", 0, ui.KeyDelete, true, "12312"},
		{"a👩‍💻[[1231]]", 5, ui.KeyBackspace, false, "a[[1231]]"},
		{"[[1231]]👩‍💻a", 10, ui.KeyDelete, false, "[[1231]]a"},
	} {
		t.Run(tc.draft, func(t *testing.T) {
			st := composer.NewState()
			st.ReplaceDraft(tc.draft)
			var edits []string
			var ed *ui.TextAreaElement
			tt := attachHarness(t, st, composer.Options{VerbatimWrap: prop.True, OnEditor: func(e *ui.TextAreaElement) { ed = e }, OnTextChange: func(v string) { edits = append(edits, v) }})
			ed.Focus()
			tt.Frame()
			ed.SetTextSelection(tc.pos, tc.pos)
			tt.Frame()
			if tc.atomic {
				tt.Key(0, tc.key)
				tt.Frame()
				if len(edits) > 0 {
					t.Fatal("reported selection as edit")
				}
			}
			tt.Key(0, tc.key)
			tt.Frame()
			if st.Text != tc.want || len(edits) != 1 || edits[0] != tc.want {
				t.Fatalf("draft %q edits %v", st.Text, edits)
			}
		})
	}
}

func TestAttachVerbatimOverlap(t *testing.T) {
	st := composer.NewState()
	st.ReplaceDraft("left  right")
	sn := st.AddPastedSnippet("payload")
	st.InsertAttachmentAnchor(sn.ID, "paste", "", "[Paste]", "", 5, 5)
	tt := attachHarness(t, st, composer.Options{VerbatimWrap: prop.True})
	click(t, tt, "Message composer")
	tt.Key(ui.Cmd, ui.KeyA)
	st.WrapSelectionVerbatim()
	tt.Frame()
	if st.Text != "left [Paste] right" || len(st.References()) != 1 {
		t.Errorf("wrap detached anchor %q %v", st.Text, st.References())
	}
	st.ReplaceDraftWithReferences("[[see @name now]]", []composer.Reference{{ID: "x", Trigger: composer.TriggerMention, Token: "@name", RuneStart: 6, RuneEnd: 11}})
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if st.Text != "[[see @name now]" || len(st.References()) != 1 {
		t.Errorf("invisible span handled deletion %q refs %v", st.Text, st.References())
	}
}

func TestAttachReadOnlyDrop(t *testing.T) {
	st := composer.NewState()
	ro := ui.NewSignal(false)
	tt := attachHarness(t, st, composer.Options{ReadOnly: ro.Get})
	r, _ := tt.Find("Message composer")
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.DragFiles(p)
	tt.Frame()
	if !tt.HasText("Drop files to attach") {
		t.Fatal("no drag feedback")
	}
	ro.Set(true)
	tt.Frame()
	if tt.HasText("Drop files to attach") {
		t.Error("read-only veil")
	}
	tt.DropFiles(p, "a.txt")
	ro.Set(false)
	tt.Frame()
	if tt.HasText("Drop files to attach") {
		t.Error("stale veil")
	}
}

func TestAttachFileDropBatch(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	st.ReplaceDraft("abc")
	var ed *ui.TextAreaElement
	tt := attachHarness(t, st, composer.Options{OnEditor: func(e *ui.TextAreaElement) { ed = e }, Attachments: composer.AttachmentOptions{Files: files}})
	path := filepath.Join(t.TempDir(), "good.png")
	if err := os.WriteFile(path, []byte("mila-comp-prep-payload"), 0600); err != nil {
		t.Fatal(err)
	}
	r, _ := tt.Find("Message composer")
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	ed.Focus()
	tt.Frame()
	ed.SetTextSelection(0, 0)
	tt.Frame()
	probe := blockComposerPreparation(t)
	if !tt.DropFiles(p, path) {
		t.Fatal("drop refused")
	}
	<-probe.started
	files.AddCandidates([]dropzone.Candidate{{Name: "external", Size: 1}})
	tt.Frame()
	close(probe.release)
	files.FlushAsync()
	tt.Frame()
	tt.Frame()
	refs := st.References()
	if len(refs) != 1 || refs[0].Label != "good.png" || refs[0].RuneStart != 0 {
		t.Fatalf("batch references %v files %v", refs, files.Summaries())
	}
}

func TestAttachTreeDrop(t *testing.T) {
	for _, takeover := range []bool{false, true} {
		st := composer.NewState()
		t.Cleanup(st.Close)
		tree := filetree.State{Nodes: []*filetree.FileNode{{ID: "item", Name: "doc", Path: "dir/a ", Ref: filetree.FileRef{Path: "dir/a "}}}}
		var selected []composer.Reference
		var ed *ui.TextAreaElement
		tt := testkit.NewToolbar(t, 720, 360, false, func() {
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(200)).Children(func() {
					filetree.FileTree(&tree, filetree.Options{Height: 180, ReadOnly: prop.True, AllowExternalDrag: prop.True})
				})
				ui.Column().Style(s.Grow(1)).Children(func() {
					composer.Composer(st, composer.Options{
						OnEditor: func(e *ui.TextAreaElement) { ed = e }, OnTextChange: func(string) {
							if takeover {
								st.ReplaceDraft("host")
							}
						},
						Completion: composer.CompletionOptions{DisableShortRefs: prop.True, OnSelect: func(ref composer.Reference) { selected = append(selected, ref) }},
					})
				})
			})
		})
		st.ReplaceDraft("abcd")
		tt.Frame()
		from, _ := tt.Find("doc")
		to, _ := tt.Find("Message composer")
		start := ui.Point{X: from.X + min(from.W/2, 60), Y: from.Y + from.H/2}
		end := ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2}
		tt.MoveTo(start)
		tt.Press(start, 0)
		tt.MoveTo(ui.Point{X: start.X + 20, Y: start.Y})
		tt.MoveTo(end)
		ed.SetTextSelection(1, 3)
		tt.Release(end)
		tt.Frame()
		if takeover {
			if st.Text != "host" || len(selected) != 0 {
				t.Errorf("stale selection %v text %q", selected, st.Text)
			}
		} else if len(selected) != 1 || selected[0].FullToken != "@dir/a " || selected[0].Meta["path"] != "dir/a " || selected[0].RuneStart != 2 {
			t.Errorf("wrong path or caret %v text %q", selected, st.Text)
		}
	}
}

func BenchmarkAttachTreeDrop(b *testing.B) {
	var tree filetree.State
	for i := range 1000 {
		name := fmt.Sprintf("item%d", i)
		tree.Nodes = append(tree.Nodes, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	st := composer.NewState()
	b.Cleanup(st.Close)
	selected := 0
	tt := testkit.NewToolbar(b, 720, 360, false, func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(200)).Children(func() {
				filetree.FileTree(&tree, filetree.Options{Height: 180, Multiple: true, ReadOnly: prop.True, AllowExternalDrag: prop.True})
			})
			ui.Column().Style(s.Grow(1)).Children(func() {
				composer.Composer(st, composer.Options{
					Completion: composer.CompletionOptions{DisableShortRefs: prop.True, OnSelect: func(composer.Reference) { selected++ }},
				})
			})
		})
	})
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		st.ClearDraft()
		tt.Frame()
		if err := tt.Click("item0"); err != nil {
			b.Fatal(err)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		from, _ := tt.Find("item0")
		to, _ := tt.Find("Message composer")
		selected = 0
		b.StartTimer()
		dragFileRow(tt, from, to)
		if selected != len(tree.Nodes) {
			b.Fatalf("selected %d", selected)
		}
	}
}

func TestAttachIndependentDropSelections(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	st.ReplaceDraft("abc")
	var ed *ui.TextAreaElement
	tt := attachHarness(t, st, composer.Options{OnEditor: func(e *ui.TextAreaElement) { ed = e }, Attachments: composer.AttachmentOptions{Files: files}})
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.png"), filepath.Join(dir, "b.txt")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("mila-comp-prep-payload"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	probe := blockComposerPreparation(t)
	r, _ := tt.Find("Message composer")
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	ed.Focus()
	tt.Frame()
	ed.SetTextSelection(0, 0)
	tt.Frame()
	if !tt.DropFiles(p, a) {
		t.Fatal("first drop refused")
	}
	<-probe.started
	ed.SetTextSelection(3, 3)
	tt.Frame()
	if a, b := st.TextSelection(); a != 3 || b != 3 {
		close(probe.release)
		t.Fatalf("second selection %d:%d", a, b)
	}
	if !tt.DropFiles(p, b) {
		close(probe.release)
		t.Fatal("second drop refused")
	}
	close(probe.release)
	files.FlushAsync()
	tt.Frame()
	tt.Frame()
	refs := st.References()
	if len(refs) != 2 || refs[0].Label != "a.png" || refs[1].Label != "b.txt" || refs[1].RuneStart != refs[0].RuneEnd+3 {
		t.Fatalf("unexpected batch positions %q %v", st.Text, refs)
	}
}

func TestAttachUnavailableInsertion(t *testing.T) {
	st := composer.NewState()
	attachHarness(t, st, composer.Options{ReadOnly: prop.True})
	sn := st.AddPastedSnippet("payload")
	if st.InsertAttachmentAnchor(sn.ID, "paste", "", "[p]", "", 0, 0) {
		t.Error("accepted read-only anchor")
	}
	st.WrapSelectionVerbatim()
	if st.Text != "" {
		t.Errorf("modified read-only text %q", st.Text)
	}
}

func TestAttachReplacedSelection(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	files.Replace([]dropzone.Item{{ID: "1", Name: "a"}})
	tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files}})
	st.InsertAttachmentAnchor("1", "file", "a", "[A]", "", 0, 0)
	tt.Frame()
	files.Replace([]dropzone.Item{{ID: "1", Name: "b"}})
	st.Text = ""
	st.Refresh()
	tt.Frame()
	if !files.HasItem("1") {
		t.Fatal("old anchor removed replacement selection")
	}
}

func TestAttachVerbatimPreservesReferences(t *testing.T) {
	for _, tc := range []struct {
		kind          composer.TriggerKind
		text, token   string
		start, lo, hi int
		want          string
	}{
		{composer.TriggerMention, "before @x", "@x", 7, 0, 7, "before @x"},
		{composer.TriggerEntity, "before #x", "#x", 7, 0, 7, "before #x"},
		{composer.TriggerCommand, "/x", "/x", 0, 0, 0, "/x"},
		{composer.TriggerSkill, "before $x", "$x", 7, 0, 9, "before $x"},
		{composer.TriggerMention, "before @x", "@x", 7, 0, 6, "[[before]] @x"},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			st := composer.NewState()
			st.ReplaceDraftWithReferences(tc.text, []composer.Reference{{ID: "x", Trigger: tc.kind, Token: tc.token, RuneStart: tc.start, RuneEnd: tc.start + 2}})
			var ed *ui.TextAreaElement
			tt := attachHarness(t, st, composer.Options{VerbatimWrap: prop.True, OnEditor: func(e *ui.TextAreaElement) { ed = e }})
			ed.Focus()
			tt.Frame()
			if tc.hi == len(tc.text) {
				tt.Key(ui.Cmd, ui.KeyA)
			} else {
				ed.SetTextSelection(tc.lo, tc.hi)
			}
			tt.Frame()
			if lo, hi := st.TextSelection(); lo != tc.lo || hi != tc.hi || len(st.References()) != 1 {
				t.Fatalf("unexpected initial selection %d..%d and refs %v", lo, hi, st.References())
			}
			st.WrapSelectionVerbatim()
			tt.Frame()
			refs := st.References()
			if lo, hi := st.TextSelection(); tc.want == tc.text && (lo != tc.lo || hi != tc.hi) {
				t.Errorf("selection changed on rejected wrap to %d..%d", lo, hi)
			}
			if st.Text != tc.want || len(refs) != 1 || refs[0].ID != "x" || refs[0].RuneStart != tc.start+len(tc.want)-len(tc.text) {
				t.Errorf("after wrap %q refs %v", st.Text, refs)
			}
		})
	}
}
