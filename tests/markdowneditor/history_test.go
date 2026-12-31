package markdowneditor_test

import (
	"runtime"
	"strings"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDocumentReadAfterSourceUndo(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("abc")
	doc := s.Document()
	doc.ToggleBold()
	doc.InsertText("X")
	doc.SetSelection(1, 2)
	s.SetMode(markdowneditor.ModeSource)
	s.SourceState().Insert("y")
	s.Undo()
	s.Document()
	s.SetMode(markdowneditor.ModeRich)
	if a, b := doc.Selection(); a != 1 || b != 2 || !doc.CanUndo() {
		t.Fatalf("selection %d..%d, undo %v", a, b, doc.CanUndo())
	}
}

func TestEquivalentRichWriteKeepsSourceHistory(t *testing.T) {
	var s markdowneditor.State
	s.SetMode(markdowneditor.ModeSource)
	s.SetMarkdown("abc")
	st := s.SourceState()
	st.Select(1, 1)
	st.Insert("X")
	buf := st.Buffer
	doc := s.Document()
	doc.SetText(doc.Text())
	if got := s.Markdown(); got != "aXbc" || buf != st.Buffer || !s.CanUndo() || st.Cursor() != 2 {
		t.Fatalf("got %q, same buffer %v, undo %v, cursor %d", got, buf == st.Buffer, s.CanUndo(), st.Cursor())
	}
}

func TestSourceHistorySelection(t *testing.T) {
	for _, toolbar := range []bool{false, true} {
		var s markdowneditor.State
		s.SetMode(markdowneditor.ModeSource)
		s.SetMarkdown("abcdef\nghijkl")
		tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 900, 500)
		focus(t, tt, "Draft")
		st := s.SourceState()
		st.SetSelections(editor.Selection{Anchor: 2, Head: 4}, editor.Selection{Anchor: 6, Head: 9})
		tt.Type("X")
		tt.Frame()
		edited := s.Markdown()
		if toolbar {
			if err := tt.Click("Undo"); err != nil {
				t.Fatal(err)
			}
		} else {
			s.Undo()
		}
		tt.Frame()
		if got := st.Selections(); len(got) != 2 || got[0].Anchor != 2 || got[0].Head != 4 || got[1].Anchor != 6 || got[1].Head != 9 {
			t.Errorf("toolbar %t undo selections %+v", toolbar, got)
		}
		s.Redo()
		tt.Frame()
		if s.Markdown() != edited || len(st.Selections()) != 2 {
			t.Errorf("redo %q %+v", s.Markdown(), st.Selections())
		}
	}
}

func TestOldDocumentReleasesState(t *testing.T) {
	s := new(markdowneditor.State)
	s.SetMarkdown("old")
	doc := s.Document()
	ref := weak.Make(s)
	s.SetMarkdown("new")
	s = nil
	runtime.GC()
	runtime.GC()
	if ref.Value() != nil {
		t.Error("old document retains editor state")
	}
	runtime.KeepAlive(doc)
}

func TestReplacedSourceRejectsStaleRichEdits(t *testing.T) {
	var s markdowneditor.State
	s.SetMode(markdowneditor.ModeSource)
	s.SetMarkdown("first")
	old := s.Document()
	src := s.SourceState()
	next := editor.NewBuffer("second")
	if src.Buffer.Version() != next.Version() {
		t.Fatal("fixture requires equal buffer versions")
	}
	src.Buffer = next
	old.InsertText("stale")
	if got := s.Markdown(); got != "second" {
		t.Fatalf("replacement overwritten: %q", got)
	}
}

func TestSourceMetricsFollowBufferIdentity(t *testing.T) {
	var s markdowneditor.State
	s.SetMode(markdowneditor.ModeSource)
	s.SetMarkdown("abc")
	s.CharCount()
	s.Info()
	const next = "---\na: b\n---\nnext"
	s.SourceState().Buffer = editor.NewBuffer(next)
	if s.CharCount() != len(next) || !s.Info().HasFrontmatter {
		t.Fatalf("chars %d info %+v", s.CharCount(), s.Info())
	}
}

func TestAsyncSaveConfirmation(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("abc")
	s.Document().InsertText("first")
	first := s.SaveConfirmation()
	s.Document().InsertText("second")
	second := s.SaveConfirmation()
	first()
	if !s.Dirty() {
		t.Fatal("older save cleared later edits")
	}
	second()
	first()
	if s.Dirty() {
		t.Fatal("duplicate save replaced baseline")
	}
	s.Document().InsertText("third")
	older := s.SaveConfirmation()
	s.Document().InsertText("fourth")
	newer := s.SaveConfirmation()
	newer()
	older()
	if s.Dirty() {
		t.Fatal("out-of-order confirmation replaced the latest baseline")
	}
	old := s.SaveConfirmation()
	s.SetMarkdown("new")
	old()
	if s.Dirty() {
		t.Fatal("stale confirmation crossed documents")
	}
}

func BenchmarkTypingLargeDocument(b *testing.B) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		b.Run(string(mode), func(b *testing.B) {
			var s markdowneditor.State
			s.SetMode(mode)
			s.SetMarkdown(strings.Repeat(strings.Repeat("word ", 25)+"ab\n", 8192))
			tt := testkit.New(b, func() { markdowneditor.MarkdownEditor(&s, markdowneditor.Options{Label: prop.Str("Draft")}) }, testkit.WithSize(940, 500), testkit.WithReduceMotion(true)).Tester
			tt.Frame()
			tt.Frame()
			if err := tt.Focus("Draft"); err != nil {
				b.Fatal(err)
			}
			tt.Type("x")
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Type("x")
				tt.Frame()
			}
			b.StopTimer()
			if !s.Dirty() {
				b.Fatal("input lost")
			}
		})
	}
}

func TestSourceHistoryThroughReadOnlyView(t *testing.T) {
	for _, phase := range []string{"mounted", "unmounted"} {
		t.Run(phase, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(markdowneditor.ModeSource)
			s.SetMarkdown("abc")
			show, readOnly := ui.NewSignal(true), ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Show(show.Get, func() {
					markdowneditor.MarkdownEditor(&s, markdowneditor.Options{ReadOnly: readOnly.Get, Label: prop.Str("Draft")})
				})
			}).Tester
			tt.Frame()
			focus(t, tt, "Draft")
			st := s.SourceState()
			st.Select(0, 2)
			tt.Type("x")
			readOnly.Set(true)
			tt.Frame()
			if phase == "unmounted" {
				show.Set(false)
				tt.Frame()
			}
			if !st.ReadOnly || !s.CanUndo() || s.Markdown() != "xc" {
				t.Fatal("expected read-only source with an undo step")
			}
			s.Undo()
			tt.Frame()
			if !st.ReadOnly || s.Markdown() != "abc" || !s.CanRedo() || st.SelectedText() != "ab" {
				t.Fatalf("undo left %q, selected %q, read-only %v", s.Markdown(), st.SelectedText(), st.ReadOnly)
			}
			s.Redo()
			tt.Frame()
			if !st.ReadOnly || s.Markdown() != "xc" || !s.CanUndo() {
				t.Fatalf("redo left %q, read-only %v", s.Markdown(), st.ReadOnly)
			}
		})
	}
}

func TestCompletedSaveReleasesState(t *testing.T) {
	for _, stale := range []bool{false, true} {
		s := new(markdowneditor.State)
		s.SetMarkdown("draft")
		confirm := s.SaveConfirmation()
		if stale {
			s.SetMarkdown("replacement")
		}
		confirm()
		confirm()
		ref := weak.Make(s)
		s = nil
		runtime.GC()
		runtime.GC()
		if ref.Value() != nil {
			t.Errorf("completed confirmation retains editor, stale=%t", stale)
		}
		runtime.KeepAlive(confirm)
	}
}

func TestSourceHistoryAfterPreviewingRichEdit(t *testing.T) {
	var s markdowneditor.State
	s.SetMode(markdowneditor.ModeSource)
	s.SetMarkdown("- [ ] task")
	src := s.SourceState()
	src.Select(10, 10)
	src.Insert(" draft")
	s.SetMode(markdowneditor.ModeRich)
	s.Document().ToggleChecked(0)
	s.SetMode(markdowneditor.ModeSource)
	if got := s.Markdown(); got != "- [x] task draft" {
		t.Fatalf("preview %q", got)
	}
	s.SetMode(markdowneditor.ModeRich)
	s.Undo()
	s.SetMode(markdowneditor.ModeSource)
	s.Undo()
	if got := s.Markdown(); got != "- [ ] task" {
		t.Fatalf("undo after preview %q", got)
	}
	s.Redo()
	if got := s.Markdown(); got != "- [ ] task draft" {
		t.Fatalf("redo after preview %q", got)
	}
}

func TestPreviewKeepsHistoryAfterSourceUndo(t *testing.T) {
	for _, startRich := range []bool{false, true} {
		var s markdowneditor.State
		s.SetMarkdown("- [ ] task")
		if startRich {
			s.Document()
		}
		s.SetMode(markdowneditor.ModeSource)
		src := s.SourceState()
		if !startRich {
			src.Select(10, 10)
			src.Insert(" draft")
			s.SetMode(markdowneditor.ModeRich)
			s.SetMode(markdowneditor.ModeSource)
		}
		src.Select(0, 0)
		src.Insert("x")
		s.Undo()
		before := s.Markdown()
		s.SetMode(markdowneditor.ModeRich)
		s.Document().ToggleChecked(0)
		s.SetMode(markdowneditor.ModeSource)
		s.SetMode(markdowneditor.ModeRich)
		s.Undo()
		s.SetMode(markdowneditor.ModeSource)
		s.Redo()
		if got := s.Markdown(); got != "x"+before {
			t.Errorf("start rich %v: redo gave %q", startRich, got)
		}
		if !startRich {
			s.Undo()
			s.Undo()
			if got := s.Markdown(); got != "- [ ] task" {
				t.Errorf("source undo gave %q", got)
			}
		}
	}
}
