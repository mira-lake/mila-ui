package enveditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEnvEditorZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st enveditor.State
	rows := ui.NewSignalFunc([]enveditor.Variable{
		{ID: "v1", Key: "APP_ENV", Value: "production"},
		{ID: "v2", Key: "LOG_LEVEL", Value: "info"},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Button("Outside").Key("outside")
			ui.Show(mounted, func() {
				enveditor.Editor(&st, rows, enveditor.Options{
					Title:       prop.Str("Environment variables"),
					Description: prop.Str("Runtime configuration pairs"),
					Environment: true,
					OnChange:    rows.Set,
				}).Key("enveditor-idle")
			})
		})
	}, testkit.WithSize(680, 560))
	h.SetLocale("en")
	h.Frame()

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Add a variable row, type into it, open and cancel paste import, blur focus, and verify zero idle repaints.
	h.MustClick("Add variable")
	h.Type("CACHE_TTL")
	h.MustClick("Paste .env")
	h.Frame()
	if !h.Focused("Paste a .env file") {
		t.Fatal("EnvEditor paste drawer did not open")
	}
	h.Key(0, ui.KeyEscape)
	h.MustClick("Outside")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Reopen paste drawer (focusing its native input) and verify clean unmount tears down timers cleanly.
	h.MustClick("Paste .env")
	h.SettleFrames(2)
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
}
