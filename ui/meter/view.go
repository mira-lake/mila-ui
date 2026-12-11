package meter

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Gutters use room inside measured spans, never inflate their quantities.
const (
	usageTrackGap      float32 = 2
	usageTrackHeight           = theme.CapacityTrackHeight
	usageHoverDuration         = 160 * time.Millisecond
)

type usageTrackData struct {
	items       []metercore.TrackItem
	colors      []s.Color
	denominator float64
	used        float64
	limit       float64
	label       string
	unit        string
	keyboard    bool
	saturate    bool
}

type usageTrackConfig struct {
	height             float32
	gap                float32
	watchWidth         bool
	transitionDuration time.Duration
	dimFade            float32 // 0.72 for UsageMeter, 0.45 for ContextUsage/ContextCapacity
	probe              *hostProbe
	prefixShare        func(metercore.TrackItem) float32
	decorate           func(p *ui.Painter, fp *framePacer, box ui.Rect, item metercore.TrackItem, color s.Color, still bool)
	decorateActive     ui.Reader[bool]
	decorateEpoch      ui.Reader[time.Time]
}

type usageCellEntry struct {
	index  int
	item   metercore.TrackItem
	color  s.Color
	layout metercore.TrackSegmentLayout
	unit   string
	kb     bool
}

type usageTrackProj struct {
	geomGen   uint64
	data      usageTrackData
	layouts   []metercore.TrackSegmentLayout
	prefixPct []float32
	keys      []string
	byKey     map[string]usageCellEntry
}

// trackGeomCache memoizes per-segment leading-gap projection in a single O(N)
// pass per geometry generation / scale / width instead of rescanning [0, i) on
// every segment Draw.
type trackGeomCache struct {
	geomGen    uint64
	scale      float32
	trackW     float32
	originX    float32
	needsLead  []bool
	cellRects  []metercore.Rect
	cellValid  []bool
	computedTo int
	stepCount  int // internal diagnostic counter for linear-complexity tests
}

func (g *trackGeomCache) resolve(
	proj usageTrackProj,
	index int,
	selfRect metercore.Rect,
	trackW, gap, scale float32,
) (box metercore.Rect, visible bool) {
	n := len(proj.data.items)
	if index < 0 || index >= n {
		return metercore.Rect{}, false
	}
	if g.geomGen != proj.geomGen || g.scale != scale || g.trackW != trackW || len(g.needsLead) != n {
		g.geomGen = proj.geomGen
		g.scale = scale
		g.trackW = trackW
		if cap(g.needsLead) < n {
			g.needsLead = make([]bool, n)
			g.cellRects = make([]metercore.Rect, n)
			g.cellValid = make([]bool, n)
		} else {
			g.needsLead = g.needsLead[:n]
			g.cellRects = g.cellRects[:n]
			g.cellValid = g.cellValid[:n]
			clear(g.needsLead)
			clear(g.cellValid)
		}
		g.computedTo = 0
		if trackW > 0 {
			g.originX = selfRect.X - trackW*proj.prefixPct[index]/100
		} else {
			g.originX = selfRect.X
		}
	} else if g.cellValid[index] && g.cellRects[index] != selfRect {
		if index < g.computedTo {
			g.computedTo = index
		}
	}
	g.cellRects[index] = selfRect
	g.cellValid[index] = true
	if index == 0 {
		if trackW > 0 {
			g.originX = selfRect.X - trackW*proj.prefixPct[0]/100
		} else {
			g.originX = selfRect.X
		}
		g.needsLead[0] = false
	}
	rail := selfRect
	if trackW > 0 && g.computedTo < index {
		for j := g.computedTo; j < index; j++ {
			g.stepCount++
			lj := proj.layouts[j]
			span := metercore.Rect{
				X: g.originX + trackW*proj.prefixPct[j]/100,
				Y: rail.Y,
				W: trackW * lj.WidthPercent / 100,
				H: rail.H,
			}
			if g.cellValid[j] {
				span = g.cellRects[j]
			}
			_, nextGap, _ := metercore.ResolveSegmentBox(rail, span, proj.data.items[j].Value, lj.RestAfter, gap, scale, g.needsLead[j])
			if j+1 < n {
				g.needsLead[j+1] = nextGap
			}
		}
		g.computedTo = index
	}
	needsLead := g.needsLead[index]
	g.stepCount++
	li := proj.layouts[index]
	box, nextGap, visible := metercore.ResolveSegmentBox(rail, selfRect, proj.data.items[index].Value, li.RestAfter, gap, scale, needsLead)
	if index+1 < n && index >= g.computedTo {
		g.needsLead[index+1] = nextGap
		g.computedTo = index + 1
	}
	return box, visible
}

func mountUsageTrack(
	c *ui.Context,
	alive *bool,
	dataReader ui.Reader[usageTrackData],
	ic *inspectionController,
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
	effectiveDisabled ui.Reader[bool],
	syncUnavailable func() bool,
	instantMemo ui.Reader[bool],
	cfg usageTrackConfig,
) ui.Element {
	dimFade := cfg.dimFade
	if dimFade <= 0 {
		dimFade = .72
	}
	trackDur := cfg.transitionDuration
	if trackDur <= 0 {
		trackDur = 350 * time.Millisecond
	}
	cellTrans := &ui.Transition{
		Position:  true,
		Width:     true,
		Animation: ui.Animation{Spring: ui.SpringOptions{Duration: trackDur}},
	}

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(cfg.height),
	).FocusGroup(ui.Horizontal | ui.Vertical)
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})

	var trackTransUntil time.Time
	trackDisWatcher := newSyncDisableWatcher(cfg.probe, alive, func() bool {
		return !trackTransUntil.IsZero() && c.Now().Before(trackTransUntil) && !instantMemo.Peek()
	}, func() {
		trackTransUntil = time.Time{}
	})
	ui.Watch(instantMemo.Get, func(inst, _ bool) {
		if *alive && inst {
			trackTransUntil = time.Time{}
			trackDisWatcher.Stop()
		}
	})
	trackWatchInit := false
	ui.WatchFunc(func() usageTrackData { return dataReader.Get() }, func(_, _ usageTrackData) {
		if !*alive {
			return
		}
		if !trackWatchInit {
			trackWatchInit = true
			return
		}
		if !instantMemo.Peek() && !syncUnavailable() {
			trackTransUntil = c.Now().Add(trackDur + 500*time.Millisecond)
			trackDisWatcher.Start()
		}
	}, nil)

	rootSize := root.Size()
	rootInView := root.InView(ui.InViewOptions{})
	var geomCache trackGeomCache
	var nextGeomGen uint64
	projMemo := ui.NewMemoFunc(func() usageTrackProj {
		nextGeomGen++
		d := dataReader.Get()
		railHasW := !cfg.watchWidth || rootSize.Get().Width > 0
		layouts := metercore.ProjectTrackLayout(nil, d.items, d.denominator, cfg.watchWidth, railHasW)
		keys := make([]string, len(d.items))
		prefixPct := make([]float32, len(d.items))
		byKey := make(map[string]usageCellEntry, len(d.items))
		var accumPct float32
		for i, it := range d.items {
			k := itemKeyString(it.Key)
			keys[i] = k
			accumPct += layouts[i].UnclaimedBeforePercent
			prefixPct[i] = accumPct
			accumPct += layouts[i].WidthPercent
			var col s.Color
			if i < len(d.colors) {
				col = d.colors[i]
			}
			byKey[k] = usageCellEntry{
				index:  i,
				item:   it,
				color:  col,
				layout: layouts[i],
				unit:   d.unit,
				kb:     d.keyboard,
			}
		}
		return usageTrackProj{
			geomGen:   nextGeomGen,
			data:      d,
			layouts:   layouts,
			prefixPct: prefixPct,
			keys:      keys,
			byKey:     byKey,
		}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string { return projMemo.Get().keys }, func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})

	type meterRoleKey struct {
		hasLabel bool
		hi       float64
	}
	roleMemo := ui.NewMemo(func() meterRoleKey {
		d := dataReader.Get()
		if d.label == "" {
			return meterRoleKey{}
		}
		return meterRoleKey{hasLabel: true, hi: max(d.denominator, d.used)}
	})

	root.Children(func() {
		capacityTrack(func() float32 { return cfg.height }, tokens).Children(func() {
			ui.For(keysMemo.Get, func(k string) string { return k }, func(k string) {
				entryMemo := ui.NewMemo(func() usageCellEntry {
					return projMemo.Get().byKey[k]
				})

				// Optional unclaimed-budget spacer anchoring a known reserve at the end.
				ui.Box().Style(
					s.NoShrink(true),
					s.Width(func() s.Length { return s.Percent(entryMemo.Get().layout.UnclaimedBeforePercent) }),
				).AccessHidden(true).Hidden(func() bool {
					return entryMemo.Get().layout.UnclaimedBeforePercent <= 0
				})

				cellAlive := true
				ui.OnCleanup(func() {
					cellAlive = false
					if e := entryMemo.Peek(); e.item.Key != (metercore.ItemKey{}) {
						ic.SetHovered(e.item.Key, false)
						ic.SetFocused(e.item.Key, false)
					}
				})

				fadeAnim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
				var curDimTarget float32
				var fp *framePacer
				cellDisWatcher := newSyncDisableWatcher(cfg.probe, &cellAlive, func() bool {
					if !ui.Untrack(fadeAnim.Settled) {
						return true
					}
					return fp != nil && fp.cancel != nil && !instantMemo.Peek()
				}, func() {
					snapAnimated(fadeAnim, curDimTarget)
					if fp != nil {
						fp.Cancel()
					}
				})
				ui.OnCleanup(fadeAnim.Stop)

				type dimIn struct {
					dim     bool
					instant bool
				}
				dimInit := false
				ui.Watch(func() dimIn {
					act := activeIdx.Get()
					idx := entryMemo.Get().index
					return dimIn{
						dim:     act >= 0 && idx != act,
						instant: instantMemo.Get(),
					}
				}, func(in, _ dimIn) {
					if !cellAlive || !*alive {
						return
					}
					target := float32(0)
					if in.dim {
						target = dimFade
					}
					curDimTarget = target
					instant := in.instant || syncUnavailable()
					if !dimInit || instant {
						dimInit = true
						snapAnimated(fadeAnim, target)
						return
					}
					if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
						fadeAnim.Animate(target, ui.Animation{Duration: usageHoverDuration})
						cellDisWatcher.Start()
					}
				})

				cell := ui.Row().Focusable().Role(ui.RoleToggleButton).
					Checked(func() bool { return ic.IsPinned(entryMemo.Get().item.Key) }).
					Label(func() string {
						e := entryMemo.Get()
						amt := e.item.AmountLabel
						if amt == "" {
							amt = metercore.FormatUsageQuantity(e.item.Value, e.unit)
						}
						return e.item.Label + ", " + amt
					}).
					AccessHidden(func() bool {
						e := entryMemo.Get()
						return !(e.kb && e.layout.Actionable)
					}).
					Disabled(func() bool { return entryMemo.Get().item.Value == 0 }).
					IgnoreInput(func() bool { return cfg.watchWidth && !entryMemo.Get().layout.Actionable }).
					DimDisabled(false).
					Style(
						s.Height(cfg.height),
						s.MinWidth(0),
						s.NoShrink(true),
						s.Padding(0),
						s.Cursor(s.CursorPointer),
						s.Width(func() s.Length { return s.Percent(entryMemo.Get().layout.WidthPercent) }),
						s.Dynamic(func() s.Attr {
							if instantMemo.Get() {
								return s.Attr{}
							}
							return ui.Animate(cellTrans)
						}),
						ui.LiveOpacity(func() float32 { return 1 - fadeAnim.Get() }),
					)
				ui.Watch(func() bool {
					e := entryMemo.Get()
					return e.kb && e.layout.Actionable
				}, func(stop, _ bool) {
					cell.TabStop(stop)
				})

				cell.OnHover(func(in bool) {
					if !cellAlive || !*alive {
						return
					}
					e := entryMemo.Peek()
					ic.SetHovered(e.item.Key, in)
				})
				cell.OnFocus(func(in bool) {
					if !cellAlive || !*alive {
						return
					}
					e := entryMemo.Peek()
					ic.SetFocused(e.item.Key, in)
				})

				bindGuardedClick(
					c,
					cell,
					&cellAlive,
					newVersionedOwner(func() metercore.ItemKey { return entryMemo.Get().item.Key }),
					func(_ metercore.ItemKey) bool { return entryMemo.Peek().item.Value > 0 },
					syncUnavailable,
					func(key metercore.ItemKey) {
						ic.Toggle(key)
					},
				)

				fp = newFramePacer(c, cell)
				var prefixInView ui.Reader[bool]
				if cfg.prefixShare != nil {
					prefixPctMemo := ui.NewMemo(func() float32 {
						if cfg.decorateActive != nil && !cfg.decorateActive.Get() {
							return 0
						}
						return cfg.prefixShare(entryMemo.Get().item)
					})
					cell.Children(func() {
						prefixBox := ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(0),
							s.Top(0),
							s.Height(s.Fill),
							s.Width(func() s.Length { return s.Percent(prefixPctMemo.Get() * 100) }),
						).PassThrough(true).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
							return prefixPctMemo.Get() <= 0
						})
						prefixInView = prefixBox.InView(ui.InViewOptions{})
					})
				}
				cellWatchInit := false
				ui.Watch(func() [6]any {
					var decAct bool
					var decEp time.Time
					var prefVis bool
					if cfg.decorateActive != nil {
						decAct = cfg.decorateActive.Get()
					}
					if cfg.decorateEpoch != nil {
						decEp = cfg.decorateEpoch.Get()
					}
					if prefixInView != nil {
						prefVis = prefixInView.Get()
					} else {
						prefVis = true
					}
					return [6]any{entryMemo.Get(), tokens.Get(), instantMemo.Get(), decAct, decEp, prefVis}
				}, func(cur, prev [6]any) {
					if !cellAlive || !*alive {
						return
					}
					decAct := cfg.decorateActive != nil && cfg.decorateActive.Peek()
					prefVis := prefixInView == nil || prefixInView.Peek()
					inst := instantMemo.Peek()
					if !decAct || inst || !prefVis {
						fp.Cancel()
						if ui.Untrack(fadeAnim.Settled) {
							cellDisWatcher.Stop()
						}
					}
					visualChanged := !cellWatchInit || cur[0] != prev[0] || cur[1] != prev[1] || cur[3] != prev[3] || cur[4] != prev[4]
					cellWatchInit = true
					if cell.Valid() && rootInView.Peek() && !c.WindowHidden().Peek() && (visualChanged || (decAct && prefVis && !inst)) {
						cell.Repaint()
					}
				})

				cell.Draw(func(p *ui.Painter, r ui.Rect) {
					proj := projMemo.Peek()
					e, ok := proj.byKey[k]
					if !ok {
						fp.Cancel()
						cellDisWatcher.Stop()
						return
					}
					box, visible := geomCache.resolve(proj, e.index, toCoreRect(r), rootSize.Peek().Width, cfg.gap, p.Scale())
					if !visible {
						fp.Cancel()
						if ui.Untrack(fadeAnim.Settled) {
							cellDisWatcher.Stop()
						}
						return
					}
					uiBox := fromCoreRect(box)
					if !paintutil.VisibleOverlap(uiBox, p.Visible()) {
						fp.Cancel()
						if ui.Untrack(fadeAnim.Settled) {
							cellDisWatcher.Stop()
						}
						return
					}
					tok := resolvePaintTokens(p.Theme(), tokens.Peek())
					col := resolvePainterColor(p, tok, e.color)
					surf := resolvePainterColor(p, tok, tok.Surface.Subtle)
					if e.item.Key.Kind == metercore.ItemReserve {
						usageReservePaint(p, uiBox, col, surf, 0)
					} else {
						p.Fill(uiBox, col, 0)
					}
					prefHidden := prefixInView != nil && !prefixInView.Peek()
					still := instantMemo.Peek() || p.Disabled() || effectiveDisabled.Peek() || p.ReduceMotion() || prefHidden || !paintutil.PaintActive(c, uiBox, p.Visible())
					if cfg.decorate != nil {
						cfg.decorate(p, fp, uiBox, e.item, col, still)
						if !still && cfg.decorateActive != nil && cfg.decorateActive.Peek() && fp.cancel != nil {
							cellDisWatcher.Start()
						} else if ui.Untrack(fadeAnim.Settled) {
							cellDisWatcher.Stop()
						}
					} else {
						fp.Cancel()
					}
				})
			})
		})

		// Separate RoleMeter overlay preserves actionable track segments in the accessibility tree.
		ui.DynamicOn(roleMemo.Get, func(rk meterRoleKey) {
			if !rk.hasLabel {
				return
			}
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Top(0),
				s.Width(s.Fill),
				s.Height(cfg.height),
			).PassThrough(true).IgnoreInput(true).
				Role(ui.RoleMeter).
				Range(0, rk.hi, func() float64 { return dataReader.Get().used }).
				Label(func() string { return dataReader.Get().label })
		})

		// Overage limit reference mark overlay canvas.
		overMark := ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.ZIndex(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Hidden(func() bool {
				d := dataReader.Get()
				return d.saturate || d.used <= d.limit || d.denominator <= 0
			})
		overMark.Draw(func(p *ui.Painter, r ui.Rect) {
			d := dataReader.Peek()
			if d.saturate || d.used <= d.limit || d.denominator <= 0 {
				return
			}
			tok := resolvePaintTokens(p.Theme(), tokens.Peek())
			ink := resolvePainterColor(p, tok, tok.Text.Primary)
			bg := resolvePainterColor(p, tok, tok.Surface.Canvas)
			capacityReference(p, r, d.limit/d.denominator, metercore.MarkHeight(cfg.height), bg, ink)
		})
		ui.Watch(func() [2]any { return [2]any{dataReader.Get().used, tokens.Get()} }, func(_, _ [2]any) {
			if *alive && overMark.Valid() {
				overMark.Repaint()
			}
		})
	})

	return root
}

const maxPatternSteps = 4096

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func isFiniteRect(r ui.Rect) bool {
	return isFinite64(float64(r.X)) && isFinite64(float64(r.Y)) &&
		isFinite64(float64(r.W)) && isFinite64(float64(r.H))
}

// clippedReserveHatchLines computes diagonal reserve hatch segments intersected
// with visible, preserving origin-anchored texture phase in float64 with a
// strictly bounded integer step loop. Extreme or non-finite inputs degrade
// cleanly to zero segments while leaving base fill and border intact.
func clippedReserveHatchLines(dst [][2][2]float32, r, visible ui.Rect) [][2][2]float32 {
	dst = dst[:0]
	if !isFiniteRect(r) || !isFiniteRect(visible) || r.W <= 0 || r.H <= 0 || visible.W <= 0 || visible.H <= 0 {
		return dst
	}
	left := float64(r.X) + 1
	right := float64(r.X) + float64(r.W) - 1
	top := float64(r.Y) + 1
	bottom := float64(r.Y) + float64(r.H) - 1
	height := bottom - top
	if !isFinite64(left) || !isFinite64(right) || !isFinite64(top) || !isFinite64(bottom) || !isFinite64(height) || height <= 0 || right <= left {
		return dst
	}
	visLeft := max(left, float64(visible.X))
	visRight := min(right, float64(visible.X)+float64(visible.W))
	visTop := max(top, float64(visible.Y))
	visBottom := min(bottom, float64(visible.Y)+float64(visible.H))
	if !isFinite64(visLeft) || !isFinite64(visRight) || !isFinite64(visTop) || !isFinite64(visBottom) || visRight <= visLeft || visBottom <= visTop {
		return dst
	}
	tMin := max(0.0, bottom-visBottom)
	tMax := min(height, bottom-visTop)
	if tMax <= tMin {
		return dst
	}
	const spacing = 5.0
	origin := left - height
	if !isFinite64(origin) {
		return dst
	}
	kStart := math.Floor((visLeft - tMax - origin) / spacing)
	if kStart < 0 {
		kStart = 0
	}
	kEnd := math.Ceil((visRight - tMin - origin) / spacing)
	if !isFinite64(kStart) || !isFinite64(kEnd) || kEnd < kStart || (kEnd-kStart) > maxPatternSteps {
		return dst
	}
	steps := int(kEnd - kStart)
	for step := 0; step <= steps; step++ {
		xk := origin + spacing*(kStart+float64(step))
		if xk >= right {
			break
		}
		from := max(tMin, visLeft-xk)
		to := min(tMax, visRight-xk)
		if to > from {
			x0, y0 := float32(xk+from), float32(bottom-from)
			x1, y1 := float32(xk+to), float32(bottom-to)
			if isFinite64(float64(x0)) && isFinite64(float64(y0)) && isFinite64(float64(x1)) && isFinite64(float64(y1)) {
				dst = append(dst, [2][2]float32{{x0, y0}, {x1, y1}})
			}
		}
	}
	return dst
}

// clippedThresholdDashes projects threshold row-divider dashes and end caps
// intersected with visible using a bounded integer step count in float64.
func clippedThresholdDashes(dst []ui.Rect, m metercore.WindowThresholdMarker, visible ui.Rect) []ui.Rect {
	dst = dst[:0]
	if !isFiniteRect(visible) || visible.W <= 0 || visible.H <= 0 {
		return dst
	}
	left, right, y := float64(m.Left), float64(m.Right), float64(m.Y)
	if !isFinite64(left) || !isFinite64(right) || !isFinite64(y) || right <= left {
		return dst
	}
	if y+1 <= float64(visible.Y) || y >= float64(visible.Y)+float64(visible.H) {
		return dst
	}
	visLeft := max(left, float64(visible.X))
	visRight := min(right, float64(visible.X)+float64(visible.W))
	if !isFinite64(visLeft) || !isFinite64(visRight) || visRight <= visLeft {
		return dst
	}
	const spacing = 5.0
	const dashW = 2.0
	kStart := math.Floor((visLeft - left - dashW) / spacing)
	if kStart < 0 {
		kStart = 0
	}
	kEnd := math.Ceil((visRight - left) / spacing)
	if isFinite64(kStart) && isFinite64(kEnd) && kEnd >= kStart && (kEnd-kStart) <= maxPatternSteps {
		steps := int(kEnd - kStart)
		for step := 0; step <= steps; step++ {
			x := left + spacing*(kStart+float64(step))
			if x >= right {
				break
			}
			x0 := max(visLeft, x)
			x1 := min(visRight, min(right, x+dashW))
			if x1 > x0 {
				dst = append(dst, ui.Rect{X: float32(x0), Y: m.Y, W: float32(x1 - x0), H: 1})
			}
		}
	}
	// Clipped start and end caps (4 DIP each).
	capW := min(4.0, right-left)
	if c0, c1 := max(visLeft, left), min(visRight, left+capW); c1 > c0 {
		dst = append(dst, ui.Rect{X: float32(c0), Y: m.Y, W: float32(c1 - c0), H: 1})
	}
	endStart := max(left, right-4.0)
	if c0, c1 := max(visLeft, endStart), min(visRight, endStart+capW); c1 > c0 {
		dst = append(dst, ui.Rect{X: float32(c0), Y: m.Y, W: float32(c1 - c0), H: 1})
	}
	return dst
}

// Reserved capacity is distinct from both consumed content and available space.
func usageReservePaint(p *ui.Painter, r ui.Rect, ink, surface s.Color, radius float32) {
	visible := p.Visible()
	if !paintutil.VisibleOverlap(r, visible) {
		return
	}
	p.Fill(r, ink.Mix(surface, .88), radius)
	p.Border(r, ink, 1/p.Scale(), radius)
	var stackBuf [32][2][2]float32
	for _, seg := range clippedReserveHatchLines(stackBuf[:0], r, visible) {
		p.StrokePolyline(seg[:], .7, ink)
	}
}

func mountUsageInteractiveLegend(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
	dataReader ui.Reader[usageTrackData],
	ic *inspectionController,
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
	syncUnavailable func() bool,
	instantMemo ui.Reader[bool],
) {
	type legEntry struct {
		index int
		item  metercore.TrackItem
		color s.Color
		unit  string
	}
	type legProj struct {
		keys  []string
		byKey map[string]legEntry
	}
	projMemo := ui.NewMemoFunc(func() legProj {
		d := dataReader.Get()
		keys := make([]string, len(d.items))
		byKey := make(map[string]legEntry, len(d.items))
		for i, it := range d.items {
			k := itemKeyString(it.Key)
			keys[i] = k
			var col s.Color
			if i < len(d.colors) {
				col = d.colors[i]
			}
			byKey[k] = legEntry{index: i, item: it, color: col, unit: d.unit}
		}
		return legProj{keys: keys, byKey: byKey}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string { return projMemo.Get().keys }, func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})

	legendRow := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceMicro),
	).FocusGroup(ui.Horizontal | ui.Vertical)
	legendRow.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})
	legendRow.Children(func() {
		ui.For(keysMemo.Get, func(k string) string { return k }, func(k string) {
			entryMemo := ui.NewMemo(func() legEntry { return projMemo.Get().byKey[k] })

			rowAlive := true
			ui.OnCleanup(func() {
				rowAlive = false
				if e := entryMemo.Peek(); e.item.Key != (metercore.ItemKey{}) {
					ic.SetHovered(e.item.Key, false)
					ic.SetFocused(e.item.Key, false)
				}
			})

			dimAnim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
			bgFadeAnim := ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration})
			rowDisWatcher := newSyncDisableWatcher(probe, &rowAlive, func() bool {
				return !ui.Untrack(dimAnim.Settled) || !ui.Untrack(bgFadeAnim.Settled)
			}, func() {
				snapAnimated(dimAnim, 0)
				snapAnimated(bgFadeAnim, 1)
			})
			ui.OnCleanup(func() {
				dimAnim.Stop()
				bgFadeAnim.Stop()
			})

			type animIn struct {
				dim     bool
				active  bool
				instant bool
			}
			animInit := false
			ui.Watch(func() animIn {
				act := activeIdx.Get()
				idx := entryMemo.Get().index
				return animIn{
					dim:     act >= 0 && idx != act,
					active:  idx == act,
					instant: instantMemo.Get(),
				}
			}, func(in, _ animIn) {
				if !rowAlive || !*alive {
					return
				}
				dimT := float32(0)
				if in.dim {
					dimT = .72
				}
				bgT := float32(1)
				if in.active {
					bgT = 0
				}
				instant := in.instant || syncUnavailable()
				if !animInit || instant {
					animInit = true
					snapAnimated(dimAnim, dimT)
					snapAnimated(bgFadeAnim, bgT)
					return
				}
				moving := false
				if dimAnim.Target() != dimT || (ui.Untrack(dimAnim.Settled) && dimAnim.Peek() != dimT) {
					dimAnim.Animate(dimT, ui.Animation{Duration: usageHoverDuration})
					moving = true
				}
				if bgFadeAnim.Target() != bgT || (ui.Untrack(bgFadeAnim.Settled) && bgFadeAnim.Peek() != bgT) {
					bgFadeAnim.Animate(bgT, ui.Animation{Duration: usageHoverDuration})
					moving = true
				}
				if moving {
					rowDisWatcher.Start()
				}
			})

			b := ui.Column().Focusable().Role(ui.RoleToggleButton).
				Checked(func() bool { return ic.IsPinned(entryMemo.Get().item.Key) }).
				Label(func() string {
					e := entryMemo.Get()
					return e.item.Label + ", " + metercore.FormatUsageQuantity(e.item.Value, e.unit)
				}).
				Style(
					s.Align(s.Stretch),
					s.Justify(s.Start),
					s.MinWidth(0),
					s.Basis(100),
					s.Grow(1),
					s.Shrink(1),
					s.Padding(0),
					s.Cursor(s.CursorPointer),
					s.Radius(func() float32 { return tokens.Get().Radius.Control }),
					ui.LiveOpacity(func() float32 { return 1 - dimAnim.Get() }),
				)

			b.OnHover(func(in bool) {
				if rowAlive && *alive {
					ic.SetHovered(entryMemo.Peek().item.Key, in)
				}
			})
			b.OnFocus(func(in bool) {
				if rowAlive && *alive {
					ic.SetFocused(entryMemo.Peek().item.Key, in)
				}
			})

			bindGuardedClick(
				c,
				b,
				&rowAlive,
				newVersionedOwner(func() metercore.ItemKey { return entryMemo.Get().item.Key }),
				func(_ metercore.ItemKey) bool { return true },
				syncUnavailable,
				func(key metercore.ItemKey) {
					ic.Toggle(key)
				},
			)

			b.Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.Surface.Hover))
					}),
					ui.LiveOpacity(func() float32 { return 1 - bgFadeAnim.Get() }),
				).AccessHidden(true)

				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(6, 8),
					s.Gap(theme.SpaceMicro),
					s.MinWidth(0),
					s.ZIndex(1),
				).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Align(s.Center),
						s.Gap(theme.SpaceInline),
					).Children(func() {
						ui.Box().Style(
							s.Width(7),
							s.Height(7),
							s.NoShrink(true),
							s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
							s.Background(func() s.Color { return entryMemo.Get().color }),
						)
						ui.Text(func() string { return entryMemo.Get().item.Label }).Style(
							s.MinWidth(0),
							s.Grow(1),
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
							}),
						)
					})
					ui.Text(func() string {
						e := entryMemo.Get()
						return metercore.FormatUsageQuantity(e.item.Value, e.unit)
					}).Style(
						s.MinWidth(0),
						s.FontFeatures("tnum"),
						s.FontWeight(s.Medium),
						s.FontSize(func() float32 { return tokens.Get().Typography.Body }),
					)
				})
			})
		})
	})
}

func mountUsageInspectionHeadline(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
	readUsed func() float64,
	readLimit func() float64,
	readUnit func() string,
	dataReader ui.Reader[usageTrackData],
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
	instantMemo ui.Reader[bool],
) {
	headlineMemo := ui.NewMemo(func() struct {
		val     float64
		numText string
		caption string
	} {
		used := readUsed()
		limit := readLimit()
		unit := readUnit()
		loc := i18n.ResolveLocaleIn(c)
		val := used
		capStr := i18n.TextFor(loc, "usageTotalCaption", map[string]any{
			"limit":   metercore.FormatUsageQuantity(limit, unit),
			"percent": fmt.Sprintf("%.1f%%", used/limit*100),
		})
		act := activeIdx.Get()
		d := dataReader.Get()
		if act >= 0 && act < len(d.items) {
			it := d.items[act]
			val = it.Value
			capStr = i18n.TextFor(loc, "usageCategoryCaption", map[string]any{
				"label":   it.Label,
				"percent": fmt.Sprintf("%.1f%%", val/limit*100),
			})
		}
		return struct {
			val     float64
			numText string
			caption string
		}{val: val, numText: metercore.FormatUsageNumber(val), caption: capStr}
	})

	var rollUntil time.Time
	hlDisWatcher := newSyncDisableWatcher(probe, alive, func() bool {
		return !rollUntil.IsZero() && c.Now().Before(rollUntil) && !instantMemo.Peek()
	}, func() {
		rollUntil = time.Time{}
	})
	ui.Watch(instantMemo.Get, func(inst, _ bool) {
		if *alive && inst {
			rollUntil = time.Time{}
			hlDisWatcher.Stop()
		}
	})
	hlWatchInit := false
	ui.Watch(func() float64 { return headlineMemo.Get().val }, func(_, _ float64) {
		if !*alive {
			return
		}
		if !hlWatchInit {
			hlWatchInit = true
			return
		}
		if !instantMemo.Peek() {
			rollUntil = c.Now().Add(motion.SpringNumericMetric.Duration + 400*time.Millisecond)
			hlDisWatcher.Start()
		}
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Baseline),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		metricText(
			func() string { return headlineMemo.Get().numText },
			func() float64 { return headlineMemo.Get().val },
			instantMemo.Get,
		).Style(
			s.FontWeight(s.Semibold),
			s.NoShrink(true),
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		)

		ui.Text(readUnit).Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		).Hidden(func() bool { return readUnit() == "" })

		ui.Text(func() string { return headlineMemo.Get().caption }).Style(
			s.MinWidth(0),
			s.Grow(1),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
	})
}
