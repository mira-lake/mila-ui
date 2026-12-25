package meterexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	meterexamples "github.com/mira-lake/mila-ui/examples/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

func TestUsageMeterExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name      string
		build     func()
		wantText  string
		wantMeter bool
	}{
		{"UsageMeter-01", meterexamples.UsageMeter01, "62.0%", true},
		{"UsageMeter-02", meterexamples.UsageMeter02, "Documents", true},
		{"UsageMeter-03", meterexamples.UsageMeter03, "62.0%", true},
		{"UsageMeter-04", meterexamples.UsageMeter04, "93.0%", true},
		{"UsageMeter-05", meterexamples.UsageMeter05, "124.0%", true},
		{"UsageMeter-06", meterexamples.UsageMeter06, "Workspace storage", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(tc.build)
			}, 480, 260)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText(tc.wantText) {
				t.Fatalf("missing expected text %q; got %v", tc.wantText, tt.Texts())
			}
			_, hasMeter := tt.AccessByRole(ui.RoleMeter, "")
			if hasMeter != tc.wantMeter {
				t.Fatalf("RoleMeter present = %v, want %v", hasMeter, tc.wantMeter)
			}
		})
	}
}

func TestCapacityAndReadingRowExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name     string
		build    func()
		wantName string
		wantText string
	}{
		{"CapacityBar-01", meterexamples.CapacityBar01, "Workspace storage · 62.0% · 62 / 100 GB", "62%"},
		{"CapacityBar-02", meterexamples.CapacityBar02, "Workspace storage · 62.0% · 62 / 100 GB", ""},
		{"CapacityBar-03", meterexamples.CapacityBar03, "Storage · 54 GB used, 82 GB projected", ""},
		{"ReadingRow-05", meterexamples.ReadingRow05, "Weekly · 65.0% · Elapsed 40%", ""},
		{"ReadingRow-06", meterexamples.ReadingRow06, "Weekly", "Near limit (≤10% left)"},
		{"ReadingRow-01", meterexamples.ReadingRow01, "Media library", ""},
		{"ReadingRow-02", meterexamples.ReadingRow02, "Archive", ""},
		{"ReadingRow-03", meterexamples.ReadingRow03, "Weekly", ""},
		{"ReadingRow-04", meterexamples.ReadingRow04, "Primary", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceInline)).Children(tc.build)
			}, 560, 320)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			role := ui.RoleMeter
			if tc.name == "CapacityBar-03" {
				role = ui.RoleImage
			}
			found := false
			for _, node := range tt.AccessAll() {
				if node.Role == role && (node.Name == tc.wantName || len(node.Name) >= len(tc.wantName) && node.Name[:len(tc.wantName)] == tc.wantName) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("missing role %v starting with %q; texts=%v", role, tc.wantName, tt.Texts())
			}
			if tc.wantText != "" && !tt.HasText(tc.wantText) {
				t.Fatalf("missing expected text %q; texts=%v", tc.wantText, tt.Texts())
			}
		})
	}

	t.Run("BarStrip-01", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		selected := ui.NewSignal("current")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
				meterexamples.BarStrip01(selected)
			})
		}, 560, 220)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleGroup, "Period comparison"); !ok {
			t.Fatalf("missing BarStrip-01 group: %v", tt.Texts())
		}
		if err := tt.Click("12/01 · 29.1×"); err != nil {
			t.Fatalf("click BarStrip-01 tile: %v", err)
		}
		if selected.Peek() != "w2" {
			t.Fatalf("selected = %q, want w2", selected.Peek())
		}
	})
}

func TestContextExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)

	t.Run("Context-01", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		reads, compacts := 0, 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
				meterexamples.Context01(
					func(meter.ContextRead) { reads++ },
					func() { compacts++ },
				)
			})
		}, 480, 420)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("67.0%") {
			t.Fatalf("missing 67.0%% reading: %v", tt.Texts())
		}
		if err := tt.Click("Context capacity 67.0%"); err != nil {
			t.Fatalf("open capacity popover: %v", err)
		}
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("134k / 200k") {
			t.Fatalf("missing popover summary: %v", tt.Texts())
		}
		if err := tt.Click("Compact context"); err != nil {
			t.Fatalf("click Compact context: %v", err)
		}
		if compacts != 1 {
			t.Fatalf("compacts = %d, want 1", compacts)
		}
		_ = reads
	})

	t.Run("Context-02", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &meterexamples.ContextUsageModel{Expanded: ui.NewSignal(true)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(380), style.Padding(theme.SpaceGroup)).Children(func() {
				meterexamples.Context02(model)
			})
		}, 440, 520)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("64.0%") || !tt.HasText("Tool definitions") {
			t.Fatalf("missing context usage breakdown: %v", tt.Texts())
		}
	})

	t.Run("Context-03", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		compacts := 0
		model := meterexamples.NewContextWindowModel(func() { compacts++ })
		defer model.Capacity.Dismiss()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(380), style.Padding(theme.SpaceGroup)).Children(func() {
				meterexamples.Context03(model)
			})
		}, 440, 620)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("318.4k") {
			t.Fatalf("missing context window reading: %v", tt.Texts())
		}
		if err := tt.Click("Compact context"); err != nil {
			t.Fatalf("click Compact context: %v", err)
		}
		if compacts != 1 {
			t.Fatalf("compacts = %d, want 1", compacts)
		}
	})
}
