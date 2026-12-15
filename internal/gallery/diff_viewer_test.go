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
	tt.Press(ui.Point{X: a.Bounds.X + 90, Y: a.Bounds.Y + 80}, 0)
	tt.Release(ui.Point{X: a.Bounds.X + 90, Y: a.Bounds.Y + 80})
}
func TestDiffViewerGalleryNativeForms(t *testing.T) {
	for i, id := range diffViewerIDs {
		e, ok := LookupCatalogCode(fmt.Sprintf("DiffViewer-%02d", i+1))
		if !ok || e.ID != id || e.NavigationModule != "差异对比" || e.NavigationGroup != "阅读与开发" {
			t.Fatal("invalid diff registration")
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", e.Code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + e.Code)
					tt := newGalleryTester(t, s.View, float32(width), 1050)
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
	tt := newGalleryTester(t, s.View, 1440, 1000)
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
	s.activeContentsState().jump(diffViewerIDs[5])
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
	tt := newGalleryTester(t, func() { renderDiffViewer(9, d) }, 740, 440)
	focusDiff(t, tt)
	v.GoToHunk(0)
	tt.Frame()
	tt.Frame() // The native hunk anchor is committed after paint.
	if err := tt.Click("请求审核"); err != nil {
		t.Fatal(err)
	}
	v.New.Edit(editor.Edit{Start: 0, End: 0, Text: "// newer\n"})
	tt.Advance(time.Second)
	if d.Pending.Get() != nil || d.Feedback.Get() != diffCopy("zh-Hans", "Stale") {
		t.Fatal("stale original review reply was adopted")
	}
	focusDiff(t, tt)
	v.GoToHunk(0)
	tt.Frame()
	tt.Frame() // The native hunk anchor is committed after paint.
	tt.Click("请求审核")
	tt.Advance(time.Second)
	if d.Feedback.Get() != diffCopy("zh-Hans", "Reviewed") {
		t.Fatal("unchanged original review did not complete")
	}
	d = newDiffViewerDemo(8)
	v = d.Views[0]
	tt = newGalleryTester(t, func() { renderDiffViewer(8, d) }, 740, 460)
	id := "1:10"
	if err := tt.Click(diffCopy("zh-Hans", "Draft")); err != nil {
		t.Fatal(err)
	}
	tt.Type("retained comment")
	if d.Notes[id].Get() != "retained comment" {
		t.Fatal("native comment editor did not update original draft")
	}
	v.Layout = editor.DiffUnified
	d.revision.Set(d.revision.Peek() + 1)
	tt.Frame()
	v.Layout = editor.DiffSplit
	d.revision.Set(d.revision.Peek() + 1)
	tt.Frame()
	if d.Notes[id].Get() != "retained comment" || len(v.Annotations) != 1 {
		t.Fatal("presentation lost original annotation draft")
	}
	d.addNote(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
	if len(v.Annotations) != 1 {
		t.Fatal("duplicate note identity")
	}
	diffImage(t, tt, "annotations-draft")
}

func TestDiffViewerGutterDraftInput(t *testing.T) {
	for _, tc := range []struct {
		name, side, line, id string
		layout               editor.DiffLayout
		role                 ui.AccessRole
		zoom                 float32
		dark                 bool
	}{
		{"split/new", "New text", "\treturn true", "1:15", editor.DiffSplit, ui.RoleInsertion, 1, false},
		{"split/old", "Old text", "\treturn false", "0:15", editor.DiffSplit, ui.RoleDeletion, 1, true},
		{"unified/new", "New text", "\treturn true", "1:15", editor.DiffUnified, ui.RoleInsertion, 0.85, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Dark = true, tc.dark
			s.RestoreBrowserLocation("#components/DiffViewer-09")
			d := s.DiffViewers.form(8, false)
			comparison := d.Views[0]
			comparison.Layout = tc.layout
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.SetZoom(tc.zoom)
			const label = "Comment draft"
			seed, ok := tt.AccessByRole(ui.RoleTextField, label)
			if !ok || seed.Focused || seed.Bounds.H <= 0 {
				t.Fatalf("initial draft: %+v", seed)
			}
			mustClick(t, tt, label)
			tt.Type("Existing")

			openLine := func() {
				t.Helper()
				side, ok := tt.AccessByRole(ui.RoleTextField, tc.side)
				line, found := tt.AccessByRole(tc.role, tc.line)
				if !ok || !found || line.Bounds.H <= 0 {
					t.Fatalf("missing %s line %q", tc.side, tc.line)
				}
				tt.MoveTo(ui.Point{X: side.Bounds.X + 8*tc.zoom, Y: line.Bounds.Y + line.Bounds.H/2})
				mustClick(t, tt, "Line 16")
				tt.Frame() // Reveal the draft after the native annotation layout has committed.
			}
			openLine()
			side, _ := tt.AccessByRole(ui.RoleTextField, tc.side)
			var focused, existing ui.AccessInfo
			for _, field := range tt.AccessAll() {
				if field.Role == ui.RoleTextField && field.Name == label {
					if field.Focused {
						focused = field
					}
					if field.Value == "Existing" {
						existing = field
					}
				}
			}
			box, view := focused.Bounds, side.Bounds
			if !focused.Focused || focused.Value != "" {
				t.Fatalf("expected the empty new draft to have focus, got %q", focused.Value)
			}
			if box.W <= 0 || box.H < seed.Bounds.H-0.1 ||
				box.X < max(0, view.X)-0.1 || box.X+box.W > min(1440, view.X+view.W)+0.1 ||
				box.Y < max(0, view.Y)-0.1 || box.Y+box.H > min(900, view.Y+view.H)+0.1 {
				t.Fatalf("new draft %v is not fully visible in %s viewport %v", box, tc.side, view)
			}
			tt.Type("New comment")
			note := d.Notes[tc.id]
			if note == nil || note.Get() != "New comment" || d.Notes["1:10"].Get() != "Existing" {
				t.Fatalf("typing did not update only %s", tc.id)
			}
			if existing.Bounds.H == 0 {
				t.Fatal("existing draft missing")
			}
			b := existing.Bounds
			tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			revealed := comparison.ScrollY()
			tt.Scroll(ui.Point{X: view.X + 8*tc.zoom, Y: view.Y + view.H/2}, 0, -20*tc.zoom)
			scrolled := comparison.ScrollY()
			tt.Frame()
			if scrolled >= revealed || comparison.ScrollY() != scrolled {
				t.Fatalf("manual scroll did not hold: %v → %v → %v", revealed, scrolled, comparison.ScrollY())
			}
			openLine()
			tt.Frame()
			if got := comparison.ScrollY(); got != scrolled {
				t.Fatalf("reopening an existing line moved the diff from %v to %v", scrolled, got)
			}
			tt.Type(" again")
			if note.Get() != "New comment" || !strings.Contains(d.Notes["1:10"].Get(), " again") || len(comparison.Annotations) != 2 {
				t.Fatal("reopening the line duplicated a draft or took focus from the existing field")
			}
			s.RestoreBrowserLocation("#components/DiffViewer-01")
			tt.Frame()
			s.RestoreBrowserLocation("#components/DiffViewer-09")
			tt.Frame()
			for _, field := range tt.AccessAll() {
				if field.Name == label && field.Focused && field.Value != d.Notes["1:10"].Get() {
					t.Fatal("returning to the form focused a different draft")
				}
			}
			if s.DiffViewers.Forms[8].Notes[tc.id] != note || note.Get() != "New comment" {
				t.Fatal("returning to the form lost the original draft")
			}
			tt.Type("resumed")
			if !strings.Contains(d.Notes["1:10"].Get(), "resumed") || note.Get() != "New comment" {
				t.Fatal("typing after navigation did not resume the focused draft")
			}
		})
	}
}

func TestDiffViewerDraftLeavesFocusWithSearch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffViewer-09")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Comment draft")
	tt.Type("review")
	s.RestoreBrowserHistory("#components/DiffViewer-01")
	tt.Frame()
	search := galleryText("en", "shellSearchLabel")
	mustClick(t, tt, search)
	s.RestoreBrowserHistory("#components/DiffViewer-09")
	tt.Frame()
	if !tt.Focused(search) {
		t.Fatal("returning to a draft moved focus out of search")
	}
	tt.Type("tag")
	if s.Query != "tag" || s.DiffViewers.Forms[8].Notes["1:10"].Get() != "review" {
		t.Fatal("search input was routed to a comment")
	}
}

func TestDiffViewerPatchAndUsageMatch(t *testing.T) {
	d := newDiffViewerDemo(12)
	tt := newGalleryTester(t, func() { renderDiffViewer(12, d) }, 740, 460)
	tt.Click(diffCopy("zh-Hans", "CopyPatch"))
	if tt.Clipboard() != diffPatch {
		t.Fatal("raw patch changed")
	}
	for _, mode := range []string{"binary", "invalid", "text"} {
		d.PatchMode.Set(mode)
		tt.Frame()
	}
	if !tt.HasText("@@ -41,3 +41,4 @@ func config()") {
		t.Fatal("patch header lost original line numbers")
	}
	s := New()
	defer s.Close()
	d = s.DiffViewers.form(2, false)
	d.Inline.Set("none")
	d.Views[0].Inline = editor.DiffInlineNone
	if detail := s.diffViewerSections(2); detail.BuildCode != nil || detail.resolveCode() != compiledExample("DiffViewer-03") {
		t.Fatal("DiffViewer-03 expected static compiled example")
	}
	d = newDiffViewerDemo(15)
	if d.Views[0].New.LineCount() != 10001 || len(d.Views[0].Hunks()) != 3 {
		t.Fatal("large fixture not as documented")
	}
	tt = newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(true)); renderDiffViewer(15, d) }, 740, 460)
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
	tt := newGalleryTester(t, s.View, 1440, 1050)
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

func TestDiffViewerHostReviewHoverClickWithoutCaret(t *testing.T) {
	d := newDiffViewerDemo(9)
	tt := newGalleryTester(t, func() { renderDiffViewer(9, d) }, 740, 440)
	tt.SetLocale("en")
	delLine, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
	if !ok {
		t.Fatal("missing changed old line")
	}
	tt.MoveTo(ui.Point{X: delLine.Bounds.X + 40, Y: delLine.Bounds.Y + delLine.Bounds.H/2})
	tt.Frame() // Apply the posted hover anchor.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Request review")
	if !ok {
		t.Fatal("hovering hunk did not reveal Request review action")
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	if d.Pending.Get() == nil {
		t.Fatal("clicking hovered Request review did not start review request")
	}
	if newSide, ok := tt.AccessByRole(ui.RoleTextField, "New text"); !ok || newSide.Focused {
		t.Fatalf("clicking Request review leaked focus to new editor: %+v", newSide)
	}
	tt.Advance(time.Second)
	if d.Feedback.Get() != diffCopy("en", "Reviewed") {
		t.Fatalf("review feedback = %q, want %q", d.Feedback.Get(), diffCopy("en", "Reviewed"))
	}
}

func TestDiffViewerThemeSettingsLabelsAndEmptyNotice(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffViewer-12")
	tt := newGalleryTester(t, s.View, 1440, 1050)
	if !tt.HasText("代码主题") || !tt.HasText("代码外观") {
		t.Fatal("DiffViewer-12 missing Chinese visible labels for theme/appearance settings")
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Code theme") || !tt.HasText("Code appearance") {
		t.Fatal("DiffViewer-12 missing English visible labels for theme/appearance settings")
	}
	shot(t, tt, "diffviewer-12-bright-en")
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	tt.Frame()
	shot(t, tt, "diffviewer-12-oled-en")
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	s.RestoreBrowserLocation("#components/DiffViewer-15")
	tt.Frame()
	if !tt.HasText("Empty file") || !tt.HasText("Both sides have no content to compare") {
		t.Fatal("DiffViewer-15 missing centered empty-file notice in English")
	}
	shot(t, tt, "diffviewer-15-bright-en")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("两侧均为空文件") || !tt.HasText("旧版本与新版本当前均无内容") {
		t.Fatal("DiffViewer-15 missing centered empty-file notice in Chinese")
	}
}
