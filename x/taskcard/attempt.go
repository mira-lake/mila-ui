package taskcard

import "github.com/mira-lake/mila-ui/ui/prop"

// Attempt is the original dispatch envelope. Treat it as immutable after sending.
// A retry gets a new ID and retains the previous envelope.
// SourceID and TargetID identify the actual conversations. Source and Target
// are their host-resolved display names, never inferred from Instruction.
// Model, Effort and DispatchedAt are optional, caller-formatted secondary facts.
type Attempt struct {
	TaskID, ID, PreviousID      string
	SourceID, TargetID          string
	Title, Instruction          string
	Source, Target              string
	Model, Effort, DispatchedAt string
}

// Phase describes this attempt, independently of its session's later activity.
type Phase uint8

const (
	// Unknown means the host cannot confirm the current state.
	Unknown Phase = iota
	// Dispatched means a dispatch or delivery receipt exists; it does not imply execution.
	Dispatched
	// Queued means the host has explicitly confirmed a queue position.
	Queued
	// Running means execution of this attempt has been observed.
	Running
	// Returned means a result was returned, without asserting acceptance.
	Returned
	// Failed means the host observed this attempt fail.
	Failed
	// Interrupted means execution stopped through interruption.
	Interrupted
	// Canceled means this dispatch was canceled.
	Canceled
)

// Observation contains the host-supplied status of one attempt. Attention is
// independent of execution: a running task may also need attention. Unread is
// separate from both. Rendering and disclosure never acknowledge either flag.
// Progress commentary, results and execution transport belong outside this card.
type Observation struct {
	Phase             Phase
	Attention, Unread bool
}

// Side chooses relationship wording and conversation placement. Sent is leading;
// Received is a trailing input with a 90-percent width cap. Both consume the same Attempt.
type Side uint8

const (
	// Sent presents a dispatch in the originating conversation.
	Sent Side = iota
	// Received presents the same dispatch in the receiving conversation.
	Received
)

// IntentKind identifies an operation for the host to adopt.
type IntentKind uint8

const (
	// OpenSession locates the other endpoint of this attempt.
	OpenSession IntentKind = iota
	// OpenOrigin locates the original dispatch message.
	OpenOrigin
	// OpenDetails locates this attempt's original dispatch envelope.
	OpenDetails
)

// Intent binds an action to its original task and attempt, even after updates.
type Intent struct {
	TaskID, AttemptID string
	Kind              IntentKind
}

// Actions supplies only capabilities the host can actually adopt. Nil or empty
// labels omit unavailable destinations. OnIntent runs on activation, never on
// rendering. Copy uses the native clipboard receipt and always copies the full
// Instruction.
type Actions struct {
	Session, Origin, Details prop.Text
	OnIntent                 func(Intent)
}
