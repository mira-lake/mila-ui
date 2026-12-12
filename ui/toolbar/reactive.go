package toolbar

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func peekBoolReader(r ui.Reader[bool]) bool {
	if readers.IsNil(r) {
		return false
	}
	return r.Peek()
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

func equalStringSlices(a, b []string) bool {
	return slices.Equal(a, b)
}
