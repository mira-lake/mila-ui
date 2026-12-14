package machineview

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/status"
)

type rollupDict struct {
	entries         map[status.BarStatusID]status.BarStatus
	unknown         status.BarStatus
	explicitUnknown bool
	minSeverity     int
}

func buildRollupDict(c *ui.Context, custom []status.BarStatus) rollupDict {
	source := custom
	if len(source) == 0 {
		source = status.DefaultBarStatusesIn(c)
	}
	d := rollupDict{
		entries: make(map[status.BarStatusID]status.BarStatus, len(source)),
		unknown: status.BarStatus{
			ID:       status.BarUnknown,
			Label:    i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarUnknown", nil),
			Tone:     status.BarToneNeutral,
			Severity: 10,
		},
	}
	first := true
	for _, st := range source {
		if st.ID == "" {
			continue
		}
		if _, dup := d.entries[st.ID]; dup {
			continue
		}
		if st.Label == "" {
			st.Label = string(st.ID)
		}
		d.entries[st.ID] = st
		if st.ID == status.BarUnknown {
			d.unknown = st
			d.explicitUnknown = true
		}
		if first || st.Severity < d.minSeverity {
			d.minSeverity = st.Severity
			first = false
		}
	}
	if !d.explicitUnknown {
		d.unknown.Severity = d.minSeverity + 1
	}
	return d
}

type resolvedRollupStatus struct {
	status            status.BarStatus
	syntheticFallback bool
}

func (d rollupDict) lookup(id status.BarStatusID) resolvedRollupStatus {
	if st, ok := d.entries[id]; ok {
		return resolvedRollupStatus{status: st}
	}
	return resolvedRollupStatus{status: d.unknown, syntheticFallback: !d.explicitUnknown}
}

func (d rollupDict) unknownResolved() resolvedRollupStatus {
	return resolvedRollupStatus{status: d.unknown, syntheticFallback: !d.explicitUnknown}
}

func (d rollupDict) isHealthy(r resolvedRollupStatus) bool {
	if r.syntheticFallback {
		return false
	}
	return r.status.Severity <= d.minSeverity
}

// moreSevere reports whether a strictly outranks b in severity order.
// Synthetic fallback unknown always bubbles above the healthy baseline
// (minSeverity) and sits strictly below any explicit non-healthy fault level,
// regardless of the custom dictionary's numeric severity offset or spacing.
func (d rollupDict) moreSevere(a, b resolvedRollupStatus) bool {
	aBand := d.severityBand(a)
	bBand := d.severityBand(b)
	if aBand != bBand {
		return aBand > bBand
	}
	return a.status.Severity > b.status.Severity
}

func (d rollupDict) severityBand(r resolvedRollupStatus) int {
	if r.syntheticFallback {
		return 1
	}
	if r.status.Severity <= d.minSeverity {
		return 0
	}
	return 2
}

func machineIdentity(m Machine, index int) string {
	if m.ID != "" {
		return m.ID
	}
	if m.Name != "" {
		return m.Name + "#" + strconv.Itoa(index)
	}
	return "machine#" + strconv.Itoa(index)
}

func serviceDisplayName(svc Service, index int) string {
	if svc.Name != "" {
		return svc.Name
	}
	if svc.ID != "" {
		return svc.ID
	}
	return "#" + strconv.Itoa(index+1)
}

func serviceCurrentStatus(svc Service) status.BarStatusID {
	if svc.Current != "" {
		return svc.Current
	}
	if len(svc.Segments) > 0 {
		return svc.Segments[len(svc.Segments)-1].Status
	}
	return status.BarUnknown
}

func machineAllHealthy(m Machine, dict rollupDict) bool {
	if len(m.Services) == 0 {
		return false
	}
	for _, svc := range m.Services {
		if !dict.isHealthy(dict.lookup(serviceCurrentStatus(svc))) {
			return false
		}
		for _, seg := range svc.Segments {
			if !dict.isHealthy(dict.lookup(seg.Status)) {
				return false
			}
		}
	}
	return true
}

func machineLiveHealth(m Machine, dict rollupDict) (worst resolvedRollupStatus, affected int) {
	if len(m.Services) == 0 {
		return dict.unknownResolved(), 0
	}
	first := true
	for _, svc := range m.Services {
		st := dict.lookup(serviceCurrentStatus(svc))
		if !dict.isHealthy(st) {
			affected++
		}
		if first || dict.moreSevere(st, worst) {
			worst = st
			first = false
		}
	}
	return worst, affected
}

// RollupMachine synthesizes a single collapsed history bar for m by taking the
// highest-severity status across aligned service periods, localized using the
// active window's locale (or the library default outside a window).
//
// Host-supplied SummarySegments take precedence (returning a copy with
// Aligned: true). Otherwise alignment requires at least one service, identical
// non-zero segment counts across all services, and identical non-empty segment
// Labels at each index (empty labels are tolerated). Unaligned service slices
// return RollupResult{Aligned: false} rather than fabricating mismatched time
// buckets.
func RollupMachine(m Machine, statuses []status.BarStatus) RollupResult {
	return RollupMachineIn(mount.CurrentOrNil(), m, statuses)
}

// RollupMachineIn synthesizes a single collapsed history bar for m using c's
// locale (or the library default when c is nil).
func RollupMachineIn(c *ui.Context, m Machine, statuses []status.BarStatus) RollupResult {
	dict := buildRollupDict(c, statuses)
	return rollupMachineWithDict(c, m, dict)
}

type affectedEntry struct {
	name     string
	resolved resolvedRollupStatus
	detail   string
}

func alignedSegmentCount(services []Service) (int, bool) {
	if len(services) == 0 {
		return 0, false
	}
	n := len(services[0].Segments)
	if n == 0 {
		return 0, false
	}
	for _, svc := range services[1:] {
		if len(svc.Segments) != n {
			return 0, false
		}
	}
	for i := range n {
		expectedLabel := ""
		for _, svc := range services {
			lbl := svc.Segments[i].Label
			if lbl == "" {
				continue
			}
			if expectedLabel == "" {
				expectedLabel = lbl
			} else if expectedLabel != lbl {
				return 0, false
			}
		}
	}
	return n, true
}

func insertTopAffected(dict rollupDict, top *[3]affectedEntry, topLen *int, entry affectedEntry) {
	pos := *topLen
	for pos > 0 && dict.moreSevere(entry.resolved, top[pos-1].resolved) {
		if pos < len(top) {
			top[pos] = top[pos-1]
		}
		pos--
	}
	if pos < len(top) {
		top[pos] = entry
		if *topLen < len(top) {
			*topLen++
		}
	}
}

func formatRollupDescription(locale string, services []Service, segIdx int, top []affectedEntry, affectedCount int) string {
	switch affectedCount {
	case 0:
		if len(services) > 1 {
			return i18n.TextFor(locale, "machineViewAllServicesOperational", map[string]any{"count": len(services)})
		}
		return services[0].Segments[segIdx].Description
	case 1:
		a := top[0]
		if a.detail != "" {
			return a.name + " · " + a.detail
		}
		return a.name
	default:
		parts := make([]string, 0, len(top)+1)
		for _, a := range top {
			parts = append(parts, fmt.Sprintf("%s (%s)", a.name, a.resolved.status.Label))
		}
		if affectedCount > len(top) {
			parts = append(parts, i18n.TextFor(locale, "machineViewMoreAffected", map[string]any{"count": affectedCount - len(top)}))
		}
		return strings.Join(parts, " · ")
	}
}

func rollupMachineWithDict(c *ui.Context, m Machine, dict rollupDict) RollupResult {
	if len(m.SummarySegments) > 0 {
		return RollupResult{
			Segments: append([]status.BarSegment(nil), m.SummarySegments...),
			Aligned:  true,
		}
	}
	n, ok := alignedSegmentCount(m.Services)
	if !ok {
		return RollupResult{}
	}

	out := make([]status.BarSegment, n)
	locale := i18n.ResolveLocaleIn(c)
	machineKey := m.ID
	if machineKey == "" {
		machineKey = m.Name
	}

	for i := range n {
		var top [3]affectedEntry
		topLen := 0
		affectedCount := 0
		worst := dict.lookup(m.Services[0].Segments[i].Status)
		sharedID := m.Services[0].Segments[i].ID
		sameID := sharedID != ""
		label := ""

		for sIdx, svc := range m.Services {
			seg := svc.Segments[i]
			if label == "" && seg.Label != "" {
				label = seg.Label
			}
			if sameID && seg.ID != sharedID {
				sameID = false
			}
			st := dict.lookup(seg.Status)
			if dict.moreSevere(st, worst) {
				worst = st
			}
			if !dict.isHealthy(st) {
				affectedCount++
				insertTopAffected(dict, &top, &topLen, affectedEntry{
					name:     serviceDisplayName(svc, sIdx),
					resolved: st,
					detail:   seg.Description,
				})
			}
		}

		segID := sharedID
		if !sameID {
			segID = machineKey + "#" + strconv.Itoa(i)
		}
		out[i] = status.BarSegment{
			ID:          segID,
			Label:       label,
			Status:      worst.status.ID,
			Description: formatRollupDescription(locale, m.Services, i, top[:topLen], affectedCount),
		}
	}

	return RollupResult{
		Segments: out,
		Aligned:  true,
	}
}

// Summarize aggregates live machine health, service counts, worst live status,
// and total per-status segment counts across machines, using the active
// window's locale (or the library default outside a window).
//
// Each service's live status uses Service.Current when non-empty, otherwise the
// last entry of Service.Segments, or [status.BarUnknown] when empty. Machines
// with zero services count toward AffectedMachines and contribute
// [status.BarUnknown] to WorstStatus. SegmentCounts aggregates every segment
// across all services under its resolved status ID (unknown IDs map to
// [status.BarUnknown]).
func Summarize(machines []Machine, statuses []status.BarStatus) Summary {
	return SummarizeIn(mount.CurrentOrNil(), machines, statuses)
}

// SummarizeIn aggregates live machine health, service counts, worst live
// status, and total per-status segment counts using c's locale (or the library
// default when c is nil).
func SummarizeIn(c *ui.Context, machines []Machine, statuses []status.BarStatus) Summary {
	dict := buildRollupDict(c, statuses)
	return summarizeWithDict(machines, dict, true)
}

func summarizeWithDict(machines []Machine, dict rollupDict, countSegments bool) Summary {
	summary := Summary{
		TotalMachines: len(machines),
	}
	if countSegments {
		summary.SegmentCounts = make(map[status.BarStatusID]int, max(len(dict.entries), 5))
	}
	worstSet := false
	var worst resolvedRollupStatus

	for _, m := range machines {
		if len(m.Services) == 0 {
			summary.AffectedMachines++
			unk := dict.unknownResolved()
			if !worstSet || dict.moreSevere(unk, worst) {
				worst = unk
				worstSet = true
			}
			continue
		}
		mWorst, mAffected := machineLiveHealth(m, dict)
		summary.TotalServices += len(m.Services)
		summary.AffectedServices += mAffected
		if mAffected == 0 {
			summary.HealthyMachines++
		} else {
			summary.AffectedMachines++
		}
		if !worstSet || dict.moreSevere(mWorst, worst) {
			worst = mWorst
			worstSet = true
		}
		if countSegments {
			for _, svc := range m.Services {
				for _, seg := range svc.Segments {
					resolved := dict.lookup(seg.Status)
					summary.SegmentCounts[resolved.status.ID]++
				}
			}
		}
	}
	if worstSet {
		summary.WorstStatus = worst.status.ID
	}
	return summary
}
