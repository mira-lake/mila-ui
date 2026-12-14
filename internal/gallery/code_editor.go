package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var codeEditorIDs = []string{"code-editor-basic", "code-editor-readonly", "code-editor-wrap", "code-editor-gutter", "code-editor-find", "code-editor-cursors", "code-editor-folding", "code-editor-themes", "code-editor-documents", "code-editor-shared", "code-editor-save", "code-editor-large", "code-editor-services"}

func codeEditorIndex(id string) int { return slices.Index(codeEditorIDs, id) }

type codeEditorFamily struct{ Forms, Previews, Modules [13]*codeEditorDemo }

type codeEditorDemo struct {
	code                                          exampleCodeCache
	Handles                                       [2]ui.Element
	Views                                         [2]*editor.State
	Document                                      *codeeditor.FileDocument
	Selected, Language, Style, ColorMode, Outcome *ui.Signal[string]
	wrap, readOnly                                *ui.Signal[bool]
	revision                                      *ui.Signal[uint64]
	cancelSave                                    func()
	Pending                                       *codeEditorPending
	Due                                           time.Time
	SaveSerial                                    int
	dirtyVersions                                 [2]uint64
	dirtyFlags                                    [2]bool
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
	d := &codeEditorDemo{Selected: ui.NewSignal("main"), Style: ui.NewSignal("mila"), ColorMode: ui.NewSignal("auto"), Outcome: ui.NewSignal("success"), revision: ui.NewSignal(uint64(0))}
	language := "go"
	source := codeBlockSamples["go"]
	if index == 2 {
		language = "typescript"
		source = "// Try the wrapping action in the toolbar.\nexport const report = { title: \"中文与 English\", url: \"https://example.test/reports/a-long-original-path?format=json&include=metadata&locale=zh-CN\", columns: [\"name\", \"duration\", \"status\", \"details\"] };\n"
	}
	if index == 4 {
		source = "package sample\n\nfunc greet() string {\n\treturn \"hello\"\n}\n\nfunc farewell() string {\n\treturn \"hello again\"\n}\n"
	}
	if index == 5 {
		source = "const first = \"item\";\nconst second = \"item\";\nconst third = \"item\";\n"
		language = "typescript"
	}
	if index == 11 {
		language = "typescript"
		var b strings.Builder
		b.Grow(440000)
		for i := 1; i <= 10000; i++ {
			fmt.Fprintf(&b, "export const item%05d = \"value%05d\";\n", i, i)
		}
		source = b.String()
	}
	d.Views[0] = newNativeCodeEditor(source, language)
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
		d.Views[1] = newNativeCodeEditor("", language)
		d.Views[1].Buffer = d.Views[0].Buffer
	}
	if index == 10 {
		ref := filetree.FileRef{Server: "synthetic-host", Session: "demo-session", Window: "demo-window", Root: "/demo", Source: "memory", Path: "/demo/main.go"}
		d.Document = codeeditor.NewFileDocument(ref)
		d.Views[0] = &d.Document.Editor
		d.Views[0].Label = "main.go"
	}
	if index == 12 {
		state := d.Views[0]
		state.OnCompletion = func(req editor.CompletionRequest) {
			state.ShowCompletions(req.Offset-len(req.Prefix), []editor.Completion{{Label: "Println"}, {Label: "Printf"}, {Label: "Print"}})
		}
	}
	d.Language = ui.NewSignal(language)
	d.wrap = ui.NewSignal(d.Views[0].SoftWrap)
	d.readOnly = ui.NewSignal(d.Views[0].ReadOnly)
	return d
}
func newNativeCodeEditor(source, language string) *editor.State {
	buffer := editor.NewBuffer(source)
	buffer.SetLanguage(editor.LanguageNamed(language))
	return &editor.State{Buffer: buffer, KeepScrollbars: true, NoScrollPastEnd: true}
}
func (f *codeEditorFamily) eachDemo(visit func(*codeEditorDemo)) {
	for _, group := range [][13]*codeEditorDemo{f.Forms, f.Previews, f.Modules} {
		for _, d := range group {
			if d != nil {
				visit(d)
			}
		}
	}
}

func (f *codeEditorFamily) close() {
	f.eachDemo((*codeEditorDemo).close)
}

// Mount once with the window. A save can outlive its page, including when
// the window is hidden and restored while a different page is mounted.
func (f *codeEditorFamily) watchSaveVisibility() {
	ui.Watch(ui.Current().WindowHidden().Get, func(hidden, _ bool) {
		if hidden {
			return
		}
		f.eachDemo((*codeEditorDemo).scheduleSave)
		ui.OnCleanup(func() { f.eachDemo((*codeEditorDemo).stopSaveTimer) })
	})
}

func (d *codeEditorDemo) loadFile() {
	doc := d.Document
	if doc.Disk.Version != "" {
		return
	}
	doc.ApplyRead(doc.BeginRead(), codeeditor.FileSnapshot{Ref: doc.Ref, Version: "version-1", Text: strings.ReplaceAll(codeBlockSamples["go"], "\n", "\r\n"), Language: "go", Encoding: "UTF-8", Kind: "code", State: codeeditor.FileComplete, Writable: true})
}
func (d *codeEditorDemo) stopSaveTimer() {
	if d.cancelSave != nil {
		d.cancelSave()
		d.cancelSave = nil
	}
}
func (d *codeEditorDemo) close() {
	d.stopSaveTimer()
	for _, input := range d.Handles {
		if input.Valid() {
			input.IgnoreInput(true)
		}
	}
	if d.Document != nil {
		d.Document.Close()
	}
	d.Pending, d.Due = nil, time.Time{}
}
func editorCopy(locale, key string) string { return galleryText(locale, "codeEditor"+key) }
func (d *codeEditorDemo) modified() bool   { return d.viewModified(0) }
func (d *codeEditorDemo) viewModified(i int) bool {
	view := d.Views[i]
	if view == nil || view.Buffer == nil {
		return false
	}
	version := view.Version()
	if version != d.dirtyVersions[i] {
		d.dirtyVersions[i] = version
		d.dirtyFlags[i] = view.Buffer.Modified()
	}
	return d.dirtyFlags[i]
}
func (d *codeEditorDemo) beginSave(now time.Time) {
	if token, ok := d.Document.BeginSave(); ok {
		d.stopSaveTimer()
		d.Pending = &codeEditorPending{d.Document, token, d.Outcome.Peek()}
		d.Due = now.Add(700 * time.Millisecond)
	}
}

// The receipt belongs to the document even after leaving the page that saved it.
func (d *codeEditorDemo) scheduleSave() {
	pending := d.Pending
	if pending == nil || d.cancelSave != nil {
		return
	}
	c := ui.Current()
	if c.WindowHidden().Peek() {
		return
	}
	d.cancelSave = c.After(max(0, d.Due.Sub(c.Now())), func() {
		if d.Pending != pending {
			return
		}
		d.cancelSave = nil
		if c.WindowHidden().Peek() {
			return
		}
		d.Pending, d.Due = nil, time.Time{}
		if d.Document != pending.Document {
			return
		}
		reply := codeeditor.FileSaveReply{State: status.Confirmed, Version: fmt.Sprintf("version-%d", d.SaveSerial+2), Detail: editorCopy(c.Locale(), "SavedSimulation")}
		switch pending.Outcome {
		case "failed":
			reply = codeeditor.FileSaveReply{State: status.SaveFailed, Detail: editorCopy(c.Locale(), "FailureSimulation")}
		case "unknown":
			reply = codeeditor.FileSaveReply{State: status.SaveUnknown, Detail: editorCopy(c.Locale(), "UnknownSimulation")}
		}
		if pending.Document.ApplySave(pending.Token, reply) {
			d.SaveSerial++
		}
	})
}
func (d *codeEditorDemo) options(index int, styleVal codeblock.CodeStyle, colorMode codeblock.CodeColorMode) codeeditor.Options {
	name := codeBlockFilename(d.Language.Peek())
	o := codeeditor.Options{
		Title: prop.Str(name), Label: prop.Str(name), Height: 320, Controls: true, Copy: true,
		Style: styleVal, ColorMode: colorMode,
		Revision: d.revision.Get,
	}
	if index == 7 {
		o.Title, o.Label = prop.Str("playground.go"), prop.Str("playground.go")
	}
	if index == 10 {
		doc := d.Document
		o.Title, o.Label = prop.Str("main.go"), prop.Str("main.go")
		o.Revision = doc.Revision
		o.ReadOnly = func() bool { return !doc.Editable() }
		o.Modified = doc.Dirty
		o.SaveDisabled = func() bool {
			doc.Revision()
			return doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil
		}
		o.OnSave = func() { d.beginSave(ui.Current().Now()); d.scheduleSave() }
	} else if index != 8 && index != 9 {
		o.ReadOnly = d.readOnly.Get
		if index == 11 {
			o.Modified = d.modified
		}
	}
	return o
}
func renderCodeEditor(index int, d *codeEditorDemo) {
	renderCodeEditorWithStyle(index, d, codeblock.CodeStyleAuto)
}

func renderCodeEditorWithStyle(index int, d *codeEditorDemo, globalStyle codeblock.CodeStyle) {
	c := ui.Current()
	ui.OnCleanup(func() { clear(d.Handles[:]) })
	if index == 10 {
		ui.Watch(c.WindowHidden().Get, func(hidden, _ bool) {
			if hidden {
				d.stopSaveTimer()
				return
			}
			d.loadFile()
			d.scheduleSave()
		})
	}
	if index == 7 {
		ui.Watch(d.Language.Get, func(lang, _ string) {
			st := d.Views[0]
			language := editor.LanguageNamed(lang)
			if st.Buffer.Language() != language {
				st.Buffer.SetLanguage(language)
				st.Refresh()
				d.revision.Set(d.revision.Peek() + 1)
			}
		})
	}
	type editorThemeKey struct {
		style codeblock.CodeStyle
		mode  codeblock.CodeColorMode
	}
	readTheme := func() editorThemeKey {
		st := codeblock.CodeStyle(d.Style.Get())
		if index != 7 && globalStyle != codeblock.CodeStyleAuto {
			st = globalStyle
		}
		cm := codeblock.CodeColorAuto
		if raw := d.ColorMode.Get(); raw != "auto" {
			cm = codeblock.CodeColorMode(raw)
		}
		return editorThemeKey{style: st, mode: cm}
	}
	if index == 10 {
		ui.DynamicOn(readTheme, func(k editorThemeKey) {
			codeeditor.CodeEditor(d.Views[0], d.options(index, k.style, k.mode)).Ref(&d.Handles[0])
		})
		return
	}
	frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	last := d.preferences()
	observeCodeToolbar(frame, func() {
		if next := d.preferences(); next != last || d.wrap.Peek() != next[0].Wrap {
			last = next
			d.wrap.Set(next[0].Wrap)
			d.revision.Update(func(v uint64) uint64 { return v + 1 })
		}
	})
	frame.Children(func() {
		ui.DynamicOn(readTheme, func(k editorThemeKey) {
			o := d.options(index, k.style, k.mode)
			switch index {
			case 8:
				items := make([]tabs.Item, 2)
				for i, id := range []string{"main", "config"} {
					title := []string{"main.go", "config.json"}[i]
					local := o
					local.Title, local.Label = prop.Str(title), prop.Str(title)
					local.Modified = func() bool { return d.viewModified(i) }
					items[i] = tabs.Item{ID: id, Label: title, Content: func() { codeeditor.CodeEditor(d.Views[i], local).Ref(&d.Handles[i]) }}
				}
				tabs.Tabs(d.Selected, func() []tabs.Item {
					current := slices.Clone(items)
					for i := range current {
						if d.viewModified(i) {
							current[i].Attention = i18n.Text("codeEditorModified", nil)
						}
					}
					return current
				}, tabs.Options{Label: prop.Str(editorCopy(c.Locale(), "Documents"))})
				ui.Watch(d.Selected.Get, func(id, prev string) {
					if prev == "" || c.WindowHidden().Peek() {
						return
					}
					active := 0
					if id == "config" {
						active = 1
					}
					d.Handles[active].AutoFocus(ui.FocusOptions{PreventScroll: true})
				})
			case 9:
				frame.Style(style.Gap(16))
				for i, state := range d.Views {
					local := o
					name := fmt.Sprintf("shared-%d.go", i+1)
					local.Title, local.Label = prop.Str(name), prop.Str(name)
					local.Height = 200
					codeeditor.CodeEditor(state, local).Ref(&d.Handles[i])
				}
			default:
				codeeditor.CodeEditor(d.Views[0], o).Ref(&d.Handles[0])
			}
		})
	})
}

// Native toolbar toggles change presentation fields without editing the buffer.
// Read them once after activation, when the owning control has handled the input.
func observeCodeToolbar(frame ui.Element, update func()) {
	c := ui.Current()
	pending := false
	frame.ObserveInput(func(e ui.InputEvent) {
		if pending || e.Canceled {
			return
		}
		if !(e.Kind == ui.InputPointerUp && e.Button == 0 || e.Kind == ui.InputKeyUp && e.Key == ui.KeySpace || e.Kind == ui.InputKeyDown && e.Key == ui.KeyEnter) {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			if frame.Valid() {
				update()
			}
		})
	})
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

func (d *codeEditorDemo) preferences() (prefs [2]codeEditorPreferences) {
	for i, view := range d.Views {
		if view != nil {
			prefs[i] = codeEditorPreferences{view.ReadOnly, view.SoftWrap, view.LineNumbers}
		}
	}
	return prefs
}

func codeEditorUsage(index int, d *codeEditorDemo) string {
	d.revision.Get()
	key := codeEditorCodeKey{Index: index, Language: d.Language.Get(), Style: d.Style.Get(), ColorMode: d.ColorMode.Get(), Preferences: d.preferences()}
	if index != 8 && index != 9 && index != 10 {
		key.Preferences[0].ReadOnly = d.readOnly.Get()
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildCodeEditorUsage(key))
}
func buildCodeEditorUsage(key codeEditorCodeKey) string {
	index := key.Index
	view := key.Preferences[0]
	extra := ""
	if index == 8 {
		return fmt.Sprintf(`// Keep two states/buffers outside View. Tabs retains hidden native editing state.
mainView := editor.State{Buffer: editor.NewBuffer(mainSource), SoftWrap: %t, LineNumbers: editor.LineNumbers(%d)}
configView := editor.State{Buffer: editor.NewBuffer(configSource), SoftWrap: %t, LineNumbers: editor.LineNumbers(%d)}
mainView.Buffer.SetLanguage(editor.LanguageNamed("go"))
configView.Buffer.SetLanguage(editor.LanguageNamed("json"))
selectedID := ui.NewSignal("main")
// In View:
items := []tabs.Item{
    {ID: "main", Label: "main.go", Content: func() {
        codeeditor.CodeEditor(&mainView, codeeditor.Options{Title: prop.Str("main.go"), Controls: true, Copy: true})
    }},
    {ID: "config", Label: "config.json", Content: func() {
        codeeditor.CodeEditor(&configView, codeeditor.Options{Title: prop.Str("config.json"), Controls: true, Copy: true})
    }},
}
tabs.Tabs(selectedID, items, tabs.Options{Label: prop.Str("Documents")})`, key.Preferences[0].Wrap, key.Preferences[0].Numbers, key.Preferences[1].Wrap, key.Preferences[1].Numbers)
	}
	if index == 9 {
		native := func(i int) string {
			v := key.Preferences[i]
			numbers := "LineNumbersOn"
			if v.Numbers == editor.LineNumbersOff {
				numbers = "LineNumbersOff"
			}
			return fmt.Sprintf("editor.State{Buffer: buffer, ReadOnly: %t, SoftWrap: %t, LineNumbers: editor.%s}", v.ReadOnly, v.Wrap, numbers)
		}
		return fmt.Sprintf(`// Outside View: shared text/undo, independent carets, folding and scrolling.
buffer := editor.NewBuffer(source)
buffer.SetLanguage(editor.LanguageNamed("go"))
left, right := %s, %s
// In View, with independent stable keys:
codeeditor.CodeEditor(&left, codeeditor.Options{Title: prop.Str("shared-1.go"), Controls: true, Copy: true, Height: 200})
codeeditor.CodeEditor(&right, codeeditor.Options{Title: prop.Str("shared-2.go"), Controls: true, Copy: true, Height: 200})`, native(0), native(1))
	}

	if index == 10 {
		return `// doc is a retained codeeditor.FileDocument with an authoritative host-read snapshot.
window := ui.Current()
codeeditor.CodeEditor(&doc.Editor, codeeditor.Options{
    Title: prop.Str("main.go"), Controls: true,
    Revision: doc.Revision, Modified: doc.Dirty,
    ReadOnly: func() bool { return !doc.Editable() },
    SaveDisabled: func() bool {
        doc.Revision()
        return doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil
    },
    OnSave: func() {
        frozen, ok := doc.BeginSave()
        if !ok { return }
        hostSave(frozen, func(reply codeeditor.FileSaveReply) {
            // Dispatch back to the ORIGINAL window; never look up the selected file.
            window.Post(func() { doc.ApplySave(frozen, reply) })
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
	if view.Numbers == editor.LineNumbersOff {
		numbers = "LineNumbersOff"
	}
	if view.Numbers == editor.LineNumbersRelative {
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
codeeditor.CodeEditor(&view, codeeditor.Options{
    Title: prop.Str(%s), Style: %s, ColorMode: %s,
    Controls: true, Copy: true, Height: 320,
})`, strconv.Quote(key.Language), view.ReadOnly, view.Wrap, numbers, extra, strconv.Quote(func() string {
		if index == 7 {
			return "playground.go"
		}
		return codeBlockFilename(key.Language)
	}()), codeStyleConstant(codeblock.CodeStyle(key.Style)), codeColorConstant(codeblock.CodeColorMode(key.ColorMode)))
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
func (s *State) codeEditorDetail(index int) documentDetail {
	var d *codeEditorDemo
	if s.Browser.ModuleStageOnly {
		d = s.CodeEditors.module(index)
	} else {
		d = s.CodeEditors.form(index, false)
	}
	state := d.Views[0]
	stage := documentStage{
		ID:    "usage",
		Title: editorCopy(s.locale, "Usage"),
		Preview: func(_ float32) {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(760)).Children(func() { renderCodeEditorWithStyle(index, d, s.mountedCodeStyle(d.Style, index != 7)) })
		},
		Settings: func() {
			c := ui.Current()
			if index != 8 && index != 9 && index != 10 {
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.wrap, checkbox.Options{Label: func() string { return codeBlockCopy(c.Locale(), "Wrap") }}).OnChange(func() {
						state.SoftWrap = d.wrap.Peek()
						state.Refresh()
						d.revision.Set(d.revision.Peek() + 1)
					})
					checkbox.Checkbox(d.readOnly, checkbox.Options{Label: func() string { return editorCopy(c.Locale(), "ReadOnly") }})
				})
			}
			if index == 5 {
				button.Button(editorCopy(c.Locale(), "SelectAllMatches"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() {
					d.Handles[0].Focus()
					state.Select(15, 19)
					state.Run(editor.SelectAllMatches)
				})
			}
			if index == 6 {
				button.Button(editorCopy(c.Locale(), "FoldGreet"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() { d.Handles[0].Focus(); state.Fold(3) })
			}
			if index == 7 {
				languages := []picker.SelectOption{{ID: "go", Label: "Go"}, {ID: "typescript", Label: "TypeScript"}, {ID: "python", Label: "Python"}, {ID: "json", Label: "JSON"}, {ID: "yaml", Label: "YAML"}, {ID: "shell", Label: "Shell"}}
				picker.Select(d.Language, languages, picker.SelectOptions{Label: prop.Str(codeBlockCopy(c.Locale(), "Language"))}).Style(style.Width(220), style.AlignSelf(style.Start))
				picker.Select(d.Style, codeBlockStyles, picker.SelectOptions{Label: prop.Str(codeBlockCopy(c.Locale(), "Theme"))}).Style(style.Width(220), style.AlignSelf(style.Start))
				modes := []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(c.Locale(), "ModeAuto")}, {ID: "light", Label: codeBlockCopy(c.Locale(), "ModeLight")}, {ID: "dark", Label: codeBlockCopy(c.Locale(), "ModeDark")}}
				picker.Select(d.ColorMode, modes, picker.SelectOptions{Label: prop.Str(codeBlockCopy(c.Locale(), "ColorMode"))}).Style(style.Width(220), style.AlignSelf(style.Start))
			}
			if index == 10 {
				outcomes := []picker.SelectOption{{ID: "success", Label: editorCopy(c.Locale(), "Success")}, {ID: "failed", Label: editorCopy(c.Locale(), "Failed")}, {ID: "unknown", Label: editorCopy(c.Locale(), "Unknown")}}
				picker.Select(d.Outcome, outcomes, picker.SelectOptions{Label: prop.Str(editorCopy(c.Locale(), "Outcome"))}).Style(style.Width(220), style.AlignSelf(style.Start))
				mount.Keyed(func() codeeditor.FileSave {
					token, ok := d.Document.PendingSave()
					if !ok {
						return codeeditor.FileSave{}
					}
					return token
				}, func(token codeeditor.FileSave) {
					if token.Request == 0 {
						return
					}
					button.Button(editorCopy(c.Locale(), "Reconcile"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() {
						if d.Document.ApplySave(token, codeeditor.FileSaveReply{State: status.Confirmed, Version: fmt.Sprintf("version-%d", d.SaveSerial+2), Detail: editorCopy(c.Locale(), "ReconciledSimulation")}) {
							d.SaveSerial++
						}
					})
				})
			}
			if index == 11 {
				button.Button(codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() { d.Handles[0].Focus(); state.GoTo(editor.Pos{Line: 9999}); state.Refresh() })
			}
			if index == 12 {
				button.Button(editorCopy(c.Locale(), "Completion"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() { d.Handles[0].Focus(); state.Run(editor.ShowCompletions) })
			}
		},
	}
	if index == 10 {
		stage.Feedback = func() {
			c := ui.Current()
			doc := d.Document
			caption := theme.TextRoleStyle(theme.TextCaption)
			for _, text := range []func(string) string{doc.ModeText, doc.ReadOnlyText, doc.LocationText} {
				label := func() string { return text(c.Locale()) }
				ui.Text(label).Style(caption, style.TextColor(style.Palette.TextMuted)).Hidden(func() bool { return label() == "" })
			}
			status.SaveFeedback(func() status.SaveState { doc.Revision(); return doc.Feedback }, func() string { return doc.DetailText(c.Locale()) })
		}
	}
	detail := documentDetail{Stages: []documentStage{stage}}
	if !s.Browser.ModuleStageOnly {
		detail.BuildCode = func() string { return codeEditorUsage(index, d) }
	}
	return detail
}
func codeEditorCatalogEntry(index int) CatalogEntry {
	id := codeEditorIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 327 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "代码编辑器", Category: "阅读与媒体", Topic: "code-editor", Guide: "code-editor", sourceFile: "code_editor.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.codeEditorDetail(index), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.codeEditorDetail(index) }}
}
