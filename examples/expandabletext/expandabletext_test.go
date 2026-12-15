package expandabletextexamples_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	expandabletextexamples "github.com/mira-lake/mila-ui/examples/expandabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableTextExamplesSmoke(t *testing.T) {
	longText := strings.Join([]string{
		"Line 1: Expandable text preserves the complete host-owned value.",
		"Line 2: It renders a bounded line preview matched to its surface.",
		"Line 3: Readers expand the full text only when needed.",
		"Line 4: Copying or inspecting keeps every original line intact.",
		"Line 5: Disclosure state stays on the owning message signal.",
		"Line 6: Reduced motion settles directly at the target height.",
		"Line 7: Compact and extended line budgets share one component.",
		"Line 8: Long reports fold cleanly without truncating host data.",
	}, "\n")
	cases := []struct {
		name  string
		mount func(*expandabletextexamples.Message)
	}{
		{"ExpandableText-01", expandabletextexamples.ExpandableText01},
		{"ExpandableText-02", expandabletextexamples.ExpandableText02},
		{"ExpandableText-03", expandabletextexamples.ExpandableText03},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			msg := &expandabletextexamples.Message{
				ID:       tc.name,
				Text:     longText,
				Expanded: ui.NewSignal(false),
			}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(msg)
				})
			}, 960, 640)
			defer tt.Close()
			tt.Frame()

			if err := tt.Click("Read more"); err != nil {
				t.Fatalf("%s: click Read more: %v", tc.name, err)
			}
			tt.Advance(time.Second)
			if !msg.Expanded.Peek() {
				t.Fatalf("%s: Expanded signal did not become true", tc.name)
			}
			if btn, ok := tt.AccessByRole(ui.RoleButton, "Show less"); !ok || !btn.Expanded {
				t.Fatalf("%s: missing expanded Show less control: ok=%v acc=%+v", tc.name, ok, btn)
			}
		})
	}
}
