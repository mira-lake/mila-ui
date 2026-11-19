package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const composerToolbarID = "composer-toolbar"

type composerToolbarDemo struct {
	Composer          composer.State
	StandalonePanel   composer.ExecutionState
	StandaloneTrigger composer.ExecutionState
	Context           *meter.ContextCapacityState

	Permission        string
	Model             string
	Effort            string
	Fast              bool
	ShowPermInTrigger bool
	PanelWidthKey     string
	Branch            string
	WidthKey          string
	WebSearch         bool
	BrowserTools      bool
	MCPServers        bool
	QuotaRefreshes    int
	LastAction        string
	LastDetail        string
	Seeded            bool
}

func (d *composerToolbarDemo) close() {
	d.Composer.Close()
	d.StandalonePanel.Close()
	d.StandaloneTrigger.Close()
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
	d.Seeded = true
	d.Permission = "ask"
	d.Model = "gpt-5.4"
	d.Effort = "high"
	d.Fast = false
	d.PanelWidthKey = "wide"
	d.Branch = "feat/ai-composer"
	d.WidthKey = "regular"
	d.WebSearch = true
	d.Composer.PinnedActions = []string{"web"}
	d.Context = meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable: true,
		Ref: meter.ContextRef{
			Program:  "editor",
			Session:  "sess-composer-04",
			Window:   "win-1",
			Snapshot: "snap-18",
			Request:  "req-18",
			Source:   "observed",
		},
		Scope:                "editor · sess-composer-04",
		Basis:                composerToolbarCopy(locale, "ContextBasis"),
		At:                   "19:42 CST",
		Percent:              "64%",
		Used:                 meter.ContextAmount{Known: true, Amount: 128000, Text: "128k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 72000, Text: "72k"},
		SourceLabel:          composerToolbarCopy(locale, "ContextSource"),
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: composerToolbarCopy(locale, "CatSystem"), Percent: "9%", Value: meter.ContextAmount{Known: true, Amount: 18000, Text: "18k"}, Readable: true},
			{ID: "files", Name: composerToolbarCopy(locale, "CatFiles"), Percent: "31%", Value: meter.ContextAmount{Known: true, Amount: 62000, Text: "62k"}, Readable: true},
			{ID: "history", Name: composerToolbarCopy(locale, "CatHistory"), Percent: "24%", Value: meter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}, Readable: true},
		},
	})
}

func composerToolbarExecutionModels(locale string) []composer.ExecutionModel {
	low := composerToolbarCopy(locale, "EffortLow")
	med := composerToolbarCopy(locale, "EffortMedium")
	high := composerToolbarCopy(locale, "EffortHigh")
	xhigh := composerToolbarCopy(locale, "EffortXHigh")
	maxLbl := composerToolbarCopy(locale, "EffortMax")
	ultraWarn := composerToolbarCopy(locale, "EffortUltraWarn")

	gptLevels := []slider.ReasoningLevel{
		{ID: "low", Label: low},
		{ID: "medium", Label: med},
		{ID: "high", Label: high},
		{ID: "xhigh", Label: xhigh, ShortLabel: maxLbl, Ultra: true, Warning: ultraWarn},
	}
	claudeLevels := []slider.ReasoningLevel{
		{ID: "low", Label: low},
		{ID: "medium", Label: med},
		{ID: "high", Label: high},
		{ID: "max", Label: maxLbl, Ultra: true, Warning: ultraWarn},
	}
	stdLevels := []slider.ReasoningLevel{
		{ID: "low", Label: low},
		{ID: "medium", Label: med},
		{ID: "high", Label: high},
	}

	return []composer.ExecutionModel{
		{
			ID:               "gpt-5.4",
			Label:            "GPT-5.4",
			ShortLabel:       "GPT-5.4",
			Provider:         "OpenAI",
			Meta:             "1M ctx",
			Icon:             brands.OpenAI(),
			SupportedEfforts: gptLevels,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:               "claude-opus-4-6",
			Label:            "Claude Opus 4.6",
			ShortLabel:       "Opus 4.6",
			Provider:         "Anthropic",
			Meta:             "200k ctx",
			Icon:             brands.Claude(),
			SupportedEfforts: claudeLevels,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:               "gemini-3.1-pro",
			Label:            "Gemini 3.1 Pro",
			ShortLabel:       "Gemini Pro",
			Provider:         "Google",
			Meta:             "1M ctx",
			Icon:             brands.Gemini(),
			SupportedEfforts: stdLevels,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:               "kimi-k2.5",
			Label:            "Kimi K2.5",
			ShortLabel:       "Kimi K2.5",
			Provider:         "Moonshot",
			Meta:             "256k ctx",
			Icon:             brands.Kimi(),
			SupportedEfforts: stdLevels,
			DefaultEffort:    "medium",
			SupportsFast:     false,
		},
		{
			ID:           "qwen3-coder-flash",
			Label:        "Qwen3 Coder Flash",
			ShortLabel:   "Qwen3 Flash",
			Provider:     "Qwen",
			Meta:         "128k ctx",
			Icon:         brands.Qwen(),
			SupportsFast: false,
		},
	}
}

func composerToolbarExecutionPermissions(locale string) []composer.ExecutionPermission {
	return []composer.ExecutionPermission{
		{
			ID:          "read-only",
			Label:       composerToolbarCopy(locale, "PermReadOnly"),
			ShortLabel:  composerToolbarCopy(locale, "PermReadOnlyShort"),
			Description: composerToolbarCopy(locale, "PermReadOnlyDesc"),
			Icon:        icons.Eye(),
			Tone:        composer.PermissionToneMuted,
		},
		{
			ID:          "ask",
			Label:       composerToolbarCopy(locale, "PermAsk"),
			ShortLabel:  composerToolbarCopy(locale, "PermAskShort"),
			Description: composerToolbarCopy(locale, "PermAskDesc"),
			Icon:        icons.Shield(),
			Tone:        composer.PermissionToneDefault,
		},
		{
			ID:          "full",
			Label:       composerToolbarCopy(locale, "PermFull"),
			ShortLabel:  composerToolbarCopy(locale, "PermFullShort"),
			Description: composerToolbarCopy(locale, "PermFullDesc"),
			Icon:        icons.ShieldAlert(),
			Tone:        composer.PermissionToneWarning,
		},
	}
}

func (d *composerToolbarDemo) syncModelEffort(models []composer.ExecutionModel) {
	for _, m := range models {
		if m.ID != d.Model {
			continue
		}
		if len(m.SupportedEfforts) == 0 {
			return
		}
		for _, lvl := range m.SupportedEfforts {
			if lvl.ID == d.Effort {
				return
			}
		}
		if m.DefaultEffort != "" {
			d.Effort = m.DefaultEffort
		} else {
			d.Effort = m.SupportedEfforts[0].ID
		}
		return
	}
}

func (d *composerToolbarDemo) executionOptions(locale string) composer.ExecutionOptions {
	models := composerToolbarExecutionModels(locale)
	d.syncModelEffort(models)
	return composer.ExecutionOptions{
		Models:  models,
		ModelID: d.Model,
		OnModelChange: func(id string) {
			d.Model = id
			d.syncModelEffort(models)
			d.LastAction = "model"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldModel"),
				"value": id,
			})
		},
		Effort: d.Effort,
		OnEffortChange: func(id string) {
			d.Effort = id
			d.LastAction = "effort"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldEffort"),
				"value": id,
			})
		},
		Fast: d.Fast,
		OnFastChange: func(on bool) {
			d.Fast = on
			d.LastAction = "fast"
			val := composerToolbarCopy(locale, "FastOff")
			if on {
				val = composerToolbarCopy(locale, "FastOn")
			}
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldFast"),
				"value": val,
			})
		},
		Permissions:  composerToolbarExecutionPermissions(locale),
		PermissionID: d.Permission,
		OnPermissionChange: func(id string) {
			d.Permission = id
			d.LastAction = "permission"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "FieldPermission"),
				"value": id,
			})
		},
		ShowPermissionInTrigger: d.ShowPermInTrigger,
	}
}

func composerToolbarBranchChoices(locale string) []picker.SelectOption {
	branches := composerToolbarCopy(locale, "GroupBranches")
	worktrees := composerToolbarCopy(locale, "GroupWorktrees")
	return []picker.SelectOption{
		{ID: "main", Label: "main", Group: branches, Meta: "origin"},
		{ID: "feat/ai-composer", Label: "feat/ai-composer", Group: worktrees, Meta: "active"},
		{ID: "wt/router-retry", Label: "wt/router-retry", Group: worktrees, Meta: "+42 -8"},
		{ID: "wt/wasm-cache", Label: "wt/wasm-cache", Group: worktrees, Meta: "clean"},
	}
}

func (d *composerToolbarDemo) actions(locale string) []composer.ToolbarAction {
	attachGroup := composerToolbarCopy(locale, "GroupAttach")
	modesGroup := composerToolbarCopy(locale, "GroupModes")
	return []composer.ToolbarAction{
		{
			ID:          "add-files",
			Label:       composerToolbarCopy(locale, "ActionFiles"),
			Description: composerToolbarCopy(locale, "ActionFilesDesc"),
			Icon:        icons.Paperclip(),
			Group:       attachGroup,
		},
		{
			ID:          "add-folder",
			Label:       composerToolbarCopy(locale, "ActionFolder"),
			Description: composerToolbarCopy(locale, "ActionFolderDesc"),
			Icon:        icons.FolderPlus(),
			Group:       attachGroup,
		},
		{
			ID:          "plan",
			Label:       composerToolbarCopy(locale, "ActionPlan"),
			ShortLabel:  composerToolbarCopy(locale, "ActionPlanShort"),
			Description: composerToolbarCopy(locale, "ActionPlanDesc"),
			Shortcut:    "Shift+Tab",
			Icon:        icons.Compass(),
			Toggle:      true,
			Pinnable:    true,
			IsPlanMode:  true,
			Group:       modesGroup,
		},
		{
			ID:          "web",
			Label:       composerToolbarCopy(locale, "ActionWeb"),
			ShortLabel:  composerToolbarCopy(locale, "ActionWebShort"),
			Description: composerToolbarCopy(locale, "ActionWebDesc"),
			Icon:        icons.Globe(),
			Toggle:      true,
			Active:      d.WebSearch,
			Pinnable:    true,
			Group:       modesGroup,
		},
		{
			ID:          "browser",
			Label:       composerToolbarCopy(locale, "ActionBrowser"),
			ShortLabel:  composerToolbarCopy(locale, "ActionBrowserShort"),
			Description: composerToolbarCopy(locale, "ActionBrowserDesc"),
			Icon:        icons.Monitor(),
			Toggle:      true,
			Active:      d.BrowserTools,
			Pinnable:    true,
			Group:       modesGroup,
		},
		{
			ID:          "mcp",
			Label:       composerToolbarCopy(locale, "ActionMCP"),
			ShortLabel:  composerToolbarCopy(locale, "ActionMCPShort"),
			Description: composerToolbarCopy(locale, "ActionMCPDesc"),
			Icon:        icons.Plug(),
			Toggle:      true,
			Active:      d.MCPServers,
			Pinnable:    true,
			Group:       modesGroup,
		},
	}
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
	for _, m := range composerToolbarExecutionModels(locale) {
		if m.ID == d.Model && len(m.SupportedEfforts) == 0 {
			effort = composerToolbarCopy(locale, "EffortHidden")
			break
		}
	}
	return galleryText(locale, "composerToolbarFeedbackIdle", map[string]any{
		"model":  d.Model,
		"effort": effort,
		"branch": d.Branch,
		"pinned": pinned,
	})
}

func renderComposerToolbar(c *ui.Context, d *composerToolbarDemo, compactPreview bool) {
	locale := c.Locale()
	d.seed(locale)

	opts := composer.Options{
		Placeholder: composerToolbarCopy(locale, "Placeholder"),
		MinLines:    2,
		MaxLines:    6,
		Toolbar: composer.ToolbarOptions{
			Actions: d.actions(locale),
			OnAction: func(id string) {
				switch id {
				case "web":
					d.WebSearch = !d.WebSearch
				case "browser":
					d.BrowserTools = !d.BrowserTools
				case "mcp":
					d.MCPServers = !d.MCPServers
				}
				d.LastAction = "action:" + id
				d.LastDetail = galleryText(locale, "composerToolbarFeedbackAction", map[string]any{
					"id": id,
				})
			},
			OnPinnedChange: func(pinned []string) {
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
				State: d.Context,
				Read: func(r meter.ContextRead) {
					target := r.Category
					if target == "" {
						target = composerToolbarCopy(locale, "ContextFull")
					}
					d.LastAction = "context-read"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackContext", map[string]any{
						"target": target,
					})
				},
			},
		},
		Workspace: composer.WorkspaceOptions{
			Host:      "west-dev · ssh",
			HostIcon:  icons.Server(),
			HostTitle: composerToolbarCopy(locale, "HostTitle"),
			OnHostClick: func() {
				d.LastAction = "host"
				d.LastDetail = composerToolbarCopy(locale, "FeedbackHost")
			},
			Branch: composer.SelectorOptions{
				Value:      d.Branch,
				Choices:    composerToolbarBranchChoices(locale),
				Searchable: true,
				PopupWidth: 244,
				OnChange: func(id string) {
					d.Branch = id
					d.LastAction = "branch"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
						"field": composerToolbarCopy(locale, "FieldBranch"),
						"value": id,
					})
				},
			},
			Quota: composer.QuotaOptions{
				Label:       composerToolbarCopy(locale, "QuotaSummary"),
				DetailTitle: composerToolbarCopy(locale, "QuotaDetailTitle"),
				DetailMeta:  "Pro Plan · codex-pro",
				Entries: []composer.QuotaEntry{
					{
						Label:     composerToolbarCopy(locale, "Quota5h"),
						Value:     "36%",
						ShowBar:   true,
						UsedRatio: 0.36,
						ResetAt:   composerToolbarCopy(locale, "Quota5hReset"),
					},
					{
						Label:     composerToolbarCopy(locale, "QuotaWeekly"),
						Value:     "78%",
						ShowBar:   true,
						UsedRatio: 0.78,
						Warning:   true,
						ResetAt:   composerToolbarCopy(locale, "QuotaWeeklyReset"),
					},
				},
				Footnote: composerToolbarCopy(locale, "QuotaFootnote"),
				OnRefresh: func() {
					d.QuotaRefreshes++
					d.LastAction = "quota-refresh"
					d.LastDetail = galleryText(locale, "composerToolbarFeedbackQuota", map[string]any{
						"count": fmt.Sprintf("%d", d.QuotaRefreshes),
					})
				},
			},
		},
		OnPlanModeChange: func(on bool) {
			d.LastAction = "plan"
			stateWord := composerCopy(locale, "PlanOff")
			if on {
				stateWord = composerCopy(locale, "PlanOn")
			}
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
				"field": composerToolbarCopy(locale, "ActionPlanShort"),
				"value": stateWord,
			})
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			d.Composer.PushHistory(ev.Text)
			d.Composer.ClearDraft()
			d.LastAction = "submitted"
			d.LastDetail = galleryText(locale, "composerToolbarFeedbackSubmitted", map[string]any{
				"model":  d.Model,
				"branch": d.Branch,
				"text":   ev.Text,
			})
		},
	}

	if compactPreview {
		opts.MinLines = 1
		opts.MaxLines = 2
		opts.DisableExpand = true
		c.Key("composer-toolbar-preview")
		composer.Composer(c, &d.Composer, opts)
		return
	}

	if d.WidthKey == "narrow" {
		opts.MaxWidth = 360
	}
	c.Key("composer-toolbar-live")
	ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
		wrap := ui.Column(c).FillWidth().MaxWidth(760)
		if d.WidthKey == "narrow" {
			wrap.MaxWidth(360)
		}
		wrap.Children(func() {
			composer.Composer(c, &d.Composer, opts)
		})
	})
}

func renderStandaloneExecutionBox(c *ui.Context, d *composerToolbarDemo) {
	locale := c.Locale()
	d.seed(locale)
	execOpts := d.executionOptions(locale)
	panelW := float32(520)
	if d.PanelWidthKey == "narrow" {
		panelW = 340
	}

	ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(16).Children(func() {
		// Synced collapsed capsule bar so users can test the real upward popover too.
		ui.Row(c).Width(panelW).MaxWidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).
			Padding(8, 12).Radius(10).Background(c.Theme().Surface.Alpha(0.6)).Border(1, c.Theme().Border.Alpha(0.5)).
			Children(func() {
				ui.Text(c, composerToolbarCopy(locale, "ExecTriggerLabel")).
					Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine()
				c.Key("standalone-trigger")
				composer.ExecutionPicker(c, &d.StandaloneTrigger, execOpts)
			})

		// Direct expanded standalone ExecutionPanel for immediate inspection & interaction.
		c.Key("standalone-panel")
		composer.ExecutionPanel(c, &d.StandalonePanel, execOpts, panelW)
	})
}

func composerExecutionUsageSnippet() string {
	return `composer.ExecutionPicker(c, &execState, composer.ExecutionOptions{
	Models:             models, // each with SupportedEfforts []slider.ReasoningLevel & SupportsFast
	ModelID:            modelID,
	OnModelChange:      setModel,
	Effort:             effortID,
	OnEffortChange:     setEffort,
	Fast:               fastOn,
	OnFastChange:       setFast,
	Permissions:        permissions,
	PermissionID:       permID,
	OnPermissionChange: setPerm,
})`
}

func composerToolbarUsageSnippet() string {
	return `composer.Composer(c, state, composer.Options{
	Toolbar: composer.ToolbarOptions{
		Actions: []composer.ToolbarAction{
			{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
			{ID: "web", Label: "Web search", ShortLabel: "Web", Icon: icons.Globe(), Toggle: true, Active: webOn, Pinnable: true},
		},
		OnAction:       handleAction,
		OnPinnedChange: savePinnedIDs,
		Execution: composer.ExecutionOptions{
			Models:             models,
			ModelID:            model,
			OnModelChange:      setModel,
			Effort:             effort,
			OnEffortChange:     setEffort,
			Fast:               fast,
			OnFastChange:       setFast,
			Permissions:        permissions,
			PermissionID:       perm,
			OnPermissionChange: setPerm,
		},
		Context: composer.ContextOptions{State: ctxState, Read: openContext},
	},
	Workspace: composer.WorkspaceOptions{
		Host:   "west-dev · ssh",
		Branch: composer.SelectorOptions{Value: branch, Choices: branchChoices, Searchable: true, OnChange: setBranch},
		Quota:  composer.QuotaOptions{Label: "Pro · 64% left", Entries: quotaEntries, OnRefresh: refreshQuota},
	},
	OnSubmit: handleSubmit,
})`
}

func (s *State) composerToolbarSections() []documentSection {
	d := &s.Composers.ToolbarForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.ToolbarModule
	}
	sections := make([]documentSection, 0, 3)

	if !s.Browser.ModuleStageOnly {
		sections = append(sections, documentSection{
			ID:    "execution",
			Title: composerToolbarCopy(s.locale, "ExecSectionTitle"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				d.seed(locale)
				ui.Text(c, composerToolbarCopy(locale, "ExecSectionDesc")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				s.documentExample(c, documentExampleOptions{
					ID:    "composer-execution-box",
					Label: composerToolbarCopy(locale, "ExecSectionTitle"),
					Code:  composerExecutionUsageSnippet(),
					Preview: func() {
						renderStandaloneExecutionBox(c, d)
					},
					Settings: func() {
						c.Key("exec-panel-layout")
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, composerToolbarCopy(locale, "ExecPanelLayout")).
								FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, &d.PanelWidthKey, []segmented.SegmentOption{
								{ID: "wide", Label: composerToolbarCopy(locale, "ExecLayoutWide")},
								{ID: "narrow", Label: composerToolbarCopy(locale, "ExecLayoutNarrow")},
							}, segmented.SegmentedOptions{
								Label:    composerToolbarCopy(locale, "ExecPanelLayout"),
								Size:     button.Small,
								OnChange: func(string) { c.After(0) },
							})
						})

						c.Key("exec-quick-toggles")
						ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
							c.Key("toggle-perm-label")
							button.Button(c, composerToolbarCopy(locale, "ExecShowPerm"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.ShowPermInTrigger = !d.ShowPermInTrigger
							})
							c.Key("preset-ultra-fast")
							button.Button(c, "Ultra + Fast", button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.Model = "gpt-5.4"
								d.Effort = "xhigh"
								d.Fast = true
							})
						})
					},
					Feedback: func() {
						ui.Text(c, d.feedback(c.Locale())).
							Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					},
				})
			},
		})
	}

	sections = append(sections, documentSection{
		ID:    "usage",
		Title: composerToolbarCopy(s.locale, "Title"),
		Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.seed(locale)
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = composerToolbarUsageSnippet()
				ui.Text(c, composerToolbarCopy(locale, "Description")).
					FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerToolbarID,
				Label: composerToolbarCopy(locale, "Title"),
				Code:  code,
				Preview: func() {
					renderComposerToolbar(c, d, false)
				},
				Settings: func() {
					c.Key("toolbar-width")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerCopy(locale, "WidthLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.WidthKey, []segmented.SegmentOption{
							{ID: "regular", Label: composerCopy(locale, "WidthRegular")},
							{ID: "narrow", Label: composerCopy(locale, "WidthNarrow")},
						}, segmented.SegmentedOptions{
							Label:    composerCopy(locale, "WidthLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})

					c.Key("toolbar-quick-pins")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerToolbarCopy(locale, "QuickLabel")).
							FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
						ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
							c.Key("pin-plan-demo")
							button.Button(c, composerToolbarCopy(locale, "TogglePinPlan"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								d.Composer.TogglePinAction("plan")
								d.LastAction = "pinned"
								summary := strings.Join(d.Composer.PinnedActions, ", ")
								if summary == "" {
									summary = composerToolbarCopy(locale, "None")
								}
								d.LastDetail = galleryText(locale, "composerToolbarFeedbackPinned", map[string]any{
									"pinned": summary,
								})
							})
							c.Key("switch-no-effort")
							button.Button(c, composerToolbarCopy(locale, "SwitchNoEffort"), button.ButtonOptions{
								Style: button.ButtonStyle{Size: button.Small},
							}).OnClick(func() {
								if d.Model == "qwen3-coder-flash" {
									d.Model = "gpt-5.4"
								} else {
									d.Model = "qwen3-coder-flash"
								}
								d.LastAction = "model"
								d.LastDetail = galleryText(locale, "composerToolbarFeedbackSelector", map[string]any{
									"field": composerToolbarCopy(locale, "FieldModel"),
									"value": d.Model,
								})
							})
						})
					})
				},
				Feedback: func() {
					ui.Text(c, d.feedback(c.Locale())).
						Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				},
			})
		},
	})

	sections = append(sections, documentSection{
		ID:    "contract",
		Title: composerToolbarCopy(s.locale, "ContractTitle"),
		Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerToolbarCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		},
	})

	return sections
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
		Doc:              "composer",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerToolbarSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerToolbarSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
