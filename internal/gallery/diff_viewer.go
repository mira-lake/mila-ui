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
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var diffViewerIDs = []string{"diff-viewer-split", "diff-viewer-unified", "diff-viewer-inline", "diff-viewer-context", "diff-viewer-wrap", "diff-viewer-editable", "diff-viewer-actions", "diff-viewer-selection", "diff-viewer-annotations", "diff-viewer-host", "diff-viewer-shared", "diff-viewer-themes", "diff-viewer-patch", "diff-viewer-files", "diff-viewer-equal", "diff-viewer-large"}

func diffViewerIndex(id string) int { return slices.Index(diffViewerIDs, id) }

type diffViewerFamily struct{ Forms, Previews, Modules [16]*diffViewerDemo }

func (f *diffViewerFamily) form(i int, preview bool) *diffViewerDemo {
	a := &f.Forms
	if preview {
		a = &f.Previews
	}
	if a[i] == nil {
		a[i] = newDiffViewerDemo(i)
	}
	return a[i]
}
func (f *diffViewerFamily) module(i int) *diffViewerDemo {
	if f.Modules[i] == nil {
		f.Modules[i] = newDiffViewerDemo(i)
	}
	return f.Modules[i]
}

type diffViewerDemo struct {
	Views                                         [2]*editor.DiffState
	Editor                                        *editor.State
	Style, ColorMode, Inline, PatchMode, Feedback *ui.Signal[string]
	Notes                                         map[string]*ui.Signal[string]
	openingNote, restoreNote                      *ui.Signal[string]
	Selection                                     *ui.Signal[string]
	Pending                                       *ui.Signal[*diffReviewRequest]
	revision                                      *ui.Signal[uint64]
	code                                          exampleCodeCache
}
type diffReviewRequest struct {
	Hunk                   editor.DiffHunk
	Old, New               *editor.Buffer
	OldVersion, NewVersion uint64
	Due                    time.Time
}

const diffPatch = "diff --git a/config.go b/config.go\n--- a/config.go\n+++ b/config.go\n@@ -41,3 +41,4 @@ func config()\n func config() {\n-    timeout := 10\n+    timeout := 30\n+    retry := true\n }\n"

func diffSample() (string, string) {
	old := "package config\n\ntype Options struct {\n\tName string\n\tTimeout int\n}\n\nfunc Default() Options {\n\treturn Options{\n\t\tName: \"preview\",\n\t\tTimeout: 10,\n\t}\n}\n\nfunc Enabled() bool {\n\treturn false\n}\n"
	return old, strings.ReplaceAll(strings.ReplaceAll(old, "Timeout: 10", "Timeout: 30"), "return false", "return true")
}
func diffBuffers(old, new string) *editor.DiffState {
	d := &editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(new), KeepScrollbars: true}
	d.Old.SetLanguage(editor.LanguageNamed("go"))
	d.New.SetLanguage(editor.LanguageNamed("go"))
	return d
}
func newDiffViewerDemo(i int) *diffViewerDemo {
	old, new := diffSample()
	d := &diffViewerDemo{Style: ui.NewSignal("mila"), ColorMode: ui.NewSignal("auto"), Inline: ui.NewSignal("word"), PatchMode: ui.NewSignal("text"), Feedback: ui.NewSignal(""), Notes: map[string]*ui.Signal[string]{}, Selection: ui.NewSignal(""), Pending: ui.NewSignal[*diffReviewRequest](nil), revision: ui.NewSignal(uint64(0))}
	if i == 3 || i == 15 {
		n := 100
		if i == 15 {
			n = 10000
		}
		var b strings.Builder
		for j := 1; j <= n; j++ {
			fmt.Fprintf(&b, "var item%05d = %d\n", j, j)
		}
		old = b.String()
		new = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(old, "item00008 = 8", "item00008 = 80"), "item00050 = 50", "item00050 = 500"), fmt.Sprintf("item%05d = %d", n-3, n-3), fmt.Sprintf("item%05d = -1", n-3))
	}
	if i == 4 {
		old = "package config\n\nvar endpoint = \"https://example.test/api/report?include=title,description,owner,metadata,history&locale=zh-Hans&format=json\"\n\nvar label = \"中文与 English 文本共同换行，左右保持同行高度\"\n"
		new = strings.ReplaceAll(old, "include=title,description,owner,metadata,history", "include=title,description,owner,metadata,history,permissions,attachments")
		new = strings.ReplaceAll(new, "format=json", "format=markdown")
	}
	d.Views[0] = diffBuffers(old, new)
	v := d.Views[0]
	switch i {
	case 1:
		v.Layout = editor.DiffUnified
		v.Indicators = editor.DiffClassic
	case 2:
		v.Inline = editor.DiffInlineChar
		d.Inline = ui.NewSignal("char")
	case 3:
		v.ContextLines = 2
		v.ExpansionLines = 10
	case 4:
		v.Wrap = true
	case 5:
		v.Editable = true
	case 6:
		v.Editable = true
		v.HunkActions = true
	case 7:
		v.LineSelection = true
		v.OnLineSelection = func(r editor.DiffLineRange) {
			label := ""
			if _, ok := v.SelectedLines(); ok {
				label = fmt.Sprintf("%s · %d–%d", []string{"Old", "New"}[r.Side], r.Start+1, r.End+1)
			}
			d.Selection.Set(label)
		}
	case 8:
		v.LineSelection = true
		v.RenderGutterButton = func(btn ui.Element, line editor.DiffLineRange) {
			editor.DefaultGutterButton(btn.KeepFocus(), line)
		}
		v.OnGutterButton = func(r editor.DiffLineRange) {
			if note := d.addNote(r); note != nil {
				d.openingNote = note
				d.restoreNote = nil
				d.revision.Set(d.revision.Peek() + 1)
			}
		}
		v.RenderAnnotation = d.renderNote
		d.addNote(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
	case 9:
		v.Editable = true
		v.HunkActions = true
		v.RenderHunkActions = func(bar ui.Element, a *editor.DiffHunkActions) {
			c := ui.Current()
			request := diffReviewRequest{Hunk: a.Hunk, Old: v.Old, New: v.New, OldVersion: v.Old.Version(), NewVersion: v.New.Version()}
			bar.Children(func() {
				button.Button(diffCopy(c.Locale(), "Review"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Disabled(func() bool { return d.Pending.Get() != nil }).Style(style.Height(20), style.Padding(0, 6), paintutil.MicroSize(theme.TokensOf())).KeepFocus().OnClick(func() {
					if !bar.Valid() || d.Pending.Peek() != nil || !request.current(v) {
						return
					}
					r := request
					r.Due = c.Now().Add(700 * time.Millisecond)
					d.Feedback.Set("")
					d.Pending.Set(&r)
				})
			})
		}
	case 10:
		d.Editor = &editor.State{Buffer: v.New, KeepScrollbars: true, NoScrollPastEnd: true}
		v.Editable = true
	case 12:
		patches, err := editor.ParsePatch(diffPatch)
		if err != nil {
			panic(err)
		}
		v.SetPatch(patches[0])
	case 13:
		d.Views[0] = diffBuffers("", "package added\n\nconst Ready = true\n")
		d.Views[1] = diffBuffers("package deleted\n\nconst Legacy = true\n", "")
	case 14:
		v.New = editor.NewBuffer(old)
		v.New.SetLanguage(editor.LanguageNamed("go"))
		d.Views[1] = diffBuffers("", "")
	}
	return d
}
func diffCopy(locale, key string) string { return galleryText(locale, "diffViewer"+key) }
func (d *diffViewerDemo) addNote(r editor.DiffLineRange) *ui.Signal[string] {
	id := fmt.Sprintf("%d:%d", r.Side, r.End)
	if d.Notes[id] != nil {
		return nil
	}
	note := ui.NewSignal("")
	d.Notes[id] = note
	d.Views[0].Annotations = append(d.Views[0].Annotations, editor.DiffAnnotation{Side: r.Side, Line: r.End, Height: 96, Key: id})
	return note
}

func (d *diffViewerDemo) renderNote(a editor.DiffAnnotation) {
	c := ui.Current()
	note := d.Notes[a.Key.(string)]
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8), style.Gap(4), style.Background(style.Palette.Surface)).Children(func() {
		ui.Text(diffCopy(c.Locale(), "Note")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
		field := textarea.TextArea(note, textarea.Options{Label: func() string { return diffCopy(c.Locale(), "Draft") }, MinLines: 2, MaxLines: 2}).Style(style.Width(style.Fill))
		// A route can retire the field before cleanup runs. Remember the
		// draft while it owns focus and forget it on an explicit move.
		field.OnFocus(func(focused bool) {
			if focused {
				d.restoreNote = note
			} else if d.restoreNote == note {
				d.restoreNote = nil
			}
		})
		if d.restoreNote == note {
			d.restoreNote = nil
			if d.openingNote == nil && !ui.Untrack(c.Root().FocusWithin) {
				field.AutoFocus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if note != d.openingNote {
			return
		}
		d.openingNote = nil
		field.AutoFocus(ui.FocusOptions{PreventScroll: true})
		// The native layout commits the annotation height before this callback.
		c.Post(func() {
			if !field.Valid() {
				return
			}
			view := d.Views[0]
			bottom := view.LineTop(a.Side, a.Line+1)
			if y := bottom - view.ViewportHeight(); y > view.ScrollY() {
				view.SetScrollY(y)
			}
		})
	})
}
func (r *diffReviewRequest) current(v *editor.DiffState) bool {
	return r.Old == v.Old && r.New == v.New && r.OldVersion == r.Old.Version() && r.NewVersion == r.New.Version()
}

func (d *diffViewerDemo) watchReview(frame ui.Element) {
	c := ui.Current()
	visible := frame.InView(ui.InViewOptions{})
	ui.Watch(func() *diffReviewRequest {
		if c.WindowHidden().Get() || !visible.Get() {
			return nil
		}
		return d.Pending.Get()
	}, func(r, _ *diffReviewRequest) {
		if r == nil {
			return
		}
		ui.OnCleanup(c.After(max(0, r.Due.Sub(c.Now())), func() {
			if r != d.Pending.Peek() {
				return
			}
			key := "Reviewed"
			if !r.current(d.Views[0]) {
				key = "Stale"
			}
			d.Pending.Set(nil)
			d.Feedback.Set(diffCopy(c.Locale(), key))
		}))
	})
}
func diffInline(id string) editor.DiffInline {
	switch id {
	case "char":
		return editor.DiffInlineChar
	case "none":
		return editor.DiffInlineNone
	default:
		return editor.DiffInlineWordAlt
	}
}
func renderDiffViewer(i int, d *diffViewerDemo) {
	renderDiffViewerWithStyle(i, d, codeblock.CodeStyleAuto)
}

func renderDiffViewerWithStyle(i int, d *diffViewerDemo, globalStyle codeblock.CodeStyle) {
	c := ui.Current()
	v := d.Views[0]
	if i == 2 {
		ui.Watch(d.Inline.Get, func(id, _ string) {
			if next := diffInline(id); v.Inline != next {
				v.Inline = next
				d.revision.Set(d.revision.Peek() + 1)
			}
		})
	}
	styleFn := func() codeblock.CodeStyle {
		if i != 11 && globalStyle != codeblock.CodeStyleAuto {
			return globalStyle
		}
		return codeblock.CodeStyle(d.Style.Get())
	}
	colorModeFn := func() codeblock.CodeColorMode { return codeblock.CodeColorMode(d.ColorMode.Get()) }
	type diffAppearanceKey struct {
		style codeblock.CodeStyle
		mode  codeblock.CodeColorMode
	}
	baseOpts := diffviewer.Options{
		Title: prop.Str("config.go"), OldTitle: prop.Str("base"), NewTitle: prop.Str("working"),
		Height: 340, Controls: true, CopyNew: true, Revision: d.revision.Get,
	}
	frame := ui.Column().Style(style.Width(style.Fill), style.Gap(16))
	last := d.preferences()
	observeCodeToolbar(frame, func() {
		if next := d.preferences(); next != last {
			last = next
			d.revision.Update(func(v uint64) uint64 { return v + 1 })
		}
	})
	if i == 9 {
		d.watchReview(frame)
	}
	frame.Children(func() {
		ui.DynamicOn(func() diffAppearanceKey {
			return diffAppearanceKey{styleFn(), colorModeFn()}
		}, func(ak diffAppearanceKey) {
			o := baseOpts
			o.Style = ak.style
			o.ColorMode = ak.mode
			if i == 12 {
				// Keep the real diff mounted under its own key when an unavailable
				// source notice is selected; switching back retains native reading state.
				ui.Column().Key("patch").Style(style.Width(style.Fill)).Hidden(textDiffers(d.PatchMode, "text")).Children(func() {
					o.OldTitle, o.NewTitle = prop.Str("a/config.go"), prop.Str("b/config.go")
					o.Actions = func() {
						button.Button(diffCopy(c.Locale(), "CopyPatch"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Style(style.Height(24)).OnClick(func() { c.WriteClipboard(diffPatch) })
					}
					diffviewer.DiffViewer(v, o)
				})
				ui.Text(func() string {
					if d.PatchMode.Get() == "invalid" {
						return diffCopy(c.Locale(), "Invalid")
					}
					return diffCopy(c.Locale(), "Binary")
				}).Hidden(textEquals(d.PatchMode, "text")).Style(theme.TextRoleStyle(theme.TextBody), style.TextColor(style.Palette.TextMuted))
				return
			}
			if i == 13 || i == 14 {
				for j, view := range d.Views {
					local := o
					local.Height = 200
					local.Title = prop.Str([]string{"added.go", "deleted.go"}[j])
					if i == 14 {
						local.Title = prop.Str([]string{"unchanged.go", "empty.go"}[j])
					}
					diffviewer.DiffViewer(view, local)
				}
				return
			}
			if i == 10 {
				o.Height = 240
			}
			diffviewer.DiffViewer(v, o)
		})
		if i == 10 {
			type editorStyleKey struct {
				style codeblock.CodeStyle
				mode  codeblock.CodeColorMode
			}
			ui.DynamicOn(func() editorStyleKey {
				return editorStyleKey{style: styleFn(), mode: colorModeFn()}
			}, func(k editorStyleKey) {
				codeeditor.CodeEditor(d.Editor, codeeditor.Options{Title: prop.Str("config.go"), Height: 200, Controls: true, Copy: true, Style: k.style, ColorMode: k.mode})
			})
		}
	})
}

type diffViewerCodeKey struct {
	Index                      int
	Style, Mode, Inline, Patch string
	Views                      [2]diffViewerPreferences
}

type diffViewerPreferences struct {
	Layout                editor.DiffLayout
	Wrap, Numbers, Expand bool
}

func (d *diffViewerDemo) preferences() (prefs [2]diffViewerPreferences) {
	for i, v := range d.Views {
		if v != nil {
			prefs[i] = diffViewerPreferences{v.Layout, v.Wrap, v.NoLineNumbers, v.ExpandUnchanged}
		}
	}
	return prefs
}

func diffViewerUsage(i int, d *diffViewerDemo) string {
	d.revision.Get()
	v := d.Views[0]
	key := diffViewerCodeKey{Index: i, Style: d.Style.Get(), Mode: d.ColorMode.Get(), Inline: d.Inline.Get(), Patch: d.PatchMode.Get(), Views: d.preferences()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		if i == 13 || i == 14 {
			firstOld, firstNew := diffSample()
			secondOld, secondNew := "", ""
			titles := []string{"unchanged.go", "empty.go"}
			if i == 13 {
				firstOld, firstNew = "", d.Views[0].New.String()
				secondOld, secondNew = d.Views[1].Old.String(), ""
				titles = []string{"added.go", "deleted.go"}
			} else {
				firstNew = firstOld
			}
			return fmt.Sprintf(`// Outside View: independent retained states per file.
first := editor.DiffState{Old:editor.NewBuffer(%s), New:editor.NewBuffer(%s), KeepScrollbars:true, Layout:editor.DiffLayout(%d), Wrap:%t, NoLineNumbers:%t, ExpandUnchanged:%t}
second := editor.DiffState{Old:editor.NewBuffer(%s), New:editor.NewBuffer(%s), KeepScrollbars:true, Layout:editor.DiffLayout(%d), Wrap:%t, NoLineNumbers:%t, ExpandUnchanged:%t}
for _, v := range []*editor.DiffState{&first,&second} {
    v.Old.SetLanguage(editor.LanguageNamed("go"))
    v.New.SetLanguage(editor.LanguageNamed("go"))
}
// In View:
ui.Column().Style(style.Width(style.Fill),style.Gap(16)).Children(func() {
    diffviewer.DiffViewer(&first, diffviewer.Options{Title:prop.Str(%s), Height:200, Controls:true, CopyNew:true})
    diffviewer.DiffViewer(&second, diffviewer.Options{Title:prop.Str(%s), Height:200, Controls:true, CopyNew:true})
})`, strconv.Quote(firstOld), strconv.Quote(firstNew), v.Layout, v.Wrap, v.NoLineNumbers, v.ExpandUnchanged, strconv.Quote(secondOld), strconv.Quote(secondNew), d.Views[1].Layout, d.Views[1].Wrap, d.Views[1].NoLineNumbers, d.Views[1].ExpandUnchanged, strconv.Quote(titles[0]), strconv.Quote(titles[1]))
		}
		intro := fmt.Sprintf(`// Outside View: retain buffers and one DiffState per mounted view.
oldText, newText := editor.NewBuffer(oldSource), editor.NewBuffer(newSource)
oldText.SetLanguage(editor.LanguageNamed("go"))
newText.SetLanguage(editor.LanguageNamed("go"))
comparison := editor.DiffState{
    Old: oldText, New: newText, Layout: editor.DiffLayout(%d),
    Wrap: %t, NoLineNumbers: %t, ExpandUnchanged: %t,
    Editable: %t, HunkActions: %t, Inline: editor.DiffInline(%d), Indicators: editor.DiffIndicators(%d),
    ContextLines: %d, ExpansionLines: %d, KeepScrollbars: true,
}
`, v.Layout, v.Wrap, v.NoLineNumbers, v.ExpandUnchanged, v.Editable, i == 6, v.Inline, v.Indicators, v.ContextLines, v.ExpansionLines)
		extra := ""
		switch i {
		case 7:
			extra = `comparison.LineSelection = true
comparison.OnLineSelection = func(r editor.DiffLineRange) {
    // Freeze original document identity/version with this 0-based inclusive range.
    onSelection(r)
}
`
		case 8:
			extra = `drafts := make(map[string]*ui.Signal[string])
var openingDraft *ui.Signal[string]
revision := ui.NewSignal(uint64(0))
addDraft := func(r editor.DiffLineRange) *ui.Signal[string] {
    id := fmt.Sprintf("%d:%d", r.Side, r.End)
    if drafts[id] != nil { return nil }
    draft := ui.NewSignal("")
    drafts[id] = draft
    comparison.Annotations = append(comparison.Annotations, editor.DiffAnnotation{Side: r.Side, Line: r.End, Height: 96, Key: id})
    return draft
}
addDraft(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
comparison.LineSelection = true
comparison.RenderGutterButton = func(btn ui.Element, line editor.DiffLineRange) {
    editor.DefaultGutterButton(btn.KeepFocus(), line)
}
comparison.OnGutterButton = func(r editor.DiffLineRange) {
    if draft := addDraft(r); draft != nil {
        openingDraft = draft
        revision.Set(revision.Peek()+1)
    }
}
comparison.RenderAnnotation = func(a editor.DiffAnnotation) {
    draft := drafts[a.Key.(string)]
    ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8), style.Gap(4), style.Background(style.Palette.Surface)).Children(func() {
        ui.Text("Line comment · local draft").Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
        field := textarea.TextArea(draft, textarea.Options{Label:"Comment draft", MinLines:2, MaxLines:2})
        if draft != openingDraft { return }
        openingDraft = nil
        field.AutoFocus(ui.FocusOptions{PreventScroll:true})
        ui.Current().Post(func() {
            if !field.Valid() { return }
            y := comparison.LineTop(a.Side, a.Line+1) - comparison.ViewportHeight()
            if y > comparison.ScrollY() { comparison.SetScrollY(y) }
        })
    })
}
`
		case 9:
			extra = `comparison.HunkActions = true
comparison.RenderHunkActions = func(bar ui.Element, a *editor.DiffHunkActions) {
    // Copy values NOW; never retain a or a Context for asynchronous work.
    hunk, oldVersion, newVersion := a.Hunk, comparison.Old.Version(), comparison.New.Version()
    bar.Children(func() {
        button.Button("Request review", button.Options{}).OnClick(func() {
            requestReview(originalDocumentID, hunk, oldVersion, newVersion)
            // Dispatch replies to the original owner; reject stale versions.
        })
    })
}
`
		case 10:
			extra = `// Outside View: same document text/undo, independently retained native views.
editing := editor.State{Buffer: comparison.New}
// With a separate stable key in View:
codeeditor.CodeEditor(&editing, codeeditor.Options{Title: prop.Str("config.go"), Controls: true})
// For versioned saves use FileDocument.Editor.Buffer.
`
		case 12:
			intro = `// Retain rawPatch separately for exact byte copy. Parse once per host snapshot.
patches, err := editor.ParsePatch(rawPatch)
if err != nil { return showPatchError(err) }
if len(patches) != 1 || patches[0].Binary || len(patches[0].Hunks) == 0 {
    return showNonTextPatchMetadata(patches)
}
comparison := editor.DiffState{KeepScrollbars: true}
comparison.SetPatch(patches[0]) // Outside View; preserves original line coordinates.
comparison.Old.SetLanguage(editor.LanguageNamed("go"))
comparison.New.SetLanguage(editor.LanguageNamed("go"))
`
		case 13:
			extra = `// An added file has an empty Old; a deleted file has an empty New.
// Use a separate retained DiffState and stable key for each file.
`
		case 14:
			extra = `// Equal nonempty text remains readable; two empty buffers show an honest
// no-difference status. Binary/unavailable input is a separate host state.
`
		case 15:
			extra = `// Construct the 10,000-line fixture once, not during rendering.
// Native scrolling virtualizes the visible rows, not the diff computation.
`
		}
		revision := ""
		if i == 8 {
			revision = "    Revision: revision.Get,\n"
		}
		return intro + extra + fmt.Sprintf(`// In View:
diffviewer.DiffViewer(&comparison, diffviewer.Options{
    Title: prop.Str("config.go"), OldTitle: prop.Str("base"), NewTitle: prop.Str("working"),
%s    Controls: true, CopyNew: true, Height: 340,
    Style: %s, ColorMode: %s,
})`, revision, codeStyleConstant(codeblock.CodeStyle(d.Style.Get())), codeColorConstant(codeblock.CodeColorMode(d.ColorMode.Get())))
	})
}
func (s *State) diffViewerSections(i int) documentDetail {
	var d *diffViewerDemo
	if s.Browser.ModuleStageOnly {
		d = s.DiffViewers.module(i)
	} else {
		d = s.DiffViewers.form(i, false)
	}
	var settings func()
	if i == 2 || i == 11 || i == 12 || i == 15 {
		settings = func() {
			c := ui.Current()
			switch i {
			case 2:
				options := []picker.SelectOption{{ID: "word", Label: diffCopy(c.Locale(), "Word")}, {ID: "char", Label: diffCopy(c.Locale(), "Char")}, {ID: "none", Label: diffCopy(c.Locale(), "None")}}
				picker.Select(d.Inline, options, picker.SelectOptions{Label: prop.Str(diffCopy(c.Locale(), "Inline"))}).Style(style.Width(220))
			case 11:
				locale := c.Locale()
				themeLabel := codeBlockCopy(locale, "Theme")
				modeLabel := codeBlockCopy(locale, "ColorMode")
				ui.Row().Key("theme-settings").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Column().Key("style").Style(style.Width(220), style.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(themeLabel).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
						picker.Select(d.Style, codeBlockStyles, picker.SelectOptions{Label: prop.Str(themeLabel)}).Style(style.Width(style.Fill))
					})
					ui.Column().Key("color-mode").Style(style.Width(220), style.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(modeLabel).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
						modes := []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(locale, "ModeAuto")}, {ID: "light", Label: codeBlockCopy(locale, "ModeLight")}, {ID: "dark", Label: codeBlockCopy(locale, "ModeDark")}}
						picker.Select(d.ColorMode, modes, picker.SelectOptions{Label: prop.Str(modeLabel)}).Style(style.Width(style.Fill))
					})
				})
			case 12:
				modes := []picker.SelectOption{{ID: "text", Label: diffCopy(c.Locale(), "TextPatch")}, {ID: "binary", Label: diffCopy(c.Locale(), "BinaryPatch")}, {ID: "invalid", Label: diffCopy(c.Locale(), "InvalidPatch")}}
				picker.Select(d.PatchMode, modes, picker.SelectOptions{Label: prop.Str(diffCopy(c.Locale(), "PatchInput"))}).Style(style.Width(220))
			case 15:
				button.Button(codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(func() { d.Views[0].GoToHunk(len(d.Views[0].Hunks()) - 1) })
			}
		}
	}
	var feedback func()
	if i == 6 || i == 7 || i == 8 || i == 9 || i == 10 || i == 12 {
		feedback = func() {
			c := ui.Current()
			key := map[int]string{6: "LocalActions", 7: "SelectionHint", 8: "AnnotationHint", 9: "HostHint", 10: "SharedHint", 12: "PatchHint"}[i]
			ui.Text(diffCopy(c.Locale(), key)).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			if i == 7 {
				ui.Text(d.Selection).Hidden(textEquals(d.Selection, "")).Style(theme.TextRoleStyle(theme.TextCaption))
			}
			if i == 9 {
				ui.Text(diffCopy(c.Locale(), "Pending")).Hidden(func() bool { return d.Pending.Get() == nil }).Style(theme.TextRoleStyle(theme.TextCaption))
				ui.Text(d.Feedback).Hidden(textEquals(d.Feedback, "")).Role(ui.RoleStatus).Style(theme.TextRoleStyle(theme.TextCaption))
			}
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: diffCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(880)).Children(func() { renderDiffViewerWithStyle(i, d, s.mountedCodeStyle(d.Style, i != 11)) })
			},
			Settings: settings,
			Feedback: feedback,
		}},
		BuildCode: func() string { return diffViewerUsage(i, d) },
	}
}
func diffViewerCatalogEntry(i int) CatalogEntry {
	id := diffViewerIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 340 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "差异对比", Category: "阅读与媒体", Topic: "diff-viewer", Guide: "diff-viewer", sourceFile: "diff_viewer.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.diffViewerSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.diffViewerSections(i) }}
}
