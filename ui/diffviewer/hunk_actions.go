package diffviewer

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func stateLineTop(d *editor.DiffState) func(diffviewercore.Side, int) float64 {
	return func(side diffviewercore.Side, line int) float64 { return d.LineTop(fromCoreSide(side), line) }
}

type barGeometry struct {
	diffviewercore.HunkBarGeometry
	splitBits uint32
}

type hunkOverlay struct {
	render         func(ui.Element, *editor.DiffHunkActions)
	observed       *editor.DiffHunkActions
	state          diffviewercore.HunkBarState
	target         *ui.Signal[*editor.DiffHunkActions]
	geometry       *ui.Signal[barGeometry]
	grace          *overlay.LeaveGrace
	bar            ui.Element
	pending, hover bool
	pointerCursor  int
	last           barSample
}

// Only a new anchor, a visibility change or a moved viewport requires
// another placement. A stationary pointer schedules no additional frame.
type barSample struct {
	anchor                         *editor.DiffHunkActions
	splitBits                      uint32
	focused, hover, blocked, valid bool
	top, bottom, scroll, viewport  float64
}

func (v *viewer) sampleBar(blocked bool, a *editor.DiffHunkActions) barSample {
	h, d := &v.hunk, v.d
	if a == nil && h.target.Peek() == nil {
		return barSample{}
	}
	b := barSample{anchor: a, splitBits: math.Float32bits(d.SplitPercent), blocked: blocked || !d.HunkActions, hover: h.hover, focused: h.bar.Valid() && h.bar.FocusWithin(), scroll: d.ScrollY(), viewport: d.ViewportHeight()}
	hk := h.state.Hunk
	if a != nil {
		hk = toCoreHunk(a.Hunk)
	}
	if d.Connectors && d.Layout == editor.DiffSplit {
		// A trailing deletion points below the last displayed row, even
		// when a final newline leaves a hidden row there. Anchor only the
		// actions to the previous row, keeping the new-side outline empty.
		if hk.NewStart == hk.NewEnd && hk.NewStart > 0 &&
			d.LineTop(editor.DiffNew, hk.NewStart) >= d.LineTop(editor.DiffNew, d.New.LineCount()) {
			hk.NewStart--
		}
		b.top, b.bottom, b.valid = diffviewercore.HunkSideBand(diffviewercore.SideNew, hk, stateLineTop(d))
	} else {
		b.top, b.bottom, b.valid = diffviewercore.HunkVerticalBand(toCoreLayout(d.Layout), hk, stateLineTop(d))
	}
	return b
}

// Native slots follow the pointer over either editor. The sibling bar
// keeps its own capture and focus while the pointer crosses the gap.
func (v *viewer) observeHunk(el ui.Element, a *editor.DiffHunkActions) {
	el.Style(s.Size(0)).PassThrough(true).AccessHidden(true)
	v.hunk.observed = a
	ui.OnCleanup(func() {
		if v.hunk.observed == a {
			v.hunk.observed = nil
		}
	})
}

// An action must not appear over the text that summoned it. Leave
// the normal trailing placement alone when the first row has room.
func (v *viewer) actionTop(a *editor.DiffHunkActions, g barGeometry, bar, stage ui.Size, char float32) float32 {
	d := v.d
	if !d.Editable || a.Hunk.NewStart >= a.Hunk.NewEnd || a.Hunk.NewStart >= d.New.LineCount() || bar.Width <= 0 || stage.Width <= 0 {
		return g.Y
	}
	w := stage.Width
	if d.Layout == editor.DiffSplit {
		w = v.splitPanes(w, char, math.Float32frombits(g.splitBits), v.app.Get().face.Theme.ScrollbarStyle.TrackWidth).NewW
	}
	// Byte length conservatively covers wide glyphs in a monospace face.
	text := d.New.Line(a.Hunk.NewStart)
	columns := len(text) + strings.Count(text, "\t")*(max(d.TabSize, 4)-1)
	room := diffviewercore.SideWrapWidth(w, v.gutterWidth(char, v.panelLineHeight()), char, g.RightInset, d.Indicators == editor.DiffClassic) - bar.Width
	if float32(columns+1)*char <= room {
		return g.Y
	}
	if y := float32(d.LineTop(editor.DiffNew, a.Hunk.NewEnd) - d.ScrollY()); y+bar.Height <= float32(d.ViewportHeight()) && y >= g.Y+v.panelLineHeight()-2 {
		return y
	}
	return max(0, g.Y-bar.Height-2)
}

func (v *viewer) hunkBar() {
	dir := mount.WatchDirection(v.c, v.stage)
	h := &v.hunk
	h.target = ui.NewSignal[*editor.DiffHunkActions](nil)
	h.geometry = ui.NewSignal(barGeometry{})
	h.grace = overlay.NewLeaveGrace()
	h.state.Clear()
	ui.Watch(func() bool {
		return v.panels.blocked.Get() || !v.avail.Get().CanAnimate()
	}, func(away, _ bool) {
		if away {
			h.clear()
		}
	})
	// A comparison can stay editable through the original pane while
	// the permissions of an action on the new pane change.
	readers.WatchChange(func() any {
		cfg := v.config.Get()
		return struct {
			comparison, panes, revision uint64
			editable, original          bool
		}{v.observed.Get().gen, cfg.paneGen, cfg.revision, cfg.editable, cfg.original}
	}, func() { h.clear() })
	mount.Keyed(h.target.Get, func(a *editor.DiffHunkActions) {
		if a == nil {
			return
		}
		bar := ui.Row()
		bar.Style(s.Position(s.Absolute), s.Cursor(s.CursorDefault), s.Gap(4)).KeepFocus().OnPointer(func(ui.PointerEvent) {})
		// Keep the host renderer mounted. Disabling also cancels capture
		// if the panel opens and closes before the button is released.
		floating := func() bool { return v.panels.floating() }
		bar.Hidden(floating).Disabled(floating)
		h.bar = bar
		h.hover = false
		bar.OnHover(func(in bool) {
			h.hover = in
			if in {
				h.grace.Reset()
			} else {
				v.syncBar()
			}
		})
		if h.render != nil {
			// Render in the bar's scope, including renderers that add their
			// controls directly to the current parent. A buffer edit can
			// precede its native notification. Retire the whole group before
			// an input reaches an action bound to an obsolete hunk index.
			var auxiliary bool
			mount.ObserveInput(bar, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					auxiliary = ev.Button != 0
				}
				stolen := ev.Kind == ui.InputPointerUp && ev.Button == 0 && auxiliary
				if stolen || !v.live() || h.target.Peek() != a || !v.currentHunk(a) {
					h.clear()
				}
			})
			bar.Children(func() { h.render(bar, a) })
		} else {
			v.defaultHunk(bar, a)
		}
		barSize, stageSize := bar.Size(), v.stage.Size()
		char := ui.NewMemo(func() float32 {
			v.config.Get()
			v.app.Get()
			v.c.Scale().Get()
			v.c.Zoom()
			return v.c.ShapeText("0", codechrome.EditorFontAttr(v.d.Font), 0).Width
		})
		bar.Style(s.Dynamic(func() s.Attr {
			g := h.geometry.Get()
			v.config.Get()
			v.observed.Get()
			size, stage := barSize.Get(), stageSize.Get()
			if stage.Width == 0 {
				r := v.stage.LayoutBounds()
				stage = ui.Size{Width: r.W, Height: r.H}
			}
			if size.Width == 0 {
				// Size is published after layout. Measure the mounted controls
				// before the first frame can accept a press.
				size.Width, size.Height = bar.MeasureWithin(stage.Width, stage.Height)
			}
			y := v.actionTop(a, g, size, stage, char.Get())
			if inset := v.panels.findInset.Get(); inset > 0 {
				y = inset + max(0, y)
			}
			return s.Of(s.Right(g.RightInset), s.Top(y))
		}))
	})
	v.stage.DrawOver(func(p *ui.Painter, r ui.Rect) {
		d := v.d
		// An ancestor's exit transition can still paint this stage after
		// cleanup has released the comparison and disposed its memos.
		if !v.installed {
			return
		}
		blocked := p.Disabled() || !v.avail.Peek().CanAnimate()

		// A completed comparison can have the same native notification key
		// as the pending state. The native invalidation still paints this frame.
		refresh := v.observed.Peek().comparing && !d.Comparing()
		if v.o.Controls {
			stats := &v.stats
			idx, inside := -1, false
			if stats.Count > 0 && !stats.Comparing {
				idx, inside = d.CurrentHunk()
				if inside && v.input.Valid() {
					r.H = min(r.H, v.input.LayoutBounds().H)
					v.highlight(p, v.codeViewport(r), idx, dir.Peek() == ui.RightToLeft)
				}
			}
			nav := diffviewercore.ComputeHunkNav(true, stats.Comparing, stats.Count, idx, inside)
			refresh = refresh || *v.nav.Peek() != nav
		}
		if h.pending {
			return
		}
		if !refresh {
			var sample barSample
			readers.Untrack(func() { sample = v.sampleBar(blocked, h.observed) })
			if h.last == sample {
				return
			}
		}
		h.pending = true
		v.c.Post(func() {
			h.pending = false
			if !v.stage.Valid() || !v.installed {
				return
			}
			if v.observed.Peek().comparing && !d.Comparing() {
				v.publish()
			}
			if v.o.Controls {
				nav := v.navigation()
				v.nav.Set(&nav)
			}
			v.syncBar()
		})
	})
}

func (h *hunkOverlay) clear() {
	h.last = barSample{}
	h.state.Clear()
	h.grace.Reset()
	h.target.Set(nil)
}

// While comparing, native slots describe the previous result shifted by
// edits. The final result can reuse its indices without a buffer edit.
func (v *viewer) currentHunk(a *editor.DiffHunkActions) bool {
	d, ob := v.d, v.observed.Peek()
	if !d.HunkActions || ob.comparing || !ob.currentText(d) || ui.Untrack(d.Comparing) {
		return false
	}
	stats := readers.UntrackValue(func() diffviewercore.StatsCache { return v.statsNow() })
	return a.Index >= 0 && a.Index < len(stats.Hunks) && stats.Hunks[a.Index] == toCoreHunk(a.Hunk)
}

func (v *viewer) syncBar() {
	h, d := &v.hunk, v.d
	blocked := !v.live() || !v.avail.Peek().CanAct()
	sample := v.sampleBar(blocked, h.observed)
	defer func(observed barSample) { h.last = observed }(sample)
	a := h.observed
	var idx int
	var hk diffviewercore.Hunk
	if a != nil {
		if !v.currentHunk(a) {
			h.clear()
			return
		}
		// The native slot follows a stationary pointer even as the caret moves.
		if i := v.navigation().Current; d.Cursor() != h.pointerCursor && i >= 0 && i != a.Index {
			h.pointerCursor = -1
			candidate := *a
			candidate.Index, candidate.Hunk = i, editor.DiffHunk(v.stats.Hunks[i])
			b := v.sampleBar(blocked, &candidate)
			if b.valid && b.top >= b.scroll && b.top < b.scroll+b.viewport {
				a, sample = &candidate, b
			}
		}
		idx, hk = a.Index, toCoreHunk(a.Hunk)
	}
	result := h.state.Sync(d.HunkActions, blocked, true,
		d.Old.Version(), d.New.Version(), toCoreLayout(d.Layout), d.Editable, a != nil, idx, hk)
	if !result.Keep {
		h.clear()
		return
	}
	g := diffviewercore.ComputeHunkBarGeometry(sample.top, sample.bottom, sample.scroll, float32(sample.viewport), v.height(), d.FitContent, d.NoScrollbars)
	if !sample.valid || !g.Visible {
		h.clear()
		return
	}
	h.geometry.Set(barGeometry{g, sample.splitBits})
	if a != nil {
		h.grace.Reset()
		if prev := h.target.Peek(); prev == nil || prev.Index != a.Index || prev.Hunk != a.Hunk {
			h.target.Set(a)
		}
	} else if h.bar.Valid() && (h.bar.FocusWithin() || h.hover) {
		h.grace.Reset()
	} else if !h.grace.Active() {
		h.grace.Start(overlay.HoverPanelCloseDelay, func() { h.clear() })
	}
}

func (v *viewer) defaultHunk(bar ui.Element, a *editor.DiffHunkActions) {
	bar.Children(func() {
		for _, item := range []struct {
			text, hint string
			run        func()
		}{{"diffRevert", "diffRevertHint", a.Revert}, {"diffKeep", "diffKeepHint", a.Keep}} {
			b := button.Button(label(item.text), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).
				Style(s.Height(20), s.Padding(0, 6), theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Typography.Micro) })).KeepFocus().Tooltip(label(item.hint))
			bindAction(b, v.dis, func() any { return v.config.Peek() }, func() {
				if !v.live() || v.hunk.target.Peek() != a || !v.currentHunk(a) {
					return
				}
				item.run()
			})
			b.OnKey(mount.RepeatActivation)
		}
	})
}

func (v *viewer) highlight(p *ui.Painter, r ui.Rect, idx int, rtl bool) {
	d := v.d
	if idx < 0 || idx >= len(v.stats.Hunks) {
		return
	}
	hk := v.stats.Hunks[idx]

	tok := theme.TokensPtrFor(p.Theme())
	paint := func(rect ui.Rect, top, bottom float64) {
		hl, ok := diffviewercore.ComputeActiveHunkHighlight(top, bottom, d.ScrollY(), toCoreRect(rect), rtl)
		if !ok {
			return
		}
		if hl.ShowTopEdge {
			p.Fill(ui.Rect{X: rect.X, Y: hl.TopEdgeY, W: rect.W, H: 1}, tok.Selection.Border, 0)
		}
		if hl.ShowBottomEdge {
			p.Fill(ui.Rect{X: rect.X, Y: hl.BottomEdgeY, W: rect.W, H: 1}, tok.Selection.Border, 0)
		}
		p.Fill(fromCoreRect(hl.Rail), tok.Selection.Mark, 0)
	}
	lineTop := stateLineTop(d)
	if d.Connectors && d.Layout == editor.DiffSplit {
		char := codechrome.MeasureCharWidth(p, codechrome.EditorFont(d.Font))
		panes := v.splitPanes(r.W, char, d.SplitPercent, p.Theme().ScrollbarStyle.TrackWidth)
		for _, side := range [...]diffviewercore.Side{diffviewercore.SideOld, diffviewercore.SideNew} {
			pane := r
			pane.W = panes.OldW
			if side == diffviewercore.SideNew {
				pane.X += panes.NewX
				pane.W = panes.NewW
			}
			if top, bottom, ok := diffviewercore.HunkSideBand(side, hk, lineTop); ok && bottom > top {
				paint(pane, top, bottom)
			}
		}
		return
	}
	if top, bottom, ok := diffviewercore.HunkVerticalBand(toCoreLayout(d.Layout), hk, lineTop); ok {
		paint(r, top, bottom)
	}
}
