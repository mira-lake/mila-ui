package actioncluster

import (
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
	resolved      clustercore.ResolvedLayout
	anchorCenter  clustercore.Point
	trigDiam      float32
	itemDiam      float32
	iconSize      float32
	trigR         float64
	itemR         float64
	isLine        bool
	maxBridgeDist float64
}

type clusterLayout struct {
	bounds *ui.Signal[ui.Rect]
	items  *clusterItems
	snap   *ui.Memo[clusterLayoutSnap]
}

func newClusterLayout(ctrl *clusterControl, size *ui.Memo[Size], o Options) *clusterLayout {
	st := &ctrl.st
	winSize := ui.Current().Size()
	l := &clusterLayout{bounds: ctrl.anchor.bounds, items: ctrl.items}
	l.snap = ui.NewMemoFunc(func() clusterLayoutSnap {
		_ = l.items.rev.Get()
		items := l.items.current.items
		sz := size.Get()
		trigDiam := sz.TriggerDiameter()
		itemDiam := sz.ItemDiameter()
		iconSize := sz.IconSize()
		trigR := float64(trigDiam) * 0.5
		itemR := float64(itemDiam) * 0.5

		bounds := l.bounds.Get()
		if bounds.W <= 0 || bounds.H <= 0 {
			bounds = st.lastAnchor
		}
		ws := winSize.Get()
		winW, winH := ws.Width, ws.Height
		if winW <= 0 {
			winW = bounds.X + bounds.W + 160
		}
		if winH <= 0 {
			winH = bounds.Y + bounds.H + 160
		}

		anchorCenter := clustercore.Point{
			X: float64(bounds.X) + float64(bounds.W)*0.5,
			Y: float64(bounds.Y) + float64(bounds.H)*0.5,
		}
		spec := clustercore.LayoutSpec{
			Requested:     o.layout().core(),
			Count:         len(items),
			TriggerRadius: trigR,
			ItemRadius:    itemR,
			Orbit:         float64(o.orbit()),
			Gap:           sz.defaultGap(),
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
			settledStep := 2*itemR + sz.defaultGap()
			if limit := settledStep * 0.94; limit < maxBridgeDist {
				maxBridgeDist = limit
			}
		} else if resolved.Orbit > 0 {
			if limit := resolved.Orbit * 0.88; limit < maxBridgeDist {
				maxBridgeDist = limit
			}
		}
		st.updateCorridor(anchorCenter, trigR, itemR, resolved.Centers, isLine)
		return clusterLayoutSnap{
			resolved:      resolved,
			anchorCenter:  anchorCenter,
			trigDiam:      trigDiam,
			itemDiam:      itemDiam,
			iconSize:      iconSize,
			trigR:         trigR,
			itemR:         itemR,
			isLine:        isLine,
			maxBridgeDist: maxBridgeDist,
		}
	}, func(a, b clusterLayoutSnap) bool {
		return a.anchorCenter == b.anchorCenter &&
			a.trigDiam == b.trigDiam &&
			a.itemDiam == b.itemDiam &&
			a.iconSize == b.iconSize &&
			a.isLine == b.isLine &&
			a.maxBridgeDist == b.maxBridgeDist &&
			a.resolved.Kind == b.resolved.Kind &&
			a.resolved.Orbit == b.resolved.Orbit &&
			slices.Equal(a.resolved.Centers, b.resolved.Centers)
	})
	return l
}

// Shadows and hit targets use the same window coordinates. An item can
// move to a new index even if the resolved geometry hasn't changed.
func (l *clusterLayout) triggerCircle() s.Attr {
	return s.Of(
		s.Position(s.Absolute),
		s.Left(func() s.Length { return s.Px(l.bounds.Get().X) }),
		s.Top(func() s.Length { return s.Px(l.bounds.Get().Y) }),
		s.Size(func() s.Length { return s.Px(l.snap.Get().trigDiam) }),
		s.Radius(theme.RadiusPill),
	)
}

func (l *clusterLayout) itemOrigin(key string) ui.Point {
	_ = l.items.rev.Get()
	lay := l.snap.Get()
	i, ok := l.items.current.index[key]
	if !ok || i >= len(lay.resolved.Centers) {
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

func (l *clusterLayout) shortcutBadge(key string) s.Attr {
	return s.Of(
		s.Position(s.Absolute),
		s.Left(func() s.Length { return s.Px(l.itemOrigin(key).X + l.snap.Get().itemDiam - shortcutBadgeDiameter*0.72) }),
		s.Top(func() s.Length { return s.Px(l.itemOrigin(key).Y - shortcutBadgeDiameter*0.24) }),
		s.Size(shortcutBadgeDiameter),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(theme.RadiusPill),
	)
}
