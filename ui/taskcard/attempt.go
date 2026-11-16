package taskcard

// Attempt is the original dispatch envelope. Treat it as immutable after sending.
// A retry gets a new ID and retains the previous envelope and its result.
// Source and Target are host-resolved identities, never inferred from Instruction.
// Model, Effort and DispatchedAt are optional, caller-formatted secondary facts.
type Attempt struct {
	TaskID, ID, PreviousID      string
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
	// Failed means this attempt failed with a host-provided reason.
	Failed
	// Interrupted means execution stopped through interruption.
	Interrupted
	// Canceled means this dispatch was canceled.
	Canceled
)

// Observation contains caller-adopted facts about one attempt. Detail is a short
// current step, reason or last-known fact. ObservedAt is caller-formatted time.
// Result is an actual receipt, including partial results after a stop/failure.
// Attention is orthogonal to Phase: execution may continue while awaiting input.
// Unread is independent of both. Rendering and disclosure never clear it.
type Observation struct {
	Phase                      Phase
	Detail, ObservedAt, Result string
	Attention                  string
	Unread                     bool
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
	// OpenDetails locates this attempt's original instructions and result.
	OpenDetails
	// ResolveAttention locates the actual pending question or confirmation.
	ResolveAttention
	// Retry requests a new linked attempt, leaving this attempt untouched.
	Retry
)

// Intent binds an action to its original task and attempt, even after updates.
type Intent struct {
	TaskID, AttemptID string
	Kind              IntentKind
}

// Actions supplies only capabilities the host can actually adopt. Empty labels
// omit unavailable destinations. OnIntent runs on activation, never on rendering.
// Copy uses the native clipboard receipt and always copies the full Instruction.
type Actions struct {
	Session, Origin, Details, Resolve, Retry string
	OnIntent                                 func(Intent)
}
