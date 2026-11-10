//go:build mila_enhanced

package mila

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// proposalSelection retains data and handles only, never a build value.
type proposalSelection struct {
	owner, draftInput                       ui.Handle
	focusDraft                              bool
	saved                                   ui.SelectionSnapshot
	ticket                                  ui.SelectionRestore
	hasSaved, visible, dismissed, composing bool
	restoring                               bool
	rangeValue                              ProposalRange
	expanded, floating, writing             bool
	draft, notice                           string
	anchor                                  ui.Rect
	reveal                                  *ProposalRange
	active                                  uint64
}

// proposalMappedRange validates every nonempty selected paragraph against this
// view. Native mapping deliberately skips foreign IDs; the adapter cannot.
func proposalMappedRange(ref ProposalRef, source string, selected []ui.SelectedText, mapped []markdown.SourcePart) (ProposalRange, bool, error) {
	var result ProposalRange
	result.Ref = ref
	count := 0
	expanded := false
	for _, p := range selected {
		if p.Start == p.End {
			continue
		}
		if count >= len(mapped) {
			return result, false, errors.New("选区含无法引用的内容，请重新选择方案正文")
		}
		m := mapped[count]
		if m.ID != p.ID || m.RunesStart != p.Start || m.RunesEnd != p.End || m.Bytes.Start < 0 || m.Bytes.End > len(source) || m.Bytes.Start >= m.Bytes.End {
			return result, false, errors.New("选区与当前方案不一致")
		}
		if count == 0 {
			result.Start = m.Bytes.Start
		} else if m.Bytes.Start < result.End {
			return result, false, errors.New("此选区的原文顺序不连续，暂不能合为一条批注")
		}
		result.End = m.Bytes.End
		expanded = expanded || m.Expanded
		count++
	}
	if count == 0 || count != len(mapped) {
		return result, false, errors.New("请选择可引用的方案正文")
	}
	result.Quote = source[result.Start:result.End]
	return result, expanded, nil
}

func (s *ProposalState) locateAnnotation(r ProposalRange) {
	if !s.ValidRange(r) {
		s.selection.notice = "原文版本已失效，无法定位"
		return
	}
	s.selection.reveal = &r
	s.Open, s.Raw = true, false
}

func (s *ProposalState) selectionDismiss() {
	s.selection.floating, s.selection.writing, s.selection.dismissed = false, false, true
}

func (s *ProposalState) selectionCollect() {
	p := &s.selection
	if !p.composing && s.Collect(p.rangeValue, p.draft) {
		p.draft = ""
		s.selectionDismiss()
	}
}

// proposalSelectionView must be called while the current native view is alive.
func proposalSelectionView(c *ui.Context, s *ProposalState, owner, view ui.Element, visible bool) {
	p := &s.selection
	if !visible {
		ui.CancelSelectionRestore(owner, p.ticket)
		p.restoring = false
		if p.visible && !p.writing {
			p.floating = false
		}
		// Keep the keyed native editor while temporarily hidden. Reopening
		// exposes its draft/undo without requesting focus over newer input.
		p.focusDraft = false
		p.draftInput.CancelFocus(c)
		p.visible = false
		return
	}
	if !p.visible && p.hasSaved {
		var err error
		p.ticket, err = ui.RestoreSelection(owner, p.saved)
		p.restoring = err == nil
		if err != nil {
			p.notice = "选区不能恢复，请重新选择"
			p.hasSaved = false
		}
	}
	if p.restoring {
		switch ui.SelectionRestoreStatus(owner, p.ticket) {
		case ui.RestoreInvalid, ui.RestoreCanceled:
			p.notice = "选区已失效或被新操作取消，请重新选择"
			p.hasSaved = false
			p.restoring = false
		case ui.RestoreApplied:
			p.restoring = false
		}
	}
	p.visible = true
	if p.writing {
		ui.CancelSelectionRestore(owner, p.ticket)
		p.hasSaved = false
		return
	}
	parts := owner.SelectedTexts()
	if len(parts) == 0 {
		p.floating = false
		return
	}
	mapped, err := markdown.SelectedSourceRanges(view, s.document.Markdown, parts)
	if err != nil {
		p.notice = "此内容暂不支持准确引用：" + err.Error()
		p.floating = false
		return
	}
	r, expanded, err := proposalMappedRange(s.document.Ref, s.document.Markdown, parts, mapped)
	if err != nil {
		p.notice = err.Error()
		p.floating = false
		return
	}
	if !s.ValidRange(r) {
		p.floating = false
		return
	}
	if snap, ok := ui.SnapshotSelection(owner); ok {
		p.saved, p.hasSaved = snap, true
	}
	if r != p.rangeValue {
		p.rangeValue = r
		p.dismissed = false
		p.draft = ""
	}
	p.expanded = expanded
	rects, err := markdown.SourceRangeRects(view, s.document.Markdown, markdown.ByteRange{Start: r.Start, End: r.End})
	p.floating = err == nil && len(rects) > 0 && !p.dismissed && s.canDecide()
	if p.floating {
		p.anchor = rects[len(rects)-1]
		p.notice = ""
	}
}

// The nonmodal overlay leaves the selection's focus alone until the explicit
// add action. Its position uses committed glyph geometry, bounded by the window.
func proposalSelectionLayer(c *ui.Context, s *ProposalState) {
	p := &s.selection
	if !p.floating {
		return
	}
	w, h := c.Size()
	width := min(float32(320), w-24)
	height := float32(58)
	if p.writing {
		height = 224
	}
	x := max(float32(12), min(p.anchor.X, w-width-12))
	y := p.anchor.Y + p.anchor.H + SpaceInline
	if y+height > h-12 {
		y = max(float32(12), p.anchor.Y-height-SpaceInline)
	}
	p.owner.OnShortcut(c, 0, ui.KeyEscape, s.selectionDismiss)
	ui.Overlay(c, func() {
		c.Key("proposal-selection-layer")
		StylePopover(c, ui.Column(c)).Hidden(!s.Open || s.Raw || s.disposed).Absolute().Left(x).Top(y).Width(width).Margin(0).Children(func() {
			if !p.writing {
				proposalAction(c, "annotation-add", "添加批注", false, Neutral, func() { p.writing = true; p.hasSaved = false; p.focusDraft = true })
				return
			}
			ui.Text(c, "批注意见").FontWeight(600)
			if p.expanded {
				ui.Text(c, "引用包含对应的原文语法").FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			}
			c.Key("annotation-draft")
			input := StyleInput(c, ui.TextArea(c, &p.draft)).Bind(&p.draftInput).Height(88).Label("批注意见草稿").ReadOnly(!s.canDecide())
			if p.focusDraft && s.Open && !s.Raw {
				p.draftInput.Focus(c)
				p.focusDraft = false
			}
			p.composing = input.Composing()
			input.OnShortcut(0, ui.KeyEscape, s.selectionDismiss)
			input.OnShortcut(ui.Cmd, ui.KeyEnter, func() { s.selectionCollect() })
			proposalAction(c, "annotation-collect", "收纳批注", !s.canDecide() || p.composing || strings.TrimSpace(p.draft) == "", Primary, s.selectionCollect)
		})
	})
}

// Number controls share the exact mark geometry. Hidden glyphs have no control.
func proposalMarks(c *ui.Context, s *ProposalState, view ui.Element) {
	w, _ := c.Size()
	type markerGroup struct {
		rect ui.Rect
		ids  []uint64
	}
	var groups []markerGroup
	var ids []uint64
	var ranges []markdown.ByteRange
	for _, a := range s.Annotations {
		if s.ValidRange(a.Range) {
			ids = append(ids, a.ID)
			ranges = append(ranges, markdown.ByteRange{Start: a.Range.Start, End: a.Range.End})
		}
	}
	if len(ranges) == 0 {
		return
	}
	var geometry []markdown.SourceRectResult
	if len(ranges) == 1 {
		rects, err := markdown.SourceRangeRects(view, s.document.Markdown, ranges[0])
		geometry = []markdown.SourceRectResult{{Rects: rects, Err: err}}
	} else {
		var err error
		geometry, err = markdown.SourceRangesRects(view, s.document.Markdown, ranges)
		if err != nil {
			return
		}
	}
	for i, result := range geometry {
		if result.Err != nil || len(result.Rects) == 0 {
			continue
		}
		r := result.Rects[len(result.Rects)-1]
		at := -1
		for i, g := range groups {
			if r.Y < g.rect.Y+Small.Height() && g.rect.Y < r.Y+Small.Height() {
				at = i
				break
			}
		}
		if at < 0 {
			groups = append(groups, markerGroup{rect: r, ids: []uint64{ids[i]}})
		} else {
			groups[at].ids = append(groups[at].ids, ids[i])
		}
	}
	activate := func(id uint64) { s.selection.active = id; s.Editing = true; s.Open = false }
	for _, g := range groups {
		ids := g.ids
		ui.Overlay(c, func() {
			label := proposalNumber(ids[0])
			if len(ids) > 1 {
				label += "+"
			}
			c.Key("source-mark-" + proposalNumber(ids[0]))
			button := StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Neutral, Size: Small}).Padding(0, SpaceMicro).Absolute().Left(min(w-44, view.Bounds().X+view.Bounds().W+SpaceMicro)).Top(g.rect.Y)
			if len(ids) == 1 {
				button.Label("查看批注 " + proposalNumber(ids[0])).OnClick(func() { activate(ids[0]) })
				return
			}
			// Same-line annotations remain individually reachable, rather than placing
			// several controls on top of each other in the source gutter.
			open := ui.Local(button, "annotation-list", func() bool { return false })
			button.Label("查看此处批注").OnClick(func() { *open = !*open })
			Popover(c, button, open, func() {
				for _, id := range ids {
					proposalAction(c, "annotation-"+proposalNumber(id), "查看批注 "+proposalNumber(id), false, Quiet, func() { *open = false; activate(id) })
				}
			})
		})
	}
}

const nativeSelectionAvailable = true

func proposalRendered(c *ui.Context, s *ProposalState, o ProposalOptions) {
	c.Key("proposal-selection-owner")
	owner := ui.Column(c).Hidden(s.Raw).FillWidth().Grow(1).MinHeight(0)
	var view ui.Element
	owner.Children(func() {
		c.Key("proposal-rendered")
		ui.Scroll(c).Hidden(s.Raw).TrackScroll(&s.Scroll).Grow(1).MinHeight(0).FillWidth().Padding(SpaceControl, 48, SpaceControl, SpaceControl).Children(func() {
			if s.document.Markdown == "" {
				ui.Text(c, "尚无方案正文")
			} else {
				// Links always return to the host; no implicit OS URL opening.
				s.md.OnLink = func(url string) {
					if o.OpenLink != nil {
						o.OpenLink(s.document, url)
					}
				}
				s.md.ShareSelection = false
				var marks []markdown.SourceDecoration
				for _, a := range s.Annotations {
					if s.ValidRange(a.Range) {
						marks = append(marks, markdown.SourceDecoration{Bytes: markdown.ByteRange{Start: a.Range.Start, End: a.Range.End}, Color: c.Theme().Selection})
					}
				}
				var err error
				view, err = markdown.ViewWithSourceMarks(c, s.document.Markdown, &s.md, marks)
				view.Bind(&s.selection.owner).ObserveInput(func(ev ui.InputEvent) {
					if proposalSelectionGesture(ev) {
						s.selection.dismissed = false
						s.selection.hasSaved = false
					}
				})
				if err != nil {
					s.selection.notice = "部分批注无法显示：" + err.Error()
				}
				if r := s.selection.reveal; r != nil && s.Open && !s.Raw {
					if s.ValidRange(*r) {
						if _, err := markdown.SourceRangeRects(view, s.document.Markdown, markdown.ByteRange{Start: r.Start, End: r.End}); err != nil {
							s.selection.notice = "此范围没有可定位正文：" + err.Error()
						} else if err := markdown.RevealSourceRange(view, s.document.Markdown, markdown.ByteRange{Start: r.Start, End: r.End}); err != nil {
							s.selection.notice = "原文无法定位：" + err.Error()
						}
					}
					s.selection.reveal = nil
				}
			}
		})
	})
	proposalSelectionView(c, s, view, view, s.Open && !s.Raw && s.document.Markdown != "")
	if s.selection.notice != "" {
		ui.Text(c, s.selection.notice).FontSize(FontCaption).TextColor(c.Theme().Warning)
	}
	if s.Open && !s.Raw {
		proposalMarks(c, s, view)
	}
	proposalSelectionLayer(c, s)
}

// proposalSelectionGesture observes explicit selection requests without handling
// keys or changing native selection. Copies, rebuilds and old restores do not
// reopen a dismissed layer.
func proposalSelectionGesture(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		return true
	case ui.InputCommand:
		return ev.Text == "selectAll"
	case ui.InputKeyDown:
		if ev.Mods == ui.Cmd && ev.Key == ui.KeyA {
			return true
		}
		if ev.Mods&ui.Shift == 0 {
			return false
		}
		mods := ev.Mods &^ ui.Shift
		if mods != 0 && mods != ui.Cmd && mods != ui.Ctrl && mods != ui.Alt {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			return true
		}
	}
	return false
}
