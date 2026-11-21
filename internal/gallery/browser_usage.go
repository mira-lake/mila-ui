package gallery

import "github.com/mira-lake/mila-ui/ui/taskcard"

var browserUsage = map[string]string{
	"docs/components/spinner.md":       `spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: c.Theme().Text})`,
	"docs/components/progress-ring.md": `progressring.Ring(c, progressring.Options{Total: 5, Completed: 3, InProgress: 1, Center: "3"})`,
	"docs/components/divider.md":       dividerUsage(0, &dividerDemo{}, "en"),

	"docs/components/message-navigation.md":  messageNavUsage,
	"docs/components/search-results.md":      searchResultsUsage,
	"docs/components/table-of-contents.md":   `tableofcontents.Navigation(c, &directory, headings, reading, tableofcontents.Options{Label: "Contents", OnNavigate: navigate})`,
	"docs/components/notification-center.md": notificationCenterSource,
	"docs/components/expandable-text.md":     expandableTextSource(0, "en"),
	"docs/components/editable-text.md":       editableTextSource(0, "en", &editableTextDemo{}),
	"docs/components/env-editor.md":          `enveditor.Editor(c, &model.Editor, model.Values, enveditor.Options{Title: "Environment variables", Environment: true, OnChange: func(next []enveditor.Variable) { model.Values = next }})`,
	"docs/components/task-monitor.md":        (&taskMonitorDemo{}).snippet("en"),
	"docs/components/composer.md":            (&composerDemo{}).source(),
	"docs/components/tag-input.md":           `taginput.Input(c, &state, &tags, taginput.Options{Label: "Project tags", Comma: true})`,
	"docs/components/list.md":                listSource(0, "en", &listDemo{}),
	"docs/components/reorderable-list.md":    reorderListSource(0, "en", &reorderListDemo{}),
	"docs/components/diff-statistics.md":     `diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete})`,
	"docs/components/relative-time.md":       `timer.RelativeTime(c, timer.RelativeTimeOptions{Time: event, Now: now})`,

	"docs/components/filter.md":     (&filterDemo{}).source(0, "en"),
	"docs/components/pagination.md": (&paginationDemo{}).source(0, "en"),
	"docs/components/thread-info.md": `// Compose caller-owned records using the public controls documented in this guide.
list.List(c.Key("collaborators"), &model.List, items, list.Options{Label: "Collaborators"})
diffviewer.DiffStats(c.Key("changes"), diffviewer.DiffStatsOptions{Added: added, Deleted: deleted, Status: diffviewer.StatsComplete})`,
	"docs/components/date-reel.md": (&dateReelDemo{}).source(0, "en"),
	"docs/components/shortcut-recorder.md": `c.Key("palette-shortcut")
shortcut.Recorder(c, &model.Chord, &model.RecorderState, shortcut.RecorderOptions{
    BindingID: "nav.palette", Scope: "!terminalFocus", Label: "Command Palette: Toggle",
    Compact: true, Clearable: true, HasReset: true, ResetValue: shortcut.NewChord(ui.Ctrl, ui.KeyK),
})`,
	"docs/components/command-palette.md": (&commandPaletteDemo{}).source("en"),
	"docs/components/recorder.md":        (&recorderDemo{}).source(),
	"docs/components/icon-picker.md":     (&iconPickerExample{}).source(),
	"docs/components/color-picker.md":    (&colorPickerDemo{}).source(),
	"docs/components/file-dropzone.md":   (&dropzoneDemo{}).source(),
	"docs/components/hover-card.md":      hoverCardSource(0, "en", hoverCardCodeKey{}),
	"docs/components/image-viewer.md":    imageViewerSource(0, "en", imageViewerCodeKey{ShowCaption: true}),
	"docs/components/text-annotation.md": `annotation.Reader(c.Key("reader"), &model.Notes, document, annotation.ReaderOptions{})
annotation.Review(c.Key("feedback"), &model.Notes, document, annotation.ReviewOptions{OnSubmit: submitFeedback})`,
	"docs/components/inline-edit.md":        `inlineedit.View(c, &model.Edit, inlineedit.Options{Text: document, OnRequest: requestRewrite, OnCancel: cancelRewrite, OnAccept: acceptRewrite})`,
	"docs/components/text-diff.md":          `textdiff.View(c, comparison, textdiff.Options{Description: "Text comparison"})`,
	"docs/components/project-navigation.md": sidebarFormCode(projectNavigationFormIndex, &sidebarForm{WithIcons: true}, "en"),
	"docs/components/drawer.md":             drawerSource(0),
	"docs/components/dialog.md":             (&dialogDemo{}).source(0, "en"),
	"docs/components/spoiler.md":            `spoiler.Text(c, &model.Value, "reader@example.com", spoiler.Options{Label: "Account", Variant: spoiler.Veil})`,
	"docs/components/speech-bubble.md": `c.Key("message-73")
speechbubble.Bubble(c, speechbubble.Options{Text: "Keep the original message.", Metadata: "Turn 73"})`,
	"docs/components/task-card.md": taskcardSource(false, taskcard.Sent),
	"docs/components/tool-call.md": `card.ToolCall(c.Key(call.ID), &row.Open, card.ToolCallOptions{
    Name: call.Name, Summary: call.Summary, Status: call.Status,
    Detail: func() {
        codeblock.CodeBlock(c.Key("call"), &row.Input, call.Command, codeblock.CodeBlockOptions{
            Title: "Input", Language: "sh", Controls: true, Copy: true, MaxHeight: 300,
        })
        codeblock.CodeBlock(c.Key("result"), &row.Output, call.Result, codeblock.CodeBlockOptions{
            Title: "Output", Language: call.ResultLanguage, Controls: true, Copy: true, MaxHeight: 300,
        })
    },
})`,
	"docs/components/quota-pool.md": `quotapool.Rail(c, &state, pools, quotapool.RailOptions{Variant: quotapool.VariantSubmergedLogo, AlignBottom: true})`,
	"docs/components/timer.md":      `timer.Timer(c, timer.TimerOptions{Label: "Elapsed", Duration: elapsed, Format: timer.Decimal, Status: timer.Running})`,
	"docs/components/skeleton.md": `style := skeleton.Style{Animation: skeleton.Pulse}
skeleton.Group(c, "Loading report", func() {
    skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 4})
})`,
	"docs/components/pie-chart.md":     `chart.PieChart(c, &model.Chart, chart.PieChartOptions{Label: "Composition", Donut: true, ShowTotal: true})`,
	"docs/components/bar-chart.md":     `chart.BarChart(c, &model.Chart, chart.BarChartOptions{Label: "Usage"})`,
	"docs/components/area-chart.md":    `chart.AreaChart(c, &model.Chart, chart.AreaChartOptions{})`,
	"docs/components/line-chart.md":    `chart.LineChart(c, &model.Chart, chart.LineChartOptions{Label: "Throughput"})`,
	"docs/components/sparkline.md":     `chart.Sparkline(c, &model.Sparkline, chart.SparklineOptions{Label: "Generation speed", Unit: "tok/s", Area: true})`,
	"docs/components/particle-ring.md": `working.ParticleRing(c, working.ParticleRingOptions{Size: 144, Phase: working.OrbThinking, Active: visible && !paused, ReduceMotion: reducedMotion})`,
	"docs/components/particle-orb.md":  `working.ParticleOrb(c, working.ParticleOrbOptions{Size: 144, Phase: working.OrbThinking, Active: visible && !paused, ReduceMotion: reducedMotion})`,
	"docs/components/descriptions.md":  `descriptions.Descriptions(c, descriptions.DescriptionsOptions{Items: []descriptions.DescriptionItem{{ID: "model", Label: "Model", Value: "Sol"}}})`,
	"docs/components/working-bar.md":   `if hasObservation { working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Status: status, Activity: working.WorkingCodex, AnimateActivity: connected && active && working}) }`,
	"docs/components/working-state.md": `working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Execution: working.ExecutionWaiting, AnimateActivity: true})`,
	"docs/components/session-status.md": `status.SessionProgramTag(c, program, unread)
status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Unread: unread})`,
	"docs/components/context-percent.md": `meter.ContextPercent(c, snapshot)
tone := meter.ContextPercentColor(c, snapshot)`,
	"docs/components/context-window.md":  `meter.ContextWindow(c, model.Snapshot, meter.ContextWindowOptions{Usage: meter.ContextUsageOptions{Expanded: &model.Open}, Compaction: model.Compaction, OnCompact: model.RequestCompact})`,
	"docs/components/expandable-card.md": `card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{Title: "Details"}, func() { ui.Text(c, "Content") })`,
	"docs/components/usage-meter.md":     `meter.UsageMeter(c, meter.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: 12.4, Limit: 20})`,
	"docs/components/segmented.md":       `segmented.Segmented(c, &model.Selected, options, segmented.SegmentedOptions{Label: "View"})`,
	"docs/components/checkbox-cards.md":  `checkboxcard.CheckboxCards(c, options, checkboxcard.Options{Label: "Notification channels"})`,
	"docs/components/toggle-group.md":    `button.ToggleGroup(c, items, button.ToggleGroupOptions{Label: "Text formatting", IconOnly: true})`,
	"docs/components/radio-cards.md":     `radiocard.RadioCards(c, &model.Selected, options, radiocard.RadioCardsOptions{Label: "Layout"})`,
	"docs/components/markdown-reader.md": `markdown.MarkdownReader(c, &reader, source, markdown.MarkdownReaderOptions{CopySource:true})`,
	"docs/components/diff-viewer.md":     `diffviewer.DiffViewer(c, &comparison, diffviewer.DiffViewerOptions{Title: "config.go", Controls: true})`,
	"docs/components/code-editor.md": `// Retain editor.State and Buffer outside View; preserve stable object identity.
codeeditor.CodeEditor(c, &view, codeeditor.CodeEditorOptions{Title: "main.go", Controls: true})`,
	"docs/components/code-block.md": `// Retain state per original object and window.
state := codeblock.CodeBlockState{LineNumbers: true}
// In View, with a stable key:
codeblock.CodeBlock(c, &state, source, codeblock.CodeBlockOptions{Language: "go", Copy: true})`,
	"docs/components/gauge.md":            `gauge.Gauge(c, gauge.GaugeOptions{Label: "Context usage", Value: 67, Compact: true, Decimals: 1})`,
	"docs/components/activity-terrain.md": `terrain.ActivityTerrain(c, &chart, terrain.ActivityTerrainOptions{Label: "Hourly activity", Unit: "sessions", ShowSummary: true})`,
	"docs/components/activity-heatmap.md": `heatmap.ActivityHeatmap(c, &chart, heatmap.ActivityHeatmapOptions{Label: "Daily activity", ShowLegend: true})`,
	"docs/components/notification.md": `// Keep notices on the window model and mount once in the root.
notification.NotificationViewport(c, &notices)
// In the corresponding UI event:
notices.Show(c, notification.NotificationOptions{
    ID: "export", Title: "Export ready", Tone: notification.NotificationSuccess,
    ShowProgress: true, // Remaining display time, not task progress.
})`,
	"docs/components/tree-table.md":        `treetable.TreeTable(c, model, columns, renderCell, treetable.TreeTableOptions{Label: "Resources", Compare: compareValues}).Height(480)`,
	"docs/components/table.md":             `table.Table(c, &model.List, columns, len(rows), cell, table.TableOptions{Label: "Projects"}).Height(318)`,
	"docs/components/toolbar.md":           `toolbar.Toolbar(c, &bar, groups, toolbar.Options{Label: "Actions"})`,
	"docs/components/selection-toolbar.md": `selectionbar.Bar(c, selectionbar.Options{Count: selection.Len(), Total: len(rows), Actions: actions, OnClear: selection.Clear, ReturnFocus: &tableFocus})`,
	"docs/components/stepper.md":           `stepper.Stepper(c, model.Items, stepper.StepperOptions{CurrentID: model.CurrentID})`,
	"docs/components/page-transition.md":   `pagetransition.Region(c, model.Page, pagetransition.Options{Effect: pagetransition.Slide, Direction: pagetransition.Forward}, pageBody).Grow(1).MinHeight(0)`,
	"docs/components/floating-panel.md":    `floatingpanel.TextPanel(c, &model.Rename, model.Source, floatingpanel.TextPanelOptions{PanelOptions: floatingpanel.PanelOptions{Title: "Rename session"}, OnConfirm: model.Confirm})`,
	"docs/components/tabs.md":              `tabs.Tabs(c, &model.SelectedID, pages, tabs.TabsOptions{Label: "Content tabs"})`,
	"docs/components/breadcrumb.md":        `breadcrumb.Breadcrumb(c, items, breadcrumb.BreadcrumbOptions{Label: "Page path"})`,
	"docs/components/link.md":              `link.Link(c, "Project", "https://github.com/mira-lake/mila-ui", link.LinkOptions{Underline: true})`,
	"docs/components/menubar.md":           `menubar.MenuBar(c, &model.OpenMenuID, menus, menubar.MenuBarOptions{Label: "Application", OnAction: requestAction})`,
	"docs/components/menu.md":              `menu.DropdownMenu(c, &model.Open, groups, menu.MenuOptions{Label: "Actions", OnAction: requestAction})`,
	"docs/components/slider.md":            `slider.Slider(c, &model.Level, 0, 100, slider.SliderOptions{Label: "Level", Step: 10})`,
	"docs/components/picker.md":            `picker.Select(c, &model.ID, choices, picker.SelectOptions{Label: "Provider"})`,
	"docs/components/toggle.md":            `toggle.Switch(c, &enabled, toggle.SwitchOptions{Label: "Enable notifications"})`,
	"docs/components/checkbox.md":          `checkbox.Checkbox(c, &checked, checkbox.CheckboxOptions{Label: "Enable notifications"})`,
	"docs/components/task-checklist.md": `c.Key(taskGroupWindowKey)
checklist.TaskChecklist(c, checklist.TaskChecklistOptions{
    Title: title, Items: currentItems, ShowSummary: true,
    Action: inspectOriginalTask, // receives the original item ID
})`,
	"docs/components/status-indicator.md": `c.Key(taskWindowKey)
status.StatusIndicator(c, status.StatusIndicatorOptions{
    State: currentState, // supplied by the host, never advanced by animation
    Label: taskLabel,
})`,
	"docs/components/textarea.md": `c.Key("draft")
textarea.TextArea(c, &draft, textarea.TextAreaOptions{
    Label: "Draft", Placeholder: "Write multiple lines…",
    MinLines: 3, MaxLines: 8,
})`,
	"docs/components/input.md": `c.Key("name")
input.Input(c, &name, input.InputOptions{Label: "Name", Placeholder: "Project name"})`,
	"docs/components/sidebar.md": `// Retain nodes ([]sidebar.SidebarNode) and selectedID with this window.
sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{
    Label:      "Components",
    SelectedID: selectedID,
    OnSelect:   navigate,
}).Width(280).Height(500)`,
	"docs/components/button.md":               "c.Key(\"apply\")\nbutton.StyleButton(c,\n    ui.Button(c, \"应用\"),\n    button.ButtonStyle{\n        Variant: button.Primary,\n    },\n).OnClick(apply)\n\nc.Key(\"copy-reply\")\nbutton.CopyButton(c, \"Copy reply\", replyText, button.CopyButtonOptions{\n    Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, IconOnly: true},\n})",
	"docs/components/send-button.md":          "c.Key(\"send\")\nbutton.SendButton(c, button.SendButtonOptions{\n    Status: status,\n    Empty:  strings.TrimSpace(draft) == \"\",\n    OnSend: send,\n    OnStop: stop,\n})",
	"docs/components/calendar.md":             `calendar.DatePicker(c, &field, &day, calendar.DatePickerOptions{Label: "Date"})`,
	"docs/components/foundation.md":           "c.SetTheme(theme.Theme(dark))",
	"docs/components/surface.md":              "c.Key(\"notes\")\nsurface.Surface(c, &state.Open, surface.SurfaceOptions{\n    Label: \"Notes\", Drawer: true, Expanded: state.Expanded,\n}, func() {\n    surface.PanelHeader(c, surface.PanelHeaderOptions{\n        Title: \"Notes\", Narrow: narrow, Expanded: state.Expanded,\n        Expand: func() { state.Expanded = !state.Expanded },\n        Close: func() { state.Open = false },\n    })\n}, func() {\n    c.Key(\"draft\")\n    input.StyleInput(c, ui.TextInput(c, &state.Draft)).Label(\"Note\")\n}, func() {\n    // Explicit consumer actions. No implicit persistence or task cancellation.\n}, &state.Scroll)",
	"docs/components/file-tree.md":            `filetree.FileTree(c, &state, filetree.FileTreeOptions{Label: "Project", Height: 352})`,
	"docs/components/badge.md":                "badge.BadgeBox(c, badge.BadgeOptions{Count: state.Unread, Max: 99, Tone: badge.BadgeAccent}, func() { ui.Icon(c, icons.Mail()).Size(20, 20) })\nbadge.PresenceAvatar(c, badge.PresenceAvatarOptions{Name: \"claude-code CLI\", Icon: icons.Terminal(), Shape: badge.AvatarTile, Presence: badge.PresenceOnline})\nbadge.Badge(c, badge.BadgeOptions{Text: \"NEW\", Tone: badge.BadgeBrand})",
	"docs/components/tag.md":                  "tag.Tag(c, \"processing\", tag.TagOptions{Tone: tag.TagProcessing, Icon: icons.RefreshCw(), Spin: true})\ntag.LinkTag(c, \"Docs\", \"https://example.com\", tag.LinkTagOptions{External: true})\ntag.CheckableTag(c, &state.Selected, \"MyGo\", tag.TagOptions{})",
	"docs/components/shell-layout.md":         codeLayoutUsage,
	"docs/components/split.md":                "// Retain FirstWidth on the window model.\nui.Split(c, &model.FirstWidth, paneA, paneB).SplitReset(180).Fill()",
	"docs/components/keybindings-settings.md": "// Compose ui/input, ui/picker, ui.Scroll, and ui/shortcut over caller-owned grouped bindings.\nc.Key(item.ID)\nshortcut.Recorder(c, &item.Chord, &item.State, shortcut.RecorderOptions{BindingID: item.ID, Scope: item.Scope, Compact: true, AutoHideActions: true, Clearable: true, HasReset: true, ResetValue: item.Default, Bindings: activeBindings})",
	"docs/components/settings.md":             "settings.Section(c.Key(\"general\"), settings.SectionOptions{\n    Title: \"General\", ModifiedCount: modCount, OnReset: resetGroup,\n}, func(s *settings.Scope) {\n    s.Row(c.Key(\"autosave\"), settings.RowOptions{\n        Title: \"Auto save\", Modified: !autoSave, OnReset: func() { autoSave = true },\n    }, func() { toggle.Switch(c.Key(\"sw\"), &autoSave, toggle.SwitchOptions{Label: \"Auto save\"}) })\n})",
}
