package buttonface_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestBindToggleFollowsHost(t *testing.T) {
	ui.TakeTurn(t)
	pressed := ui.NewSignal(false)
	requests := 0
	tt := ui.NewTester(func() {
		el := button.Button("Translate", button.Options{}).OnClick(func() { requests++ })
		buttonface.BindToggle(el, pressed.Get)
	}, 240, 80)
	defer func() {
		tt.Close()
		internaltest.AssertClean(t, tt)
	}()
	check := func(want bool) {
		t.Helper()
		tt.Frame()
		b, ok := tt.AccessByRole(ui.RoleToggleButton, "Translate")
		if !ok || b.Checked != want {
			t.Fatalf("toggle found=%v checked=%v, want checked=%v", ok, b.Checked, want)
		}
	}
	check(false)
	if err := tt.Click("Translate"); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("click requests = %d, want 1", requests)
	}
	check(false)
	pressed.Set(true)
	check(true)
	pressed.Set(false)
	check(false)
}
