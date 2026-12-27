package machineview_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/x/machineview"
)

func TestCrossWindowDefaultStatusDictionaryKeepsOwningWindowLocale(t *testing.T) {
	useCustom := ui.NewSignal(true)
	custom := []statusbar.Status{
		{ID: statusbar.Operational, Label: "Custom OK", Tone: statusbar.ToneSuccess, Severity: 0},
		{ID: statusbar.Degraded, Label: "Custom Slow", Tone: statusbar.ToneWarning, Severity: 30},
		{ID: statusbar.Outage, Label: "Custom Down", Tone: statusbar.ToneDanger, Severity: 40},
	}
	machines := []machineview.Machine{{
		ID:   "node-1",
		Name: "Node One",
		Services: []machineview.Service{
			{
				ID: "api", Name: "API",
				Segments: []statusbar.Segment{
					{ID: "s1", Label: "10:00", Status: statusbar.Degraded},
				},
			},
			{
				ID: "db", Name: "DB",
				Segments: []statusbar.Segment{
					{ID: "s1", Label: "10:00", Status: statusbar.Outage},
				},
			},
		},
	}}

	// Window A (zh-Hans) triggers resetting shared customStatuses to nil.
	winA := testkit.New(t, func() {
		ui.ButtonBase().Label("Reset").OnClick(func() {
			useCustom.Set(false)
		}).Style(style.Width(80), style.Height(32))
	}, testkit.WithSize(200, 100), testkit.WithReduceMotion(true))
	winA.SetLocale("zh-Hans")
	winA.Frame()

	// Window B (en) renders MachineView consuming the shared customStatuses signal.
	var st machineview.State
	winB := testkit.New(t, func() {
		machineview.View(&st, machines, machineview.Options{
			Title:            prop.Str("Cluster"),
			DefaultCollapsed: true,
			Statuses: func() []statusbar.Status {
				if useCustom.Get() {
					return custom
				}
				return nil
			},
		}).Style(style.Width(style.Fill))
	}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))
	winB.SetLocale("en")
	winB.Frame()

	// Trigger update from inside Window A's event turn.
	if err := winA.Click("Reset"); err != nil {
		t.Fatalf("click reset in window A: %v", err)
	}
	winA.Frame()
	winB.Frame()

	// Window B's default rollup labels must remain English, never cached from Window A's zh-Hans.
	allTexts := strings.Join(winB.Texts(), " | ")
	if strings.Contains(allTexts, "中断") || strings.Contains(allTexts, "降级") || strings.Contains(allTexts, "正常") {
		t.Fatalf("window B cached window A's Chinese default status labels: %s", allTexts)
	}
	if !strings.Contains(allTexts, "Outage") && !strings.Contains(allTexts, "Degraded") {
		t.Fatalf("window B missing English default status labels after reset: %s", allTexts)
	}
	winB.MustFocus("Expand Node One")
	winB.Key(0, ui.KeyTab)
	winB.Frame()
	if !winB.HasText("DB (Outage) · API (Degraded)") {
		t.Fatalf("wrong rollup description: %v", winB.Texts())
	}
}
