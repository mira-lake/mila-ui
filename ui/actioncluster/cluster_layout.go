package actioncluster

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	clusterEdgeMargin     = float64(theme.SpaceControl)
	clusterHoverPad       = float64(theme.SpaceTight + theme.SpaceMicro)
	shortcutBadgeDiameter = float32(18)
	bridgeReachMultiplier = 1.48
)

type clusterLayoutSnap struct {
	resolved       clustercore.ResolvedLayout
	anchorCenter   clustercore.Point
	settledTrigger clustercore.Circle
	settledItems   []clustercore.Circle
	trigDiam       float32
	itemDiam       float32
	iconSize       float32
	trigR          float64
	itemR          float64
	isLine         bool
	maxBridgeDist  float64
	winW, winH     float64
}

func (lay *clusterLayoutSnap) placedCount() int {
	return min(lay.resolved.Placed, len(lay.resolved.Centers), len(lay.resolved.Offsets))
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func isFiniteCircle(c clustercore.Circle) bool {
	return isFinite64(c.CX) && isFinite64(c.CY) && isFinite64(c.R)
}

func validRect(r ui.Rect) bool {
	return isFinite32(r.X) && isFinite32(r.Y) && isFinite32(r.W) && isFinite32(r.H) && r.W > 0 && r.H > 0
}

func axisSpan(view, radius, margin float64) float64 {
	lo, hi := margin+radius, view-margin-radius
	if !isFinite64(lo) || !isFinite64(hi) || hi <= lo {
		return 0
	}
	return hi - lo
}

// viewportItemCap returns a conservative upper bound on the number of items
// that can physically fit in winSize without overlapping (and preserving
// directional layout selection), or 0 when viewport bounds are not active.
func viewportItemCap(winSize ui.Reader[ui.Size], sz Size) *ui.Memo[int] {
	itemR := float64(sz.ItemDiameter()) * 0.5
	step := 2*itemR + sz.defaultGap()
	return ui.NewMemo(func() int {
		ws := winSize.Get()
		vw, vh := float64(ws.Width), float64(ws.Height)
		if !isFinite64(vw) || !isFinite64(vh) || vw <= 0 || vh <= 0 {
			return 0
		}
		spanX := axisSpan(vw, itemR, clusterEdgeMargin)
		spanY := axisSpan(vh, itemR, clusterEdgeMargin)
		// Disjoint discs of diameter step inside the expanded rectangle
		// (spanX+step) x (spanY+step) cannot exceed the rectangle-to-disc area ratio.
		areaBound := int(math.Floor(((spanX+step)*(spanY+step))/(0.785*step*step))) + 4
		dirBound := int(math.Ceil(3.5*max(vw, vh)/step)) + 4
		return max(areaBound, dirBound)
	})
}

type clusterLayout struct {
	anchor            *clusterAnchor
	items             *ui.Memo[*preparedItems]
	snap              *ui.Memo[*clusterLayoutSnap]
	placedIDs         *ui.Memo[[]string]
	placedShortcutIDs *ui.Memo[[]string]
}

func newClusterLayout(ctrl *clusterControl, o Options) *clusterLayout {
	st := &ctrl.st
	winSize := ui.Current().Size()
	sz := o.Size
	trigDiam := sz.TriggerDiameter()
	itemDiam := sz.ItemDiameter()
	iconSize := sz.IconSize()
	trigR := float64(trigDiam) * 0.5
	itemR := float64(itemDiam) * 0.5
	requested := o.Layout.core()
	orbit := float64(o.Orbit)
	if math.IsNaN(orbit) || math.IsInf(orbit, 0) || orbit < 0 {
		orbit = 0
	}
	gap := sz.defaultGap()

	l := &clusterLayout{anchor: &ctrl.anchor, items: ctrl.items}
	l.snap = ui.NewMemoFunc(func() *clusterLayoutSnap {
		items := l.items.Get().items
		bounds := l.anchor.readBounds()
		if !validRect(bounds) {
			bounds = st.lastAnchor
		}
		ws := winSize.Get()
		winW, winH := ws.Width, ws.Height
		if !isFinite32(winW) || winW <= 0 {
			winW = bounds.X + bounds.W + 160
		}
		if !isFinite32(winH) || winH <= 0 {
			winH = bounds.Y + bounds.H + 160
		}
		if !isFinite32(winW) || winW <= 0 {
			winW = 0
		}
		if !isFinite32(winH) || winH <= 0 {
			winH = 0
		}

		anchorCenter := clustercore.Point{
			X: float64(bounds.X) + float64(bounds.W)*0.5,
			Y: float64(bounds.Y) + float64(bounds.H)*0.5,
		}
		spec := clustercore.LayoutSpec{
			Requested:     requested,
			Count:         len(items),
			TriggerRadius: trigR,
			ItemRadius:    itemR,
			Orbit:         orbit,
			Gap:           gap,
			AnchorCenter:  anchorCenter,
			ViewportW:     float64(winW),
			ViewportH:     float64(winH),
			EdgeMargin:    clusterEdgeMargin,
		}
		if st.layoutSpec != spec {
			st.layout = clustercore.ResolveLayout(spec)
			st.layoutSpec = spec
		}
		resolved := st.layout
		isLine := resolved.Kind.IsLine()
		maxBridgeDist := (trigR + itemR) * bridgeReachMultiplier
		// Ensure bridges detach cleanly before droplets reach their settled rest
		// positions across every size and layout (especially compact straight lines).
		if isLine {
			settledStep := 2*itemR + gap
			if limit := settledStep * 0.94; limit < maxBridgeDist {
				maxBridgeDist = limit
			}
		} else if resolved.Orbit > 0 {
			if limit := resolved.Orbit * 0.88; limit < maxBridgeDist {
				maxBridgeDist = limit
			}
		}
		placed := min(resolved.Placed, len(resolved.Centers), len(resolved.Offsets))
		settledTrigger := clustercore.Circle{CX: anchorCenter.X, CY: anchorCenter.Y, R: trigR}
		settledItems := make([]clustercore.Circle, placed)
		for i := range placed {
			c := resolved.Centers[i]
			settledItems[i] = clustercore.Circle{CX: c.X, CY: c.Y, R: itemR}
		}
		st.updateCorridor(anchorCenter, trigR, itemR, resolved.Centers[:placed], isLine)
		return &clusterLayoutSnap{
			resolved:       resolved,
			anchorCenter:   anchorCenter,
			settledTrigger: settledTrigger,
			settledItems:   settledItems,
			trigDiam:       trigDiam,
			itemDiam:       itemDiam,
			iconSize:       iconSize,
			trigR:          trigR,
			itemR:          itemR,
			isLine:         isLine,
			maxBridgeDist:  maxBridgeDist,
			winW:           float64(winW),
			winH:           float64(winH),
		}
	}, func(a, b *clusterLayoutSnap) bool {
		return a.anchorCenter == b.anchorCenter &&
			a.trigDiam == b.trigDiam &&
			a.itemDiam == b.itemDiam &&
			a.iconSize == b.iconSize &&
			a.isLine == b.isLine &&
			a.maxBridgeDist == b.maxBridgeDist &&
			a.winW == b.winW &&
			a.winH == b.winH &&
			a.resolved.Kind == b.resolved.Kind &&
			a.resolved.Orbit == b.resolved.Orbit &&
			a.resolved.Placed == b.resolved.Placed &&
			slices.Equal(a.resolved.Centers, b.resolved.Centers)
	})
	l.placedIDs = ui.NewMemoFunc(func() []string {
		ids := l.items.Get().ids
		placed := l.snap.Get().placedCount()
		return ids[:min(placed, len(ids))]
	}, slices.Equal)
	l.placedShortcutIDs = ui.NewMemoFunc(func() []string {
		prepared := l.items.Get()
		if !prepared.hasShortcuts {
			return nil
		}
		placed := min(l.snap.Get().placedCount(), len(prepared.items))
		var out []string
		for i := range placed {
			if prepared.items[i].hasShortcut {
				out = append(out, prepared.items[i].key)
			}
		}
		return out
	}, slices.Equal)
	return l
}

func (l *clusterLayout) placedIDsPeek() []string {
	ids := l.items.Peek().ids
	placed := l.snap.Peek().placedCount()
	return ids[:min(placed, len(ids))]
}

// Shadows and hit targets use the same window coordinates. An item can
// move to a new index even if the resolved geometry hasn't changed.
func (l *clusterLayout) triggerCircle() s.Attr {
	return s.Of(
		s.Position(s.Absolute),
		s.Left(func() s.Length {
			lay := l.snap.Get()
			return s.Px(float32(lay.anchorCenter.X - lay.trigR))
		}),
		s.Top(func() s.Length {
			lay := l.snap.Get()
			return s.Px(float32(lay.anchorCenter.Y - lay.trigR))
		}),
		s.Size(func() s.Length { return s.Px(l.snap.Get().trigDiam) }),
		s.Radius(theme.RadiusPill),
	)
}

func (l *clusterLayout) itemOrigin(key string) ui.Point {
	lay := l.snap.Get()
	i, ok := l.items.Get().index[key]
	if !ok || i >= lay.placedCount() {
		return ui.Point{}
	}
	center := lay.resolved.Centers[i]
	return ui.Point{X: float32(center.X - lay.itemR), Y: float32(center.Y - lay.itemR)}
}

func (l *clusterLayout) itemCircle(key string) s.Attr {
	return s.Of(
		s.Position(s.Absolute),
		s.Left(func() s.Length { return s.Px(l.itemOrigin(key).X) }),
		s.Top(func() s.Length { return s.Px(l.itemOrigin(key).Y) }),
		s.Size(func() s.Length { return s.Px(l.snap.Get().itemDiam) }),
		s.Radius(theme.RadiusPill),
	)
}

func (l *clusterLayout) shortcutBadgeOrigin(key string, rtl bool) ui.Point {
	lay := l.snap.Get()
	prepared := l.items.Get()
	idx, ri, ok := prepared.lookup(key)
	if !ok || idx >= len(lay.resolved.Centers) {
		return ui.Point{}
	}
	center := lay.resolved.Centers[idx]
	hasStatus := ri.item.Status != StatusNone
	badgeR := float64(shortcutBadgeDiameter) * 0.5
	ox := lay.itemR - float64(shortcutBadgeDiameter)*0.22
	oy := lay.itemR - float64(shortcutBadgeDiameter)*0.26

	// Prefer the standard top-right corner when it clears neighboring circles
	// and stays inside the viewport; otherwise pick the clearest outward corner.
	// Reserve the lower trailing corner for the status dot.
	statusCorner := 2
	if rtl {
		statusCorner = 3
	}
	candidates := [4]clustercore.Point{
		{X: center.X + ox, Y: center.Y - oy}, // top-right (default)
		{X: center.X - ox, Y: center.Y - oy}, // top-left
		{X: center.X + ox, Y: center.Y + oy}, // bottom-right
		{X: center.X - ox, Y: center.Y + oy}, // bottom-left
	}
	const safeClearance = 6.0
	placed := lay.placedCount()
	clearanceOf := func(p clustercore.Point) (minGap float64, inView bool) {
		inView = p.X-badgeR >= 0 && p.Y-badgeR >= 0 &&
			(lay.winW <= 0 || p.X+badgeR <= lay.winW) &&
			(lay.winH <= 0 || p.Y+badgeR <= lay.winH)
		minGap = math.Hypot(p.X-lay.anchorCenter.X, p.Y-lay.anchorCenter.Y) - (badgeR + lay.trigR)
		for j, other := range lay.resolved.Centers[:placed] {
			if j == idx {
				continue
			}
			gap := math.Hypot(p.X-other.X, p.Y-other.Y) - (badgeR + lay.itemR)
			if gap < minGap {
				minGap = gap
			}
		}
		return minGap, inView
	}

	best := candidates[0]
	bestGap, bestIn := clearanceOf(best)
	if !bestIn || bestGap < safeClearance {
		bestOutward := math.Hypot(best.X-lay.anchorCenter.X, best.Y-lay.anchorCenter.Y)
		for ci := 1; ci < len(candidates); ci++ {
			if hasStatus && ci == statusCorner {
				continue
			}
			cand := candidates[ci]
			gap, inView := clearanceOf(cand)
			outward := math.Hypot(cand.X-lay.anchorCenter.X, cand.Y-lay.anchorCenter.Y)
			if (inView && !bestIn) ||
				(inView == bestIn && (gap > bestGap+0.5 || (math.Abs(gap-bestGap) <= 0.5 && outward > bestOutward))) {
				best, bestGap, bestIn, bestOutward = cand, gap, inView, outward
			}
		}
	}
	return ui.Point{X: float32(best.X - badgeR), Y: float32(best.Y - badgeR)}
}

func (l *clusterLayout) shortcutBadge(key string, look *clusterAppearance) s.Attr {
	return s.Of(
		s.Position(s.Absolute),
		s.Dynamic(func() s.Attr {
			pos := l.shortcutBadgeOrigin(key, look.palette.Get().rtl)
			return s.Of(s.Left(s.Px(pos.X)), s.Top(s.Px(pos.Y)))
		}),
		s.Size(shortcutBadgeDiameter),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(theme.RadiusPill),
	)
}
