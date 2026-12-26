package session

// CollabRelation classifies a session's lineage relationship to a focal
// session in collaboration panels and companion cards.
type CollabRelation string

const (
	// CollabRelationParent identifies the dispatching or parent session.
	CollabRelationParent CollabRelation = "parent"
	// CollabRelationCurrent identifies the active focal session.
	CollabRelationCurrent CollabRelation = "current"
	// CollabRelationSibling identifies a peer session sharing the same parent or
	// worktree.
	CollabRelationSibling CollabRelation = "sibling"
	// CollabRelationChildSession identifies an independent child session or
	// child worktree worker dispatched from the focal session.
	CollabRelationChildSession CollabRelation = "child-session"
	// CollabRelationSubagent identifies a lightweight subagent with no expansion control.
	// At the third level and deeper, hidden active descendants count toward
	// (+N). Subscribed descendants propagate their status upward, and
	// completed descendants appear in the completed section.
	CollabRelationSubagent CollabRelation = "subagent"
)

// CollabSubscription is the strictly binary monitoring state for a session:
// actively watched/subscribed versus detached/unwatched. It is orthogonal to
// CollabOrigin (how the session was spawned).
type CollabSubscription string

const (
	// CollabSubscriptionSubscribed marks a watched session with live notifications,
	// collapsed status bubbling, and (for Layer-2 child sessions) expansion of
	// direct Layer-3 children up to the three-layer depth ceiling.
	CollabSubscriptionSubscribed CollabSubscription = "subscribed"
	// CollabSubscriptionUnwatched marks a detached or notify-off session rendered
	// as a single-line entry without status forwarding or descendant expansion.
	CollabSubscriptionUnwatched CollabSubscription = "unwatched"
)

// CollabDeliveryMode selects how updates from a subscribed member are delivered
// back to the focal session.
type CollabDeliveryMode string

const (
	// CollabDeliveryQueued queues updates for delivery after the focal session's
	// current turn completes. It is the default for subscribed child and sibling sessions.
	CollabDeliveryQueued CollabDeliveryMode = "queued"
	// CollabDeliveryImmediate injects updates directly into the focal session's
	// active turn. It is the default for subagents.
	CollabDeliveryImmediate CollabDeliveryMode = "immediate"
)

// CollabOrigin classifies how a session was spawned, orthogonally to its live
// CollabSubscription state.
type CollabOrigin string

const (
	// CollabOriginFresh indicates a session started with a clean context; it is
	// the zero value and renders no origin badge.
	CollabOriginFresh CollabOrigin = ""
	// CollabOriginFork indicates a same-model context fork.
	CollabOriginFork CollabOrigin = "fork"
	// CollabOriginCrossModelFork indicates a cross-model summary or context fork.
	CollabOriginCrossModelFork CollabOrigin = "cross-model-fork"
)
