package toolbar

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
)

func peekBoolReader(r ui.Reader[bool]) bool {
	if readers.IsNil(r) {
		return false
	}
	return r.Peek()
}

type versionedGroups struct {
	groups  []Group
	version uint64
}

// cloneGroupsTopLevel clones the top-level Group slice, each group's Items
// slice, and shallow Badge/IconBadge/Shortcut option structs so subsequent host
// buffer reuse never corrupts built toolbar items, while keeping item.Children
// referencing the live menu tree for live ancestor and leaf re-validation.
func cloneGroupsTopLevel(groups []Group) []Group {
	if len(groups) == 0 {
		return nil
	}
	out := make([]Group, len(groups))
	for i, g := range groups {
		cg := g
		if len(g.Items) > 0 {
			cg.Items = make([]Item, len(g.Items))
			for j, it := range g.Items {
				ci := it
				if it.IconBadge != nil {
					cp := *it.IconBadge
					ci.IconBadge = &cp
				}
				if it.Badge != nil {
					cp := *it.Badge
					ci.Badge = &cp
				}
				if it.Shortcut != nil {
					cp := *it.Shortcut
					ci.Shortcut = &cp
				}
				cg.Items[j] = ci
			}
		}
		out[i] = cg
	}
	return out
}

func groupsSource[V ui.ListValue[Group]](v V) (read func() versionedGroups, dynamic bool) {
	var ver uint64
	wrap := func(raw []Group) versionedGroups {
		ver++
		return versionedGroups{groups: cloneGroupsTopLevel(raw), version: ver}
	}
	switch x := any(v).(type) {
	case []Group:
		snap := wrap(x)
		return func() versionedGroups { return snap }, false
	case func() []Group:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x()) }, nil)
		return m.Get, true
	case *ui.Signal[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x.Get()) }, nil)
		return m.Get, true
	case *ui.Memo[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x.Get()) }, nil)
		return m.Get, true
	case *ui.Async[[]Group]:
		if x == nil {
			return func() versionedGroups { return versionedGroups{} }, false
		}
		m := ui.NewMemoFunc(func() versionedGroups { return wrap(x.Get()) }, nil)
		return m.Get, true
	default:
		return func() versionedGroups { return versionedGroups{} }, false
	}
}

func measureText(c *ui.Context, mt *textmeasure.Table, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	key := textmeasure.Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	}
	if mt != nil {
		return mt.MeasureIn(c, key)
	}
	var single textmeasure.Single
	return single.MeasureIn(c, key)
}

type sideClampState struct {
	dxSig     *ui.Signal[float32]
	alive     bool
	pending   bool
	pendingDX float32
}

func (st *sideClampState) record(dx float32, enqueue func(func())) {
	if !st.alive {
		return
	}
	st.pendingDX = dx
	if dx == st.dxSig.Peek() || st.pending {
		return
	}
	st.pending = true
	enqueue(func() {
		st.pending = false
		if st.alive && st.dxSig.Peek() != st.pendingDX {
			st.dxSig.Set(st.pendingDX)
		}
	})
}

func attachSideClamp(c *ui.Context, panel ui.Element, edgeMargin float32) ui.Reader[float32] {
	st := &sideClampState{
		dxSig: ui.NewSignal[float32](0).OwnedWrite(),
		alive: true,
	}
	if !panel.Valid() {
		return st.dxSig
	}
	ui.OnCleanup(func() { st.alive = false })

	panel.Children(func() {
		ui.Box().
			Style(paintutil.ProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !st.alive || !panel.Valid() {
					return
				}
				vw := c.Size().Peek().Width
				if vw <= 0 {
					return
				}
				lb := panel.LayoutBounds()
				if lb.W <= 0 {
					return
				}
				margin := edgeMargin
				if margin <= 0 {
					margin = 12
				}
				if 2*margin+lb.W > vw {
					margin = max(float32(0), (vw-lb.W)/2)
				}
				var dx float32
				if lb.X+lb.W > vw-margin {
					dx = (vw - margin) - (lb.X + lb.W)
				}
				if lb.X+dx < margin {
					dx = margin - lb.X
				}
				st.record(dx, c.Post)
			})
	})
	return st.dxSig
}

func sideClampShift(vw, margin, gap, w float32, anchor ui.Rect, side ui.Side) float32 {
	if (side != ui.SideRight && side != ui.SideLeft) || vw <= 0 || w <= 0 || anchor.W <= 0 {
		return 0
	}
	if margin <= 0 {
		margin = 12
	}
	right := vw - margin - (anchor.X + anchor.W + gap)
	left := anchor.X - gap - margin
	if side == ui.SideRight && w > right && left > right {
		side = ui.SideLeft
	} else if side == ui.SideLeft && w > left && right > left {
		side = ui.SideRight
	}
	x := anchor.X + anchor.W + gap
	if side == ui.SideLeft {
		x = anchor.X - gap - w
	}
	effMargin := margin
	if 2*effMargin+w > vw {
		effMargin = max(float32(0), (vw-w)/2)
	}
	var dx float32
	if x+w > vw-effMargin {
		dx = (vw - effMargin) - (x + w)
	}
	if x+dx < effMargin {
		dx = effMargin - x
	}
	return dx
}

func keepFocusWhileDisabled(dis ui.Reader[bool]) {
	if readers.IsNil(dis) {
		return
	}
	ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(func() bool { return !dis.Get() }).
		OnClick(func() {}).
		KeepFocus().
		AccessHidden(true).
		DimDisabled(false)
}

func equalStringSlices(a, b []string) bool {
	return slices.Equal(a, b)
}
