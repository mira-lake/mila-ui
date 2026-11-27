package sidebar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkspacePeekOptions configures the hold-modifier tactical peek HUD on a
// [WorkspaceTree]. Holding Modifier for ~200ms reveals restrained single-digit
// jump keycaps, aligned session runtime tags, and project/worktree count
// rollups without flickering on rapid shortcuts. Pressing Modifier+1..9 jumps
// immediately without waiting for the visual peek threshold.
type WorkspacePeekOptions struct {
	// Enabled turns on the modifier peek HUD and numeric 1..9 session jump.
	Enabled bool
	// Modifier selects the held modifier key (default ui.Alt; host-customizable).
	Modifier ui.Modifiers
	// ForceActive programmatically engages the peek HUD (useful for touch or
	// preview simulation controls).
	ForceActive bool
	// HideJumpKeycaps omits 1..9 keycaps and numeric jump bindings.
	HideJumpKeycaps bool
	// HideRuntimeTags omits revealing all session runtime tags during peek.
	HideRuntimeTags bool
	// HideSummaryRollups omits showing project and expanded-worktree count
	// rollups during peek.
	HideSummaryRollups bool
}

type workspaceJumpTarget struct {
	projectID  string
	worktreeID string
	sessionID  string
}

type workspacePeekFrame struct {
	active      bool
	showKeycaps bool
	showRuntime bool
	showRollups bool
	modifier    ui.Modifiers
	jumpCount   int
	jumpTargets [9]workspaceJumpTarget
}

var workspaceJumpKeys = [9]ui.Key{
	ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5,
	ui.Key6, ui.Key7, ui.Key8, ui.Key9,
}

func resolveWorkspacePeek(c *ui.Context, motion *workspaceMotionState, o WorkspaceTreeOptions, disabled bool) workspacePeekFrame {
	mod := o.Peek.Modifier
	if mod == 0 {
		mod = ui.Alt
	}
	f := workspacePeekFrame{modifier: mod}
	if !o.Peek.Enabled || disabled || c.WindowHidden() {
		motion.peekHoldSince = time.Time{}
		return f
	}
	if o.Peek.ForceActive {
		motion.peekHoldSince = time.Time{}
		f.active = true
	} else {
		held := c.Modifiers() & (ui.Ctrl | ui.Alt | ui.Shift | ui.Super)
		if held == mod {
			now := c.Now()
			if motion.peekHoldSince.IsZero() {
				motion.peekHoldSince = now
			}
			if rem := theme.DurationNormal - now.Sub(motion.peekHoldSince); rem > 0 {
				c.After(rem)
			} else {
				f.active = true
			}
		} else {
			motion.peekHoldSince = time.Time{}
		}
	}
	if f.active {
		f.showKeycaps = !o.Peek.HideJumpKeycaps
		f.showRuntime = !o.Peek.HideRuntimeTags
		f.showRollups = !o.Peek.HideSummaryRollups
	}
	return f
}

func (f *workspacePeekFrame) nextJumpSlot(projID, wtID, sessID string) int {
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

func bindWorkspaceJumpShortcuts(c *ui.Context, f *workspacePeekFrame, o WorkspaceTreeOptions, disabled bool) {
	if !o.Peek.Enabled || o.Peek.HideJumpKeycaps || disabled || c.WindowHidden() || o.OnSelectSession == nil {
		return
	}
	for i := 0; i < f.jumpCount; i++ {
		target := f.jumpTargets[i]
		c.OnWindowShortcut(f.modifier, workspaceJumpKeys[i], func() {
			o.OnSelectSession(target.projectID, target.worktreeID, target.sessionID)
		})
	}
}

func workspaceProjectSummary(p *WorkspaceProject) (shells, workers, running int) {
	if len(p.Worktrees) > 0 {
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if w.ActiveShells > 0 {
				shells += w.ActiveShells
			}
			r, wk := workspaceWorktreeSummary(w)
			running += r
			workers += wk
		}
		return shells, workers, running
	}
	for si := range p.Sessions {
		s := &p.Sessions[si]
		if s.Exiting {
			continue
		}
		if s.Status.Tone == status.SessionRunning || s.Status.Tone == status.SessionInterrupting {
			running++
		}
		if s.ActiveWorkers > 0 {
			workers += s.ActiveWorkers
		}
	}
	return shells, workers, running
}

// renderWorkspaceRollupBadges renders right-anchored count rollups in strict
// rarity-to-frequency order: [active shells] -> [purple workers] -> [running].
func renderWorkspaceRollupBadges(c *ui.Context, shells, workers, running int, showFoldedStats, hideWorkerBadges, fadeOut bool) {
	showWorkers := showFoldedStats && !hideWorkerBadges && workers > 0
	showRunning := showFoldedStats && running > 0
	if shells <= 0 && !showWorkers && !showRunning {
		return
	}
	badges := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline)
	if fadeOut {
		badges.Opacity(0).IgnoreInput(true)
	}
	badges.Children(func() {
		if shells > 0 {
			status.SessionShellBadge(c, status.SessionShellBadgeOptions{Count: shells})
		}
		if showWorkers {
			status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
				Count: workers,
				Tone:  status.SessionWorkerActive,
			})
		}
		if showRunning {
			ui.Row(c).MinWidth(workspaceTailSlotWidth).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{Count: running})
			})
		}
	})
}

func renderWorkspaceJumpKeycap(c *ui.Context, slot int) ui.Element {
	return shortcut.Kbd(c, strconv.Itoa(slot), shortcut.KbdOptions{
		Size: shortcut.CapSmall,
	})
}
