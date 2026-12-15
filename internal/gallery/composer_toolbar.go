package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const composerToolbarID = "composer-toolbar"

type composerToolbarDemo struct {
	Composer composer.State
	Context  *meter.ContextCapacityState
	Files    *dropzone.State

	composerExecutionSettings
	WidthKey                *ui.Signal[string]
	UsageBorderMode         *ui.Signal[string]
	PlanCardTint            *ui.Signal[bool]
	picker                  *composerDraftRequest
	pickerEditor            *ui.TextAreaElement
	compactChanged, receipt *ui.Signal[int]
	cancelCompaction        func()
	closed                  bool
	Compaction              meter.ContextCompaction
	CompactRequest          int
	CompactStartRef         meter.ContextRef
	CompactReqID            string
	CompactDue              time.Time
	compactClock            stageClock
	CompactFrom             string
	CompactTo               string
	CompactReleased         float64
	CompactNext             meter.ContextSnapshot
	LastAction              string
	LastDetail              string
	Seeded                  bool
	contextLocale           string
}

func (d *composerToolbarDemo) close() {
	d.closed = true
	d.picker = nil
	d.pickerEditor = nil
	if d.cancelCompaction != nil {
		d.cancelCompaction()
		d.cancelCompaction = nil
	}
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
	}
	if d.Context != nil {
		d.Context.Close()
	}
}

func composerToolbarCopy(language, key string) string {
	return galleryText(language, "composerToolbar"+key)
}

func (d *composerToolbarDemo) seed(locale string) {
	if d.Seeded {
		return
	}
	d.Seeded, d.contextLocale = true, locale
	d.compactChanged = ui.NewSignal(0)
	d.receipt = ui.NewSignal(0)
	d.composerExecutionSettings.reset()
	d.WidthKey = ui.NewSignal("regular")
	d.UsageBorderMode = ui.NewSignal("monochrome")
	d.PlanCardTint = ui.NewSignal(false)
	d.Files = dropzone.NewState()
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-toolbar",
			Window:   "win-1",
			Snapshot: "snap-18",
			Request:  "req-18",
			Source:   "observed",
		},
		Percent:              "78.0%",
		Used:                 meter.ContextAmount{Known: true, Amount: 156000, Text: "156k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 28000, Text: "28k"},
		Buffer:               &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCategoryName(locale, "system"), Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: composerToolbarCategoryName(locale, "files"), Value: meter.ContextAmount{Known: true, Amount: 28000, Text: "28k"}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: composerToolbarCategoryName(locale, "tools"), Value: meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
			{ID: "summary", Name: composerToolbarCategoryName(locale, "summary"), Value: meter.ContextAmount{Known: true, Amount: 0, Text: "0"}, Color: meter.UsageColor(contextDemoColorSlot("summary")), Readable: false},
			{ID: "history", Name: composerToolbarCategoryName(locale, "history"), Value: meter.ContextAmount{Known: true, Amount: 94000, Text: "94k"}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
		},
	})
}

func composerToolbarCategoryName(locale, id string) string {
	switch id {
	case "system":
		return composerToolbarCopy(locale, "CatSystem")
	case "files":
		return composerToolbarCopy(locale, "CatFiles")
	case "tools":
		return composerToolbarCopy(locale, "CatTools")
	case "summary":
		return windowCopy(locale, "Summary")
	case "history":
		return composerToolbarCopy(locale, "CatHistory")
	}
	return id
}

func (d *composerToolbarDemo) localizeContext(locale string) {
	if d.contextLocale == locale {
		return
	}
	d.contextLocale = locale
	snapshot := d.Context.Snapshot()
	for i := range snapshot.Categories {
		cat := &snapshot.Categories[i]
		cat.Name = composerToolbarCategoryName(locale, cat.ID)
	}
	if d.Compaction.Phase == meter.ContextCompactionDone &&
		snapshot.Compaction.Phase == meter.ContextCompactionDone && snapshot.Compaction.ID == d.Compaction.ID {
		d.Compaction.Detail = windowCopy(locale, "Retained")
		snapshot.Compaction = d.Compaction
	}
	d.Context.Update(snapshot.Ref, snapshot)
	for i := range d.CompactNext.Categories {
		cat := &d.CompactNext.Categories[i]
		cat.Name = composerToolbarCategoryName(locale, cat.ID)
	}
}

func (d *composerToolbarDemo) executionOptions(locale string) composer.ExecutionOptions {
	return d.composerExecutionSettings.options(locale, func(field, label, value string) {
		d.LastAction, d.LastDetail = field, executionChangeFeedback(locale, label, value)
		d.receipt.Notify()
	})
}

func (d *composerToolbarDemo) feedback(locale string) string {
	if d.LastAction != "" {
		return d.LastDetail
	}
	pinned := strings.Join(d.Composer.PinnedActions, ", ")
	if pinned == "" {
		pinned = composerToolbarCopy(locale, "None")
	}
	effort := d.Effort
	for _, m := range composerToolbarExecutionModels(locale, d.Favorites) {
		if m.ID == d.Model && len(m.SupportedEfforts) == 0 {
			effort = composerToolbarCopy(locale, "EffortHidden")
			break
		}
	}
	base := galleryText(locale, "composerToolbarFeedbackIdle", map[string]any{
		"model":  d.Model,
		"effort": effort,
		"pinned": pinned,
	})
	if rem, known := composerDemoModelUsageRemaining(d.Model); known {
		return base + " · " + galleryText(locale, "composerToolbarUsageRemaining", map[string]any{
			"percent": fmt.Sprintf("%.0f", rem),
		})
	}
	return base + " · " + composerToolbarCopy(locale, "UsageUnknown")
}

func (d *composerToolbarDemo) pauseCompaction(now time.Time) {
	if d.cancelCompaction != nil {
		d.cancelCompaction()
		d.cancelCompaction = nil
	}
	if d.Compaction.Phase == meter.ContextCompactionRunning {
		d.compactClock.now(now, false)
	}
}

func (d *composerToolbarDemo) bindCompaction(stage ui.Element, done func()) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.localizeContext(locale) })
	visible := stage.InView(ui.InViewOptions{})
	ui.OnCleanup(func() { d.pauseCompaction(c.Now()) })
	ui.Watch(func() bool {
		d.compactChanged.Get()
		return d.Compaction.Phase == meter.ContextCompactionRunning && d.CompactReqID != "" && !d.CompactDue.IsZero() && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get()
	}, func(active, _ bool) {
		if !active || d.closed {
			d.pauseCompaction(c.Now())
			return
		}
		reqID := d.CompactReqID
		now := d.compactClock.now(c.Now(), true)
		d.cancelCompaction = c.After(max(0, d.CompactDue.Sub(now)), func() {
			d.cancelCompaction = nil
			if d.closed || c.WindowHidden().Peek() || !c.WindowActive().Peek() || !visible.Peek() ||
				d.Compaction.Phase != meter.ContextCompactionRunning || d.CompactReqID != reqID {
				return
			}
			d.finishCompaction(c.Locale())
			if done != nil {
				done()
			}
		})
	})
}

func (d *composerToolbarDemo) finishCompaction(locale string) {
	defer d.compactChanged.Notify()
	defer d.receipt.Notify()
	startRef := d.CompactStartRef
	reqID := d.CompactReqID
	next := d.CompactNext
	released := d.CompactReleased
	d.CompactDue = time.Time{}
	d.compactClock = stageClock{}
	d.CompactStartRef = meter.ContextRef{}
	d.CompactReqID = ""
	d.CompactNext = meter.ContextSnapshot{}
	d.CompactReleased = 0

	if d.Context == nil {
		d.Compaction.Phase = meter.ContextCompactionCancelled
		return
	}
	cur := d.Context.Snapshot()
	if cur.Ref != startRef || cur.Compaction.ID != reqID || cur.Compaction.Phase != meter.ContextCompactionRunning {
		d.Compaction = cur.Compaction
		return
	}

	doneOp := d.Compaction
	doneOp.ID = reqID
	doneOp.Phase = meter.ContextCompactionDone
	doneOp.Released = meter.ContextAmount{
		Known:  true,
		Amount: released,
		Text:   formatContextTokens(released),
	}
	doneOp.Detail = windowCopy(locale, "Retained")

	merged := cur
	merged.Percent = next.Percent
	merged.Used = next.Used
	merged.Remaining = next.Remaining
	merged.Categories = next.Categories
	merged.Compaction = doneOp
	if !d.Context.Update(startRef, merged) {
		d.Compaction = d.Context.Snapshot().Compaction
		return
	}
	d.Compaction = doneOp
	d.LastAction = "context-compact"
	d.LastDetail = galleryText(locale, "composerToolbarFeedbackCompact", map[string]any{
		"from": d.CompactFrom,
		"to":   d.CompactTo,
	})
}

func (d *composerToolbarDemo) startCompaction(locale string) {
	c := ui.Current()
	if d.Context == nil || d.Compaction.Phase == meter.ContextCompactionRunning {
		return
	}
	snap := d.Context.Snapshot()
	from := snap.Percent
	if from == "" {
		from = fmt.Sprintf("%.1f%%", snap.Used.Amount/snap.Window.Amount*100)
	}
	var sys, files, tools, summary, hist float64
	for _, cat := range snap.Categories {
		switch cat.ID {
		case "system":
			sys = cat.Value.Amount
		case "files":
			files = cat.Value.Amount
		case "tools":
			tools = cat.Value.Amount
		case "summary":
			summary = cat.Value.Amount
		case "history":
			hist = cat.Value.Amount
		}
	}
	fold := math.Round(max(0, hist-10000) * 0.85)
	if fold < 4000 && hist > 4000 {
		fold = math.Round(hist * 0.5)
	}
	summaryAdd := math.Round(fold * 0.14)
	released := max(0, fold-summaryAdd)
	nextHist := max(0, hist-fold)
	nextSummary := summary + summaryAdd
	nextUsed := sys + files + tools + nextSummary + nextHist
	nextPct := fmt.Sprintf("%.1f%%", nextUsed/snap.Window.Amount*100)
	rem := max(0, snap.Window.Amount-nextUsed-16000)
	next := snap
	next.Percent = nextPct
	next.Used = meter.ContextAmount{Known: true, Amount: nextUsed, Text: formatContextTokens(nextUsed)}
	next.Remaining = meter.ContextAmount{Known: true, Amount: rem, Text: formatContextTokens(rem)}
	next.Categories = []meter.ContextCategory{
		{ID: "system", Name: composerToolbarCategoryName(locale, "system"), Value: meter.ContextAmount{Known: true, Amount: sys, Text: formatContextTokens(sys)}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
		{ID: "files", Name: composerToolbarCategoryName(locale, "files"), Value: meter.ContextAmount{Known: true, Amount: files, Text: formatContextTokens(files)}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
		{ID: "tools", Name: composerToolbarCategoryName(locale, "tools"), Value: meter.ContextAmount{Known: true, Amount: tools, Text: formatContextTokens(tools)}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
		{ID: "summary", Name: composerToolbarCategoryName(locale, "summary"), Value: meter.ContextAmount{Known: true, Amount: nextSummary, Text: formatContextTokens(nextSummary)}, Color: meter.UsageColor(contextDemoColorSlot("summary")), Readable: nextSummary > 0},
		{ID: "history", Name: composerToolbarCategoryName(locale, "history"), Value: meter.ContextAmount{Known: true, Amount: nextHist, Text: formatContextTokens(nextHist)}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
	}
	d.CompactRequest++
	reqID := fmt.Sprintf("composer-compact-%d", d.CompactRequest)
	op := meter.ContextCompaction{
		ID:                reqID,
		Phase:             meter.ContextCompactionRunning,
		Targets:           []meter.ContextCompactionTarget{{CategoryID: "history", Amount: fold}},
		SummaryCategoryID: "summary",
	}
	cur := snap
	cur.Compaction = op
	if !d.Context.Update(snap.Ref, cur) {
		return
	}
	d.CompactStartRef = snap.Ref
	d.CompactReqID = reqID
	d.Compaction = op
	d.compactClock = stageClock{pausedAt: c.Now()}
	d.CompactDue = c.Now().Add(contextPercentCompactDelay)
	d.CompactFrom = from
	d.CompactTo = nextPct
	d.CompactReleased = released
	d.CompactNext = next
	d.LastAction = "context-compacting"
	d.LastDetail = composerToolbarCopy(locale, "FeedbackCompacting")

	d.compactChanged.Notify()
	d.receipt.Notify()
}

func (s *State) renderComposerToolbar(d *composerToolbarDemo, compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.seed(locale)
	onPlanChange := func(on bool) {
		defer d.receipt.Notify()
		d.LastAction = "plan"
		stateWord := composerCopy(locale, "PlanOff")
		if on {
			stateWord = composerCopy(locale, "PlanOn")
		}
		d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
			"field": composerToolbarCopy(locale, "ActionPlanShort"),
			"value": stateWord,
		})
	}

	usageSample := ui.NewMemo(func() composerDemoUsageSample {
		d.selection.Get()
		rem, known := composerDemoModelUsageRemaining(d.Model)
		return composerDemoUsageSample{remaining: rem, known: known}
	})
	key := "composer-toolbar-live"
	if compactPreview {
		key = "composer-toolbar-preview"
	}
	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	if !compactPreview {
		stage.Style(style.MaxWidth(func() float32 {
			if d.WidthKey.Get() == "narrow" {
				return 360
			}
			return composerAttachmentsWidth
		}))
	}
	d.bindCompaction(stage, nil)
	stage.Children(func() {
		ui.DynamicOn(d.UsageBorderMode.Get, func(usageMode string) {
			opts := composer.Options{
				SendModeVisibility: composer.SendModeHidden,
				Placeholder:        prop.Str(composerToolbarCopy(locale, "Placeholder")),
				MinLines:           2,
				MaxLines:           6,
				UsageBorder: usageBorderOptionsLive(
					usageMode,
					func() float64 { return usageSample.Get().remaining },
					func() bool { return !usageSample.Get().known },
				),
				PlanTint:    func() theme.Tint { return planTintOptionForEnabled(d.PlanCardTint.Get()) },
				Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: d.Files},
				OnEditor:    d.bindPicker,
				DraftBox:    composer.DraftBoxOptions{OnSlotChange: func(int) { d.picker = nil }},
				Completion: composer.CompletionOptions{
					Items: func() []composer.CompletionItem {
						return append(composerWorkspaceItems(locale), composerPlanCommand(locale))
					},
					Categories: func() []composer.CompletionCategory { return composerCompletionCategories(locale) },
					OnCommand: func(item composer.CompletionItem, _ string) {
						if item.ID == "cmd-plan" {
							d.Composer.PlanMode = !d.Composer.PlanMode
							d.Composer.Refresh()
							onPlanChange(d.Composer.PlanMode)
						}
					},
				},
				Toolbar: composer.ToolbarOptions{
					Actions: func() []composer.ToolbarAction { return composerContextActions(locale, s.Dropzones.pick != nil) },
					OnAction: func(id string) {
						if id == "add-files" {
							s.pickComposerFiles(d)
						}
					},
					OnPinnedChange: func(pinned []string) {
						defer d.receipt.Notify()
						joined := strings.Join(pinned, ", ")
						if joined == "" {
							joined = composerToolbarCopy(locale, "None")
						}
						d.LastAction = "pinned"
						d.LastDetail = galleryText(locale, "composerToolbarFeedbackPinned", map[string]any{
							"pinned": joined,
						})
					},
					Execution: d.executionOptions(locale),
					Context: composer.ContextOptions{
						State:        d.Context,
						ReserveLabel: prop.Str(windowCopy(locale, "Reserve")),
						Read: func(r meter.ContextRead) {
							defer d.receipt.Notify()
							target := r.Category
							if target == "" {
								target = composerToolbarCopy(locale, "ContextFull")
							}
							d.LastAction = "context-read"
							d.LastDetail = galleryText(locale, "composerToolbarFeedbackContext", map[string]any{
								"target": target,
							})
						},
						OnCompact: func() { d.startCompaction(locale) },
					},
				},
				OnPlanModeChange: onPlanChange,
				OnSubmit: func(ev composer.SubmitEvent) {
					defer d.receipt.Notify()
					d.picker = nil
					d.Composer.ClearDraft()
					d.Files.Clear()
					d.LastAction = "submitted"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackSubmitted", map[string]any{
						"files": fmt.Sprint(len(ev.Attachments)),
						"text":  ev.Text,
					})
				},
			}
			if compactPreview {
				opts.MinLines = 1
				opts.MaxLines = 2
				opts.DisableExpand = true
			}
			composer.Composer(&d.Composer, opts).Key(key)
		})
	})
}

func composerToolbarUsageSnippet() string {
	return `composer.Composer(state, composer.Options{
	UsageBorder: composer.UsageBorderOptions{
		Enabled:   true,
		Remaining: func() float64 { return shortestWindowRemaining(model.Get()) },
		Style:     composer.UsageBorderMonochrome,
	},
	Completion:  composer.CompletionOptions{Items: workspaceItems, OnCommand: applyCommand},
	Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
	Toolbar: composer.ToolbarOptions{
		Actions: func() []composer.ToolbarAction {
			return []composer.ToolbarAction{
				{ID: "add-files", Label: "Add images or files", Icon: icons.Paperclip()},
				{ID: "add-folder", Label: "Reference a folder", Completion: composer.TriggerMention, CompletionCategory: "folder"},
				{ID: "mentions", Label: "References", Shortcut: "@", Completion: composer.TriggerMention},
				{ID: "commands", Label: "Commands", Shortcut: "/", Completion: composer.TriggerCommand},
				{ID: "skills", Label: "Skills", Shortcut: "$", Completion: composer.TriggerSkill},
				{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Toggle: true, Pinnable: true, IsPlanMode: true},
			}
		},
		OnAction:       handleAction,
		OnPinnedChange: savePinnedIDs,
		Execution: composer.ExecutionOptions{
			Providers:          providers,
			Models:             models,
			ModelID:            model.Get,
			OnModelChange:      setModel,
			OnToggleFavorite:   toggleFav,
			Effort:             effort.Get,
			OnEffortChange:     setEffort,
			Speed:              speed.Get,
			OnSpeedChange:      setSpeed,
			Permissions:        permissions,
			PermissionID:       perm.Get,
			OnPermissionChange: setPerm,
		},
		Context: composer.ContextOptions{State: ctxState, ReserveLabel: prop.Str("Reserve"), Read: openContext, OnCompact: compactContext},
	},
	OnSubmit: handleSubmit,
})`
}

func (s *State) composerToolbarSections() documentDetail {
	d := &s.Composers.ToolbarForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.ToolbarModule
	}
	d.seed(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: composerToolbarCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				s.renderComposerToolbar(d, false)
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.End), style.Gap(16)).Children(func() {
					ui.Column().Key("toolbar-width").Style(style.Gap(6)).Children(func() {
						ui.Text(composerCopy(locale, "WidthLabel")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(d.WidthKey, []segmented.SegmentOption{
							{ID: "regular", Label: composerCopy(locale, "WidthRegular")},
							{ID: "narrow", Label: composerCopy(locale, "WidthNarrow")},
						}, segmented.Options{
							Label: prop.Str(composerCopy(locale, "WidthLabel")),
							Size:  button.Small,
						})
					})

					ui.Column().Key("toolbar-usage-border").Style(style.Gap(6)).Children(func() {
						ui.Text(composerSettingsCopy(locale, "UsageBorderTitle")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(d.UsageBorderMode, []segmented.SegmentOption{
							{ID: "off", Label: composerSettingsCopy(locale, "UsageBorderOff")},
							{ID: "monochrome", Label: composerSettingsCopy(locale, "UsageBorderMonochrome")},
							{ID: "semantic", Label: composerSettingsCopy(locale, "UsageBorderSemantic")},
						}, segmented.Options{
							Label: prop.Str(composerSettingsCopy(locale, "UsageBorderTitle")),
							Size:  button.Small,
						})
					})

					ui.Row().Key("toolbar-plan-tint").Style(style.Height(button.Small.Height()), style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(composerSettingsCopy(locale, "PlanTintTitle")).
							Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))

						toggle.Switch(d.PlanCardTint, toggle.SwitchOptions{
							Label: prop.Str(composerSettingsCopy(locale, "PlanTintTitle")),
						}).Key("toolbar-plan-tint-switch")
					})
				})
			},
			Feedback: func() {
				c := ui.Current()

				ui.Text(func() string { d.receipt.Get(); return d.feedback(c.Locale()) }).
					Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
			},
		}},
		Code: composerToolbarUsageSnippet(),
	}
}

func composerToolbarCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            746,
		ID:               composerToolbarID,
		Name:             composerToolbarCopy("zh-Hans", "Title"),
		ShortName:        composerToolbarCopy("zh-Hans", "Title"),
		Purpose:          composerToolbarCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_toolbar.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerToolbarSections() },
	}
}
