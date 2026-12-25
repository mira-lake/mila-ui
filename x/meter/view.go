package meter

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	unavailable        func() bool
	prefixShare        func(metercore.TrackItem) float32
	decorate           func(p *ui.Painter, fp *mount.FramePacer, box ui.Rect, item metercore.TrackItem, color s.Color, still bool)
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
	data      *usageTrackData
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
	rtl        bool
	originX    float32
	needsLead  []bool
	cellRects  []metercore.Rect
	cellValid  []bool
	computedTo int
	stepCount  int // internal diagnostic counter for linear-complexity tests
}

func (g *trackGeomCache) resolve(
	proj *usageTrackProj,
	index int,
	selfRect metercore.Rect,
	trackW, gap, scale float32,
) (box metercore.Rect, visible bool) {
	return g.resolveDir(proj, index, selfRect, trackW, gap, scale, false)
}

func (g *trackGeomCache) resolveDir(
	proj *usageTrackProj,
	index int,
	selfRect metercore.Rect,
	trackW, gap, scale float32,
	rtl bool,
) (box metercore.Rect, visible bool) {
	n := len(proj.data.items)
	if index < 0 || index >= n {
		return metercore.Rect{}, false
	}
	if g.geomGen != proj.geomGen || g.scale != scale || g.trackW != trackW || g.rtl != rtl || len(g.needsLead) != n {
		g.geomGen = proj.geomGen
		g.scale = scale
		g.trackW = trackW
		g.rtl = rtl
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
		if rtl {
			if trackW > 0 {
				g.originX = selfRect.X + selfRect.W + trackW*proj.prefixPct[index]/100
			} else {
				g.originX = selfRect.X + selfRect.W
			}
		} else if trackW > 0 {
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
		if rtl {
			if trackW > 0 {
				g.originX = selfRect.X + selfRect.W + trackW*proj.prefixPct[0]/100
			} else {
				g.originX = selfRect.X + selfRect.W
			}
		} else if trackW > 0 {
			g.originX = selfRect.X - trackW*proj.prefixPct[0]/100
		} else {
			g.originX = selfRect.X
		}
		g.needsLead[0] = false
	}
	var axis float32
	if rtl {
		effScale := scale
		if !metercore.FinitePositive32(effScale) {
			effScale = 1
		}
		axis = float32(math.Round(float64(g.originX*effScale))) / effScale
	}
	mirror := func(r metercore.Rect) metercore.Rect {
		return metercore.Rect{X: axis - (r.X + r.W), Y: r.Y, W: r.W, H: r.H}
	}
	rail := selfRect
	if rtl {
		rail = mirror(rail)
	}
	if trackW > 0 && g.computedTo < index {
		for j := g.computedTo; j < index; j++ {
			g.stepCount++
			lj := proj.layouts[j]
			w := trackW * lj.WidthPercent / 100
			x := g.originX + trackW*proj.prefixPct[j]/100
			if rtl {
				x = g.originX - trackW*proj.prefixPct[j]/100 - w
			}
			span := metercore.Rect{
				X: x,
				Y: selfRect.Y,
				W: w,
				H: selfRect.H,
			}
			if g.cellValid[j] {
				span = g.cellRects[j]
			}
			if rtl {
				span = mirror(span)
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
	curRect := selfRect
	if rtl {
		curRect = mirror(curRect)
	}
	var nextGap bool
	box, nextGap, visible = metercore.ResolveSegmentBox(rail, curRect, proj.data.items[index].Value, li.RestAfter, gap, scale, needsLead)
	if rtl && visible {
		box = mirror(box)
	}
	if index+1 < n && index >= g.computedTo {
		g.needsLead[index+1] = nextGap
		g.computedTo = index + 1
	}
	return box, visible
}

func mountUsageTrack(
	c *ui.Context,
	alive *bool,
	dataReader ui.Reader[*usageTrackData],
	ic *inspectionController,
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
	avail hostAvailability,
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
	syncUnavail := avail.unavailable
	inputUnavail := avail.inputUnavailable
	if cfg.unavailable != nil {
		syncUnavail = cfg.unavailable
		inputUnavail = cfg.unavailable
	}

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(cfg.height),
	).FocusGroup(ui.Horizontal | ui.Vertical)
	root.OnKey(ic.escape(inputUnavail))
	rtl := mount.WatchRTL(c, root)

	rootSize := root.Size()
	rootInView := root.InView(ui.InViewOptions{})
	var geomCache trackGeomCache
	var nextGeomGen uint64
	projMemo := ui.NewMemoFunc(func() *usageTrackProj {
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
		return &usageTrackProj{
			geomGen:   nextGeomGen,
			data:      d,
			layouts:   layouts,
			prefixPct: prefixPct,
			keys:      keys,
			byKey:     byKey,
		}
	}, nil)

	root.Children(func() {
		rail := capacityTrack(cfg.height, tokens, nil)
		springs := newTrackSprings(rail, trackDur)
		rail.Children(func() {
			forMeterRows(func() []string { return projMemo.Get().keys }, func(k string) {
				entryMemo := ui.NewMemoFunc(func() *usageCellEntry {
					e := projMemo.Get().byKey[k]
					return &e
				}, func(a, b *usageCellEntry) bool { return *a == *b })

				// Optional unclaimed-budget spacer anchoring a known reserve at the end.
				ui.Box().Style(
					s.NoShrink(true),
					s.Width(func() s.Length { return s.Percent(entryMemo.Get().layout.UnclaimedBeforePercent) }),
				).AccessHidden(true).Hidden(func() bool {
					return entryMemo.Get().layout.UnclaimedBeforePercent <= 0
				})

				key := entryMemo.Peek().item.Key
				cellAlive := true
				ui.OnCleanup(func() {
					cellAlive = false
					ic.SetHovered(key, false)
					ic.SetFocused(key, false)
				})

				fadeAnim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
				ui.OnCleanup(fadeAnim.Stop)

				dimInit := false
				readers.WatchUint64(func() uint64 {
					act := activeIdx.Get()
					idx := entryMemo.Get().index
					var bits uint64
					if act >= 0 && idx != act {
						bits |= 1 << 0
					}
					if avail.instant.Get() {
						bits |= 1 << 1
					}
					return bits
				}, func(bits, _ uint64) {
					if !cellAlive || !*alive {
						return
					}
					target := float32(0)
					if bits&(1<<0) != 0 {
						target = dimFade
					}
					instant := bits&(1<<1) != 0 || syncUnavail()
					if !dimInit || instant {
						dimInit = true
						paintutil.Snap(fadeAnim, target)
						return
					}
					if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
						fadeAnim.Animate(target, ui.Animation{Duration: usageHoverDuration})
					}
				})

				cell := ui.Row().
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
						ui.LiveOpacity(func() float32 { return 1 - fadeAnim.Get() }),
					)
				pose := springs.bind(cell, k, projMemo, rootSize, avail.instant)
				ui.Watch(func() bool {
					e := entryMemo.Get()
					return e.kb && e.layout.Actionable
				}, func(stop, _ bool) {
					cell.TabStop(stop)
				})

				ic.bindToggle(cell, &cellAlive, key, func() bool {
					return entryMemo.Peek().item.Value > 0
				}, inputUnavail)

				fp := mount.NewFramePacer(c, cell)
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
							// Compaction paints from the segment's physical left edge.
							s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
							s.Height(s.Fill),
							s.Width(func() s.Length { return s.Percent(prefixPctMemo.Get() * 100) }),
						).PassThrough(true).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
							return prefixPctMemo.Get() <= 0
						})
						prefixInView = prefixBox.InView(ui.InViewOptions{})
					})
				}

				type cellWatchSnap struct {
					index        int
					key          metercore.ItemKey
					label        string
					valueBits    uint64
					amountLabel  string
					colorSlot    int
					sourceIndex  int
					color        s.Color
					widthBits    uint32
					unclaimedBit uint32
					actionable   bool
					restBits     uint64
					unit         string
					kb           bool
					stamp        uint64
					instant      bool
					reduced      bool
					decAct       bool
					decEp        time.Time
					prefVis      bool
					rtl          bool
				}
				var (
					cellWatchInit bool
					prevSnap      cellWatchSnap
				)
				readers.WatchAny(func() any {
					ent := *entryMemo.Get()
					decAct := cfg.decorateActive != nil && cfg.decorateActive.Get()
					var decEp time.Time
					if cfg.decorateEpoch != nil {
						decEp = cfg.decorateEpoch.Get()
					}
					prefVis := true
					if prefixInView != nil {
						prefVis = prefixInView.Get()
					}
					return cellWatchSnap{
						index:        ent.index,
						key:          ent.item.Key,
						label:        ent.item.Label,
						valueBits:    normFloat64(ent.item.Value),
						amountLabel:  ent.item.AmountLabel,
						colorSlot:    ent.item.ColorSlot,
						sourceIndex:  ent.item.SourceIndex,
						color:        ent.color,
						widthBits:    normFloat32(ent.layout.WidthPercent),
						unclaimedBit: normFloat32(ent.layout.UnclaimedBeforePercent),
						actionable:   ent.layout.Actionable,
						restBits:     normFloat64(ent.layout.RestAfter),
						unit:         ent.unit,
						kb:           ent.kb,
						stamp:        paintutil.TokenStamp(tokens.Get()),
						instant:      avail.instant.Get(),
						reduced:      avail.reduced.Get(),
						decAct:       decAct,
						decEp:        decEp,
						prefVis:      prefVis,
						rtl:          rtl.Get(),
					}
				}, func(nextRaw, _ any) {
					if !cellAlive || !*alive {
						return
					}
					next := nextRaw.(cellWatchSnap)
					decAct, prefVis, inst, red := next.decAct, next.prefVis, next.instant, next.reduced
					if !decAct || inst || !prefVis {
						fp.Cancel()
					}
					wasInit := cellWatchInit
					nextVis := next
					nextVis.instant, nextVis.reduced, nextVis.prefVis = false, false, false
					prevVis := prevSnap
					prevVis.instant, prevVis.reduced, prevVis.prefVis = false, false, false
					visualChanged := !wasInit || nextVis != prevVis
					resumed := wasInit && decAct && prefVis && !inst && (prevSnap.instant || !prevSnap.prefVis)
					reducedToggled := wasInit && decAct && prefVis && red != prevSnap.reduced && !avail.syncDis()
					prevSnap = next
					cellWatchInit = true
					if wasInit && cell.Valid() && rootInView.Peek() && !c.WindowHidden().Peek() && (visualChanged || resumed || reducedToggled) {
						cell.Repaint()
					}
				})

				drawSegment := func(p *ui.Painter, r ui.Rect) {
					proj := projMemo.Peek()
					e, ok := proj.byKey[k]
					if !ok {
						fp.Cancel()
						return
					}
					box, visible := geomCache.resolveDir(proj, e.index, toCoreRect(r), rootSize.Peek().Width, cfg.gap, p.Scale(), rtl.Peek())
					if !visible {
						fp.Cancel()
						return
					}
					uiBox := fromCoreRect(box)
					if !paintutil.VisibleOverlap(uiBox, p.Visible()) {
						fp.Cancel()
						return
					}
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					col := paintutil.PainterColor(p, tok, e.color)
					surf := paintutil.PainterColor(p, tok, tok.Surface.Subtle)
					if e.item.Key.Kind == metercore.ItemReserve {
						usageReservePaint(p, uiBox, col, surf, 0)
					} else {
						p.Fill(uiBox, col, 0)
					}
					prefHidden := prefixInView != nil && !prefixInView.Peek()
					still := avail.instant.Peek() || p.Disabled() || avail.syncDis() || p.ReduceMotion() || prefHidden || !paintutil.PaintActive(c, uiBox, p.Visible())
					if cfg.decorate != nil {
						cfg.decorate(p, fp, uiBox, e.item, col, still)
					} else {
						fp.Cancel()
					}
				}
				cell.Draw(func(p *ui.Painter, r ui.Rect) {
					paintTrackSegment(p, r, pose.Peek(), drawSegment)
				})
			})
		})

		// Separate RoleMeter overlay preserves actionable track segments in the accessibility tree.
		ui.Show(func() bool { return dataReader.Get().label != "" }, func() {
			paintutil.MeterSemantics(func() paintutil.MeterReading {
				_ = c.Locale()
				d := dataReader.Get()
				return paintutil.MeterReading{
					Known: true,
					Min:   0,
					Max:   max(d.denominator, d.used),
					Value: d.used,
					Label: d.label,
				}
			})
		})

		// Overage limit reference mark overlay canvas.
		overMark := ui.Box().Style(paintutil.OverlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Hidden(func() bool {
				d := dataReader.Get()
				return d.saturate || d.used <= d.limit || d.denominator <= 0
			})
		overMark.Draw(func(p *ui.Painter, r ui.Rect) {
			d := dataReader.Peek()
			if d.saturate || d.used <= d.limit || d.denominator <= 0 {
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			ink := paintutil.PainterColor(p, tok, tok.Text.Primary)
			bg := paintutil.PainterColor(p, tok, tok.Surface.Canvas)
			share := d.limit / d.denominator
			if rtl.Peek() {
				share = 1 - share
			}
			capacityReference(p, r, share, metercore.MarkHeight(cfg.height), bg, ink)
		})
		type overMarkSnap struct {
			usedBits  uint64
			limitBits uint64
			denomBits uint64
			stamp     uint64
			rtl       bool
		}
		paintutil.RepaintOn(func() any {
			d := dataReader.Get()
			return overMarkSnap{
				usedBits:  normFloat64(d.used),
				limitBits: normFloat64(d.limit),
				denomBits: normFloat64(d.denominator),
				stamp:     paintutil.TokenStamp(tokens.Get()),
				rtl:       rtl.Get(),
			}
		}, overMark)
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
	return clippedHatchLines(dst, r, visible, 5)
}

func clippedHatchLines(dst [][2][2]float32, r, visible ui.Rect, spacing float64) [][2][2]float32 {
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

type usageHeadlineSnap struct {
	val     float64
	numText string
	caption string
}

func mountUsageInspectionHeadline(
	c *ui.Context,
	readUsed func() float64,
	readLimit func() float64,
	unitProp prop.Text,
	dataReader ui.Reader[*usageTrackData],
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
) {
	headlineMemo := ui.NewMemo(func() usageHeadlineSnap {
		used := readUsed()
		limit := readLimit()
		unit := prop.ReadText(unitProp)
		loc := i18n.ResolveLocaleIn(c)
		val := used
		capStr := i18n.TextFor(loc, "usageTotalCaption", map[string]any{
			"limit":   metercore.FormatUsageQuantity(limit, unit),
			"percent": fmt.Sprintf("%.1f%%", used/limit*100),
		})
		act := activeIdx.Get()
		d := dataReader.Get()
		if d != nil && act >= 0 && act < len(d.items) {
			it := d.items[act]
			val = it.Value
			capStr = i18n.TextFor(loc, "usageCategoryCaption", map[string]any{
				"label":   it.Label,
				"percent": fmt.Sprintf("%.1f%%", val/limit*100),
			})
		}
		return usageHeadlineSnap{val: val, numText: metercore.FormatUsageNumber(val), caption: capStr}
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
		).Style(
			s.FontWeight(s.Semibold),
			s.NoShrink(true),
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		)

		if unitProp != nil {
			ui.Text(unitProp).Style(
				s.NoShrink(true),
				paintutil.Caption(tokens),
			).Hidden(func() bool { return unitProp() == "" })
		}

		ui.Text(func() string { return headlineMemo.Get().caption }).Style(
			s.MinWidth(0),
			s.Grow(1),
			s.SingleLine(true),
			paintutil.Caption(tokens),
		)
	})
}
