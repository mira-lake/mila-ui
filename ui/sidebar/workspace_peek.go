package sidebar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DefaultWorkspaceBadgeTint is the restrained default saturation applied to
// session and worktree pill badges when BadgeTintIntensity is left zero.
const DefaultWorkspaceBadgeTint float32 = 0.60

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

type workspaceJumpTarget struct {
	projectID  string
	worktreeID string
	sessionID  string
}

type workspaceSpotlightFrame struct {
	mode        workspaceSpotlightMode
	jumpMod     ui.Modifiers
	badgeTint   float32
	badgeMono   bool
	jumpCount   int
	jumpTargets [9]workspaceJumpTarget
	labels      workspaceLabelTemplates
}

var workspaceJumpKeys = [9]ui.Key{
	ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5,
	ui.Key6, ui.Key7, ui.Key8, ui.Key9,
}

func resolveWorkspaceSpotlight(c *ui.Context, motion *workspaceMotionState, o WorkspaceTreeOptions, disabled bool) workspaceSpotlightFrame {
	jumpMod := o.Jump.Modifier
	if jumpMod == 0 {
		jumpMod = ui.Alt
	}
	wtMod := o.WorktreePeek.Modifier
	if wtMod == 0 {
		wtMod = ui.Alt | ui.Shift
	}
	tint := o.BadgeTintIntensity
	if !o.MonochromeBadges && tint <= 0 {
		tint = DefaultWorkspaceBadgeTint
	}
	if tint > 1 {
		tint = 1
	}

	f := workspaceSpotlightFrame{
		jumpMod:   jumpMod,
		badgeTint: tint,
		badgeMono: o.MonochromeBadges,
		labels:    workspaceLabelTemplates{locale: c.Locale()},
	}
	if disabled || c.WindowHidden() {
		motion.holdMode = workspaceSpotlightNone
		motion.holdSince = time.Time{}
		return f
	}

	canJump := o.Jump.Enabled
	canWorktree := o.WorktreePeek.Enabled && o.ShowWorktrees

	switch {
	case canJump && o.Jump.ForceActive:
		motion.holdMode = workspaceSpotlightNone
		motion.holdSince = time.Time{}
		f.mode = workspaceSpotlightJump
		return f
	case canWorktree && o.WorktreePeek.ForceActive:
		motion.holdMode = workspaceSpotlightNone
		motion.holdSince = time.Time{}
		f.mode = workspaceSpotlightWorktree
		return f
	}

	held := c.Modifiers() & (ui.Ctrl | ui.Alt | ui.Shift | ui.Super)
	target := workspaceSpotlightNone
	if canWorktree && held == wtMod {
		target = workspaceSpotlightWorktree
	} else if canJump && held == jumpMod {
		target = workspaceSpotlightJump
	}

	if target == workspaceSpotlightNone {
		motion.holdMode = workspaceSpotlightNone
		motion.holdSince = time.Time{}
		return f
	}

	now := c.Now()
	if motion.holdMode != target || motion.holdSince.IsZero() {
		motion.holdMode = target
		motion.holdSince = now
	}
	if rem := theme.DurationNormal - now.Sub(motion.holdSince); rem > 0 {
		c.After(rem)
	} else {
		f.mode = target
	}
	return f
}

func (f *workspaceSpotlightFrame) nextJumpSlot(projID, wtID, sessID string) int {
	if f.jumpCount >= len(f.jumpTargets) {
		return 0
	}
	f.jumpTargets[f.jumpCount] = workspaceJumpTarget{
		projectID:  projID,
		worktreeID: wtID,
		sessionID:  sessID,
	}
	f.jumpCount++
	return f.jumpCount
}

func bindWorkspaceJumpShortcuts(c *ui.Context, f *workspaceSpotlightFrame, o WorkspaceTreeOptions, disabled bool) {
	if !o.Jump.Enabled || disabled || c.WindowHidden() || o.OnSelectSession == nil {
		return
	}
	for i := 0; i < f.jumpCount; i++ {
		target := f.jumpTargets[i]
		c.OnWindowShortcut(f.jumpMod, workspaceJumpKeys[i], func() {
			o.OnSelectSession(target.projectID, target.worktreeID, target.sessionID)
		})
	}
}

// renderWorkspaceRollupBadges renders right-anchored count rollups in strict
// rarity-to-frequency 3-slot order: [active shells] -> [purple workers] -> [running].
// Counts above 9 cap at "9+" so single-digit badges share uniform 28-DIP Slot 2
// and Slot 1 widths with equal inter-pill spacing and zero shift on expand.
func renderWorkspaceRollupBadges(
	c *ui.Context,
	shells, workers, running int,
	showFoldedStats, hideWorkerBadges bool,
	tint float32,
	monochrome, dimSpotlight, fadeOut bool,
) {
	showWorkers := showFoldedStats && !hideWorkerBadges && workers > 0
	showRunning := showFoldedStats && running > 0
	if shells <= 0 && !showWorkers && !showRunning {
		return
	}
	reserveWorkerSlot := !hideWorkerBadges && (showWorkers || shells > 0)
	badges := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline)
	if fadeOut {
		badges.Opacity(0).IgnoreInput(true)
	} else if dimSpotlight {
		badges.Opacity(workspaceJumpDimOpacity)
	}
	badges.Children(func() {
		if shells > 0 {
			if sb := status.SessionShellBadge(c, status.SessionShellBadgeOptions{
				Count: shells,
				Max:   workspaceBadgeCountMax,
			}); sb.Valid() {
				sb.MinWidth(workspaceTailSlotWidth)
			}
		}
		if reserveWorkerSlot {
			ui.Row(c).MinWidth(workspaceWorkerSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if showWorkers {
					if wb := status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
						Count:         workers,
						Tone:          status.SessionWorkerActive,
						Max:           workspaceBadgeCountMax,
						TintIntensity: tint,
						Monochrome:    monochrome || dimSpotlight,
					}); wb.Valid() {
						wb.MinWidth(workspaceWorkerSlotWidth)
					}
				}
			})
		}
		ui.Row(c).MinWidth(workspaceTailSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			if showRunning {
				if rb := status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{
					Count:         running,
					Max:           workspaceBadgeCountMax,
					TintIntensity: tint,
					Monochrome:    monochrome || dimSpotlight,
				}); rb.Valid() {
					rb.MinWidth(workspaceTailSlotWidth)
				}
			}
		})
	})
}

func renderWorkspaceJumpKeycap(c *ui.Context, slot int) ui.Element {
	return shortcut.Kbd(c, strconv.Itoa(slot), shortcut.KbdOptions{
		Size: shortcut.CapSmall,
	})
}
