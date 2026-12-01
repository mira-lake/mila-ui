package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var codeEditorIDs = []string{"code-editor-basic", "code-editor-readonly", "code-editor-wrap", "code-editor-gutter", "code-editor-find", "code-editor-cursors", "code-editor-folding", "code-editor-themes", "code-editor-documents", "code-editor-shared", "code-editor-save", "code-editor-large", "code-editor-services"}

func codeEditorIndex(id string) int { return slices.Index(codeEditorIDs, id) }

type codeEditorFamily struct{ Forms, Previews, Modules [13]*codeEditorDemo }
type codeEditorDemo struct {
	code                                exampleCodeCache[codeEditorCodeKey]
	Handles                             [2]ui.Handle
	Views                               [2]*editor.State
	Document                            *codeeditor.FileDocument
	Selected, lastSelected              string
	Language, Style, ColorMode, Outcome string
	Pending                             *codeEditorPending
	Due                                 time.Time
	SaveSerial                          int
	dirtyVersion                        uint64
	dirtyDisk                           string
	dirty                               bool
	dirtyVersions                       [2]uint64
	dirtyFlags                          [2]bool
}
type codeEditorPending struct {
	Document *codeeditor.FileDocument
	Token    codeeditor.FileSave
	Outcome  string
}

func (f *codeEditorFamily) form(index int, preview bool) *codeEditorDemo {
	forms := &f.Forms
	if preview {
		forms = &f.Previews
	}
	if forms[index] == nil {
		forms[index] = newCodeEditorDemo(index)
	}
	return forms[index]
}

func (f *codeEditorFamily) module(index int) *codeEditorDemo {
	if f.Modules[index] == nil {
		f.Modules[index] = newCodeEditorDemo(index)
	}
	return f.Modules[index]
}
func newCodeEditorDemo(index int) *codeEditorDemo {
	d := &codeEditorDemo{Selected: "main", lastSelected: "main", Language: "go", Style: "mila", ColorMode: "auto", Outcome: "success"}
	source := codeBlockSamples["go"]
	if index == 2 {
		d.Language = "typescript"
		source = "// Try the wrapping action in the toolbar.\nexport const report = { title: \"中文与 English\", url: \"https://example.test/reports/a-long-original-path?format=json&include=metadata&locale=zh-CN\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n"
	}
	if index == 4 {
		source = "package sample\n\nfunc greet() string {\n\treturn \"hello\"\n}\n\nfunc farewell() string {\n\treturn \"hello again\"\n}\n"
	}
	if index == 5 {
		source = "const first = \"item\";\nconst second = \"item\";\nconst third = \"item\";\n"
		d.Language = "typescript"
	}
	if index == 11 {
		d.Language = "typescript"
		var b strings.Builder
		b.Grow(440000)
		for i := 1; i <= 10000; i++ {
			fmt.Fprintf(&b, "export const item%05d = \"value%05d\";\n", i, i)
		}
		source = b.String()
	}
	d.Views[0] = newNativeCodeEditor(source, d.Language)
	if index == 1 {
		d.Views[0].ReadOnly = true
	}
	if index == 2 {
		d.Views[0].SoftWrap = true
	}
	if index == 3 {
		d.Views[0].Whitespace = editor.WhitespaceAll
		d.Views[0].WrapGuides = []int{40, 80}
		d.Views[0].LineNumbers = editor.LineNumbersRelative
	}
	if index == 8 {
		d.Views[1] = newNativeCodeEditor("{\n  \"title\": \"独立文档\",\n  \"enabled\": true\n}\n", "json")
	}
	if index == 9 {
		d.Views[1] = newNativeCodeEditor("", d.Language)
		d.Views[1].Buffer = d.Views[0].Buffer
	}
	if index == 10 {
		ref := filetree.FileRef{Server: "synthetic-host", Session: "demo-session", Window: "demo-window", Root: "/demo", Source: "memory", Path: "/demo/main.go"}
		d.Document = codeeditor.NewFileDocument(ref)
		d.Document.ApplyRead(d.Document.BeginRead(), codeeditor.FileSnapshot{Ref: ref, Version: "version-1", Text: strings.ReplaceAll(source, "\n", "\r\n"), Language: "go", Encoding: "UTF-8", Kind: "code", State: codeeditor.FileComplete, Writable: true})
		d.Views[0] = &d.Document.Editor
		d.Views[0].Label = "main.go"
	}
	if index == 12 {
		state := d.Views[0]
		state.OnCompletion = func(req editor.CompletionRequest) {
			state.ShowCompletions(req.Offset-len(req.Prefix), []editor.Completion{{Label: "Println"}, {Label: "Printf"}, {Label: "Print"}})
		}
	}
	return d
}
func newNativeCodeEditor(source, language string) *editor.State {
	buffer := editor.NewBuffer(source)
	buffer.SetLanguage(editor.LanguageNamed(language))
	return &editor.State{Buffer: buffer, KeepScrollbars: true, NoScrollPastEnd: true}
}
func (f *codeEditorFamily) close() {
	for _, group := range [][13]*codeEditorDemo{f.Forms, f.Previews, f.Modules} {
		for _, d := range group {
			if d != nil {
				d.close()
			}
		}
	}
}

func (f *codeEditorFamily) advanceSaves(c *ui.Context) {
	// Only CodeEditor-12 owns a file document in each presentation.
	for _, d := range [3]*codeEditorDemo{f.Forms[10], f.Previews[10], f.Modules[10]} {
		if d != nil {
			d.advance(c)
		}
	}
}

func (d *codeEditorDemo) close() {
	if d.Document != nil {
		d.Document.Close()
	}
	d.Pending, d.Due = nil, time.Time{}
}
func editorCopy(locale, key string) string { return galleryText(locale, "codeEditor"+key) }
func (d *codeEditorDemo) modified() bool {
	buffer := d.Views[0].Buffer
	version, disk := buffer.Version(), ""
	if d.Document != nil {
		disk = d.Document.Disk.Version
	}
	if version != d.dirtyVersion || disk != d.dirtyDisk {
		d.dirtyVersion, d.dirtyDisk = version, disk
		if d.Document != nil {
			d.dirty = d.Document.Dirty()
		} else {
			d.dirty = buffer.Modified()
		}
	}
	return d.dirty
}
func (d *codeEditorDemo) viewModified(i int) bool {
	view := d.Views[i]
	if view == nil || view.Buffer == nil {
		return false
	}
	version := view.Buffer.Version()
	if version != d.dirtyVersions[i] {
		d.dirtyVersions[i] = version
		d.dirtyFlags[i] = view.Buffer.Modified()
	}
	return d.dirtyFlags[i]
}
func (d *codeEditorDemo) beginSave(now time.Time) {
	if token, ok := d.Document.BeginSave(); ok {
		d.Pending = &codeEditorPending{d.Document, token, d.Outcome}
		d.Due = now.Add(700 * time.Millisecond)
	}
}
func (d *codeEditorDemo) advance(c *ui.Context) {
	if d.Pending == nil {
		return
	}
	if c.Now().Before(d.Due) {
		c.After(d.Due.Sub(c.Now()))
		return
	}
	pending := d.Pending
	d.Pending, d.Due = nil, time.Time{}
	d.SaveSerial++
	reply := codeeditor.FileSaveReply{State: status.Confirmed, Version: fmt.Sprintf("version-%d", d.SaveSerial+1), Detail: editorCopy(c.Locale(), "SavedSimulation")}
	switch pending.Outcome {
	case "failed":
		reply = codeeditor.FileSaveReply{State: status.SaveFailed, Detail: editorCopy(c.Locale(), "FailureSimulation")}
	case "unknown":
		reply = codeeditor.FileSaveReply{State: status.SaveUnknown, Detail: editorCopy(c.Locale(), "UnknownSimulation")}
	}
	pending.Document.ApplySave(pending.Token, reply)
}
func (d *codeEditorDemo) options(c *ui.Context, index int) codeeditor.Options {
	mode := codeblock.CodeColorMode(d.ColorMode)
	if d.ColorMode == "auto" {
		mode = codeblock.CodeColorAuto
	}
	o := codeeditor.Options{Title: codeBlockFilename(d.Language), Label: codeBlockFilename(d.Language), Style: codeblock.CodeStyle(d.Style), ColorMode: mode, Height: 320, Controls: true, Copy: true}
	if index == 7 {
		o.Title, o.Label = "playground.go", "playground.go"
	}
	if index == 10 {
		d.Views[0].ReadOnly = !d.Document.Editable()
		now := c.Now()
		modified := d.modified()
		o.Title, o.Label = "main.go", "main.go"
		o.Modified = &modified
		o.SaveDisabled = d.Document.Feedback == status.Saving || d.Document.Feedback == status.SaveUnknown || d.Document.Conflict != nil
		o.Save = func() { d.beginSave(now) }
	}
	if index == 11 {
		// This scratch buffer's saved baseline stays fixed throughout its lifetime.
		modified := d.modified()
		o.Modified = &modified
	}
	return o
}
func renderCodeEditor(c *ui.Context, index int, d *codeEditorDemo) {
	renderCodeEditorWithStyle(c, index, d, codeblock.CodeStyleAuto)
}

func renderCodeEditorWithStyle(c *ui.Context, index int, d *codeEditorDemo, globalStyle codeblock.CodeStyle) {
	if index == 7 {
		d.Views[0].Buffer.SetLanguage(editor.LanguageNamed(d.Language))
	}
	o := d.options(c, index)
	if index != 7 && globalStyle != codeblock.CodeStyleAuto {
		o.Style = globalStyle
	}
	switch index {
	case 8:
		items := []tabs.TabItem{}
		for i, id := range []string{"main", "config"} {
			title := []string{"main.go", "config.json"}[i]
			state := d.Views[i]
			modified := d.viewModified(i)
			attention := ""
			if modified {
				attention = i18n.Text(c, "codeEditorModified", nil)
			}
			items = append(items, tabs.TabItem{ID: id, Label: title, Attention: attention, Content: func(c *ui.Context) {
				local := o
				local.Title, local.Label = title, title
				local.Modified = &modified
				codeeditor.CodeEditor(c, state, local).Bind(&d.Handles[i])
			}})
		}
		tabs.Tabs(c, &d.Selected, items, tabs.Options{Label: editorCopy(c.Locale(), "Documents")})
		if d.Selected != d.lastSelected {
			d.lastSelected = d.Selected
			if !c.WindowHidden() {
				active := 0
				if d.Selected == "config" {
					active = 1
				}
				d.Handles[active].Focus(c)
			}
		}
	case 9:
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			for i, state := range d.Views {
				local := o
				local.Title, local.Label = fmt.Sprintf("shared-%d.go", i+1), fmt.Sprintf("shared-%d.go", i+1)
				local.Height = 200
				codeeditor.CodeEditor(c.Key(i), state, local).Bind(&d.Handles[i])
			}
		})
	default:
		codeeditor.CodeEditor(c, d.Views[0], o).Bind(&d.Handles[0])
	}
}

type codeEditorCodeKey struct {
	Index                      int
	Language, Style, ColorMode string
	Preferences                [2]codeEditorPreferences
}
type codeEditorPreferences struct {
	ReadOnly, Wrap bool
	Numbers        editor.LineNumbers
}

func codeEditorUsage(index int, d *codeEditorDemo) string {
	key := codeEditorCodeKey{Index: index, Language: d.Language, Style: d.Style, ColorMode: d.ColorMode}
	for i, view := range d.Views {
		if view != nil {
			key.Preferences[i] = codeEditorPreferences{view.ReadOnly, view.SoftWrap, view.LineNumbers}
		}
	}
	return d.code.get(key, func() string { return buildCodeEditorUsage(index, d) })
}
func buildCodeEditorUsage(index int, d *codeEditorDemo) string {
	view := d.Views[0]
	extra := ""
	if index == 8 {
		return fmt.Sprintf(`// Keep two states/buffers outside View. Tabs retains hidden native editing state.
mainView := editor.State{Buffer: editor.NewBuffer(mainSource), SoftWrap: %t, LineNumbers: editor.LineNumbers(%d)}
configView := editor.State{Buffer: editor.NewBuffer(configSource), SoftWrap: %t, LineNumbers: editor.LineNumbers(%d)}
mainView.Buffer.SetLanguage(editor.LanguageNamed("go"))
configView.Buffer.SetLanguage(editor.LanguageNamed("json"))
// In View:
items := []tabs.TabItem{
    {ID: "main", Label: "main.go", Content: func(c *ui.Context) {
        codeeditor.CodeEditor(c, &mainView, codeeditor.Options{Title: "main.go", Controls: true, Copy: true})
    }},
    {ID: "config", Label: "config.json", Content: func(c *ui.Context) {
        codeeditor.CodeEditor(c, &configView, codeeditor.Options{Title: "config.json", Controls: true, Copy: true})
    }},
}
tabs.Tabs(c, &selectedID, items, tabs.Options{Label: "Documents"})`, d.Views[0].SoftWrap, d.Views[0].LineNumbers, d.Views[1].SoftWrap, d.Views[1].LineNumbers)
	}
	if index == 9 {
		native := func(i int) string {
			v := d.Views[i]
			numbers := "LineNumbersOn"
			if v.LineNumbers == editor.LineNumbersOff {
				numbers = "LineNumbersOff"
			}
			return fmt.Sprintf("editor.State{Buffer: buffer, ReadOnly: %t, SoftWrap: %t, LineNumbers: editor.%s}", v.ReadOnly, v.SoftWrap, numbers)
		}
		return fmt.Sprintf(`// Outside View: shared text/undo, independent carets, folding and scrolling.
buffer := editor.NewBuffer(source)
buffer.SetLanguage(editor.LanguageNamed("go"))
left, right := %s, %s
// In View, with independent stable keys:
codeeditor.CodeEditor(c.Key("left"), &left, codeeditor.Options{Title: "shared-1.go", Controls: true, Copy: true, Height: 200})
codeeditor.CodeEditor(c.Key("right"), &right, codeeditor.Options{Title: "shared-2.go", Controls: true, Copy: true, Height: 200})`, native(0), native(1))
	}

	if index == 10 {
		return `// doc is a retained codeeditor.FileDocument with an authoritative host-read snapshot.
doc.Editor.ReadOnly = !doc.Editable()
modified := doc.Dirty() // Cache by Buffer.Version + Disk.Version for repeated builds.
codeeditor.CodeEditor(c, &doc.Editor, codeeditor.Options{
    Title: "main.go", Controls: true, Modified: &modified,
    SaveDisabled: doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil,
    Save: func() {
        frozen, ok := doc.BeginSave()
        if !ok { return }
        hostSave(frozen, func(reply codeeditor.FileSaveReply) {
            // Dispatch back to the ORIGINAL window; never look up the selected file.
            originalWindow.Update(func() { doc.ApplySave(frozen, reply) })
        })
    },
})
// Confirmation requires a new authoritative version; newer typing and undo remain.
// Unknown results keep PendingSave for explicit host reconciliation.`
	}
	if index == 3 {
		extra = "    Whitespace: editor.WhitespaceAll, WrapGuides: []int{40, 80},\n"
	}

	numbers := "LineNumbersOn"
	if view.LineNumbers == editor.LineNumbersOff {
		numbers = "LineNumbersOff"
	}
	if view.LineNumbers == editor.LineNumbersRelative {
		numbers = "LineNumbersRelative"
	}
	usage := fmt.Sprintf(`// Outside View: retain the native state and buffer per document/view/window.
buffer := editor.NewBuffer(source)
buffer.SetLanguage(editor.LanguageNamed(%s))
view := editor.State{
    Buffer: buffer, ReadOnly: %t, SoftWrap: %t, LineNumbers: editor.%s,
    KeepScrollbars: true, NoScrollPastEnd: true,
%s}
// In View; do not call Buffer.Set/Reset from the render path.
codeeditor.CodeEditor(c.Key("original-document"), &view, codeeditor.Options{
    Title: %s, Style: %s, ColorMode: %s,
    Controls: true, Copy: true, Height: 320,
})`, strconv.Quote(d.Language), view.ReadOnly, view.SoftWrap, numbers, extra, strconv.Quote(func() string {
		if index == 7 {
			return "playground.go"
		}
		return codeBlockFilename(d.Language)
	}()), codeStyleConstant(codeblock.CodeStyle(d.Style)), codeColorConstant(codeblock.CodeColorMode(d.ColorMode)))
	if index == 5 {
		usage += "\n\n// In an explicit selection action:\nview.Select(15, 19)\nview.Run(editor.SelectAllMatches)"
	}
	if index == 6 {
		usage += "\n\n// In an explicit fold action (zero-based logical line):\nview.Fold(3)"
	}
	if index == 11 {
		usage += "\n\n// In an explicit location action:\nview.GoTo(editor.Pos{Line: 9999})"
	}
	if index == 12 {
		usage += "\n\n// Outside View: host-owned candidates, delivered to the original state.\nview.OnCompletion = func(request editor.CompletionRequest) {\n    view.ShowCompletions(request.Offset-len(request.Prefix), items)\n}"
	}
	return usage
}
func (s *State) codeEditorSections(index int) []documentSection {
	var d *codeEditorDemo
	if s.Browser.ModuleStageOnly {
		d = s.CodeEditors.module(index)
	} else {
		d = s.CodeEditors.form(index, false)
	}
	sections := []documentSection{{ID: "usage", Title: editorCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		state := d.Views[0]
		o := documentExampleOptions{ID: "usage", Label: editorCopy(c.Locale(), "Usage"), Code: codeEditorUsage(index, d), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(760).Children(func() { renderCodeEditorWithStyle(c, index, d, s.codeStyle) })
		}, Settings: func() {
			if index != 8 && index != 9 && index != 10 {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &state.SoftWrap, checkbox.Options{Label: codeBlockCopy(c.Locale(), "Wrap")})
					checkbox.Checkbox(c, &state.ReadOnly, checkbox.Options{Label: editorCopy(c.Locale(), "ReadOnly")})
				})
			}
			if index == 5 {
				button.Button(c, editorCopy(c.Locale(), "SelectAllMatches"), button.Options{}).AlignSelf(ui.Start).OnClick(func() {
					d.Handles[0].Focus(c)
					state.Select(15, 19)
					state.Run(editor.SelectAllMatches)
				})
			}
			if index == 6 {
				button.Button(c, editorCopy(c.Locale(), "FoldGreet"), button.Options{}).AlignSelf(ui.Start).OnClick(func() { d.Handles[0].Focus(c); state.Fold(3) })
			}
			if index == 7 {
				languages := []picker.SelectOption{{ID: "go", Label: "Go"}, {ID: "typescript", Label: "TypeScript"}, {ID: "python", Label: "Python"}, {ID: "json", Label: "JSON"}, {ID: "yaml", Label: "YAML"}, {ID: "shell", Label: "Shell"}}
				picker.Select(c, &d.Language, languages, picker.SelectOptions{Label: codeBlockCopy(c.Locale(), "Language")}).Width(220).AlignSelf(ui.Start)
				picker.Select(c, &d.Style, codeBlockStyles, picker.SelectOptions{Label: codeBlockCopy(c.Locale(), "Theme")}).Width(220).AlignSelf(ui.Start)
				modes := []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(c.Locale(), "ModeAuto")}, {ID: "light", Label: codeBlockCopy(c.Locale(), "ModeLight")}, {ID: "dark", Label: codeBlockCopy(c.Locale(), "ModeDark")}}
				picker.Select(c, &d.ColorMode, modes, picker.SelectOptions{Label: codeBlockCopy(c.Locale(), "ColorMode")}).Width(220).AlignSelf(ui.Start)
			}
			if index == 10 {
				outcomes := []picker.SelectOption{{ID: "success", Label: editorCopy(c.Locale(), "Success")}, {ID: "failed", Label: editorCopy(c.Locale(), "Failed")}, {ID: "unknown", Label: editorCopy(c.Locale(), "Unknown")}}
				picker.Select(c, &d.Outcome, outcomes, picker.SelectOptions{Label: editorCopy(c.Locale(), "Outcome")}).Width(220).AlignSelf(ui.Start)
				if token, ok := d.Document.PendingSave(); ok {
					button.Button(c, editorCopy(c.Locale(), "Reconcile"), button.Options{}).AlignSelf(ui.Start).OnClick(func() {
						d.SaveSerial++
						d.Document.ApplySave(token, codeeditor.FileSaveReply{State: status.Confirmed, Version: fmt.Sprintf("version-%d", d.SaveSerial+1), Detail: editorCopy(c.Locale(), "ReconciledSimulation")})
					})
				}
			}
			if index == 11 {
				button.Button(c, codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).AlignSelf(ui.Start).OnClick(func() { d.Handles[0].Focus(c); state.GoTo(editor.Pos{Line: 9999}) })
			}
			if index == 12 {
				button.Button(c, editorCopy(c.Locale(), "Completion"), button.Options{}).AlignSelf(ui.Start).OnClick(func() { d.Handles[0].Focus(c); state.Run(editor.ShowCompletions) })
			}
		}}
		if index == 10 {
			o.Feedback = func() {
				doc := d.Document
				ui.Text(c, doc.ModeText(c)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				if reason := doc.ReadOnlyText(c); reason != "" {
					ui.Text(c, reason).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				}
				if location := doc.LocationText(c); location != "" {
					ui.Text(c, location).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				}
				status.SaveFeedback(c, doc.Feedback, doc.DetailText(c))
			}
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: editorCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, editorCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
	if index == 12 && !s.Browser.ModuleStageOnly {
		sections = append(sections, s.localProgramSection(codeCompletionsProgram))
	}
	return sections
}
func codeEditorCatalogEntry(index int) CatalogEntry {
	id := codeEditorIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 327 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "代码编辑器", Category: "阅读与媒体", Topic: "code-editor", sourceFile: "code_editor.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.codeEditorSections(index) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.codeEditorSections(index) }}
}
