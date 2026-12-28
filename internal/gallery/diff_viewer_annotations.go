package gallery

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (d *diffViewerDemo) initNotes() {
	v := d.Views[0]
	v.RenderGutterButton = func(btn ui.Element, line editor.DiffLineRange) {
		c := ui.Current()
		editor.DefaultGutterButton(btn.KeepFocus(), line)
		btn.Label(func() string { return diffNoteAction(c.Locale(), line) })
	}
	v.RenderAnnotation = d.renderNote
	d.syncNoteGutter()
	d.addNote(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
}

func diffNoteLine(locale string, side editor.DiffSide, line int) string {
	key := "diffViewerOldLine"
	if side == editor.DiffNew {
		key = "diffViewerNewLine"
	}
	return galleryText(locale, key, map[string]any{"line": line + 1})
}

func diffNoteAction(locale string, r editor.DiffLineRange) string {
	return galleryText(locale, "diffViewerCommentLine", map[string]any{"target": diffNoteLine(locale, r.Side, r.Start)})
}

func diffNoteID(r editor.DiffLineRange) string {
	return fmt.Sprintf("%d:%d", r.Side, r.Start)
}

// The unified hover button belongs to the new pane even over deleted rows.
func (d *diffViewerDemo) syncNoteGutter() {
	v := d.Views[0]
	v.OnGutterButton = nil
	if v.Layout == editor.DiffSplit && !v.NoLineNumbers {
		v.OnGutterButton = func(r editor.DiffLineRange) {
			if v.Layout == editor.DiffSplit {
				d.openNote(r)
			}
		}
	}
}

func (d *diffViewerDemo) clearNoteSelection() {
	d.selected.Set(diffLineSelection{})
	d.Views[0].SetSelectedLines(editor.DiffLineRange{}, false)
}

func (d *diffViewerDemo) noteTarget() diffLineSelection {
	v := d.Views[0]
	d.revision.Get()
	sel := d.selected.Get()
	r, ok := v.SelectedLines()
	if v.Layout != editor.DiffUnified || v.NoLineNumbers || !ok || !sel.has || sel.r != r || r.Start != r.End {
		return diffLineSelection{}
	}
	return sel
}

func (d *diffViewerDemo) noteActions() {
	c := ui.Current()
	v := d.Views[0]
	ui.DynamicOn(d.noteTarget, func(sel diffLineSelection) {
		if !sel.has {
			ui.Text(func() string {
				d.revision.Get()
				if v.NoLineNumbers {
					return diffCopy(c.Locale(), "ShowNumbers")
				}
				if v.Layout == editor.DiffUnified {
					return diffCopy(c.Locale(), "SelectLine")
				}
				return diffCopy(c.Locale(), "HoverLine")
			}).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			return
		}
		button.Button(func() string { return diffNoteAction(c.Locale(), sel.r) }, button.Options{
			Style: button.Style{Size: button.Compact},
		}).KeepFocus().OnClick(func() {
			if sel == d.noteTarget() {
				d.openNote(sel.r)
			}
		})
	})
}

func (d *diffViewerDemo) openNote(r editor.DiffLineRange) {
	v := d.Views[0]
	if v.NoLineNumbers || r.Start < 0 || r.Start != r.End || (r.Side != editor.DiffOld && r.Side != editor.DiffNew) {
		return
	}
	buf := v.Old
	if r.Side == editor.DiffNew {
		buf = v.New
	}
	text := buf.Snapshot()
	if r.Start >= text.LineCount() || text.LineStart(r.Start) >= text.Len() {
		return
	}
	top := v.LineTop(r.Side, r.Start)
	visible := top >= v.ScrollY() && top < v.ScrollY()+v.ViewportHeight()
	note := d.Notes[diffNoteID(r)]
	if visible && note != nil && d.restoreNote != nil {
		// Keep an active edit in place when locating another existing draft.
		if d.restoreNote != note {
			v.SetSelectedLines(r, true)
		}
		return
	}
	d.openingNote = d.addNote(r)
	if d.restoreNote != note {
		d.restoreNote = nil
	}
	// A header action can refer to a selection scrolled out of the viewport.
	if !visible {
		v.SetScrollY(top)
	}
	d.revision.Set(d.revision.Peek() + 1)
}

func (d *diffViewerDemo) addNote(r editor.DiffLineRange) *ui.Signal[string] {
	id := diffNoteID(r)
	if d.Notes[id] != nil {
		return d.Notes[id]
	}
	note := ui.NewSignal("")
	d.Notes[id] = note
	d.Views[0].Annotations = append(d.Views[0].Annotations, editor.DiffAnnotation{Side: r.Side, Line: r.Start, Height: 96, Key: id})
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
	target := func() string { return diffNoteLine(c.Locale(), a.Side, a.Line) }
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(6, 8), style.Gap(4), style.Background(style.Palette.Surface)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Text(func() string { return target() + " · " + diffCopy(c.Locale(), "Note") }).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
			button.Button(liveText(diffCopy, "DismissDraft"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Style(style.Height(20), style.Padding(0, 6), paintutil.CaptionSize(theme.TokensOf())).Label(func() string { return diffCopy(c.Locale(), "DismissDraft") + " · " + target() }).OnClick(func() { d.removeNote(id) })
		})
		field := textarea.TextArea(note, textarea.Options{Label: func() string { return diffCopy(c.Locale(), "Draft") + " · " + target() }, MinLines: 2, MaxLines: 2}).Style(style.Width(style.Fill))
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
		if note == d.openingNote {
			d.openingNote = nil
			field.AutoFocus(ui.FocusOptions{PreventScroll: true})
			// The native layout commits the annotation height before this callback.
			c.Post(func() {
				if field.Valid() {
					d.revealNote(a)
				}
			})
		}
		// A keyed draft may already be mounted when the user returns to it.
		ui.Watch(d.revision.Get, func(_, _ uint64) {
			if d.openingNote == note {
				d.openingNote = nil
				field.Focus(ui.FocusOptions{PreventScroll: true})
				d.revealNote(a)
			}
		})
	})
}

func (d *diffViewerDemo) revealNote(a editor.DiffAnnotation) {
	v := d.Views[0]
	top := v.LineTop(a.Side, a.Line)
	if top < v.ScrollY() {
		v.SetScrollY(top)
		return
	}
	// The next line on this side may skip a deletion, insertion or spacer.
	// Stop at the first following row on either side.
	bottom := firstDiffRow(v, v.LineTop(a.Side, a.Line+1), func(y float64) bool { return y > top })
	if y := bottom - v.ViewportHeight(); y > v.ScrollY() {
		// Keep the first visible line whole, even across a change.
		v.SetScrollY(firstDiffRow(v, top, func(row float64) bool { return row >= y }))
	}
}

func firstDiffRow(v *editor.DiffState, limit float64, match func(float64) bool) float64 {
	find := func(side editor.DiffSide, count int) float64 {
		line := sort.Search(count, func(i int) bool { return match(v.LineTop(side, i)) })
		if line == count {
			return limit
		}
		return v.LineTop(side, line)
	}
	return min(limit, find(editor.DiffOld, v.Old.LineCount()), find(editor.DiffNew, v.New.LineCount()))
}
