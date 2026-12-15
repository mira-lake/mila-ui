// Package sessionstatusexamples contains canonical, compilable Mila UI session status
// and runtime badge usage examples.
package sessionstatusexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

// SessionStatus01 demonstrates a session program tag paired with session status dots
// and localized status text.
//
//mila:example SessionStatus-01
func SessionStatus01(observedTone status.SessionTone, queuePaused bool) {
	// Session row status
	status.SessionProgramTag("Codex", true)
	status.SessionStatusDot(func() status.SessionTone { return status.SessionRunning }, status.SessionStatusOptions{
		Unread:           prop.True,
		QueuePaused:      prop.False,
		ReservePauseSlot: true,
	})

	// Supply the observed tone and optional queue pause flag
	status.SessionStatusDot(func() status.SessionTone { return observedTone }, status.SessionStatusOptions{
		QueuePaused:      prop.Flag(queuePaused),
		ReservePauseSlot: true,
	})
	ui.Text(func() string { return status.SessionStatusText(observedTone) })
}

// SessionStatus02 demonstrates worktree badges, runtime tags across execution kinds,
// and active/family worker count badges.
//
//mila:example SessionStatus-02
func SessionStatus02(activeWorkers, familyTotal int) {
	// Combined session row badges
	status.SessionWorktreeBadge("feat/session-nav", status.SessionWorktreeOptions{})
	status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeAgent }, status.SessionRuntimeOptions{})
	status.SessionWorkerBadge(3, status.SessionWorkerBadgeOptions{
		Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
	})

	// Runtime kinds
	status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeAgent }, status.SessionRuntimeOptions{})
	status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeCLI }, status.SessionRuntimeOptions{})
	status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeExec }, status.SessionRuntimeOptions{})
	status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeShell }, status.SessionRuntimeOptions{
		Profile: prop.Str("zsh"),
	})

	// Worker and worktree badges
	status.SessionWorkerBadge(activeWorkers, status.SessionWorkerBadgeOptions{
		Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
	})
	status.SessionWorkerBadge(familyTotal, status.SessionWorkerBadgeOptions{
		Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerFamily },
	})
	status.SessionWorktreeBadge("feat/session-nav", status.SessionWorktreeOptions{})
}
