package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const composerShellID = "composer-shell"

type composerDemo struct {
	Composer        composer.State
	StatusKey       *ui.Signal[string]
	ShortcutKey     *ui.Signal[string]
	WidthKey        *ui.Signal[string]
	DraftBoxEnabled *ui.Signal[bool]
	DraftSlotsKey   *ui.Signal[string] // "2", "3", "4", "6"
	DraftPreview    *ui.Signal[bool]
	composerVoice
	receipt    *ui.Signal[int]
	LastAction string
	LastEvent  composer.SubmitEvent
	Seeded     bool
}

type composerVoice struct {
	target       *composerDraftRequest
	editor       *ui.TextAreaElement
	changed      *ui.Signal[int]
	stop         func()
	pausedAt     time.Time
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
		d.composerVoice.close()
		d.Composer.Close()
	}
	for _, d := range []*composerCompletionDemo{&f.CompletionForm, &f.CompletionModule, &f.CompletionPreview} {
		d.composerInputPreferences.close()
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

func composerCaptionSize() style.Attr {
	return paintutil.CaptionSize(theme.TokensOf())
}

// Pointer release follows capture, which may have moved to this action
// on a secondary press. Keyboard and accessibility activate without a release.
func composerAction(el ui.Element, run func()) ui.Element {
	c := ui.Current()
	// A disabled ancestor flattens this non-interactive child immediately,
	// including a change between press and release before the next paint.
	var probe ui.Element
	el.Children(func() {
		probe = ui.Box().Style(style.Position(style.Absolute), style.Size(0),
			style.Disabled(style.Pose(style.Transform{SkewX: 45, SkewY: 45}))).
			IgnoreInput(true).PassThrough(true).AccessHidden(true)
	})
	var primary, focused, reject bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary, reject = ev.Button == 0, false
			focused = primary && ui.Untrack(el.Focused)
		case ui.PointerCancel:
			primary, reject = false, false
		case ui.PointerRelease:
			reject = ev.Button == 0 && (!primary || focused && !ui.Untrack(el.Focused))
			primary = false
			if reject {
				// A release outside the control has no following click.
				c.Post(func() { reject = false })
			}
		}
	})
	return el.OnClick(func() {
		if reject {
			reject = false
			return
		}
		if _, _, ok := probe.WindowToLocal(0, 0); ok && probe.Valid() && !c.WindowHidden().Peek() && c.WindowActive().Peek() {
			run()
		}
	})
}

func composerCopy(language, key string) string {
	return galleryText(language, "composerShell"+key)
}

func (d *composerDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.receipt = ui.NewSignal(0)
	d.StatusKey = ui.NewSignal("idle")
	d.ShortcutKey = ui.NewSignal("mod-enter")
	d.WidthKey = ui.NewSignal("regular")
	d.DraftBoxEnabled = ui.NewSignal(true)
	d.DraftSlotsKey = ui.NewSignal("2")
	d.DraftPreview = ui.NewSignal(true)
	// Seed slot 2 with an unsent draft while keeping slot 1 active and empty
	// so the top-right draft-box indicator is immediately visible without
	// pre-filling slot 1.
	d.Composer.SelectDraftSlot(1)
	d.Composer.ReplaceDraft(composerCopy(locale, "History2"))
	d.Composer.SelectDraftSlot(0)
}

func (d *composerDemo) draftSlots() int {
	if n, err := strconv.Atoi(d.DraftSlotsKey.Get()); err == nil && n >= 2 {
		return n
	}
	return 2
}

func (d *composerDemo) draftBoxOptions() composer.DraftBoxOptions {
	slots := d.draftSlots()
	if !d.DraftBoxEnabled.Get() {
		slots = 1
	}
	return composer.DraftBoxOptions{
		Slots:       slots,
		HidePreview: !d.DraftPreview.Get(),
		OnSlotChange: func(int) {
			d.cancelRecording()
			d.LastAction = "slot-switch"
			d.receipt.Notify()
		},
	}
}

func (d *composerDemo) status() composer.Status {
	switch d.StatusKey.Get() {
	case "streaming":
		return composer.StatusStreaming
	case "submitting":
		return composer.StatusSubmitting
	default:
		return composer.StatusIdle
	}
}

func (d *composerDemo) shortcut() composer.SubmitShortcut {
	if d.ShortcutKey.Get() == "enter" {
		return composer.SubmitEnter
	}
	return composer.SubmitModEnter
}

func (d *composerVoice) advance(state *composer.State) {
	if d.VoicePhase != recorder.Idle && !d.target.current(state) {
		d.cancelRecording()
		return
	}
	c := ui.Current()
	now := c.Now()
	if d.VoicePhase == recorder.Recording {
		if d.VoiceStarted.IsZero() {
			d.VoiceStarted = now
		}
		d.VoiceElapsed = max(0, now.Sub(d.VoiceStarted))
	}
	if d.VoicePhase == recorder.Processing && !now.Before(d.VoiceDoneAt) {
		d.VoicePhase = recorder.Idle
		d.target = nil
		transcript := composerCopy(c.Locale(), "VoiceTranscript")
		if strings.TrimSpace(state.Text) == "" {
			state.ReplaceDraft(transcript)
		} else {
			state.ReplaceDraftWithReferences(state.Text+" "+transcript, state.References())
		}
	}
}

func renderComposer(d *composerDemo, compactPreview bool) {
	c := ui.Current()
	d.seed(c.Locale())
	maxWidth := func() float32 {
		if !compactPreview && d.WidthKey.Get() == "narrow" {
			return 360
		}
		return 680
	}
	minLines, maxLines := 2, 8
	if compactPreview {
		minLines, maxLines = 2, 4
	}

	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(maxWidth))
	d.composerVoice.schedule(stage, &d.Composer)
	stage.Children(func() {
		type composerCfg struct {
			shortcut    composer.SubmitShortcut
			slots       int
			hidePreview bool
		}
		ui.DynamicOn(func() composerCfg {
			slots := d.draftSlots()
			if !d.DraftBoxEnabled.Get() {
				slots = 1
			}
			return composerCfg{
				shortcut:    d.shortcut(),
				slots:       slots,
				hidePreview: !d.DraftPreview.Get(),
			}
		}, func(cfg composerCfg) {
			composer.Composer(&d.Composer, composer.Options{
				SendModeVisibility: composer.SendModeHidden,
				Status:             d.status,
				SubmitShortcut:     cfg.shortcut,
				MinLines:           minLines,
				MaxLines:           maxLines,
				DisableExpand:      compactPreview,
				DraftBox: composer.DraftBoxOptions{
					Slots:       cfg.slots,
					HidePreview: cfg.hidePreview,
					OnSlotChange: func(int) {
						d.cancelRecording()
						d.LastAction = "slot-switch"
						d.receipt.Notify()
					},
				},
				Voice:    d.composerVoice.options(&d.Composer),
				OnEditor: d.composerVoice.editorMounted,
				OnSubmit: func(ev composer.SubmitEvent) {
					defer d.receipt.Notify()
					d.cancelRecording()
					d.LastAction = "submitted"
					d.LastEvent = ev
					d.Composer.ClearDraft()
				},
				OnStop: func() {
					defer d.receipt.Notify()
					d.LastAction = "stopped"
					d.StatusKey.Set("idle")
				},
			}).Key("composer-shell")
		})
	})
}

func (d *composerVoice) editorMounted(el *ui.TextAreaElement) {
	// A checkout or programmatic slot switch also replaces the native editor.
	// A suspended stage resumes its recording on the first mount.
	if target := d.target; target != nil && d.editor != nil && d.editor != el {
		ui.Current().Post(func() {
			if d.target == target && d.editor == el && el.Valid() {
				d.cancelRecording()
			}
		})
	}
	d.editor = el
}

func (d *composerVoice) cancelRecording() {
	if d.VoicePhase == recorder.Idle {
		return
	}
	d.target = nil
	d.VoicePhase = recorder.Idle
	d.VoiceElapsed = 0
	d.pausedAt = time.Time{}
	d.changed.Notify()
}

func (d *composerVoice) options(state *composer.State) composer.VoiceOptions {
	return composer.VoiceOptions{
		Enabled: true,
		Phase:   func() recorder.Phase { d.changed.Get(); return d.VoicePhase },
		Elapsed: func() time.Duration { d.changed.Get(); return d.VoiceElapsed },
		OnStart: func() {
			if d.VoicePhase != recorder.Idle {
				return
			}
			defer d.changed.Notify()
			d.target = newComposerDraftRequest(state)
			d.VoicePhase = recorder.Recording
			d.VoiceStarted = ui.Current().Now()
			d.VoiceElapsed = 0
		},
		OnConfirm: func() {
			target := d.target
			if target == nil || d.VoicePhase != recorder.Recording {
				return
			}
			if !target.current(state) {
				d.cancelRecording()
				return
			}
			defer d.changed.Notify()
			now := ui.Current().Now()
			d.VoiceElapsed = max(0, now.Sub(d.VoiceStarted))
			d.VoicePhase = recorder.Processing
			d.VoiceDoneAt = now.Add(450 * time.Millisecond)
		},
		OnCancel: func() {
			if d.target != nil {
				d.cancelRecording()
			}
		},
	}
}

func (d *composerVoice) close() {
	d.editor = nil
	if d.stop != nil {
		d.stop()
		d.stop = nil
	}
}

func (d *composerVoice) schedule(stage ui.Element, state *composer.State) {
	d.close()
	c := ui.Current()
	if d.changed == nil {
		d.changed = ui.NewSignal(0)
	}
	visible := stage.InView(ui.InViewOptions{})
	var cancel func()
	mounted := true
	pause := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if d.pausedAt.IsZero() && d.VoicePhase != recorder.Idle {
			d.pausedAt = c.Now()
		}
	}
	d.stop = func() { mounted = false; pause() }
	ui.OnCleanup(func() {
		if mounted {
			d.close()
		}
	})
	ui.Watch(func() bool { return visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get() }, func(active, _ bool) {
		if !mounted {
			return
		}
		if !active {
			pause()
			return
		}
		ui.OnCleanup(pause)
		if !d.pausedAt.IsZero() {
			delay := c.Now().Sub(d.pausedAt)
			if !d.VoiceStarted.IsZero() {
				d.VoiceStarted = d.VoiceStarted.Add(delay)
			}
			if !d.VoiceDoneAt.IsZero() {
				d.VoiceDoneAt = d.VoiceDoneAt.Add(delay)
			}
			d.pausedAt = time.Time{}
		}
		ui.WatchFunc(d.changed.Get, func(_, _ int) {
			if cancel != nil {
				cancel()
				cancel = nil
			}
			if !mounted {
				return
			}
			d.advance(state)
			var delay time.Duration
			switch d.VoicePhase {
			case recorder.Recording:
				delay = time.Second - d.VoiceElapsed%time.Second
			case recorder.Processing:
				delay = max(0, d.VoiceDoneAt.Sub(c.Now()))
			default:
				return
			}
			target := d.target
			cancel = c.After(delay, func() {
				cancel = nil
				if mounted && d.target == target {
					d.advance(state)
					d.changed.Notify()
				}
			})
		}, nil)
	})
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
	if !d.Seeded {
		d.seed("en")
	}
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
	slots := d.draftSlots()
	if !d.DraftBoxEnabled.Get() {
		slots = 1
	}
	return fmt.Sprintf(`// Imports: MyGo ui; Mila ui/composer.
// Retain composer.State on the host window model per conversation.
composer.Composer(&m.Composer, composer.Options{
    SendModeVisibility: composer.SendModeHidden,
    Status:             func() composer.Status { return composer.%s },
    SubmitShortcut:     composer.%s,
    DraftBox: composer.DraftBoxOptions{
        Slots:       %d,
        HidePreview: %t,
    },
    Voice: composer.VoiceOptions{
        Enabled: true, Phase: m.VoicePhase.Get, Elapsed: m.VoiceElapsed.Get,
        OnStart: m.startVoice, OnConfirm: m.finishVoice, OnCancel: m.cancelVoice,
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        m.Composer.ClearDraft()
        m.send(ev)
    },
    OnStop: m.stopActiveTurn,
}).Key("chat-composer")`, statusName, shortcutName, slots, !d.DraftPreview.Get())
}

func (s *State) composerSections() documentDetail {
	d := &s.Composers.Form
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.Module
	}
	d.seed(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: composerCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				renderComposer(d, false)
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				settings := []struct {
					key     string
					value   *ui.Signal[string]
					choices []segmented.SegmentOption
				}{
					{
						"StatusLabel",
						d.StatusKey,
						[]segmented.SegmentOption{
							{ID: "idle", Label: composerCopy(locale, "StatusIdle")},
							{ID: "streaming", Label: composerCopy(locale, "StatusStreaming")},
							{ID: "submitting", Label: composerCopy(locale, "StatusSubmitting")},
						},
					},
					{
						"ShortcutLabel",
						d.ShortcutKey,
						[]segmented.SegmentOption{
							{ID: "mod-enter", Label: composerCopy(locale, "ShortcutModEnter")},
							{ID: "enter", Label: composerCopy(locale, "ShortcutEnter")},
						},
					},
					{
						"DraftSlotsLabel",
						d.DraftSlotsKey,
						[]segmented.SegmentOption{
							{ID: "2", Label: "2"},
							{ID: "3", Label: "3"},
							{ID: "4", Label: "4"},
							{ID: "6", Label: "6"},
						},
					},
					{
						"WidthLabel",
						d.WidthKey,
						[]segmented.SegmentOption{
							{ID: "regular", Label: composerCopy(locale, "WidthRegular")},
							{ID: "narrow", Label: composerCopy(locale, "WidthNarrow")},
						},
					},
				}

				for _, setting := range settings {
					ui.Column().Key(setting.key).Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
						ui.Text(composerCopy(locale, setting.key)).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(setting.value, setting.choices, segmented.Options{
							Label: prop.Str(composerCopy(locale, setting.key)),
							Size:  button.Small,
						}).Disabled(func() bool { return setting.key == "DraftSlotsLabel" && !d.DraftBoxEnabled.Get() })
					})
				}

				ui.Row().Key("draft-box-toggles").Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(14)).Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						toggle.Switch(d.DraftBoxEnabled, toggle.SwitchOptions{
							Label: prop.Str(composerCopy(locale, "DraftBoxToggle")),
						})

						ui.Text(composerCopy(locale, "DraftBoxToggle")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
					})
					ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
						toggle.Switch(d.DraftPreview, toggle.SwitchOptions{
							Label: prop.Str(composerCopy(locale, "DraftPreviewToggle")),
						}).Disabled(inverted(d.DraftBoxEnabled))

						ui.Text(composerCopy(locale, "DraftPreviewToggle")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
					})
				})
			},
			Feedback: func() {
				c := ui.Current()

				ui.Text(func() string { d.receipt.Get(); return d.feedback(c.Locale()) }).
					Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
			},
		}},
		BuildCode: d.source,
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
		Guide:            "composer",
		sourceFile:       "composer.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.composerSections(), d.ContentWidth)
		},
	}
}
