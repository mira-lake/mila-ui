package machineview

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

// Service describes one monitored service, daemon, or worker pool belonging to
// a [Machine]. Segments are displayed in caller-supplied chronological order.
type Service struct {
	// ID uniquely identifies this service within its parent [Machine] for stable
	// row keying. When empty, View falls back to a positional key based on Name
	// and slice index.
	ID string
	// Name is the primary visible label for the service row. When empty, View
	// falls back to ID or a 1-based index label ("#1").
	Name string
	// Role is an optional secondary role tag rendered beside Name.
	Role string
	// Uptime is an optional formatted uptime or status summary shown at the
	// trailing edge of the service row.
	Uptime string
	// Current optionally sets the service's live status ID. When non-empty it
	// takes precedence over Segments; when empty, live status falls back to the
	// last entry of Segments, or [status.BarUnknown] if Segments is empty.
	Current status.BarStatusID
	// Segments holds the chronological status intervals rendered by [status.Bar]
	// and aggregated by [RollupMachine] and [Summarize].
	Segments []status.BarSegment
}

// Machine groups related monitored [Service] rows under one host or node.
// When SummarySegments is non-empty, the collapsed machine header renders it
// verbatim; otherwise [RollupMachine] synthesizes a worst-case summary bar
// whenever the machine's services share aligned time buckets.
type Machine struct {
	// ID uniquely identifies this machine across [Options.Machines] for both
	// element keying and [State] disclosure overrides. Keep ID non-empty and
	// unique when machine order can change; when empty, View falls back to
	// Name+"#"+index or "machine#"+index.
	ID string
	// Name is the primary visible heading for the machine header and accessible
	// group label.
	Name string
	// Role is an optional secondary role label rendered beside Name.
	Role string
	// Detail is an optional trailing metadata string (such as region or uptime)
	// shown on the right side of the machine header.
	Detail string
	// Services lists the monitored services belonging to this machine. A machine
	// with no services is treated as affected ([status.BarUnknown]) in
	// [Summarize] and [State.CollapseHealthy].
	Services []Service
	// SummarySegments optionally overrides the collapsed rollup bar with
	// host-computed segments, taking precedence over [RollupMachine] synthesis.
	SummarySegments []status.BarSegment
}

// RollupResult holds the synthesized collapsed history bar for one [Machine].
// Aligned is false when no host SummarySegments are supplied and services do
// not share aligned period counts or labels.
type RollupResult struct {
	// Segments contains the collapsed bar segments when Aligned is true.
	Segments []status.BarSegment
	// Aligned reports whether SummarySegments was provided or all services had
	// matching non-zero segment counts and compatible non-empty period labels.
	Aligned bool
}

// Summary aggregates live health counts and segment distributions across a
// slice of [Machine] entries.
type Summary struct {
	// TotalMachines is the total number of machines passed to [Summarize].
	TotalMachines int
	// HealthyMachines counts machines with at least one service where every
	// service's live status is at or below the healthy baseline severity.
	HealthyMachines int
	// AffectedMachines counts machines with zero services or at least one
	// service whose live status is non-healthy.
	AffectedMachines int
	// TotalServices is the sum of len(m.Services) across all machines.
	TotalServices int
	// AffectedServices counts services whose live status is non-healthy.
	AffectedServices int
	// WorstStatus is the highest-severity live status ID across all machines, or
	// empty when no machines were supplied.
	WorstStatus status.BarStatusID
	// SegmentCounts totals all service history segments per resolved status ID
	// (with unknown IDs mapped to [status.BarUnknown]).
	SegmentCounts map[status.BarStatusID]int
}

// State retains per-machine disclosure overrides and the shared
// [status.BarInspection] coordinating the fleet legend with every collapsed
// and expanded status bar. Retain one State per independent view and window;
// its zero value is ready to use and all methods are nil-safe and safe to call
// outside a window.
//
// Recorded per-machine overrides (from user clicks, [State.SetExpanded],
// [State.ExpandAll], [State.CollapseAll], or [State.CollapseHealthy]) are sticky
// and take precedence over [Options.DefaultCollapsed] on subsequent updates.
// [State.Expanded] subscribes reactively when called inside MyGo reactive
// scopes (memos, watches, styles).
type State struct {
	expanded   map[string]bool
	rev        *ui.Signal[uint64]
	inspection status.BarInspection
}

func (s *State) ensureRev() *ui.Signal[uint64] {
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.rev
}

func (s *State) track() {
	if s == nil {
		return
	}
	_ = s.ensureRev().Get()
}

func (s *State) bump() {
	if s == nil {
		return
	}
	r := s.ensureRev()
	r.Set(r.Peek() + 1)
}

// Expanded reports whether machineID is currently expanded, falling back to
// defaultExpanded when s is nil or no explicit override has been recorded.
// Reading Expanded inside a reactive scope subscribes to future disclosure
// updates even on a zero-value State.
func (s *State) Expanded(machineID string, defaultExpanded bool) bool {
	if s == nil {
		return defaultExpanded
	}
	s.track()
	return s.expandedPeek(machineID, defaultExpanded)
}

func (s *State) expandedPeek(machineID string, defaultExpanded bool) bool {
	if s == nil || s.expanded == nil {
		return defaultExpanded
	}
	if open, ok := s.expanded[machineID]; ok {
		return open
	}
	return defaultExpanded
}

// SetExpanded records a sticky override expanding or collapsing machineID.
// Calling SetExpanded on a nil receiver or with an empty machineID is a no-op.
func (s *State) SetExpanded(machineID string, open bool) {
	if s == nil || machineID == "" {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool)
	}
	if prev, ok := s.expanded[machineID]; ok && prev == open {
		return
	}
	s.expanded[machineID] = open
	s.bump()
}

// ExpandAll records a sticky expanded override for every supplied machine,
// matching each machine by the same identity rule as [View]. Calling ExpandAll
// on a nil receiver is a no-op.
func (s *State) ExpandAll(machines []Machine) {
	if s == nil {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool, len(machines))
	}
	changed := false
	for i, m := range machines {
		id := machineIdentity(m, i)
		if prev, ok := s.expanded[id]; !ok || !prev {
			s.expanded[id] = true
			changed = true
		}
	}
	if changed {
		s.bump()
	}
}

// CollapseAll records a sticky collapsed override for every supplied machine,
// matching each machine by the same identity rule as [View]. Calling
// CollapseAll on a nil receiver is a no-op.
func (s *State) CollapseAll(machines []Machine) {
	if s == nil {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool, len(machines))
	}
	changed := false
	for i, m := range machines {
		id := machineIdentity(m, i)
		if prev, ok := s.expanded[id]; !ok || prev {
			s.expanded[id] = false
			changed = true
		}
	}
	if changed {
		s.bump()
	}
}

// CollapseHealthy records sticky overrides that collapse a machine only when it
// has at least one service and every service's live status and every historical
// segment in all of its services are healthy (at or below the minimum severity
// in statuses, non-synthetic); machines with zero services or any non-healthy
// service or historical segment are expanded. Calling CollapseHealthy on a nil
// receiver is a no-op.
func (s *State) CollapseHealthy(machines []Machine, statuses []status.BarStatus) {
	if s == nil {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool, len(machines))
	}
	dict := buildRollupDict(nil, statuses)
	changed := false
	for i, m := range machines {
		id := machineIdentity(m, i)
		want := !machineAllHealthy(m, dict)
		if prev, ok := s.expanded[id]; !ok || prev != want {
			s.expanded[id] = want
			changed = true
		}
	}
	if changed {
		s.bump()
	}
}

// Inspection returns the shared [status.BarInspection] coordinating the fleet
// legend and all machine status bars. It returns a valid pointer on a
// zero-value State and nil when s is nil.
func (s *State) Inspection() *status.BarInspection {
	if s == nil {
		return nil
	}
	return &s.inspection
}

// Options configures a multi-machine service status [View]. Optional *Func
// fields override their static counterparts reactively when non-nil.
type Options struct {
	// Title sets the fleet header title and accessible group label. When empty,
	// a localized default title is used.
	Title     string
	TitleFunc func() string
	// Subtitle optionally renders secondary context text beneath Title.
	Subtitle     string
	SubtitleFunc func() string
	// Machines lists the machine groups to render in caller-supplied order.
	Machines     []Machine
	MachinesFunc func() []Machine
	// Statuses optionally supplies a custom status dictionary. The supplied
	// slice order is preserved for legend display, while
	// [status.BarStatus.Severity] is used for health evaluation and worst-case
	// rollup comparisons (the lowest Severity among valid entries defines the
	// healthy baseline; higher Severity values represent more severe states).
	// If empty, [status.DefaultBarStatuses] is used.
	Statuses     []status.BarStatus
	StatusesFunc func() []status.BarStatus
	// StartLabel optionally renders the leading time-range caption below the
	// machine list.
	StartLabel     string
	StartLabelFunc func() string
	// EndLabel optionally renders the trailing time-range caption below the
	// machine list.
	EndLabel     string
	EndLabelFunc func() string
	// BarStyle selects [status.BarStyleStrip] (default) or
	// [status.BarStyleBlock] for the shared legend, collapsed rollups, and
	// expanded service rows.
	BarStyle     status.BarStyle
	BarStyleFunc func() status.BarStyle
	// DefaultCollapsed sets the fallback disclosure state for machines without a
	// sticky override in [State].
	DefaultCollapsed     bool
	DefaultCollapsedFunc func() bool
	// HideHeader omits the fleet header row (title, subtitle, health pill, and
	// HeaderActions).
	HideHeader     bool
	HideHeaderFunc func() bool
	// HideLegend omits the shared interactive [status.BarLegend].
	HideLegend     bool
	HideLegendFunc func() bool
	// Flat omits the surrounding panel frame and reduces horizontal row padding
	// for embedding inside existing cards or tabbed layouts.
	Flat     bool
	FlatFunc func() bool
	// HeaderActions optionally renders custom trailing controls beside the fleet
	// health pill when HideHeader is false. When StateFunc swaps the bound state,
	// HeaderActions remounts cleanly to isolate per-state controls, and the slot
	// guards caller buttons against secondary/middle capture steal, StateFunc
	// swaps, and zero-frame Options.DisabledFunc flips. If an external ancestor
	// above View toggles Disabled(true) with zero intervening frames between
	// PointerPress and PointerRelease, verify host authority inside the button
	// callback because MyGo suppresses descendant input observers beneath a
	// disabled ancestor.
	HeaderActions func()
	// StateFunc optionally swaps the bound *State reactively while mounted.
	StateFunc func() *State
	// Disabled makes disclosure triggers, shared legend items, and status bars
	// non-interactive.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion skips disclosure height/chevron animations and forwards
	// reduced motion to child bars and the shared legend.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}
