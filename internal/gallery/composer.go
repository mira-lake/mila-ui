package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	composerShellID     = "composer-shell"
	composerVoicePeriod = 33 * time.Millisecond
)

type composerDemo struct {
	Composer     composer.State
	StatusKey    string
	ShortcutKey  string
	WidthKey     string
	VoicePhase   recorder.Phase
	VoiceStarted time.Time
	VoiceDoneAt  time.Time
	VoiceElapsed time.Duration
	VoiceSamples [56]float32
	LastAction   string
	LastEvent    composer.SubmitEvent
	Seeded       bool
}

type composerFamily struct {
	Form, Module, Preview                                        composerDemo
	CompletionForm, CompletionModule, CompletionPreview          composerCompletionDemo
	AttachmentsForm, AttachmentsModule, AttachmentsPreview       composerAttachmentsDemo
	ToolbarForm, ToolbarModule, ToolbarPreview                   composerToolbarDemo
	SettingsForm, SettingsModule, SettingsPreview                composerSettingsDemo
	OrchestrationForm, OrchestrationModule, OrchestrationPreview composerOrchestrationDemo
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
		d.Composer.Close()
	}
	for _, d := range []*composerOrchestrationDemo{&f.OrchestrationForm, &f.OrchestrationModule, &f.OrchestrationPreview} {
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
	d.Composer.History = []string{
		composerCopy(locale, "History1"),
		composerCopy(locale, "History2"),
		composerCopy(locale, "History3"),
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

func (d *composerDemo) advanceVoice(c *ui.Context) {
	now := c.Now()
	if d.VoicePhase == recorder.Recording {
		if d.VoiceStarted.IsZero() {
			d.VoiceStarted = now
		}
		d.VoiceElapsed = max(0, now.Sub(d.VoiceStarted))
		tick := int64(d.VoiceElapsed / composerVoicePeriod)
		for i := range d.VoiceSamples {
			at := tick - int64(len(d.VoiceSamples)-1-i)
			d.VoiceSamples[i] = 0
			if at >= 0 {
				d.VoiceSamples[i] = recorderDemoLevel(float64(at) * 0.033)
			}
		}
	}
	if d.VoicePhase == recorder.Processing && !now.Before(d.VoiceDoneAt) {
		d.VoicePhase = recorder.Idle
		transcript := composerCopy(c.Locale(), "VoiceTranscript")
		if strings.TrimSpace(d.Composer.Text) == "" {
			d.Composer.ReplaceDraft(transcript)
		} else {
			d.Composer.ReplaceDraft(strings.TrimRight(d.Composer.Text, " \t") + " " + transcript)
		}
	}
}

func renderComposer(c *ui.Context, d *composerDemo, compactPreview bool) {
	d.seed(c.Locale())
	d.advanceVoice(c)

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
			Status:         d.status(),
			SubmitShortcut: d.shortcut(),
			MinLines:       minLines,
			MaxLines:       maxLines,
			DisableExpand:  compactPreview,
			Voice: composer.VoiceOptions{
				Enabled: true,
				Phase:   d.VoicePhase,
				Elapsed: d.VoiceElapsed,
				Samples: d.VoiceSamples[:],
				OnStart: func() {
					d.VoicePhase = recorder.Recording
					d.VoiceStarted = c.Now()
					d.VoiceElapsed = 0
					d.VoiceSamples = [56]float32{}
				},
				OnConfirm: func() {
					d.VoiceElapsed = max(0, c.Now().Sub(d.VoiceStarted))
					d.VoicePhase = recorder.Processing
					d.VoiceDoneAt = c.Now().Add(450 * time.Millisecond)
				},
				OnCancel: func() {
					d.VoicePhase = recorder.Idle
					d.VoiceElapsed = 0
					d.VoiceSamples = [56]float32{}
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				d.LastAction = "submitted"
				d.LastEvent = ev
				d.Composer.PushHistory(ev.Text)
				d.Composer.Text = ""
			},
			OnStop: func() {
				d.LastAction = "stopped"
				d.StatusKey = "idle"
			},
		}
		if !compactPreview {
			opts.Footer = func(c *ui.Context) {
				t := c.Theme()
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(1).MinWidth(0).Children(func() {
						ui.Icon(c, icons.Server()).Size(theme.IconSmall, theme.IconSmall).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
						ui.Text(c, composerCopy(c.Locale(), "FooterHost")).
							FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Shrink(1)
					})
					ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(1).MinWidth(0).Children(func() {
						ui.Icon(c, icons.GitBranch()).Size(theme.IconSmall, theme.IconSmall).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
						ui.Text(c, composerCopy(c.Locale(), "FooterBranch")).
							FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Shrink(1)
					})
				})
			}
		}
		composer.Composer(c, &d.Composer, opts)
	})

	if !c.WindowHidden() && stage.InView() {
		if d.VoicePhase == recorder.Recording {
			c.After(composerVoicePeriod - d.VoiceElapsed%composerVoicePeriod)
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
    Status:         composer.%s,
    SubmitShortcut: composer.%s,
    Voice: composer.VoiceOptions{
        Enabled: true, Phase: m.VoicePhase, Elapsed: m.VoiceElapsed, Samples: m.Samples,
        OnStart: m.startVoice, OnConfirm: m.finishVoice, OnCancel: m.cancelVoice,
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        m.Composer.PushHistory(ev.Text)
        m.Composer.Text = ""
        m.send(ev)
    },
    OnStop: m.stopActiveTurn,
})`, statusName, shortcutName)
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
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerShellID,
				Label: composerCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					renderComposer(c, d, false)
				},
				Settings: func() {
					settings := []struct {
						key     string
						value   *string
						choices []segmented.SegmentOption
					}{
						{
							"StatusLabel",
							&d.StatusKey,
							[]segmented.SegmentOption{
								{ID: "idle", Label: composerCopy(c.Locale(), "StatusIdle")},
								{ID: "streaming", Label: composerCopy(c.Locale(), "StatusStreaming")},
								{ID: "submitting", Label: composerCopy(c.Locale(), "StatusSubmitting")},
							},
						},
						{
							"ShortcutLabel",
							&d.ShortcutKey,
							[]segmented.SegmentOption{
								{ID: "mod-enter", Label: composerCopy(c.Locale(), "ShortcutModEnter")},
								{ID: "enter", Label: composerCopy(c.Locale(), "ShortcutEnter")},
							},
						},
						{
							"WidthLabel",
							&d.WidthKey,
							[]segmented.SegmentOption{
								{ID: "regular", Label: composerCopy(c.Locale(), "WidthRegular")},
								{ID: "narrow", Label: composerCopy(c.Locale(), "WidthNarrow")},
							},
						},
					}
					for _, setting := range settings {
						c.Key(setting.key)
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, composerCopy(c.Locale(), setting.key)).
								FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, setting.value, setting.choices, segmented.SegmentedOptions{
								Label:    composerCopy(c.Locale(), setting.key),
								Size:     button.Small,
								OnChange: func(string) { c.After(0) },
							})
						})
					}
				},
				Feedback: func() {
					ui.Text(c, d.feedback(c.Locale())).
						Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		}},
		{ID: "contract", Title: composerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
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
		Doc:              "docs/components/composer.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
