# Gallery form identities

The [catalog](../../internal/gallery/catalog_entries.go) registers a canonical form code and fixed English name for each form. Open `#components/<code>` in the Gallery or pass the code to `cmd/gallery -code`. Filtering and localization leave the identity unchanged. See [navigation](gallery.md#deep-link-routes) and the [display order](catalog-order.md).

## Naming rules

All 557 active component forms use code-derived `<Name>-<NN>` identifiers across 140 families. When adding a new form or component:

- Derive `<Name>` from the Go source: the public package name, an exported control name in that package, or the package name concatenated with an exported control name. The exceptions are `DesignFoundation` for reading pages and `StatusEntry` for the [plan](../components/todo.md), [goal](../components/goal.md) and [background task](../components/task-monitor.md) composition.
- Assign each control family to exactly one public package (`ui/*` or `x/*`), even when forms from the same package appear in multiple Gallery modules.
- Number each family consecutively with two-digit suffixes starting from `01` (`01`, `02`, ...) with no gaps or duplicates.

## Current identity index

| Code | English name | Guide |
| --- | --- | --- |
| `DesignFoundation-01` | Design Foundations | [Usage](../components/foundation.md) |
| `Sidebar-01` | Grouped Sidebar | [Usage](../components/sidebar.md) |
| `Button-01` | Text Button | [Usage](../components/button.md) |
| `Button-02` | Icon and Text Button | [Usage](../components/button.md) |
| `Button-03` | Icon Button | [Usage](../components/button.md) |
| `Button-04` | Toggle Button | [Usage](../components/button.md) |
| `Button-05` | Mode Button | [Usage](../components/button.md) |
| `Button-06` | Menu Button | [Usage](../components/button.md) |
| `Button-07` | Split Button | [Usage](../components/button.md) |
| `Button-08` | Loading Button | [Usage](../components/button.md) |
| `Button-09` | Animated Icon Button | [Usage](../components/button.md) |
| `Sidebar-02` | Icon Sidebar | [Usage](../components/sidebar.md) |
| `Input-01` | Plain Input | [Usage](../components/input.md) |
| `Input-02` | Icon Input | [Usage](../components/input.md) |
| `Input-03` | Prefix Input | [Usage](../components/input.md) |
| `Input-04` | Affix Input | [Usage](../components/input.md) |
| `Input-05` | Placeholder Input | [Usage](../components/input.md) |
| `Input-06` | Label and Help Input | [Usage](../components/input.md) |
| `Input-07` | Tooltip Input | [Usage](../components/input.md) |
| `Input-08` | Password Input | [Usage](../components/input.md) |
| `Input-09` | Input Appearance | [Usage](../components/input.md) |
| `InputGroup-01` | Segmented Input | [Usage](../components/input.md) |
| `InputGroup-02` | Input with Action | [Usage](../components/input.md) |
| `InputGroup-03` | Input with Select | [Usage](../components/input.md) |
| `InputGroup-04` | Input with Status | [Usage](../components/input.md) |
| `CodeInput-01` | Verification Code Input | [Usage](../components/input.md) |
| `NumberInput-01` | Number Input | [Usage](../components/input.md) |
| `TextArea-01` | Fixed Text Area | [Usage](../components/textarea.md) |
| `TextArea-02` | Growing Text Area | [Usage](../components/textarea.md) |
| `StatusIndicator-01` | Task Status Indicator | [Usage](../components/status-indicator.md) |
| `Checklist-01` | Task Checklist | [Usage](../components/task-checklist.md) |
| `Checkbox-01` | Basic Checkbox | [Usage](../components/checkbox.md) |
| `Checkbox-02` | Descriptive Checkbox | [Usage](../components/checkbox.md) |
| `Checkbox-03` | Colored Checkbox | [Usage](../components/checkbox.md) |
| `Checkbox-04` | Icon Checkbox | [Usage](../components/checkbox.md) |
| `CheckboxGroup-01` | Select All Group | [Usage](../components/checkbox.md) |
| `CheckboxGroup-02` | Nested Checkbox Group | [Usage](../components/checkbox.md) |
| `Switch-01` | Basic Switch | [Usage](../components/toggle.md) |
| `Switch-02` | Colored Switch | [Usage](../components/toggle.md) |
| `Switch-03` | Icon Switch | [Usage](../components/toggle.md) |
| `Switch-04` | State Icon Switch | [Usage](../components/toggle.md) |
| `Switch-05` | Text Switch | [Usage](../components/toggle.md) |
| `Switch-06` | Text and Icon Switch | [Usage](../components/toggle.md) |
| `Switch-07` | Descriptive Switch | [Usage](../components/toggle.md) |
| `AutoSaveSwitch-01` | Autosave Switch | [Usage](../components/toggle.md) |
| `SwitchRow-01` | Card Switch | [Usage](../components/toggle.md) |
| `SwitchRow-02` | Error Switch | [Usage](../components/toggle.md) |
| `Select-01` | Basic Select | [Usage](../components/picker.md) |
| `Select-02` | Searchable Select | [Usage](../components/picker.md) |
| `Select-03` | Multiple Select | [Usage](../components/picker.md) |
| `Select-04` | Grouped Select | [Usage](../components/picker.md) |
| `Select-05` | Clearable Select | [Usage](../components/picker.md) |
| `Select-06` | Tag Select | [Usage](../components/picker.md) |
| `Select-07` | Icon Select | [Usage](../components/picker.md) |
| `Select-08` | Searchable Multiple Select | [Usage](../components/picker.md) |
| `Slider-01` | Basic Slider | [Usage](../components/slider.md) |
| `Slider-02` | Icon Slider | [Usage](../components/slider.md) |
| `Slider-03` | Stepped Slider | [Usage](../components/slider.md) |
| `Slider-04` | Marked Slider | [Usage](../components/slider.md) |
| `Slider-05` | Range Slider | [Usage](../components/slider.md) |
| `Slider-06` | Slider with Input | [Usage](../components/slider.md) |
| `Menu-01` | Basic Menu | [Usage](../components/menu.md) |
| `Menu-02` | Grouped Menu | [Usage](../components/menu.md) |
| `Menu-03` | Hover Menu | [Usage](../components/menu.md) |
| `Menu-04` | Menu Placement | [Usage](../components/menu.md) |
| `Menu-05` | Custom Menu Highlights | [Usage](../components/menu.md) |
| `Menu-06` | Scrollable Menu | [Usage](../components/menu.md) |
| `Menu-07` | Menu Decorations | [Usage](../components/menu.md) |
| `Menu-08` | Nested Menu | [Usage](../components/menu.md) |
| `ActionMenu-03` | Session Action Menu | [Usage](../components/menu.md) |
| `WorktreeActionMenu-01` | Worktree Menu | [Usage](../components/project-navigation.md#worktree-and-git-action-menu) |
| `ContextMenu-01` | Context Menu | [Usage](../components/menu.md) |
| `ActionMenu-01` | Row Action Menu | [Usage](../components/menu.md) |
| `MenuBar-01` | Basic Menu Bar | [Usage](../components/menubar.md) |
| `MenuBar-02` | Nested Menu Bar | [Usage](../components/menubar.md) |
| `MenuBar-03` | Icon Menu Bar | [Usage](../components/menubar.md) |
| `MenuBar-04` | Stateful Menu Bar | [Usage](../components/menubar.md) |
| `Link-01` | Basic Link | [Usage](../components/link.md) |
| `Link-02` | Inline Link | [Usage](../components/link.md) |
| `Link-03` | Icon and External Link | [Usage](../components/link.md) |
| `Breadcrumb-01` | Basic Breadcrumb | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-02` | Custom Separator Breadcrumb | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-03` | Icon Breadcrumb | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-04` | Dropdown Breadcrumb | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-05` | Collapsed Breadcrumb | [Usage](../components/breadcrumb.md) |
| `Tabs-01` | Basic Tabs | [Usage](../components/tabs.md) |
| `Tabs-02` | Closable Tabs | [Usage](../components/tabs.md) |
| `Stepper-01` | Horizontal Stepper | [Usage](../components/stepper.md) |
| `Stepper-02` | Icon Stepper | [Usage](../components/stepper.md) |
| `Stepper-03` | Alternative Label Stepper | [Usage](../components/stepper.md) |
| `Stepper-04` | Vertical Stepper | [Usage](../components/stepper.md) |
| `Stepper-05` | Error Stepper | [Usage](../components/stepper.md) |
| `Stepper-06` | Selectable Stepper | [Usage](../components/stepper.md) |
| `Stepper-07` | Dot Stepper | [Usage](../components/stepper.md) |
| `Checklist-02` | Live Task Plan | [Usage](../components/stepper.md) |
| `Sidebar-03` | Nested Tree Sidebar | [Usage](../components/sidebar.md) |
| `Sidebar-04` | Accordion Sidebar | [Usage](../components/sidebar.md) |
| `Sidebar-05` | Decorated Sidebar | [Usage](../components/sidebar.md) |
| `Sidebar-06` | Scrollable Sidebar | [Usage](../components/sidebar.md) |
| `Tag-01` | Basic and Link Tag | [Usage](../components/tag.md) |
| `Tag-02` | Closable Tag | [Usage](../components/tag.md) |
| `Tag-03` | Status and Animated Tag | [Usage](../components/tag.md) |
| `Tag-04` | Icon and Colored Tag | [Usage](../components/tag.md) |
| `Tag-05` | Checkable Tag | [Usage](../components/tag.md) |
| `Tag-06` | Dynamic Editable Tags | [Usage](../components/tag.md) |
| `Badge-01` | Count and Overflow Badge | [Usage](../components/badge.md) |
| `Badge-02` | Dot Notification Badge | [Usage](../components/badge.md) |
| `Badge-03` | Badge Visibility and Zero | [Usage](../components/badge.md) |
| `Badge-04` | Colored Badge | [Usage](../components/badge.md) |
| `Badge-05` | Presence Badge | [Usage](../components/badge.md) |
| `Badge-06` | Menu and Sidebar Badges | [Usage](../components/badge.md) |
| `HoldButton-01` | Hold to Archive Button | [Usage](../components/button.md) |
| `HoldButton-02` | Hold to Delete Button | [Usage](../components/button.md) |
| `HoldButton-03` | Custom Hold Duration Button | [Usage](../components/button.md) |
| `ActionMenu-02` | Hold-to-Confirm Action Menu | [Usage](../components/menu.md) |
| `Notification-01` | Basic Notification | [Usage](../components/notification.md) |
| `Notification-02` | Status Notification | [Usage](../components/notification.md) |
| `Notification-03` | Actionable Notification | [Usage](../components/notification.md) |
| `Notification-04` | Updated Notification | [Usage](../components/notification.md) |
| `Notification-05` | Stacked Notifications | [Usage](../components/notification.md) |
| `Notification-06` | Countdown Notification | [Usage](../components/notification.md) |
| `Working-03` | Codex Sheen Dot | [Usage](../components/working-bar.md) |
| `Working-04` | Kimi Moon Phases | [Usage](../components/working-bar.md) |
| `Working-05` | Claude Starburst | [Usage](../components/working-bar.md) |
| `Working-06` | Gemini Color Dots | [Usage](../components/working-bar.md) |
| `Working-02` | Working Lifecycle | [Usage](../components/working-bar.md) |
| `Descriptions-01` | Basic Descriptions | [Usage](../components/descriptions.md) |
| `Descriptions-02` | Compact Descriptions | [Usage](../components/descriptions.md) |
| `Descriptions-03` | Bordered Descriptions | [Usage](../components/descriptions.md) |
| `Descriptions-05` | Responsive Descriptions | [Usage](../components/descriptions.md) |
| `Descriptions-06` | Vertical Descriptions | [Usage](../components/descriptions.md) |
| `Descriptions-07` | Grouped Descriptions | [Usage](../components/descriptions.md) |
| `Working-07` | Mila Five-Line Mark | [Usage](../components/working-bar.md) |
| `Working-08` | Fluid Orb | [Usage](../components/working-bar.md) |
| `Working-09` | Particle Orb | [Usage](../components/working-bar.md) |
| `ParticleOrb-01` | Standalone Particle Orb | [Usage](../components/particle-orb.md) |
| `Working-10` | Particle Ring | [Usage](../components/working-bar.md) |
| `Working-11` | Round Metrics Footer | [Usage](../components/working-bar.md) |
| `ParticleRing-01` | Standalone Particle Ring | [Usage](../components/particle-ring.md) |
| `ContextMeter-03` | Advanced Context Window | [Usage](../components/context-window.md) |
| `ContextMeter-01` | Context Percent | [Usage](../components/context-percent.md) |
| `RadioCards-01` | Basic Radio Cards | [Usage](../components/radio-cards.md) |
| `RadioCards-02` | Icon Radio Cards | [Usage](../components/radio-cards.md) |
| `RadioCards-03` | Metadata Radio Cards | [Usage](../components/radio-cards.md) |
| `RadioCards-04` | List Radio Cards | [Usage](../components/radio-cards.md) |
| `RadioCards-05` | Preview Radio Cards | [Usage](../components/radio-cards.md) |
| `RadioCards-06` | Unavailable Radio Cards | [Usage](../components/radio-cards.md) |
| `Appearance-01` | Appearance Cards | [Usage](../components/appearance.md) |
| `UsageMeter-01` | Basic Usage Meter | [Usage](../components/usage-meter.md) |
| `UsageMeter-02` | Segmented Usage Meter | [Usage](../components/usage-meter.md) |
| `UsageMeter-03` | Compact Usage Meter | [Usage](../components/usage-meter.md) |
| `UsageMeter-04` | Near-Limit Usage Meter | [Usage](../components/usage-meter.md) |
| `UsageMeter-05` | Over-Limit Usage Meter | [Usage](../components/usage-meter.md) |
| `UsageMeter-06` | Unknown Usage Meter | [Usage](../components/usage-meter.md) |
| `ContextMeter-02` | Context Usage Breakdown | [Usage](../components/usage-meter.md) |
| `ExpandableCard-01` | Compact Information Card | [Usage](../components/expandable-card.md) |
| `ExpandableCard-02` | Descriptive Information Card | [Usage](../components/expandable-card.md) |
| `ExpandableCard-03` | Updating Summary Card | [Usage](../components/expandable-card.md) |
| `ExpandableCard-04` | Independent Card Actions | [Usage](../components/expandable-card.md) |
| `ExpandableCard-05` | Morphing Information Card | [Usage](../components/expandable-card.md) |
| `Working-01` | Working State Definitions | [Usage](../components/working-state.md) |
| `Session-01` | Session Status | [Usage](../components/session-status.md) |
| `Button-10` | Icon Copy Button | [Usage](../components/button.md) |
| `Button-11` | Copy Button with Text | [Usage](../components/button.md) |
| `Button-12` | Expanding Icon Button | [Usage](../components/button.md) |
| `Slider-07` | Elastic Segmented Slider | [Usage](../components/slider.md) |
| `Slider-08` | Slim Elastic Segmented Slider | [Usage](../components/slider.md) |
| `Segmented-01` | Text Segmented | [Usage](../components/segmented.md) |
| `Segmented-02` | Icon and Text Segmented | [Usage](../components/segmented.md) |
| `Segmented-03` | Icon Only Segmented | [Usage](../components/segmented.md) |
| `Segmented-04` | Block Segmented | [Usage](../components/segmented.md) |
| `Segmented-05` | Segmented Sizes | [Usage](../components/segmented.md) |
| `Segmented-06` | Round Segmented | [Usage](../components/segmented.md) |
| `Segmented-07` | Vertical Segmented | [Usage](../components/segmented.md) |
| `Split-01` | Horizontal Split | [Usage](../components/split.md) |
| `Split-02` | Vertical Split | [Usage](../components/split.md) |
| `Split-03` | Proportional Split | [Usage](../components/split.md) |
| `Split-04` | Three Pane Split | [Usage](../components/split.md) |
| `Split-05` | Nested Split | [Usage](../components/split.md) |
| `Split-06` | Retained Collapsible Split | [Usage](../components/split.md) |
| `ShellLayout-01` | Windows Shell Layout | [Usage](../components/shell-layout.md) |
| `Calendar-01` | Single Day Calendar | [Usage](../components/calendar.md) |
| `Calendar-02` | Multiple Dates Calendar | [Usage](../components/calendar.md) |
| `Calendar-03` | Date Range Calendar | [Usage](../components/calendar.md) |
| `DatePicker-01` | Basic Date Picker | [Usage](../components/calendar.md) |
| `DatePicker-02` | Clearable Date Picker | [Usage](../components/calendar.md) |
| `DatePicker-03` | Constrained Date Picker | [Usage](../components/calendar.md) |
| `DatePicker-04` | Confirmed Date Picker | [Usage](../components/calendar.md) |
| `DatePicker-05` | Week Picker | [Usage](../components/calendar.md) |
| `DatePicker-06` | Month Picker | [Usage](../components/calendar.md) |
| `DatePicker-07` | Quarter Picker | [Usage](../components/calendar.md) |
| `DatePicker-08` | Year Picker | [Usage](../components/calendar.md) |
| `DateRangePicker-01` | Two Month Range Picker | [Usage](../components/calendar.md) |
| `DateRangePicker-02` | Preset Range Picker | [Usage](../components/calendar.md) |
| `DateRangePicker-03` | Limited Range Picker | [Usage](../components/calendar.md) |
| `LineChart-01` | Basic Line Chart | [Usage](../components/line-chart.md) |
| `LineChart-02` | Smooth Line Chart | [Usage](../components/line-chart.md) |
| `LineChart-03` | Multi-Series Line Chart | [Usage](../components/line-chart.md) |
| `LineChart-04` | Step Line Chart | [Usage](../components/line-chart.md) |
| `LineChart-05` | Threshold Line Chart | [Usage](../components/line-chart.md) |
| `LineChart-06` | Live Line Chart | [Usage](../components/line-chart.md) |
| `AreaChart-01` | Basic Area Chart | [Usage](../components/area-chart.md) |
| `AreaChart-02` | Gradient Area Chart | [Usage](../components/area-chart.md) |
| `AreaChart-03` | Overlaid Area Chart | [Usage](../components/area-chart.md) |
| `AreaChart-04` | Stacked Area Chart | [Usage](../components/area-chart.md) |
| `AreaChart-05` | 100% Stacked Area Chart | [Usage](../components/area-chart.md) |
| `BarChart-01` | Basic Bar Chart | [Usage](../components/bar-chart.md) |
| `BarChart-02` | Horizontal Ranking Chart | [Usage](../components/bar-chart.md) |
| `BarChart-03` | Grouped Bar Chart | [Usage](../components/bar-chart.md) |
| `BarChart-04` | Stacked Bar Chart | [Usage](../components/bar-chart.md) |
| `BarChart-05` | 100% Stacked Bar Chart | [Usage](../components/bar-chart.md) |
| `BarChart-06` | Diverging Bar Chart | [Usage](../components/bar-chart.md) |
| `BarChart-07` | Target Bar Chart | [Usage](../components/bar-chart.md) |
| `PieChart-01` | Basic Pie Chart | [Usage](../components/pie-chart.md) |
| `PieChart-02` | Donut Chart | [Usage](../components/pie-chart.md) |
| `PieChart-03` | Metric Donut Chart | [Usage](../components/pie-chart.md) |
| `PieChart-04` | Linked Category Chart | [Usage](../components/pie-chart.md) |
| `FileTree-02` | Basic File Tree | [Usage](../components/file-tree.md) |
| `FileTree-03` | Multiple Selection File Tree | [Usage](../components/file-tree.md) |
| `FileTree-04` | Lazy File Tree | [Usage](../components/file-tree.md) |
| `FileTree-05` | Searchable File Tree | [Usage](../components/file-tree.md) |
| `FileTree-06` | File Status Tree | [Usage](../components/file-tree.md) |
| `FileTree-07` | File Action Tree | [Usage](../components/file-tree.md) |
| `FileTree-08` | Compact File Tree | [Usage](../components/file-tree.md) |
| `FileTree-09` | Large File Tree | [Usage](../components/file-tree.md) |
| `FileTree-10` | Explorer File Tree | [Usage](../components/file-tree.md) |
| `CodeBlock-01` | Basic Code Block | [Usage](../components/code-block.md) |
| `CodeBlock-02` | Numbered Code Block | [Usage](../components/code-block.md) |
| `CodeBlock-03` | Wrapping Code Block | [Usage](../components/code-block.md) |
| `CodeBlock-04` | Collapsible Code Block | [Usage](../components/code-block.md) |
| `CodeBlock-05` | Code Block Languages | [Usage](../components/code-block.md) |
| `CodeBlock-06` | Code Block Toolbar | [Usage](../components/code-block.md) |
| `CodeBlock-07` | Highlighted Code Lines | [Usage](../components/code-block.md) |
| `CodeBlock-08` | Updating Code Block | [Usage](../components/code-block.md) |
| `CodeBlock-09` | Large Code Block | [Usage](../components/code-block.md) |
| `CodeBlock-10` | Code Block Themes | [Usage](../components/code-block.md) |
| `CodeBlock-11` | Code Theme Comparison | [Usage](../components/code-block.md) |
| `CodeEditor-01` | Basic Code Editor | [Usage](../components/code-editor.md) |
| `CodeEditor-02` | Read-Only Code Editor | [Usage](../components/code-editor.md) |
| `CodeEditor-03` | Wrapping Code Editor | [Usage](../components/code-editor.md) |
| `CodeEditor-04` | Code Editor Gutter | [Usage](../components/code-editor.md) |
| `CodeEditor-05` | Editor Find and Replace | [Usage](../components/code-editor.md) |
| `CodeEditor-06` | Multi-Cursor Code Editor | [Usage](../components/code-editor.md) |
| `CodeEditor-07` | Folding Code Editor | [Usage](../components/code-editor.md) |
| `CodeEditor-09` | Editor Syntax and Themes | [Usage](../components/code-editor.md) |
| `CodeEditor-10` | Tabbed Code Documents | [Usage](../components/code-editor.md) |
| `CodeEditor-11` | Shared Code Buffer | [Usage](../components/code-editor.md) |
| `CodeEditor-12` | Versioned Code Save | [Usage](../components/code-editor.md) |
| `CodeEditor-13` | Large Code Editor | [Usage](../components/code-editor.md) |
| `CodeEditor-08` | Custom Code Completions | [Usage](../components/code-editor.md) |
| `DiffViewer-01` | Split Diff Viewer | [Usage](../components/diff-viewer.md) |
| `DiffViewer-02` | Unified Diff Viewer | [Usage](../components/diff-viewer.md) |
| `DiffViewer-03` | Intraline Diff Viewer | [Usage](../components/diff-viewer.md) |
| `DiffViewer-04` | Collapsible Diff Context | [Usage](../components/diff-viewer.md) |
| `DiffViewer-05` | Wrapping Diff Viewer | [Usage](../components/diff-viewer.md) |
| `DiffViewer-06` | Editable Diff Viewer | [Usage](../components/diff-viewer.md) |
| `DiffViewer-07` | Diff Hunk Actions | [Usage](../components/diff-viewer.md) |
| `DiffViewer-08` | Diff Line Selection | [Usage](../components/diff-viewer.md) |
| `DiffViewer-09` | Diff Review Annotations | [Usage](../components/diff-viewer.md) |
| `DiffViewer-10` | Diff Hunk Review Requests | [Usage](../components/diff-viewer.md) |
| `DiffViewer-11` | Shared Diff Document | [Usage](../components/diff-viewer.md) |
| `DiffViewer-12` | Diff Viewer Themes | [Usage](../components/diff-viewer.md) |
| `DiffViewer-13` | Partial Patch Viewer | [Usage](../components/diff-viewer.md) |
| `DiffViewer-14` | Added and Deleted Files | [Usage](../components/diff-viewer.md) |
| `DiffViewer-15` | Equal and Empty Diff | [Usage](../components/diff-viewer.md) |
| `DiffViewer-16` | Large Diff Viewer | [Usage](../components/diff-viewer.md) |
| `MarkdownReader-01` | Basic Markdown Reader | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-02` | Markdown Inline Typography | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-03` | Markdown Lists and Tasks | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-04` | Markdown Quotes and Alerts | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-05` | Markdown Tables | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-06` | Markdown Links and Anchors | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-07` | Markdown Code Fences | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-08` | Markdown Code Wrapping | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-09` | Markdown Themes and Density | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-10` | Markdown Preview and Source | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-11` | Markdown Media and Fallbacks | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-12` | Long Markdown Document | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-15` | Streaming Markdown Reply | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-16` | Incomplete Markdown Syntax | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-17` | Selection During Markdown Stream | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-18` | Markdown Messages and Following | [Usage](../components/markdown-reader.md) |
| `Gauge-01` | Full Ring Gauge | [Usage](../components/gauge.md) |
| `Gauge-02` | Threshold Gauge | [Usage](../components/gauge.md) |
| `Gauge-03` | Custom Range Gauge | [Usage](../components/gauge.md) |
| `Gauge-04` | Compact Gauge | [Usage](../components/gauge.md) |
| `Gauge-05` | Unavailable Gauge | [Usage](../components/gauge.md) |
| `ActivityHeatmap-01` | Annual Activity Heatmap | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-02` | Annual Token Heatmap | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-03` | Heatmap Level Highlight | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-04` | Custom Color Heatmap | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-05` | Quarter Activity Heatmap | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-06` | Heatmap Data States | [Usage](../components/activity-heatmap.md) |
| `ActivityTerrain-01` | Weekly Activity Terrain | [Usage](../components/activity-terrain.md) |
| `ActivityTerrain-02` | Weekly Token Terrain | [Usage](../components/activity-terrain.md) |
| `ActivityTerrain-03` | Top View Activity Terrain | [Usage](../components/activity-terrain.md) |
| `ActivityTerrain-04` | Terrain Data States | [Usage](../components/activity-terrain.md) |
| `Table-01` | Sortable Data Table | [Usage](../components/table.md) |
| `TreeTable-01` | Hierarchical Resource Table | [Usage](../components/tree-table.md) |
| `TreeTable-02` | Cascading Selection Tree Table | [Usage](../components/tree-table.md) |
| `TreeTable-03` | Lazy Loading Tree Table | [Usage](../components/tree-table.md) |
| `SpeechBubble-01` | User Speech Bubble | [Usage](../components/speech-bubble.md) |
| `SpeechBubble-02` | Speech Bubble Placement | [Usage](../components/speech-bubble.md) |
| `SpeechBubble-03` | Long Speech Bubble | [Usage](../components/speech-bubble.md) |
| `Timer-01` | Basic Timer | [Usage](../components/timer.md) |
| `Timer-02` | Timer Appearance | [Usage](../components/timer.md) |
| `Timer-03` | Timer Sizes | [Usage](../components/timer.md) |
| `Timer-04` | Timer Formats | [Usage](../components/timer.md) |
| `Timer-05` | Timer States | [Usage](../components/timer.md) |
| `Timer-06` | Countdown Timer | [Usage](../components/timer.md) |
| `Timer-07` | Timer with Controls | [Usage](../components/timer.md) |
| `Skeleton-01` | Paragraph Skeleton | [Usage](../components/skeleton.md) |
| `Skeleton-02` | Skeleton Shapes | [Usage](../components/skeleton.md) |
| `Skeleton-03` | Shimmer Skeleton | [Usage](../components/skeleton.md) |
| `Skeleton-04` | Avatar List Skeleton | [Usage](../components/skeleton.md) |
| `Skeleton-05` | Media Card Skeleton | [Usage](../components/skeleton.md) |
| `Skeleton-06` | Table Skeleton | [Usage](../components/skeleton.md) |
| `Skeleton-07` | Article Skeleton | [Usage](../components/skeleton.md) |
| `Skeleton-08` | Skeleton Content Replacement | [Usage](../components/skeleton.md) |
| `UndoButton-01` | Undo Icon Button | [Usage](../components/button.md) |
| `UndoButton-02` | Undo Button with Text | [Usage](../components/button.md) |
| `UndoButton-03` | Undo Archive Row | [Usage](../components/button.md) |
| `Spoiler-01` | Grain Spoiler Text | [Usage](../components/spoiler.md) |
| `Spoiler-02` | Frosted Blur Spoiler Text | [Usage](../components/spoiler.md) |
| `Dialog-01` | Basic Dialog | [Usage](../components/dialog.md) |
| `Dialog-02` | Icon Dialog | [Usage](../components/dialog.md) |
| `Dialog-03` | Form Dialog | [Usage](../components/dialog.md) |
| `Dialog-04` | Scrollable Dialog | [Usage](../components/dialog.md) |
| `Dialog-05` | Confirmation Dialog | [Usage](../components/dialog.md) |
| `Dialog-06` | Nested Dialog | [Usage](../components/dialog.md) |
| `Sidebar-07` | Connected Sidebar | [Usage](../components/sidebar.md) |
| `Sidebar-08` | Arrowless Connected Sidebar | [Usage](../components/sidebar.md) |
| `Sidebar-10` | Project & Session Navigation | [Usage](../components/project-navigation.md) |
| `Select-11` | Tree Select | [Usage](../components/picker.md) |
| `Select-12` | Tree Multiple Select | [Usage](../components/picker.md) |
| `Select-13` | Cascade Tree Select | [Usage](../components/picker.md) |
| `Sidebar-09` | Connected Icon Sidebar | [Usage](../components/sidebar.md) |
| `Annotation-01` | Selection Text Annotation | [Usage](../components/text-annotation.md) |
| `Annotation-02` | Embedded Text Annotation | [Usage](../components/text-annotation.md) |
| `Annotation-03` | Collected Text Annotations | [Usage](../components/text-annotation.md) |
| `Annotation-04` | Rich Text Annotations | [Usage](../components/text-annotation.md) |
| `Annotation-05` | Overlapping Text Annotations | [Usage](../components/text-annotation.md) |
| `Annotation-06` | Version-Bound Text Annotations | [Usage](../components/text-annotation.md) |
| `TextDiff-01` | Word Text Diff | [Usage](../components/text-diff.md) |
| `TextDiff-02` | Grapheme Text Diff | [Usage](../components/text-diff.md) |
| `TextDiff-03` | Paragraph Text Diff | [Usage](../components/text-diff.md) |
| `TextDiff-04` | Whitespace Text Diff | [Usage](../components/text-diff.md) |
| `TextDiff-05` | Equal and Empty Text | [Usage](../components/text-diff.md) |
| `TextDiff-06` | Bounded Large Text Diff | [Usage](../components/text-diff.md) |
| `InlineEdit-01` | Selection AI Inline Edit | [Usage](../components/inline-edit.md) |
| `InlineEdit-02` | Embedded AI Inline Edit | [Usage](../components/inline-edit.md) |
| `InlineEdit-03` | Streaming AI Inline Edit | [Usage](../components/inline-edit.md) |
| `InlineEdit-04` | Review AI Inline Edit | [Usage](../components/inline-edit.md) |
| `InlineEdit-05` | Inline Edit Recovery | [Usage](../components/inline-edit.md) |
| `InlineEdit-06` | AI Inline Edit Deletion | [Usage](../components/inline-edit.md) |
| `Recorder-01` | Expanding Voice Recorder | [Usage](../components/recorder.md) |
| `Recorder-02` | Sliding Voice Recorder | [Usage](../components/recorder.md) |
| `CommandPalette-01` | Command Palette | [Usage](../components/command-palette.md) |
| `SearchResults-01` | Search Results | [Usage](../components/search-results.md) |
| `Tabs-03` | Draggable Tabs | [Usage](../components/tabs.md) |
| `ColorPicker-01` | Color Picker | [Usage](../components/color-picker.md) |
| `Dropzone-01` | Upload File Dropzone | [Usage](../components/file-dropzone.md) |
| `Dropzone-02` | Collapsing File Dropzone | [Usage](../components/file-dropzone.md) |
| `DateReel-01` | Schedule Date Reel | [Usage](../components/date-reel.md) |
| `DateReel-02` | Calendar Date-Time Reel | [Usage](../components/date-reel.md) |
| `DateReel-03` | Date-Time Wheel Picker | [Usage](../components/date-reel.md) |
| `TagInput-01` | Free Tag Input | [Usage](../components/tag-input.md) |
| `Table-02` | Column Visibility Table | [Usage](../components/table.md#column-visibility) |
| `TagInput-02` | Tag Suggestions | [Usage](../components/tag-input.md) |
| `IconPicker-01` | Icon Picker | [Usage](../components/icon-picker.md) |
| `DateReel-04` | Time Reel Picker | [Usage](../components/date-reel.md) |
| `TableOfContents-01` | Article Table of Contents | [Usage](../components/table-of-contents.md) |
| `CapacityBar-01` | Capacity Bar | [Usage](../components/usage-meter.md) |
| `ReadingRow-01` | Aligned Reading Rows | [Usage](../components/usage-meter.md) |
| `ReadingRow-03` | Cycle Meter | [Usage](../components/usage-meter.md) |
| `List-01` | Compact Information List | [Usage](../components/list.md) |
| `List-02` | Information List Actions | [Usage](../components/list.md) |
| `List-03` | Expandable Information List | [Usage](../components/list.md) |
| `List-04` | Compact Timeline | [Usage](../components/list.md) |
| `ExpandableCard-06` | Flat Information Section | [Usage](../components/expandable-card.md) |
| `ExpandableCard-07` | Stacked Information Sections | [Usage](../components/expandable-card.md) |
| `Descriptions-08` | Compact Icon Descriptions | [Usage](../components/descriptions.md) |
| `Descriptions-09` | Interactive Description Values | [Usage](../components/descriptions.md) |
| `Select-09` | Minimal Select | [Usage](../components/picker.md) |
| `Select-10` | Minimal Searchable Select | [Usage](../components/picker.md) |
| `Descriptions-04` | Compact Bordered Descriptions | [Usage](../components/descriptions.md) |
| `DiffStats-01` | Exact Change Statistics | [Usage](../components/diff-statistics.md) |
| `DiffStats-02` | Five-Cell Change Overview | [Usage](../components/diff-statistics.md) |
| `DiffStats-03` | Compact Change Statistics | [Usage](../components/diff-statistics.md) |
| `RelativeTime-01` | Relative Event Time | [Usage](../components/relative-time.md) |
| `RelativeTime-02` | Relative Time Boundaries | [Usage](../components/relative-time.md) |
| `ThreadPanel-01` | Thread Info | [Usage](../components/thread-info.md) |
| `Sparkline-01` | Metric Sparkline | [Usage](../components/sparkline.md) |
| `Sparkline-02` | Inline Row Sparkline | [Usage](../components/sparkline.md) |
| `Sparkline-03` | Bar Sparkline | [Usage](../components/sparkline.md) |
| `EditableText-01` | Editable Names | [Usage](../components/editable-text.md) |
| `EditableText-02` | Editable Description | [Usage](../components/editable-text.md) |
| `ReorderList-01` | Priority Reorderable List | [Usage](../components/reorderable-list.md) |
| `ReorderList-02` | Actionable Reorderable List | [Usage](../components/reorderable-list.md) |
| `ShortcutKeys-01` | Shortcut Keycaps | [Usage](../components/shortcut-recorder.md) |
| `ShortcutRecorder-01` | Shortcut Recorder | [Usage](../components/shortcut-recorder.md) |
| `ShortcutRecorder-02` | Scoped Shortcut Rows | [Usage](../components/shortcut-recorder.md) |
| `Keybindings-01` | Keybindings Settings | [Usage](../components/keybindings-settings.md) |
| `ReorderList-03` | Compact Reorderable List | [Usage](../components/reorderable-list.md) |
| `ReorderList-04` | Grouped Reorderable List | [Usage](../components/reorderable-list.md) |
| `ReorderList-05` | Visibility Groups | [Usage](../components/reorderable-list.md) |
| `Filter-01` | Condition Filter | [Usage](../components/filter.md) |
| `Filter-02` | Sidebar Condition Filter | [Usage](../components/filter.md) |
| `Filter-03` | Cascading Condition Filter | [Usage](../components/filter.md) |
| `MarkdownReader-13` | Find in Markdown Document | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-14` | Reading Focus Margin Rail | [Usage](../components/markdown-reader.md) |
| `ToggleGroup-01` | Formatting Toggle Group | [Usage](../components/toggle-group.md) |
| `ToggleGroup-02` | Labeled Icon Toggle Group | [Usage](../components/toggle-group.md) |
| `ToggleGroup-03` | Toggle Group Sizes | [Usage](../components/toggle-group.md) |
| `HoverCard-01` | Inline Reference Hover Card | [Usage](../components/hover-card.md) |
| `HoverCard-02` | Scoped List Hover Card | [Usage](../components/hover-card.md) |
| `HoverCard-03` | Scrollable Hover Card | [Usage](../components/hover-card.md) |
| `Drawer-01` | Right Drawer | [Usage](../components/drawer.md) |
| `Drawer-02` | Left Drawer | [Usage](../components/drawer.md) |
| `Pagination-01` | Page Number Pagination | [Usage](../components/pagination.md) |
| `Pagination-02` | Load More Pagination | [Usage](../components/pagination.md) |
| `SpeechBubble-04` | Attachment Messages | [Usage](../components/speech-bubble.md) |
| `SpeechBubble-05` | Inline Tag Messages | [Usage](../components/speech-bubble.md) |
| `Notification-07` | Collapsible Notification Stack | [Usage](../components/notification.md) |
| `ExpandableText-01` | Expandable Text | [Usage](../components/expandable-text.md) |
| `ExpandableText-02` | Compact Instructions | [Usage](../components/expandable-text.md) |
| `ExpandableText-03` | Multi-Paragraph Text | [Usage](../components/expandable-text.md) |
| `Toolbar-01` | Adaptive Action Toolbar | [Usage](../components/toolbar.md) |
| `Toolbar-02` | Compact Session Toolbar | [Usage](../components/toolbar.md) |
| `Toolbar-03` | Badged Overflow Toolbar | [Usage](../components/toolbar.md) |
| `Toolbar-04` | Pinned Submenu Toolbar | [Usage](../components/toolbar.md) |
| `CheckboxCards-01` | Icon Checkbox Cards | [Usage](../components/checkbox-cards.md) |
| `CheckboxCards-02` | Metadata Checkbox Cards | [Usage](../components/checkbox-cards.md) |
| `CheckboxCards-03` | List Checkbox Cards | [Usage](../components/checkbox-cards.md) |
| `SelectionBar-01` | Selection Toolbar | [Usage](../components/selection-toolbar.md) |
| `NotificationCenter-01` | Notification Center | [Usage](../components/notification-center.md) |
| `ImageViewer-01` | Standard Image Zoom | [Usage](../components/image-viewer.md) |
| `ImageViewer-02` | Image Pan Bounds | [Usage](../components/image-viewer.md) |
| `TaskCard-01` | Sent Task Card | [Usage](../components/task-card.md) |
| `TaskCard-02` | Received Task Card | [Usage](../components/task-card.md) |
| `Divider-01` | Single Line Divider | [Usage](../components/divider.md) |
| `Divider-02` | Double Line Divider | [Usage](../components/divider.md) |
| `Divider-03` | Filled Divider | [Usage](../components/divider.md) |
| `Divider-04` | Divider with Controls | [Usage](../components/divider.md) |
| `Divider-05` | Event Divider | [Usage](../components/divider.md) |
| `Divider-06` | Inset Action Divider | [Usage](../components/divider.md) |
| `PlanReview-01` | Plan Review | [Usage](../components/plan-review.md) |
| `StatusEntry-01` | Status Bar Entries | [Usage](../components/todo.md) · [Goal](../components/goal.md) · [Background tasks](../components/task-monitor.md) |
| `Spinner-01` | Arc Glow Spinner | [Usage](../components/spinner.md) |
| `Menu-11` | Descriptive Action Menu | [Usage](../components/menu.md) |
| `Menu-09` | Workspace Identity Menu | [Usage](../components/menu.md) |
| `Menu-10` | Account Switcher Menu | [Usage](../components/menu.md) |
| `SendButton-01` | Send and Stop Button | [Usage](../components/send-button.md) |
| `MessageNav-01` | Wave Message Rail | [Usage](../components/message-navigation.md) |
| `MessageNav-02` | Message and Chapter Rail | [Usage](../components/message-navigation.md) |
| `ProgressRing-01` | Segmented Progress Ring | [Usage](../components/progress-ring.md) |
| `PageTransition-01` | Page Transition | [Usage](../components/page-transition.md) |
| `ExpandableCard-08` | Summary Strip Card | [Usage](../components/expandable-card.md) |
| `PixelButton-01` | Pixel Field Button | [Usage](../components/button.md) |
| `EnvEditor-01` | Environment Editor | [Usage](../components/env-editor.md) |
| `Composer-01` | Composer Shell | [Usage](../components/composer.md) |
| `Composer-02` | Completion and Mentions | [Usage](../components/composer.md) |
| `Composer-03` | Attachments and Pasted Cards | [Usage](../components/composer.md) |
| `Composer-04` | Toolbar & Model Selector | [Usage](../components/composer.md) |
| `ModelPicker-01` | Session Model Selector | [Usage](../components/model-selector.md) |
| `ModelPicker-03` | Codex Ultra Reasoning Bar | [Usage](../components/model-selector.md) |
| `Composer-08` | AI Composer Settings | [Usage](../components/composer.md) |
| `ToolCall-02` | Tool Card Overview | [Usage](../components/tool-call.md) |
| `ToolCall-01` | Tool Card States | [Usage](../components/tool-call.md) |
| `ToolCall-04` | Tool Call Flow | [Usage](../components/tool-call.md) |
| `ToolCall-03` | Execution Groups | [Usage](../components/tool-call.md) |
| `ToolCall-06` | Tool Execution Effects | [Usage](../components/tool-call.md) |
| `ToolCall-07` | Tool Card Appearance Settings | [Usage](../components/tool-call.md) |
| `ToolCall-05` | Q&A Flow | [Usage](../components/tool-call.md) |
| `FileTree-01` | File Tree Icons | [Usage](../components/file-tree.md) |
| `Settings-01` | Settings Sections and Rows | [Usage](../components/settings.md) |
| `Settings-02` | Sticky Settings Preview | [Usage](../components/settings.md) |
| `Composer-05` | Composer Utility Rail | [Usage](../components/composer.md) |
| `Composer-06` | Input Orchestration | [Usage](../components/composer.md) |
| `TaskMonitor-01` | Background processes | [Usage](../components/task-monitor.md) |
| `FloatingPanel-01` | Session Rename Panel | [Usage](../components/floating-panel.md) |
| `FloatingPanel-02` | Quick Note Panel | [Usage](../components/floating-panel.md) |
| `FloatingPanel-03` | Composable Form Panel | [Usage](../components/floating-panel.md) |
| `Spoiler-03` | Pixel Spoiler Text | [Usage](../components/spoiler.md) |
| `Composer-07` | Complete Composer | [Usage](../components/composer.md) |
| `CapacityBar-02` | Slim Capacity Bar | [Usage](../components/usage-meter.md) |
| `ReadingRow-02` | Slim Aligned Reading Rows | [Usage](../components/usage-meter.md) |
| `ReadingRow-04` | Slim Cycle Meter | [Usage](../components/usage-meter.md) |
| `ShortcutRecorder-03` | Compact Shortcut Rows | [Usage](../components/shortcut-recorder.md) |
| `DesignFoundation-02` | Semantic Color System | [Usage](../components/foundation.md) |
| `DesignFoundation-03` | Typography & Scales | [Usage](../components/foundation.md) |
| `DesignFoundation-04` | States & Governance | [Usage](../components/foundation.md) |
| `QuotaPool-01` | Corner Badge Quota Pool | [Usage](../components/quota-pool.md) |
| `QuotaPool-02` | Submerged Logo Quota Pool | [Usage](../components/quota-pool.md) |
| `QuotaPool-03` | Quota Pool Rail & Popover | [Usage](../components/quota-pool.md) |
| `QuotaPool-04` | Workbench Quota Settings | [Usage](../components/quota-pool.md) |
| `Recorder-03` | In-Place Voice Recorder | [Usage](../components/recorder.md) |
| `ModelPicker-02` | Basic Reasoning Bar | [Usage](../components/model-selector.md) |
| `Table-03` | Value Bar Ranking Table | [Usage](../components/table.md#value-bar-ranking) |
| `Motion-01` | Text Motion | [Usage](../components/text-motion.md) |
| `PathPicker-01` | Path Browser and Dialog | [Usage](../components/path-picker.md) |
| `PathPicker-02` | Inline Path Input | [Usage](../components/path-picker.md) |
| `HelpTip-01` | Markdown Help Bubble | [Usage](../components/help-tip.md) |
| `HelpTip-02` | Grouped Shortcut Bubble | [Usage](../components/help-tip.md) |
| `HelpTip-03` | Custom Legend Bubble | [Usage](../components/help-tip.md) |
| `Tag-07` | Animated Transfer Tags | [Usage](../components/tag.md#dual-zone-animated-transfer-tags) |
| `SlideConfirm-01` | Slide to Confirm Button | [Usage](../components/button.md#slide-to-confirm) |
| `Session-02` | Session Runtime and Badges | [Usage](../components/session-status.md#runtime-kinds-and-navigation-badges) |
| `Session-03` | Navigation Row Elements | [Usage](../components/project-navigation.md#navigation-row-elements) |
| `Sidebar-11` | Navigation Hover Cards | [Usage](../components/project-navigation.md#session-and-worktree-hover-cards) |
| `WorkspaceTree-01` | Worktree & Session Tree | [Usage](../components/project-navigation.md#worktree-and-session-tree) |
| `WorkspaceTree-02` | Navigation & List Settings | [Usage](../components/project-navigation.md#navigation-and-list-settings) |
| `Menu-12` | View & Filter Menu | [Usage](../components/menu.md#view-and-filter-control-menu) |
| `ScrollProgress-01` | Scroll Progress | [Usage](../components/scroll-progress.md) |
| `FloatInput-01` | Floating Label Input | [Usage](../components/input.md#floating-label-input) |
| `Icons-01` | Morphing Icons | [Usage](../components/morph-icon.md) |
| `StatusBar-01` | Service Status Bar | [Usage](../components/status-bar.md) |
| `MachineView-01` | Machine Status View | [Usage](../components/machine-view.md) |
| `Compare-01` | Comparison Slider | [Usage](../components/compare.md) |
| `Compare-02` | Interactive Dual Viewport | [Usage](../components/compare.md) |
| `Compare-03` | Curtain Wipe Transition | [Usage](../components/compare.md) |
| `PanelReveal-01` | Panel Reveal | [Usage](../components/panel-reveal.md) |
| `ActionCluster-01` | Liquid Fan Cluster | [Usage](../components/action-cluster.md) |
| `ActionCluster-02` | Bottom-Right Corner Cluster | [Usage](../components/action-cluster.md) |
| `ActionCluster-03` | Vertical Action Cluster | [Usage](../components/action-cluster.md) |
| `BarChart-08` | Segmented Stacked Bar Chart | [Usage](../components/bar-chart.md#segmented-blocks-compact-chrome-and-breakdown-readouts) |
| `BarChart-09` | Horizontal Segmented Bar Chart | [Usage](../components/bar-chart.md#segmented-blocks-compact-chrome-and-breakdown-readouts) |
| `Tabs-04` | Plucked Underline Tabs | [Usage](../components/tabs.md) |
| `TurnChanges-01` | File Change Summary | [Usage](../components/turn-changes.md) |
| `Appearance-02` | Appearance & Display Settings | [Usage](../components/appearance.md) |
| `ShellLayout-02` | Mac Shell Layout | [Usage](../components/shell-layout.md) |
| `ShellLayout-03` | Web Shell Layout | [Usage](../components/shell-layout.md) |
| `Backdrop-01` | Hexagon Backdrop | [Usage](../components/backdrop.md) |
| `ThreadPanel-02` | Git Panel | [Usage](../components/thread-info.md) |
| `ChangesPanel-01` | Changes Panel | [Usage](../components/changes-panel.md) |
| `ThreadPanel-03` | Artifacts Panel | [Usage](../components/thread-info.md) |
| `MarkdownEditor-01` | Rich Markdown Editor | [Usage](../components/markdown-editor.md) |
| `MarkdownEditor-02` | Frameless Embedded Editor | [Usage](../components/markdown-editor.md) |
| `FilePanel-01` | Files Panel | [Usage](../components/file-panel.md) |
| `ThreadPanel-04` | Collaboration Panel | [Usage](../components/thread-info.md) |
| `Segmented-08` | Integrated Menu Segmented | [Usage](../components/segmented.md) |
| `NumberInput-02` | Auto Value Input | [Usage](../components/input.md) |
| `ReorderList-07` | Reorderable Grid | [Usage](../components/reorderable-list.md) |
| `ReorderList-06` | Header Drag List | [Usage](../components/reorderable-list.md) |
| `Table-04` | Inline Row Details | [Usage](../components/table.md) |
| `CapacityBar-03` | Actual and Projected Values | [Usage](../components/usage-meter.md) |
| `ReadingRow-05` | Reading with Reset Time | [Usage](../components/usage-meter.md) |
| `ReadingRow-06` | Stacked Reading | [Usage](../components/usage-meter.md) |
| `Statistic-01` | Statistic | [Usage](../components/descriptions.md) |
| `BarStrip-01` | Selectable Bar Strip | [Usage](../components/usage-meter.md) |
| `Approval-01` | Command Execution Approval | [Usage](../components/approval.md) |
| `Approval-02` | File Change Approval | [Usage](../components/approval.md) |
| `Approval-03` | File Change Result | [Usage](../components/approval.md) |
| `Approval-04` | Pending Questions | [Usage](../components/approval.md) |
| `ToolCall-08` | Translated Thinking Card | [Usage](../components/tool-call.md) |
| `SpeechBubble-06` | Session Translation View | [Usage](../components/speech-bubble.md) |
| `Composer-09` | Verbatim Protection Block | [Usage](../components/composer.md) |
