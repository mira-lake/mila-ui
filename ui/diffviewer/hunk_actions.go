package diffviewer

import (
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

func sameHunkBarGeometry(a, b *diffviewercore.HunkBarGeometry) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

type hunkOverlay struct {
	render         func(ui.Element, *editor.DiffHunkActions)
	observed       *editor.DiffHunkActions
	state          diffviewercore.HunkBarState
	target         *ui.Signal[*editor.DiffHunkActions]
	geometry       *ui.Signal[*diffviewercore.HunkBarGeometry]
	grace          *overlay.LeaveGrace
	bar            ui.Element
	pending, hover bool
	last           barSample
}

// Only a new anchor, a visibility change or a moved viewport requires
// another placement. A stationary pointer schedules no additional frame.
type barSample struct {
	anchor                         *editor.DiffHunkActions
	focused, hover, blocked, valid bool
	top, bottom, scroll, viewport  float64
}

// A focused action stays with the change in the counter even when the
// native editor still reports the hunk under a stationary pointer.
func (v *viewer) actionIndex(pointer int) int {
	h := &v.hunk
	if h.render == nil && h.bar.Valid() && h.bar.FocusWithin() {
		return v.navigation().Current
	}
	return pointer
}

func (v *viewer) sampleBar(blocked bool) barSample {
	h, d := &v.hunk, v.d
	a := h.observed
	if a == nil && h.target.Peek() == nil {
		return barSample{}
	}
	b := barSample{anchor: a, blocked: blocked || !d.HunkActions, hover: h.hover, focused: h.bar.Valid() && h.bar.FocusWithin(), scroll: d.ScrollY(), viewport: d.ViewportHeight()}
	hk := h.state.Hunk
	if a != nil {
		hk = toCoreHunk(a.Hunk)
	}
	if i := v.actionIndex(-1); i >= 0 && i < len(v.stats.Hunks) {
		hk = v.stats.Hunks[i]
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

func (v *viewer) hunkBar() {
	dir := mount.WatchDirection(v.c, v.stage)
	h := &v.hunk
	h.target = ui.NewSignal[*editor.DiffHunkActions](nil)
	h.geometry = ui.NewSignalFunc(&diffviewercore.HunkBarGeometry{}, sameHunkBarGeometry)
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
		bar := ui.Row().Style(s.Position(s.Absolute), s.Cursor(s.CursorDefault), s.Gap(4), s.Dynamic(func() s.Attr {
			g := h.geometry.Get()
			y := g.Y
			if inset := v.panels.findInset.Get(); inset > 0 {
				y = inset + max(0, y)
			}
			return s.Of(s.Right(g.RightInset), s.Top(y))
		})).KeepFocus().OnPointer(func(ui.PointerEvent) {})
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
			readers.Untrack(func() { sample = v.sampleBar(blocked) })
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
	sample := v.sampleBar(blocked)
	defer func() { h.last = sample }()
	a := h.observed
	var idx int
	var hk diffviewercore.Hunk
	if a != nil {
		if !v.currentHunk(a) {
			h.clear()
			return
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
	h.geometry.Set(&g)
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
			run        func(int)
		}{{"diffRevert", "diffRevertHint", v.d.Revert}, {"diffKeep", "diffKeepHint", v.d.Accept}} {
			b := button.Button(label(item.text), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).
				Style(s.Height(20), s.Padding(0, 6), theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Typography.Micro) })).KeepFocus().Tooltip(label(item.hint))
			bindAction(b, v.dis, func() any {
				return struct {
					config *viewConfig
					index  int
				}{v.config.Peek(), v.actionIndex(a.Index)}
			}, func() {
				if !v.live() || v.hunk.target.Peek() != a || !v.currentHunk(a) {
					return
				}
				if i := v.actionIndex(a.Index); i >= 0 {
					item.run(i)
				}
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
