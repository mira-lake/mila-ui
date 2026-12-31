package sidebar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

type workspaceRow struct {
	v            *workspaceView
	el           ui.Element
	id           sidebarcore.NodeID
	key          string
	slot         ui.Reader[*workspaceSlot]
	data         ui.Reader[*workspaceData]
	lastData     *workspaceData
	primary      bool
	cancelled    bool
	selected     ui.Reader[bool]
	hover, press *ui.Signal[bool]
	offset       *ui.Animated
	lifted       *ui.Signal[bool]
}

type workspaceData struct {
	model                                                   *workspaceModel
	project                                                 WorkspaceProject
	wt                                                      *WorkspaceWorktree
	session                                                 WorkspaceSession
	projectTone                                             session.Tone
	node                                                    string
	mode                                                    workspaceSpotlightMode
	stats, selected, contained, disabled, open, unread, dim bool
	workers, running                                        int
}

func (r *workspaceRow) fallbackData() *workspaceData {
	if r.lastData != nil {
		return r.lastData
	}
	return &workspaceData{}
}

func (r *workspaceRow) selection() string {
	o := r.v.o
	if project := prop.ReadText(o.SelectedProjectID); project != "" && project != r.id.ProjectID {
		return ""
	}
	return prop.ReadText(o.SelectedID)
}

func (r *workspaceRow) read() *workspaceData {
	slot := r.slot.Get()
	if slot == nil || slot.model == nil {
		return r.fallbackData()
	}
	ref, src := slot.ref, slot.model.src
	if ref.PI < 0 || ref.PI >= len(src.projects) {
		return r.fallbackData()
	}
	o := r.v.o
	d := &workspaceData{model: slot.model, project: src.projects[ref.PI], mode: r.v.mode.Get()}
	p := &d.project
	d.disabled = ref.ParentDisabled || p.Disabled
	if ref.WI >= 0 {
		if ref.WI >= len(p.Worktrees) {
			return r.fallbackData()
		}
		d.wt = &p.Worktrees[ref.WI]
		d.disabled = d.disabled || d.wt.Disabled
	}
	switch ref.Kind {
	case sidebarcore.NodeProject:
		d.open = *workspaceProjectOpen(p)
		if !d.open {
			status := slot.model.collapsedStatus(ref)
			d.unread, d.projectTone = status.Unread, session.Tone(status.Tone)
		}
		d.dim = d.mode == workspaceSpotlightWorktree
	case sidebarcore.NodeWorktree:
		wt := d.wt
		d.open = *workspaceWorktreeOpen(wt)
		d.unread = !d.open && slot.model.collapsedStatus(ref).Unread
		selectedID := r.selection()
		d.selected = selectedID != "" && selectedID == wt.ID
		d.contained = !d.selected && !d.open && sidebarcore.WorktreeContainsSelected(src.projects, ref.PI, ref.WI, selectedID)
		d.stats = len(wt.Sessions) > 0 && (!d.open || d.mode == workspaceSpotlightWorktree)
		if d.stats {
			if prev := r.lastData; prev != nil && prev.stats && prev.model == slot.model {
				d.running, d.workers = prev.running, prev.workers
			} else {
				d.running, d.workers = sidebarcore.WorktreeSummary(src.projects, ref.PI, ref.WI)
			}
		}
		if ref.ShowNodeColumn {
			d.node = sidebarcore.NormalizeNodeLabel(wt.Node)
		}
	case sidebarcore.NodeSession:
		if d.wt != nil {
			if ref.SI < 0 || ref.SI >= len(d.wt.Sessions) {
				return r.fallbackData()
			}
			d.session = d.wt.Sessions[ref.SI]
		} else {
			if ref.SI < 0 || ref.SI >= len(p.Sessions) {
				return r.fallbackData()
			}
			d.session = p.Sessions[ref.SI]
		}
		sess := &d.session
		dot := &sess.Status
		d.disabled = d.disabled || sess.Disabled || sess.Exiting
		d.selected = r.selected != nil && r.selected.Get() && !sess.Exiting
		dot.ReservePauseSlot = true
		if dot.Semantics == session.DotFull {
			dot.Semantics = o.StatusDotSemantics
		}
		if dot.Saturation == session.DotStandard {
			dot.Saturation = o.StatusDotSaturation
		}
		*dot = dot.withActiveWorkers(sess.ActiveWorkers)
		d.unread = session.HasUnread(dot.Tone, dot.Unread)
		d.dim = d.mode == workspaceSpotlightWorktree && !workspaceSessionHighlightsInWorktreePeek(d.wt, *sess, d.unread)
	}

	r.lastData = d
	return d
}

func (v *workspaceView) mount(key string, slot ui.Reader[*workspaceSlot]) {
	id := slot.Peek().id
	if id.Kind == sidebarcore.NodeWorktree {
		var restoreFocus bool
		lastShape := -1
		mount.KeyedInt(func() int {
			next := 0
			sl := slot.Get()
			if sl != nil && sl.model != nil {
				projs := sl.model.src.projects
				if sl.ref.PI < len(projs) && sl.ref.WI >= 0 && sl.ref.WI < len(projs[sl.ref.PI].Worktrees) && len(projs[sl.ref.PI].Worktrees[sl.ref.WI].Sessions) > 0 {
					next = 1
				}
			}
			if lastShape >= 0 && next != lastShape {
				if r := v.rows[id]; r != nil && r.el.Valid() && ui.Untrack(r.el.Focused) {
					restoreFocus = true
				}
			}
			lastShape = next
			return next
		}, func(expandable int) {
			if restoreFocus {
				restoreFocus = false
				v.pendingFocus = id
				v.pendingFocusVisible = false
			}
			v.mountRowElement(key, id, slot, expandable != 0)
		})
		return
	}
	v.mountRowElement(key, id, slot, id.Kind == sidebarcore.NodeProject)
}

func (v *workspaceView) mountRowElement(key string, id sidebarcore.NodeID, slot ui.Reader[*workspaceSlot], expandable bool) {
	el := ui.ButtonBase().Key(key).Role(ui.RoleTreeItem).DimDisabled(false).FocusRing(false)
	r := &workspaceRow{
		v:      v,
		id:     id,
		key:    key,
		el:     el,
		slot:   slot,
		hover:  ui.NewSignal(false).OwnedWrite(),
		press:  ui.NewSignal(false).OwnedWrite(),
		lifted: ui.NewSignal(false).OwnedWrite(),
		offset: ui.NewAnimated(0, workspaceNeighborSpring),
	}
	if id.Kind == sidebarcore.NodeSession && v.o.SelectedID != nil && id.ItemID != "" {
		r.selected = ui.NewMemo(func() bool { return r.selection() == id.ItemID })
	}
	r.data = readers.MemoFunc(func() *workspaceData { return r.read() }, func(a, b *workspaceData) bool { return a == b })
	v.rows[id] = r
	ui.OnCleanup(func() {
		// A replacement can already own this ID when the old capture retires.
		if r.primary && v.drag.id == id {
			v.cancelDrag(false)
		}
		if v.rows[id] == r {
			delete(v.rows, id)
		}
		r.el = ui.Element{}
	})
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		if f := v.o.Filter; f != nil && f.ViewMenuOpen && ev.Kind == ui.InputPointerDown {
			f.ViewMenuOpen = false
			f.Invalidate()
		}
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 && ev.Clicks == 1 && !r.data.Peek().disabled {
			v.lastPressRow = id
		}
	})
	el.Label(func() string { return r.label() }).
		Checked(func() bool { return r.data.Get().selected }).
		Disabled(func() bool { return r.data.Get().disabled })
	if expandable {
		el.Expanded(func() bool { return r.data.Get().open })
	}
	type posKey struct {
		level, navPos, totalNav int
	}
	readers.WatchChange(func() any {
		sl := slot.Get()
		return posKey{sl.ref.Level, sl.ref.NavPos, sl.model.plan.TotalNavigable}
	}, func() {
		if !el.Valid() {
			return
		}
		sl := slot.Peek()
		el.Level(max(1, sl.ref.Level))
		if sl.ref.NavPos > 0 {
			el.PositionInSet(sl.ref.NavPos, sl.model.plan.TotalNavigable)
		} else {
			el.PositionInSet(0, 0)
		}
	})
	el.OnHover(r.hover.Set).OnPress(r.press.Set).OnFocus(func(in bool) {
		if in {
			v.focused.Set(id)
			v.lastIndex = slot.Peek().ref.RowIdx
		}
	})
	if v.pendingFocus == id {
		vis := v.pendingFocusVisible
		v.pendingFocus = sidebarcore.NodeID{}
		v.pendingFocusVisible = false
		el.AutoFocus(ui.FocusOptions{PreventScroll: true, FocusVisible: vis})
	}
	el.OnKey(func(k ui.KeyEvent) bool { return v.navigate(id, k) })
	r.bindInput()
	el.Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), s.Dynamic(func() s.Attr {
		sl := slot.Get()
		ref := sl.ref
		gap, start := float32(theme.SpaceInline), float32(theme.SpaceTight)
		if id.Kind == sidebarcore.NodeWorktree {
			gap = theme.SpaceMicro
			start = workspaceWorktreeIndent
		}
		if id.Kind == sidebarcore.NodeSession {
			start = ref.Indent
		}
		return s.Of(s.Margin(sl.before, 0, sl.after, 0), s.Height(ref.Bottom-ref.Y), s.Padding(0, theme.SpaceTight), s.PaddingStart(start), s.Gap(gap), s.Radius(v.tokens.Get().Radius.Control))
	}), s.Y(r.offset.Get), s.Dynamic(func() s.Attr {
		if r.lifted.Get() {
			return s.Of(s.ZIndex(20), s.Cursor(s.CursorGrabbing))
		}
		if r.data.Get().dim {
			if id.Kind == sidebarcore.NodeProject {
				return s.Opacity(workspaceWorktreeDimProject)
			}
			return s.Opacity(workspaceWorktreeDimSession)
		}
		return s.Attr{}
	}), rowMotion(func() bool {
		sl := slot.Get()
		return !sl.model.virtual && v.o.AnimateChanges && !v.reduced.Get() && !v.drag.moving.Get() && !v.drag.dropping.Get()
	}))
	r.paint()
	d := r.data.Peek()
	el.Children(func() {
		switch id.Kind {
		case sidebarcore.NodeProject:
			r.project(d)
		case sidebarcore.NodeWorktree:
			r.worktree(d, expandable)
		case sidebarcore.NodeSession:
			r.session(d)
		}
	})
	switch id.Kind {
	case sidebarcore.NodeProject:
		if cb := v.o.OnProjectRow; cb != nil {
			cb(d.project, el)
		}
	case sidebarcore.NodeWorktree:
		if cb := v.o.OnWorktreeRow; cb != nil {
			cb(d.project, *d.wt, el)
		}
	case sidebarcore.NodeSession:
		if cb := v.o.OnSessionRow; cb != nil {
			cb(d.project, d.wt, d.session, el)
		}
	}
	v.place(r)
}

// Exiting rows retain their old slot. Only a navigable slot in the
// current window can authorize actions, reveal or focus.
func (v *workspaceView) currentSlotIndex(m *workspaceModel, id sidebarcore.NodeID) int {
	snap, row := v.lastWindow, v.rows[id]
	if snap == nil || snap.model != m || row == nil || !row.el.Valid() {
		return -1
	}
	i, ok := snap.byKey[row.key]
	if !ok {
		return -1
	}
	slot := &snap.slots[i]
	if slot.id != id || slot.ref.NavPos <= 0 {
		return -1
	}
	return i
}

func (r *workspaceRow) current() bool {
	v := r.v
	return !v.blocked() && v.rows[r.id] == r && v.currentSlotIndex(v.model.Peek(), r.id) >= 0
}

func (r *workspaceRow) selectWorktree() {
	v, id := r.v, r.id
	if v.o.OnSelectWorktree == nil || v.unavailable() {
		return
	}
	// A rollback can replace the source before the next window is published.
	target, ok := sidebarcore.ResolveFocusKey(v.source.Peek().projects, false, v.o.ShowWorktrees, id, v.lastIndex)
	if ok && target == id {
		v.o.OnSelectWorktree(id.ProjectID, id.WorktreeID)
	}
}

func (r *workspaceRow) bindInput() {
	v, id := r.v, r.id
	c := ui.Current()
	var toggled time.Time
	var pointerClick bool
	var blocked func() bool
	if id.Kind != sidebarcore.NodeSession {
		open := func() bool { return r.data.Get().open }
		generation := mount.OwnerGeneration(open)
		blocked = mount.GuardChildTargetRelease(r.el, func() func() bool {
			version, expanded := generation(), open()
			return func() bool { return generation() == version && open() == expanded }
		})
	}
	var restoreOpen, wrote bool
	var releaseSeq uint64
	toggle := func(d *workspaceData) {
		if id.Kind == sidebarcore.NodeProject {
			p := &r.slot.Peek().model.src.projects[r.slot.Peek().ref.PI]
			*workspaceProjectOpen(p) = !d.open
		} else if d.wt != nil && len(d.wt.Sessions) > 0 {
			*workspaceWorktreeOpen(d.wt) = !d.open
		} else {
			return
		}
		v.notifyToggle(id, !d.open)
	}
	scheduleReleaseCleanup := func() {
		releaseSeq++
		seq := releaseSeq
		c.Post(func() {
			if v.alive && releaseSeq == seq && !r.primary {
				r.cancelled = false
				pointerClick = false
			}
		})
	}
	r.el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			if r.primary {
				r.primary = false
				r.cancelled = true
				scheduleReleaseCleanup()
			}
			v.cancelDrag(false)
			return
		}
		if ev.Kind == ui.PointerCancel {
			v.awaitingRelease = false
			r.primary = false
			pointerClick = false
			r.cancelled = false
			v.cancelDrag(false)
			return
		}
		if !r.current() {
			wasPrimary := r.primary
			r.primary = false
			v.cancelDrag(false)
			if wasPrimary && ev.Kind == ui.PointerRelease {
				r.cancelled = true
				scheduleReleaseCleanup()
			} else {
				r.cancelled = false
				pointerClick = false
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			releaseSeq++
			r.primary = true
			v.awaitingRelease = false
			pointerClick = false
			d := r.data.Peek()
			if id.Kind == sidebarcore.NodeWorktree && ev.Clicks == 2 && !toggled.IsZero() && ui.Current().Now().Sub(toggled) <= overlay.HoldConfirmDuration {
				r.cancelled = true
				toggled = time.Time{}
				if wrote && d.open != restoreOpen {
					toggle(d)
				}
				r.selectWorktree()
				return
			}
			v.startDrag(r, ev)
			r.cancelled = false
		case ui.PointerMove:
			if r.primary && v.moveDrag(r, ev) {
				r.cancelled = true
				toggled = time.Time{}
			}
		case ui.PointerRelease:
			if !r.primary {
				r.cancelled = true
				scheduleReleaseCleanup()
				return
			}
			r.primary = false
			pointerClick = true
			if v.awaitingRelease && v.releaseInsideViewport(ev.Window) {
				v.cancelDrag(false)
				r.cancelled = true
			}
			if v.releaseDrag(r, ev) || r.cancelled {
				r.cancelled = true
				toggled = time.Time{}
			}
			scheduleReleaseCleanup()
		}
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
			if !r.el.Focused() {
				return false
			}
			if r.primary || v.drag.active() || !r.current() {
				return true
			}
			releaseSeq++
			pointerClick = false
			r.cancelled = false
		}
		return false
	}).OnClick(func() {
		if r.primary && r.cancelled {
			return
		}
		cancelled := r.cancelled
		wasPointer := pointerClick
		r.cancelled = false
		pointerClick = false
		if blocked != nil && blocked() || cancelled || !r.current() {
			return
		}
		d := r.data.Peek()
		if id.Kind == sidebarcore.NodeSession {
			if cb := v.o.OnSelectSession; cb != nil {
				cb(id.ProjectID, id.WorktreeID, id.ItemID)
			}
		} else {
			toggled = time.Time{}
			if wasPointer && id.Kind == sidebarcore.NodeWorktree {
				toggled = ui.Current().Now()
				restoreOpen = d.open
				wrote = len(d.wt.Sessions) > 0
			}
			toggle(d)
		}
	})
}

func (r *workspaceRow) hot() bool {
	return !r.v.drag.moving.Get() && !r.data.Get().disabled && r.hover.Get() && !r.lifted.Get()
}

func (r *workspaceRow) showTail() bool {
	return !r.tailHidden() && (r.hover.Get() || r.el.FocusVisible() || r.el.FocusWithin() && !r.el.Focused())
}

func (r *workspaceRow) tailHidden() bool {
	return r.v.drag.moving.Get() || r.peekSummary()
}

// The summary can cover a hovered action, but must not remove the
// keyboard's current stop. Both layers use the same visibility decision.
func (r *workspaceRow) peekSummary() bool {
	if r.id.Kind != sidebarcore.NodeWorktree {
		return false
	}
	d := r.data.Get()
	if d.mode != workspaceSpotlightWorktree || d.wt == nil || r.el.FocusWithin() && !r.el.Focused() {
		return false
	}
	shell, workers, running := sidebarcore.WorktreeLabelFlags(d.wt.ActiveShells, d.stats, r.v.o.HideWorkerBadges, d.workers, d.running)
	return shell || workers || running
}

func (r *workspaceRow) tail(build func()) ui.Element {
	overlay.ShareRowHover(r.el, r.hover)
	hidden := func() bool { return r.tailHidden() }
	return ui.Row().HitTest(paintutil.NoHit).Style(s.Height(workspaceTailSlotWidth), s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceHairline), s.Opacity(func() float32 {
		if hidden() {
			return 0
		}
		return 1
	})).IgnoreInput(hidden).AccessHidden(hidden).Children(build)
}

func (r *workspaceRow) project(init *workspaceData) {
	tok := r.v.tokens
	ui.DynamicOn(func() *ui.SVG {
		d := r.data.Get()
		if d.project.Icon != nil {
			return d.project.Icon
		}
		if d.open {
			return icons.FolderOpen()
		}
		return icons.Folder()
	}, func(icon *ui.SVG) {
		ui.Icon(icon).IgnoreInput(true).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.Dynamic(func() s.Attr {
			d, t := r.data.Get(), tok.Get()
			c := t.Text.Secondary
			switch {
			case d.disabled:
				c = t.Disabled.Icon
			case d.unread:
				c = session.UnreadInk(t, r.v.o.StatusDotSaturation)
			case r.hot():
				c = t.Text.Primary
			}
			return s.Of(s.TextColor(c), s.Disabled(s.TextColor(t.Disabled.Icon)))
		})).AccessHidden(true)
	})
	ui.Text(func() string { return r.data.Get().project.Label }).IgnoreInput(true).Style(s.Grow(1), s.MinWidth(0), s.Dynamic(func() s.Attr {
		d, t := r.data.Get(), tok.Get()
		c, weight := t.Text.Primary, s.Weight(600)
		monoUnread := !d.disabled && d.unread && r.v.o.StatusDotSaturation == session.DotMonochrome
		if monoUnread {
			weight = s.Bold
		}
		if d.disabled {
			c = t.Disabled.Text
		}
		base := s.Of(s.FontSize(t.Typography.Label), s.FontWeight(weight), s.TextColor(c), s.Underline(monoUnread), s.Disabled(s.TextColor(t.Disabled.Text)))
		if monoUnread {
			return s.Of(base, s.UnderlineOffset(2), s.DecorationColor(t.Text.Secondary))
		}
		return base
	}), s.SingleLine(true), s.Ellipsis("…"))
	r.projectTail(init)
}

func (r *workspaceRow) projectTail(init *workspaceData) {
	o := &r.v.o
	tone := ui.NewMemo(func() session.Tone { return r.data.Get().projectTone })
	hasMark := func() bool {
		t := tone.Get()
		return t != "" && !(o.StatusDotSemantics == session.DotMinimal && t == session.Unread)
	}
	var actions ui.Reader[ui.Size]
	dot := func() {
		mark := session.StatusDot(tone.Get, session.StatusOptions{
			ReservePauseSlot: true,
			Semantics:        o.StatusDotSemantics,
			Saturation:       o.StatusDotSaturation,
		}).IgnoreInput(true).AccessHidden(true)
		if actions != nil {
			mark.Hidden(func() bool { return r.showTail() && actions.Get().Width > 0 })
		}
	}
	if o.OnProjectTail == nil {
		ui.Show(hasMark, dot)
		return
	}
	stack := ui.ZStack().HitTest(paintutil.NoHit).Style(s.NoShrink(true), s.Justify(s.End))
	stack.Children(func() {
		actions = r.tail(func() { o.OnProjectTail(init.project, r.el) }).Size()
		ui.Show(hasMark, dot)
	})
	// A host may leave the action slot empty. A zero-width stack still gets the row gap.
	stack.Style(s.MarginStart(func() float32 {
		if !hasMark() && actions.Get().Width == 0 {
			return -theme.SpaceInline
		}
		return 0
	}))
}

func (r *workspaceRow) worktree(init *workspaceData, expandable bool) {
	v := r.v
	if expandable {
		chevron(func() bool { return r.data.Get().open }, v.reduced, v.rtl, 12, func() s.Color {
			d, t := r.data.Get(), v.tokens.Get()
			if d.disabled {
				return t.Disabled.Icon
			}
			if r.hot() || d.selected || d.contained || d.mode == workspaceSpotlightWorktree {
				return t.Text.Secondary
			}
			if d.open {
				return t.Text.Faint
			}
			return t.Text.Muted
		})
	} else {
		ui.Box().IgnoreInput(true).Style(s.Width(12), s.Height(12), s.NoShrink(true)).AccessHidden(true)
	}
	r.worktreeIdentity()
	if cb := v.o.OnWorktreeTail; cb != nil {
		// Give the branch all space left by the wider of the actions and
		// the summary. Hovering only changes which layer is visible.
		ui.ZStack().HitTest(paintutil.NoHit).Style(s.NoShrink(true), s.Justify(s.End)).Children(func() {
			r.worktreeSummary()
			r.tail(func() { cb(init.project, *init.wt, r.el) })
		})
	} else {
		r.worktreeSummary()
	}
}

func (r *workspaceRow) worktreeSummary() {
	o := &r.v.o
	type stats struct {
		shells, workers, running int
		jump                     bool
	}
	mount.KeyedAny(func() any {
		d := r.data.Get()
		b := stats{shells: d.wt.ActiveShells, jump: d.mode == workspaceSpotlightJump}
		if d.stats {
			b.running = d.running
			if !o.HideWorkerBadges {
				b.workers = d.workers
			}
		}
		return b
	}, func(raw any) {
		b := raw.(stats)
		renderWorkspaceRollupBadges(b.shells, b.workers, b.running, o.BadgeTint, b.jump, r.press, func() bool {
			return o.OnWorktreeTail != nil && r.showTail()
		})
	})
}

func (r *workspaceRow) session(init *workspaceData) {
	v := r.v
	r.sessionLeading()
	type badges struct {
		runtime       session.RuntimeKind
		workers       int
		reserve, jump bool
		tint          theme.Tint
	}
	mount.KeyedAny(func() any {
		d := r.data.Get()
		b := badges{tint: v.o.BadgeTint, jump: d.mode == workspaceSpotlightJump}
		if v.o.RuntimeTagMode == RuntimeTagAlways {
			b.runtime = d.session.Runtime
		}
		if !v.o.HideWorkerBadges {
			b.workers = d.session.ActiveWorkers
			b.reserve = b.workers > 0 || b.runtime != ""
		}
		if b.jump || d.dim {
			b.tint = theme.TintPercent(0)
		}
		return b
	}, func(raw any) {
		b := raw.(badges)
		if b.runtime != "" {
			tag := session.RuntimeTag(func() session.RuntimeKind { return b.runtime }, session.RuntimeOptions{Tint: func() theme.Tint { return b.tint }})
			if b.jump {
				tag.Style(s.Opacity(workspaceJumpDimOpacity))
			} else {
				revealAction(tag, v.reduced)
			}
		}
		if b.reserve {
			ui.Row().Style(s.MinWidth(workspaceWorkerSlotWidth), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center)).Children(func() {
				if b.workers > 0 {
					wb := session.WorkerBadge(b.workers, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return session.WorkerActive }, Max: workspaceBadgeCountMax, Tint: func() theme.Tint { return b.tint }})
					wb.Style(s.MinWidth(workspaceWorkerSlotWidth))
					if b.jump {
						wb.Style(s.Opacity(workspaceJumpDimOpacity))
					}
				}
			})
		}
	})
	ui.Box().Style(s.Width(workspaceTailSlotWidth), s.Height(workspaceTailSlotWidth), s.NoShrink(true)).Children(func() {
		layer := s.Of(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center))
		jump := func() bool { return r.data.Get().mode == workspaceSpotlightJump && r.slot.Get().ref.JumpSlot > 0 }
		dot := ui.Box().Style(layer)
		dot.Children(func() {
			opts := ui.NewMemo(func() SessionStatus { return r.data.Get().session.Status }).Get
			ui.DynamicOn(func() uint16 {
				o := opts()
				return (uint16(o.Semantics) << 8) | uint16(o.Saturation)
			}, func(bits uint16) {
				session.StatusDot(func() session.Tone { return opts().Tone }, session.StatusOptions{
					Unread:           func() bool { return opts().Unread },
					QueuePaused:      func() bool { return opts().QueuePaused },
					ReservePauseSlot: true,
					Label:            func() string { return opts().Label },
					Semantics:        session.DotSemantics(bits >> 8),
					Saturation:       session.DotSaturation(bits & 0xFF),
				})
			})
		})
		active := false
		busy := func() bool {
			if fn := v.o.SessionTailActive; fn != nil {
				return fn(r.id.ProjectID, r.id.WorktreeID, r.id.ItemID)
			}
			return active
		}
		tailActive := func() bool { return busy() || r.el.FocusWithin() && !r.el.Focused() }
		if cb := v.o.OnSessionTail; cb != nil {
			overlay.ShareRowHover(r.el, r.hover)
			tail := ui.Box().Style(layer)
			tail.Children(func() { active = cb(init.project, init.wt, init.session, r.el) })
			if v.o.SessionTailActive != nil && v.o.Jump.Enabled != nil {
				// A completed action yields its slot to a live shortcut.
				// Keep keyboard navigation in the same row.
				ui.Watch(func() bool { return jump() && busy() }, func(now, was bool) {
					if was && !now && jump() && tail.FocusWithin() && r.current() {
						r.el.Focus(ui.FocusOptions{PreventScroll: true})
					}
				})
			}
			hide := func() bool { return (jump() || v.drag.moving.Get()) && !tailActive() }
			tail.Style(s.Opacity(func() float32 {
				if hide() {
					return 0
				}
				return 1
			})).IgnoreInput(hide)
		}
		ui.Show(func() bool { return jump() && !tailActive() }, func() {
			ui.Box().Style(layer).Children(func() {
				ui.DynamicOn(func() int { return r.slot.Get().ref.JumpSlot }, func(slot int) { revealAction(renderWorkspaceJumpKeycap(slot), v.reduced) })
			})
		})
		hide := func() bool { return tailActive() || jump() || v.o.OnSessionTail != nil && r.showTail() }
		dot.Style(s.Opacity(func() float32 {
			if hide() {
				return 0
			}
			return 1
		})).IgnoreInput(hide)
	})
}

func revealAction(el ui.Element, reduced ui.Reader[bool]) {
	if !reduced.Peek() {
		el.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: overlay.ActionRevealDuration, Ease: ui.EaseOut}, Opacity: true, ExitDuration: -1}), s.Enter(s.Opacity(0)))
	}
}

func (r *workspaceRow) worktreeIdentity() {
	tok := r.v.tokens
	spotlight := func() bool { return r.data.Get().mode == workspaceSpotlightJump }
	prominent := func() bool {
		d := r.data.Get()
		return d.selected || d.contained || r.hot() || d.mode == workspaceSpotlightWorktree
	}
	ui.Row().IgnoreInput(true).Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
		ui.Icon(icons.GitBranch()).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.Dynamic(func() s.Attr {
			d, t := r.data.Get(), tok.Get()
			var c s.Color
			switch {
			case d.disabled:
				c = t.Disabled.Icon
			case d.unread:
				c = session.UnreadInk(t, r.v.o.StatusDotSaturation)
			case prominent():
				c = t.Text.Primary
			case spotlight():
				c = t.Disabled.Icon
			default:
				c = t.Text.Faint
			}
			return s.Of(s.TextColor(c), s.Disabled(s.TextColor(t.Disabled.Icon)))
		})).AccessHidden(true)
		ui.Show(func() bool { return r.slot.Get().ref.ShowNodeColumn }, func() {
			ui.Box().Style(s.Width(workspaceNodeSlotWidth), s.Height(18), s.NoShrink(true), s.Padding(0, 4), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
				t := tok.Get()
				bg := t.Surface.Inset
				if r.data.Get().node == "" || prominent() || spotlight() {
					bg = s.Transparent
				} else if t.Traits.StrokeElevation {
					bg = t.Surface.Hover
				}
				return s.Of(s.Background(bg), s.Radius(t.Radius.Small))
			})).AccessHidden(true).Children(func() {
				ui.Text(func() string { return r.data.Get().node }).Style(s.MaxWidth(workspaceNodeSlotWidth-8), s.Dynamic(func() s.Attr {
					t := tok.Get()
					ink := t.Text.Muted
					switch {
					case r.data.Get().disabled:
						ink = t.Disabled.Text
					case prominent():
						ink = t.Text.Secondary
					}
					return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Micro), s.TextColor(ink), s.Disabled(s.TextColor(t.Disabled.Text)))
				}), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
			})
		})
		ui.Text(func() string { return r.data.Get().wt.Branch }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Dynamic(func() s.Attr {
			d, t := r.data.Get(), tok.Get()
			ink, weight := t.Text.Muted, s.Weight(400)
			switch {
			case d.selected:
				ink, weight = t.Selection.Text, 500
			case d.contained || d.mode == workspaceSpotlightWorktree:
				ink, weight = t.Text.Primary, 500
			case r.hot():
				ink = t.Text.Primary
			}
			if !d.disabled && d.unread && r.v.o.StatusDotSaturation == session.DotMonochrome {
				if !d.selected {
					ink = t.Text.Primary
				}
				weight = 600
			}
			if d.disabled {
				ink = t.Disabled.Text
			}
			return s.Of(s.Font(t.Typography.MonoFont), s.FontSize(t.Typography.Caption), s.FontWeight(weight), s.TextColor(ink), s.Disabled(s.TextColor(t.Disabled.Text)))
		}))
	})
}

func workspaceSessionHighlightsInWorktreePeek(wt *WorkspaceWorktree, sess WorkspaceSession, unread bool) bool {
	if wt != nil || sess.Exiting {
		return false
	}
	if unread || sess.Status.QueuePaused || sess.ActiveWorkers > 0 {
		return true
	}
	switch sess.Status.Tone {
	case session.Running, session.Waiting, session.Interrupting,
		session.Agents, session.Unread, session.Error:
		return true
	default:
		return false
	}
}

func (r *workspaceRow) sessionLeading() {
	tok := r.v.tokens
	ui.DynamicOn(func() *ui.SVG { return r.data.Get().session.ProviderIcon }, func(icon *ui.SVG) {
		if icon == nil {
			return
		}
		ui.Icon(icon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.Dynamic(func() s.Attr {
			d, t := r.data.Get(), tok.Get()
			var c s.Color
			switch {
			case d.disabled:
				c = t.Disabled.Icon
			case d.dim:
				c = t.Text.Muted
			case d.unread:
				c = session.UnreadInk(t, d.session.Status.Saturation)
			case d.selected || r.hot():
				c = t.Text.Primary
			default:
				c = t.Text.Secondary
			}
			return s.Of(s.TextColor(c), s.Disabled(s.TextColor(t.Disabled.Icon)))
		})).AccessHidden(true)
	})
	// Flattened sessions keep the worktree badge only for standalone branches.
	branch := func() string {
		d := r.data.Get()
		if r.v.o.ShowWorktrees || d.wt == nil || d.wt.Primary {
			return ""
		}
		return d.wt.Branch
	}
	ui.Show(func() bool { return branch() != "" }, func() {
		session.WorktreeBadge(branch, session.WorktreeOptions{}).Style(s.Opacity(func() float32 {
			if r.data.Get().mode == workspaceSpotlightJump {
				return workspaceJumpDimOpacity
			}
			return 1
		}))
	})
	ui.Row().Style(
		s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip),
		s.Wrap(true), s.Justify(s.SpaceBetween), s.AlignContent(s.Start),
		s.GapX(theme.SpaceInline), s.GapY(workspaceLayoutMetrics.SessionHeight),
	).Children(func() {
		ui.Row().Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return r.data.Get().session.Title }).Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Dynamic(func() s.Attr {
				d, t := r.data.Get(), tok.Get()
				ink, weight := t.Text.Primary, s.Weight(400)
				if d.selected {
					ink, weight = t.Selection.Text, 500
				}
				if d.unread && d.session.Status.Semantics == session.DotMinimal &&
					(d.session.ProviderIcon == nil || d.session.Status.Saturation == session.DotMonochrome) {
					weight = 600
				}
				if d.dim {
					ink = t.Text.Secondary
				}
				if d.disabled {
					ink = t.Disabled.Text
				}
				return s.Of(s.FontSize(t.Typography.Label), s.FontWeight(weight), s.TextColor(ink), s.Disabled(s.TextColor(t.Disabled.Text)))
			}))
		})
		if r.v.o.RuntimeTagMode == RuntimeTagHover {
			ui.Show(func() bool {
				d := r.data.Get()
				return r.showTail() && d.mode != workspaceSpotlightJump && session.RuntimeText(d.session.Runtime, "") != ""
			}, func() {
				ui.Row().HitTest(paintutil.NoHit).AccessHidden(true).Style(s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.PaddingEnd(func() float32 {
					if !r.v.o.HideWorkerBadges && r.data.Get().session.ActiveWorkers == 0 {
						return workspaceWorkerSlotWidth + theme.SpaceInline
					}
					return 0
				})).Children(func() {
					revealAction(session.RuntimeTag(func() session.RuntimeKind { return r.data.Get().session.Runtime }, session.RuntimeOptions{
						Tint: func() theme.Tint {
							if r.data.Get().dim {
								return theme.TintPercent(0)
							}
							return r.v.o.BadgeTint
						},
					}), r.v.reduced)
				})
			})
		}
	})
}

func workspaceRevealPeakAlpha(tok theme.Tokens) float32 {
	switch {
	case tok.Surface.Canvas.R == 0 && tok.Surface.Canvas.G == 0 && tok.Surface.Canvas.B == 0:
		return 0.22
	case theme.RelativeLuminance(tok.Surface.Canvas) < 0.5:
		return 0.18
	default:
		return 0.14
	}
}
