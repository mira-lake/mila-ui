package machineview_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func sampleMachines() []machineview.Machine {
	return []machineview.Machine{
		{
			ID:   "node-alpha",
			Name: "Node Alpha",
			Role: "Primary",
			Services: []machineview.Service{
				{
					ID:     "coord",
					Name:   "Coordinator",
					Role:   "Scheduler",
					Uptime: "100%",
					Segments: []statusbar.Segment{
						{ID: "t1", Label: "10:00", Status: statusbar.Operational},
						{ID: "t2", Label: "10:10", Status: statusbar.Operational},
						{ID: "t3", Label: "10:20", Status: statusbar.Operational},
					},
				},
				{
					ID:     "pty",
					Name:   "Terminal Pool",
					Role:   "Runtime",
					Uptime: "96.4%",
					Segments: []statusbar.Segment{
						{ID: "t1", Label: "10:00", Status: statusbar.Operational},
						{ID: "t2", Label: "10:10", Status: statusbar.Outage, Description: "Socket reset"},
						{ID: "t3", Label: "10:20", Status: statusbar.Degraded, Description: "Slow attach"},
					},
				},
			},
		},
		{
			ID:   "node-beta",
			Name: "Node Beta",
			Role: "Worker",
			Services: []machineview.Service{
				{
					ID:     "gateway",
					Name:   "Worker Gateway",
					Role:   "Ingress",
					Uptime: "100%",
					Segments: []statusbar.Segment{
						{ID: "t1", Label: "10:00", Status: statusbar.Operational},
						{ID: "t2", Label: "10:10", Status: statusbar.Operational},
						{ID: "t3", Label: "10:20", Status: statusbar.Operational},
					},
				},
			},
		},
	}
}

func TestRollupWorstSeverityAndAlignment(t *testing.T) {
	machines := sampleMachines()
	var rollup machineview.RollupResult
	h := testkit.New(t, func() {
		c := ui.Current()
		ui.Effect(func() {
			_ = c.Locale()
			rollup = machineview.RollupMachine(machines[0], nil)
		})
	}, testkit.WithSize(400, 100))
	h.SetLocale("en")
	h.Frame()

	if !rollup.Aligned || len(rollup.Segments) != 3 {
		t.Fatalf("expected 3 aligned rollup segments, got aligned=%v len=%d", rollup.Aligned, len(rollup.Segments))
	}
	if rollup.Segments[0].Status != statusbar.Operational {
		t.Fatalf("slot 0 expected operational, got %q", rollup.Segments[0].Status)
	}
	if rollup.Segments[1].Status != statusbar.Outage {
		t.Fatalf("slot 1 expected outage to override operational, got %q", rollup.Segments[1].Status)
	}
	if !strings.Contains(rollup.Segments[1].Description, "Terminal Pool") || !strings.Contains(rollup.Segments[1].Description, "Socket reset") {
		t.Fatalf("slot 1 rollup description missing affected service attribution: %q", rollup.Segments[1].Description)
	}
	if rollup.Segments[2].Status != statusbar.Degraded {
		t.Fatalf("slot 2 expected degraded, got %q", rollup.Segments[2].Status)
	}

	// Unknown status must surface above operational so missing telemetry is never hidden as green.
	unknownMachine := machineview.Machine{
		ID:   "node-u",
		Name: "Node U",
		Services: []machineview.Service{
			{ID: "a", Name: "Svc A", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}},
			{ID: "b", Name: "Svc B", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Unknown}}},
		},
	}
	uRollup := machineview.RollupMachine(unknownMachine, nil)
	if !uRollup.Aligned || len(uRollup.Segments) != 1 || uRollup.Segments[0].Status != statusbar.Unknown {
		t.Fatalf("expected unknown to bubble above operational, got %+v", uRollup)
	}

	// Misaligned segment lengths must not fabricate a merged bar.
	unaligned := machineview.Machine{
		ID:   "node-mis",
		Name: "Node Misaligned",
		Services: []machineview.Service{
			{ID: "a", Name: "Svc A", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}},
			{ID: "b", Name: "Svc B", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}, {ID: "t2", Label: "10:10", Status: statusbar.Outage}}},
		},
	}
	if res := machineview.RollupMachine(unaligned, nil); res.Aligned {
		t.Fatalf("expected unaligned machine to report Aligned=false, got %+v", res)
	}

	// Host-supplied SummarySegments take precedence even if services are unaligned.
	unaligned.SummarySegments = []statusbar.Segment{{ID: "custom", Label: "Now", Status: statusbar.Maintenance}}
	if res := machineview.RollupMachine(unaligned, nil); !res.Aligned || len(res.Segments) != 1 || res.Segments[0].Status != statusbar.Maintenance {
		t.Fatalf("expected host SummarySegments override, got %+v", res)
	}
}

func TestRollupTopThreeStableSeverityOrdering(t *testing.T) {
	machine := machineview.Machine{
		ID:   "node-many",
		Name: "Node Many",
		Services: []machineview.Service{
			{ID: "s1", Name: "Deg First", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Degraded}}},
			{ID: "s2", Name: "Out First", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Outage}}},
			{ID: "s3", Name: "Maint", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Maintenance}}},
			{ID: "s4", Name: "Out Second", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Outage}}},
			{ID: "s5", Name: "Deg Second", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Degraded}}},
		},
	}
	var res machineview.RollupResult
	h := testkit.New(t, func() {
		c := ui.Current()
		ui.Effect(func() {
			_ = c.Locale()
			res = machineview.RollupMachine(machine, nil)
		})
	}, testkit.WithSize(400, 100))
	h.SetLocale("en")
	h.Frame()
	if !res.Aligned || len(res.Segments) != 1 {
		t.Fatalf("expected 1 aligned segment, got %+v", res)
	}
	desc := res.Segments[0].Description
	// Top 3 must be Out First, Out Second, Deg First (preserving first occurrence on ties) plus "+2 more".
	idx1 := strings.Index(desc, "Out First")
	idx2 := strings.Index(desc, "Out Second")
	idx3 := strings.Index(desc, "Deg First")
	if idx1 < 0 || idx2 <= idx1 || idx3 <= idx2 || strings.Contains(desc, "Deg Second") || strings.Contains(desc, "Maint") || !strings.Contains(desc, "+2") {
		t.Fatalf("unexpected top-3 rollup description: %q", desc)
	}
}

func TestMachineViewRowKeyCollisionAndRollupCacheBoundary(t *testing.T) {
	// Duplicate IDs ("x", "x") alongside an ID containing NUL+ordinal ("x\x001"),
	// literal fallback-looking IDs ("machine#0"), and empty IDs must all render
	// as distinct machine groups without overwriting entries.
	machines := []machineview.Machine{
		{ID: "", Name: "Empty At Zero", Services: []machineview.Service{{ID: "s", Name: "Svc Zero", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}}}},
		{ID: "machine#0", Name: "Literal Fallback ID", Services: []machineview.Service{{ID: "s", Name: "Svc Literal", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}}}},
		{ID: "x", Name: "First X", Services: []machineview.Service{{ID: "s", Name: "Svc First X", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}}}},
		{ID: "x", Name: "Second X", Services: []machineview.Service{{ID: "s", Name: "Svc Second X", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}}}},
		{ID: "x\x001", Name: "Nul Ordinal X", Services: []machineview.Service{{ID: "s", Name: "Svc Nul X", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}}}},
		{ID: "bad\n{ctrl}", Name: "Control Bytes", Services: []machineview.Service{{ID: "s", Name: "Svc Ctrl", Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}}}}},
	}
	var state machineview.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			machineview.View(&state, machines, machineview.Options{
				Title:      prop.Str("Collision Fleet"),
				HideLegend: true,
			})
		})
	}, testkit.WithSize(640, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	for _, want := range []string{
		"Empty At Zero", "Svc Zero",
		"Literal Fallback ID", "Svc Literal",
		"First X", "Svc First X",
		"Second X", "Svc Second X",
		"Nul Ordinal X", "Svc Nul X",
		"Control Bytes", "Svc Ctrl",
	} {
		if !h.HasText(want) {
			t.Fatalf("missing row text %q after key construction; texts=%v", want, h.Texts())
		}
	}

	// Rollup cache must distinguish a NUL byte moved across adjacent Service.ID / Service.Name fields
	// ("a\x00b" + NUL + "c" vs "a" + NUL + "b\x00c").
	boundaryMachines := ui.NewSignalFunc([]machineview.Machine{{
		ID:   "m1",
		Name: "Boundary Node",
		Services: []machineview.Service{{
			ID:       "a\x00b",
			Name:     "c",
			Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Outage, Description: "Down"}},
		}},
	}}, nil)
	var bState machineview.State
	hb := testkit.New(t, func() {
		machineview.View(&bState, boundaryMachines, machineview.Options{
			DefaultCollapsed: true,
			HideHeader:       true,
			HideLegend:       true,
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	hb.SetLocale("en")
	hb.Frame()
	hb.Key(0, ui.KeyTab)
	hb.Key(0, ui.KeyTab)
	hb.Frame()
	if !hb.HasText("c · Down") {
		t.Fatalf("expected initial rollup detail with name 'c'; texts=%v", hb.Texts())
	}
	boundaryMachines.Set([]machineview.Machine{{
		ID:   "m1",
		Name: "Boundary Node",
		Services: []machineview.Service{{
			ID:       "a",
			Name:     "b\x00c",
			Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Outage, Description: "Down"}},
		}},
	}})
	hb.Frame()
	if !hb.HasText("b\x00c · Down") {
		t.Fatalf("rollup cache failed to invalidate on NUL boundary shift; texts=%v", hb.Texts())
	}
}

func TestMachineViewCollapseRollupAndSharedLegend(t *testing.T) {
	machines := sampleMachines()
	var state machineview.State

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			machineview.View(&state, machines, machineview.Options{
				Title:      prop.Str("Cluster Fleet"),
				Subtitle:   prop.Str("Last 30 minutes"),
				StartLabel: prop.Str("30m ago"),
				EndLabel:   prop.Str("Now"),
			})
		})
	}, testkit.WithSize(760, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("Cluster Fleet") || !h.HasText("Node Alpha") || !h.HasText("Terminal Pool") {
		t.Fatalf("expected expanded fleet header and service rows; texts=%v", h.Texts())
	}

	// Pin Outage on the shared top legend.
	h.MustClick("Outage 1")
	h.Frame()
	if state.Inspection().Pinned() != statusbar.Outage {
		t.Fatalf("expected shared inspection pinned to Outage, got %q", state.Inspection().Pinned())
	}

	// Collapse Node Alpha via its disclosure trigger.
	h.MustClick("Collapse Node Alpha")
	h.Frame()
	if state.Expanded("node-alpha", true) {
		t.Fatal("expected Node Alpha to be collapsed after click")
	}

	// CollapseHealthy should collapse all-green Node Beta and expand abnormal Node Alpha.
	state.CollapseHealthy(machines, nil)
	h.Frame()
	if !state.Expanded("node-alpha", true) {
		t.Fatal("expected abnormal Node Alpha to be expanded by CollapseHealthy")
	}
	if state.Expanded("node-beta", true) {
		t.Fatal("expected healthy Node Beta to be collapsed by CollapseHealthy")
	}

	// Escape clears the shared legend pin.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if state.Inspection().Pinned() != "" {
		t.Fatalf("expected Escape to clear shared legend pin, got %q", state.Inspection().Pinned())
	}
}

func TestCollapsedMachineUsesCurrentSummaryOverride(t *testing.T) {
	machines := sampleMachines()[:1]
	machines[0].SummarySegments = []statusbar.Segment{
		{ID: "t3", Label: "10:20", Status: statusbar.Maintenance, Description: "Planned maintenance"},
	}
	machinesSig := ui.NewSignalFunc(machines, nil)
	var state machineview.State

	h := testkit.New(t, func() {
		machineview.View(&state, machinesSig, machineview.Options{
			DefaultCollapsed: true,
			HideHeader:       true,
			HideLegend:       true,
		})
	}, testkit.WithSize(760, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)

	checkDetail := func(want string) {
		t.Helper()
		h.Frame()
		if !h.HasText(want) || h.HasText("Unrelated history") {
			t.Fatalf("expected override detail %q, texts=%v", want, h.Texts())
		}
	}
	checkDetail("Planned maintenance")

	machines[0].Services[0].Segments[2].Description = "Unrelated history"
	machines[0].Services[0].Segments[2].Status = statusbar.Outage
	machinesSig.Notify()
	checkDetail("Planned maintenance")

	machines[0].SummarySegments[0].Description = "Service restored"
	machines[0].SummarySegments[0].Status = statusbar.Operational
	machinesSig.Notify()
	checkDetail("Service restored")
}

func TestMachineViewEmptyFlatAndOLEDAppearances(t *testing.T) {
	machines := sampleMachines()
	modes := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, mode := range modes {
		var state machineview.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
				machineview.View(nil, []machineview.Machine(nil), machineview.Options{})
				machineview.View(&state, machines, machineview.Options{
					DefaultCollapsed: true,
					Flat:             true,
					HideHeader:       true,
				})
			})
		}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true), testkit.WithAppearanceOptions(mode))
		h.SetLocale("en")
		h.Frame()
		if !h.HasText("No machines available") || !h.HasText("Node Alpha") {
			t.Fatalf("mode %v: missing expected machine view content; texts=%v", mode, h.Texts())
		}
	}
}

func TestSummarizeEmptyMachineAndCustomSeverityBases(t *testing.T) {
	// 1. Empty-service machine alone and mixed with a healthy machine must report
	// WorstStatus=statusbar.Unknown (never healthy statusbar.Operational).
	emptyOnly := []machineview.Machine{{ID: "empty-1", Name: "Empty Node"}}
	sumEmpty := machineview.Summarize(emptyOnly, nil)
	if sumEmpty.TotalMachines != 1 || sumEmpty.HealthyMachines != 0 || sumEmpty.AffectedMachines != 1 || sumEmpty.WorstStatus != statusbar.Unknown {
		t.Fatalf("empty-only summary mismatch: %+v", sumEmpty)
	}

	healthy := sampleMachines()[1]
	mixed := []machineview.Machine{healthy, {ID: "empty-2", Name: "Unconfigured Node"}}
	sumMixed := machineview.Summarize(mixed, nil)
	if sumMixed.TotalMachines != 2 || sumMixed.HealthyMachines != 1 || sumMixed.AffectedMachines != 1 || sumMixed.WorstStatus != statusbar.Unknown {
		t.Fatalf("healthy+empty summary should report WorstStatus=statusbar.Unknown, got %+v", sumMixed)
	}

	// 2. Non-zero custom severity bases without explicit statusbar.Unknown must still treat
	// fallback statusbar.Unknown as worse than healthy and less severe than higher-severity faults.
	customSets := [][]statusbar.Status{
		{
			{ID: "ok", Label: "OK", Tone: statusbar.ToneSuccess, Severity: 100},
			{ID: "fail", Label: "Fail", Tone: statusbar.ToneDanger, Severity: 200},
		},
		{
			{ID: "ok", Label: "OK", Tone: statusbar.ToneSuccess, Severity: 100},
			{ID: "fail", Label: "Fail", Tone: statusbar.ToneDanger, Severity: 101},
		},
	}
	for idx, custom := range customSets {
		mHealthy := machineview.Machine{
			ID:   "m-ok",
			Name: "Healthy Custom",
			Services: []machineview.Service{{
				ID:       "s1",
				Name:     "Svc 1",
				Segments: []statusbar.Segment{{ID: "t1", Label: "Now", Status: "ok"}},
			}},
		}
		mUnknown := machineview.Machine{
			ID:   "m-unk",
			Name: "Unknown Custom",
			Services: []machineview.Service{
				{ID: "s1", Name: "Svc 1", Segments: []statusbar.Segment{{ID: "t1", Label: "Now", Status: "ok"}}},
				{ID: "s2", Name: "Svc 2", Segments: []statusbar.Segment{{ID: "t1", Label: "Now", Status: statusbar.Unknown}}},
			},
		}
		mFail := machineview.Machine{
			ID:   "m-fail",
			Name: "Fail Custom",
			Services: []machineview.Service{
				{ID: "s1", Name: "Svc 1", Segments: []statusbar.Segment{{ID: "t1", Label: "Now", Status: statusbar.Unknown}}},
				{ID: "s2", Name: "Svc 2", Segments: []statusbar.Segment{{ID: "t1", Label: "Now", Status: "fail"}}},
			},
		}

		rUnk := machineview.RollupMachine(mUnknown, custom)
		if !rUnk.Aligned || len(rUnk.Segments) != 1 || rUnk.Segments[0].Status != statusbar.Unknown {
			t.Fatalf("case %d: expected statusbar.Unknown to bubble above ok(100), got %+v", idx, rUnk)
		}
		rFail := machineview.RollupMachine(mFail, custom)
		if !rFail.Aligned || len(rFail.Segments) != 1 || rFail.Segments[0].Status != "fail" {
			t.Fatalf("case %d: expected fail to override fallback statusbar.Unknown, got %+v", idx, rFail)
		}

		fleet := []machineview.Machine{mHealthy, mUnknown}
		sum := machineview.Summarize(fleet, custom)
		if sum.HealthyMachines != 1 || sum.AffectedMachines != 1 || sum.WorstStatus != statusbar.Unknown {
			t.Fatalf("case %d: Summarize with ok(100)+statusbar.Unknown mismatch: %+v", idx, sum)
		}

		var st machineview.State
		st.CollapseHealthy(fleet, custom)
		if st.Expanded("m-ok", true) {
			t.Fatalf("case %d: CollapseHealthy should collapse all-ok machine", idx)
		}
		if !st.Expanded("m-unk", true) {
			t.Fatalf("case %d: CollapseHealthy should keep machine with statusbar.Unknown expanded", idx)
		}
	}
}

func TestMachineViewBidirectionalFocusTransferAndStableServiceKeys(t *testing.T) {
	machines := sampleMachines()[:1]
	machinesSig := ui.NewSignalFunc(machines, nil)
	var state machineview.State

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			machineview.View(&state, machinesSig, machineview.Options{
				Title:            prop.Str("Focus Fleet"),
				DefaultCollapsed: true,
				HideLegend:       true,
			})
		})
	}, testkit.WithSize(760, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MoveTo(ui.Point{X: 2, Y: 2})
	h.Frame()

	// Tab to the collapsed disclosure trigger, then Tab into its collapsed rollup bar.
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Expand Node Alpha") {
		t.Fatalf("expected Tab 1 on Expand Node Alpha; texts=%v", h.Texts())
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.HasText("Slow attach") {
		t.Fatalf("expected Tab 2 to focus collapsed rollup bar and inspect latest slot; texts=%v", h.Texts())
	}

	// Expanding from host while rollup bar is focused must transfer focus cleanly to disclosure trigger.
	state.ExpandAll(machines)
	h.Frame()
	h.Frame()
	if !h.Focused("Collapse Node Alpha") {
		t.Fatalf("expected expanding machine to move focus from unmounted rollup bar to Collapse Node Alpha; texts=%v", h.Texts())
	}

	// Tab into the second service ("Terminal Pool", ID="pty") and inspect its 10:10 Outage slot.
	for range 6 {
		h.Key(0, ui.KeyTab)
		h.Frame()
		if h.HasText("Slow attach") {
			break
		}
	}
	if !h.HasText("Slow attach") {
		t.Fatalf("expected keyboard focus on Terminal Pool bar; texts=%v", h.Texts())
	}
	h.Key(0, ui.KeyLeft)
	h.Frame()
	if !h.HasText("Socket reset") {
		t.Fatalf("expected Left arrow on Terminal Pool to show Socket reset; texts=%v", h.Texts())
	}

	// Prepend a new service before Coordinator and Terminal Pool: stable svc.ID keys
	// must keep keyboard focus and inspection state pinned to Terminal Pool.
	prepended := machineview.Service{
		ID:   "cache",
		Name: "Cache Pool",
		Segments: []statusbar.Segment{
			{ID: "t1", Label: "10:00", Status: statusbar.Operational},
			{ID: "t2", Label: "10:10", Status: statusbar.Maintenance, Description: "Cache warmup"},
			{ID: "t3", Label: "10:20", Status: statusbar.Operational},
		},
	}
	machines[0].Services = append([]machineview.Service{prepended}, machines[0].Services...)
	machinesSig.Notify()
	h.Frame()
	h.Frame()
	if !h.HasText("Socket reset") || h.HasText("Cache warmup") {
		t.Fatalf("prepending a service shifted or dropped focus on Terminal Pool; texts=%v", h.Texts())
	}

	// Collapsing while a service row bar is focused must transfer focus back to disclosure trigger.
	state.SetExpanded("node-alpha", false)
	h.Frame()
	h.Frame()
	if !h.Focused("Expand Node Alpha") {
		t.Fatalf("expected collapsing machine to move focus from service bar to Expand Node Alpha; texts=%v", h.Texts())
	}
}

func TestMachineViewSiblingEscapeIsolationAndHostPassthrough(t *testing.T) {
	machines := sampleMachines()[:1]
	var stateA, stateB machineview.State
	hostEscapes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEscape && ev.Mods == 0 {
				hostEscapes++
				return true
			}
			return false
		}).Children(func() {
			machineview.View(&stateA, machines, machineview.Options{
				Title:            prop.Str("Fleet A"),
				DefaultCollapsed: true,
			})
			machineview.View(&stateB, machines, machineview.Options{
				Title:            prop.Str("Fleet B"),
				DefaultCollapsed: true,
			})
		})
	}, testkit.WithSize(760, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MoveTo(ui.Point{X: 2, Y: 2})
	h.Frame()

	// Pin Outage in both sibling fleets independently.
	stateA.Inspection().SetPinned(statusbar.Outage)
	stateB.Inspection().SetPinned(statusbar.Outage)
	h.Frame()

	// Focus inside Fleet A's disclosure trigger (first disclosure in tree).
	for range 8 {
		h.Key(0, ui.KeyTab)
		h.Frame()
		if h.Focused("Expand Node Alpha") {
			break
		}
	}
	if !h.Focused("Expand Node Alpha") {
		t.Fatal("failed to focus Fleet A disclosure trigger")
	}

	// 1st Escape inside Fleet A clears Fleet A's pin only; Fleet B and host stay untouched.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if stateA.Inspection().Pinned() != "" {
		t.Fatalf("expected 1st Escape to clear Fleet A pin, got %q", stateA.Inspection().Pinned())
	}
	if stateB.Inspection().Pinned() != statusbar.Outage {
		t.Fatalf("Escape in Fleet A must not clear sibling Fleet B pin, got %q", stateB.Inspection().Pinned())
	}
	if hostEscapes != 0 {
		t.Fatalf("1st Escape should be consumed by Fleet A, got hostEscapes=%d", hostEscapes)
	}

	// 2nd Escape inside Fleet A has nothing left to dismiss and passes through to host.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if hostEscapes != 1 {
		t.Fatalf("2nd Escape should reach host container, got hostEscapes=%d", hostEscapes)
	}
	if stateB.Inspection().Pinned() != statusbar.Outage {
		t.Fatalf("2nd Escape in Fleet A must still preserve sibling Fleet B pin, got %q", stateB.Inspection().Pinned())
	}
}

func TestMachineViewServiceRowRTLIndentation(t *testing.T) {
	machines := sampleMachines()[:1]
	measureGaps := func(dir ui.Direction) (leftGap, rightGap float32) {
		var state machineview.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
				machineview.View(&state, machines, machineview.Options{
					Title:            prop.Str("RTL Fleet"),
					DefaultCollapsed: false,
					HideLegend:       true,
				})
			})
		}, testkit.WithSize(640, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SetDirection(dir)
		h.MoveTo(ui.Point{X: 2, Y: 2})
		h.Frame()

		card := h.MustAccessByRole(ui.RoleGroup, "Node Alpha")
		bar := h.MustAccessByRole(ui.RoleGroup, "Coordinator")
		return bar.Bounds.X - card.Bounds.X, (card.Bounds.X + card.Bounds.W) - (bar.Bounds.X + bar.Bounds.W)
	}

	ltrLeft, ltrRight := measureGaps(ui.LeftToRight)
	if ltrLeft-ltrRight < theme.SpaceControl-1 {
		t.Fatalf("LTR service row should indent on leading left edge by SpaceControl (%.1f): leftGap=%.1f rightGap=%.1f",
			theme.SpaceControl, ltrLeft, ltrRight)
	}

	rtlLeft, rtlRight := measureGaps(ui.RightToLeft)
	if rtlRight-rtlLeft < theme.SpaceControl-1 {
		t.Fatalf("RTL service row should indent on leading right edge by SpaceControl (%.1f): leftGap=%.1f rightGap=%.1f",
			theme.SpaceControl, rtlLeft, rtlRight)
	}
}
