package machineview

import (
	"maps"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cloneMachines(src []Machine) []Machine {
	if len(src) == 0 {
		return nil
	}
	out := make([]Machine, len(src))
	for i, m := range src {
		m.SummarySegments = slices.Clone(m.SummarySegments)
		if len(m.Services) > 0 {
			svcs := make([]Service, len(m.Services))
			for j, svc := range m.Services {
				svc.Segments = slices.Clone(svc.Segments)
				svcs[j] = svc
			}
			m.Services = svcs
		}
		out[i] = m
	}
	return out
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
	if a == nil || b == nil {
		return a == b
	}
	return a.id == b.id && a.index == b.index && sameMachine(a.machine, b.machine)
}

func sameServiceEntry(a, b *serviceEntry) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.index == b.index && sameService(a.service, b.service)
}

func sameServiceTable(a, b *serviceTable) bool {
	if a == nil || b == nil {
		return a == b
	}
	if !slices.Equal(a.keys, b.keys) || len(a.byKey) != len(b.byKey) {
		return false
	}
	for _, k := range a.keys {
		ea, okA := a.byKey[k]
		eb, okB := b.byKey[k]
		if okA != okB || ea.index != eb.index || !sameService(ea.service, eb.service) {
			return false
		}
	}
	return true
}

func sameRollupResult(a, b *RollupResult) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Aligned == b.Aligned && slices.Equal(a.Segments, b.Segments)
}

func sameSummary(a, b *Summary) bool {
	if a == nil || b == nil {
		return a == b
	}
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
		return readers.Fixed(cloneMachines(split.Static))
	}
	live := split.Live
	data := readers.MemoFunc(func() *[]Machine {
		ms := cloneMachines(live())
		return &ms
	}, func(a, b *[]Machine) bool {
		return slices.EqualFunc(*a, *b, sameMachine)
	})
	return func() []Machine { return *data.Get() }
}

func statusSource(fn func() []statusbar.Status) func() []statusbar.Status {
	if fn == nil {
		return func() []statusbar.Status { return nil }
	}
	read, _ := readers.Slice(nil, fn)
	return read
}

type dictCache struct {
	ready  bool
	gen    uint64
	locale string
	custom []statusbar.Status
	dict   rollupDict
}

func (l *dictCache) get(c *ui.Context, custom []statusbar.Status) rollupDict {
	locale := i18n.ResolveLocaleIn(c)
	if l.ready && l.locale == locale && slices.Equal(l.custom, custom) {
		return l.dict
	}
	l.ready = true
	l.gen++
	l.locale = locale
	if len(custom) == 0 {
		l.custom = l.custom[:0]
	} else {
		l.custom = append(l.custom[:0], custom...)
	}
	l.dict = buildRollupDict(c, custom)
	l.dict.gen = l.gen
	return l.dict
}

type rollupCache struct {
	ready    bool
	override bool
	locale   string
	machine  Machine
	custom   []statusbar.Status
	rollup   RollupResult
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

func (l *rollupCache) get(c *ui.Context, m Machine, custom []statusbar.Status, dict rollupDict) RollupResult {
	if len(m.SummarySegments) > 0 {
		if !l.ready || !l.override || !slices.Equal(l.rollup.Segments, m.SummarySegments) {
			l.ready = true
			l.override = true
			l.machine = Machine{}
			l.rollup = rollupMachineWithDict(c, m, dict)
		}
		return l.rollup
	}
	locale := i18n.ResolveLocaleIn(c)
	if l.ready && !l.override && l.locale == locale && sameRollupMachine(l.machine, m) && slices.Equal(l.custom, custom) {
		return l.rollup
	}
	l.ready = true
	l.override = false
	l.locale = locale
	l.machine = m
	if len(custom) == 0 {
		l.custom = l.custom[:0]
	} else {
		l.custom = append(l.custom[:0], custom...)
	}
	l.rollup = rollupMachineWithDict(c, m, dict)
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
		var key string
		if m.ID != "" {
			idx := seenExplicit.Next(m.ID)
			key = "m:" + strconv.Itoa(idx.Index) + ":" + idx.ID
		} else {
			key = "m-pos:" + strconv.Itoa(i) + ":" + id
		}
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

type serviceRowKey struct {
	id         string
	occurrence int
	positional bool
}

func (k serviceRowKey) keyString() string {
	if k.positional {
		return "svc-pos:" + strconv.Itoa(k.occurrence) + ":" + k.id
	}
	return "svc:" + strconv.Itoa(k.occurrence) + ":" + k.id
}

type serviceEntry struct {
	index   int
	service Service
}

type serviceTable struct {
	keys  []string
	byKey map[string]serviceEntry
}

func buildServiceTable(services []Service) serviceTable {
	if len(services) == 0 {
		return serviceTable{}
	}
	keys := make([]string, len(services))
	byKey := make(map[string]serviceEntry, len(services))
	seenIDs := make(keyutil.Occurrences, len(services))
	for sIdx, svc := range services {
		var rk serviceRowKey
		if svc.ID != "" {
			idx := seenIDs.Next(svc.ID)
			rk = serviceRowKey{id: idx.ID, occurrence: idx.Index}
		} else {
			rk = serviceRowKey{id: serviceDisplayName(svc, sIdx), occurrence: sIdx, positional: true}
		}
		k := rk.keyString()
		keys[sIdx] = k
		byKey[k] = serviceEntry{index: sIdx, service: svc}
	}
	return serviceTable{keys: keys, byKey: byKey}
}

type viewEnv struct {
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
