package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
)

type panelLayoutKey uint64

func toCoreRect(r ui.Rect) floatingpanelcore.Rect {
	return floatingpanelcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

// readAnchor reads the committed anchor and reports whether the session can
// remain open. A handle with no previously visible box can open a centered panel.
func (s *State) readAnchor(c *ui.Context) (floatingpanelcore.AnchorSnapshot, bool) {
	if s.activeAnchor == nil {
		res := floatingpanelcore.EvaluateAnchor(false, false, false, true, floatingpanelcore.AnchorSnapshot{}, s.core.LastAnchor())
		return res.Snapshot, res.Status == floatingpanelcore.AnchorVisible
	}
	return evalElementAnchor(c, c.Resolve(*s.activeAnchor), true, s.core.LastAnchor())
}

func readLayout(c *ui.Context, target ui.Element, last floatingpanelcore.AnchorSnapshot) (floatingpanelcore.AnchorSnapshot, bool) {
	return evalElementAnchor(c, target, false, last)
}

func evalElementAnchor(c *ui.Context, target ui.Element, allowUnbound bool, last floatingpanelcore.AnchorSnapshot) (floatingpanelcore.AnchorSnapshot, bool) {
	if !target.Valid() {
		res := floatingpanelcore.EvaluateAnchor(false, false, false, allowUnbound, floatingpanelcore.AnchorSnapshot{}, last)
		return res.Snapshot, res.Status == floatingpanelcore.AnchorVisible
	}
	w, h := c.Size()
	now := floatingpanelcore.AnchorSnapshot{
		Bounds:  toCoreRect(target.Bounds()),
		WindowW: w,
		WindowH: h,
	}
	res := floatingpanelcore.EvaluateAnchor(true, target.IsDisabled(), target.InView(), allowUnbound, now, last)
	switch res.Status {
	case floatingpanelcore.AnchorVisible:
		return res.Snapshot, true
	case floatingpanelcore.AnchorNeedsMarginCheck:
		return res.Snapshot, target.InViewMargin(0, res.RightMargin, res.BottomMargin, 0)
	default:
		return res.Snapshot, false
	}
}

func watchPanelLayout(c *ui.Context, probe ui.Element, ownerHandle *ui.Handle, s *State, height float32, anchor ui.Rect) {
	gen := s.core.OpenGeneration()
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if !s.core.MatchesGeneration(gen) || s.core.AnchorLost() {
			return
		}
		var ownerTarget ui.Element
		if ownerHandle != nil {
			ownerTarget = c.Resolve(*ownerHandle)
		}
		route, available := readLayout(c, ownerTarget, s.core.LastOwner())
		if !available {
			s.core.MarkOwnerUnavailable()
			cancelPanelHandles(c, s)
			services.Invalidate()
			return
		}
		s.core.SetLastOwner(route)
		layout, available := s.readAnchor(c)
		if !available {
			s.core.MarkAnchorLost()
			services.Invalidate()
			return
		}
		s.core.SetLastAnchor(layout)
		if s.core.NeedsRelayout(s.panelHandle.Bounds(c).H, height, toCoreRect(s.activeAnchor.Bounds(c)), toCoreRect(anchor)) {
			services.Invalidate()
		}
	})
}
