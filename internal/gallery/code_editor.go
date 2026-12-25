package gallery

import (
	"fmt"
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
var codeEditorCodes = [13]string{"CodeEditor-01", "CodeEditor-02", "CodeEditor-03", "CodeEditor-04", "CodeEditor-05", "CodeEditor-06", "CodeEditor-07", "CodeEditor-09", "CodeEditor-10", "CodeEditor-11", "CodeEditor-12", "CodeEditor-13", "CodeEditor-08"}

func codeEditorIndex(id string) int { return stringIndex(codeEditorIDs, id) }

type codeEditorFamily struct{ Forms, Previews, Modules [13]*codeEditorDemo }

type codeEditorDemo struct {
	Handles                                       [2]ui.Element
	Views                                         [2]*editor.State
	Document                                      *codeeditor.FileDocument
	Selected, Language, Style, ColorMode, Outcome *ui.Signal[string]
	wrap, readOnly                                *ui.Signal[bool]
	itemMiss                                      *ui.Signal[*uint64]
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
		d.itemMiss = ui.NewSignal[*uint64](nil)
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
	if index == 5 {
		o.Height = 200
	}
	if index == 6 {
		o.Height = 260
	}
	if index == 7 {
		o.Title, o.Label = prop.Str("playground.go"), prop.Str("playground.go")
	}
	if index == 10 {
		doc := d.Document
		o.Title, o.Label, o.Height = prop.Str("main.go"), prop.Str("main.go"), 256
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
					local.Title, local.Label, local.HideHeader = prop.Str(title), prop.Str(title), true
					local.Modified = func() bool { return d.viewModified(i) }
					items[i] = tabs.Item{ID: id, Label: title, Content: func() { codeeditor.CodeEditor(d.Views[i], local).Ref(&d.Handles[i]) }}
				}
				tabs.Tabs(d.Selected, func() []tabs.Item {
					current := make([]tabs.Item, len(items))
					copy(current, items)
					for i := range current {
						if d.viewModified(i) {
							current[i].Attention = i18n.Text("codeEditorModified", nil)
						}
					}
					return current
				}, tabs.Options{
					Label:       prop.Str(editorCopy(c.Locale(), "Documents")),
					Overflow:    tabs.TabOverflowCompress,
					MaxTabWidth: 132,
					Trailing: func() {
						ui.Text(func() string {
							active := 0
							if d.Selected.Get() == "config" {
								active = 1
							}
							if b := d.Views[active].Buffer; b != nil {
								if l := b.Language(); l != nil {
									return l.Name
								}
							}
							return codeBlockCopy(c.Locale(), "Plain")
						}).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Padding(0, 4))
					},
				})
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

func renderCodeEditorSaveReceipt(d *codeEditorDemo) {
	c := ui.Current()
	doc := d.Document
	caption := theme.TextRoleStyle(theme.TextCaption)
	ui.Column().Key("save-receipt").Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(68), style.Gap(theme.SpaceMicro)).Children(func() {
		ui.Row().Key("save-receipt-header").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text(func() string { return editorCopy(c.Locale(), "SaveStatus") }).Style(caption, style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
			button.Button(func() string { return editorCopy(c.Locale(), "SaveDraft") }, button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Compact},
			}).Disabled(func() bool {
				return !doc.Editable() || !doc.Dirty() || doc.Feedback == status.Saving || doc.Feedback == status.SaveUnknown || doc.Conflict != nil
			}).OnClick(func() {
				d.beginSave(c.Now())
				d.scheduleSave()
			})
		})
		modeLabel := func() string {
			locale := c.Locale()
			text := doc.ModeText(locale)
			if text == "" || text == i18n.TextFor(locale, "fileDocumentReading", nil) {
				return ""
			}
			return text
		}
		ui.Text(modeLabel).Style(caption, style.TextColor(style.Palette.TextMuted)).Hidden(func() bool { return modeLabel() == "" })
		for _, text := range []func(string) string{doc.ReadOnlyText, doc.LocationText} {
			label := func() string { return text(c.Locale()) }
			ui.Text(label).Style(caption, style.TextColor(style.Palette.TextMuted)).Hidden(func() bool { return label() == "" })
		}
		status.SaveFeedback(func() status.SaveState { doc.Revision(); return doc.Feedback }, func() string { return doc.DetailText(c.Locale()) })
	})
}

func (s *State) renderSelectItemsButton(d *codeEditorDemo, message func() string) {
	c := ui.Current()
	state := d.Views[0]
	if w := s.window; w != nil {
		// A detail can stay mounted off-page or remount on a language change.
		ui.Watch(w.route.Get, func(route, _ *galleryRoute) {
			ui.OnCleanup(func() {
				if w.route.Peek() != route {
					d.itemMiss.Set(nil)
				}
			})
		})
	} else {
		ui.OnCleanup(func() { d.itemMiss.Set(nil) })
	}
	label := func() string { return editorCopy(c.Locale(), "SelectAllMatches") }
	button.Button(label, button.Options{}).OnClick(func() {
		d.Handles[0].Focus()
		const target = "item"
		start := strings.Index(state.Buffer.String(), target)
		if start < 0 {
			d.itemMiss.Set(new(state.Buffer.Version()))
			c.Announce(message())
			return
		}
		d.itemMiss.Set(nil)
		state.Select(start, start+len(target))
		state.Run(editor.SelectAllMatches)
	})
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
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(760), style.Gap(theme.SpaceTight)).Children(func() {
				renderCodeEditorWithStyle(index, d, s.mountedCodeStyle(d.Style, index != 7))
				if index == 3 && !s.Browser.ModuleStageOnly {
					ui.Text(func() string { return editorCopy(ui.Current().Locale(), "GutterHint") }).
						Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
				}
				if index == 10 && !s.Browser.ModuleStageOnly {
					renderCodeEditorSaveReceipt(d)
				}
			})
		},
	}
	if index != 8 && index != 9 {
		stage.Settings = func() {
			c := ui.Current()
			if index != 10 {
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					noMatchText := func() string { return editorCopy(c.Locale(), "NoItemMatches") }
					if index == 5 {
						s.renderSelectItemsButton(d, noMatchText)
					}
					if index == 6 {
						button.Button(editorCopy(c.Locale(), "FoldGreet"), button.Options{}).OnClick(func() { d.Handles[0].Focus(); state.Fold(3) })
					}
					checkbox.Checkbox(d.wrap, checkbox.Options{Label: func() string { return codeBlockCopy(c.Locale(), "Wrap") }}).OnChange(func() {
						state.SoftWrap = d.wrap.Peek()
						state.Refresh()
						d.revision.Set(d.revision.Peek() + 1)
					})
					checkbox.Checkbox(d.readOnly, checkbox.Options{Label: func() string { return editorCopy(c.Locale(), "ReadOnly") }})
					if index == 5 {
						ui.Text(noMatchText).Role(ui.RoleStatus).Hidden(func() bool {
							version := d.itemMiss.Get()
							return version == nil || *version != state.Version()
						}).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
					}
				})
			}
			if index == 7 {
				languages := []picker.SelectOption{{ID: "go", Label: "Go"}, {ID: "typescript", Label: "TypeScript"}, {ID: "python", Label: "Python"}, {ID: "json", Label: "JSON"}, {ID: "yaml", Label: "YAML"}, {ID: "shell", Label: "Shell"}}
				modes := func() []picker.SelectOption {
					locale := c.Locale()
					return []picker.SelectOption{
						{ID: "auto", Label: codeBlockCopy(locale, "ModeAuto")},
						{ID: "light", Label: codeBlockCopy(locale, "ModeLight")},
						{ID: "dark", Label: codeBlockCopy(locale, "ModeDark")},
					}
				}
				langLabel := func() string { return editorCopy(c.Locale(), "HighlightLanguage") }
				themeLabel := func() string { return codeBlockCopy(c.Locale(), "Theme") }
				modeLabel := func() string { return codeBlockCopy(c.Locale(), "ColorMode") }
				ui.Row().Key("theme-settings").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					codeLabeledField("language", langLabel, 220, func() {
						picker.Select(d.Language, languages, picker.SelectOptions{Label: langLabel}).Style(style.Width(style.Fill))
					})
					codeLabeledField("style", themeLabel, 220, func() {
						picker.Select(d.Style, codeBlockStyles, picker.SelectOptions{Label: themeLabel}).Style(style.Width(style.Fill))
					})
					codeLabeledField("color-mode", modeLabel, 220, func() {
						picker.Select(d.ColorMode, modes, picker.SelectOptions{Label: modeLabel}).Style(style.Width(style.Fill))
					})
				})
			}
			if index == 10 {
				outcomeLabel := func() string { return editorCopy(c.Locale(), "Outcome") }
				outcomes := func() []picker.SelectOption {
					locale := c.Locale()
					return []picker.SelectOption{
						{ID: "success", Label: editorCopy(locale, "Success")},
						{ID: "failed", Label: editorCopy(locale, "Failed")},
						{ID: "unknown", Label: editorCopy(locale, "Unknown")},
					}
				}
				ui.Row().Key("save-outcome-controls").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.End)).Children(func() {
					codeLabeledField("outcome", outcomeLabel, 220, func() {
						picker.Select(d.Outcome, outcomes, picker.SelectOptions{Label: outcomeLabel}).Style(style.Width(style.Fill))
					})
					mount.KeyedAny(func() any {
						token, ok := d.Document.PendingSave()
						if !ok {
							return codeeditor.FileSave{}
						}
						return token
					}, func(raw any) {
						token, _ := raw.(codeeditor.FileSave)
						if token.Request == 0 {
							return
						}
						button.Button(editorCopy(c.Locale(), "Reconcile"), button.Options{}).OnClick(func() {
							if d.Document.ApplySave(token, codeeditor.FileSaveReply{State: status.Confirmed, Version: fmt.Sprintf("version-%d", d.SaveSerial+2), Detail: editorCopy(c.Locale(), "ReconciledSimulation")}) {
								d.SaveSerial++
							}
						})
					})
				})
			}
			if index == 11 {
				button.Button(codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() { d.Handles[0].Focus(); state.GoTo(editor.Pos{Line: 9999}); state.Refresh() })
			}
			if index == 12 {
				button.Button(editorCopy(c.Locale(), "Completion"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() { d.Handles[0].Focus(); state.Run(editor.ShowCompletions) })
			}
		}
	}
	return documentDetail{
		Stages: []documentStage{stage},
		Code:   compiledExample(codeEditorCodes[index]),
	}
}
func codeEditorCatalogEntry(index int) CatalogEntry {
	id := codeEditorIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 327 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "代码编辑器", Category: "阅读与媒体", Topic: "code-editor", Guide: "code-editor", sourceFile: "code_editor.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.codeEditorDetail(index) }}
}
