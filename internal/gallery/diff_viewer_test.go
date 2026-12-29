package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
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
		if !ok || e.key != id || e.NavigationModule != "差异对比" || e.NavigationGroup != "阅读与开发" {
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
	s.activeContentsState().jump("DiffViewer-06")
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
	if err := tt.Click("批注草稿 · 新版第 11 行"); err != nil {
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
			const label = "Comment draft · New line 11"
			target := strings.TrimSuffix(tc.side, " text") + " line 16"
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
				if tc.layout == editor.DiffUnified {
					if _, selected := comparison.SelectedLines(); !selected {
						tt.ClickAt(ui.Point{X: line.Bounds.X - 14*tc.zoom, Y: line.Bounds.Center().Y})
					}
				} else {
					tt.MoveTo(ui.Point{X: side.Bounds.X + 8*tc.zoom, Y: line.Bounds.Y + line.Bounds.H/2})
				}
				mustClick(t, tt, "Comment · "+target)
				tt.Frame() // Reveal the draft after the native annotation layout has committed.
			}
			openLine()
			side, _ := tt.AccessByRole(ui.RoleTextField, tc.side)
			if tc.layout == editor.DiffSplit {
				// Opening line 16 needs a scroll, but there is room to start on a whole line.
				y := comparison.ScrollY()
				aligned := false
				for line := range 16 {
					if comparison.LineTop(editor.DiffNew, line) == y {
						aligned = true
						break
					}
				}
				if !aligned {
					t.Fatalf("revealing the draft sliced the top line at %v", y)
				}
				end := y + comparison.ViewportHeight()
				if end > comparison.LineTop(editor.DiffNew, 16) && end < comparison.LineTop(editor.DiffNew, 17) {
					t.Fatalf("revealing the draft sliced the following line at %v", end)
				}
			}
			var focused, existing ui.AccessInfo
			for _, field := range tt.AccessAll() {
				if field.Role == ui.RoleTextField && (field.Name == label || field.Name == "Comment draft · "+target) {
					if field.Focused {
						focused = field
					}
					if field.Value == "Existing" {
						existing = field
					}
				}
			}
			box, view := focused.Bounds, side.Bounds
			if !focused.Focused || focused.Name != "Comment draft · "+target || focused.Value != "" {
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
			if tc.layout == editor.DiffSplit {
				// Reactivating the focused draft must preserve the edit across other actions.
				current := validationTarget(t, tt, ui.RoleInsertion, "\t\tTimeout: 30,")
				view := validationTarget(t, tt, ui.RoleTextField, "New text")
				tt.MoveTo(ui.Point{X: view.Bounds.X + 8, Y: current.Bounds.Center().Y})
				mustClick(t, tt, "Comment · New line 11")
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
				if strings.HasPrefix(field.Name, "Comment draft · ") && field.Focused && (field.Name != label || field.Value != d.Notes["1:10"].Get()) {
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

func TestDiffViewerDraftFocusAcrossLayout(t *testing.T) {
	d := newDiffViewerDemo(8)
	tt := newGalleryTester(t, func() { renderDiffViewer(8, d) }, 880, 540)
	const draft = "批注草稿 · 新版第 11 行"
	mustClick(t, tt, draft)
	for _, hint := range []string{"点击单个行号即可批注", "悬停行号，点击 + 批注"} {
		mustClick(t, tt, "统一视图")
		tt.Frame()
		if !tt.Focused(draft) || !tt.HasExactText(hint) {
			t.Fatalf("expected focus in the same draft and hint %q", hint)
		}
		tt.Type("a")
	}
	if got := d.Notes["1:10"].Get(); got != "aa" {
		t.Fatalf("draft after switching layouts: %q", got)
	}
}

func TestDiffViewerDraftLeavesFocusWithSearch(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffViewer-09")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	mustClick(t, tt, "Comment draft · New line 11")
	tt.Type("review")
	s.RestoreBrowserLocation("#components/DiffViewer-01")
	tt.Frame()
	search := galleryText("en", "shellSearchLabel")
	mustClick(t, tt, search)
	s.RestoreBrowserLocation("#components/DiffViewer-09")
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
	synctest.Test(t, func(t *testing.T) {
		d := newDiffViewerDemo(15)
		tt := newGalleryTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(true)); renderDiffViewer(15, d) }, 740, 460)
		waitLargeDiff(t, tt, d.Views[0], "0 / 3", "", false)
		if d.Views[0].New.LineCount() != 10001 || len(d.Views[0].Hunks()) != 3 {
			t.Fatal("large fixture not as documented")
		}
		d.Views[0].GoToHunk(2)
		tt.Frame()
		if d.Views[0].ScrollY() <= 0 {
			t.Fatal("large diff did not scroll to final hunk")
		}
		diffImage(t, tt, "large-final-hunk")
	})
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

func TestDiffViewerGallerySpecimenGeometryAndFeedback(t *testing.T) {
	t.Run("inline-prefix-sample", func(t *testing.T) {
		split := newDiffViewerDemo(0)
		inline := newDiffViewerDemo(2)
		oldText := inline.Views[0].Old.String()
		newText := inline.Views[0].New.String()
		if oldText == split.Views[0].Old.String() || newText == split.Views[0].New.String() {
			t.Fatalf("DiffViewer-03 shares identical text with DiffViewer-01")
		}
		if !strings.Contains(oldText, `Name: "previewEast"`) || !strings.Contains(newText, `Name: "previewWest"`) {
			t.Fatalf("DiffViewer-03 missing shared-prefix identifier diff:\nold=%s\nnew=%s", oldText, newText)
		}
		tt := newGalleryTester(t, func() { renderDiffViewer(2, inline) }, 880, 460)
		for _, tc := range []struct {
			id   string
			want editor.DiffInline
		}{
			{"word", editor.DiffInlineWordAlt},
			{"none", editor.DiffInlineNone},
			{"char", editor.DiffInlineChar},
		} {
			inline.Inline.Set(tc.id)
			tt.Frame()
			if inline.Views[0].Inline != tc.want {
				t.Fatalf("inline mode %q set %v, want %v", tc.id, inline.Views[0].Inline, tc.want)
			}
		}
	})

	t.Run("editable-target-cue", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DiffViewer-06")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()
		newSide, ok := tt.AccessByRole(ui.RoleTextField, "New text")
		if !ok {
			t.Fatal("missing New text editor")
		}
		var headerCue ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Name == "Editable new version" && a.Bounds.H > 0 && a.Bounds.Y+a.Bounds.H <= newSide.Bounds.Y && a.Bounds.X >= newSide.Bounds.X {
				headerCue = a
			}
		}
		if headerCue.Bounds.H == 0 {
			t.Fatalf("DiffViewer-06 missing header editable indicator above right pane (newSide=%v)", newSide.Bounds)
		}
		t.Logf("DiffViewer-06 headerCue=%v newSide=%v", headerCue.Bounds, newSide.Bounds)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		var zhCue bool
		for _, a := range tt.AccessAll() {
			if a.Name == "新版本可编辑" && a.Bounds.H > 0 && a.Bounds.Y+a.Bounds.H <= newSide.Bounds.Y && a.Bounds.X >= newSide.Bounds.X {
				zhCue = true
			}
		}
		if !zhCue {
			t.Fatal("DiffViewer-06 header editable indicator did not switch to Chinese")
		}
	})

	t.Run("local-actions-feedback-proximity", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DiffViewer-07")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()
		footer, ok := tt.AccessNamed("Editable new version")
		if !ok {
			t.Fatal("missing viewer status bar")
		}
		hint, ok := tt.AccessNamed(diffCopy("en", "LocalActions"))
		if !ok {
			t.Fatal("missing local actions guidance")
		}
		gap := hint.Bounds.Y - (footer.Bounds.Y + footer.Bounds.H)
		t.Logf("DiffViewer-07 footer=%v hint=%v gap=%.1f", footer.Bounds, hint.Bounds, gap)
		if gap > 32 || hint.Bounds.Y+hint.Bounds.H > 860 {
			t.Fatalf("DiffViewer-07 guidance too far from panel: footer=%v hint=%v gap=%.1f", footer.Bounds, hint.Bounds, gap)
		}
		insLine, ok := tt.AccessByRole(ui.RoleInsertion, "\t\tTimeout: 30,")
		if !ok {
			t.Fatal("missing changed new line")
		}
		tt.MoveTo(ui.Point{X: insLine.Bounds.X + 40, Y: insLine.Bounds.Y + insLine.Bounds.H/2})
		tt.Frame()
		keepBtn, ok := tt.AccessByRole(ui.RoleButton, "Keep")
		if !ok {
			t.Fatal("hovering hunk did not reveal Keep action")
		}
		tt.ClickAt(keepBtn.Bounds.Center())
		if !strings.Contains(s.DiffViewers.Forms[6].Views[0].Old.String(), "Timeout: 30,") {
			t.Fatal("Keep did not adopt New hunk into Old")
		}
	})

	t.Run("host-review-feedback-in-viewport", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DiffViewer-10")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()
		delLine, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
		if !ok {
			t.Fatal("missing changed old line")
		}
		tt.MoveTo(ui.Point{X: delLine.Bounds.X + 40, Y: delLine.Bounds.Y + delLine.Bounds.H/2})
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "Request review")
		if !ok {
			t.Fatal("missing Request review action")
		}
		tt.ClickAt(btn.Bounds.Center())
		if b, ok := tt.AccessByRole(ui.RoleButton, diffCopy("en", "Reviewing")); !ok || !b.Disabled {
			t.Fatalf("pending review action = %+v", b)
		}
		pending, ok := tt.AccessNamed(diffCopy("en", "Pending"))
		if !ok || pending.Bounds.H <= 0 {
			t.Fatalf("missing pending feedback: %+v", pending)
		}
		footer, _ := tt.AccessNamed("Editable new version")
		gap := pending.Bounds.Y - (footer.Bounds.Y + footer.Bounds.H)
		t.Logf("DiffViewer-10 footer=%v pending=%v gap=%.1f", footer.Bounds, pending.Bounds, gap)
		if pending.Bounds.Y+pending.Bounds.H > 820 || gap > 64 {
			t.Fatalf("DiffViewer-10 pending feedback clipped or far from panel: footer=%v pending=%v gap=%.1f", footer.Bounds, pending.Bounds, gap)
		}
		tt.Advance(time.Second)
		reviewed, ok := tt.AccessNamed(diffCopy("en", "Reviewed"))
		if !ok || reviewed.Bounds.Y+reviewed.Bounds.H > 820 {
			t.Fatalf("DiffViewer-10 reviewed feedback clipped or missing: %+v", reviewed)
		}
		if delta := reviewed.Bounds.Y - pending.Bounds.Y; delta < -1 || delta > 1 {
			t.Fatalf("DiffViewer-10 status slot shifted between pending and reviewed: pending=%v reviewed=%v", pending.Bounds, reviewed.Bounds)
		}
	})

	t.Run("shared-views-same-screen-and-initial-line", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DiffViewer-11")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		ed, ok := tt.AccessByRole(ui.RoleTextField, "Code editor")
		if !ok {
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleTextField && a.Name != "Old text" && a.Name != "New text" && a.Name != galleryText("en", "shellSearchLabel") {
					ed, ok = a, true
				}
			}
		}
		if !ok {
			t.Fatal("missing shared code editor")
		}
		edStatus, statusOK := tt.AccessNamed("Unmodified")
		d := s.DiffViewers.Forms[10]
		first, last := d.Editor.VisibleLines()
		t.Logf("DiffViewer-11 visible=[%d,%d] editorBounds=%v statusBounds=%v", first, last, ed.Bounds, edStatus.Bounds)
		if first != 7 || last < 14 {
			t.Fatalf("DiffViewer-11 shared editor did not start at line 8 showing shared changes: visible=[%d,%d]", first, last)
		}
		if ed.Bounds.H < 160 || ed.Bounds.Y+ed.Bounds.H > 870 {
			t.Fatalf("DiffViewer-11 shared editor clipped or too close to 900px edge: %v", ed.Bounds)
		}
		if !statusOK || edStatus.Bounds.Y+edStatus.Bounds.H > 895 {
			t.Fatalf("DiffViewer-11 shared editor status bar clipped below 900px viewport: ok=%v bounds=%v", statusOK, edStatus.Bounds)
		}
		// Manual scrolling must stay intact across route revisits.
		d.Editor.ScrollTo(0)
		tt.Frame()
		s.RestoreBrowserLocation("#components/DiffViewer-01")
		tt.Frame()
		s.RestoreBrowserLocation("#components/DiffViewer-11")
		tt.Frame()
		tt.Frame()
		if gotFirst, _ := d.Editor.VisibleLines(); gotFirst != 0 {
			t.Fatalf("DiffViewer-11 revisit overrode manual scroll: first=%d, want 0", gotFirst)
		}
	})

	t.Run("theme-settings-visible-first-screen", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/DiffViewer-12")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleInsertion, "\treturn true"); !ok {
			t.Fatal("DiffViewer-12 trimmed height clipped the second changed hunk")
		}
		for _, name := range []string{"Code theme", "Code appearance"} {
			cb, ok := tt.AccessNamed(name)
			if !ok {
				t.Fatalf("missing %q picker", name)
			}
			t.Logf("DiffViewer-12 %q bounds=%v", name, cb.Bounds)
			if cb.Bounds.Y+cb.Bounds.H > 820 {
				t.Fatalf("DiffViewer-12 %q picker too close to or below 900px viewport: %v", name, cb.Bounds)
			}
		}
	})

	t.Run("patch-unavailable-preserves-height-and-updates-feedback", func(t *testing.T) {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			s := New()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			s.RestoreBrowserLocation("#components/DiffViewer-13")
			tt := newGalleryTester(t, s.View, 1440, 1250)
			tt.SetLocale("en")
			tt.Frame()
			pickerBefore, ok := tt.AccessNamed(diffCopy("en", "PatchInput"))
			if !ok {
				s.Close()
				t.Fatalf("mode %v: missing patch input picker", mode)
			}
			d := s.DiffViewers.Forms[12]
			for _, tc := range []struct {
				patchMode, title, detail string
			}{
				{"invalid", diffCopy("en", "InvalidPatch"), diffCopy("en", "Invalid")},
				{"binary", diffCopy("en", "BinaryPatch"), diffCopy("en", "Binary")},
			} {
				d.PatchMode.Set(tc.patchMode)
				tt.Frame()
				tt.Frame()
				pickerAfter, ok := tt.AccessNamed(diffCopy("en", "PatchInput"))
				if !ok {
					s.Close()
					t.Fatalf("mode %v/%s: missing picker", mode, tc.patchMode)
				}
				delta := pickerAfter.Bounds.Y - pickerBefore.Bounds.Y
				t.Logf("DiffViewer-13 mode=%v patch=%s before=%v after=%v delta=%.1f", mode, tc.patchMode, pickerBefore.Bounds, pickerAfter.Bounds, delta)
				if delta < -1 || delta > 1 {
					s.Close()
					t.Fatalf("DiffViewer-13 picker shifted in %v/%s: before=%v after=%v delta=%.1f", mode, tc.patchMode, pickerBefore.Bounds, pickerAfter.Bounds, delta)
				}
				if _, ok := tt.AccessByRole(ui.RoleStatus, tc.title); !ok {
					s.Close()
					t.Fatalf("DiffViewer-13 missing status notice title %q in %v/%s", tc.title, mode, tc.patchMode)
				}
				description, hasDescription := tt.AccessByRole(ui.RoleText, tc.detail)
				receipt, hasReceipt := tt.AccessByRole(ui.RoleStatus, tc.detail)
				if !hasDescription || !hasReceipt || description.Offscreen || receipt.Offscreen || description.Bounds.H <= 0 || receipt.Bounds.H <= 0 || description.Bounds.Y+description.Bounds.H > pickerAfter.Bounds.Y || receipt.Bounds.Y < pickerAfter.Bounds.Y+pickerAfter.Bounds.H {
					s.Close()
					t.Fatalf("DiffViewer-13 missing notice detail %q in %v/%s", tc.detail, mode, tc.patchMode)
				}
				if tt.HasText(diffCopy("en", "PatchHint")) {
					s.Close()
					t.Fatalf("DiffViewer-13 kept stale raw-patch feedback in %v/%s", mode, tc.patchMode)
				}
			}
			d.PatchMode.Set("text")
			tt.Frame()
			if !tt.HasText(diffCopy("en", "PatchHint")) || !tt.HasText("@@ -41,3 +41,4 @@ func config()") {
				s.Close()
				t.Fatalf("DiffViewer-13 did not restore text patch and feedback in %v", mode)
			}
			s.Close()
		}
	})

	t.Run("large-jump-targets-final-hunk", func(t *testing.T) {
		synctest.Test(t, testLargeDiffJump)
	})
}

// Drain only requested frames. Reading Comparing in the loop could deliver the
// result itself, masking a missed update when the counter stays the same.
func waitLargeDiff(t *testing.T, tt *ui.Tester, v *editor.DiffState, counter, label string, disabled bool) {
	t.Helper()
	synctest.Wait()
	for i := 0; i < 64 && tt.FrameRequested(); i++ {
		tt.Frame()
		synctest.Wait()
	}
	jump, found := tt.AccessByRole(ui.RoleButton, label)
	mounted := counter != ""
	if tt.FrameRequested() || tt.Animating() || mounted && !tt.HasExactText(counter) ||
		label != "" && (found != mounted || found && jump.Disabled != disabled) {
		t.Fatalf("counter=%q visible=%v button=%q found=%v disabled=%v want=%v comparing=%v frameRequested=%v animating=%v",
			counter, tt.HasExactText(counter), label, found, jump.Disabled, disabled, v.Comparing(), tt.FrameRequested(), tt.Animating())
	}
}

func testLargeDiffJump(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffViewer-16")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	d := s.DiffViewers.Forms[15]
	v := d.Views[0]
	label := diffCopy("en", "LastChange")
	jump := func() ui.AccessInfo {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || b.Offscreen {
			t.Fatalf("missing %q button", label)
		}
		return b
	}
	waitFor := func(counter string, disabled bool) {
		t.Helper()
		waitLargeDiff(t, tt, v, counter, label, disabled)
	}
	if jump().Disabled {
		diffImage(t, tt, "large-comparing")
	}
	waitFor("0 / 3", false)
	if v.ScrollY() != 0 {
		t.Fatalf("unexpected initial scroll=%v", v.ScrollY())
	}

	// A reload can carry all three old changes. Check the actual binding
	// before any frame can deliver the result or advance a frame loop.
	reload := func(text string) ui.AccessInfo {
		t.Helper()
		v.Old.Reset(text)
		if !v.Comparing() {
			t.Fatal("expected a background comparison on reload")
		}
		v.Refresh()
		b := jump()
		// A fast result may already be ready when Refresh runs the bindings.
		if tt.Animating() || !b.Disabled && v.Comparing() {
			t.Fatalf("reload before first frame: disabled=%v animating=%v", b.Disabled, tt.Animating())
		}
		return b
	}
	baseline := v.Old.String()
	if b := reload(baseline); b.Disabled {
		tt.ClickAt(b.Bounds.Center())
	}
	waitFor("0 / 3", false)
	if v.ScrollY() != 0 {
		t.Fatal("pending click scrolled after delivery")
	}

	// Replace both buffers before release without disabling or remounting
	// the button. These equal-version texts have a synchronous jump target.
	pt := jump().Bounds.Center()
	old, next := v.Old, v.New
	tt.Press(pt, 0)
	v.Old, v.New = editor.NewBuffer(""), editor.NewBuffer("one\nthree\n")
	v.Old.Reset("one\ntwo\n")
	if v.Old.Version() != old.Version() || v.New.Version() != next.Version() || jump().Disabled {
		t.Fatal("replacement must keep both versions and the button enabled")
	}
	tt.Release(pt)
	if idx, _ := v.CurrentHunk(); idx != -1 {
		t.Fatalf("stale press selected hunk %d on equal-version buffers", idx)
	}
	v.Old, v.New = old, next
	d.revision.Update(func(n uint64) uint64 { return n + 1 })
	waitFor("0 / 3", false)

	// A full replacement can also finish comparing before release.
	tt.Press(pt, 0)
	v.New = editor.NewBuffer(v.New.String())
	d.revision.Update(func(n uint64) uint64 { return n + 1 })
	waitFor("0 / 3", false)
	tt.Release(pt)
	if idx, _ := v.CurrentHunk(); idx != -1 {
		t.Fatalf("stale press selected hunk %d on the replacement", idx)
	}
	waitFor("0 / 3", false)

	checkLast := func() {
		t.Helper()
		waitFor("3 / 3", false)
		idx, inside := v.CurrentHunk()
		hunks := v.Hunks()
		line, visible := tt.AccessByRole(ui.RoleInsertion, "var item09997 = -1")
		if !inside || idx != 2 || len(hunks) != 3 || hunks[idx].NewStart != 9996 || !visible || line.Offscreen || !jump().Focused {
			t.Fatalf("jump target: idx=%d inside=%v hunks=%+v line=%+v focused=%v", idx, inside, hunks, line, jump().Focused)
		}
	}
	mustClick(t, tt, label)
	checkLast()
	mustClick(t, tt, "Previous change")
	waitFor("2 / 3", false)
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	checkLast()

	mustClick(t, tt, "Previous change")
	waitFor("2 / 3", false)
	reload(baseline)
	s.RestoreBrowserLocation("#components/DiffViewer-15")
	if _, found := tt.AccessByRole(ui.RoleButton, label); found || tt.Animating() {
		t.Fatal("jump button or animation survived navigation before delivery")
	}
	waitFor("", false)
	s.RestoreBrowserLocation("#components/DiffViewer-16")
	waitFor("2 / 3", false)

	// With identical texts the action must stay disabled even if the
	// background work finishes before the first frame.
	identical := reload(v.New.String())
	if !identical.Disabled {
		t.Fatal("jump enabled while reloading identical texts")
	}
	tt.ClickAt(identical.Bounds.Center())
	diffImage(t, tt, "large-reload")
	waitFor("No changes", true)
}

func TestDiffViewer08LocalizedSingleAndRangeSelection(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DiffViewer-08")
	tt := newGalleryTester(t, s.View, 1440, 1000, reducedMotionTesterOptions)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	d := s.DiffViewers.Forms[7]
	v := d.Views[0]

	gutterPoint := func(paneName string, side editor.DiffSide, line int) ui.Point {
		t.Helper()
		pane, ok := tt.AccessByRole(ui.RoleTextField, paneName)
		if !ok {
			t.Fatalf("missing diff pane %q", paneName)
		}
		return ui.Point{
			X: pane.Bounds.X + 18,
			Y: pane.Bounds.Y + float32(v.LineTop(side, line)-v.ScrollY()) + 8,
		}
	}

	// Click line 10 (0-based 9) gutter on Old side in Chinese: localized side name, single number (not 10–10).
	tt.ClickAt(gutterPoint("旧文本", editor.DiffOld, 9))
	tt.Frame()
	if !tt.HasExactText("旧版本 · 10") || tt.HasText("Old ·") || tt.HasText("10–10") {
		t.Fatalf("zh-Hans single line selection wrong: texts=%v", tt.Texts())
	}

	// Live locale switch updates readout to English single line.
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasExactText("Old · 10") || tt.HasText("10–10") {
		t.Fatalf("en single line selection wrong: texts=%v", tt.Texts())
	}

	// Shift-click line 12 (0-based 11) gutter on Old side to form a multi-line range.
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(gutterPoint("Old text", editor.DiffOld, 11))
	tt.HoldModifiers(0)
	tt.Frame()
	if !tt.HasExactText("Old · 10–12") {
		t.Fatalf("en range selection wrong: texts=%v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasExactText("旧版本 · 10–12") {
		t.Fatalf("zh-Hans range selection wrong: texts=%v", tt.Texts())
	}

	// Click line 11 (0-based 10) gutter on New side.
	tt.ClickAt(gutterPoint("新文本", editor.DiffNew, 10))
	tt.Frame()
	if !tt.HasExactText("新版本 · 11") {
		t.Fatalf("zh-Hans new single line wrong: texts=%v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasExactText("New · 11") {
		t.Fatalf("en new single line wrong: texts=%v", tt.Texts())
	}

	// Pressing Escape clears the line selection and hides the selection readout.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, has := v.SelectedLines(); has || tt.HasExactText("New · 11") {
		t.Fatalf("Escape did not clear DiffViewer-08 selection readout: has=%t texts=%v", has, tt.Texts())
	}
}

func TestDiffViewer09DismissDraftAndRetentionHint(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DiffViewer-09")
			tt := newGalleryTester(t, s.View, 1440, 1000, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			tt.Frame()

			d := s.DiffViewers.Forms[8]
			v := d.Views[0]
			if len(v.Annotations) != 1 {
				t.Fatalf("expected 1 initial annotation, got %d", len(v.Annotations))
			}
			dismissLabel := diffCopy(locale, "DismissDraft")
			if dismissLabel == "" || dismissLabel == "diffViewerDismissDraft" {
				t.Fatalf("%s: missing diffViewerDismissDraft locale entry", locale)
			}
			dismissBtn := validationTarget(t, tt, ui.RoleButton, dismissLabel+" · "+diffNoteLine(locale, editor.DiffNew, 10))
			tt.ClickAt(dismissBtn.Bounds.Center())
			tt.Frame()
			if len(v.Annotations) != 0 || len(d.Notes) != 0 {
				t.Fatalf("%s: dismissing draft did not remove annotation: annotations=%d notes=%d", locale, len(v.Annotations), len(d.Notes))
			}

			// Re-adding on the same line after dismissal must create a fresh editable draft.
			v.OnGutterButton(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
			tt.Frame()
			if len(v.Annotations) != 1 || d.Notes["1:10"] == nil {
				t.Fatalf("%s: could not reopen draft after dismissal", locale)
			}
		})
	}
}

func TestDiffViewer13SimulatedErrorExplainsReturnToSample(t *testing.T) {
	for _, tc := range []struct {
		locale, wantSubstr string
	}{
		{"en", "Partial text patch"},
		{"zh-Hans", "局部文本补丁"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/DiffViewer-13")
			tt := newGalleryTester(t, s.View, 1440, 1000, reducedMotionTesterOptions)
			tt.SetLocale(tc.locale)
			d := s.DiffViewers.Forms[12]

			for _, mode := range []string{"invalid", "binary"} {
				d.PatchMode.Set(mode)
				tt.Frame()
				key := "Invalid"
				if mode == "binary" {
					key = "Binary"
				}
				detail := diffCopy(tc.locale, key)
				if !strings.Contains(detail, tc.wantSubstr) {
					t.Fatalf("%s/%s: detail %q should explain switching back to %q", tc.locale, mode, detail, tc.wantSubstr)
				}
			}
		})
	}
}

func renderDiffViewer(i int, d *diffViewerDemo) {
	renderDiffViewerWithStyle(i, d, codeblock.CodeStyleAuto)
}
