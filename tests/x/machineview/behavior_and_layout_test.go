package machineview_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func TestRollupMachineEdgeCases(t *testing.T) {
	t.Run("empty-services-and-empty-segments", func(t *testing.T) {
		noServices := machineview.Machine{ID: "empty", Name: "Empty"}
		if res := machineview.RollupMachine(noServices, nil); res.Aligned || len(res.Segments) != 0 {
			t.Fatalf("empty services rollup = %+v, want unaligned empty", res)
		}
		emptySegments := machineview.Machine{
			ID:   "no-seg",
			Name: "No Segments",
			Services: []machineview.Service{
				{ID: "svc-a", Name: "API"},
			},
		}
		if res := machineview.RollupMachine(emptySegments, nil); res.Aligned || len(res.Segments) != 0 {
			t.Fatalf("empty segments rollup = %+v, want unaligned empty", res)
		}
	})

	t.Run("single-service-preserves-description-and-shared-ids", func(t *testing.T) {
		m := machineview.Machine{
			ID:   "solo",
			Name: "Solo Node",
			Services: []machineview.Service{
				{
					ID:   "api",
					Name: "API",
					Segments: []statusbar.Segment{
						{ID: "bucket-1", Label: "09:00", Status: statusbar.Operational, Description: "Steady traffic"},
						{ID: "bucket-2", Label: "09:10", Status: statusbar.Degraded, Description: "Elevated latency"},
					},
				},
			},
		}
		res := machineview.RollupMachine(m, nil)
		if !res.Aligned || len(res.Segments) != 2 {
			t.Fatalf("solo rollup = %+v, want 2 aligned segments", res)
		}
		if res.Segments[0].ID != "bucket-1" || res.Segments[0].Description != "Steady traffic" {
			t.Fatalf("healthy single-service segment = %+v", res.Segments[0])
		}
		if res.Segments[1].ID != "bucket-2" || res.Segments[1].Description != "API · Elevated latency" {
			t.Fatalf("degraded single-service segment = %+v", res.Segments[1])
		}
	})

	t.Run("partially-empty-labels-align-and-mismatched-labels-fail", func(t *testing.T) {
		partial := machineview.Machine{
			Name: "Named Fallback",
			Services: []machineview.Service{
				{
					ID:   "a",
					Name: "Alpha",
					Segments: []statusbar.Segment{
						{ID: "a1", Label: "", Status: statusbar.Operational},
						{ID: "a2", Label: "10:10", Status: statusbar.Degraded},
					},
				},
				{
					ID:   "b",
					Name: "Beta",
					Segments: []statusbar.Segment{
						{ID: "b1", Label: "10:00", Status: statusbar.Operational},
						{ID: "b2", Label: "", Status: statusbar.Operational},
					},
				},
			},
		}
		res := machineview.RollupMachine(partial, nil)
		if !res.Aligned || len(res.Segments) != 2 {
			t.Fatalf("partial label rollup = %+v, want aligned", res)
		}
		if res.Segments[0].Label != "10:00" || res.Segments[1].Label != "10:10" {
			t.Fatalf("merged labels = (%q, %q), want (10:00, 10:10)", res.Segments[0].Label, res.Segments[1].Label)
		}
		if res.Segments[0].ID != "Named Fallback#0" {
			t.Fatalf("differing segment IDs fallback = %q, want Named Fallback#0", res.Segments[0].ID)
		}
		if res.Segments[1].Description != "Alpha" {
			t.Fatalf("single affected without detail = %q, want Alpha", res.Segments[1].Description)
		}

		mismatched := machineview.Machine{
			ID: "mismatch",
			Services: []machineview.Service{
				{ID: "a", Segments: []statusbar.Segment{{Label: "10:00", Status: statusbar.Operational}}},
				{ID: "b", Segments: []statusbar.Segment{{Label: "10:05", Status: statusbar.Operational}}},
			},
		}
		if bad := machineview.RollupMachine(mismatched, nil); bad.Aligned {
			t.Fatalf("mismatched period labels should not align: %+v", bad)
		}
	})

	t.Run("summary-segments-returns-defensive-copy", func(t *testing.T) {
		orig := []statusbar.Segment{{ID: "s0", Label: "Now", Status: statusbar.Operational}}
		m := machineview.Machine{ID: "copy", SummarySegments: orig}
		res := machineview.RollupMachine(m, nil)
		if !res.Aligned || len(res.Segments) != 1 {
			t.Fatalf("summary override = %+v", res)
		}
		res.Segments[0].Status = statusbar.Outage
		if orig[0].Status != statusbar.Operational {
			t.Fatal("mutating RollupResult.Segments mutated caller SummarySegments")
		}
	})

	t.Run("custom-dictionary-deduplicates-and-fills-empty-labels", func(t *testing.T) {
		custom := []statusbar.Status{
			{ID: "", Label: "Ignored", Severity: 0},
			{ID: "ok", Label: "", Tone: statusbar.ToneSuccess, Severity: 1},
			{ID: "ok", Label: "Duplicate", Tone: statusbar.ToneDanger, Severity: 99},
			{ID: "warn", Label: "", Tone: statusbar.ToneWarning, Severity: 5},
			{ID: statusbar.Unknown, Label: "No Signal", Tone: statusbar.ToneNeutral, Severity: 2},
		}
		m := machineview.Machine{
			ID: "dedup",
			Services: []machineview.Service{
				{
					Name: "First",
					Segments: []statusbar.Segment{
						{Label: "t1", Status: "ok"},
						{Label: "t2", Status: "unlisted"},
					},
				},
				{
					ID: "second-id",
					Segments: []statusbar.Segment{
						{Label: "t1", Status: "warn"},
						{Label: "t2", Status: "warn"},
					},
				},
			},
		}
		res := machineview.RollupMachine(m, custom)
		if !res.Aligned || len(res.Segments) != 2 {
			t.Fatalf("custom rollup = %+v", res)
		}
		if res.Segments[0].Status != "warn" || res.Segments[0].Description != "second-id" {
			t.Fatalf("segment 0 = %+v", res.Segments[0])
		}
		if res.Segments[1].Status != "warn" || !strings.Contains(res.Segments[1].Description, "second-id (warn)") || !strings.Contains(res.Segments[1].Description, "First (No Signal)") {
			t.Fatalf("segment 1 = %+v", res.Segments[1])
		}
	})
}

func TestSummarizeMultiMachineAndCurrentOverride(t *testing.T) {
	if empty := machineview.Summarize(nil, nil); empty.TotalMachines != 0 || empty.WorstStatus != "" || len(empty.SegmentCounts) != 0 {
		t.Fatalf("empty summarize = %+v", empty)
	}

	machines := []machineview.Machine{
		{
			ID:   "m-current-override",
			Name: "Override Node",
			Services: []machineview.Service{
				{
					ID:      "api",
					Name:    "API",
					Current: statusbar.Outage, // Overrides operational last segment.
					Segments: []statusbar.Segment{
						{Status: statusbar.Operational},
						{Status: statusbar.Operational},
					},
				},
				{
					ID:   "worker",
					Name: "Worker",
					// Empty Current and empty Segments -> statusbar.Unknown.
				},
			},
		},
		{
			ID:   "m-healthy",
			Name: "Healthy Node",
			Services: []machineview.Service{
				{
					ID:   "db",
					Name: "DB",
					Segments: []statusbar.Segment{
						{Status: statusbar.Degraded},
						{Status: statusbar.Operational},
					},
				},
			},
		},
		{
			ID:   "m-unknown-seg",
			Name: "Unknown Seg Node",
			Services: []machineview.Service{
				{
					ID:   "proxy",
					Name: "Proxy",
					Segments: []statusbar.Segment{
						{Status: "not-in-dict"},
					},
				},
			},
		},
	}

	sum := machineview.Summarize(machines, nil)
	if sum.TotalMachines != 3 || sum.HealthyMachines != 1 || sum.AffectedMachines != 2 {
		t.Fatalf("machine counts = %+v, want total=3 healthy=1 affected=2", sum)
	}
	if sum.TotalServices != 4 || sum.AffectedServices != 3 {
		t.Fatalf("service counts = %+v, want total=4 affected=3", sum)
	}
	if sum.WorstStatus != statusbar.Outage {
		t.Fatalf("WorstStatus = %q, want %q", sum.WorstStatus, statusbar.Outage)
	}
	if sum.SegmentCounts[statusbar.Operational] != 3 || sum.SegmentCounts[statusbar.Degraded] != 1 || sum.SegmentCounts[statusbar.Unknown] != 1 {
		t.Fatalf("SegmentCounts = %+v", sum.SegmentCounts)
	}
}

func TestMachineViewNilStateLocalDisclosureAndLegendPin(t *testing.T) {
	machines := sampleMachines()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			machineview.View(nil, machines, machineview.Options{
				Title:            prop.Str("Local Fleet"),
				DefaultCollapsed: true,
			})
		})
	}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if h.HasText("Terminal Pool") {
		t.Fatal("expected Node Alpha collapsed initially with nil State")
	}

	// Expand Node Alpha via keyboard Space on its disclosure trigger.
	h.MustFocus("Expand Node Alpha")
	h.Key(0, ui.KeySpace)
	h.Frame()
	if !h.HasText("Terminal Pool") || !h.HasText("Coordinator") {
		t.Fatalf("Space on disclosure trigger did not expand Node Alpha; texts=%v", h.Texts())
	}

	// Collapse back via keyboard Enter.
	h.MustFocus("Collapse Node Alpha")
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if h.HasText("Terminal Pool") {
		t.Fatalf("Enter on disclosure trigger did not collapse Node Alpha; texts=%v", h.Texts())
	}

	// Shared legend pin toggles on and off (both via Escape and repeat click) with nil State.
	outagePill := func() bool {
		t.Helper()
		node, ok := h.AccessNamed("Outage 1")
		if !ok {
			t.Fatal("missing Outage 1 legend toggle")
		}
		return node.Checked
	}
	if outagePill() {
		t.Fatal("expected Outage 1 legend toggle initially unpinned")
	}
	h.MustClick("Outage 1")
	h.Frame()
	if !outagePill() {
		t.Fatal("clicking Outage 1 did not pin the shared legend filter")
	}
	h.MustFocus("Expand Node Alpha")
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if outagePill() {
		t.Fatal("Escape did not unpin the shared legend filter")
	}
	h.MustClick("Outage 1")
	h.Frame()
	if !outagePill() {
		t.Fatal("second click on Outage 1 did not re-pin legend filter")
	}
	h.MustClick("Outage 1")
	h.Frame()
	if outagePill() {
		t.Fatal("repeat click on Outage 1 did not unpin legend filter")
	}
	h.AssertClean()
}

func TestMachineViewStateBulkHelpersAndDynamicFiltering(t *testing.T) {
	all := sampleMachines()
	all = append(all, machineview.Machine{
		ID:       "node-empty",
		Name:     "Node Empty",
		Detail:   "staging",
		Services: nil,
	})
	filterUnhealthy := ui.NewSignal(false)
	var state machineview.State

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			machineview.View(&state, func() []machineview.Machine {
				if !filterUnhealthy.Get() {
					return all
				}
				return []machineview.Machine{all[0], all[2]}
			}, machineview.Options{
				Title: prop.Str("Filterable Fleet"),
			})
		})
	}, testkit.WithSize(760, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// CollapseAll hides all service rows and empty-service notices.
	state.CollapseAll(all)
	h.Frame()
	if h.HasText("Terminal Pool") || h.HasText("Worker Gateway") {
		t.Fatalf("CollapseAll left service rows mounted; texts=%v", h.Texts())
	}

	// ExpandAll shows services and the empty-service notice for Node Empty.
	state.ExpandAll(all)
	h.Frame()
	if !h.HasText("Terminal Pool") || !h.HasText("Worker Gateway") || !h.HasText("No monitored services") {
		t.Fatalf("ExpandAll missing expected rows; texts=%v", h.Texts())
	}

	// CollapseHealthy collapses only Node Beta, keeping abnormal Node Alpha and zero-service Node Empty expanded.
	state.CollapseHealthy(all, nil)
	h.Frame()
	if !state.Expanded("node-alpha", false) || state.Expanded("node-beta", true) || !state.Expanded("node-empty", false) {
		t.Fatalf("CollapseHealthy states = alpha:%v beta:%v empty:%v",
			state.Expanded("node-alpha", false), state.Expanded("node-beta", true), state.Expanded("node-empty", false))
	}

	// Dynamically filter out healthy machines and verify fleet summary pill updates cleanly.
	filterUnhealthy.Set(true)
	h.Frame()
	if h.HasText("Node Beta") {
		t.Fatal("filtered-out healthy machine remained visible")
	}
	if !h.HasText("Node Alpha") || !h.HasText("Node Empty") {
		t.Fatalf("filtered view missing remaining machines; texts=%v", h.Texts())
	}

	// Clearing all machines transitions cleanly to empty state and hides footer/legend.
	all = nil
	filterUnhealthy.Set(false)
	h.Frame()
	if !h.HasText("No machines available") {
		t.Fatalf("empty filtered fleet did not render empty message; texts=%v", h.Texts())
	}
}

func TestMachineViewResponsiveWidthsBarBlockAndServiceNameFallbacks(t *testing.T) {
	machines := []machineview.Machine{
		{
			ID:     "node-single",
			Name:   "Edge Node With A Long Hostname",
			Role:   "Ingress Proxy",
			Detail: "us-west-2 · 99.9%",
			Services: []machineview.Service{
				{
					ID:       "",
					Name:     "", // Falls back to "#1"
					Role:     "Daemon",
					Uptime:   "99.9%",
					Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Operational}},
				},
				{
					ID:       "worker-id-only",
					Name:     "", // Falls back to ID
					Uptime:   "91.0%",
					Segments: []statusbar.Segment{{ID: "t1", Label: "10:00", Status: statusbar.Maintenance}},
				},
			},
		},
	}

	for _, width := range []float32{280, 480, 820} {
		for _, barStyle := range []statusbar.Style{statusbar.StyleStrip, statusbar.StyleBlock} {
			var state machineview.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
					machineview.View(&state, machines, machineview.Options{
						Title:      prop.Str("Responsive Fleet"),
						Subtitle:   prop.Str("Live status across regions"),
						StartLabel: prop.Str("1h ago"),
						EndLabel:   prop.Str("Now"),
						BarStyle:   barStyle,
						HeaderActions: func() {
							button.Button("Collapse", button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
							}).OnClick(func() {
								state.CollapseAll(machines)
							})
						},
					})
				})
			}, testkit.WithSize(width, 520), testkit.WithReduceMotion(true), testkit.WithMode(theme.AppearanceDark))
			h.SetLocale("en")
			h.Frame()

			for _, want := range []string{"Responsive Fleet", "#1", "worker-id-only", "1h ago", "Now"} {
				if !h.HasText(want) {
					t.Fatalf("width=%g style=%v: missing %q; texts=%v", width, barStyle, want, h.Texts())
				}
			}
			card := h.MustAccessByRole(ui.RoleGroup, "Edge Node With A Long Hostname").Bounds
			if card.X < 0 || card.W <= 0 || card.X+card.W > width {
				t.Fatalf("width=%g style=%v: card bounds overflowed viewport: %+v", width, barStyle, card)
			}
			for _, node := range h.AccessAll() {
				if node.UnclippedBounds.W <= 0 || node.UnclippedBounds.H <= 0 {
					continue
				}
				if node.UnclippedBounds.X < -0.5 || node.UnclippedBounds.X+node.UnclippedBounds.W > width+0.5 {
					t.Fatalf("width=%g style=%v: access node %q (%v) overflowed viewport: %+v",
						width, barStyle, node.Name, node.Role, node.UnclippedBounds)
				}
			}
			h.MustClick("Collapse")
			h.Frame()
			if state.Expanded("node-single", true) {
				t.Fatalf("width=%g style=%v: HeaderActions Collapse button did not collapse machine", width, barStyle)
			}
		}
	}
}
