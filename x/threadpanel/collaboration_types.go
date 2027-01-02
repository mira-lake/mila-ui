package threadpanel

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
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
	// CollaborationData.CurrentID defaults to session.CollabRelationCurrent and all other
	// members default to session.CollabRelationChildSession.
	Relation session.CollabRelation
	// Subscription selects the binary monitoring state (Subscribed vs Unwatched).
	// Subagent rows are always session.CollabSubscriptionSubscribed. ChildSession rows
	// default to session.CollabSubscriptionSubscribed and permit session.CollabSubscriptionUnwatched.
	// Sibling rows default to session.CollabSubscriptionUnwatched and permit
	// session.CollabSubscriptionSubscribed. Parent and Current rows stay unwatched.
	Subscription session.CollabSubscription
	// DeliveryMode selects how updates from a subscribed member are delivered
	// back to the focal session (Queued or Immediate). The zero value resolves to
	// session.CollabDeliveryImmediate for Subagent rows and session.CollabDeliveryQueued otherwise.
	DeliveryMode session.CollabDeliveryMode
	// Origin describes how the session was spawned (Fresh, Fork, or CrossModelFork),
	// independently of Subscription. Zero value (session.CollabOriginFresh) omits origin metadata.
	Origin session.CollabOrigin
	// Runtime selects the optional execution environment tag rendered via
	// session.RuntimeTag when CollaborationPrefs.ShowRuntimeTags is enabled
	// and shown in the row hover card. Native subagents and session.RuntimeShell
	// are excluded and normalized to empty.
	Runtime session.RuntimeKind
	// RuntimeLabel is retained for compatibility. CollaborationPanel uses Runtime for its labels.
	RuntimeLabel string
	// Tone supplies the host-observed session status dot tone. Empty values and
	// session.Unread normalize to session.Idle so collaboration rows
	// never render unread green indicators.
	Tone session.Tone
	// QueuePaused displays the orthogonal pause mark beside the status dot.
	QueuePaused bool
	// Worktree optionally identifies an attached standalone Git worktree or branch
	// shown via session.WorktreeBadge and in the row hover card.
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
	// Subagent, and its effective Subscription is session.CollabSubscriptionSubscribed.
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
// Call Reset to clear transient search, hover card, and hover-order-hold state;
// CollaborationPanel also wires Reset via mount.Bind on unmount.
type CollaborationState struct {
	panelUpdates
	overList bool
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
	Scroll *ui.ScrollState

	fallbackPrefs        CollaborationPrefs
	viewportHandle       ui.Element
	autoContextLimit     int
	autoChildLimit       int
	autoSubagentLimit    int
	filterExpanded       map[string]*bool
	filterCompletedOpen  *bool
	filterKey            string
	planner              threadcore.CollabPlanner
	orderHold            threadcore.CollabOrderHold
	resetGeneration      uint64
	stopHoldCurrentID    string
	stopHoldCurrentIDSet bool
	stopHolds            map[threadcore.CollabKey]*bool
	stopSeen             map[threadcore.CollabKey]bool
	searchInput          ui.Element
	searchButton         ui.Element
	hoverScope           hovercard.Scope
}

// Reset clears transient search, hover card, hold-to-stop, and pointer-hover
// order-hold state while preserving caller-owned CollaborationPrefs,
// Expanded, and CompletedOpen state so CollaborationState remains reusable.
// Invoked automatically when the panel unmounts. Safe on a nil receiver and
// idempotent.
func (s *CollaborationState) Reset() {
	if s == nil {
		return
	}
	s.SearchOpen = false
	s.Query = ""
	s.clearSearchDisclosures()
	s.resetGeneration++
	s.clearAutoLimits()
	s.stopHoldCurrentID = ""
	s.stopHoldCurrentIDSet = false
	s.stopHolds = nil
	s.stopSeen = nil
	s.planner.Reset()
	s.orderHold.Reset()
	s.hoverScope.Dismiss()
	s.Refresh()
}

func (s *CollaborationState) clearSearchDisclosures() {
	s.filterKey = ""
	s.filterExpanded = nil
	s.filterCompletedOpen = nil
}

func (s *CollaborationState) clearAutoLimits() {
	s.autoContextLimit, s.autoChildLimit, s.autoSubagentLimit = 0, 0, 0
}

func (s *CollaborationState) stopHoldFlag(key threadcore.CollabKey) *bool {
	if s.stopHolds == nil {
		s.stopHolds = make(map[threadcore.CollabKey]*bool)
	}
	if flag := s.stopHolds[key]; flag != nil {
		return flag
	}
	flag := new(bool)
	s.stopHolds[key] = flag
	return flag
}

func (s *CollaborationState) markStopSeen(key threadcore.CollabKey) {
	if s == nil {
		return
	}
	if s.stopSeen == nil {
		s.stopSeen = make(map[threadcore.CollabKey]bool)
	}
	s.stopSeen[key] = true
}

func (s *CollaborationState) sawStop(key threadcore.CollabKey) bool {
	return s != nil && s.stopSeen[key]
}

func (s *CollaborationState) pruneStopHolds(plan threadcore.CollabPlan) {
	if s.stopHoldCurrentIDSet && s.stopHoldCurrentID != plan.CurrentID {
		s.stopHolds = nil
		s.stopSeen = nil
		s.orderHold.Reset()
		s.hoverScope.Dismiss()
		s.stopHoldCurrentID = plan.CurrentID
		return
	}
	if !s.stopHoldCurrentIDSet {
		s.stopHoldCurrentIDSet = true
		s.stopHoldCurrentID = plan.CurrentID
		return
	}
	if len(s.stopHolds) == 0 && len(s.stopSeen) == 0 {
		return
	}
	live := make(map[threadcore.CollabKey]bool, len(plan.Dispatched)*2)
	for _, node := range plan.Dispatched {
		live[node.Entry.Key] = true
		for _, child := range node.Children {
			live[child.Entry.Key] = true
		}
	}
	for key := range s.stopHolds {
		if !live[key] {
			delete(s.stopHolds, key)
		}
	}
	for key := range s.stopSeen {
		if !live[key] {
			delete(s.stopSeen, key)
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
// labeling, header actions, and host intent callbacks for CollaborationPanel.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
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
	Label prop.Text
	// FitViewport balances visible row quotas evenly across Context, Child Sessions,
	// and Subagents so all present sections fit together within one viewport height
	// until the user explicitly expands a section or searches.
	FitViewport bool
	// Actions optionally renders extra trailing controls in the 36-DIP header
	// before the runtime-tags and search toggle buttons.
	Actions func()
	// OnOpen reports row activation (pointer click, Enter, or Space) for id.
	OnOpen func(id string)
	// OnOpenInTab optionally enables the trailing open-in-tab row action for id.
	OnOpenInTab func(id string)
	// OnToggleSubscription optionally enables a quiet trailing bell/bell-off
	// toggle on active independent sessions (Sibling, ChildSession) to request
	// switching their binary session.CollabSubscription state. Parent, Current, Subagent,
	// and Completed rows never expose a subscription toggle.
	OnToggleSubscription func(id string, subscribed bool)
	// OnStop optionally enables the per-node hold-to-stop button strictly for
	// active, subscribed dispatched members whose CollabMember.CanStop is true.
	OnStop func(id string)
}

func normalizeCollabFilter(filter CollabFilter) CollabFilter {
	return CollabFilter(threadcore.NormalizeCollabFilter(threadcore.CollabFilter(filter)))
}

func effectiveCollabRuntime(rel session.CollabRelation, rt session.RuntimeKind) session.RuntimeKind {
	return session.RuntimeKind(threadcore.EffectiveCollabRuntime(threadcore.CollabRelation(rel), threadcore.RuntimeKind(rt)))
}

func canToggleCollabSubscription(item threadcore.CollabEntry, o CollaborationOptions) bool {
	return threadcore.CanToggleCollabSubscription(item.Meta.ID, item.Meta.Completed, item.Relation, o.OnToggleSubscription != nil)
}

func canStopCollabMember(item threadcore.CollabEntry, o CollaborationOptions) bool {
	return threadcore.CanStopCollabMember(item.Meta.ID, item.Meta.CanStop, item.Meta.Completed, item.Relation, item.Subscription, o.OnStop != nil)
}
