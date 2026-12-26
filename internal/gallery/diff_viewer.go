package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var diffViewerIDs = []string{"diff-viewer-split", "diff-viewer-unified", "diff-viewer-inline", "diff-viewer-context", "diff-viewer-wrap", "diff-viewer-editable", "diff-viewer-actions", "diff-viewer-selection", "diff-viewer-annotations", "diff-viewer-host", "diff-viewer-shared", "diff-viewer-themes", "diff-viewer-patch", "diff-viewer-files", "diff-viewer-equal", "diff-viewer-large"}
var diffViewerCodes = [16]string{"DiffViewer-01", "DiffViewer-02", "DiffViewer-03", "DiffViewer-04", "DiffViewer-05", "DiffViewer-06", "DiffViewer-07", "DiffViewer-08", "DiffViewer-09", "DiffViewer-10", "DiffViewer-11", "DiffViewer-12", "DiffViewer-13", "DiffViewer-14", "DiffViewer-15", "DiffViewer-16"}

func diffViewerIndex(id string) int { return stringIndex(diffViewerIDs, id) }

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

type diffLineSelection struct {
	has bool
	r   editor.DiffLineRange
}

type diffViewerDemo struct {
	Views                                         [2]*editor.DiffState
	Editor                                        *editor.State
	Style, ColorMode, Inline, PatchMode, Feedback *ui.Signal[string]
	Notes                                         map[string]*ui.Signal[string]
	openingNote, restoreNote                      *ui.Signal[string]
	selected                                      *ui.Signal[diffLineSelection]
	Pending                                       *ui.Signal[*diffReviewRequest]
	patchHeight                                   *ui.Signal[float32]
	sharedScrolled                                bool
	revision                                      *ui.Signal[uint64]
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
	d := &diffViewerDemo{Style: ui.NewSignal("mila"), ColorMode: ui.NewSignal("auto"), Inline: ui.NewSignal("word"), PatchMode: ui.NewSignal("text"), Feedback: ui.NewSignal(""), Notes: map[string]*ui.Signal[string]{}, selected: ui.NewSignal(diffLineSelection{}), Pending: ui.NewSignal[*diffReviewRequest](nil), patchHeight: ui.NewSignal(float32(0)), revision: ui.NewSignal(uint64(0))}
	if i == 2 {
		old = strings.Replace(old, `Name: "preview"`, `Name: "previewEast"`, 1)
		new = strings.Replace(new, `Name: "preview"`, `Name: "previewWest"`, 1)
	}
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
			if sel, ok := v.SelectedLines(); ok {
				d.selected.Set(diffLineSelection{has: true, r: sel})
			} else {
				d.selected.Set(diffLineSelection{})
			}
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
				button.Button(func() string {
					if pending := d.Pending.Get(); pending != nil && pending.Hunk == request.Hunk && pending.current(v) && request.current(v) {
						return diffCopy(c.Locale(), "Reviewing")
					}
					return diffCopy(c.Locale(), "Review")
				}, button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Disabled(func() bool { return d.Pending.Get() != nil }).Style(style.Height(20), style.Padding(0, 6), paintutil.MicroSize(theme.TokensOf())).KeepFocus().OnClick(func() {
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

func (d *diffViewerDemo) removeNote(id string) {
	note := d.Notes[id]
	if note == nil {
		return
	}
	delete(d.Notes, id)
	if d.openingNote == note {
		d.openingNote = nil
	}
	if d.restoreNote == note {
		d.restoreNote = nil
	}
	v := d.Views[0]
	next := make([]editor.DiffAnnotation, 0, len(v.Annotations))
	for _, ann := range v.Annotations {
		if key, _ := ann.Key.(string); key != id {
			next = append(next, ann)
		}
	}
	v.Annotations = next
	d.revision.Set(d.revision.Peek() + 1)
	v.Refresh()
}

func (d *diffViewerDemo) renderNote(a editor.DiffAnnotation) {
	c := ui.Current()
	id, _ := a.Key.(string)
	note := d.Notes[id]
	if note == nil {
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(6, 8), style.Gap(4), style.Background(style.Palette.Surface)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text(liveText(diffCopy, "Note")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
			button.Button(liveText(diffCopy, "DismissDraft"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Style(style.Height(20), style.Padding(0, 6), paintutil.CaptionSize(theme.TokensOf())).OnClick(func() { d.removeNote(id) })
		})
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
	frameGap := float32(16)
	switch i {
	case 6, 9:
		frameGap = theme.SpaceControl
	case 10:
		frameGap = theme.SpaceGroup
	}
	frame := ui.Column().Style(style.Width(style.Fill), style.Gap(frameGap))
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
			if i == 5 {
				o.Actions = func() {
					tag.Tag(i18n.Live(ui.Current(), "diffEditable"), tag.Options{
						Tone: func() tag.Tone { return tag.Neutral },
						Size: tag.Micro,
						Icon: icons.FilePenLine,
					})
				}
			}
			if i == 12 {
				// Keep the real diff mounted under its own key when an unavailable
				// source notice is selected; switching back retains native reading state.
				patchEl := ui.Column().Key("patch").Style(style.Width(style.Fill)).Hidden(textDiffers(d.PatchMode, "text"))
				patchEl.Children(func() {
					o.OldTitle, o.NewTitle = prop.Str("a/config.go"), prop.Str("b/config.go")
					o.Actions = func() {
						actionCtx := ui.Current()
						button.Button(func() string { return diffCopy(actionCtx.Locale(), "CopyPatch") }, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Style(style.Height(24)).OnClick(func() { actionCtx.WriteClipboard(diffPatch) })
					}
					diffviewer.DiffViewer(v, o)
				})
				patchSize := patchEl.Size()
				ui.Watch(patchSize.Get, func(sz ui.Size, _ ui.Size) {
					if sz.Height > 0 && d.patchHeight.Peek() != sz.Height {
						d.patchHeight.Set(sz.Height)
					}
				})
				d.renderPatchNotice(ak.style, ak.mode, o.Height)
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
			switch i {
			case 6, 9:
				o.Height = 260
			case 10:
				o.Height = 204
			case 11:
				o.Height = 240
			}
			diffviewer.DiffViewer(v, o)
		})
		if i == 6 {
			ui.Text(func() string {
				return diffCopy(c.Locale(), "LocalActions")
			}).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
		}
		if i == 9 {
			tok := theme.TokensOf()
			ui.Column().Key("review-feedback").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
				ui.Text(func() string {
					return diffCopy(c.Locale(), "HostHint")
				}).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
				ui.Column().Key("review-status").Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(20)).Children(func() {
					ui.Text(func() string {
						return diffCopy(c.Locale(), "Pending")
					}).Hidden(func() bool { return d.Pending.Get() == nil }).Role(ui.RoleStatus).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.PrimaryText(tok))
					ui.Text(d.Feedback).Hidden(func() bool { return d.Pending.Get() != nil || d.Feedback.Get() == "" }).Role(ui.RoleStatus).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.PrimaryText(tok))
				})
			})
		}
		if i == 10 {
			type editorStyleKey struct {
				style codeblock.CodeStyle
				mode  codeblock.CodeColorMode
			}
			ui.DynamicOn(func() editorStyleKey {
				return editorStyleKey{style: styleFn(), mode: colorModeFn()}
			}, func(k editorStyleKey) {
				codeeditor.CodeEditor(d.Editor, codeeditor.Options{Title: prop.Str("config.go"), Height: 164, Controls: true, Copy: true, Style: k.style, ColorMode: k.mode})
			})
			if !d.sharedScrolled {
				ed := d.Editor
				c.Post(func() {
					if !frame.Valid() || d.sharedScrolled {
						return
					}
					d.sharedScrolled = true
					if ed.ScrollY() == 0 {
						ed.ScrollTo(7)
					}
				})
			}
		}
	})
}

func (d *diffViewerDemo) renderPatchNotice(codeStyle codeblock.CodeStyle, colorMode codeblock.CodeColorMode, stageHeight float32) {
	var cache codeblock.AppearanceState
	parent := theme.TokensOf()
	app := ui.NewMemo(func() *theme.Appearance {
		face, _ := cache.ResolveFor(parent.Get(), codeStyle, colorMode, nil)
		return &face
	})
	theme.WithAppearance(app.Get, func() {
		c := ui.Current()
		tok := theme.TokensOf()
		ui.Column().Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Height(func() float32 {
				if h := d.patchHeight.Get(); h > 0 {
					return h
				}
				return stageHeight + 116
			}),
			style.Overflow(style.Clip),
			style.Background(style.Palette.Background),
			paintutil.CodeFrame(tok, false, false),
		).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(36), style.Padding(4, 8), style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Icon(icons.FileDiff()).Style(style.Size(14), style.Shrink(0), paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
				ui.Text("config.go").Style(theme.TextRoleStyle(theme.TextBody), style.FontWeight(500), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
			})
			ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center), style.Padding(12)).Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(theme.SpaceMicro), style.Padding(10, 16), style.MaxWidth(440), style.Background(style.Palette.Background), theme.Style(func(t *theme.Tokens) style.Attr {
					return style.Of(style.Radius(t.Radius.Panel), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Hairline))
				})).Children(func() {
					ui.Icon(func() *ui.SVG {
						if d.PatchMode.Get() == "invalid" {
							return icons.FileWarning()
						}
						return icons.FileBox()
					}).Style(style.Size(16), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
					ui.Text(func() string {
						if d.PatchMode.Get() == "invalid" {
							return diffCopy(c.Locale(), "InvalidPatch")
						}
						return diffCopy(c.Locale(), "BinaryPatch")
					}).Style(style.FontWeight(500), style.TextAlign(style.Center), theme.Style(func(t *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(t.Typography.Label), style.TextColor(t.Text.Secondary))
					})).Role(ui.RoleStatus)
					ui.Text(func() string {
						if d.PatchMode.Get() == "invalid" {
							return diffCopy(c.Locale(), "Invalid")
						}
						return diffCopy(c.Locale(), "Binary")
					}).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
				})
			})
		})
	}).Key("patch-notice").Style(style.Width(style.Fill), style.MinWidth(0)).Hidden(textEquals(d.PatchMode, "text"))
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

func (d *diffViewerDemo) lastChangeButton() {
	v := d.Views[0]
	comparing := func() bool {
		d.revision.Get()
		return v.Comparing()
	}
	// The buffers request a redraw on completion. If layout consumed the
	// result without notifying bindings, publish it after that frame.
	ui.Watch(comparing, func(pending, _ bool) {
		if pending {
			ui.AfterFrame(func() {
				if !v.Comparing() {
					v.Refresh()
				}
			})
		}
	})
	jump := button.Button(liveText(diffCopy, "LastChange"), button.Options{}).Style(style.AlignSelf(style.Start))
	jump.Disabled(func() bool {
		if comparing() {
			return true
		}
		added, deleted := v.Stats()
		return added == 0 && deleted == 0
	})
	button.BindClick(jump, func() func() bool {
		if v.Comparing() {
			return prop.False
		}
		old, next := v.Old, v.New
		oldVersion, newVersion := old.Version(), next.Version()
		return func() bool {
			return old == v.Old && next == v.New &&
				old.Version() == oldVersion && next.Version() == newVersion
		}
	}, func() {
		if v.Comparing() {
			return
		}
		if n := len(v.Hunks()); n > 0 {
			v.GoToHunk(n - 1)
		}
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
				options := func() []picker.SelectOption {
					locale := c.Locale()
					return []picker.SelectOption{{ID: "word", Label: diffCopy(locale, "Word")}, {ID: "char", Label: diffCopy(locale, "Char")}, {ID: "none", Label: diffCopy(locale, "None")}}
				}
				picker.Select(d.Inline, options, picker.SelectOptions{Label: liveText(diffCopy, "Inline")}).Style(style.Width(220))
			case 11:
				themeLabel := liveText(codeBlockCopy, "Theme")
				modeLabel := liveText(codeBlockCopy, "ColorMode")
				ui.Row().Key("theme-settings").Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Column().Key("style").Style(style.Width(220), style.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(themeLabel).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
						picker.Select(d.Style, codeBlockStyles, picker.SelectOptions{Label: themeLabel}).Style(style.Width(style.Fill))
					})
					ui.Column().Key("color-mode").Style(style.Width(220), style.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(modeLabel).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).AccessHidden(true)
						modes := func() []picker.SelectOption {
							locale := c.Locale()
							return []picker.SelectOption{{ID: "auto", Label: codeBlockCopy(locale, "ModeAuto")}, {ID: "light", Label: codeBlockCopy(locale, "ModeLight")}, {ID: "dark", Label: codeBlockCopy(locale, "ModeDark")}}
						}
						picker.Select(d.ColorMode, modes, picker.SelectOptions{Label: modeLabel}).Style(style.Width(style.Fill))
					})
				})
			case 12:
				modes := func() []picker.SelectOption {
					locale := c.Locale()
					return []picker.SelectOption{{ID: "text", Label: diffCopy(locale, "TextPatch")}, {ID: "binary", Label: diffCopy(locale, "BinaryPatch")}, {ID: "invalid", Label: diffCopy(locale, "InvalidPatch")}}
				}
				picker.Select(d.PatchMode, modes, picker.SelectOptions{Label: liveText(diffCopy, "PatchInput")}).Style(style.Width(220))
			case 15:
				d.lastChangeButton()
			}
		}
	}
	var feedback func()
	if i == 7 || i == 8 || i == 10 || i == 12 {
		feedback = func() {
			c := ui.Current()
			if i == 12 {
				ui.Text(func() string {
					switch d.PatchMode.Get() {
					case "invalid":
						return diffCopy(c.Locale(), "Invalid")
					case "binary":
						return diffCopy(c.Locale(), "Binary")
					default:
						return diffCopy(c.Locale(), "PatchHint")
					}
				}).Role(ui.RoleStatus).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
				return
			}
			key := map[int]string{7: "SelectionHint", 8: "AnnotationHint", 10: "SharedHint"}[i]
			ui.Text(liveText(diffCopy, key)).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			if i == 7 {
				ui.Text(func() string {
					sel := d.selected.Get()
					if !sel.has {
						return ""
					}
					sideKey := "OldSide"
					if sel.r.Side == editor.DiffNew {
						sideKey = "NewSide"
					}
					side := diffCopy(c.Locale(), sideKey)
					if sel.r.Start == sel.r.End {
						return fmt.Sprintf("%s · %d", side, sel.r.Start+1)
					}
					return fmt.Sprintf("%s · %d–%d", side, sel.r.Start+1, sel.r.End+1)
				}).Hidden(func() bool { return !d.selected.Get().has }).Style(theme.TextRoleStyle(theme.TextCaption))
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
		Code: compiledExample(diffViewerCodes[i]),
	}
}
func diffViewerCatalogEntry(i int) CatalogEntry {
	id := diffViewerIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 340 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "差异对比", Category: "阅读与媒体", Topic: "diff-viewer", Guide: "diff-viewer", sourceFile: "diff_viewer.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.diffViewerSections(i) }}
}
