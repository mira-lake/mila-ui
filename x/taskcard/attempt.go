package taskcard

import "github.com/mira-lake/mila-ui/ui/prop"

// Attempt is the original dispatch envelope. Treat it as immutable after sending.
// A retry gets a new ID and retains the previous envelope.
// SourceID and TargetID identify the actual conversations. Source and Target
// are their host-resolved display names, never inferred from Instruction.
// Model, Effort and DispatchedAt are optional, caller-formatted secondary facts.
type Attempt struct {
	// TaskID identifies the logical task across dispatch attempts.
	TaskID string
	// ID uniquely identifies this dispatch attempt.
	ID string
	// PreviousID optionally identifies the superseded attempt for a retry.
	PreviousID string
	// SourceID identifies the originating conversation.
	SourceID string
	// TargetID identifies the receiving conversation.
	TargetID string
	// Title is the short summary shown in the card header.
	Title string
	// Instruction is the full dispatched prompt text shown in the body and copied by Copy.
	Instruction string
	// Source is the host-resolved display name of the originating conversation.
	Source string
	// Target is the host-resolved display name of the receiving conversation.
	Target string
	// Model is an optional caller-formatted model name shown above the instruction body.
	Model string
	// Effort is an optional caller-formatted reasoning effort shown above the instruction body.
	Effort string
	// DispatchedAt is an optional caller-formatted dispatch timestamp shown above the instruction body.
	DispatchedAt string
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
	// Phase reports the observed lifecycle phase of this attempt.
	Phase Phase
	// Attention reports whether the attempt needs user attention independently of Phase.
	Attention bool
	// Unread reports whether unread updates exist independently of Phase and Attention.
	Unread bool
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
	// TaskID identifies the task associated with the activated card.
	TaskID string
	// AttemptID identifies the attempt associated with the activated card.
	AttemptID string
	// Kind identifies which host navigation action the user activated.
	Kind IntentKind
}

// Actions supplies only capabilities the host can actually adopt. Nil or empty
// labels omit unavailable destinations. OnIntent runs on activation, never on
// rendering. Copy uses the native clipboard receipt and always copies the full
// Instruction.
type Actions struct {
	// Session supplies the accessible label for the open-session action; nil or
	// empty hides it. Tool-row Sent cards (Options.Side == Sent with a non-empty
	// Options.ToolName) also require a non-empty Attempt.TargetID before
	// exposing the action.
	Session prop.Text
	// Origin supplies the accessible label for the open-origin action on Received cards; nil or empty hides it.
	Origin prop.Text
	// Details supplies the accessible label for the open-details action; nil or empty hides it.
	Details prop.Text
	// OnIntent runs when the user activates an available navigation action.
	OnIntent func(Intent)
}
