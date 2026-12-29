package sidebar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

const (
	workspaceJumpDimOpacity     float32 = 0.22
	workspaceWorktreeDimSession float32 = 0.26
	workspaceWorktreeDimProject float32 = 0.52
)

// WorkspaceJumpOptions configures the hold-modifier 1..9 session jump
// spotlight on a [WorkspaceTree]. Pressing Modifier+1..9 jumps immediately
// without waiting for the hold threshold. Holding Modifier for ~200ms reveals
// right-edge 1..9 keycaps while dimming and desaturating competing pill badges
// to quiet monochrome gray without shifting layout.
type WorkspaceJumpOptions struct {
	// Enabled turns on Modifier+1..9 immediate jump and the 200ms keycap
	// spotlight when OnSelectSession is supplied. ForceActive also supports
	// previewing keycaps without a selection callback.
	Enabled prop.Bool
	// Modifier selects the held modifier key (default ui.Alt; host-customizable).
	Modifier ui.Modifiers
	// ForceActive programmatically engages the jump keycap spotlight (useful
	// for touch or preview simulation controls).
	ForceActive prop.Bool
}

// WorkspaceWorktreePeekOptions configures the hold-modifier worktree summary
// perspective spotlight on a [WorkspaceTree]. Holding Modifier for ~200ms
// surfaces folded-style summaries on every worktree row while dimming and
// desaturating child sessions into a quiet background without collapsing the
// tree. Project headers remain free of rollup counts.
type WorkspaceWorktreePeekOptions struct {
	// Enabled turns on the 200ms worktree perspective spotlight.
	Enabled prop.Bool
	// Modifier selects the held modifier chord (default ui.Alt|ui.Shift;
	// host-customizable).
	Modifier ui.Modifiers
	// ForceActive programmatically engages the worktree perspective spotlight
	// (useful for touch or preview simulation controls).
	ForceActive prop.Bool
}

type workspaceSpotlightMode uint8

const (
	workspaceSpotlightNone workspaceSpotlightMode = iota
	workspaceSpotlightJump
	workspaceSpotlightWorktree
)

var workspaceJumpKeys = [9]ui.Key{
	ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5,
	ui.Key6, ui.Key7, ui.Key8, ui.Key9,
}

func (v *workspaceView) bindSpotlight() {
	c := ui.Current()
	jumpMod := v.o.Jump.Modifier
	if jumpMod == 0 {
		jumpMod = ui.Alt
	}
	peekMod := v.o.WorktreePeek.Modifier
	if peekMod == 0 {
		peekMod = ui.Alt | ui.Shift
	}

	var holdCancel func()
	stopHold := func() {
		if holdCancel != nil {
			holdCancel()
			holdCancel = nil
		}
	}
	ui.OnCleanup(stopHold)

	readers.WatchInt(func() int {
		a := v.availability.Get()
		if a.Disabled || !a.InView || a.Hidden || v.drag.moving.Get() {
			return 0
		}
		jumpEnabled := prop.ReadBool(v.o.Jump.Enabled)
		peekEnabled := prop.ReadBool(v.o.WorktreePeek.Enabled) && v.o.ShowWorktrees
		held := c.Modifiers() & (ui.Ctrl | ui.Shift | ui.Alt | ui.Super)
		switch {
		case jumpEnabled && prop.ReadBool(v.o.Jump.ForceActive):
			return int(workspaceSpotlightJump)<<1 | 1
		case peekEnabled && prop.ReadBool(v.o.WorktreePeek.ForceActive):
			return int(workspaceSpotlightWorktree)<<1 | 1
		case peekEnabled && held == peekMod:
			return int(workspaceSpotlightWorktree) << 1
		case jumpEnabled && v.o.OnSelectSession != nil && held == jumpMod:
			return int(workspaceSpotlightJump) << 1
		}
		return 0
	}, func(next, _ int) {
		stopHold()
		mode := workspaceSpotlightMode(next >> 1)
		force := next&1 != 0
		if force {
			v.mode.Set(mode)
			return
		}
		v.mode.Set(workspaceSpotlightNone)
		if mode != workspaceSpotlightNone {
			holdCancel = c.After(theme.DurationNormal, func() {
				holdCancel = nil
				if !v.blocked() && !v.drag.moving.Peek() {
					v.mode.Set(mode)
				}
			})
		}
	})

	mount.KeyedInt(func() int {
		m := v.model.Get()
		a := v.availability.Get()
		if m == nil || !prop.ReadBool(v.o.Jump.Enabled) || !a.InView || a.Hidden || a.Disabled || v.o.OnSelectSession == nil {
			return 0
		}
		return m.plan.JumpCount
	}, func(count int) {
		for i := range count {
			ui.Shortcut(jumpMod, workspaceJumpKeys[i], func() {
				if v.blocked() || v.drag.active() || !readers.PeekBool(v.o.Jump.Enabled) {
					return
				}
				m := v.model.Peek()
				if i < m.plan.JumpCount && v.o.OnSelectSession != nil {
					target := m.plan.JumpTargets[i]
					v.o.OnSelectSession(target.ProjectID, target.WorktreeID, target.SessionID)
				}
			})
		}
	})
}

// Keep the visible counts in shell, worker, running order. Empty counts
// consume no space so a lone badge always reaches the trailing edge.
func renderWorkspaceRollupBadges(
	shells, workers, running int,
	tint theme.Tint,
	dimSpotlight bool,
	pressed ui.Reader[bool],
	hidden func() bool,
) {
	if shells <= 0 && workers <= 0 && running <= 0 {
		return
	}
	opacity := float32(1)
	if dimSpotlight {
		tint = theme.TintPercent(0)
		opacity = workspaceJumpDimOpacity
	}
	width := func(count int, slot float32) s.Attr {
		if count > workspaceBadgeCountMax {
			return s.MinWidth(slot)
		}
		return s.Width(slot)
	}
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceInline), s.Opacity(func() float32 {
		if hidden() {
			return 0
		}
		return opacity
	})).IgnoreInput(func() bool {
		// Keep badge tooltips at rest, but let the row observe releases
		// when a press moves from its padding onto a badge.
		return hidden() || pressed.Get()
	}).Children(func() {
		if shells > 0 {
			session.ShellBadge(shells, session.ShellBadgeOptions{
				Max: workspaceBadgeCountMax,
			}).Style(width(shells, 35))
		}
		if workers > 0 {
			session.WorkerBadge(workers, session.WorkerBadgeOptions{
				Max:  workspaceBadgeCountMax,
				Tint: func() theme.Tint { return tint },
			}).Style(width(workers, workspaceWorkerSlotWidth))
		}
		if running > 0 {
			session.RunningBadge(running, session.RunningBadgeOptions{
				Max:  workspaceBadgeCountMax,
				Tint: func() theme.Tint { return tint },
			}).Style(width(running, workspaceTailSlotWidth))
		}
	})
}

func renderWorkspaceJumpKeycap(slot int) ui.Element {
	return shortcut.Kbd(strconv.Itoa(slot), shortcut.KbdOptions{
		Size: shortcut.CapSmall,
	})
}
