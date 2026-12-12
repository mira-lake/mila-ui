package meter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextWindowCell struct {
	key   metercore.ItemKey
	color s.Color
}

func projectContextWindowCells(tok theme.Tokens, v ContextSnapshot, items []metercore.TrackItem, itemColors []s.Color, slots *[metercore.WindowCells]metercore.WindowCellSlot) (out [metercore.WindowCells]contextWindowCell) {
	metercore.ProjectWindowCells(toCoreAmount(v.Window), items, slots)
	freeColor := meterEmptyTrackColor(tok, true)
	for i := range slots {
		slot := slots[i]
		var color s.Color
		switch {
		case slot.ItemIndex >= 0 && slot.ItemIndex < len(itemColors):
			color = itemColors[slot.ItemIndex]
		case slot.Key.Kind == metercore.ItemReserve:
			color = tok.Text.Tertiary
		case slot.Key.Kind == metercore.ItemFree:
			color = freeColor
		default:
			color = tok.Border.Hairline
		}
		out[i] = contextWindowCell{key: slot.Key, color: color}
	}
	return out
}

func paintCompactionStrip(p *ui.Painter, fp *mount.FramePacer, pace motion.FramePace, box ui.Rect, color, surface, outline s.Color, epoch time.Time, reduced bool) {
	if !paintutil.VisibleOverlap(box, p.Visible()) {
		fp.Cancel()
		return
	}
	if reduced {
		fp.Cancel()
		p.Border(box, outline, 1/p.Scale(), 1)
		return
	}
	p.Fill(box, color.Mix(surface, metercore.CompactionPulse(p.Now().Sub(epoch).Seconds())), 0)
	fp.Request(p, pace)
}

func mountContextWindowGrid(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
	readSnap func() ContextSnapshot,
	readComp func() ContextCompaction,
	readThreshold func() float64,
	planMemo ui.Reader[contextUsagePlanResult],
	targetIdxMemo ui.Reader[compactionTargetIndex],
	tr *contextWindowTransition,
	ic *inspectionController,
	activeKeyMemo ui.Reader[struct {
		key metercore.ItemKey
		ok  bool
	}],
	compCtrl *compactionController,
	tokens ui.Reader[*theme.Tokens],
	effectiveDisabled ui.Reader[bool],
	syncUnavailable func() bool,
	instantMemo ui.Reader[bool],
	metricsRevSig ui.Reader[uint64],
	ambientPace ui.Reader[motion.FramePace],
) {
	labelMemo := ui.NewMemo(func() string {
		snap := readSnap()
		res := planMemo.Get()
		loc := i18n.ResolveLocaleIn(c)
		if snap.CategoriesEstimated {
			return i18n.TextFor(loc, "usageReadableComposition", nil) + " · " +
				metercore.FormatContextUsageAmount(metercore.Amount{Known: res.plan.Known, Amount: res.plan.Used, Quality: "≈"}) +
				" / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}
		return i18n.TextFor(loc, "usageContext", nil) + " · " +
			metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) +
			" / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
	})

	affectedMemo := ui.NewMemo(func() [metercore.WindowCells]bool {
		var affected [metercore.WindowCells]bool
		snap := readSnap()
		res := planMemo.Get()
		projectCompactionAffectedLinear(toCoreAmount(snap.Window), res.plan.Items, targetIdxMemo.Get(), &affected)
		return affected
	})

	hoveredCellKey := ui.NewSignal(metercore.ItemKey{}).OwnedWrite()
	hasHoveredCell := ui.NewSignal(false).OwnedWrite()

	grid := ui.Box().Focusable().TabStop(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.AspectRatio(float32(metercore.WindowColumns)/metercore.WindowRows),
		s.Cursor(func() s.CursorShape {
			if !effectiveDisabled.Get() && hasHoveredCell.Get() {
				return s.CursorPointer
			}
			return s.CursorDefault
		}),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)

	gridInView := grid.InView(ui.InViewOptions{})
	gridStillMemo := readers.Pair[bool]{
		Read: func() bool {
			inst := instantMemo.Get()
			iv := gridInView.Get()
			return inst || !iv
		},
		Sample: func() bool { return instantMemo.Peek() || !gridInView.Peek() },
	}
	grid.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})

	// Pointer hover inspection stays active even when the window is inactive,
	// while disabled suppresses both hover and click.
	updateHoverAt := func(localX, localY float32) {
		if !*alive || syncUnavailable() || effectiveDisabled.Peek() {
			if hasHoveredCell.Peek() {
				hasHoveredCell.Set(false)
				ic.ClearHover()
			}
			return
		}
		items := planMemo.Peek().plan.Items
		if len(items) == 0 || tr.grid.Side <= 0 {
			if hasHoveredCell.Peek() {
				hasHoveredCell.Set(false)
				ic.ClearHover()
			}
			return
		}
		idx := tr.grid.CellAt(localX+tr.gridOriginX, localY+tr.gridOriginY)
		if idx >= 0 && idx < len(tr.cells) {
			cellKey := tr.cells[idx].key
			for _, it := range items {
				if it.Key == cellKey {
					hoveredCellKey.Set(cellKey)
					hasHoveredCell.Set(true)
					ic.SetHovered(cellKey, true)
					return
				}
			}
		}
		if hasHoveredCell.Peek() {
			hasHoveredCell.Set(false)
			ic.ClearHover()
		}
	}

	grid.OnPointerMove(updateHoverAt)
	grid.OnHover(func(in bool) {
		if !*alive {
			return
		}
		if !in && hasHoveredCell.Peek() {
			hasHoveredCell.Set(false)
			ic.ClearHover()
		}
	})
	mount.BindOwnerClick(grid, alive, mount.TrackOwner(func() metercore.ItemKey {
		if !hasHoveredCell.Get() {
			return metercore.ItemKey{}
		}
		return hoveredCellKey.Get()
	}),
		func(_ metercore.ItemKey) bool { return hasHoveredCell.Peek() },
		func(key metercore.ItemKey) {
			if hasHoveredCell.Peek() {
				ic.Toggle(key)
			}
		},
		mount.ClickOptions{Unavailable: syncUnavailable},
	)

	type gridRoleKey struct {
		known bool
		limit float64
	}
	readRole := func() gridRoleKey {
		p := planMemo.Get().plan
		return gridRoleKey{known: p.Known, limit: p.Limit}
	}

	var canvas ui.Element
	var disSizeProbe ui.Element
	grid.Children(func() {
		disSizeProbe = ui.Box().Style(
			s.Position(s.Absolute),
			s.Width(1),
			s.Height(1),
			s.Disabled(s.Width(2)),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
		mount.Keyed(readRole, func(rk gridRoleKey) {
			sem := ui.Box().Style(paintutil.CanvasStyle).
				PassThrough(true).IgnoreInput(true).Label(labelMemo.Get)
			if rk.known {
				sem.Role(ui.RoleMeter).Range(0, rk.limit, func() float64 { return planMemo.Get().plan.Used })
			} else {
				sem.Role(ui.RoleGroup)
			}
		})
		canvas = ui.Box().Style(paintutil.CanvasStyle).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})

	// Clear active pointer hover and suppress hit-testing synchronously within
	// the same frame if an ancestor becomes Disabled while the pointer is resting
	// over the grid so engine rehover resets the cursor immediately.
	disSize := disSizeProbe.Size()
	grid.IgnoreInput(func() bool {
		dis := effectiveDisabled.Get()
		szDis := disSize.Get().Width > 1.5
		return dis || szDis
	})
	ui.Watch(disSize.Get, func(sz, _ ui.Size) {
		if !*alive {
			return
		}
		if sz.Width > 1.5 && hasHoveredCell.Peek() {
			hasHoveredCell.Set(false)
			ic.ClearHover()
		}
	})

	fp := mount.NewFramePacer(c, canvas)
	gridDisWatcher := newSyncDisableWatcher(probe, alive, func() bool {
		return fp.Pending() && !gridStillMemo.Peek()
	}, func() {
		fp.Cancel()
	})

	// Cancel animation timer immediately on stop conditions and repaint on visual changes.
	watchGridInit := false
	ui.WatchFunc(func() [7]any {
		return [7]any{
			metricsRevSig.Get(),
			activeKeyMemo.Get(),
			affectedMemo.Get(),
			readComp().Phase,
			readThreshold(),
			gridStillMemo.Get(),
			tokens.Get(),
		}
	}, func(cur, prev [7]any) {
		if !*alive {
			return
		}
		isRunning := ui.Untrack(readComp).Phase == ContextCompactionRunning
		still := gridStillMemo.Peek()
		if still || !isRunning {
			fp.Cancel()
			gridDisWatcher.Stop()
		}
		visualChanged := !watchGridInit || cur[0] != prev[0] || cur[1] != prev[1] || cur[2] != prev[2] || cur[3] != prev[3] || cur[4] != prev[4] || cur[6] != prev[6]
		watchGridInit = true
		if canvas.Valid() && gridInView.Peek() && !c.WindowHidden().Peek() && (visualChanged || (isRunning && !still)) {
			canvas.Repaint()
		}
	}, nil)

	ui.Effect(func() {
		_ = tr.progressAnim.Get()
		if *alive && canvas.Valid() {
			canvas.Repaint()
		}
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if !paintutil.VisibleOverlap(r, visible) {
			fp.Cancel()
			return
		}
		tr.grid = metercore.ComputeWindowGridGeometry(toCoreRect(r), p.Scale())
		tr.gridOriginX, tr.gridOriginY = r.X, r.Y
		if tr.grid.Side <= 0 {
			fp.Cancel()
			return
		}

		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		surfaceCol := paintutil.PainterColor(p, tok, tok.Surface.Subtle)
		borderCol := paintutil.PainterColor(p, tok, tok.Border.Control)
		comp := ui.Untrack(readComp)
		phase, summary := comp.Phase, comp.SummaryCategoryID
		epoch := compCtrl.phaseAtSig.Peek()
		threshold := ui.Untrack(readThreshold)
		affected := affectedMemo.Peek()
		act := activeKeyMemo.Peek()
		curP := tr.progressAnim.Peek()
		still := gridStillMemo.Peek() || p.Disabled() || syncUnavailable() || p.ReduceMotion() || !paintutil.PaintActive(c, r, visible)

		running := false
		for i, cell := range tr.cells {
			box := fromCoreRect(tr.grid.CellRect(i))
			if !paintutil.VisibleOverlap(box, visible) {
				continue
			}
			prog := metercore.WindowCellProgress(i, curP)
			fromCol := paintutil.PainterColor(p, tok, tr.fromColors[i])
			toCol := paintutil.PainterColor(p, tok, cell.color)
			color := fromCol.Mix(toCol, prog)
			if phase == ContextCompactionRunning && affected[i] && !still {
				color = color.Mix(surfaceCol, metercore.CompactionCellPulse(p.Now().Sub(epoch).Seconds(), i))
				running = true
			}
			if phase == ContextCompactionDone && tr.receiptReveal && summary != "" && cell.key.ID == summary && curP < 1 && !still {
				color = color.Mix(surfaceCol, (1-curP)*.28)
			}
			if act.ok && act.key != cell.key {
				color = color.Mix(surfaceCol, .74)
			}
			if cell.key.Kind == metercore.ItemReserve {
				usageReservePaint(p, box, color, surfaceCol, 2)
			} else {
				p.Fill(box, color, 2)
			}
			if phase == ContextCompactionRunning && affected[i] && still {
				p.Border(box, borderCol, 1/p.Scale(), 2)
			}
			if cell.key.Kind == metercore.ItemUnknown {
				points := [2][2]float32{{box.X + 2, box.Y + 2}, {box.X + box.W - 2, box.Y + box.H - 2}}
				p.StrokePolyline(points[:], .6, borderCol)
			}
		}
		switch m := tr.grid.ThresholdMarker(toCoreRect(r), threshold); m.Kind {
		case metercore.ThresholdMarkerRowDivider:
			var dashBuf [64]ui.Rect
			for _, seg := range clippedThresholdDashes(dashBuf[:0], m, visible) {
				p.Fill(seg, borderCol, 0)
			}
		case metercore.ThresholdMarkerCellTick:
			tick := fromCoreRect(m.Tick)
			if paintutil.VisibleOverlap(tick, visible) {
				p.Fill(tick, borderCol, 0)
			}
		}
		if running {
			fp.Request(p, ambientPace.Peek())
			gridDisWatcher.Start()
		} else {
			fp.Cancel()
			gridDisWatcher.Stop()
		}
	})
}
