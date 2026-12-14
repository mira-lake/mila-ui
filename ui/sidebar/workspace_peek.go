package sidebar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	// spotlight.
	Enabled bool
	// Modifier selects the held modifier key (default ui.Alt; host-customizable).
	Modifier ui.Modifiers
	// ForceActive programmatically engages the jump keycap spotlight (useful
	// for touch or preview simulation controls).
	ForceActive bool
}

// WorkspaceWorktreePeekOptions configures the hold-modifier worktree summary
// perspective spotlight on a [WorkspaceTree]. Holding Modifier for ~200ms
// surfaces folded-style [>_ N][• N][● N] summaries on every worktree row while
// dimming and desaturating child sessions into a quiet background without
// collapsing the tree. Project headers remain free of rollup counts.
type WorkspaceWorktreePeekOptions struct {
	// Enabled turns on the 200ms worktree perspective spotlight.
	Enabled bool
	// Modifier selects the held modifier chord (default ui.Alt|ui.Shift;
	// host-customizable).
	Modifier ui.Modifiers
	// ForceActive programmatically engages the worktree perspective spotlight
	// (useful for touch or preview simulation controls).
	ForceActive bool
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
	type chord struct {
		mode  workspaceSpotlightMode
		force bool
	}
	readers.WatchSnapshot(func() chord {
		o := v.source.Get().o
		if o.Disabled || !v.visible.Get() || c.WindowHidden().Get() {
			return chord{}
		}
		jump, peek := o.Jump.Modifier, o.WorktreePeek.Modifier
		if jump == 0 {
			jump = ui.Alt
		}
		if peek == 0 {
			peek = ui.Alt | ui.Shift
		}
		held := c.Modifiers() & (ui.Ctrl | ui.Shift | ui.Alt | ui.Super)
		switch {
		case o.Jump.Enabled && o.Jump.ForceActive:
			return chord{workspaceSpotlightJump, true}
		case o.WorktreePeek.Enabled && o.ShowWorktrees && o.WorktreePeek.ForceActive:
			return chord{workspaceSpotlightWorktree, true}
		case o.WorktreePeek.Enabled && o.ShowWorktrees && held == peek:
			return chord{mode: workspaceSpotlightWorktree}
		case o.Jump.Enabled && held == jump:
			return chord{mode: workspaceSpotlightJump}
		}
		return chord{}
	}, func(next, _ chord) {
		v.mode.Set(workspaceSpotlightNone)
		if next.force {
			v.mode.Set(next.mode)
		} else if next.mode != workspaceSpotlightNone {
			cancel := c.After(theme.DurationNormal, func() {
				if !v.blocked() {
					v.mode.Set(next.mode)
				}
			})
			ui.OnCleanup(cancel)
		}
	})
	type keys struct {
		mod   ui.Modifiers
		count int
	}
	mount.Keyed(func() keys {
		o := v.source.Get().o
		m := v.model.Get()
		if m == nil || !o.Jump.Enabled || !v.visible.Get() || c.WindowHidden().Get() || o.Disabled || o.OnSelectSession == nil {
			return keys{}
		}
		mod := o.Jump.Modifier
		if mod == 0 {
			mod = ui.Alt
		}
		return keys{mod, m.plan.JumpCount}
	}, func(k keys) {
		for i := range k.count {
			ui.Shortcut(k.mod, workspaceJumpKeys[i], func() {
				if v.blocked() || !v.visible.Peek() {
					return
				}
				m := v.model.Peek()
				o := m.src.o
				if i < m.plan.JumpCount && o.Jump.Enabled && o.OnSelectSession != nil {
					target := m.plan.JumpTargets[i]
					o.OnSelectSession(target.ProjectID, target.WorktreeID, target.SessionID)
				}
			})
		}
	})
}

// renderWorkspaceRollupBadges renders right-anchored count rollups in strict
// rarity-to-frequency 3-slot order: [active shells] -> [purple workers] -> [running].
// Counts above 9 cap at "9+" so single-digit badges share uniform 28-DIP Slot 2
// and Slot 1 widths with equal inter-pill spacing and zero shift on expand.
func renderWorkspaceRollupBadges(
	shells, workers, running int,
	showFoldedStats, hideWorkerBadges bool,
	tint theme.Tint,
	dimSpotlight, fadeOut bool,
) {
	if dimSpotlight {
		tint = theme.TintPercent(0)
	}
	showWorkers := showFoldedStats && !hideWorkerBadges && workers > 0
	showRunning := showFoldedStats && running > 0
	if shells <= 0 && !showWorkers && !showRunning {
		return
	}
	reserveWorkerSlot := !hideWorkerBadges && (showWorkers || shells > 0)
	width := func(count int, slot float32) s.Attr {
		if count > workspaceBadgeCountMax {
			return s.MinWidth(slot)
		}
		return s.Width(slot)
	}
	badges := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceInline))
	if fadeOut {
		badges.Style(s.Opacity(0)).IgnoreInput(true)
	} else if dimSpotlight {
		badges.Style(ui.LiveOpacity(workspaceJumpDimOpacity))
	}
	badges.Children(func() {
		if shells > 0 {
			if sb := status.SessionShellBadge(shells, status.SessionShellBadgeOptions{
				Max: workspaceBadgeCountMax,
			}); sb.Valid() {
				sb.Style(width(shells, 35))
			}
		}
		if reserveWorkerSlot {
			ui.Row().Style(width(workers, workspaceWorkerSlotWidth), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center)).Children(func() {
				if showWorkers {
					if wb := status.SessionWorkerBadge(workers, status.SessionWorkerBadgeOptions{
						Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
						Max:  workspaceBadgeCountMax,
						Tint: func() theme.Tint { return tint },
					}); wb.Valid() {
						wb.Style(width(workers, workspaceWorkerSlotWidth))
					}
				}
			})
		}
		ui.Row().Style(width(running, workspaceTailSlotWidth), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			if showRunning {
				if rb := status.SessionRunningBadge(running, status.SessionRunningBadgeOptions{
					Max:  workspaceBadgeCountMax,
					Tint: func() theme.Tint { return tint },
				}); rb.Valid() {
					rb.Style(width(running, workspaceTailSlotWidth))
				}
			}
		})
	})
}

func renderWorkspaceJumpKeycap(slot int) ui.Element {
	return shortcut.Kbd(strconv.Itoa(slot), shortcut.KbdOptions{
		Size: shortcut.CapSmall,
	})
}
