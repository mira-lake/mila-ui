package machineview

import (
	"maps"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Snapshots own their slices. Compare values even when the host reuses
// its storage, and share unchanged history only with our previous snapshot.
func snapshotMachines(src, prev []Machine) []Machine {
	if len(src) == 0 {
		return nil
	}
	out := slices.Clone(src)
	for i, m := range out {
		var old Machine
		if i < len(prev) {
			old = prev[i]
		}
		out[i].SummarySegments = snapshotSegments(m.SummarySegments, old.SummarySegments)
		if slices.EqualFunc(m.Services, old.Services, sameService) {
			out[i].Services = old.Services
			continue
		}
		svcs := slices.Clone(m.Services)
		for j, svc := range svcs {
			var history []statusbar.Segment
			if j < len(old.Services) {
				history = old.Services[j].Segments
			}
			svcs[j].Segments = snapshotSegments(svc.Segments, history)
		}
		out[i].Services = svcs
	}
	return out
}

func snapshotSegments(src, prev []statusbar.Segment) []statusbar.Segment {
	if slices.Equal(src, prev) {
		return prev
	}
	return slices.Clone(src)
}

func sameService(a, b Service) bool {
	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Role == b.Role &&
		a.Uptime == b.Uptime &&
		a.Current == b.Current &&
		slices.Equal(a.Segments, b.Segments)
}

func sameMachine(a, b Machine) bool {
	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Role == b.Role &&
		a.Detail == b.Detail &&
		slices.Equal(a.SummarySegments, b.SummarySegments) &&
		slices.EqualFunc(a.Services, b.Services, sameService)
}

func sameMachineEntry(a, b *machineEntry) bool {
	return a.id == b.id && a.index == b.index && sameMachine(a.machine, b.machine)
}

func sameServiceEntry(a, b *serviceEntry) bool {
	return a.index == b.index && sameService(a.service, b.service)
}

func sameRollupResult(a, b *RollupResult) bool {
	return a.Aligned == b.Aligned && slices.Equal(a.Segments, b.Segments)
}

func sameSummary(a, b *Summary) bool {
	return a.TotalMachines == b.TotalMachines &&
		a.HealthyMachines == b.HealthyMachines &&
		a.AffectedMachines == b.AffectedMachines &&
		a.TotalServices == b.TotalServices &&
		a.AffectedServices == b.AffectedServices &&
		a.WorstStatus == b.WorstStatus &&
		maps.Equal(a.SegmentCounts, b.SegmentCounts)
}

func machineSource(split readers.List[Machine]) func() []Machine {
	if split.Live == nil {
		return readers.Fixed(snapshotMachines(split.Static, nil))
	}
	live := split.Live
	var snapshot []Machine
	version := readers.VersionMemo(func() bool {
		next := live()
		if slices.EqualFunc(snapshot, next, sameMachine) {
			return false
		}
		snapshot = snapshotMachines(next, snapshot)
		return true
	})
	return func() []Machine {
		version.Get()
		return snapshot
	}
}

func statusSource(fn func() []statusbar.Status) func() []statusbar.Status {
	if fn == nil {
		return func() []statusbar.Status { return nil }
	}
	var snapshot []statusbar.Status
	version := readers.VersionMemo(func() bool {
		next := fn()
		if slices.Equal(snapshot, next) {
			return false
		}
		snapshot = slices.Clone(next)
		return true
	})
	return func() []statusbar.Status {
		version.Get()
		return snapshot
	}
}

type rollupCache struct {
	dict    *rollupDict
	machine Machine
	rollup  RollupResult
}

func sameRollupMachine(a, b Machine) bool {
	if a.ID != b.ID || a.Name != b.Name || len(a.Services) != len(b.Services) {
		return false
	}
	for i := range a.Services {
		sa, sb := a.Services[i], b.Services[i]
		if sa.ID != sb.ID || sa.Name != sb.Name || !slices.Equal(sa.Segments, sb.Segments) {
			return false
		}
	}
	return true
}

func (l *rollupCache) get(c *ui.Context, m Machine, dict *rollupDict) RollupResult {
	if len(m.SummarySegments) > 0 {
		*l = rollupCache{rollup: RollupResult{Segments: m.SummarySegments, Aligned: true}}
		return l.rollup
	}
	if l.dict != dict || !sameRollupMachine(l.machine, m) {
		*l = rollupCache{dict: dict, rollup: rollupMachineWithDict(c, m, *dict)}
	}
	l.machine = m
	return l.rollup
}

type machineEntry struct {
	id      string
	index   int
	machine Machine
}

type machineTable struct {
	keys  []string
	byKey map[string]machineEntry
}

func buildMachineTable(machines []Machine) machineTable {
	if len(machines) == 0 {
		return machineTable{}
	}
	keys := make([]string, len(machines))
	byKey := make(map[string]machineEntry, len(machines))
	seenExplicit := make(keyutil.Occurrences, len(machines))
	for i, m := range machines {
		id := machineIdentity(m, i)
		key := rowKey(seenExplicit, m.ID, id, i)
		keys[i] = key
		byKey[key] = machineEntry{
			id:      id,
			index:   i,
			machine: m,
		}
	}
	return machineTable{
		keys:  keys,
		byKey: byKey,
	}
}

func rowKey(seen keyutil.Occurrences, id, fallback string, index int) string {
	if id == "" {
		return "pos:" + strconv.Itoa(index) + ":" + fallback
	}
	occurrence := seen.Next(id)
	return "id:" + strconv.Itoa(occurrence.Index) + ":" + id
}

type serviceEntry struct {
	index   int
	service Service
}

type serviceTable struct {
	services []Service
	keys     []string
	byKey    map[string]serviceEntry
}

func buildServiceTable(services []Service) serviceTable {
	if len(services) == 0 {
		return serviceTable{}
	}
	keys := make([]string, len(services))
	byKey := make(map[string]serviceEntry, len(services))
	seenIDs := make(keyutil.Occurrences, len(services))
	for sIdx, svc := range services {
		k := rowKey(seenIDs, svc.ID, displayName(svc.Name, svc.ID, sIdx), sIdx)
		keys[sIdx] = k
		byKey[k] = serviceEntry{index: sIdx, service: svc}
	}
	return serviceTable{services: services, keys: keys, byKey: byKey}
}

type groupElements struct {
	card, trigger ui.Element
}

type viewEnv struct {
	groups      map[string]groupElements
	c           *ui.Context
	opts        Options
	state       *State
	tokens      ui.Reader[*theme.Tokens]
	rtl         ui.Reader[bool]
	statuses    func() []statusbar.Status
	dictMemo    ui.Reader[*rollupDict]
	tableMemo   ui.Reader[*machineTable]
	summaryMemo ui.Reader[*Summary]
	effDisabled ui.Reader[bool]
	disabledNow func() bool
	reducedMemo *ui.Memo[bool]
	padH        float32
}
