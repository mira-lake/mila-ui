package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	revealEdgeGuard     float32 = 8
	revealComfortMargin float32 = 56
)

var revealScrollAnimation = ui.Animation{
	Duration: theme.DurationNormal,
	Ease:     ui.EaseOut,
}

// Wait for committed row geometry. A wheel gesture after a request supersedes
// it, even if the destination was previously in a collapsed branch.
func (v *navView) bindReveal(scroller ui.Element, scroll *ui.ScrollState) {
	type request struct {
		id        string
		cmdSeq    uint64
		expandSeq uint64
		visible   bool
	}
	var seq uint64
	var gliding bool
	var target float32
	var pending func()
	var pendingID string
	var waitApply func()
	var cancelWait func()
	clearPending := func() {
		pending = nil
		pendingID = ""
		waitApply = nil
		if cancelWait != nil {
			cancelWait()
			cancelWait = nil
		}
	}
	stop := func() {
		if gliding && scroll.Scrolling() {
			scroll.ScrollTo(scroll.X(), scroll.Y())
		}
		gliding = false
	}
	c := ui.Current()
	ui.OnCleanup(func() { seq++; clearPending(); stop() })
	scroller.OnScroll(func(ui.ScrollEvent) bool { seq++; clearPending(); gliding = false; return false })
	ui.Watch(v.reduced.Get, func(reduced, _ bool) {
		if !reduced {
			return
		}
		if gliding && scroll.Scrolling() {
			scroll.ScrollTo(scroll.X(), target)
			gliding = false
		}
		if waitApply != nil {
			apply := waitApply
			waitApply = nil
			if cancelWait != nil {
				cancelWait()
				cancelWait = nil
			}
			pending = apply
			scroller.Repaint()
		}
	})
	first := true
	lastSelectedID := ""
	lastVisible := false
	var lastExpandSeq uint64
	scroller.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if pending != nil {
			apply := pending
			pending = nil
			// A row strictly inside the safe area needs no follow-up. Scroll
			// limits and deferred rows only become reliable after this paint.
			if row := v.rows[pendingID]; !gliding && row != nil && row.el.Valid() && scroller.Valid() {
				vp, bounds := scroller.LayoutBounds(), row.el.LayoutBounds()
				if bounds.H > 0 && bounds.Y >= vp.Y+revealEdgeGuard &&
					bounds.Y+bounds.H <= vp.Y+vp.H-revealEdgeGuard {
					return
				}
			}
			c.Post(apply)
		}
	})
	cmdSig := v.state.ensureSig()
	readers.WatchChange(func() any {
		p := v.model.Get()
		cmdSeq := cmdSig.Get()
		expandSeq := v.expandSeq.Get()
		it, ok := p.items[p.selectedID]
		return request{id: p.selectedID, cmdSeq: cmdSeq, expandSeq: expandSeq, visible: ok && it.selected}
	}, func() {
		p := v.model.Peek()
		selID := p.selectedID
		it, ok := p.items[selID]
		visible := ok && it.selected
		explicit := v.state.revealSeq > v.state.consumedSeq
		if explicit {
			v.state.consumedSeq = v.state.revealSeq
		}
		autoChanged := v.o.RevealSelected && (first || selID != lastSelectedID || (visible && !lastVisible))
		expandSeq := v.expandSeq.Peek()
		expandChanged := !first && expandSeq != lastExpandSeq
		instant := first
		first = false
		lastSelectedID = selID
		lastVisible = visible
		lastExpandSeq = expandSeq

		if !visible {
			seq++
			clearPending()
			stop()
		}

		armSelected := func() {
			seq++
			clearPending()
			pendingID = selID
			ticket := seq
			y := scroll.Y()
			pending = func() {
				if ticket != seq || !scroller.Valid() {
					return
				}
				r := v.rows[selID]
				if r == nil || !r.el.Valid() {
					return
				}
				if !gliding && !instant && y != scroll.Y() && scroll.Y() < scroll.MaxY() {
					return
				}
				next, move := revealTargetY(scroller.LayoutBounds(), r.el.LayoutBounds(), scroll.Y(), scroll.MaxY())
				if !move {
					stop()
					return
				}
				target = next
				gliding = !instant && !v.reduced.Peek()
				if gliding {
					scroll.ScrollTo(scroll.X(), next, revealScrollAnimation)
				} else {
					scroll.ScrollTo(scroll.X(), next)
				}
			}
			scroller.Repaint()
		}

		if visible && explicit {
			armSelected()
			return
		}

		if expandChanged {
			parentID := v.expandParentID
			if childID := firstVisibleChildID(p, parentID); childID != "" {
				seq++
				clearPending()
				pendingID = childID
				stop()
				ticket := seq
				y := scroll.Y()
				apply := func() {
					if ticket != seq || !scroller.Valid() {
						return
					}
					cur := v.model.Peek()
					par, parOK := cur.items[parentID]
					if !parOK || !par.open {
						return
					}
					r := v.rows[childID]
					if r == nil || !r.el.Valid() {
						return
					}
					if !gliding && y != scroll.Y() && scroll.Y() < scroll.MaxY() {
						return
					}
					vp := scroller.LayoutBounds()
					next, move := revealTargetY(vp, r.el.LayoutBounds(), scroll.Y(), scroll.MaxY())
					if move && next > scroll.Y() {
						if pr := v.rows[parentID]; pr != nil && pr.el.Valid() {
							pb := pr.el.LayoutBounds()
							maxForParent := scroll.Y() + (pb.Y - (vp.Y + revealEdgeGuard))
							if next > maxForParent {
								next = max(scroll.Y(), maxForParent)
								move = next-scroll.Y() >= 0.5
							}
						}
					}
					if !move {
						stop()
						return
					}
					target = next
					gliding = !v.reduced.Peek()
					if gliding {
						scroll.ScrollTo(scroll.X(), next, revealScrollAnimation)
					} else {
						scroll.ScrollTo(scroll.X(), next)
					}
				}
				if v.o.Accordion && v.o.AnimateChanges && !v.reduced.Peek() {
					waitApply = apply
					cancelWait = c.After(motion.DisclosureReveal().Duration, func() {
						cancelWait = nil
						if ticket != seq || !scroller.Valid() {
							waitApply = nil
							return
						}
						ready := waitApply
						waitApply = nil
						if ready != nil {
							pending = ready
							scroller.Repaint()
						}
					})
					return
				}
				pending = apply
				scroller.Repaint()
				return
			}
		}

		if visible && autoChanged {
			armSelected()
		}
	})
}

func firstVisibleChildID(p *navProjection, parentID string) string {
	if p == nil || parentID == "" {
		return ""
	}
	par, ok := p.items[parentID]
	if !ok || !par.open {
		return ""
	}
	children := par.node().Children
	for i := range children {
		if children[i].Heading {
			continue
		}
		if _, visible := p.items[children[i].ID]; visible {
			return children[i].ID
		}
	}
	return ""
}

// revealTargetY computes a vertical scroll offset that brings row comfortably
// into viewport while leaving already-visible rows untouched.
func revealTargetY(viewport, row ui.Rect, scrollY, maxY float32) (float32, bool) {
	return sidebarcore.RevealTargetY(
		sidebarRect(viewport), sidebarRect(row), scrollY, maxY,
		revealEdgeGuard, revealComfortMargin,
	)
}
