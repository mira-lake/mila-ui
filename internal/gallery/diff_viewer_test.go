package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func diffImage(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_DIFF_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
func focusDiff(t *testing.T, tt *ui.Tester) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, "新文本")
	if !ok {
		t.Fatal("missing new-side native input")
	}
	tt.Press(a.Bounds.X+90, a.Bounds.Y+80)
	tt.Release(a.Bounds.X+90, a.Bounds.Y+80)
}
func TestDiffViewerGalleryNativeForms(t *testing.T) {
	for i, id := range diffViewerIDs {
		e, ok := LookupCatalogCode(fmt.Sprintf("DiffViewer-%02d", i+1))
		if !ok || e.ID != id || e.NavigationModule != "差异对比" || e.NavigationGroup != "专业组件" {
			t.Fatal("invalid diff registration")
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", e.Code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + e.Code)
					tt := ui.NewTester(s.View, width, 1050)
					if !tt.HasText(e.Code) {
						t.Fatal("missing stable identity")
					}
					diffImage(t, tt, fmt.Sprintf("%s-%d-dark-%t", e.Code, width, dark))
					a, ok := tt.AccessByRole(ui.RoleTextField, "新文本")
					if !ok || a.Bounds.W < 40 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+1 {
						t.Fatalf("unreachable native diff input: %+v", a)
					}
					diffImage(t, tt, fmt.Sprintf("%s-%d-dark-%t", e.Code, width, dark))
				})
			}
		}
	}
}
func TestDiffViewerDetailModuleDraftOwnership(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffViewer-06")
	tt := ui.NewTester(s.View, 1440, 1000)
	detail := s.DiffViewers.Forms[5]
	focusDiff(t, tt)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("original detail")
	if got := detail.Views[0].New.String(); got != "original detail" {
		t.Fatalf("did not actually edit original detail: %q", got)
	}
	if err := tt.Click(navigationText("zh-Hans", "差异对比")); err != nil {
		t.Fatal(err)
	}
	s.activeContentsState().Pending = diffViewerIDs[5]
	tt.Frame()
	module := s.DiffViewers.Modules[5]
	if module == nil || module == detail || module.Views[0].New == detail.Views[0].New {
		t.Fatal("native owners shared")
	}
	s.RestoreBrowserLocation("#components/DiffViewer-06")
	tt.Frame()
	if detail.Views[0].New.String() != "original detail" {
		t.Fatal("detail draft lost")
	}
	focusDiff(t, tt)
	tt.Key(ui.Ctrl, ui.KeyZ)
	if detail.Views[0].New.String() == "original detail" {
		t.Fatal("native undo lost across module visit")
	}
}
func TestDiffViewerReviewStaleReplyAndAnnotations(t *testing.T) {
	d := newDiffViewerDemo(9)
	v := d.Views[0]
	tt := ui.NewTester(func(c *ui.Context) { renderDiffViewer(c, 9, d) }, 740, 440)
	focusDiff(t, tt)
	v.GoToHunk(0)
	tt.Frame()
	if err := tt.Click("请求审核"); err != nil {
		t.Fatal(err)
	}
	v.New.Edit(editor.Edit{Start: 0, End: 0, Text: "// newer\n"})
	tt.Advance(time.Second)
	if d.Pending != nil || d.Feedback != diffCopy("zh-Hans", "Stale") {
		t.Fatal("stale original review reply was adopted")
	}
	focusDiff(t, tt)
	v.GoToHunk(0)
	tt.Frame()
	tt.Click("请求审核")
	tt.Advance(time.Second)
	if d.Feedback != diffCopy("zh-Hans", "Reviewed") {
		t.Fatal("unchanged original review did not complete")
	}
	d = newDiffViewerDemo(8)
	v = d.Views[0]
	tt = ui.NewTester(func(c *ui.Context) { renderDiffViewer(c, 8, d) }, 740, 460)
	id := "1:10"
	if err := tt.Click(diffCopy("zh-Hans", "Draft")); err != nil {
		t.Fatal(err)
	}
	tt.Type("retained comment")
	if *d.Notes[id] != "retained comment" {
		t.Fatal("native comment editor did not update original draft")
	}
	v.Layout = editor.DiffUnified
	tt.Frame()
	v.Layout = editor.DiffSplit
	tt.Frame()
	if *d.Notes[id] != "retained comment" || len(v.Annotations) != 1 {
		t.Fatal("presentation lost original annotation draft")
	}
	d.addNote(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
	if len(v.Annotations) != 1 {
		t.Fatal("duplicate note identity")
	}
	diffImage(t, tt, "annotations-draft")
}
func TestDiffViewerPatchAndUsageMatch(t *testing.T) {
	d := newDiffViewerDemo(12)
	tt := ui.NewTester(func(c *ui.Context) { renderDiffViewer(c, 12, d) }, 740, 460)
	tt.Click(diffCopy("zh-Hans", "CopyPatch"))
	if tt.Clipboard() != diffPatch {
		t.Fatal("raw patch changed")
	}
	for _, mode := range []string{"binary", "invalid", "text"} {
		d.PatchMode = mode
		tt.Frame()
	}
	if !tt.HasText("@@ -41,3 +41,4 @@ func config()") {
		t.Fatal("patch header lost original line numbers")
	}
	d = newDiffViewerDemo(2)
	a := diffViewerUsage(2, d)
	d.Inline = "none"
	d.Views[0].Inline = editor.DiffInlineNone
	b := diffViewerUsage(2, d)
	if a == b || !strings.Contains(b, "editor.DiffInline(4)") {
		t.Fatal("usage did not match inline setting")
	}
	d = newDiffViewerDemo(15)
	if d.Views[0].New.LineCount() != 10001 || len(d.Views[0].Hunks()) != 3 {
		t.Fatal("large fixture not as documented")
	}
	tt = ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)); renderDiffViewer(c, 15, d) }, 740, 460)
	d.Views[0].GoToHunk(2)
	tt.Frame()
	if d.Views[0].ScrollY() <= 0 {
		t.Fatal("large diff did not scroll to final hunk")
	}
	diffImage(t, tt, "large-final-hunk")
}

func TestDiffViewerModuleAndEnglishRender(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/diff-viewer")
	tt := ui.NewTester(s.View, 1440, 1050)
	if s.DiffViewers.Modules[0] == nil || s.DiffViewers.Forms[0] != nil || s.DiffViewers.Previews[0] != nil {
		t.Fatal("module did not use its lazy independent owner")
	}
	diffImage(t, tt, "module-diff-viewer")
	s.RestoreBrowserLocation("#components/DiffViewer-12")
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Diff Viewer Themes") {
		t.Fatal("English form name missing")
	}
	diffImage(t, tt, "english-themes")
}
