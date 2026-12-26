package machineview

import (
	"maps"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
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
	// last entry of Segments, or [statusbar.Unknown] if Segments is empty.
	Current statusbar.StatusID
	// Segments holds the chronological status intervals rendered by [statusbar.Bar]
	// and aggregated by [RollupMachine] and [Summarize].
	Segments []statusbar.Segment
}

// Machine groups related monitored [Service] rows under one host or node.
// When SummarySegments is non-empty, the collapsed machine header renders it
// verbatim; otherwise [RollupMachine] synthesizes a worst-case summary bar
// whenever the machine's services share aligned time buckets.
type Machine struct {
	// ID uniquely identifies this machine across the machines list for both
	// element keying and [State] disclosure overrides. Keep ID non-empty and
	// unique when machine order can change; when empty, View falls back to
	// Name+"#"+index or "machine#"+index. Duplicate IDs render distinct rows,
	// though [State.SetExpanded] addresses machines by identity so duplicate
	// IDs share disclosure overrides.
	ID string
	// Name is the primary visible heading for the machine header and accessible
	// group label. When empty, View uses ID or a 1-based index label.
	Name string
	// Role is an optional secondary role label rendered beside Name.
	Role string
	// Detail is an optional trailing metadata string (such as region or uptime)
	// shown on the right side of the machine header.
	Detail string
	// Services lists the monitored services belonging to this machine. A machine
	// with no services is treated as affected ([statusbar.Unknown]) in
	// [Summarize] and [State.CollapseHealthy].
	Services []Service
	// SummarySegments optionally overrides the collapsed rollup bar with
	// host-computed segments, taking precedence over [RollupMachine] synthesis.
	SummarySegments []statusbar.Segment
}

// RollupResult holds the synthesized collapsed history bar for one [Machine].
// Aligned is false when no host SummarySegments are supplied and services do
// not share aligned period counts or labels.
type RollupResult struct {
	// Segments contains the collapsed bar segments when Aligned is true.
	Segments []statusbar.Segment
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
	WorstStatus statusbar.StatusID
	// SegmentCounts totals all service history segments per resolved status ID
	// (with unknown IDs mapped to [statusbar.Unknown]).
	SegmentCounts map[statusbar.StatusID]int
}

// State retains per-machine disclosure overrides and the shared
// [statusbar.Inspection] coordinating the fleet legend with every collapsed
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
	expanded, positional map[string]bool
	// Resolve overrides set before the first list arrives only once.
	pending    map[string]bool
	aliases    map[string]bool // true only for unambiguous positional keys in the mounted list
	rev        *ui.Signal[uint64]
	inspection statusbar.Inspection
}

func (s *State) ensureRev() *ui.Signal[uint64] {
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.rev
}

func (s *State) track() {
	_ = s.ensureRev().Get()
}

func (s *State) bump() {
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
	return lookupOverride(*s.overrides(machineID), machineID, defaultExpanded)
}

func lookupOverride(values map[string]bool, id string, fallback bool) bool {
	if open, ok := values[id]; ok {
		return open
	}
	return fallback
}

func (s *State) overrides(id string) *map[string]bool {
	if pos, ok := s.aliases[id]; ok {
		if pos {
			return &s.positional
		}
		return &s.expanded
	}
	if _, ok := s.expanded[id]; ok {
		return &s.expanded
	}
	if _, ok := s.positional[id]; ok {
		return &s.positional
	}
	return &s.pending
}

func (s *State) bindAliases(aliases map[string]bool) {
	if maps.Equal(s.aliases, aliases) {
		return
	}
	s.aliases = aliases
	for id, open := range s.pending {
		if pos, ok := aliases[id]; ok {
			s.record(id, pos, open)
			delete(s.pending, id)
		}
	}
	s.bump()
}

func (s *State) record(id string, pos, open bool) bool {
	if pos {
		return setOverride(&s.positional, id, open)
	}
	return setOverride(&s.expanded, id, open)
}

func setOverride(values *map[string]bool, id string, open bool) bool {
	if *values == nil {
		*values = make(map[string]bool)
	}
	if prev, ok := (*values)[id]; ok && prev == open {
		return false
	}
	(*values)[id] = open
	return true
}

// SetExpanded records a sticky override expanding or collapsing machineID.
// An explicit ID takes precedence over a positional fallback with the same text.
// Calling SetExpanded on a nil receiver or with an empty machineID is a no-op.
func (s *State) SetExpanded(machineID string, open bool) {
	if s == nil || machineID == "" {
		return
	}
	if setOverride(s.overrides(machineID), machineID, open) {
		s.bump()
	}
}

// ExpandAll records a sticky expanded override for every supplied machine,
// matching each machine by the same identity rule as [View]. Calling ExpandAll
// on a nil receiver is a no-op.
func (s *State) ExpandAll(machines []Machine) {
	s.setAll(machines, true, nil)
}

// CollapseAll records a sticky collapsed override for every supplied machine,
// matching each machine by the same identity rule as [View]. Calling
// CollapseAll on a nil receiver is a no-op.
func (s *State) CollapseAll(machines []Machine) {
	s.setAll(machines, false, nil)
}

// CollapseHealthy records sticky overrides that collapse a machine only when it
// has at least one service and every service's live status and every historical
// segment in all of its services are healthy (at or below the minimum severity
// in statuses, non-synthetic); machines with zero services or any non-healthy
// service or historical segment are expanded. Calling CollapseHealthy on a nil
// receiver is a no-op.
func (s *State) CollapseHealthy(machines []Machine, statuses []statusbar.Status) {
	if s == nil {
		return
	}
	dict := buildRollupDict(nil, statuses)
	s.setAll(machines, false, &dict)
}

func (s *State) setAll(machines []Machine, open bool, dict *rollupDict) {
	if s == nil {
		return
	}
	seen := make(map[string]bool)
	changed := false
	for i, m := range machines {
		if m.ID != "" {
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true
		}
		id := machineIdentity(m, i)
		if dict != nil {
			open = !machineAllHealthy(m, *dict)
		}
		delete(s.pending, id)
		if s.record(id, m.ID == "", open) {
			changed = true
		}
	}
	if changed {
		s.bump()
	}
}

// Inspection returns the shared [statusbar.Inspection] coordinating the fleet
// legend and all machine status bars. It returns a valid pointer on a
// zero-value State and nil when s is nil.
func (s *State) Inspection() *statusbar.Inspection {
	if s == nil {
		return nil
	}
	return &s.inspection
}

// Options configures a multi-machine service status [View].
type Options struct {
	// Title sets the fleet header title and accessible group label. When nil or
	// empty, a localized default title is used.
	Title prop.Text
	// Subtitle optionally renders secondary context text beneath Title.
	Subtitle prop.Text
	// Statuses optionally supplies a custom status dictionary. The supplied
	// slice order is preserved for legend display, while
	// [statusbar.Status.Severity] is used for health evaluation and worst-case
	// rollup comparisons (the lowest Severity among valid entries defines the
	// healthy baseline; higher Severity values represent more severe states).
	// If nil or empty, [statusbar.DefaultStatuses] is used.
	Statuses func() []statusbar.Status
	// StartLabel optionally renders the leading time-range caption below the
	// machine list.
	StartLabel prop.Text
	// EndLabel optionally renders the trailing time-range caption below the
	// machine list.
	EndLabel prop.Text
	// BarStyle selects [statusbar.StyleStrip] (default) or
	// [statusbar.StyleBlock] for the shared legend, collapsed rollups, and
	// expanded service rows.
	BarStyle statusbar.Style
	// DefaultCollapsed sets the fallback disclosure state for machines without a
	// sticky override in [State].
	DefaultCollapsed bool
	// HideHeader omits the fleet header row (title, subtitle, health pill, and
	// HeaderActions).
	HideHeader bool
	// HideLegend omits the shared interactive [statusbar.Legend].
	HideLegend bool
	// Flat omits the surrounding panel frame and reduces horizontal row padding
	// for embedding inside existing cards or tabbed layouts.
	Flat bool
	// HeaderActions optionally renders custom trailing controls beside the fleet
	// health pill when HideHeader is false. Embedded controls inherit effective
	// availability from the view.
	HeaderActions func()
}
