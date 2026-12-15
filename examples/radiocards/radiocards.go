// Package radiocardsexamples contains canonical, compilable Mila UI radio card usage examples.
package radiocardsexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
)

// Model holds host-owned state for radio card examples.
type Model struct {
	Selected *ui.Signal[string]
}

// RadioCards01 demonstrates a basic single-select radio card group.
//
//mila:example RadioCards-01
func RadioCards01(model *Model) {
	// Initialize model.Selected with ui.NewSignal("balanced") on the owning model.
	options := []radiocard.Option{
		{ID: "compact", Label: "Compact"},
		{ID: "balanced", Label: "Balanced"},
		{ID: "focus", Label: "Focus"},
	}
	radiocard.RadioCards(model.Selected, options, radiocard.Options{
		Label: prop.Str("Choose a plan"),
	})
}

// RadioCards02 demonstrates radio cards with leading icons and descriptions.
//
//mila:example RadioCards-02
func RadioCards02(model *Model) {
	// Initialize model.Selected with ui.NewSignal("balanced") on the owning model.
	options := []radiocard.Option{
		{
			ID:          "compact",
			Label:       "Compact",
			Description: "Fit more information into the same space for quick scanning.",
			Icon:        icons.List(),
		},
		{
			ID:          "balanced",
			Label:       "Balanced",
			Description: "Keep the sidebar visible with comfortable reading space.",
			Icon:        icons.PanelsTopLeft(),
		},
		{
			ID:          "focus",
			Label:       "Focus",
			Description: "Hide secondary areas to give the main text more room.",
			Icon:        icons.PanelTop(),
		},
	}
	radiocard.RadioCards(model.Selected, options, radiocard.Options{
		Label: prop.Str("Choose a plan"),
	})
}

// RadioCards03 demonstrates radio cards with plan metadata labels.
//
//mila:example RadioCards-03
func RadioCards03(model *Model) {
	// Initialize model.Selected with ui.NewSignal("balanced") on the owning model.
	options := []radiocard.Option{
		{
			ID:          "compact",
			Label:       "Local plan",
			Description: "Work on this device for personal projects.",
			Meta:        "Free",
		},
		{
			ID:          "balanced",
			Label:       "Shared plan",
			Description: "Give your team a shared workspace.",
			Meta:        "Recommended",
		},
		{
			ID:          "focus",
			Label:       "Dedicated plan",
			Description: "Use dedicated resources with more flexible configuration.",
			Meta:        "Dedicated resources",
		},
	}
	radiocard.RadioCards(model.Selected, options, radiocard.Options{
		Label: prop.Str("Choose a plan"),
	})
}

// RadioCards04 demonstrates radio cards stacked in a full-width list layout.
//
//mila:example RadioCards-04
func RadioCards04(model *Model) {
	// Initialize model.Selected with ui.NewSignal("balanced") on the owning model.
	options := []radiocard.Option{
		{
			ID:          "compact",
			Label:       "Local plan",
			Description: "Work on this device for personal projects.",
			Meta:        "Free",
		},
		{
			ID:          "balanced",
			Label:       "Shared plan",
			Description: "Give your team a shared workspace.",
			Meta:        "Recommended",
		},
		{
			ID:          "focus",
			Label:       "Dedicated plan",
			Description: "Use dedicated resources with more flexible configuration.",
			Meta:        "Dedicated resources",
		},
	}
	radiocard.RadioCards(model.Selected, options, radiocard.Options{
		Label:  prop.Str("Choose a plan"),
		Layout: radiocard.List,
	})
}

// RadioCards05 demonstrates radio cards with custom noninteractive layout previews.
//
//mila:example RadioCards-05
func RadioCards05(model *Model) {
	// Initialize model.Selected with ui.NewSignal("balanced") on the owning model.
	options := []radiocard.Option{
		{
			ID:          "compact",
			Label:       "Compact",
			Description: "Fit more information into the same space for quick scanning.",
		},
		{
			ID:          "balanced",
			Label:       "Balanced",
			Description: "Keep the sidebar visible with comfortable reading space.",
		},
		{
			ID:          "focus",
			Label:       "Focus",
			Description: "Hide secondary areas to give the main text more room.",
		},
	}
	radiocard.RadioCards(model.Selected, options, radiocard.Options{
		Label: prop.Str("Choose a plan"),
		Preview: func(id string) {
			// Noninteractive host content; keep actions outside each radio card.
			rows := 3
			if id == "compact" {
				rows = 5
			} else if id == "focus" {
				rows = 2
			}
			ui.Row().Style(
				style.Width(style.Fill),
				style.Height(88),
				style.Radius(6),
				style.Overflow(style.Clip),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Background(style.Palette.Surface),
			).Children(func() {
				if id != "focus" {
					ui.Box().Style(
						style.Width(style.Percent(24)),
						style.Height(style.Percent(100)),
						style.Background(style.Palette.TextMuted.Alpha(.1)),
					)
				}
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(10), style.Gap(6)).Children(func() {
					for i := range rows {
						color := style.Palette.TextMuted.Alpha(.2)
						if i == 0 {
							color = style.Palette.Accent.Alpha(.5)
						}
						ui.Box().Style(style.Width(style.Fill), style.Height(8), style.Radius(2), style.Background(color))
					}
				})
			})
		},
	})
}

// RadioCards06 demonstrates radio cards with an unavailable option reason.
//
//mila:example RadioCards-06
func RadioCards06(model *Model) {
	// Initialize model.Selected with ui.NewSignal("balanced") on the owning model.
	options := []radiocard.Option{
		{
			ID:          "compact",
			Label:       "Local plan",
			Description: "Work on this device for personal projects.",
			Meta:        "Free",
		},
		{
			ID:          "balanced",
			Label:       "Shared plan",
			Description: "Give your team a shared workspace.",
			Meta:        "Recommended",
		},
		{
			ID:             "focus",
			Label:          "Dedicated plan",
			Description:    "Use dedicated resources with more flexible configuration.",
			Meta:           "Dedicated resources",
			DisabledReason: "This plan is currently unavailable in your region. Choose another plan.",
		},
	}
	radiocard.RadioCards(model.Selected, options, radiocard.Options{
		Label: prop.Str("Choose a plan"),
	})
}
