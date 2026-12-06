package gallery

import (
	"sync"

	"github.com/mira-lake/mila-ui/ui/taskcard"
)

var browserUsage = sync.OnceValue(func() map[string]string {
	return map[string]string{
		"spinner":       `spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: c.Theme().Text})`,
		"progress-ring": `progressring.Ring(c, progressring.Options{Total: 5, Completed: 3, InProgress: 1, Center: "3"})`,
		"divider":       dividerUsage(0, &dividerDemo{}, "en"),
		"backdrop":      (&backdropDemo{EdgeFade: true}).source(),

		"message-navigation":  messageNavUsage,
		"search-results":      searchResultsUsage,
		"table-of-contents":   `tableofcontents.Navigation(c, &directory, headings, reading, tableofcontents.Options{Label: "Contents", OnNavigate: navigate})`,
		"notification-center": notificationCenterSource,
		"expandable-text":     expandableTextSource(0, "en"),
		"editable-text":       editableTextSource(0, "en", &editableTextDemo{}),
		"env-editor":          `enveditor.Editor(c, &model.Editor, model.Values, enveditor.Options{Title: "Environment variables", Environment: true, OnChange: func(next []enveditor.Variable) { model.Values = next }})`,
		"task-monitor":        (&taskMonitorDemo{}).snippet("en"),
		"composer":            (&composerDemo{}).source(),
		"tag-input":           `taginput.Input(c, &state, &tags, taginput.Options{Label: "Project tags", Comma: true})`,
		"list":                listSource(0, "en", &listDemo{}),
		"reorderable-list":    reorderListSource(0, "en", &reorderListDemo{}),
		"diff-statistics":     `diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete})`,
		"turn-changes":        `diffviewer.TurnChanges(c.Key("turn-changes"), &summaryState, files, diffviewer.TurnChangesOptions{VisibleLimit: 5, OnOpenDiff: openFullDiff, OnOpenFile: openSourceFile})`,
		"relative-time":       `timer.RelativeTime(c, timer.RelativeTimeOptions{Time: event, Now: now})`,

		"filter":     (&filterDemo{}).source(0, "en"),
		"pagination": (&paginationDemo{}).source(0, "en"),
		"thread-info": `c.Key("thread-overview")
threadpanel.Overview(c, &state.Overview, data, threadpanel.OverviewOptions{
    FitViewport:     true,
    OnOpenSession:   openSession,
    OnOpenGit:       openGitPanel,
    OnOpenChanges:   openChangesPanel,
    OnOpenArtifacts: openArtifactsPanel,
})`,
		"date-reel": (&dateReelDemo{}).source(0, "en"),
		"shortcut-recorder": `c.Key("palette-shortcut")
shortcut.Recorder(c, &model.Chord, &model.RecorderState, shortcut.RecorderOptions{
    BindingID: "nav.palette", Scope: "!terminalFocus", Label: "Command Palette: Toggle",
    Compact: true, Clearable: true, HasReset: true, ResetValue: shortcut.NewChord(ui.Ctrl, ui.KeyK),
})`,
		"command-palette": (&commandPaletteDemo{}).source("en"),
		"recorder":        (&recorderDemo{}).source(),
		"icon-picker":     (&iconPickerExample{}).source(),
		"color-picker":    (&colorPickerDemo{}).source(),
		"file-dropzone":   (&dropzoneDemo{}).source(),
		"hover-card":      hoverCardSource(0, "en", hoverCardCodeKey{}),
		"image-viewer":    imageViewerSource(0, "en", imageViewerCodeKey{ShowCaption: true}),
		"text-annotation": `annotation.Reader(c.Key("reader"), &model.Notes, document, annotation.ReaderOptions{})
annotation.Review(c.Key("feedback"), &model.Notes, document, annotation.ReviewOptions{OnSubmit: submitFeedback})`,
		"inline-edit":        `inlineedit.View(c, &model.Edit, inlineedit.Options{Text: document, OnRequest: requestRewrite, OnCancel: cancelRewrite, OnAccept: acceptRewrite})`,
		"text-diff":          `textdiff.View(c, comparison, textdiff.Options{Description: "Text comparison"})`,
		"project-navigation": sidebarFormCode(projectNavigationFormIndex, &sidebarForm{WithIcons: true}, "en"),
		"drawer":             drawerSource(0),
		"dialog":             (&dialogDemo{}).source(0, "en"),
		"spoiler":            `spoiler.Text(c, &model.Value, "reader@example.com", spoiler.Options{Label: "Account", Variant: spoiler.Veil})`,
		"speech-bubble": `c.Key("message-73")
speechbubble.Bubble(c, speechbubble.Options{Text: "Keep the original message.", Metadata: "Turn 73"})`,
		"task-card": taskcardSource(false, taskcard.Sent),
		"tool-call": `card.ToolCall(c.Key(call.ID), &row.Open, card.ToolCallOptions{
    Name: call.Name, Summary: call.Summary, Status: call.Status,
    Detail: func() {
        codeblock.CodeBlock(c.Key("call"), &row.Input, call.Command, codeblock.Options{
            Title: "Input", Language: "sh", Controls: true, Copy: true, MaxHeight: 300,
        })
        codeblock.CodeBlock(c.Key("result"), &row.Output, call.Result, codeblock.Options{
            Title: "Output", Language: call.ResultLanguage, Controls: true, Copy: true, MaxHeight: 300,
        })
    },
})`,
		"quota-pool": `quotapool.Rail(c, &state, pools, quotapool.RailOptions{Variant: quotapool.VariantSubmergedLogo, AlignBottom: true})`,
		"timer":      `timer.Timer(c, timer.Options{Label: "Elapsed", Duration: elapsed, Format: timer.Decimal, Status: timer.Running})`,
		"skeleton": `style := skeleton.Style{Animation: skeleton.Pulse}
skeleton.Group(c, "Loading report", func() {
    skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 4})
})`,
		"pie-chart":     `chart.PieChart(c, &model.Chart, chart.PieChartOptions{Label: "Composition", Donut: true, ShowTotal: true})`,
		"bar-chart":     `chart.BarChart(c, &model.Chart, chart.BarChartOptions{Label: "Usage"})`,
		"area-chart":    `chart.AreaChart(c, &model.Chart, chart.AreaChartOptions{})`,
		"line-chart":    `chart.LineChart(c, &model.Chart, chart.LineChartOptions{Label: "Throughput"})`,
		"sparkline":     `chart.Sparkline(c, &model.Sparkline, chart.SparklineOptions{Label: "Generation speed", Unit: "tok/s", Area: true})`,
		"particle-ring": `working.ParticleRing(c, working.ParticleRingOptions{Size: 144, Phase: working.OrbThinking, Active: visible && !paused, ReduceMotion: reducedMotion})`,
		"particle-orb":  `working.ParticleOrb(c, working.ParticleOrbOptions{Size: 144, Phase: working.OrbThinking, Active: visible && !paused, ReduceMotion: reducedMotion})`,
		"descriptions":  `descriptions.Descriptions(c, descriptions.Options{Items: []descriptions.DescriptionItem{{ID: "model", Label: "Model", Value: "Sol"}}})`,
		"working-bar":   `if hasObservation { working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Status: status, Activity: working.WorkingCodex, AnimateActivity: connected && active && working}) }`,
		"working-state": `working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Execution: working.ExecutionWaiting, AnimateActivity: true})`,
		"session-status": `status.SessionProgramTag(c, program, unread)
status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Unread: unread, QueuePaused: queuePaused, ReservePauseSlot: true})`,
		"session-runtime-badges": `status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: branch})
status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeAgent})
status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: activeWorkers, Tone: status.SessionWorkerActive})`,
		"project-navigation-row-elements": `status.SessionShellBadge(c, status.SessionShellBadgeOptions{Count: activeShells})
if !expanded {
    status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: activeWorkers, Tone: status.SessionWorkerActive})
    status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{Count: runningSessions})
}`,
		"project-navigation-hover-cards": `sidebar.SessionHoverCard(c, sessionTrigger, sidebar.SessionHoverCardOptions{
    ID: sessionID, Scope: &navScope, Title: title, Runtime: status.RuntimeAgent,
    Status: observation, Fields: orderedFields, ActiveWorkers: activeWorkers, FamilyWorkers: familyTotal,
    OnOpenFamily: openFamilyPanel,
})`,
		"project-navigation-workbench": `sidebar.WorkspaceTree(c, visibleProjects, sidebar.WorkspaceTreeOptions{
    Label: "Workspace Navigation", SelectedID: model.SelectedID,
    ShowWorktrees: model.ShowWorktrees, StatusDotSemantics: model.DotSemantics,
    StatusDotSaturation: model.DotSaturation, AnimateChanges: true, Scroll: &model.Scroll,
    Header: renderSidebarTopBar, OnWorktreeRow: attachWorktreeHoverAndMenu, OnSessionRow: attachSessionHoverAndMenu,
}).Width(340).Height(512)`,
		"project-navigation-settings": `settings.Page(c, settings.PageOptions{MaxWidth: 780}, func() {
    settings.Section(c, settings.SectionOptions{Title: "Semantic status dots"}, func(s *settings.Scope) {
        s.Row(c, settings.RowOptions{Title: "Semantic density"}, renderDotSemanticsSegmented)
        s.Row(c, settings.RowOptions{Title: "Dot saturation"}, renderDotSaturationSegmented)
    })
})`,
		"menu-worktree": `sidebar.WorktreeActionMenu(c, model.worktreeMenuState(wt.ID), sidebar.WorktreeMenuOptions{
    ObjectID: wt.ID, Branch: wt.Branch, BaseBranch: wt.BaseBranch,
    DirtyFiles: wt.DirtyFiles, RunningSessions: wt.RunningSessions,
    HasRemote: wt.HasRemote, HasUpstream: wt.HasUpstream,
    OnAction: dispatchWorktreeAction,
}, worktreeRow)`,
		"menu-control": `menu.DropdownMenu(c, &model.Open, []menu.MenuGroup{{
    ID: "props", Label: "Properties", ActionLabel: "Reset", OnAction: resetPrefs,
    Items: []menu.Entry{
        {ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: sortLabel, Active: true, Children: sortSubmenu},
        {ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...", Children: filterSubmenu},
        {ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: &prefs.Compact, Control: menu.MenuControlSwitch},
    },
}}, menu.Options{Label: "View options", Width: 264, OnAction: handleAction})`,
		"context-percent": `meter.ContextPercent(c, snapshot)
tone := meter.ContextPercentColor(c, snapshot)`,
		"context-window":  `meter.ContextWindow(c, model.Snapshot, meter.ContextWindowOptions{Usage: meter.ContextUsageOptions{Expanded: &model.Open}, Compaction: model.Compaction, OnCompact: model.RequestCompact})`,
		"expandable-card": `card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{Title: "Details"}, func() { ui.Text(c, "Content") })`,
		"usage-meter":     `meter.UsageMeter(c, meter.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: 12.4, Limit: 20})`,
		"segmented":       `segmented.Segmented(c, &model.Selected, options, segmented.Options{Label: "View"})`,
		"checkbox-cards":  `checkboxcard.CheckboxCards(c, options, checkboxcard.Options{Label: "Notification channels"})`,
		"toggle-group":    `button.ToggleGroup(c, items, button.ToggleGroupOptions{Label: "Text formatting", IconOnly: true})`,
		"radio-cards":     `radiocard.RadioCards(c, &model.Selected, options, radiocard.RadioCardsOptions{Label: "Layout"})`,
		"appearance": `appearance.ThemePicker(c.Key("appearance"), &model.Picker, model.ThemeOpts, appearance.ThemePickerOptions{
    OnChange: func(next theme.AppearanceOptions) { model.Adopt(next) },
})`,
		"markdown-reader": `markdown.MarkdownReader(c, &reader, source, markdown.MarkdownReaderOptions{CopySource:true})`,
		"markdown-editor": `markdowneditor.MarkdownEditor(c, &model.Editor, markdowneditor.Options{Height: 420, OnSave: saveDoc})`,
		"diff-viewer":     `diffviewer.DiffViewer(c, &comparison, diffviewer.Options{Title: "config.go", Controls: true})`,
		"code-editor": `// Retain editor.State and Buffer outside View; preserve stable object identity.
codeeditor.CodeEditor(c, &view, codeeditor.Options{Title: "main.go", Controls: true})`,
		"code-block": `// Retain state per original object and window.
state := codeblock.State{LineNumbers: true}
// In View, with a stable key:
codeblock.CodeBlock(c, &state, source, codeblock.Options{Language: "go", Copy: true})`,
		"gauge":            `gauge.Gauge(c, gauge.Options{Label: "Context usage", Value: 67, Compact: true, Decimals: 1})`,
		"activity-terrain": `terrain.ActivityTerrain(c, &chart, terrain.ActivityTerrainOptions{Label: "Hourly activity", Unit: "sessions", ShowSummary: true})`,
		"activity-heatmap": `heatmap.ActivityHeatmap(c, &chart, heatmap.ActivityHeatmapOptions{Label: "Daily activity", ShowLegend: true})`,
		"notification": `// Keep notices on the window model and mount once in the root.
notification.NotificationViewport(c, &notices)
// In the corresponding UI event:
notices.Show(c, notification.Options{
    ID: "export", Title: "Export ready", Tone: notification.NotificationSuccess,
    ShowProgress: true, // Remaining display time, not task progress.
})`,
		"tree-table":        `treetable.TreeTable(c, model, columns, renderCell, treetable.Options{Label: "Resources", Compare: compareValues}).Height(480)`,
		"table":             `table.Table(c, &model.List, columns, len(rows), cell, table.Options{Label: "Projects"}).Height(318)`,
		"toolbar":           `toolbar.Toolbar(c, &bar, groups, toolbar.Options{Label: "Actions"})`,
		"selection-toolbar": `selectionbar.Bar(c, selectionbar.Options{Count: selection.Len(), Total: len(rows), Actions: actions, OnClear: selection.Clear, ReturnFocus: &tableFocus})`,
		"stepper":           `stepper.Stepper(c, model.Items, stepper.Options{CurrentID: model.CurrentID})`,
		"page-transition":   `pagetransition.Region(c, model.Page, pagetransition.Options{Effect: pagetransition.Slide, Direction: pagetransition.Forward}, pageBody).Grow(1).MinHeight(0)`,
		"compare":           `compare.Compare(c.Key("scene-compare"), &model.Position, compare.Options{Label: "Scene comparison", BeforeLabel: "Before", AfterLabel: "After", Radius: theme.TokensOf(c).Radius.Panel}, beforeView, afterView).Height(300)`,
		"panel-reveal":      `motion.PanelReveal(c.Key("inspector"), model.Open, motion.PanelRevealOptions{Mode: motion.PanelRevealPush, Edge: motion.PanelEdgeRight, Size: 248}, inspectorBody)`,
		"text-motion":       `motion.BlurOutUp(c.Key("headline"), headline, motion.BlurOutUpOptions{Key: replayCount})`,
		"morph-icon":        `icons.Morph(c.Key("menu-glyph"), icons.MorphMenu, open, icons.MorphOptions{Size: theme.IconDefault})`,
		"action-cluster":    `actioncluster.Cluster(c, &model.Open, items, actioncluster.Options{Label: "Quick actions", Layout: actioncluster.LayoutCornerTopLeft, OnSelect: handleAction})`,
		"floating-panel":    `floatingpanel.TextPanel(c, &model.Rename, model.Source, floatingpanel.TextPanelOptions{PanelOptions: floatingpanel.PanelOptions{Title: "Rename session"}, OnConfirm: model.Confirm})`,
		"tabs":              `tabs.Tabs(c, &model.SelectedID, pages, tabs.Options{Label: "Content tabs"})`,
		"breadcrumb":        `breadcrumb.Breadcrumb(c, items, breadcrumb.Options{Label: "Page path"})`,
		"link":              `link.Link(c, "Project", "https://github.com/mira-lake/mila-ui", link.Options{Underline: true})`,
		"menubar":           `menubar.MenuBar(c, &model.OpenMenuID, menus, menubar.Options{Label: "Application", OnAction: requestAction})`,
		"menu":              `menu.DropdownMenu(c, &model.Open, groups, menu.Options{Label: "Actions", OnAction: requestAction})`,
		"slider":            `slider.Slider(c, &model.Level, 0, 100, slider.Options{Label: "Level", Step: 10})`,
		"picker":            `picker.Select(c, &model.ID, choices, picker.SelectOptions{Label: "Provider"})`,
		"toggle":            `toggle.Switch(c, &enabled, toggle.SwitchOptions{Label: "Enable notifications"})`,
		"checkbox":          `checkbox.Checkbox(c, &checked, checkbox.Options{Label: "Enable notifications"})`,
		"task-checklist": `c.Key(taskGroupWindowKey)
checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
    Title: title, Items: currentItems, ShowSummary: true,
    Action: inspectOriginalTask, // receives the original item ID
})`,
		"status-indicator": `c.Key(taskWindowKey)
status.StatusIndicator(c, status.StatusIndicatorOptions{
    State: currentState, // supplied by the host, never advanced by animation
    Label: taskLabel,
})`,
		"textarea": `c.Key("draft")
textarea.TextArea(c, &draft, textarea.Options{
    Label: "Draft", Placeholder: "Write multiple lines…",
    MinLines: 3, MaxLines: 8,
})`,
		"input": `c.Key("name")
input.Input(c, &name, input.Options{Label: "Name", Placeholder: "Project name"})`,
		"sidebar": `// Retain nodes ([]sidebar.SidebarNode) and selectedID with this window.
sidebar.Sidebar(c, nodes, sidebar.Options{
    Label:      "Components",
    SelectedID: selectedID,
    OnSelect:   navigate,
}).Width(280).Height(500)`,
		"button":       "c.Key(\"apply\")\nbutton.Button(c, \"应用\", button.Options{\n    Style: button.Style{Variant: button.Primary},\n}).OnClick(apply)\n\nc.Key(\"copy-reply\")\nbutton.CopyButton(c, \"Copy reply\", replyText, button.CopyButtonOptions{\n    Style: button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: true},\n})",
		"send-button":  "c.Key(\"send\")\nbutton.SendButton(c, button.SendButtonOptions{\n    Status: status,\n    Empty:  strings.TrimSpace(draft) == \"\",\n    OnSend: send,\n    OnStop: stop,\n})",
		"calendar":     `calendar.DatePicker(c, &field, &day, calendar.DatePickerOptions{Label: "Date"})`,
		"foundation":   "c.SetTheme(theme.Theme(dark))",
		"surface":      "c.Key(\"notes\")\nsurface.Surface(c, &state.Open, surface.Options{\n    Label: \"Notes\", Drawer: true, Expanded: state.Expanded,\n}, func() {\n    surface.PanelHeader(c, surface.PanelHeaderOptions{\n        Title: \"Notes\", Narrow: narrow, Expanded: state.Expanded,\n        Expand: func() { state.Expanded = !state.Expanded },\n        Close: func() { state.Open = false },\n    })\n}, func() {\n    c.Key(\"draft\")\n    input.Input(c, &state.Draft, input.Options{Label: \"Note\"})\n}, func() {\n    // Explicit consumer actions. No implicit persistence or task cancellation.\n}, &state.Scroll)",
		"file-tree":    `filetree.FileTree(c, &state, filetree.Options{Label: "Project", Height: 352})`,
		"badge":        "badge.BadgeBox(c, badge.Options{Count: state.Unread, Max: 99, Tone: badge.BadgeAccent}, func() { ui.Icon(c, icons.Mail()).Size(20, 20) })\nbadge.PresenceAvatar(c, badge.PresenceAvatarOptions{Name: \"claude-code CLI\", Icon: icons.Terminal(), Shape: badge.AvatarTile, Presence: badge.PresenceOnline})\nbadge.Badge(c, badge.Options{Text: \"NEW\", Tone: badge.BadgeBrand})",
		"tag":          "tag.Tag(c, \"processing\", tag.Options{Tone: tag.TagProcessing, Icon: icons.RefreshCw(), Spin: true})\ntag.LinkTag(c, \"Docs\", \"https://example.com\", tag.LinkTagOptions{External: true})\ntag.CheckableTag(c, &state.Selected, \"MyGo\", tag.Options{})",
		"shell-layout": codeLayoutWindowsUsage,
		"split":        "// Retain FirstWidth on the window model.\nui.Split(c, &model.FirstWidth, paneA, paneB).SplitReset(180).Fill()",
		"keybindings-settings": `// Retain keybindings.State on the window model and call state.Close() on retire.
keybindings.Panel(c.Key("keybindings"), &model.Keybindings, data, keybindings.Options{
    ScopesOverlap: model.ScopesOverlap,
    OnChordChange: model.ApplyChordChange,
    OnScopeChange: model.ApplyScopeChange,
    OnAdd:         model.AddBinding,
    OnResetAll:    model.ResetAll,
})`,
		"path-picker":     `pathpicker.PathInput(c.Key("workspace-dir"), &model.Dir, &model.Picker, pathpicker.InputOptions{Label: "Workspace directory", BrowserOptions: pathpicker.Options{HomeDir: "~", OnLoadDirectory: loadDir, OnConfirm: selectDir}})`,
		"help-tip":        "helptip.HelpTip(c.Key(\"help\"), helptip.Options{Title: \"Quick reference\", Markdown: \"Press `Tab` to drill into a folder and `Enter` to confirm.\"})",
		"scroll-progress": "scrollprogress.Bar(c.Key(\"bar\"), scrollprogress.BarOptions{Scroll: &scroll})\nscrollprogress.Ring(c.Key(\"ring\"), scrollprogress.RingOptions{Scroll: &scroll, Label: \"Back to top\", OnClick: func() { scroll.ScrollTo(0, 0, ui.Smooth) }}).Absolute().Top(12).Right(14)",
		"status-bar":      "status.Bar(c.Key(\"api-history\"), status.BarOptions{Label: \"API Gateway\", Segments: segments, StartLabel: \"24h ago\", EndLabel: \"Now\", ShowLegend: true, ShowCounts: true, Inspection: &inspection})",
		"machine-view":    "machineview.View(c.Key(\"fleet\"), &fleetState, machineview.Options{Title: \"Compute Fleet\", Machines: machines, StartLabel: \"6h ago\", EndLabel: \"Now\"})",
		"settings":        "settings.Section(c.Key(\"general\"), settings.SectionOptions{\n    Title: \"General\", ModifiedCount: modCount, OnReset: resetGroup,\n}, func(s *settings.Scope) {\n    s.Row(c.Key(\"autosave\"), settings.RowOptions{\n        Title: \"Auto save\", Modified: !autoSave, OnReset: func() { autoSave = true },\n    }, func() { toggle.Switch(c.Key(\"sw\"), &autoSave, toggle.SwitchOptions{Label: \"Auto save\"}) })\n})",
	}
})
