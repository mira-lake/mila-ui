package diffviewerexamples

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AnnotationModel holds host-owned state for inline diff review comment drafts.
type AnnotationModel struct {
	Comparison   *editor.DiffState
	Drafts       map[string]*ui.Signal[string]
	OpeningDraft *ui.Signal[string]
	Revision     *ui.Signal[uint64]
}

// NewAnnotationModel creates an AnnotationModel seeded with one initial draft annotation.
func NewAnnotationModel(oldSource, newSource string) *AnnotationModel {
	m := &AnnotationModel{
		Comparison: NewDiffState(oldSource, newSource, "go"),
		Drafts:     make(map[string]*ui.Signal[string]),
		Revision:   ui.NewSignal(uint64(0)),
	}
	m.AddDraft(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
	return m
}

// AddDraft appends a new inline comment draft at r.End if none exists yet for that line.
func (m *AnnotationModel) AddDraft(r editor.DiffLineRange) *ui.Signal[string] {
	id := fmt.Sprintf("%d:%d", r.Side, r.End)
	if m.Drafts[id] != nil {
		return nil
	}
	draft := ui.NewSignal("")
	m.Drafts[id] = draft
	m.Comparison.Annotations = append(m.Comparison.Annotations, editor.DiffAnnotation{
		Side:   r.Side,
		Line:   r.End,
		Height: 96,
		Key:    id,
	})
	return draft
}

// DiffViewer08 demonstrates gutter line-range selection callbacks.
//
//mila:example DiffViewer-08
func DiffViewer08(comparison *editor.DiffState, onSelection func(editor.DiffLineRange)) {
	// Outside View: retain comparison (*editor.DiffState) and configure LineSelection/OnLineSelection.
	comparison.LineSelection = true
	if comparison.OnLineSelection == nil {
		comparison.OnLineSelection = func(r editor.DiffLineRange) {
			// Freeze original document identity/version with this 0-based inclusive range.
			onSelection(r)
		}
	}
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer09 demonstrates host-owned inline review annotations on either side of a change.
//
//mila:example DiffViewer-09
func DiffViewer09(model *AnnotationModel) {
	// Retain model (*AnnotationModel) per view so drafts survive layout and navigation changes.
	comparison := model.Comparison
	comparison.LineSelection = true
	lineLabel := func(side editor.DiffSide, line int) string {
		version := "Old"
		if side == editor.DiffNew {
			version = "New"
		}
		return fmt.Sprintf("%s line %d", version, line+1)
	}
	if comparison.RenderGutterButton == nil {
		comparison.RenderGutterButton = func(btn ui.Element, line editor.DiffLineRange) {
			editor.DefaultGutterButton(btn.KeepFocus(), line)
			btn.Label(prop.Str("Comment · " + lineLabel(line.Side, line.Start)))
		}
	}
	add := func(r editor.DiffLineRange) {
		if r.Start != r.End || comparison.NoLineNumbers {
			return
		}
		if draft := model.AddDraft(r); draft != nil {
			model.OpeningDraft = draft
			// A selected row may have scrolled out of the mounted viewport.
			top := comparison.LineTop(r.Side, r.Start)
			if top < comparison.ScrollY() || top >= comparison.ScrollY()+comparison.ViewportHeight() {
				comparison.SetScrollY(top)
			}
			model.Revision.Set(model.Revision.Peek() + 1)
		}
	}
	// Unified rows share a gutter. Use the selected line's side for the command.
	target := ui.NewSignal[*editor.DiffLineRange](nil)
	comparison.OnLineSelection = func(editor.DiffLineRange) {
		r, ok := comparison.SelectedLines()
		if ok && r.Start == r.End && comparison.Layout == editor.DiffUnified && !comparison.NoLineNumbers {
			target.Set(&r)
		} else {
			target.Set(nil)
		}
	}
	clearTarget := func() {
		comparison.SetSelectedLines(editor.DiffLineRange{}, false)
		target.Set(nil)
	}
	syncGutter := func() {
		comparison.OnGutterButton = nil
		if comparison.Layout == editor.DiffSplit && !comparison.NoLineNumbers {
			comparison.OnGutterButton = add
		}
	}
	syncGutter()
	ui.Watch(func() [2]*editor.Buffer {
		model.Revision.Get()
		return [2]*editor.Buffer{comparison.Old, comparison.New}
	}, func(_, _ [2]*editor.Buffer) {
		model.OpeningDraft = nil
		clearTarget()
	})
	if comparison.RenderAnnotation == nil {
		comparison.RenderAnnotation = func(a editor.DiffAnnotation) {
			draft := model.Drafts[a.Key.(string)]
			label := lineLabel(a.Side, a.Line)
			ui.Column().Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Padding(8),
				style.Gap(4),
				style.Background(style.Palette.Surface),
			).Children(func() {
				ui.Text(label+" · Local draft").Style(
					theme.TextRoleStyle(theme.TextCaption),
					style.TextColor(style.Palette.TextMuted),
				)
				field := textarea.TextArea(draft, textarea.Options{
					Label:    prop.Str("Comment draft · " + label),
					MinLines: 2,
					MaxLines: 2,
				})
				if draft != model.OpeningDraft {
					return
				}
				model.OpeningDraft = nil
				field.AutoFocus(ui.FocusOptions{PreventScroll: true})
				ui.Current().Post(func() {
					if !field.Valid() {
						return
					}
					top := comparison.LineTop(a.Side, a.Line)
					if top < comparison.ScrollY() {
						comparison.SetScrollY(top)
						return
					}
					bottom := comparison.LineTop(a.Side, a.Line+1)
					// A replacement can put an entire block from the other
					// side between this draft and the next line of its file.
					side, other := editor.DiffNew, comparison.New
					if a.Side == editor.DiffNew {
						side, other = editor.DiffOld, comparison.Old
					}
					next := sort.Search(other.LineCount(), func(i int) bool {
						return comparison.LineTop(side, i) > top
					})
					bottom = min(bottom, comparison.LineTop(side, next))
					if y := bottom - comparison.ViewportHeight(); y > comparison.ScrollY() {
						comparison.SetScrollY(min(y, top))
					}
				})
			})
		}
	}
	// Toolbar actions also run without a pointer or key event. Reconcile
	// the gutter after the viewer publishes a change in its configuration.
	c := ui.Current()
	hidden, expanded := comparison.NoLineNumbers, comparison.ExpandUnchanged
	var viewer ui.Element
	syncControls := func() {
		if !viewer.Valid() {
			return
		}
		if hidden != comparison.NoLineNumbers {
			hidden = comparison.NoLineNumbers
			clearTarget()
			syncGutter()
			comparison.Refresh()
		} else if expanded && !comparison.ExpandUnchanged {
			clearTarget()
		}
		expanded = comparison.ExpandUnchanged
	}
	viewer = diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:    prop.Str("config.go"),
		OldTitle: prop.Str("base"),
		NewTitle: prop.Str("working"),
		Revision: func() uint64 {
			if hidden != comparison.NoLineNumbers || expanded != comparison.ExpandUnchanged {
				c.Post(syncControls)
			}
			return model.Revision.Get()
		},
		OnLayoutChange: func(editor.DiffLayout) {
			clearTarget()
			syncGutter()
		},
		Actions: func() {
			ui.DynamicOn(target.Get, func(r *editor.DiffLineRange) {
				if r == nil {
					return
				}
				button.Button(prop.Str("Comment · "+lineLabel(r.Side, r.Start)), button.Options{
					Style: button.Style{Size: button.Compact},
				}).KeepFocus().OnClick(func() {
					if now, ok := comparison.SelectedLines(); ok && now == *r && comparison.Layout == editor.DiffUnified {
						add(now)
					}
				})
			})
		},
		Controls:  true,
		CopyNew:   true,
		Height:    352,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer10 demonstrates custom host hunk actions that freeze buffer versions before dispatching work.
//
//mila:example DiffViewer-10
func DiffViewer10(
	comparison *editor.DiffState,
	originalDocumentID string,
	requestReview func(docID string, hunk editor.DiffHunk, oldVersion, newVersion uint64),
) {
	// Outside View: retain comparison (*editor.DiffState) with Editable: true and HunkActions: true.
	comparison.Editable = true
	comparison.HunkActions = true
	if comparison.RenderHunkActions == nil {
		comparison.RenderHunkActions = func(bar ui.Element, a *editor.DiffHunkActions) {
			// Copy values now; never retain a or a Context for asynchronous work.
			hunk, oldVersion, newVersion := a.Hunk, comparison.Old.Version(), comparison.New.Version()
			bar.Children(func() {
				button.Button("Request review", button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).KeepFocus().OnClick(func() {
					requestReview(originalDocumentID, hunk, oldVersion, newVersion)
				})
			})
		}
	}
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer11 demonstrates sharing one mutable buffer between a diff viewer and a standalone code editor.
//
//mila:example DiffViewer-11
func DiffViewer11(comparison *editor.DiffState, editing *editor.State) {
	// Outside View: point editing.Buffer at comparison.New so both views share text and undo
	// while retaining independent native viewport state. For versioned saves use FileDocument.Editor.Buffer.
	ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
		diffviewer.DiffViewer(comparison, diffviewer.Options{
			Title:     prop.Str("config.go"),
			OldTitle:  prop.Str("base"),
			NewTitle:  prop.Str("working"),
			Editable:  prop.True,
			Controls:  true,
			CopyNew:   true,
			Height:    240,
			Style:     codeblock.CodeStyleMila,
			ColorMode: codeblock.CodeColorAuto,
		}).Key("diff")
		codeeditor.CodeEditor(editing, codeeditor.Options{
			Title:     prop.Str("config.go"),
			Controls:  true,
			Copy:      true,
			Height:    200,
			Style:     codeblock.CodeStyleMila,
			ColorMode: codeblock.CodeColorAuto,
		}).Key("editor")
	})
}

// DiffViewer12 demonstrates scoping a syntax palette and color mode to one diff viewer.
//
//mila:example DiffViewer-12
func DiffViewer12(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState); scope Style and ColorMode independently
	// of the enclosing window appearance.
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}
