package expandablecardexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	expandablecardexamples "github.com/mira-lake/mila-ui/examples/expandablecard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableCardExamplesSmoke(t *testing.T) {
	cases := []struct {
		name      string
		open      bool
		more      bool
		title     string
		mount     func(*expandablecardexamples.Model)
		afterOpen func(*testing.T, *ui.Tester, *expandablecardexamples.Model)
	}{
		{"ExpandableCard-01", false, false, "Session statistics", expandablecardexamples.ExpandableCard01, nil},
		{"ExpandableCard-02", true, false, "Execution environment", expandablecardexamples.ExpandableCard02, nil},
		{"ExpandableCard-03", true, false, "Execution plan", expandablecardexamples.ExpandableCard03, func(t *testing.T, tt *ui.Tester, m *expandablecardexamples.Model) {
			m.More.Set(true)
			tt.Frame()
			if !tt.HasText("5") {
				t.Fatal("ExpandableCard-03 did not update summary count")
			}
		}},
		{"ExpandableCard-04", false, false, "Delivery details", expandablecardexamples.ExpandableCard04, func(t *testing.T, tt *ui.Tester, m *expandablecardexamples.Model) {
			if err := tt.Click("Update version"); err != nil {
				t.Fatalf("click Update version: %v", err)
			}
			if m.Version.Peek() != 2 || m.Open.Peek() {
				t.Fatalf("header action failed: version=%d open=%v", m.Version.Peek(), m.Open.Peek())
			}
		}},
		{"ExpandableCard-05", false, false, "Working environment", expandablecardexamples.ExpandableCard05, nil},
		{"ExpandableCard-06", true, false, "Reference documents", expandablecardexamples.ExpandableCard06, func(t *testing.T, tt *ui.Tester, m *expandablecardexamples.Model) {
			if err := tt.Click("Refresh documents"); err != nil {
				t.Fatalf("click Refresh documents: %v", err)
			}
			if m.Version.Peek() != 2 || !m.Open.Peek() {
				t.Fatalf("flat refresh failed: version=%d open=%v", m.Version.Peek(), m.Open.Peek())
			}
		}},
		{"ExpandableCard-07", true, true, "Reference documents", expandablecardexamples.ExpandableCard07, func(t *testing.T, tt *ui.Tester, m *expandablecardexamples.Model) {
			if !tt.HasText("Review activity") || !tt.HasText("Saved views") {
				t.Fatal("ExpandableCard-07 missing stacked sections")
			}
		}},
		{"ExpandableCard-08", true, false, "Storage", expandablecardexamples.ExpandableCard08, func(t *testing.T, tt *ui.Tester, m *expandablecardexamples.Model) {
			if err := tt.Click("Documents, 4.2 GB"); err != nil {
				t.Fatalf("click Documents segment: %v", err)
			}
			if !m.Open.Peek() {
				t.Fatal("summary strip inspection toggled disclosure")
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := expandablecardexamples.NewModel(tc.open, tc.more)
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")

			if tc.afterOpen != nil {
				tc.afterOpen(t, tt, model)
			}
			wasOpen := model.Open.Peek()
			if err := tt.Click(tc.title); err != nil {
				t.Fatalf("%s click %q: %v", tc.name, tc.title, err)
			}
			tt.Advance(time.Second)
			if model.Open.Peek() == wasOpen {
				t.Fatalf("%s did not toggle open state", tc.name)
			}
		})
	}
}
