package badgeexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	badgeexamples "github.com/mira-lake/mila-ui/examples/badge"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newModel() *badgeexamples.Model {
	return &badgeexamples.Model{
		Unread:      ui.NewSignal(12),
		HasUnread:   ui.NewSignal(true),
		Count:       ui.NewSignal(4),
		ShowUnread:  ui.NewSignal(true),
		ShowZero:    ui.NewSignal(false),
		CLIPresence: ui.NewSignal(badge.PresenceOnline),
		OpenMenuID:  ui.NewSignal(""),
		Folder:      ui.NewSignal("inbox"),
	}
}

func TestBadgeExamplesSmoke(t *testing.T) {
	mailGroups := []menu.MenuGroup{{
		ID: "folders",
		Items: []menu.Entry{{
			ID:    "menu-inbox",
			Label: "Inbox",
			Icon:  icons.Inbox(),
		}},
	}}

	cases := []struct {
		name  string
		want  string
		mount func(*badgeexamples.Model)
	}{
		{"Badge-01", "NEW", badgeexamples.Badge01},
		{"Badge-02", "Regional Gateway", badgeexamples.Badge02},
		{"Badge-03", "Show unread count", badgeexamples.Badge03},
		{"Badge-04", "8", func(*badgeexamples.Model) { badgeexamples.Badge04() }},
		{"Badge-05", "claude-code CLI", badgeexamples.Badge05},
		{"Badge-06", "Inbox", func(m *badgeexamples.Model) { badgeexamples.Badge06(m, mailGroups, func(string) {}) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := newModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText(tc.want) {
				if _, ok := tt.AccessNamed(tc.want); !ok {
					t.Fatalf("%s: missing expected text or accessible node %q", tc.name, tc.want)
				}
			}
		})
	}
}

func TestBadge03VisibilitySwitchToggle(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := newModel()
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
			badgeexamples.Badge03(model)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Show unread count"); err != nil {
		t.Fatalf("click switch: %v", err)
	}
	if model.ShowUnread.Peek() {
		t.Fatal("expected ShowUnread to toggle off")
	}
}
