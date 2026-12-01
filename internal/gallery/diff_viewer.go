package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/picker"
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
	Style, ColorMode, Inline, PatchMode, Feedback string
	Notes                                         map[string]*string
	openingNote                                   *string
	noteViewport                                  ui.Handle
	Selection                                     editor.DiffLineRange
	Pending                                       *diffReviewRequest
	code                                          exampleCodeCache[diffViewerCodeKey]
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
	d := &diffViewerDemo{Style: "mila", ColorMode: "auto", Inline: "word", PatchMode: "text", Notes: map[string]*string{}}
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
		d.Inline = "char"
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
		v.OnLineSelection = func(r editor.DiffLineRange) { d.Selection = r }
	case 8:
		v.LineSelection = true
		v.OnGutterButton = func(r editor.DiffLineRange) {
			if note := d.addNote(r); note != nil {
				d.openingNote = note
			}
		}
		v.RenderAnnotation = d.renderNote
		d.addNote(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
	case 9:
		v.Editable = true
		v.HunkActions = true
		v.RenderHunkActions = func(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
			request := diffReviewRequest{Hunk: a.Hunk, Old: v.Old, New: v.New, OldVersion: v.Old.Version(), NewVersion: v.New.Version(), Due: c.Now().Add(700 * time.Millisecond)}
			bar.Row().Children(func() {
				button.Button(c.Key("review"), diffCopy(c.Locale(), "Review"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: d.Pending != nil}}).Height(20).Padding(0, 6).FontSize(theme.TokensOf(c).Typography.Micro).KeepFocus().OnClick(func() { d.Pending = &request; d.Feedback = "" })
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
func (d *diffViewerDemo) addNote(r editor.DiffLineRange) *string {
	id := fmt.Sprintf("%d:%d", r.Side, r.End)
	if d.Notes[id] != nil {
		return nil
	}
	note := new(string)
	d.Notes[id] = note
	d.Views[0].Annotations = append(d.Views[0].Annotations, editor.DiffAnnotation{Side: r.Side, Line: r.End, Height: 96, Key: id})
	return note
}

func (d *diffViewerDemo) renderNote(c *ui.Context, a editor.DiffAnnotation) {
	note := d.Notes[a.Key.(string)]
	ui.Column(c).Fill().Padding(8).Gap(4).Background(c.Theme().Surface).Children(func() {
		ui.Text(c, diffCopy(c.Locale(), "Note")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		field := textarea.TextArea(c, note, textarea.Options{Label: diffCopy(c.Locale(), "Draft"), MinLines: 2, MaxLines: 2}).FillWidth()
		if note != d.openingNote {
			return
		}
		field.AutoFocus()
		bounds := field.LayoutBounds()
		if bounds.H == 0 {
			c.Invalidate()
			return
		}
		d.openingNote = nil
		// Reveal the draft below the clicked line in the diff's own viewport.
		viewport := d.noteViewport.Bounds(c)
		if overflow := bounds.Y + bounds.H - (viewport.Y + viewport.H); overflow > 0 {
			view := d.Views[0]
			view.SetScrollY(view.ScrollY() + float64(overflow))
		}
	})
}
func (d *diffViewerDemo) advance(c *ui.Context) {
	if d.Pending == nil {
		return
	}
	r := d.Pending
	if c.Now().Before(r.Due) {
		c.After(r.Due.Sub(c.Now()))
		return
	}
	d.Pending = nil
	if d.Views[0].Old != r.Old || d.Views[0].New != r.New || r.Old.Version() != r.OldVersion || r.New.Version() != r.NewVersion {
		d.Feedback = diffCopy(c.Locale(), "Stale")
		return
	}
	d.Feedback = diffCopy(c.Locale(), "Reviewed")
}
func (d *diffViewerDemo) syncInline() {
	switch d.Inline {
	case "char":
		d.Views[0].Inline = editor.DiffInlineChar
	case "none":
		d.Views[0].Inline = editor.DiffInlineNone
	default:
		d.Views[0].Inline = editor.DiffInlineWordAlt
	}
}
func renderDiffViewer(c *ui.Context, i int, d *diffViewerDemo) {
	renderDiffViewerWithStyle(c, i, d, codeblock.CodeStyleAuto)
}

func renderDiffViewerWithStyle(c *ui.Context, i int, d *diffViewerDemo, globalStyle codeblock.CodeStyle) {
	d.advance(c)
	v := d.Views[0]
	if i == 2 {
		d.syncInline()
	}
	style := codeblock.CodeStyle(d.Style)
	if i != 11 && globalStyle != codeblock.CodeStyleAuto {
		style = globalStyle
	}
	o := diffviewer.Options{Title: "config.go", OldTitle: "base", NewTitle: "working", Height: 340, Controls: true, CopyNew: true, Style: style, ColorMode: codeblock.CodeColorMode(d.ColorMode)}
	ui.Column(c).FillWidth().Gap(16).Children(func() {
		if i == 12 {
			// Keep the real diff mounted under its own key when an unavailable
			// source notice is selected; switching back retains native reading state.
			ui.Column(c.Key("patch")).FillWidth().Hidden(d.PatchMode != "text").Children(func() {
				o.OldTitle, o.NewTitle = "a/config.go", "b/config.go"
				o.Actions = func(c *ui.Context) {
					services := c.Services()
					button.Button(c, diffCopy(c.Locale(), "CopyPatch"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Height(24).OnClick(func() { services.WriteClipboard(diffPatch) })
				}
				diffviewer.DiffViewer(c, v, o)
			})
			if d.PatchMode != "text" {
				key := "Binary"
				if d.PatchMode == "invalid" {
					key = "Invalid"
				}
				ui.Text(c, diffCopy(c.Locale(), key)).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
			}
			return
		}
		if i == 13 || i == 14 {
			for j, view := range d.Views {
				local := o
				local.Height = 200
				local.Title = []string{"added.go", "deleted.go"}[j]
				if i == 14 {
					local.Title = []string{"unchanged.go", "empty.go"}[j]
				}
				diffviewer.DiffViewer(c.Key(j), view, local)
			}
			return
		}
		if i == 10 {
			o.Height = 240
		}
		view := diffviewer.DiffViewer(c.Key("comparison"), v, o)
		if i == 8 {
			view.Bind(&d.noteViewport)
		}
		if i == 10 {
			codeeditor.CodeEditor(c.Key("shared-editor"), d.Editor, codeeditor.Options{Title: "config.go", Height: 200, Controls: true, Copy: true, Style: o.Style, ColorMode: o.ColorMode})
		}
	})
}

type diffViewerCodeKey struct {
	Index                                   int
	Style, Mode, Inline, Patch              string
	Layout                                  editor.DiffLayout
	Wrap, Numbers, Expand                   bool
	SecondLayout                            editor.DiffLayout
	SecondWrap, SecondNumbers, SecondExpand bool
}

func diffViewerUsage(i int, d *diffViewerDemo) string {
	if i == 2 {
		d.syncInline()
	}
	v := d.Views[0]
	key := diffViewerCodeKey{Index: i, Style: d.Style, Mode: d.ColorMode, Inline: d.Inline, Patch: d.PatchMode, Layout: v.Layout, Wrap: v.Wrap, Numbers: v.NoLineNumbers, Expand: v.ExpandUnchanged}
	if other := d.Views[1]; other != nil {
		key.SecondLayout, key.SecondWrap, key.SecondNumbers, key.SecondExpand = other.Layout, other.Wrap, other.NoLineNumbers, other.ExpandUnchanged
	}
	return d.code.get(key, func() string {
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
ui.Column(c).FillWidth().Gap(16).Children(func() {
    diffviewer.DiffViewer(c.Key("first"), &first, diffviewer.Options{Title:%s, Height:200, Controls:true, CopyNew:true})
    diffviewer.DiffViewer(c.Key("second"), &second, diffviewer.Options{Title:%s, Height:200, Controls:true, CopyNew:true})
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
		extra, binding := "", ""
		switch i {
		case 7:
			extra = `comparison.LineSelection = true
comparison.OnLineSelection = func(r editor.DiffLineRange) {
    // Freeze original document identity/version with this 0-based inclusive range.
    onSelection(r)
}
`
		case 8:
			extra = `drafts := make(map[string]*string)
var openingDraft *string
var viewport ui.Handle
addDraft := func(r editor.DiffLineRange) *string {
    id := fmt.Sprintf("%d:%d", r.Side, r.End)
    if drafts[id] != nil { return nil }
    draft := new(string)
    drafts[id] = draft
    comparison.Annotations = append(comparison.Annotations, editor.DiffAnnotation{Side: r.Side, Line: r.End, Height: 96, Key: id})
    return draft
}
addDraft(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
comparison.LineSelection = true
comparison.OnGutterButton = func(r editor.DiffLineRange) {
    if draft := addDraft(r); draft != nil { openingDraft = draft }
}
comparison.RenderAnnotation = func(c *ui.Context, a editor.DiffAnnotation) {
    draft := drafts[a.Key.(string)]
    ui.Column(c).Fill().Padding(8).Gap(4).Background(c.Theme().Surface).Children(func() {
        ui.Text(c, "Line comment · local draft").FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
        field := textarea.TextArea(c, draft, textarea.Options{Label: "Comment draft", MinLines: 2, MaxLines: 2})
        if draft != openingDraft { return }
        field.AutoFocus()
        bounds := field.LayoutBounds()
        if bounds.H == 0 {
            c.Invalidate()
            return
        }
        openingDraft = nil
        view := viewport.Bounds(c)
        if overflow := bounds.Y + bounds.H - (view.Y + view.H); overflow > 0 {
            comparison.SetScrollY(comparison.ScrollY() + float64(overflow))
        }
    })
}
`
			binding = ".Bind(&viewport)"
		case 9:
			extra = `comparison.HunkActions = true
comparison.RenderHunkActions = func(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
    // Copy values NOW; never retain a or a Context for asynchronous work.
    hunk, oldVersion, newVersion := a.Hunk, comparison.Old.Version(), comparison.New.Version()
    bar.Row().Children(func() {
        button.Button(c, "Request review", button.Options{}).OnClick(func() {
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
codeeditor.CodeEditor(c.Key("editor"), &editing, codeeditor.Options{Title: "config.go", Controls: true})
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
		return intro + extra + fmt.Sprintf(`// In View:
diffviewer.DiffViewer(c.Key("comparison"), &comparison, diffviewer.Options{
    Title: "config.go", OldTitle: "base", NewTitle: "working",
    Controls: true, CopyNew: true, Height: 340,
    Style: %s, ColorMode: %s,
})`, codeStyleConstant(codeblock.CodeStyle(d.Style)), codeColorConstant(codeblock.CodeColorMode(d.ColorMode))) + binding
	})
}
func (s *State) diffViewerSections(i int) []documentSection {
	var d *diffViewerDemo
	if s.Browser.ModuleStageOnly {
		d = s.DiffViewers.module(i)
	} else {
		d = s.DiffViewers.form(i, false)
	}
	return []documentSection{{ID: "usage", Title: diffCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		o := documentExampleOptions{ID: "usage", Label: diffCopy(c.Locale(), "Usage"), Code: diffViewerUsage(i, d), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(880).Children(func() { renderDiffViewerWithStyle(c, i, d, s.codeStyle) })
		}}
		if i == 2 || i == 11 || i == 12 || i == 15 {
			o.Settings = func() {
				switch i {
				case 2:
					options := []picker.SelectOption{{ID: "word", Label: diffCopy(c.Locale(), "Word")}, {ID: "char", Label: diffCopy(c.Locale(), "Char")}, {ID: "none", Label: diffCopy(c.Locale(), "None")}}
					picker.Select(c, &d.Inline, options, picker.SelectOptions{Label: diffCopy(c.Locale(), "Inline")}).Width(220)
				case 11:
					locale := c.Locale()
					themeLabel := codeBlockCopy(locale, "Theme")
					modeLabel := codeBlockCopy(locale, "ColorMode")
					ui.Row(c.Key("theme-settings")).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceControl).Children(func() {
						ui.Column(c.Key("style")).Width(220).Gap(theme.SpaceMicro).Children(func() {
							ui.Text(c, themeLabel).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
							picker.Select(c, &d.Style, codeBlockStyles, picker.SelectOptions{Label: themeLabel}).FillWidth()
						})
						ui.Column(c.Key("color-mode")).Width(220).Gap(theme.SpaceMicro).Children(func() {
							ui.Text(c, modeLabel).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
							modes := []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(locale, "ModeAuto")}, {ID: "light", Label: codeBlockCopy(locale, "ModeLight")}, {ID: "dark", Label: codeBlockCopy(locale, "ModeDark")}}
							picker.Select(c, &d.ColorMode, modes, picker.SelectOptions{Label: modeLabel}).FillWidth()
						})
					})
				case 12:
					modes := []picker.SelectOption{{ID: "text", Label: diffCopy(c.Locale(), "TextPatch")}, {ID: "binary", Label: diffCopy(c.Locale(), "BinaryPatch")}, {ID: "invalid", Label: diffCopy(c.Locale(), "InvalidPatch")}}
					picker.Select(c, &d.PatchMode, modes, picker.SelectOptions{Label: diffCopy(c.Locale(), "PatchInput")}).Width(220)
				case 15:
					button.Button(c, codeBlockCopy(c.Locale(), "LastLine"), button.Options{}).AlignSelf(ui.Start).OnClick(func() { d.Views[0].GoToHunk(len(d.Views[0].Hunks()) - 1) })
				}
			}
		}
		if i == 6 || i == 7 || i == 8 || i == 9 || i == 10 || i == 12 {
			o.Feedback = func() {
				key := map[int]string{6: "LocalActions", 7: "SelectionHint", 8: "AnnotationHint", 9: "HostHint", 10: "SharedHint", 12: "PatchHint"}[i]
				ui.Text(c, diffCopy(c.Locale(), key)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				if i == 7 {
					if r, ok := d.Views[0].SelectedLines(); ok {
						ui.Text(c, fmt.Sprintf("%s · %d–%d", []string{"Old", "New"}[r.Side], r.Start+1, r.End+1)).FontSize(theme.TokensOf(c).Typography.Caption)
					}
				}
				if i == 9 {
					if d.Pending != nil {
						ui.Text(c, diffCopy(c.Locale(), "Pending")).FontSize(theme.TokensOf(c).Typography.Caption)
					}
					if d.Feedback != "" {
						ui.Text(c, d.Feedback).FontSize(theme.TokensOf(c).Typography.Caption).Role(ui.RoleStatus)
					}
				}
			}
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: diffCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, diffCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}
func diffViewerCatalogEntry(i int) CatalogEntry {
	id := diffViewerIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 340 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "差异对比", Category: "阅读与媒体", Topic: "diff-viewer", sourceFile: "diff_viewer.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.diffViewerSections(i) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.diffViewerSections(i) }}
}
