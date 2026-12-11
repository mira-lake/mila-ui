package reorderlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type gestureObserverKey uint64

func (s *State) reconcileMove(c *ui.Context, root ui.Element, items []Item, o Options, cfg listConfig, canReorder, reduced bool) {
	var isHeader func(int) bool
	if cfg.grouped {
		isHeader = cfg.layout.IsHeader
	}
	topPad, gap := reordercore.SurfaceMetrics(surfaceKind(o.Surface))
	res := reordercore.ReconcileCommit(
		&s.drag,
		&s.identity,
		itemSlice(items),
		canReorder,
		reduced,
		cfg.movableAt,
		cfg.matchSnapshot,
		topPad,
		gap,
		o.Compact,
		isHeader,
		c.Now(),
		dropGlowHold,
	)
	switch res.Outcome {
	case reordercore.ReconcileScheduleDelivery:
		p := res.Commit
		// Schedule delivery on the post-build non-paint action stage so late
		// Disabled(true) on the returned list or an ancestor suppresses it.
		windowHidden := c.WindowHidden()
		services := c.Services()
		var canMove func(reordercore.Move) bool
		if o.CanMove != nil {
			canMove = func(m reordercore.Move) bool {
				return o.CanMove(fromCoreMove(m))
			}
		}
		root.Children(func() {
			mount.ScheduleAction(c, "reorder-deliver", func() {
				available := root.Valid() && !root.IsDisabled() && !windowHidden && root.InView()
				valid := available && reordercore.CommitValidFor(p, itemSlice(items), cfg.movableAt, cfg.matchSnapshot)
				if s.drag.TryDeliverCommit(p, available, valid, canMove, func(m reordercore.Move) {
					o.OnReorder(fromCoreMove(m))
				}) {
					services.Invalidate()
				}
			})
		})
	case reordercore.ReconcileDeclined, reordercore.ReconcileAccepted:
		if res.FocusID != "" {
			s.focus.PendingFocusID = res.FocusID
			if res.Reveal {
				s.focus.RevealID = res.FocusID
			}
		}
		if res.Outcome == reordercore.ReconcileAccepted {
			position, total := res.MovedTo+1, len(items)
			if cfg.position != nil {
				position, total = cfg.position(res.MovedTo)
			}
			title := items[res.MovedTo].Title
			if title == "" {
				title = i18n.Text(c, "reorderListUntitled", map[string]any{"position": position})
			}
			c.Announce(i18n.Text(c, "reorderListMoved", map[string]any{
				"title": title, "position": position, "total": total,
			}))
		}
	}
}

func (s *State) observeGesture(c *ui.Context, root ui.Element, items []Item, cfg listConfig) {
	p := s.drag.Commit
	if p == nil && s.ActiveID() == "" {
		return
	}
	// The window layer observes the committed layout even if an ancestor
	// hides, clips or disables this list after its children are built.
	observer := overlay.Owner(c, gestureObserverKey(root.ID())).AccessHidden(true)
	services := c.Services()
	windowHidden := c.WindowHidden()
	verifying := p != nil && p.Phase == reordercore.PhaseVerify
	observer.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if !root.Valid() || root.IsDisabled() || windowHidden || !root.InView() {
			s.Cancel()
			services.Invalidate()
			return
		}
		valid := p != nil && verifying && reordercore.CommitValidFor(p, itemSlice(items), cfg.movableAt, cfg.matchSnapshot)
		if s.drag.ObserveCommitPaint(p, verifying, true, valid) {
			services.Invalidate()
		}
	})
}
