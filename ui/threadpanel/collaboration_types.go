package threadpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/status"
)

// CollabRelation classifies a session's lineage relationship to the focal
// session inspected by CollaborationPanel.
type CollabRelation string

const (
	// CollabRelationParent identifies the dispatching or parent session.
	CollabRelationParent CollabRelation = "parent"
	// CollabRelationCurrent identifies the active focal session.
	CollabRelationCurrent CollabRelation = "current"
	// CollabRelationSibling identifies a peer session sharing the same parent or
	// worktree. Sibling rows stay flat in the Context section.
	CollabRelationSibling CollabRelation = "sibling"
	// CollabRelationChildSession identifies an independent child session or
	// child worktree worker dispatched from the focal session.
	CollabRelationChildSession CollabRelation = "child-session"
	// CollabRelationSubagent identifies a lightweight subagent leaf terminator
	// that never expands further descendants.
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

// CollabFilter selects whether CollaborationPanel hides settled items or shows
// the collapsible completed section at the bottom.
type CollabFilter string

const (
	// CollabFilterActive shows context sessions and active dispatched work while
	// hiding completed items unless matched by search. It is the zero-value default.
	CollabFilterActive CollabFilter = "active"
	// CollabFilterAll additionally reveals the collapsed completed section when
	// settled dispatched items exist.
	CollabFilterAll CollabFilter = "all"
)

// CollabMember describes one immutable session or subagent entry rendered by
// CollaborationPanel.
type CollabMember struct {
	// ID uniquely identifies this member within CollaborationData.Members.
	// A non-empty unique ID is required to enable member-level callbacks and
	// trailing row actions.
	ID string
	// ParentID identifies the parent member ID within the lineage snapshot.
	ParentID string
	// Title is the single-line display name shown for the row. When empty, ID is shown.
	Title string
	// ProviderIcon supplies an optional leading brand or provider icon rendered
	// at theme.IconSmall beside the row's leading alignment slot. When nil, a
	// semantic fallback icon matching Relation and Runtime is rendered instead.
	ProviderIcon *ui.SVG
	// Relation selects the member's lineage role. When empty, a member matching
	// CollaborationData.CurrentID defaults to CollabRelationCurrent and all other
	// members default to CollabRelationChildSession.
	Relation CollabRelation
	// Subscription selects the binary monitoring state (Subscribed vs Unwatched).
	// Subagent rows are always CollabSubscriptionSubscribed. ChildSession rows
	// default to CollabSubscriptionSubscribed and permit CollabSubscriptionUnwatched.
	// Sibling rows default to CollabSubscriptionUnwatched and permit
	// CollabSubscriptionSubscribed. Parent and Current rows stay unwatched.
	Subscription CollabSubscription
	// DeliveryMode selects how updates from a subscribed member are delivered
	// back to the focal session (Queued or Immediate). The zero value resolves to
	// CollabDeliveryImmediate for Subagent rows and CollabDeliveryQueued otherwise.
	DeliveryMode CollabDeliveryMode
	// Origin describes how the session was spawned (Fresh, Fork, or CrossModelFork),
	// independently of Subscription. Zero value (CollabOriginFresh) omits origin metadata.
	Origin CollabOrigin
	// Runtime selects the optional execution environment tag rendered via
	// status.SessionRuntimeTag when CollaborationPrefs.ShowRuntimeTags is enabled
	// and shown in the row hover card. Native subagents and status.RuntimeShell
	// are excluded and normalized to empty.
	Runtime status.SessionRuntimeKind
	// RuntimeLabel optionally carries a custom runtime profile label. Shell
	// runtimes are excluded from CollaborationPanel.
	RuntimeLabel string
	// Tone supplies the host-observed session status dot tone. Empty values and
	// status.SessionUnread normalize to status.SessionIdle so collaboration rows
	// never render unread green indicators.
	Tone status.SessionTone
	// QueuePaused displays the orthogonal pause mark beside the status dot.
	QueuePaused bool
	// Worktree optionally identifies an attached standalone Git worktree or branch
	// shown via status.SessionWorktreeBadge and in the row hover card.
	Worktree string
	// Summary optionally provides a short status, error, or handoff excerpt shown
	// in the row hover card and matched by search.
	Summary string
	// StartedAt records when a member started executing, used with
	// CollaborationData.Now to render active-only tabular elapsed durations on
	// main rows and duration/timestamp metadata in the hover card.
	StartedAt time.Time
	// FinishedAt records when a completed member finished executing, used with
	// StartedAt and CollaborationData.Now to compute total execution duration and
	// relative completion time in the hover card. The zero time means unknown.
	FinishedAt time.Time
	// Duration optionally supplies an explicit total execution duration for a
	// completed member. When positive, it takes precedence over FinishedAt.Sub(StartedAt)
	// in the hover card.
	Duration time.Duration
	// UpdatedAt records when the member was last updated. The zero time means unknown.
	UpdatedAt time.Time
	// Completed marks a settled dispatched item folded into the bottom Completed
	// section in All mode and hidden in Active mode unless matched by search.
	Completed bool
	// CanStop declares explicit host permission to show the per-node Stop action.
	// Stop is rendered only when CanStop is true, CollaborationOptions.OnStop is
	// non-nil, Completed is false, the member is a dispatched ChildSession or
	// Subagent, and its effective Subscription is CollabSubscriptionSubscribed.
	CanStop bool
	// DefaultOpen sets the initial disclosure state for an expandable subscribed
	// child session before the user toggles it.
	DefaultOpen bool
}

// CollaborationData carries the immutable lineage snapshot and reference clock
// rendered by CollaborationPanel.
type CollaborationData struct {
	// Members holds the deduplicated lineage members supplied by the host.
	Members []CollabMember
	// CurrentID highlights the active focal session row and anchors dispatched
	// children whose ParentID equals CurrentID.
	CurrentID string
	// Now is the caller-owned reference clock for deterministic elapsed durations.
	// The zero time disables elapsed readouts.
	Now time.Time
}

// CollaborationState retains caller-owned interactive state for one mounted
// CollaborationPanel instance. Its zero value is ready to use; keep one
// instance per mounted panel and window, and do not copy after first use.
// Call Close when discarding state early; CollaborationPanel also wires Close
// via mount.Bind so transient search and hover-order-hold state resets on unmount.
type CollaborationState struct {
	// SearchOpen toggles the inline search strip directly below the panel header.
	SearchOpen bool
	// Query holds the case-insensitive substring applied to Title, Worktree, and Summary.
	Query string
	// SelectedID records the most recently focused or opened member ID.
	SelectedID string
	// Expanded stores caller-owned disclosure pointers for Layer-2 subscribed child
	// sessions keyed by CollabMember.ID.
	Expanded map[string]*bool
	// CompletedOpen controls disclosure of the bottom Completed section. When nil,
	// CollaborationPanel lazily initializes it to false (collapsed).
	CompletedOpen *bool
	// SectionExpanded records whether bounded sections ("context", "child-sessions",
	// "subagents") have been explicitly expanded past their FitViewport row quota.
	SectionExpanded map[string]bool
	// Scroll retains the vertical and horizontal scroll position of the panel body.
	Scroll ui.ScrollState

	fallbackPrefs        CollaborationPrefs
	filterSel            CollabFilter
	viewportHandle       ui.Handle
	autoContextLimit     int
	autoChildLimit       int
	autoSubagentLimit    int
	filterExpanded       map[string]*bool
	filterCompletedOpen  *bool
	filterKey            string
	orderHold            collabOrderHold
	stopHoldCurrentID    string
	stopHoldCurrentIDSet bool
	stopHolds            map[string]*bool
	searchInput          ui.Handle
	searchButton         ui.Handle
	hoverScope           hovercard.Scope
}

// Close resets transient search, hover card, hold-to-stop, and pointer-hover
// order-hold state while preserving caller-owned CollaborationPrefs,
// Expanded, and CompletedOpen state. It is safe to call on a nil receiver
// or repeatedly, and is also invoked automatically when the panel unmounts.
func (s *CollaborationState) Close() {
	if s == nil {
		return
	}
	s.SearchOpen = false
	s.Query = ""
	s.filterKey = ""
	s.filterExpanded = nil
	s.filterCompletedOpen = nil
	s.stopHoldCurrentID = ""
	s.stopHoldCurrentIDSet = false
	s.stopHolds = nil
	s.orderHold.reset()
	s.hoverScope.Close()
}

func (s *CollaborationState) stopHoldFlag(key string) *bool {
	if s.stopHolds == nil {
		s.stopHolds = make(map[string]*bool)
	}
	if flag := s.stopHolds[key]; flag != nil {
		return flag
	}
	flag := new(bool)
	s.stopHolds[key] = flag
	return flag
}

func (s *CollaborationState) pruneStopHolds(plan collabPlan) {
	if s.stopHoldCurrentIDSet && s.stopHoldCurrentID != plan.currentID {
		s.stopHolds = nil
		s.orderHold.reset()
		s.hoverScope.Close()
		s.stopHoldCurrentID = plan.currentID
		return
	}
	if !s.stopHoldCurrentIDSet {
		s.stopHoldCurrentIDSet = true
		s.stopHoldCurrentID = plan.currentID
		return
	}
	if len(s.stopHolds) == 0 {
		return
	}
	live := make(map[string]bool, len(plan.dispatched)*2)
	for _, node := range plan.dispatched {
		live[node.entry.key] = true
		for _, child := range node.children {
			live[child.entry.key] = true
		}
	}
	for key := range s.stopHolds {
		if !live[key] {
			delete(s.stopHolds, key)
		}
	}
}

// CollaborationAutoLimits reports the active FitViewport per-section visible
// row quotas (0 means no automatic truncation for that section).
func (s *CollaborationState) CollaborationAutoLimits() (contextLimit, childLimit, subagentLimit int) {
	if s == nil {
		return 0, 0, 0
	}
	return s.autoContextLimit, s.autoChildLimit, s.autoSubagentLimit
}

func (s *CollaborationState) ensureDefaults() {
	if s.CompletedOpen == nil {
		open := false
		s.CompletedOpen = &open
	}
	if s.SectionExpanded == nil {
		s.SectionExpanded = make(map[string]bool)
	}
}

func (s *CollaborationState) disclosure(id string, defaultOpen, searching, autoOpen bool) *bool {
	if searching {
		if s.filterExpanded == nil {
			s.filterExpanded = make(map[string]*bool)
		}
		if ptr := s.filterExpanded[id]; ptr != nil {
			return ptr
		}
		open := autoOpen
		if !open && s.Expanded != nil && s.Expanded[id] != nil {
			open = *s.Expanded[id]
		} else if !open {
			open = defaultOpen
		}
		s.filterExpanded[id] = &open
		return &open
	}
	if s.Expanded == nil {
		s.Expanded = make(map[string]*bool)
	}
	if ptr := s.Expanded[id]; ptr != nil {
		return ptr
	}
	open := defaultOpen
	s.Expanded[id] = &open
	return &open
}

func (s *CollaborationState) completedDisclosure(searching bool) *bool {
	s.ensureDefaults()
	if !searching {
		return s.CompletedOpen
	}
	if s.filterCompletedOpen == nil {
		open := true
		s.filterCompletedOpen = &open
	}
	return s.filterCompletedOpen
}

// CollaborationOptions configures persistent preferences, accessibility
// labeling, motion preference, header actions, and host intent callbacks for
// CollaborationPanel.
type CollaborationOptions struct {
	// Prefs optionally supplies caller-owned persistent filter and runtime-tag
	// visibility preferences. When nil, CollaborationPanel uses an internal
	// per-state fallback.
	Prefs *CollaborationPrefs
	// OnPrefsChange reports updated persistent CollaborationPrefs snapshots when
	// the user switches the Active/All filter or toggles inline runtime tags.
	OnPrefsChange func(CollaborationPrefs)
	// Label overrides the accessible region label. When empty, the localized
	// collaboration panel title is used.
	Label string
	// FitViewport balances visible row quotas evenly across Context, Child Sessions,
	// and Subagents so all present sections fit together within one viewport height
	// until the user explicitly expands a section or searches.
	FitViewport bool
	// ReduceMotion disables local transitions and status dot motion in addition
	// to system reduced-motion preferences.
	ReduceMotion bool
	// Actions optionally renders extra trailing controls in the 36-DIP header
	// before the runtime-tags and search toggle buttons.
	Actions func(*ui.Context)
	// OnOpen reports row activation (pointer click, Enter, or Space) for id.
	OnOpen func(id string)
	// OnOpenInTab optionally enables the trailing open-in-tab row action for id.
	OnOpenInTab func(id string)
	// OnToggleSubscription optionally enables a quiet trailing bell/bell-off
	// toggle on active independent sessions (Sibling, ChildSession) to request
	// switching their binary CollabSubscription state. Parent, Current, Subagent,
	// and Completed rows never expose a subscription toggle.
	OnToggleSubscription func(id string, subscribed bool)
	// OnStop optionally enables the per-node hold-to-stop button strictly for
	// active, subscribed dispatched members whose CollabMember.CanStop is true.
	OnStop func(id string)
}

func normalizeCollabFilter(filter CollabFilter) CollabFilter {
	if filter == CollabFilterAll {
		return CollabFilterAll
	}
	return CollabFilterActive
}

func normalizeCollabRelation(rel CollabRelation, id, currentID string) CollabRelation {
	switch rel {
	case CollabRelationParent,
		CollabRelationCurrent,
		CollabRelationSibling,
		CollabRelationChildSession,
		CollabRelationSubagent:
		return rel
	default:
		if currentID != "" && id == currentID {
			return CollabRelationCurrent
		}
		return CollabRelationChildSession
	}
}

func effectiveCollabSubscription(rel CollabRelation, sub CollabSubscription) CollabSubscription {
	switch rel {
	case CollabRelationSubagent:
		return CollabSubscriptionSubscribed
	case CollabRelationChildSession:
		if sub == CollabSubscriptionUnwatched {
			return CollabSubscriptionUnwatched
		}
		return CollabSubscriptionSubscribed
	case CollabRelationSibling:
		if sub == CollabSubscriptionSubscribed {
			return CollabSubscriptionSubscribed
		}
		return CollabSubscriptionUnwatched
	default:
		return CollabSubscriptionUnwatched
	}
}

func effectiveCollabDeliveryMode(rel CollabRelation, mode CollabDeliveryMode) CollabDeliveryMode {
	switch mode {
	case CollabDeliveryImmediate, CollabDeliveryQueued:
		return mode
	default:
		if rel == CollabRelationSubagent {
			return CollabDeliveryImmediate
		}
		return CollabDeliveryQueued
	}
}

func effectiveCollabRuntime(rel CollabRelation, rt status.SessionRuntimeKind) status.SessionRuntimeKind {
	if rel == CollabRelationSubagent {
		return ""
	}
	switch rt {
	case status.RuntimeAgent, status.RuntimeCLI, status.RuntimeExec:
		return rt
	default:
		return ""
	}
}

func isCollabContextRelation(rel CollabRelation) bool {
	return rel == CollabRelationParent || rel == CollabRelationCurrent || rel == CollabRelationSibling
}

func isCollabDispatchedRelation(rel CollabRelation) bool {
	return rel == CollabRelationChildSession || rel == CollabRelationSubagent
}

func canToggleCollabSubscription(item collabEntry, o CollaborationOptions) bool {
	if item.member.ID == "" || o.OnToggleSubscription == nil || item.member.Completed {
		return false
	}
	switch item.relation {
	case CollabRelationSibling, CollabRelationChildSession:
		return true
	default:
		return false
	}
}

func canStopCollabMember(item collabEntry, o CollaborationOptions) bool {
	return item.member.ID != "" &&
		o.OnStop != nil &&
		item.member.CanStop &&
		!item.member.Completed &&
		isCollabDispatchedRelation(item.relation) &&
		item.subscription == CollabSubscriptionSubscribed
}
