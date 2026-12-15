package stepperexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	stepperexamples "github.com/mira-lake/mila-ui/examples/stepper"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name string
		want string
		run  func(*stepper.State)
	}{
		{"Stepper-01", "Verification", stepperexamples.Stepper01},
		{"Stepper-02", "Pay", stepperexamples.Stepper02},
		{"Stepper-03", "Confirm the account and access scope.", stepperexamples.Stepper03},
		{"Stepper-04", "Verify identity and the original request.", stepperexamples.Stepper04},
		{"Stepper-05", "Verification failed. Confirm to retry.", stepperexamples.Stepper05},
		{"Stepper-07", "Pay", stepperexamples.Stepper07},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var model stepper.State
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.run(&model)
				})
			}, 760, 320)
			defer tt.Close()

			if !tt.HasText(tc.want) {
				t.Fatalf("missing expected text %q", tc.want)
			}
			if !model.Update("verify", status.Done, "Verified") {
				t.Fatal("model.Update failed")
			}
			tt.Frame()
		})
	}

	t.Run("Stepper-06", func(t *testing.T) {
		var model stepper.State
		selected := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				stepperexamples.Stepper06(&model, func(id string) { selected = id })
			})
		}, 760, 260)
		defer tt.Close()

		if err := tt.Click("Login"); err != nil {
			t.Fatalf("click Login: %v", err)
		}
		if selected != "login" {
			t.Fatalf("selected = %q, want login", selected)
		}
	})
}
