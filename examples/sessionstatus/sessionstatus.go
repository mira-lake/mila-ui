// Package sessionstatusexamples contains canonical, compilable Mila UI session status
// and runtime badge usage examples.
package sessionstatusexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
)

// SessionStatus01 demonstrates a session program tag paired with session status dots
// and localized status text.
//
//mila:example SessionStatus-01
func SessionStatus01(observedTone session.Tone, queuePaused bool) {
	// Session row status
	session.ProgramTag("Codex", true)
	session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
		Unread:           prop.True,
		QueuePaused:      prop.False,
		ReservePauseSlot: true,
	})

	// Supply the observed tone and optional queue pause flag
	session.StatusDot(func() session.Tone { return observedTone }, session.StatusOptions{
		QueuePaused:      prop.Flag(queuePaused),
		ReservePauseSlot: true,
	})
	ui.Text(func() string { return session.StatusText(observedTone) })
}

// SessionStatus02 demonstrates worktree badges, runtime tags across execution kinds,
// and active/family worker count badges.
//
//mila:example SessionStatus-02
func SessionStatus02(activeWorkers, familyTotal int) {
	// Combined session row badges
	session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
	session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{})
	session.WorkerBadge(3, session.WorkerBadgeOptions{
		Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
	})

	// Runtime kinds
	session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{})
	session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeCLI }, session.RuntimeOptions{})
	session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeExec }, session.RuntimeOptions{})
	session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeShell }, session.RuntimeOptions{
		Profile: prop.Str("zsh"),
	})

	// Worker and worktree badges
	session.WorkerBadge(activeWorkers, session.WorkerBadgeOptions{
		Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
	})
	session.WorkerBadge(familyTotal, session.WorkerBadgeOptions{
		Tone: func() session.WorkerBadgeTone { return session.WorkerFamily },
	})
	session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
}
