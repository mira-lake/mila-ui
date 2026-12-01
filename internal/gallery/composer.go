package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const composerShellID = "composer-shell"

type composerDemo struct {
	Composer        composer.State
	StatusKey       string
	ShortcutKey     string
	WidthKey        string
	DraftBoxEnabled bool
	DraftSlotsKey   string // "2", "3", "4", "6"
	DraftPreview    bool
	composerVoice
	LastAction string
	LastEvent  composer.SubmitEvent
	Seeded     bool
}

type composerVoice struct {
	VoicePhase   recorder.Phase
	VoiceStarted time.Time
	VoiceDoneAt  time.Time
	VoiceElapsed time.Duration
}

type composerFamily struct {
	Form, Module, Preview                                        composerDemo
	CompletionForm, CompletionModule, CompletionPreview          composerCompletionDemo
	AttachmentsForm, AttachmentsModule, AttachmentsPreview       composerAttachmentsDemo
	ToolbarForm, ToolbarModule, ToolbarPreview                   composerToolbarDemo
	SettingsForm, SettingsModule, SettingsPreview                composerSettingsDemo
	OrchestrationForm, OrchestrationModule, OrchestrationPreview composerOrchestrationDemo
	UtilityRailForm, UtilityRailModule, UtilityRailPreview       composerUtilityRailDemo
	ConversationForm, ConversationModule, ConversationPreview    composerConversationDemo
}

func (f *composerFamily) close() {
	for _, d := range []*composerDemo{&f.Form, &f.Module, &f.Preview} {
		d.Composer.Close()
	}
	for _, d := range []*composerCompletionDemo{&f.CompletionForm, &f.CompletionModule, &f.CompletionPreview} {
		d.Composer.Close()
	}
	for _, d := range []*composerAttachmentsDemo{&f.AttachmentsForm, &f.AttachmentsModule, &f.AttachmentsPreview} {
		d.close()
	}
	for _, d := range []*composerToolbarDemo{&f.ToolbarForm, &f.ToolbarModule, &f.ToolbarPreview} {
		d.close()
	}
	for _, d := range []*composerSettingsDemo{&f.SettingsForm, &f.SettingsModule, &f.SettingsPreview} {
		d.close()
	}
	for _, d := range []*composerOrchestrationDemo{&f.OrchestrationForm, &f.OrchestrationModule, &f.OrchestrationPreview} {
		d.close()
	}
	for _, d := range []*composerUtilityRailDemo{&f.UtilityRailForm, &f.UtilityRailModule, &f.UtilityRailPreview} {
		d.close()
	}
	for _, d := range []*composerConversationDemo{&f.ConversationForm, &f.ConversationModule, &f.ConversationPreview} {
		d.close()
	}
}

func composerCopy(language, key string) string {
	return galleryText(language, "composerShell"+key)
}

func (d *composerDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.StatusKey = "idle"
	d.ShortcutKey = "mod-enter"
	d.WidthKey = "regular"
	d.DraftBoxEnabled = true
	d.DraftSlotsKey = "2"
	d.DraftPreview = true
	// Seed slot 2 with an unsent draft while keeping slot 1 active and empty
	// so the top-right draft-box indicator is immediately visible without
	// pre-filling slot 1.
	d.Composer.SelectDraftSlot(1)
	d.Composer.ReplaceDraft(composerCopy(locale, "History2"))
	d.Composer.SelectDraftSlot(0)
}

func (d *composerDemo) draftSlots() int {
	if n, err := strconv.Atoi(d.DraftSlotsKey); err == nil && n >= 2 {
		return n
	}
	return 2
}

func (d *composerDemo) draftBoxOptions() composer.DraftBoxOptions {
	return composer.DraftBoxOptions{
		Disabled:    !d.DraftBoxEnabled,
		Slots:       d.draftSlots(),
		HidePreview: !d.DraftPreview,
		OnSlotChange: func(int) {
			d.LastAction = "slot-switch"
		},
	}
}

func (d *composerDemo) status() composer.Status {
	switch d.StatusKey {
	case "streaming":
		return composer.StatusStreaming
	case "submitting":
		return composer.StatusSubmitting
	default:
		return composer.StatusIdle
	}
}

func (d *composerDemo) shortcut() composer.SubmitShortcut {
	if d.ShortcutKey == "enter" {
		return composer.SubmitEnter
	}
	return composer.SubmitModEnter
}

func (d *composerVoice) advance(c *ui.Context, state *composer.State) {
	now := c.Now()
	if d.VoicePhase == recorder.Recording {
		if d.VoiceStarted.IsZero() {
			d.VoiceStarted = now
		}
		d.VoiceElapsed = max(0, now.Sub(d.VoiceStarted))
	}
	if d.VoicePhase == recorder.Processing && !now.Before(d.VoiceDoneAt) {
		d.VoicePhase = recorder.Idle
		transcript := composerCopy(c.Locale(), "VoiceTranscript")
		if strings.TrimSpace(state.Text) == "" {
			state.ReplaceDraft(transcript)
		} else {
			state.ReplaceDraftWithReferences(state.Text+" "+transcript, state.References())
		}
	}
}

func renderComposer(c *ui.Context, d *composerDemo, compactPreview bool) {
	d.seed(c.Locale())
	d.composerVoice.advance(c, &d.Composer)

	maxWidth := float32(680)
	if !compactPreview && d.WidthKey == "narrow" {
		maxWidth = 360
	}

	minLines, maxLines := 2, 8
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(maxWidth)
	stage.Children(func() {
		c.Key("composer-shell")
		opts := composer.Options{
			SendModeVisibility: composer.SendModeHidden,
			Status:             d.status(),
			SubmitShortcut:     d.shortcut(),
			MinLines:           minLines,
			MaxLines:           maxLines,
			DisableExpand:      compactPreview,
			DraftBox:           d.draftBoxOptions(),
			Voice:              d.composerVoice.options(c),
			OnSubmit: func(ev composer.SubmitEvent) {
				d.LastAction = "submitted"
				d.LastEvent = ev
				d.Composer.ClearDraft()
			},
			OnStop: func() {
				d.LastAction = "stopped"
				d.StatusKey = "idle"
			},
		}
		composer.Composer(c, &d.Composer, opts)
	})

	d.composerVoice.schedule(c, stage)
}

func (d *composerVoice) options(c *ui.Context) composer.VoiceOptions {
	return composer.VoiceOptions{
		Enabled: true,
		Phase:   d.VoicePhase,
		Elapsed: d.VoiceElapsed,
		OnStart: func() {
			d.VoicePhase = recorder.Recording
			d.VoiceStarted = c.Now()
			d.VoiceElapsed = 0
		},
		OnConfirm: func() {
			d.VoiceElapsed = max(0, c.Now().Sub(d.VoiceStarted))
			d.VoicePhase = recorder.Processing
			d.VoiceDoneAt = c.Now().Add(450 * time.Millisecond)
		},
		OnCancel: func() {
			d.VoicePhase = recorder.Idle
			d.VoiceElapsed = 0
		},
	}
}

func (d *composerVoice) schedule(c *ui.Context, stage ui.Element) {
	if !c.WindowHidden() && stage.InView() {
		if d.VoicePhase == recorder.Recording {
			c.After(time.Second - d.VoiceElapsed%time.Second)
		} else if d.VoicePhase == recorder.Processing {
			c.After(max(0, d.VoiceDoneAt.Sub(c.Now())))
		}
	}
}

func (d *composerDemo) feedback(locale string) string {
	switch d.LastAction {
	case "stopped":
		return composerCopy(locale, "FeedbackStopped")
	case "submitted":
		modeKey := "ModeQueue"
		switch d.LastEvent.Mode {
		case composer.SendModeSteer:
			modeKey = "ModeSteer"
		case composer.SendModeInterrupt:
			modeKey = "ModeInterrupt"
		}
		planKey := "PlanOff"
		if d.LastEvent.PlanMode {
			planKey = "PlanOn"
		}
		return galleryText(locale, "composerShellFeedbackSubmitted", map[string]any{
			"mode": composerCopy(locale, modeKey),
			"plan": composerCopy(locale, planKey),
			"text": d.LastEvent.Text,
		})
	case "slot-switch":
		return galleryText(locale, "composerShellFeedbackSlot", map[string]any{
			"current": d.Composer.DraftSlotIndex() + 1,
			"total":   d.draftSlots(),
		})
	default:
		return composerCopy(locale, "FeedbackIdle")
	}
}

func (d *composerDemo) source() string {
	statusName := "StatusIdle"
	switch d.status() {
	case composer.StatusStreaming:
		statusName = "StatusStreaming"
	case composer.StatusSubmitting:
		statusName = "StatusSubmitting"
	}
	shortcutName := "SubmitModEnter"
	if d.shortcut() == composer.SubmitEnter {
		shortcutName = "SubmitEnter"
	}
	return fmt.Sprintf(`// Imports: MyGo ui; Mila ui/composer.
// Retain composer.State on the host window model per conversation.
c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    SendModeVisibility: composer.SendModeHidden,
    Status:         composer.%s,
    SubmitShortcut: composer.%s,
    DraftBox: composer.DraftBoxOptions{
        Disabled:    %t,
        Slots:       %d,
        HidePreview: %t,
    },
    Voice: composer.VoiceOptions{
        Enabled: true, Phase: m.VoicePhase, Elapsed: m.VoiceElapsed,
        OnStart: m.startVoice, OnConfirm: m.finishVoice, OnCancel: m.cancelVoice,
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        m.Composer.ClearDraft()
        m.send(ev)
    },
    OnStop: m.stopActiveTurn,
})`, statusName, shortcutName, !d.DraftBoxEnabled, d.draftSlots(), !d.DraftPreview)
}

func (s *State) composerSections() []documentSection {
	d := &s.Composers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.Module
	}
	d.seed(s.locale)
	return []documentSection{
		{ID: "usage", Title: composerCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, composerCopy(c.Locale(), "Description")).
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerShellID,
				Label: composerCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposer(c, d, false)
				},
				Settings: func() {
					locale := c.Locale()
					settings := []struct {
						key     string
						value   *string
						choices []segmented.SegmentOption
					}{
						{
							"StatusLabel",
							&d.StatusKey,
							[]segmented.SegmentOption{
								{ID: "idle", Label: composerCopy(locale, "StatusIdle")},
								{ID: "streaming", Label: composerCopy(locale, "StatusStreaming")},
								{ID: "submitting", Label: composerCopy(locale, "StatusSubmitting")},
							},
						},
						{
							"ShortcutLabel",
							&d.ShortcutKey,
							[]segmented.SegmentOption{
								{ID: "mod-enter", Label: composerCopy(locale, "ShortcutModEnter")},
								{ID: "enter", Label: composerCopy(locale, "ShortcutEnter")},
							},
						},
						{
							"DraftSlotsLabel",
							&d.DraftSlotsKey,
							[]segmented.SegmentOption{
								{ID: "2", Label: "2"},
								{ID: "3", Label: "3"},
								{ID: "4", Label: "4"},
								{ID: "6", Label: "6"},
							},
						},
						{
							"WidthLabel",
							&d.WidthKey,
							[]segmented.SegmentOption{
								{ID: "regular", Label: composerCopy(locale, "WidthRegular")},
								{ID: "narrow", Label: composerCopy(locale, "WidthNarrow")},
							},
						},
					}
					for _, setting := range settings {
						c.Key(setting.key)
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, composerCopy(locale, setting.key)).
								FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, setting.value, setting.choices, segmented.Options{
								Label:    composerCopy(locale, setting.key),
								Size:     button.Small,
								Disabled: setting.key == "DraftSlotsLabel" && !d.DraftBoxEnabled,
								OnChange: func(string) { c.After(0) },
							})
						})
					}

					c.Key("draft-box-toggles")
					ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(14).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
							toggle.Switch(c, &d.DraftBoxEnabled, toggle.SwitchOptions{
								Label: composerCopy(locale, "DraftBoxToggle"),
							})
							ui.Text(c, composerCopy(locale, "DraftBoxToggle")).
								FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						})
						ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
							toggle.Switch(c, &d.DraftPreview, toggle.SwitchOptions{
								Label:    composerCopy(locale, "DraftPreviewToggle"),
								Disabled: !d.DraftBoxEnabled,
							})
							ui.Text(c, composerCopy(locale, "DraftPreviewToggle")).
								FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						})
					})
				},
				Feedback: func() {
					ui.Text(c, d.feedback(c.Locale())).
						Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				},
			})
		}},
		{ID: "contract", Title: composerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func composerCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            743,
		ID:               composerShellID,
		Name:             composerCopy("zh-Hans", "Title"),
		ShortName:        composerCopy("zh-Hans", "Title"),
		Purpose:          composerCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		sourceFile:       "composer.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
