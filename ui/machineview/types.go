package machineview

import (
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Service describes one monitored service, daemon, or worker pool belonging to
// a [Machine]. Segments are displayed in caller-supplied chronological order.
type Service struct {
	ID       string
	Name     string
	Role     string
	Uptime   string
	Current  status.BarStatusID
	Segments []status.BarSegment
}

// Machine groups related monitored [Service] rows under one host or node.
// When SummarySegments is non-empty, the collapsed machine header renders it
// verbatim; otherwise [RollupMachine] synthesizes a worst-case summary bar
// whenever the machine's services share aligned time buckets.
type Machine struct {
	ID              string
	Name            string
	Role            string
	Detail          string
	Services        []Service
	SummarySegments []status.BarSegment
}

// RollupResult holds the synthesized collapsed history bar for one [Machine].
// Aligned is false when no host SummarySegments are supplied and services do
// not share aligned period counts or labels.
type RollupResult struct {
	Segments []status.BarSegment
	Aligned  bool
}

// Summary aggregates live health counts and segment distributions across a
// slice of [Machine] entries.
type Summary struct {
	TotalMachines    int
	HealthyMachines  int
	AffectedMachines int
	TotalServices    int
	AffectedServices int
	WorstStatus      status.BarStatusID
	SegmentCounts    map[status.BarStatusID]int
}

// State retains per-machine disclosure overrides and the shared
// [status.BarInspection] coordinating the fleet legend with every collapsed
// and expanded status bar. Retain one State per independent view and window;
// its zero value is ready to use.
type State struct {
	expanded   map[string]bool
	inspection status.BarInspection
}

// Expanded reports whether machineID is currently expanded, falling back to
// defaultExpanded when no explicit override has been recorded.
func (s *State) Expanded(machineID string, defaultExpanded bool) bool {
	if s == nil || s.expanded == nil {
		return defaultExpanded
	}
	if open, ok := s.expanded[machineID]; ok {
		return open
	}
	return defaultExpanded
}

// SetExpanded explicitly expands or collapses machineID.
func (s *State) SetExpanded(machineID string, open bool) {
	if s == nil || machineID == "" {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool)
	}
	s.expanded[machineID] = open
}

// ExpandAll marks every supplied machine as expanded.
func (s *State) ExpandAll(machines []Machine) {
	if s == nil {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool, len(machines))
	}
	for i, m := range machines {
		s.expanded[machineIdentity(m, i)] = true
	}
}

// CollapseAll marks every supplied machine as collapsed.
func (s *State) CollapseAll(machines []Machine) {
	if s == nil {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool, len(machines))
	}
	for i, m := range machines {
		s.expanded[machineIdentity(m, i)] = false
	}
}

// CollapseHealthy collapses machines whose current state and visible service
// history are completely operational while expanding machines with any
// non-operational period or service.
func (s *State) CollapseHealthy(machines []Machine, statuses []status.BarStatus) {
	if s == nil {
		return
	}
	if s.expanded == nil {
		s.expanded = make(map[string]bool, len(machines))
	}
	dict := buildRollupDict(nil, statuses)
	for i, m := range machines {
		s.expanded[machineIdentity(m, i)] = !machineAllHealthy(m, dict)
	}
}

// Inspection returns the shared [status.BarInspection] coordinating the fleet
// legend and all machine status bars.
func (s *State) Inspection() *status.BarInspection {
	if s == nil {
		return nil
	}
	return &s.inspection
}

// Options configures a multi-machine service status [View].
type Options struct {
	Title            string
	Subtitle         string
	Machines         []Machine
	Statuses         []status.BarStatus
	StartLabel       string
	EndLabel         string
	BarStyle         status.BarStyle
	DefaultCollapsed bool
	HideHeader       bool
	HideLegend       bool
	Flat             bool
	HeaderActions    func()
	Appearance       *theme.Appearance
	Disabled         bool
	ReduceMotion     bool
}
