package gallery

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func saveEditorImage(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_CODE_EDITOR_EVIDENCE")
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
	err = png.Encode(f, tt.Image())
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
}
func focusGalleryEditor(t testing.TB, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing native editor %q", label)
	}
	tt.Press(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 20}, 0)
	tt.Release(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 20})
}
func TestCodeEditorGalleryCatalogBoundsAndNativeRenders(t *testing.T) {
	// The custom completion form is taught before languages, themes and document workflows.
	for position, index := range []int{0, 1, 2, 3, 4, 5, 6, 12, 7, 8, 9, 10, 11} {
		id := codeEditorIDs[index]
		code := fmt.Sprintf("CodeEditor-%02d", position+1)
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.key != id || entry.NavigationModule != "代码编辑器" || entry.NavigationGroup != "阅读与开发" {
			t.Fatalf("invalid code editor registration: %+v", entry)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, float32(width), 1050)
					if !tt.HasText(code) {
						t.Fatal("missing stable editor identity")
					}
					// Target the editor rather than the wide shell's search input.
					d := s.CodeEditors.Forms[index]
					label := codeBlockFilename(d.Language.Get())
					switch index {
					case 7:
						label = "playground.go"
					case 8, 10:
						label = "main.go"
					case 9:
						label = "shared-1.go"
					}
					body, ok := tt.AccessByRole(ui.RoleTextField, label)
					if !ok || body.Bounds.W < 100 || body.Bounds.X < 0 || body.Bounds.X+body.Bounds.W > float32(width)+1 {
						t.Fatalf("unreachable native editor: %+v", body)
					}
					saveEditorImage(t, tt, fmt.Sprintf("%s-%d-dark-%t", code, width, dark))
				})
			}
		}
	}
}
func TestCodeEditorGalleryNativeMultiCursor(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-06")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()
	view := s.CodeEditors.Forms[5].Views[0]
	action := editorCopy("en", "SelectAllMatches")
	message := editorCopy("en", "NoItemMatches")
	original := view.Buffer.String()
	tt.UseScreenReader()
	mustClick(t, tt, action)
	tt.Type("row")
	rows := strings.ReplaceAll(original, "item", "row")
	carets := view.Selections()
	if got := view.Buffer.String(); got != rows || len(carets) != 3 {
		t.Fatalf("multi-cursor edit = %q, carets = %v", got, carets)
	}

	version := view.Version()
	if got := tt.Announcements(); slices.Contains(got, message) {
		t.Fatalf("successful selection announced a miss: %v", got)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		mustClick(t, tt, action)
		if got := tt.Announcements(); !slices.Equal(got, []string{message}) {
			t.Fatalf("miss %d announced %v, want %q once", attempt, got, message)
		}
	}
	if got := view.Selections(); !slices.Equal(got, carets) || view.Version() != version || view.Buffer.String() != rows {
		t.Fatalf("miss changed text or carets: %q, %v, want %q, %v", view.Buffer.String(), got, rows, carets)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, message); !ok || !tt.Focused("report.tsx") {
		t.Fatal("missing no-match feedback or editor focus")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := view.Buffer.String(); got != original || tt.HasExactText(message) {
		t.Fatalf("undo did not restore matches and clear feedback: %q", got)
	}
	if got := tt.Announcements(); slices.Contains(got, message) {
		t.Fatalf("undo repeated the miss: %v", got)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if got := view.Buffer.String(); got != rows {
		t.Fatalf("redo after a miss = %q, want %q", got, rows)
	}
	mustClick(t, tt, action)
	tt.Type("X")
	if got := view.Buffer.String(); got != strings.ReplaceAll(rows, "row", "rowX") || tt.HasExactText(message) {
		t.Fatalf("typing after a miss damaged the text or kept stale feedback: %q", got)
	}

	tt.Key(0, ui.KeyEscape)
	if got := view.Selections(); len(got) != 1 {
		t.Fatalf("Escape left multiple carets: %v", got)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("前缀🙂\n短 \"item\" + \"item\"")
	mustClick(t, tt, action)
	tt.Type("value")
	if got := view.Buffer.String(); got != "前缀🙂\n短 \"value\" + \"value\"" {
		t.Fatalf("edit after moving the matches = %q", got)
	}
}

func TestCodeEditorMultiCursorFeedbackLifetime(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	const detail = "#components/CodeEditor-06"
	s.RestoreBrowserLocation(detail)
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.UseScreenReader()
	d := s.CodeEditors.Forms[5]
	input, view := d.Handles[0], d.Views[0]
	original := view.Buffer.String()
	action := editorCopy("en", "SelectAllMatches")
	mustClick(t, tt, action)
	tt.Type("row")
	tt.Key(ui.Shift, ui.KeyLeft)
	selections := view.Selections()
	mustClick(t, tt, action)
	tt.SetLocale("zh-Hans")
	message := editorCopy("zh-Hans", "NoItemMatches")
	if d.Handles[0] != input || !tt.Focused("report.tsx") || !slices.Equal(view.Selections(), selections) {
		t.Fatal("locale change replaced the editor or lost its focus or selections")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, message); !ok || tt.HasExactText(editorCopy("en", "NoItemMatches")) {
		t.Fatal("locale change did not translate the visible miss")
	}
	tt.Announcements()
	for _, route := range []string{"#components/module/code-editor", "#components", "#components/CodeEditor-07"} {
		mustClick(t, tt, editorCopy("zh-Hans", "SelectAllMatches"))
		if got := tt.Announcements(); !slices.Equal(got, []string{message}) {
			t.Fatalf("before %s: announcements = %v, want %q once", route, got, message)
		}
		s.RestoreBrowserLocation(route)
		tt.Frame()
		s.RestoreBrowserLocation(detail)
		tt.Frame()
		if tt.HasExactText(message) || slices.Contains(tt.Announcements(), message) {
			t.Fatalf("return from %s revived no-match feedback", route)
		}
		if s.CodeEditors.Forms[5].Views[0] != view || !slices.Equal(view.Selections(), selections) {
			t.Fatalf("return from %s lost the original selections", route)
		}
	}
	mustClick(t, tt, editorCopy("zh-Hans", "SelectAllMatches"))
	tt.SetLocale("en")
	if !tt.HasExactText(editorCopy("en", "NoItemMatches")) || !slices.Equal(view.Selections(), selections) {
		t.Fatal("switching language after navigation lost the current feedback or selections")
	}
	focusGalleryEditor(t, tt, "report.tsx")
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := view.Buffer.String(); got != original {
		t.Fatalf("undo after navigation = %q, want %q", got, original)
	}
}

func TestCodeEditorGalleryNativeDocumentReturn(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-10")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	d := s.CodeEditors.Forms[8]
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("original draft")
	tt.Key(ui.Shift, ui.KeyHome)
	selection := d.Views[0].Selection()
	if selection.Anchor == selection.Head {
		t.Fatal("original document did not acquire a native selection")
	}
	if err := tt.Click("config.json"); err != nil {
		t.Fatal(err)
	}
	focusGalleryEditor(t, tt, "config.json")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("config draft")
	tt.Click("main.go")
	if d.Views[0].Selection() != selection {
		t.Fatal("document tab switch lost the original native selection")
	}
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.Views[0].Buffer.String() != codeBlockSamples["go"] || d.Views[1].Buffer.String() != "config draft" {
		t.Fatal("tab switch lost independent native undo")
	}
	s.RestoreBrowserLocation("#components/FileTree-02")
	tt.Frame()
	s.RestoreBrowserLocation("#components/CodeEditor-10")
	tt.Frame()
	if d != s.CodeEditors.Forms[8] || !d.Views[0].Buffer.CanRedo() {
		t.Fatal("hidden route discarded original document history")
	}
}

func TestCodeEditorDocumentsTabFocusRestoreAndModifiedIndicator(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-10")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetLocale("en")
	d := s.CodeEditors.Forms[8]

	mainTab, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok || mainTab.Description != "" {
		t.Fatalf("unmodified main.go tab should have no modified indicator: %+v", mainTab)
	}
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyHome)
	tt.Type("// modified\n")

	mainTab, ok = tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok || !strings.Contains(mainTab.Description, "Modified") {
		t.Fatalf("modified main.go tab missing modified indicator: %+v", mainTab)
	}
	configTab, ok := tt.AccessByRole(ui.RoleTab, "config.json")
	if !ok || configTab.Description != "" {
		t.Fatalf("unmodified config.json tab unexpectedly marked modified: %+v", configTab)
	}

	// Switching to config.json restores focus immediately to its editor while keeping main.go's indicator visible.
	if err := tt.Click("config.json"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("// cfg")
	if !strings.HasSuffix(d.Views[1].Buffer.String(), "// cfg") {
		t.Fatalf("switching to config.json did not restore editor focus for immediate typing: %q", d.Views[1].Buffer.String())
	}
	if mainTab, ok = tt.AccessByRole(ui.RoleTab, "main.go"); !ok || !strings.Contains(mainTab.Description, "Modified") {
		t.Fatalf("inactive modified main.go tab lost its modified indicator: %+v", mainTab)
	}

	// Switching back to main.go restores focus immediately to main.go's editor without clicking inside it.
	if err := tt.Click("main.go"); err != nil {
		t.Fatal(err)
	}
	tt.Type("// resumed")
	if !strings.Contains(d.Views[0].Buffer.String(), "// resumed") {
		t.Fatalf("switching back to main.go did not restore editor focus: %q", d.Views[0].Buffer.String())
	}
}
func TestCodeEditorGallerySaveNewerTypingFailureAndUnknown(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-12")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	d := s.CodeEditors.Forms[10]
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("submitted\n")
	tt.Click("保存编辑内容")
	if d.Pending == nil {
		t.Fatal("save action did not freeze an original file request")
	}
	frozen := d.Pending.Token
	tt.Type("newer")
	tt.Advance(time.Second)
	if d.Document.Disk.Text != frozen.Text || !strings.Contains(frozen.Text, "\r\n") || !d.Document.Dirty() || !d.Views[0].Buffer.CanUndo() {
		t.Fatal("receipt replaced newer typing, undo, or CRLF original")
	}
	d.Outcome.Set("failed")
	tt.Click("保存编辑内容")
	tt.Advance(time.Second)
	if d.Document.Feedback != status.SaveFailed || !d.Document.Dirty() {
		t.Fatal("failed save discarded current draft")
	}
	d.Outcome.Set("unknown")
	tt.Click("保存编辑内容")
	tt.Advance(time.Second)
	token, ok := d.Document.PendingSave()
	if !ok {
		t.Fatal("unknown receipt discarded original pending request")
	}
	tt.Key(ui.Ctrl, ui.KeyS)
	if d.Pending != nil {
		t.Fatal("unknown request was resent")
	}
	// Reconcile through the original route's action after further native input.
	tt.Type("later")
	if err := tt.Click("核对原保存结果"); err != nil {
		t.Fatal(err)
	}
	if _, pending := d.Document.PendingSave(); pending || d.Document.Disk.Text != token.Text || !d.Document.Dirty() || d.Views[0].Buffer.String() == strings.ReplaceAll(token.Text, "\r\n", "\n") {
		t.Fatal("original reconciliation overwrote newer current draft")
	}
	saveEditorImage(t, tt, "save-reconciled-newer-draft")
}

func TestCodeEditorGallerySaveSettlesAfterLeavingDetail(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-12")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	d := s.CodeEditors.Forms[10]
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("original submitted draft\n")
	if err := tt.Click("保存编辑内容"); err != nil {
		t.Fatal(err)
	}
	if d.Pending == nil {
		t.Fatal("save did not start")
	}
	submitted := d.Pending.Token.Text
	s.RestoreBrowserLocation("#components/CodeEditor-13")
	tt.Advance(time.Second)
	if d.Pending != nil || d.Document.Disk.Text != submitted || d.Document.Feedback != status.Confirmed {
		t.Fatal("original save did not settle while another detail was active")
	}
	s.RestoreBrowserLocation("#components/CodeEditor-12")
	tt.Frame()
	if d != s.CodeEditors.Forms[10] || d.Document.Dirty() || !d.Views[0].Buffer.CanUndo() {
		t.Fatal("return to original detail lost the confirmed owner or undo")
	}
}
func TestCodeEditorGalleryCompletionAndLargeNativeEnd(t *testing.T) {
	d := newCodeEditorDemo(12)
	tt := newGalleryTester(t, func() { renderCodeEditor(12, d) }, 620, 480)
	focusGalleryEditor(t, tt, "greet.go")
	d.Views[0].Select(0, 0)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeySpace)
	if !tt.HasText("Println") {
		t.Fatal("host completion items did not reach native menu")
	}
	tt.Key(0, ui.KeyEnter)
	if !strings.HasPrefix(d.Views[0].Buffer.String(), "Println") {
		t.Fatal("native completion did not insert the host candidate")
	}
	saveEditorImage(t, tt, "host-completion-inserted")
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-13")
	tt = newGalleryTester(t, s.View, 1440, 1000)
	d = s.CodeEditors.Forms[11]
	focusGalleryEditor(t, tt, "report.tsx")
	tt.Key(ui.Cmd, ui.KeyEnd)
	tt.Type(" // edited")
	if !strings.HasSuffix(d.Views[0].Buffer.String(), " // edited") || !d.Views[0].Buffer.CanUndo() || !d.modified() {
		t.Fatal("large native editor truncated final-line editing")
	}
	saveEditorImage(t, tt, "large-editor-end")
	tt.Key(ui.Cmd, ui.KeyZ)
	if d.modified() || strings.HasSuffix(d.Views[0].Buffer.String(), " // edited") {
		t.Fatal("large editor did not return to its saved status and original content on undo")
	}
}
func TestCodeEditorUsesCompiledExampleAcrossSettings(t *testing.T) {
	s := New()
	defer s.Close()
	for index, code := range codeEditorCodes {
		detail := s.codeEditorDetail(index)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("index %d (%s) expected static compiled example", index, code)
		}
	}
	d := s.CodeEditors.form(7, false)
	want := compiledExample("CodeEditor-09")
	d.Style.Set("catppuccin")
	d.ColorMode.Set("dark")
	d.Views[0].SoftWrap = true
	if detail := s.codeEditorDetail(7); detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatal("CodeEditor-09 compiled example drifted across settings")
	}
}

func TestCodeEditorNativePanelsAndModule(t *testing.T) {
	d := newCodeEditorDemo(4)
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		renderCodeEditor(4, d)
	}, 300, 480)
	if err := tt.Click("查找与替换"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello")
	if err := tt.Click("替换内容"); err != nil {
		t.Fatal(err)
	}
	tt.Type("你好")
	saveEditorImage(t, tt, "narrow-native-replace-panel")
	tt.Key(0, ui.KeyEscape)
	tt.Click("跳转到行")
	tt.Type("4")
	saveEditorImage(t, tt, "narrow-native-go-to-line")
	tt.Key(0, ui.KeyEnter)
	d.Views[0].Fold(2)
	tt.Frame()
	saveEditorImage(t, tt, "narrow-native-folded")
	// Reusing the same native state under a different code palette retains its draft.
	d.Style.Set("catppuccin")
	d.ColorMode.Set("light")
	tt.Frame()
	saveEditorImage(t, tt, "narrow-native-local-light-palette")
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/code-editor")
	tt = newGalleryTester(t, s.View, 1440, 1050)
	if d := s.moduleDocumentState(s.Browser.Module); d.Scroll.Y() != 0 {
		t.Fatalf("document tabs scrolled the module past its first form: %v", d.Scroll.Y())
	}
	_, settingsShown := tt.Find(galleryText("zh-Hans", "documentExample01"))
	if !tt.HasText("Basic Code Editor") || settingsShown || tt.HasText("组件合同") {
		t.Fatal("editor module is missing its pure-style showcase")
	}
	saveEditorImage(t, tt, "module-code-editor")
}

func TestCodeEditorToolbarToggleNativeRenders(t *testing.T) {
	for _, width := range []int{390, 720} {
		for _, dark := range []bool{false, true} {
			d := newCodeEditorDemo(4)
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(dark))
				renderCodeEditor(4, d)
			}, float32(width), 480)
			for i, panel := range []struct{ button, field string }{
				{"查找代码", "查找内容"}, {"查找与替换", "替换内容"}, {"跳转到行", "共 10 行"},
			} {
				if err := tt.Click(panel.button); err != nil {
					t.Fatal(err)
				}
				if _, ok := tt.Find(panel.field); !ok {
					t.Fatalf("missing panel: %s", panel.field)
				}
				name := fmt.Sprintf("toolbar-%d-%d-dark-%t", i, width, dark)
				saveEditorImage(t, tt, name+"-open")
				if err := tt.Click(panel.button); err != nil {
					t.Fatal(err)
				}
				if _, ok := tt.Find(panel.field); ok {
					t.Fatalf("panel stayed open: %s", panel.field)
				}
				saveEditorImage(t, tt, name+"-closed")
			}
		}
	}
}

func TestCodeEditorDetailToModuleNavigationKeepsOriginalDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-01")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	detail := s.CodeEditors.Forms[0]
	focusGalleryEditor(t, tt, "greet.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("original detail draft")
	if err := tt.Click(navigationText("zh-Hans", "代码编辑器")); err != nil {
		t.Fatal(err)
	}
	if s.Mode != "module" {
		t.Fatal("module navigation did not open the showcase")
	}
	tt.Frame()
	module := s.CodeEditors.Modules[0]
	if module == nil || module == detail || module.Views[0] == detail.Views[0] || module.Views[0].Buffer == detail.Views[0].Buffer {
		t.Fatal("module and retained detail share a native editing owner")
	}
	if module.Views[0].Buffer.String() != codeBlockSamples["go"] {
		t.Fatal("detail draft leaked into the module sample")
	}
	focusGalleryEditor(t, tt, "greet.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("independent module draft")
	if !tt.HasText("Code Editor") || !tt.HasText("Basic Code Editor") {
		t.Fatal("module did not render")
	}
	if detail.Views[0].Buffer.String() != "original detail draft" || !detail.Views[0].Buffer.CanUndo() {
		t.Fatal("module navigation changed the original detail draft/history")
	}
	saveEditorImage(t, tt, "detail-to-module-alive")
	s.RestoreBrowserLocation("#components/CodeEditor-01")
	tt.Frame()
	focusGalleryEditor(t, tt, "greet.go")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if detail.Views[0].Buffer.String() != codeBlockSamples["go"] {
		t.Fatal("returning from module lost native undo")
	}
	saveEditorImage(t, tt, "module-to-original-detail-undo")
	tt.Click(navigationText("zh-Hans", "代码编辑器"))
	focusGalleryEditor(t, tt, "greet.go")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if module.Views[0].Buffer.String() != codeBlockSamples["go"] || !detail.Views[0].Buffer.CanRedo() {
		t.Fatal("module undo changed the retained detail history")
	}
}

func TestCodeEditorDetailSaveReceiptStaysWithOriginalOwnerAfterModuleNavigation(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-12")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	detail := s.CodeEditors.Forms[10]
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("original saved draft\n")
	if err := tt.Click("保存编辑内容"); err != nil {
		t.Fatal(err)
	}
	if detail.Pending == nil {
		t.Fatal("missing original pending save")
	}
	token := detail.Pending.Token
	mustClick(t, tt, navigationText("zh-Hans", "代码编辑器"))
	s.activeContentsState().jump(codeForKeyForTest(codeEditorIDs[10]))
	tt.Frame()
	module := s.CodeEditors.Modules[10]
	if module == nil {
		t.Fatal("module save example did not mount")
	}
	tt.Advance(time.Second)
	if detail.Document.Disk.Text != token.Text || detail.Document.Dirty() {
		t.Fatal("original save did not settle while detail was hidden")
	}
	if module == detail || module.Document == detail.Document || module.Document.Disk.Version != "version-1" || module.Document.Disk.Text == token.Text {
		t.Fatal("original detail receipt crossed into the module document")
	}
}

func largeEditorPage() *State {
	page := New()
	page.ComponentsOnly = true
	page.RestoreBrowserLocation("#components/CodeEditor-13")
	return page
}

func benchmarkLargeEditor(b *testing.B) (*ui.Tester, *codeEditorDemo) {
	page := largeEditorPage()
	b.Cleanup(page.Close)
	tt := newGalleryTester(b, page.View, 1440, 1000, ui.TesterOptions{ReduceMotion: true})
	return tt, page.CodeEditors.Forms[11]
}

func BenchmarkCodeEditorGalleryLargeWarmFrame(b *testing.B) {
	tt, d := benchmarkLargeEditor(b)
	d.Views[0].Buffer.Edit(editor.Edit{Text: "// edited\n"})
	tt.Advance(time.Second)
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

// Measure a fresh model and first render with process-wide caches warmed.
func BenchmarkCodeEditorGalleryLargeColdMount(b *testing.B) {
	ui.TakeTurn(b)
	mount := func() (*State, *ui.Tester) {
		page := largeEditorPage()
		return page, ui.NewTesterWith(page.View, 1440, 1000, ui.TesterOptions{ReduceMotion: true})
	}
	checkAndClose := func(page *State, tt *ui.Tester) {
		_, ok := tt.AccessByRole(ui.RoleTextField, "report.tsx")
		closeGalleryTester(b, tt)
		page.Close()
		if !ok {
			b.Fatal("large editor did not mount")
		}
	}
	checkAndClose(mount())
	b.ReportAllocs()
	for b.Loop() {
		page, tt := mount()
		b.StopTimer()
		checkAndClose(page, tt)
		b.StartTimer()
	}
}

// Alternate typing and undo at the end of a 10,000-line document.
func BenchmarkCodeEditorGalleryLargeEdit(b *testing.B) {
	tt, d := benchmarkLargeEditor(b)
	focusGalleryEditor(b, tt, "report.tsx")
	tt.Key(ui.Cmd, ui.KeyEnd)
	tt.Advance(time.Second)
	tt.Frame()
	buf := d.Views[0].Buffer
	n := buf.Len()
	if sel := d.Views[0].Selection(); sel.Head != n || sel.Anchor != n {
		b.Fatalf("expected caret at %d, got %+v", n, sel)
	}
	edited := false
	step := func() {
		if edited {
			tt.Key(ui.Cmd, ui.KeyZ)
		} else {
			tt.Type("x")
		}
		edited = !edited
	}
	check := func() {
		want, label := n, "未修改"
		if edited {
			want, label = n+1, "已修改"
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, label); !ok || d.modified() != edited || buf.Len() != want {
			b.Fatalf("expected status %q and length %d, got modified=%t length=%d", label, want, d.modified(), buf.Len())
		}
	}
	for range 2 {
		step()
		check()
	}
	b.ReportAllocs()
	for b.Loop() {
		step()
	}
	check()
}

func TestCodeEditorDocumentMessagesFollowWindowLocale(t *testing.T) {
	page := New()
	defer page.Close()
	page.ComponentsOnly = true
	page.RestoreBrowserLocation("#components/CodeEditor-12")
	tt := newGalleryTester(t, page.View, 1440, 1000)
	d := page.CodeEditors.Forms[10].Document
	d.Editor.Buffer.Set("draft")
	save, ok := d.BeginSave()
	if !ok {
		t.Fatal("save rejected")
	}
	tt.SetLocale("en")
	if d.ModeText("en") != "Reading" || d.ModeText("zh-Hans") != "阅读" {
		t.Fatalf("unexpected default mode text: en=%q zh=%q", d.ModeText("en"), d.ModeText("zh-Hans"))
	}
	s := d.Disk
	s.Writable = false
	if !d.ApplyRead(d.BeginRead(), s) || !d.Locate(codeeditor.FileLocation{Ref: s.Ref, Version: s.Version, ID: "mark", Line: 1, Column: 1}) {
		t.Fatal("read or location rejected")
	}
	s.Version = "v2"
	if !d.ApplyRead(d.BeginRead(), s) {
		t.Fatal("conflict observation rejected")
	}
	for _, locale := range []string{"zh-Hans", "en", "zh-Hans"} {
		tt.SetLocale(locale)
		want := []string{"源码", "当前文件为只读，不可写入", "磁盘文件已变化；本地草稿已保留，请核对", "已定位 mark"}
		if locale == "en" {
			want = []string{"Source", "This file is read-only.", "The file changed on disk. Review the changes before saving your draft.", "Located mark"}
		}
		for _, label := range want {
			if !tt.HasText(label) {
				t.Fatalf("%s: missing %q in %v", locale, label, tt.Texts())
			}
		}
		if d.Feedback != status.Saving || d.Editor.Buffer.String() != "draft" || !d.Dirty() || !d.Editor.Buffer.CanUndo() {
			t.Fatal("draft, undo or save state changed")
		}
	}
	// Even a host receipt identical to the earlier built-in message is verbatim.
	receipt := d.Detail
	if !d.ApplySave(save, codeeditor.FileSaveReply{State: status.SaveFailed, Detail: receipt}) {
		t.Fatal("receipt rejected")
	}
	d.Mode, d.ReadOnlyReason, d.LocationFeedback = "Custom mode", "", "Custom location"
	d.Refresh()
	tt.SetLocale("en")
	if !tt.HasText(receipt) || !tt.HasText("Custom mode") || !tt.HasText("Custom location") || tt.HasText("This file is read-only.") || d.Editable() {
		t.Fatal(tt.Texts())
	}
}

func TestCodeEditorSaveTimerVisibilityAndClose(t *testing.T) {
	var family codeEditorFamily
	defer family.close()
	tt := newGalleryTester(t, func() { renderCodeEditor(10, family.form(10, false)) }, 760, 480)
	d := family.form(10, false)
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("first draft")
	mustClick(t, tt, "保存编辑内容")
	if d.Pending == nil || tt.Timers() == 0 {
		t.Fatal("save did not schedule a receipt")
	}
	token := d.Pending.Token
	d.Outcome.Set("failed")
	tt.SetWindowHidden(true)
	if tt.Timers() != 0 {
		t.Fatalf("hidden window retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Pending == nil || d.Pending.Token != token || d.Document.Feedback != status.Saving {
		t.Fatal("hidden window settled or replaced the original save")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Pending != nil || d.Document.Feedback != status.Confirmed || d.Document.Disk.Text != token.Text {
		t.Fatal("showing the window lost the frozen outcome")
	}
	focusGalleryEditor(t, tt, "main.go")
	tt.Type("second draft")
	mustClick(t, tt, "保存编辑内容")
	if d.Pending == nil {
		t.Fatal("second save did not start")
	}
	late := d.Pending.Token
	family.close()
	if tt.Timers() != 0 {
		t.Fatalf("closed file retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Document.Disk.Text != token.Text || d.Document.ApplySave(late, codeeditor.FileSaveReply{State: status.Confirmed, Version: "late"}) {
		t.Fatal("closed owner accepted a late reply")
	}
}

func TestCodeEditorToolbarUsageBinding(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.CodeEditors.form(7, false)
	tt := newGalleryTester(t, func() {
		renderCodeEditor(7, d)
	}, 750, 500)
	focusGalleryEditor(t, tt, "playground.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("draft")
	tt.Key(ui.Shift, ui.KeyHome)
	view := d.Views[0]
	selection := view.Selection()
	d.Language.Set("python")
	tt.Frame()
	if !tt.Focused("playground.go") || view.Selection() != selection || view.Buffer.Language() != editor.LanguageNamed("python") {
		t.Fatal("changing language lost focus, selection, or buffer language")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if view.Buffer.String() != codeBlockSamples["go"] {
		t.Fatal("changing language lost undo history")
	}
	// Change wrap outside the toolbar, then return to its initial value there.
	d.wrap.Set(true)
	view.SoftWrap = true
	view.Refresh()
	d.revision.Set(d.revision.Peek() + 1)
	tt.Frame()
	if !view.SoftWrap || !d.wrap.Get() {
		t.Fatal("external wrap change did not apply")
	}
	mustClick(t, tt, codeBlockCopy("zh-Hans", "Wrap"))
	tt.Frame()
	if d.wrap.Get() || view.SoftWrap {
		t.Fatal("toolbar did not update the wrap setting")
	}
	mustClick(t, tt, codeBlockCopy("zh-Hans", "Numbers"))
	tt.Frame()
	if view.LineNumbers != editor.LineNumbersOff {
		t.Fatal("toolbar did not toggle line numbers off")
	}
	if detail := s.codeEditorDetail(7); detail.BuildCode != nil || detail.resolveCode() != compiledExample("CodeEditor-09") {
		t.Fatal("CodeEditor-09 expected static compiled example after toolbar toggles")
	}
}

func TestCodeEditorOffPageSaveFollowsWindowVisibility(t *testing.T) {
	var family codeEditorFamily
	defer family.close()
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		family.watchSaveVisibility()
		ui.Show(visible.Get, func() { renderCodeEditor(10, family.form(10, false)) })
	}, 760, 480)
	d := family.form(10, false)
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("background receipt")
	mustClick(t, tt, "保存编辑内容")
	if d.Pending == nil {
		t.Fatal("missing file save")
	}
	token := d.Pending.Token
	visible.Set(false)
	tt.Frame()
	tt.SetWindowHidden(true)
	if tt.Timers() != 0 {
		t.Fatalf("hidden window retained %d off-page timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.Pending == nil || d.Pending.Token != token || d.Document.Feedback != status.Saving {
		t.Fatal("hidden off-page file accepted the receipt")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Pending != nil || d.Document.Disk.Text != token.Text || d.Document.Feedback != status.Confirmed || tt.Timers() != 0 {
		t.Fatal("off-page file did not settle once the window returned")
	}
}

func TestCodeEditorGalleryPrimaryActionsVisibleInFirstSettingsRow(t *testing.T) {
	for _, tc := range []struct {
		code       string
		actionKey  string
		index      int
		afterClick func(t *testing.T, tt *ui.Tester, d *codeEditorDemo)
	}{
		{
			code:      "CodeEditor-06",
			actionKey: "SelectAllMatches",
			index:     5,
			afterClick: func(t *testing.T, tt *ui.Tester, d *codeEditorDemo) {
				tt.Type("token")
				if strings.Count(d.Views[0].Buffer.String(), "token") != 3 {
					t.Fatalf("Select all matches did not edit all 3 occurrences: %q", d.Views[0].Buffer.String())
				}
			},
		},
		{
			code:      "CodeEditor-07",
			actionKey: "FoldGreet",
			index:     6,
			afterClick: func(t *testing.T, _ *ui.Tester, d *codeEditorDemo) {
				if !slices.Contains(d.Views[0].Folded(), 3) {
					t.Fatalf("Fold Greet function did not fold line 4: folded=%v", d.Views[0].Folded())
				}
			},
		},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Frame()

			actionLabel := editorCopy("en", tc.actionKey)
			btn, ok := tt.AccessByRole(ui.RoleButton, actionLabel)
			if !ok {
				t.Fatalf("missing primary action button %q", actionLabel)
			}
			wrap, ok := tt.AccessByRole(ui.RoleCheckBox, codeBlockCopy("en", "Wrap"))
			if !ok {
				t.Fatal("missing Wrap lines checkbox")
			}
			if btn.Bounds.Y < 0 || btn.Bounds.Y+btn.Bounds.H > 900 {
				t.Fatalf("primary action clipped outside 1440x900 first screen: btn=%+v", btn.Bounds)
			}
			btnCenterY := btn.Bounds.Y + btn.Bounds.H/2
			wrapCenterY := wrap.Bounds.Y + wrap.Bounds.H/2
			if btn.Bounds.X+btn.Bounds.W > wrap.Bounds.X || math.Abs(float64(btnCenterY-wrapCenterY)) > 8 {
				t.Fatalf("primary action should sit left of Wrap lines on the first settings row: btn=%+v wrap=%+v", btn.Bounds, wrap.Bounds)
			}

			if err := tt.Click(actionLabel); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tc.afterClick(t, tt, s.CodeEditors.Forms[tc.index])
		})
	}
}

func TestCodeEditorGalleryLanguageLabelsAndStableDocumentTabs(t *testing.T) {
	t.Run("CodeEditor-09-labeled-pickers-keep-draft", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/CodeEditor-09")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()

		for _, label := range []string{editorCopy("en", "HighlightLanguage"), codeBlockCopy("en", "Theme"), codeBlockCopy("en", "ColorMode")} {
			if !tt.HasExactText(label) {
				t.Fatalf("missing visible picker caption %q", label)
			}
			caption, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing picker caption bounds %q", label)
			}
			pickerEl, ok := tt.AccessByRole(ui.RolePopUpButton, label)
			if !ok {
				t.Fatalf("missing picker control %q", label)
			}
			if caption.H <= 0 || caption.Y < 0 || caption.Y+caption.H > pickerEl.Bounds.Y+0.5 || pickerEl.Bounds.Y+pickerEl.Bounds.H > 900 {
				t.Fatalf("picker %q clipped outside first screen: caption=%+v picker=%+v", label, caption, pickerEl.Bounds)
			}
		}

		d := s.CodeEditors.Forms[7]
		focusGalleryEditor(t, tt, "playground.go")
		tt.Key(ui.Ctrl, ui.KeyEnd)
		tt.Type("// keep")
		edited := d.Views[0].Buffer.String()

		langPicker, ok := tt.AccessByRole(ui.RolePopUpButton, editorCopy("en", "HighlightLanguage"))
		if !ok {
			t.Fatal("missing language picker")
		}
		tt.ClickAt(ui.Point{X: langPicker.Bounds.X + langPicker.Bounds.W/2, Y: langPicker.Bounds.Y + langPicker.Bounds.H/2})
		tt.Frame()
		if err := tt.Click("Python"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if d.Views[0].Buffer.Language() != editor.LanguageNamed("python") || d.Views[0].Buffer.String() != edited {
			t.Fatalf("switching language altered buffer text or missed grammar: lang=%v", d.Views[0].Buffer.Language())
		}
	})

	t.Run("CodeEditor-10-fixed-tab-width-and-single-filename", func(t *testing.T) {
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/CodeEditor-10")
		tt := newGalleryTester(t, s.View, 1440, 900)
		tt.SetLocale("en")
		tt.Frame()

		mainBefore, ok := tt.AccessByRole(ui.RoleTab, "main.go")
		if !ok {
			t.Fatal("missing main.go tab")
		}
		configBefore, ok := tt.AccessByRole(ui.RoleTab, "config.json")
		if !ok {
			t.Fatal("missing config.json tab")
		}
		if !tt.HasText("Go") {
			t.Fatal("missing active language readout for main.go")
		}
		langRect, ok := tt.Find("Go")
		if !ok || math.Abs(float64((langRect.Y+langRect.H/2)-(mainBefore.Bounds.Y+mainBefore.Bounds.H/2))) > 8 {
			t.Fatalf("active language should sit on the tab strip row: lang=%+v tab=%+v", langRect, mainBefore.Bounds)
		}
		undoBtn, ok := tt.AccessByRole(ui.RoleButton, "Undo edit")
		if !ok {
			t.Fatal("missing Undo edit toolbar button")
		}
		if gap := undoBtn.Bounds.Y - (mainBefore.Bounds.Y + mainBefore.Bounds.H); gap > 24 {
			t.Fatalf("unexpected inner header gap between tab strip and editor toolbar: gap=%.1f (tab=%+v undo=%+v)", gap, mainBefore.Bounds, undoBtn.Bounds)
		}

		focusGalleryEditor(t, tt, "main.go")
		tt.Key(ui.Ctrl, ui.KeyEnd)
		tt.Type("!")
		tt.Frame()

		mainDirty, ok := tt.AccessByRole(ui.RoleTab, "main.go")
		if !ok || !strings.Contains(mainDirty.Description, "Modified") {
			t.Fatalf("main.go tab missing Modified state: %+v", mainDirty)
		}
		configAfter, ok := tt.AccessByRole(ui.RoleTab, "config.json")
		if !ok {
			t.Fatal("missing config.json tab after edit")
		}
		if math.Abs(float64(configAfter.Bounds.X-configBefore.Bounds.X)) > 0.5 ||
			math.Abs(float64(configAfter.Bounds.W-configBefore.Bounds.W)) > 0.5 ||
			math.Abs(float64(mainDirty.Bounds.W-mainBefore.Bounds.W)) > 0.5 {
			t.Fatalf("dirty dot shifted tab geometry: main %.1f->%.1f, config X %.1f->%.1f W %.1f->%.1f",
				mainBefore.Bounds.W, mainDirty.Bounds.W,
				configBefore.Bounds.X, configAfter.Bounds.X,
				configBefore.Bounds.W, configAfter.Bounds.W)
		}

		if err := tt.Click("config.json"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("JSON") {
			t.Fatal("switching to config.json did not update trailing language readout to JSON")
		}
		mainInactive, ok := tt.AccessByRole(ui.RoleTab, "main.go")
		if !ok || !strings.Contains(mainInactive.Description, "Modified") {
			t.Fatalf("inactive main.go lost Modified state: %+v", mainInactive)
		}
	})
}

func TestCodeEditorGallerySaveReceiptNearEditorOnFirstScreen(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/CodeEditor-12")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	outcomeLabel := editorCopy("en", "Outcome")
	caption, found := tt.Find(outcomeLabel)
	if !found || caption.H <= 0 {
		t.Fatalf("missing visible outcome picker caption %q", outcomeLabel)
	}
	pickerEl, ok := tt.AccessByRole(ui.RolePopUpButton, outcomeLabel)
	if !ok || caption.Y+caption.H > pickerEl.Bounds.Y+0.5 {
		t.Fatal("missing visible label above outcome picker")
	}

	d := s.CodeEditors.Forms[10]
	d.Outcome.Set("failed")
	focusGalleryEditor(t, tt, "main.go")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("// edited")
	tt.Frame()
	if err := tt.Click("Save edited text"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()

	editorEl, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
	if !ok {
		t.Fatal("missing main.go editor")
	}
	failStatus, ok := tt.Find("Save failed · changes retained")
	if !ok {
		t.Fatal("missing failure receipt status")
	}
	failDetail, ok := tt.Find(editorCopy("en", "FailureSimulation"))
	if !ok {
		t.Fatal("missing failure receipt explanation")
	}
	pickerEl, ok = tt.AccessByRole(ui.RolePopUpButton, outcomeLabel)
	if !ok {
		t.Fatal("missing outcome picker after save")
	}
	if failStatus.Y < editorEl.Bounds.Y+editorEl.Bounds.H || failDetail.Y+failDetail.H > pickerEl.Bounds.Y {
		t.Fatalf("save receipt should sit directly below editor and above settings picker: editorBottom=%.1f status=%+v detail=%+v pickerY=%.1f",
			editorEl.Bounds.Y+editorEl.Bounds.H, failStatus, failDetail, pickerEl.Bounds.Y)
	}
	if failDetail.Y+failDetail.H > 900 || pickerEl.Bounds.Y+pickerEl.Bounds.H > 900 {
		t.Fatalf("receipt or settings clipped outside 1440x900 first screen: detail=%+v picker=%+v", failDetail, pickerEl.Bounds)
	}

	d.Outcome.Set("success")
	tt.Frame()
	if err := tt.Click("Save edited text"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if d.Document.Feedback != status.Confirmed || d.Document.Dirty() || !strings.HasSuffix(d.Views[0].Buffer.String(), "// edited") {
		t.Fatal("retry save did not confirm draft while keeping edits")
	}
	confirmedDetail, ok := tt.Find(editorCopy("en", "SavedSimulation"))
	if !ok || confirmedDetail.Y+confirmedDetail.H > pickerEl.Bounds.Y {
		t.Fatalf("confirmed receipt not near editor: ok=%t bounds=%+v pickerY=%.1f", ok, confirmedDetail, pickerEl.Bounds.Y)
	}
}

func TestCodeEditor04GutterDemoExplanationVisible(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/CodeEditor-04")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(locale)
			tt.Frame()

			view := s.CodeEditors.Forms[3].Views[0]
			if view.LineNumbers != editor.LineNumbersRelative || view.Whitespace != editor.WhitespaceAll || len(view.WrapGuides) != 2 {
				t.Fatalf("%s: unexpected gutter config: numbers=%v ws=%v guides=%v", locale, view.LineNumbers, view.Whitespace, view.WrapGuides)
			}
			hint := editorCopy(locale, "GutterHint")
			if hint == "" || hint == "codeEditorGutterHint" {
				t.Fatalf("%s: missing codeEditorGutterHint locale entry", locale)
			}
			rect, ok := tt.Find(hint)
			if !ok || rect.H <= 0 || rect.Y+rect.H > 900 {
				t.Fatalf("%s: gutter explanation not visible on first screen: ok=%t rect=%+v", locale, ok, rect)
			}
		})
	}
}

func TestCodeEditor12SaveStatusHeadingAndNearbyAction(t *testing.T) {
	for _, tc := range []struct {
		locale, forbiddenReading string
	}{
		{"en", "Reading"},
		{"zh-Hans", "阅读"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/CodeEditor-12")
			tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
			tt.SetLocale(tc.locale)
			tt.Frame()

			if tt.HasExactText(tc.forbiddenReading) {
				t.Fatalf("%s: unexpected %q label in save receipt area", tc.locale, tc.forbiddenReading)
			}
			heading := editorCopy(tc.locale, "SaveStatus")
			saveDraft := editorCopy(tc.locale, "SaveDraft")
			if heading == "" || heading == "codeEditorSaveStatus" || saveDraft == "" || saveDraft == "codeEditorSaveDraft" {
				t.Fatalf("%s: missing SaveStatus/SaveDraft locale entries", tc.locale)
			}
			headRect, ok := tt.Find(heading)
			if !ok || headRect.H <= 0 || headRect.Y+headRect.H > 900 {
				t.Fatalf("%s: missing visible save status heading %q: ok=%t rect=%+v", tc.locale, heading, ok, headRect)
			}
			saveBtn := validationTarget(t, tt, ui.RoleButton, saveDraft)
			if !saveBtn.Disabled {
				t.Fatalf("%s: save draft button should start disabled while unmodified", tc.locale)
			}
			// Edit text, save via the nearby button, and verify Confirmed transition.
			focusGalleryEditor(t, tt, "main.go")
			tt.Key(ui.Ctrl, ui.KeyEnd)
			tt.Type(" // v2")
			tt.Frame()
			saveBtn = validationTarget(t, tt, ui.RoleButton, saveDraft)
			if saveBtn.Disabled {
				t.Fatalf("%s: save draft button stayed disabled after editing", tc.locale)
			}
			tt.ClickAt(saveBtn.Bounds.Center())
			tt.Frame()
			if !validationTarget(t, tt, ui.RoleButton, saveDraft).Disabled {
				t.Fatalf("%s: save draft button stayed enabled while saving", tc.locale)
			}
			tt.Advance(time.Second)
			tt.Frame()
			if s.CodeEditors.Forms[10].Document.Feedback != status.Confirmed {
				t.Fatalf("%s: expected Confirmed after save, got %v", tc.locale, s.CodeEditors.Forms[10].Document.Feedback)
			}
		})
	}
}

func renderCodeEditor(index int, d *codeEditorDemo) {
	renderCodeEditorWithStyle(index, d, codeblock.CodeStyleAuto)
}

func TestCodeToolbarObserverFollowsScope(t *testing.T) {
	show := ui.NewSignal(true)
	var action ui.Element
	var releases, updates int
	tt := newGalleryTester(t, func() {
		action = button.Button("Toggle", button.Options{})
		mount.ObserveInput(action, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp {
				releases++
			}
		})
		ui.Show(show, func() {
			observeCodeToolbar(action, func() { updates++ })
		})
	}, 320, 120)
	for i, want := range []int{1, 1, 2, 2} {
		show.Set(i%2 == 0)
		tt.Frame()
		tt.ClickAt(action.Bounds().Center())
		tt.Frame()
		if releases != i+1 || updates != want {
			t.Fatalf("click %d: releases=%d, updates=%d, want %d and %d", i+1, releases, updates, i+1, want)
		}
	}
}
