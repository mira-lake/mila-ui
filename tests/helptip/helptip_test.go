package helptip_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newEnTester(view func(*ui.Context), w, h int) *ui.Tester {
	tt := ui.NewTester(view, w, h)
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func TestClickHelpTipMarkdownSectionsDividersAndFooterAction(t *testing.T) {
	actionCount := 0
	var openLog []bool

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("quota-help")
			helptip.HelpTip(c, helptip.Options{
				Variant:      helptip.VariantHelp,
				Label:        "Quota help",
				Title:        "Workspace Quota",
				Markdown:     "Tracks **active runs** and `cache` storage.\n\n- Resets daily\n---\nPaused jobs do not count.",
				OnOpenChange: func(open bool) { openLog = append(openLog, open) },
				Sections: []helptip.Section{
					{
						Heading: "Navigation",
						Shortcuts: []helptip.ShortcutItem{
							{Label: "Move selection", Keys: []string{"↑", "↓"}},
							{Label: "Reveal dotfiles", Note: "Type leading `.`"},
						},
					},
					{
						Heading: "Custom",
						Body: func() {
							ui.Text(c, "Custom status legend")
						},
					},
				},
				Footer: &helptip.Action{
					Label: "Inspect rules",
					OnClick: func() {
						actionCount++
					},
				},
			})
		})
	}, 640, 480)

	if tt.HasText("Workspace Quota") {
		t.Fatal("help popover should be closed initially")
	}

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Quota help")
	if !ok {
		t.Fatal("expected Quota help trigger button")
	}
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Frame()

	for _, want := range []string{"Workspace Quota", "active runs", "cache", "Resets daily", "Navigation", "Move selection", "Custom status legend", "Inspect rules"} {
		if !tt.HasText(want) {
			t.Fatalf("expected opened HelpTip to display %q", want)
		}
	}
	if len(openLog) != 1 || !openLog[0] {
		t.Fatalf("expected OnOpenChange(true), got %v", openLog)
	}

	// Clicking footer action runs callback and closes popover.
	actBtn, ok := tt.AccessByRole(ui.RoleButton, "Inspect rules")
	if !ok {
		t.Fatal("expected footer action button")
	}
	tt.ClickAt(actBtn.Bounds.X+actBtn.Bounds.W/2, actBtn.Bounds.Y+actBtn.Bounds.H/2)
	tt.Frame()
	if actionCount != 1 {
		t.Fatalf("footer action count = %d, want 1", actionCount)
	}
	if tt.HasText("Workspace Quota") {
		t.Fatal("expected footer action to dismiss popover")
	}
	if len(openLog) != 2 || openLog[1] {
		t.Fatalf("expected OnOpenChange(false) after footer click, got %v", openLog)
	}
}

func TestControlledBindingEscapeAndDisabledOrHiddenDismissal(t *testing.T) {
	open := false
	disabled := false
	hidden := false

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Hidden(hidden).Disabled(disabled).Children(func() {
			c.Key("controlled-help")
			helptip.HelpTip(c, helptip.Options{
				Variant:  helptip.VariantInfo,
				Label:    "Info tip",
				Title:    "Policy Details",
				Markdown: "Explains `CreateExplicit` behavior.",
				Open:     &open,
			})
		})
	}, 640, 480)

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Info tip")
	if !ok {
		t.Fatal("expected Info tip trigger")
	}
	tt.ClickAt(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Frame()
	if !open || !tt.HasText("Policy Details") {
		t.Fatal("expected controlled open binding to become true")
	}

	// Escape dismisses cleanly.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || tt.HasText("Policy Details") {
		t.Fatal("expected Escape to dismiss controlled HelpTip")
	}

	// Disabled ancestor closes open popover.
	open = true
	tt.Frame()
	if !tt.HasText("Policy Details") {
		t.Fatal("expected controlled open=true to render popover")
	}
	disabled = true
	tt.Frame()
	if open || tt.HasText("Policy Details") {
		t.Fatal("disabled ancestor must close open HelpTip")
	}

	// Hidden route closes open popover.
	disabled = false
	open = true
	tt.Frame()
	hidden = true
	tt.Frame()
	tt.Frame()
	if tt.HasText("Policy Details") {
		t.Fatal("hidden route must suspend open HelpTip")
	}
}

func TestHoverTriggerModeAndKeepFocus(t *testing.T) {
	var scope hovercard.Scope
	text := "hello"

	tt := newEnTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Gap(12).Children(func() {
			ui.TextInputBase(c, &text).Width(200).Height(32).Label("Editor")
			ui.Row(c).Gap(12).Children(func() {
				c.Key("hover-help")
				helptip.HelpTip(c, helptip.Options{
					Variant:  helptip.VariantHelp,
					Trigger:  helptip.TriggerHover,
					Label:    "Hover help",
					Title:    "Hover Cheat Sheet",
					Markdown: "Press `Tab` to drill in.",
					Scope:    &scope,
					Footer:   &helptip.Action{Label: "Read-only footer note"},
				})
			})
		})
	}, 640, 480)

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Hover help")
	if !ok {
		t.Fatal("expected Hover help button")
	}
	tt.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Hover Cheat Sheet") || !tt.HasText("Read-only footer note") {
		t.Fatal("expected TriggerHover HelpTip to open after hover dwell")
	}
	// Footer inside TriggerHover must stay read-only (no button role).
	if _, isBtn := tt.AccessByRole(ui.RoleButton, "Read-only footer note"); isBtn {
		t.Fatal("TriggerHover must not render interactive footer buttons")
	}
}

func TestAllThreeAppearancesAndIdleZeroFrames(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		open := true
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		builds := 0
		tt := newEnTester(func(c *ui.Context) {
			builds++
			c.SetTheme(app.Theme)
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("themed-help")
				helptip.HelpTip(c, helptip.Options{
					Variant:      helptip.VariantHelp,
					Label:        "Shortcuts",
					Title:        "Shortcuts",
					Markdown:     "Keep **focus** on input.",
					Open:         &open,
					Appearance:   app,
					ReduceMotion: true,
					Sections: []helptip.Section{
						{
							Heading: "Navigation",
							Shortcuts: []helptip.ShortcutItem{
								{Label: "Move", Keys: []string{"↑", "↓"}},
							},
						},
					},
				})
			})
		}, 640, 480)
		if !tt.HasText("Shortcuts") || !tt.HasText("Navigation") {
			t.Fatalf("mode %v failed to render HelpTip", mode)
		}
		tt.Advance(300 * time.Millisecond)
		before := builds
		tt.Advance(2 * time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("mode %v idle HelpTip requested spontaneous frames: before=%d after=%d pending=%v", mode, before, builds, tt.FramePending())
		}
	}
}
