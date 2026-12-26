// Package modelselectorexamples contains canonical, compilable Mila UI model selector and reasoning slider examples.
package modelselectorexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

// SessionModel holds host-owned selection state for the session model selector.
type SessionModel struct {
	ExecState    modelpicker.State
	ProviderID   *ui.Signal[string]
	ModelID      *ui.Signal[string]
	EffortID     *ui.Signal[string]
	SpeedID      *ui.Signal[string]
	PermissionID *ui.Signal[string]
}

// ModelSelector01 demonstrates the session model picker with providers, models, efforts, speeds, and permissions.
//
//mila:example ModelSelector-01
func ModelSelector01(
	model *SessionModel,
	setProvider, setModel, toggleFav, setEffort, setSpeed, setPerm func(string),
) {
	// Retain model.ExecState (modelpicker.State) on the host and call model.ExecState.Dismiss() to close the popover.
	levels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
	}
	speeds := []modelpicker.SpeedMode{
		{ID: "standard", Label: "Standard", Speed: modelpicker.SpeedStandard},
		{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: modelpicker.SpeedFast},
		{ID: "ultrafast", Label: "Ultrafast", Icon: modelpicker.UltrafastIcon(), Speed: modelpicker.SpeedUltrafast},
	}
	providers := []modelpicker.Provider{
		{ID: "local", Label: "Local", Icon: icons.Cpu()},
	}
	models := []modelpicker.Model{{
		ID:               "balanced",
		Label:            "Balanced",
		ProviderID:       "local",
		SupportedEfforts: levels,
		SupportedSpeeds:  speeds,
		RenderLevel:      modelpicker.ReasoningLevelRenderer(),
	}}
	permissions := []modelpicker.Permission{
		{ID: "ask", Label: "Ask"},
		{ID: "auto", Label: "Auto"},
		{ID: "full", Label: "Full Access", Tone: modelpicker.PermissionToneWarning},
	}

	modelpicker.Picker(&model.ExecState, modelpicker.Options{
		Providers:          func() []modelpicker.Provider { return providers }, // vertical icon rail + Favorites + overflow fade
		ProviderID:         model.ProviderID.Get,
		OnProviderChange:   setProvider,
		Models:             func() []modelpicker.Model { return models },
		ModelID:            model.ModelID.Get,
		OnModelChange:      setModel,
		OnToggleFavorite:   toggleFav,
		Effort:             model.EffortID.Get,
		OnEffortChange:     setEffort,
		Speed:              model.SpeedID.Get, // "standard" | "fast" | "ultrafast"
		OnSpeedChange:      setSpeed,
		Permissions:        func() []modelpicker.Permission { return permissions }, // <=3 segmented bar; 4+ auto 2x2 radio grid
		PermissionID:       model.PermissionID.Get,
		OnPermissionChange: setPerm,
	})
}

// ModelSelector02 demonstrates the generic discrete basic reasoning slider.
//
//mila:example ModelSelector-02
func ModelSelector02(effort *ui.Signal[string], setEffort func(string)) {
	// Initialize effort with ui.NewSignal("high") on the owning model.
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
	}

	modelpicker.BasicSlider(effort, levels, modelpicker.BasicSliderOptions{
		Label:    prop.Str("Reasoning effort"),
		OnChange: setEffort,
	})
}

// ModelSelector03 demonstrates the Codex Ultra reasoning slider with speed tier feedback.
//
//mila:example ModelSelector-03
func ModelSelector03(effort *ui.Signal[string], speed *ui.Signal[modelpicker.Speed], setEffort func(string)) {
	// Initialize effort with ui.NewSignal("high") and speed with ui.NewSignal(modelpicker.SpeedStandard) on the owning model.
	levels := []modelpicker.Level{
		{ID: "low", Label: "low", ShortLabel: "low"},
		{ID: "medium", Label: "medium", ShortLabel: "med"},
		{ID: "high", Label: "high", ShortLabel: "high"},
		{ID: "xhigh", Label: "xhigh", ShortLabel: "xhigh"},
		{ID: "max", Label: "max", ShortLabel: "max"},
		{ID: "ultra", Label: "ultra", ShortLabel: "ultra", Ultra: true},
	}

	modelpicker.ReasoningSlider(effort, levels, modelpicker.ReasoningSliderOptions{
		Label:    prop.Str("Codex reasoning effort"),
		Speed:    speed.Get,
		OnChange: setEffort,
	})
}
