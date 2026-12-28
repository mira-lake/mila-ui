# Gallery form identities

The [catalog](../../internal/gallery/catalog_entries.go) registers a stable code, name, slug and native page index for each form. Open `#components/<code>` in the Gallery or pass the index to `cmd/gallery -page`. Filtering and localization leave the identity unchanged. See [navigation](gallery.md#deep-link-routes) and the [display order](catalog-order.md).

## Naming rules

All 556 active component forms use code-derived `<Name>-<NN>` identifiers across 139 families. When adding a new form or component:

- Derive `<Name>` from the Go source: the public package name, an exported control name in that package, or the package name concatenated with an exported control name (`DesignFoundation` is the sole non-package exception).
- Assign each `<Name>` to exactly one public package (`ui/*` or `x/*`), even when forms from the same package appear in multiple Gallery modules.
- Number each family consecutively with two-digit suffixes starting from `01` (`01`, `02`, ...) with no gaps or duplicates.

## Current identity index

| Code | English name | Slug | Page | Guide |
| --- | --- | --- | --- | --- |
| `DesignFoundation-01` | Design Foundations | `foundation` | 0 | [Usage](../components/foundation.md) |
| `Sidebar-01` | Grouped Sidebar | `sidebar-navigation` | 85 | [Usage](../components/sidebar.md) |
| `Button-01` | Text Button | `button` | 86 | [Usage](../components/button.md) |
| `Button-02` | Icon and Text Button | `button-icon-text` | 87 | [Usage](../components/button.md) |
| `Button-03` | Icon Button | `button-icon` | 88 | [Usage](../components/button.md) |
| `Button-04` | Toggle Button | `button-toggle` | 89 | [Usage](../components/button.md) |
| `Button-05` | Mode Button | `button-mode` | 90 | [Usage](../components/button.md) |
| `Button-06` | Menu Button | `button-menu` | 91 | [Usage](../components/button.md) |
| `Button-07` | Split Button | `button-split` | 92 | [Usage](../components/button.md) |
| `Button-08` | Loading Button | `button-loading` | 93 | [Usage](../components/button.md) |
| `Button-09` | Animated Icon Button | `button-motion` | 94 | [Usage](../components/button.md) |
| `Sidebar-02` | Icon Sidebar | `sidebar-icons` | 95 | [Usage](../components/sidebar.md) |
| `Input-01` | Plain Input | `input-text` | 96 | [Usage](../components/input.md) |
| `Input-02` | Icon Input | `input-icon` | 97 | [Usage](../components/input.md) |
| `Input-03` | Prefix Input | `input-prefix` | 98 | [Usage](../components/input.md) |
| `Input-04` | Affix Input | `input-affixes` | 99 | [Usage](../components/input.md) |
| `Input-05` | Placeholder Input | `input-placeholder` | 100 | [Usage](../components/input.md) |
| `Input-06` | Label and Help Input | `input-label-help` | 101 | [Usage](../components/input.md) |
| `Input-07` | Tooltip Input | `input-tooltip` | 102 | [Usage](../components/input.md) |
| `Input-08` | Password Input | `input-password` | 103 | [Usage](../components/input.md) |
| `Input-09` | Input Appearance | `input-appearance` | 104 | [Usage](../components/input.md) |
| `InputGroup-01` | Segmented Input | `input-segments` | 105 | [Usage](../components/input.md) |
| `InputGroup-02` | Input with Action | `input-action` | 106 | [Usage](../components/input.md) |
| `InputGroup-03` | Input with Select | `input-select` | 107 | [Usage](../components/input.md) |
| `InputGroup-04` | Input with Status | `input-loading` | 108 | [Usage](../components/input.md) |
| `CodeInput-01` | Verification Code Input | `input-code` | 109 | [Usage](../components/input.md) |
| `NumberInput-01` | Number Input | `input-number` | 110 | [Usage](../components/input.md) |
| `TextArea-01` | Fixed Text Area | `textarea-fixed` | 111 | [Usage](../components/textarea.md) |
| `TextArea-02` | Growing Text Area | `textarea-auto` | 112 | [Usage](../components/textarea.md) |
| `StatusIndicator-01` | Task Status Indicator | `status-indicator` | 113 | [Usage](../components/status-indicator.md) |
| `Checklist-01` | Task Checklist | `task-checklist` | 114 | [Usage](../components/task-checklist.md) |
| `Checkbox-01` | Basic Checkbox | `checkbox` | 115 | [Usage](../components/checkbox.md) |
| `Checkbox-02` | Descriptive Checkbox | `checkbox-description` | 116 | [Usage](../components/checkbox.md) |
| `Checkbox-03` | Colored Checkbox | `checkbox-color` | 117 | [Usage](../components/checkbox.md) |
| `Checkbox-04` | Icon Checkbox | `checkbox-icon` | 118 | [Usage](../components/checkbox.md) |
| `CheckboxGroup-01` | Select All Group | `checkbox-all` | 119 | [Usage](../components/checkbox.md) |
| `CheckboxGroup-02` | Nested Checkbox Group | `checkbox-nested` | 120 | [Usage](../components/checkbox.md) |
| `Switch-01` | Basic Switch | `switch` | 121 | [Usage](../components/toggle.md) |
| `Switch-02` | Colored Switch | `switch-color` | 122 | [Usage](../components/toggle.md) |
| `Switch-03` | Icon Switch | `switch-icon` | 123 | [Usage](../components/toggle.md) |
| `Switch-04` | State Icon Switch | `switch-icon-state` | 124 | [Usage](../components/toggle.md) |
| `Switch-05` | Text Switch | `switch-text` | 125 | [Usage](../components/toggle.md) |
| `Switch-06` | Text and Icon Switch | `switch-text-icon` | 126 | [Usage](../components/toggle.md) |
| `Switch-07` | Descriptive Switch | `switch-description` | 127 | [Usage](../components/toggle.md) |
| `AutoSaveSwitch-01` | Autosave Switch | `switch-autosave` | 128 | [Usage](../components/toggle.md) |
| `SwitchRow-01` | Card Switch | `switch-card` | 129 | [Usage](../components/toggle.md) |
| `SwitchRow-02` | Error Switch | `switch-error` | 130 | [Usage](../components/toggle.md) |
| `Select-01` | Basic Select | `select` | 131 | [Usage](../components/picker.md) |
| `Select-02` | Searchable Select | `select-search` | 132 | [Usage](../components/picker.md) |
| `Select-03` | Multiple Select | `select-multiple` | 133 | [Usage](../components/picker.md) |
| `Select-04` | Grouped Select | `select-grouped` | 134 | [Usage](../components/picker.md) |
| `Select-05` | Clearable Select | `select-clear` | 135 | [Usage](../components/picker.md) |
| `Select-06` | Tag Select | `select-tags` | 136 | [Usage](../components/picker.md) |
| `Select-07` | Icon Select | `select-icons` | 137 | [Usage](../components/picker.md) |
| `Select-08` | Searchable Multiple Select | `select-multiple-search` | 138 | [Usage](../components/picker.md) |
| `Slider-01` | Basic Slider | `slider` | 139 | [Usage](../components/slider.md) |
| `Slider-02` | Icon Slider | `slider-icons` | 140 | [Usage](../components/slider.md) |
| `Slider-03` | Stepped Slider | `slider-step` | 141 | [Usage](../components/slider.md) |
| `Slider-04` | Marked Slider | `slider-marks` | 142 | [Usage](../components/slider.md) |
| `Slider-05` | Range Slider | `slider-range` | 143 | [Usage](../components/slider.md) |
| `Slider-06` | Slider with Input | `slider-input` | 144 | [Usage](../components/slider.md) |
| `Menu-01` | Basic Menu | `menu-basic` | 145 | [Usage](../components/menu.md) |
| `Menu-02` | Grouped Menu | `menu-grouped` | 146 | [Usage](../components/menu.md) |
| `Menu-03` | Hover Menu | `menu-hover` | 147 | [Usage](../components/menu.md) |
| `Menu-04` | Menu Placement | `menu-placement` | 148 | [Usage](../components/menu.md) |
| `Menu-05` | Custom Menu Highlights | `menu-style` | 149 | [Usage](../components/menu.md) |
| `Menu-06` | Scrollable Menu | `menu-scroll` | 150 | [Usage](../components/menu.md) |
| `Menu-07` | Menu Decorations | `menu-decoration` | 151 | [Usage](../components/menu.md) |
| `Menu-08` | Nested Menu | `menu-submenu` | 152 | [Usage](../components/menu.md) |
| `ActionMenu-03` | Session Action Menu | `menu-session` | 153 | [Usage](../components/menu.md) |
| `WorktreeActionMenu-01` | Worktree Menu | `menu-worktree` | 797 | [Usage](../components/project-navigation.md#worktree-and-git-action-menu) |
| `ContextMenu-01` | Context Menu | `menu-context` | 154 | [Usage](../components/menu.md) |
| `ActionMenu-01` | Row Action Menu | `menu-session-context` | 155 | [Usage](../components/menu.md) |
| `MenuBar-01` | Basic Menu Bar | `menubar-basic` | 156 | [Usage](../components/menubar.md) |
| `MenuBar-02` | Nested Menu Bar | `menubar-submenu` | 157 | [Usage](../components/menubar.md) |
| `MenuBar-03` | Icon Menu Bar | `menubar-icons` | 158 | [Usage](../components/menubar.md) |
| `MenuBar-04` | Stateful Menu Bar | `menubar-checks` | 159 | [Usage](../components/menubar.md) |
| `Link-01` | Basic Link | `link-basic` | 160 | [Usage](../components/link.md) |
| `Link-02` | Inline Link | `link-inline` | 161 | [Usage](../components/link.md) |
| `Link-03` | Icon and External Link | `link-icons` | 162 | [Usage](../components/link.md) |
| `Breadcrumb-01` | Basic Breadcrumb | `breadcrumb-basic` | 163 | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-02` | Custom Separator Breadcrumb | `breadcrumb-separator` | 164 | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-03` | Icon Breadcrumb | `breadcrumb-icons` | 165 | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-04` | Dropdown Breadcrumb | `breadcrumb-dropdown` | 166 | [Usage](../components/breadcrumb.md) |
| `Breadcrumb-05` | Collapsed Breadcrumb | `breadcrumb-collapsed` | 167 | [Usage](../components/breadcrumb.md) |
| `Tabs-01` | Basic Tabs | `tabs-basic` | 168 | [Usage](../components/tabs.md) |
| `Tabs-02` | Closable Tabs | `tabs-closable` | 171 | [Usage](../components/tabs.md) |
| `Stepper-01` | Horizontal Stepper | `stepper-basic` | 174 | [Usage](../components/stepper.md) |
| `Stepper-02` | Icon Stepper | `stepper-icons` | 175 | [Usage](../components/stepper.md) |
| `Stepper-03` | Alternative Label Stepper | `stepper-below` | 176 | [Usage](../components/stepper.md) |
| `Stepper-04` | Vertical Stepper | `stepper-vertical` | 177 | [Usage](../components/stepper.md) |
| `Stepper-05` | Error Stepper | `stepper-error` | 178 | [Usage](../components/stepper.md) |
| `Stepper-06` | Selectable Stepper | `stepper-selectable` | 179 | [Usage](../components/stepper.md) |
| `Stepper-07` | Dot Stepper | `stepper-dots` | 180 | [Usage](../components/stepper.md) |
| `Checklist-02` | Live Task Plan | `task-plan-updates` | 181 | [Usage](../components/stepper.md) |
| `Sidebar-03` | Nested Tree Sidebar | `navigation-nested` | 182 | [Usage](../components/sidebar.md) |
| `Sidebar-04` | Accordion Sidebar | `navigation-accordion` | 183 | [Usage](../components/sidebar.md) |
| `Sidebar-05` | Decorated Sidebar | `navigation-decorated` | 184 | [Usage](../components/sidebar.md) |
| `Sidebar-06` | Scrollable Sidebar | `navigation-scroll` | 185 | [Usage](../components/sidebar.md) |
| `Tag-01` | Basic and Link Tag | `tag-basic` | 187 | [Usage](../components/tag.md) |
| `Tag-02` | Closable Tag | `tag-closable` | 188 | [Usage](../components/tag.md) |
| `Tag-03` | Status and Animated Tag | `tag-status` | 189 | [Usage](../components/tag.md) |
| `Tag-04` | Icon and Colored Tag | `tag-color` | 190 | [Usage](../components/tag.md) |
| `Tag-05` | Checkable Tag | `tag-checkable` | 191 | [Usage](../components/tag.md) |
| `Tag-06` | Dynamic Editable Tags | `tag-editable` | 192 | [Usage](../components/tag.md) |
| `Badge-01` | Count and Overflow Badge | `badge-basic` | 193 | [Usage](../components/badge.md) |
| `Badge-02` | Dot Notification Badge | `badge-dot` | 194 | [Usage](../components/badge.md) |
| `Badge-03` | Badge Visibility and Zero | `badge-visibility` | 195 | [Usage](../components/badge.md) |
| `Badge-04` | Colored Badge | `badge-color` | 196 | [Usage](../components/badge.md) |
| `Badge-05` | Presence Badge | `badge-presence` | 197 | [Usage](../components/badge.md) |
| `Badge-06` | Menu and Sidebar Badges | `badge-navigation` | 198 | [Usage](../components/badge.md) |
| `HoldButton-01` | Hold to Archive Button | `button-hold-archive` | 199 | [Usage](../components/button.md) |
| `HoldButton-02` | Hold to Delete Button | `button-hold-delete` | 200 | [Usage](../components/button.md) |
| `HoldButton-03` | Custom Hold Duration Button | `button-hold-duration` | 201 | [Usage](../components/button.md) |
| `ActionMenu-02` | Hold-to-Confirm Action Menu | `menu-session-hold` | 202 | [Usage](../components/menu.md) |
| `Notification-01` | Basic Notification | `notification-basic` | 203 | [Usage](../components/notification.md) |
| `Notification-02` | Status Notification | `notification-status` | 204 | [Usage](../components/notification.md) |
| `Notification-03` | Actionable Notification | `notification-actions` | 205 | [Usage](../components/notification.md) |
| `Notification-04` | Updated Notification | `notification-update` | 206 | [Usage](../components/notification.md) |
| `Notification-05` | Stacked Notifications | `notification-stack` | 207 | [Usage](../components/notification.md) |
| `Notification-06` | Countdown Notification | `notification-progress` | 208 | [Usage](../components/notification.md) |
| `Working-03` | Codex Sheen Dot | `working-codex` | 209 | [Usage](../components/working-bar.md) |
| `Working-04` | Kimi Moon Phases | `working-kimi` | 210 | [Usage](../components/working-bar.md) |
| `Working-05` | Claude Starburst | `working-claude` | 211 | [Usage](../components/working-bar.md) |
| `Working-06` | Gemini Color Dots | `working-gemini` | 212 | [Usage](../components/working-bar.md) |
| `Working-02` | Working Lifecycle | `working-lifecycle` | 214 | [Usage](../components/working-bar.md) |
| `Descriptions-01` | Basic Descriptions | `descriptions-basic` | 215 | [Usage](../components/descriptions.md) |
| `Descriptions-02` | Compact Descriptions | `descriptions-compact` | 216 | [Usage](../components/descriptions.md) |
| `Descriptions-03` | Bordered Descriptions | `descriptions-bordered` | 217 | [Usage](../components/descriptions.md) |
| `Descriptions-05` | Responsive Descriptions | `descriptions-flow` | 218 | [Usage](../components/descriptions.md) |
| `Descriptions-06` | Vertical Descriptions | `descriptions-vertical` | 219 | [Usage](../components/descriptions.md) |
| `Descriptions-07` | Grouped Descriptions | `descriptions-grouped` | 220 | [Usage](../components/descriptions.md) |
| `Working-07` | Mila Five-Line Mark | `working-raster` | 221 | [Usage](../components/working-bar.md) |
| `Working-08` | Fluid Orb | `working-orb` | 222 | [Usage](../components/working-bar.md) |
| `Working-09` | Particle Orb | `working-particles` | 224 | [Usage](../components/working-bar.md) |
| `ParticleOrb-01` | Standalone Particle Orb | `particle-orb` | 225 | [Usage](../components/particle-orb.md) |
| `Working-10` | Particle Ring | `working-particle-ring` | 226 | [Usage](../components/working-bar.md) |
| `Working-11` | Round Metrics Footer | `working-round-metrics` | 802 | [Usage](../components/working-bar.md) |
| `ParticleRing-01` | Standalone Particle Ring | `particle-ring` | 227 | [Usage](../components/particle-ring.md) |
| `ContextMeter-03` | Advanced Context Window | `context-window-compaction` | 229 | [Usage](../components/context-window.md) |
| `ContextMeter-01` | Context Percent | `context-percent-standard` | 230 | [Usage](../components/context-percent.md) |
| `RadioCards-01` | Basic Radio Cards | `radio-cards-basic` | 231 | [Usage](../components/radio-cards.md) |
| `RadioCards-02` | Icon Radio Cards | `radio-cards-icons` | 232 | [Usage](../components/radio-cards.md) |
| `RadioCards-03` | Metadata Radio Cards | `radio-cards-meta` | 233 | [Usage](../components/radio-cards.md) |
| `RadioCards-04` | List Radio Cards | `radio-cards-list` | 234 | [Usage](../components/radio-cards.md) |
| `RadioCards-05` | Preview Radio Cards | `radio-cards-preview` | 235 | [Usage](../components/radio-cards.md) |
| `RadioCards-06` | Unavailable Radio Cards | `radio-cards-disabled` | 236 | [Usage](../components/radio-cards.md) |
| `Appearance-01` | Appearance Cards | `appearance-cards` | 237 | [Usage](../components/appearance.md) |
| `UsageMeter-01` | Basic Usage Meter | `usage-basic` | 238 | [Usage](../components/usage-meter.md) |
| `UsageMeter-02` | Segmented Usage Meter | `usage-segmented` | 239 | [Usage](../components/usage-meter.md) |
| `UsageMeter-03` | Compact Usage Meter | `usage-compact` | 240 | [Usage](../components/usage-meter.md) |
| `UsageMeter-04` | Near-Limit Usage Meter | `usage-near-limit` | 241 | [Usage](../components/usage-meter.md) |
| `UsageMeter-05` | Over-Limit Usage Meter | `usage-over-limit` | 242 | [Usage](../components/usage-meter.md) |
| `UsageMeter-06` | Unknown Usage Meter | `usage-unknown` | 243 | [Usage](../components/usage-meter.md) |
| `ContextMeter-02` | Context Usage Breakdown | `context-usage` | 244 | [Usage](../components/usage-meter.md) |
| `ExpandableCard-01` | Compact Information Card | `expandable-card-compact` | 245 | [Usage](../components/expandable-card.md) |
| `ExpandableCard-02` | Descriptive Information Card | `expandable-card-description` | 246 | [Usage](../components/expandable-card.md) |
| `ExpandableCard-03` | Updating Summary Card | `expandable-card-updates` | 247 | [Usage](../components/expandable-card.md) |
| `ExpandableCard-04` | Independent Card Actions | `expandable-card-actions` | 248 | [Usage](../components/expandable-card.md) |
| `ExpandableCard-05` | Morphing Information Card | `expandable-card-morph` | 249 | [Usage](../components/expandable-card.md) |
| `Working-01` | Working State Definitions | `working-state-definitions` | 250 | [Usage](../components/working-state.md) |
| `Session-01` | Session Status | `session-status-standard` | 251 | [Usage](../components/session-status.md) |
| `Button-10` | Icon Copy Button | `button-copy-icon` | 252 | [Usage](../components/button.md) |
| `Button-11` | Copy Button with Text | `button-copy-text` | 253 | [Usage](../components/button.md) |
| `Button-12` | Expanding Icon Button | `button-expand` | 254 | [Usage](../components/button.md) |
| `Slider-07` | Elastic Segmented Slider | `slider-elastic` | 255 | [Usage](../components/slider.md) |
| `Slider-08` | Slim Elastic Segmented Slider | `slider-elastic-slim` | 256 | [Usage](../components/slider.md) |
| `Segmented-01` | Text Segmented | `segmented-basic` | 257 | [Usage](../components/segmented.md) |
| `Segmented-02` | Icon and Text Segmented | `segmented-icons` | 258 | [Usage](../components/segmented.md) |
| `Segmented-03` | Icon Only Segmented | `segmented-icon-only` | 259 | [Usage](../components/segmented.md) |
| `Segmented-04` | Block Segmented | `segmented-block` | 260 | [Usage](../components/segmented.md) |
| `Segmented-05` | Segmented Sizes | `segmented-sizes` | 261 | [Usage](../components/segmented.md) |
| `Segmented-06` | Round Segmented | `segmented-round` | 262 | [Usage](../components/segmented.md) |
| `Segmented-07` | Vertical Segmented | `segmented-vertical` | 263 | [Usage](../components/segmented.md) |
| `Split-01` | Horizontal Split | `resizable-horizontal` | 264 | [Usage](../components/split.md) |
| `Split-02` | Vertical Split | `resizable-vertical` | 265 | [Usage](../components/split.md) |
| `Split-03` | Proportional Split | `resizable-percent` | 266 | [Usage](../components/split.md) |
| `Split-04` | Three Pane Split | `resizable-three` | 267 | [Usage](../components/split.md) |
| `Split-05` | Nested Split | `resizable-nested` | 268 | [Usage](../components/split.md) |
| `Split-06` | Retained Collapsible Split | `resizable-restore` | 269 | [Usage](../components/split.md) |
| `ShellLayout-01` | Windows Shell Layout | `shell-layout` | 270 | [Usage](../components/shell-layout.md) |
| `Calendar-01` | Single Day Calendar | `calendar-single` | 271 | [Usage](../components/calendar.md) |
| `Calendar-02` | Multiple Dates Calendar | `calendar-multiple` | 272 | [Usage](../components/calendar.md) |
| `Calendar-03` | Date Range Calendar | `calendar-range` | 273 | [Usage](../components/calendar.md) |
| `DatePicker-01` | Basic Date Picker | `date-picker-basic` | 274 | [Usage](../components/calendar.md) |
| `DatePicker-02` | Clearable Date Picker | `date-picker-clear` | 275 | [Usage](../components/calendar.md) |
| `DatePicker-03` | Constrained Date Picker | `date-picker-disabled` | 276 | [Usage](../components/calendar.md) |
| `DatePicker-04` | Confirmed Date Picker | `date-picker-confirm` | 277 | [Usage](../components/calendar.md) |
| `DatePicker-05` | Week Picker | `date-picker-week` | 278 | [Usage](../components/calendar.md) |
| `DatePicker-06` | Month Picker | `date-picker-month` | 279 | [Usage](../components/calendar.md) |
| `DatePicker-07` | Quarter Picker | `date-picker-quarter` | 280 | [Usage](../components/calendar.md) |
| `DatePicker-08` | Year Picker | `date-picker-year` | 281 | [Usage](../components/calendar.md) |
| `DateRangePicker-01` | Two Month Range Picker | `date-range-basic` | 282 | [Usage](../components/calendar.md) |
| `DateRangePicker-02` | Preset Range Picker | `date-range-presets` | 283 | [Usage](../components/calendar.md) |
| `DateRangePicker-03` | Limited Range Picker | `date-range-limits` | 284 | [Usage](../components/calendar.md) |
| `LineChart-01` | Basic Line Chart | `line-basic` | 285 | [Usage](../components/line-chart.md) |
| `LineChart-02` | Smooth Line Chart | `line-smooth` | 286 | [Usage](../components/line-chart.md) |
| `LineChart-03` | Multi-Series Line Chart | `line-multiple` | 287 | [Usage](../components/line-chart.md) |
| `LineChart-04` | Step Line Chart | `line-step` | 288 | [Usage](../components/line-chart.md) |
| `LineChart-05` | Threshold Line Chart | `line-threshold` | 289 | [Usage](../components/line-chart.md) |
| `LineChart-06` | Live Line Chart | `line-live` | 290 | [Usage](../components/line-chart.md) |
| `AreaChart-01` | Basic Area Chart | `area-basic` | 291 | [Usage](../components/area-chart.md) |
| `AreaChart-02` | Gradient Area Chart | `area-gradient` | 292 | [Usage](../components/area-chart.md) |
| `AreaChart-03` | Overlaid Area Chart | `area-overlay` | 293 | [Usage](../components/area-chart.md) |
| `AreaChart-04` | Stacked Area Chart | `area-stacked` | 294 | [Usage](../components/area-chart.md) |
| `AreaChart-05` | 100% Stacked Area Chart | `area-normalized` | 295 | [Usage](../components/area-chart.md) |
| `BarChart-01` | Basic Bar Chart | `bar-basic` | 296 | [Usage](../components/bar-chart.md) |
| `BarChart-02` | Horizontal Ranking Chart | `bar-ranking` | 297 | [Usage](../components/bar-chart.md) |
| `BarChart-03` | Grouped Bar Chart | `bar-grouped` | 298 | [Usage](../components/bar-chart.md) |
| `BarChart-04` | Stacked Bar Chart | `bar-stacked` | 299 | [Usage](../components/bar-chart.md) |
| `BarChart-05` | 100% Stacked Bar Chart | `bar-normalized` | 300 | [Usage](../components/bar-chart.md) |
| `BarChart-06` | Diverging Bar Chart | `bar-diverging` | 301 | [Usage](../components/bar-chart.md) |
| `BarChart-07` | Target Bar Chart | `bar-target` | 302 | [Usage](../components/bar-chart.md) |
| `PieChart-01` | Basic Pie Chart | `pie-basic` | 303 | [Usage](../components/pie-chart.md) |
| `PieChart-02` | Donut Chart | `pie-donut` | 304 | [Usage](../components/pie-chart.md) |
| `PieChart-03` | Metric Donut Chart | `pie-metric` | 305 | [Usage](../components/pie-chart.md) |
| `PieChart-04` | Linked Category Chart | `pie-linked` | 306 | [Usage](../components/pie-chart.md) |
| `FileTree-02` | Basic File Tree | `file-tree-basic` | 307 | [Usage](../components/file-tree.md) |
| `FileTree-03` | Multiple Selection File Tree | `file-tree-multiple` | 308 | [Usage](../components/file-tree.md) |
| `FileTree-04` | Lazy File Tree | `file-tree-loading` | 309 | [Usage](../components/file-tree.md) |
| `FileTree-05` | Searchable File Tree | `file-tree-search` | 310 | [Usage](../components/file-tree.md) |
| `FileTree-06` | File Status Tree | `file-tree-status` | 311 | [Usage](../components/file-tree.md) |
| `FileTree-07` | File Action Tree | `file-tree-actions` | 312 | [Usage](../components/file-tree.md) |
| `FileTree-08` | Compact File Tree | `file-tree-compact` | 313 | [Usage](../components/file-tree.md) |
| `FileTree-09` | Large File Tree | `file-tree-large` | 314 | [Usage](../components/file-tree.md) |
| `FileTree-10` | Explorer File Tree | `file-tree-explorer` | 315 | [Usage](../components/file-tree.md) |
| `CodeBlock-01` | Basic Code Block | `code-block-basic` | 316 | [Usage](../components/code-block.md) |
| `CodeBlock-02` | Numbered Code Block | `code-block-numbers` | 317 | [Usage](../components/code-block.md) |
| `CodeBlock-03` | Wrapping Code Block | `code-block-wrap` | 318 | [Usage](../components/code-block.md) |
| `CodeBlock-04` | Collapsible Code Block | `code-block-collapse` | 319 | [Usage](../components/code-block.md) |
| `CodeBlock-05` | Code Block Languages | `code-block-languages` | 320 | [Usage](../components/code-block.md) |
| `CodeBlock-06` | Code Block Toolbar | `code-block-toolbar` | 321 | [Usage](../components/code-block.md) |
| `CodeBlock-07` | Highlighted Code Lines | `code-block-highlight` | 322 | [Usage](../components/code-block.md) |
| `CodeBlock-08` | Updating Code Block | `code-block-updates` | 323 | [Usage](../components/code-block.md) |
| `CodeBlock-09` | Large Code Block | `code-block-large` | 324 | [Usage](../components/code-block.md) |
| `CodeBlock-10` | Code Block Themes | `code-block-themes` | 325 | [Usage](../components/code-block.md) |
| `CodeBlock-11` | Code Theme Comparison | `code-block-theme-comparison` | 326 | [Usage](../components/code-block.md) |
| `CodeEditor-01` | Basic Code Editor | `code-editor-basic` | 327 | [Usage](../components/code-editor.md) |
| `CodeEditor-02` | Read-Only Code Editor | `code-editor-readonly` | 328 | [Usage](../components/code-editor.md) |
| `CodeEditor-03` | Wrapping Code Editor | `code-editor-wrap` | 329 | [Usage](../components/code-editor.md) |
| `CodeEditor-04` | Code Editor Gutter | `code-editor-gutter` | 330 | [Usage](../components/code-editor.md) |
| `CodeEditor-05` | Editor Find and Replace | `code-editor-find` | 331 | [Usage](../components/code-editor.md) |
| `CodeEditor-06` | Multi-Cursor Code Editor | `code-editor-cursors` | 332 | [Usage](../components/code-editor.md) |
| `CodeEditor-07` | Folding Code Editor | `code-editor-folding` | 333 | [Usage](../components/code-editor.md) |
| `CodeEditor-09` | Editor Syntax and Themes | `code-editor-themes` | 334 | [Usage](../components/code-editor.md) |
| `CodeEditor-10` | Tabbed Code Documents | `code-editor-documents` | 335 | [Usage](../components/code-editor.md) |
| `CodeEditor-11` | Shared Code Buffer | `code-editor-shared` | 336 | [Usage](../components/code-editor.md) |
| `CodeEditor-12` | Versioned Code Save | `code-editor-save` | 337 | [Usage](../components/code-editor.md) |
| `CodeEditor-13` | Large Code Editor | `code-editor-large` | 338 | [Usage](../components/code-editor.md) |
| `CodeEditor-08` | Custom Code Completions | `code-editor-services` | 339 | [Usage](../components/code-editor.md) |
| `DiffViewer-01` | Split Diff Viewer | `diff-viewer-split` | 340 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-02` | Unified Diff Viewer | `diff-viewer-unified` | 341 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-03` | Intraline Diff Viewer | `diff-viewer-inline` | 342 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-04` | Collapsible Diff Context | `diff-viewer-context` | 343 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-05` | Wrapping Diff Viewer | `diff-viewer-wrap` | 344 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-06` | Editable Diff Viewer | `diff-viewer-editable` | 345 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-07` | Diff Hunk Actions | `diff-viewer-actions` | 346 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-08` | Diff Line Selection | `diff-viewer-selection` | 347 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-09` | Diff Review Annotations | `diff-viewer-annotations` | 348 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-10` | Diff Hunk Review Requests | `diff-viewer-host` | 349 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-11` | Shared Diff Document | `diff-viewer-shared` | 350 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-12` | Diff Viewer Themes | `diff-viewer-themes` | 351 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-13` | Partial Patch Viewer | `diff-viewer-patch` | 352 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-14` | Added and Deleted Files | `diff-viewer-files` | 353 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-15` | Equal and Empty Diff | `diff-viewer-equal` | 354 | [Usage](../components/diff-viewer.md) |
| `DiffViewer-16` | Large Diff Viewer | `diff-viewer-large` | 355 | [Usage](../components/diff-viewer.md) |
| `MarkdownReader-01` | Basic Markdown Reader | `markdown-reader-basic` | 356 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-02` | Markdown Inline Typography | `markdown-reader-inline` | 357 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-03` | Markdown Lists and Tasks | `markdown-reader-lists` | 358 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-04` | Markdown Quotes and Alerts | `markdown-reader-quotes` | 359 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-05` | Markdown Tables | `markdown-reader-tables` | 360 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-06` | Markdown Links and Anchors | `markdown-reader-links` | 361 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-07` | Markdown Code Fences | `markdown-reader-code` | 362 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-08` | Markdown Code Wrapping | `markdown-reader-wrap` | 363 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-09` | Markdown Themes and Density | `markdown-reader-themes` | 364 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-10` | Markdown Preview and Source | `markdown-reader-source` | 365 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-11` | Markdown Media and Fallbacks | `markdown-reader-fallbacks` | 366 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-12` | Long Markdown Document | `markdown-reader-document` | 367 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-15` | Streaming Markdown Reply | `markdown-stream-reply` | 368 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-16` | Incomplete Markdown Syntax | `markdown-stream-incomplete` | 369 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-17` | Selection During Markdown Stream | `markdown-stream-selection` | 370 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-18` | Markdown Messages and Following | `markdown-stream-messages` | 371 | [Usage](../components/markdown-reader.md) |
| `Gauge-01` | Full Ring Gauge | `gauge-basic` | 372 | [Usage](../components/gauge.md) |
| `Gauge-02` | Threshold Gauge | `gauge-threshold` | 373 | [Usage](../components/gauge.md) |
| `Gauge-03` | Custom Range Gauge | `gauge-range` | 374 | [Usage](../components/gauge.md) |
| `Gauge-04` | Compact Gauge | `gauge-compact` | 375 | [Usage](../components/gauge.md) |
| `Gauge-05` | Unavailable Gauge | `gauge-unavailable` | 376 | [Usage](../components/gauge.md) |
| `ActivityHeatmap-01` | Annual Activity Heatmap | `heatmap-year` | 378 | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-02` | Annual Token Heatmap | `heatmap-tokens` | 379 | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-03` | Heatmap Level Highlight | `heatmap-levels` | 380 | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-04` | Custom Color Heatmap | `heatmap-colors` | 381 | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-05` | Quarter Activity Heatmap | `heatmap-quarter` | 382 | [Usage](../components/activity-heatmap.md) |
| `ActivityHeatmap-06` | Heatmap Data States | `heatmap-states` | 383 | [Usage](../components/activity-heatmap.md) |
| `ActivityTerrain-01` | Weekly Activity Terrain | `terrain-week` | 384 | [Usage](../components/activity-terrain.md) |
| `ActivityTerrain-02` | Weekly Token Terrain | `terrain-tokens` | 385 | [Usage](../components/activity-terrain.md) |
| `ActivityTerrain-03` | Top View Activity Terrain | `terrain-top` | 386 | [Usage](../components/activity-terrain.md) |
| `ActivityTerrain-04` | Terrain Data States | `terrain-states` | 387 | [Usage](../components/activity-terrain.md) |
| `Table-01` | Sortable Data Table | `table-sortable` | 388 | [Usage](../components/table.md) |
| `TreeTable-01` | Hierarchical Resource Table | `tree-table-basic` | 389 | [Usage](../components/tree-table.md) |
| `TreeTable-02` | Cascading Selection Tree Table | `tree-table-selection` | 390 | [Usage](../components/tree-table.md) |
| `TreeTable-03` | Lazy Loading Tree Table | `tree-table-lazy` | 391 | [Usage](../components/tree-table.md) |
| `SpeechBubble-01` | User Speech Bubble | `speech-bubble-user` | 392 | [Usage](../components/speech-bubble.md) |
| `SpeechBubble-02` | Speech Bubble Placement | `speech-bubble-placement` | 393 | [Usage](../components/speech-bubble.md) |
| `SpeechBubble-03` | Long Speech Bubble | `speech-bubble-long` | 394 | [Usage](../components/speech-bubble.md) |
| `Timer-01` | Basic Timer | `timer-basic` | 395 | [Usage](../components/timer.md) |
| `Timer-02` | Timer Appearance | `timer-appearance` | 396 | [Usage](../components/timer.md) |
| `Timer-03` | Timer Sizes | `timer-sizes` | 397 | [Usage](../components/timer.md) |
| `Timer-04` | Timer Formats | `timer-formats` | 398 | [Usage](../components/timer.md) |
| `Timer-05` | Timer States | `timer-states` | 399 | [Usage](../components/timer.md) |
| `Timer-06` | Countdown Timer | `timer-countdown` | 400 | [Usage](../components/timer.md) |
| `Timer-07` | Timer with Controls | `timer-controls` | 401 | [Usage](../components/timer.md) |
| `Skeleton-01` | Paragraph Skeleton | `skeleton-paragraph` | 402 | [Usage](../components/skeleton.md) |
| `Skeleton-02` | Skeleton Shapes | `skeleton-shapes` | 403 | [Usage](../components/skeleton.md) |
| `Skeleton-03` | Shimmer Skeleton | `skeleton-shimmer` | 404 | [Usage](../components/skeleton.md) |
| `Skeleton-04` | Avatar List Skeleton | `skeleton-list` | 405 | [Usage](../components/skeleton.md) |
| `Skeleton-05` | Media Card Skeleton | `skeleton-card` | 406 | [Usage](../components/skeleton.md) |
| `Skeleton-06` | Table Skeleton | `skeleton-table` | 407 | [Usage](../components/skeleton.md) |
| `Skeleton-07` | Article Skeleton | `skeleton-article` | 408 | [Usage](../components/skeleton.md) |
| `Skeleton-08` | Skeleton Content Replacement | `skeleton-replacement` | 409 | [Usage](../components/skeleton.md) |
| `UndoButton-01` | Undo Icon Button | `button-undo-icon` | 410 | [Usage](../components/button.md) |
| `UndoButton-02` | Undo Button with Text | `button-undo-text` | 411 | [Usage](../components/button.md) |
| `UndoButton-03` | Undo Archive Row | `button-undo-row` | 412 | [Usage](../components/button.md) |
| `Spoiler-01` | Grain Spoiler Text | `spoiler-grain` | 413 | [Usage](../components/spoiler.md) |
| `Spoiler-02` | Frosted Blur Spoiler Text | `spoiler-veil` | 414 | [Usage](../components/spoiler.md) |
| `Dialog-01` | Basic Dialog | `dialog-basic` | 415 | [Usage](../components/dialog.md) |
| `Dialog-02` | Icon Dialog | `dialog-icon` | 416 | [Usage](../components/dialog.md) |
| `Dialog-03` | Form Dialog | `dialog-form` | 417 | [Usage](../components/dialog.md) |
| `Dialog-04` | Scrollable Dialog | `dialog-scroll` | 418 | [Usage](../components/dialog.md) |
| `Dialog-05` | Confirmation Dialog | `dialog-confirmation` | 419 | [Usage](../components/dialog.md) |
| `Dialog-06` | Nested Dialog | `dialog-nested` | 420 | [Usage](../components/dialog.md) |
| `Sidebar-07` | Connected Sidebar | `sidebar-collapsible` | 421 | [Usage](../components/sidebar.md) |
| `Sidebar-08` | Arrowless Connected Sidebar | `sidebar-arrowless` | 422 | [Usage](../components/sidebar.md) |
| `Sidebar-10` | Project & Session Navigation | `project-session-navigation` | 423 | [Usage](../components/project-navigation.md) |
| `Select-11` | Tree Select | `select-tree` | 424 | [Usage](../components/picker.md) |
| `Select-12` | Tree Multiple Select | `select-tree-multiple` | 425 | [Usage](../components/picker.md) |
| `Select-13` | Cascade Tree Select | `select-tree-cascade` | 426 | [Usage](../components/picker.md) |
| `Sidebar-09` | Connected Icon Sidebar | `sidebar-icon-tree` | 429 | [Usage](../components/sidebar.md) |
| `Annotation-01` | Selection Text Annotation | `text-annotation-selection` | 430 | [Usage](../components/text-annotation.md) |
| `Annotation-02` | Embedded Text Annotation | `text-annotation-embedded` | 431 | [Usage](../components/text-annotation.md) |
| `Annotation-03` | Collected Text Annotations | `text-annotation-review` | 432 | [Usage](../components/text-annotation.md) |
| `Annotation-04` | Rich Text Annotations | `text-annotation-rich` | 433 | [Usage](../components/text-annotation.md) |
| `Annotation-05` | Overlapping Text Annotations | `text-annotation-overlap` | 434 | [Usage](../components/text-annotation.md) |
| `Annotation-06` | Version-Bound Text Annotations | `text-annotation-version` | 435 | [Usage](../components/text-annotation.md) |
| `TextDiff-01` | Word Text Diff | `text-diff-words` | 436 | [Usage](../components/text-diff.md) |
| `TextDiff-02` | Grapheme Text Diff | `text-diff-characters` | 437 | [Usage](../components/text-diff.md) |
| `TextDiff-03` | Paragraph Text Diff | `text-diff-paragraphs` | 438 | [Usage](../components/text-diff.md) |
| `TextDiff-04` | Whitespace Text Diff | `text-diff-whitespace` | 439 | [Usage](../components/text-diff.md) |
| `TextDiff-05` | Equal and Empty Text | `text-diff-empty` | 440 | [Usage](../components/text-diff.md) |
| `TextDiff-06` | Bounded Large Text Diff | `text-diff-large` | 441 | [Usage](../components/text-diff.md) |
| `InlineEdit-01` | Selection AI Inline Edit | `inline-edit-selection` | 442 | [Usage](../components/inline-edit.md) |
| `InlineEdit-02` | Embedded AI Inline Edit | `inline-edit-embedded` | 443 | [Usage](../components/inline-edit.md) |
| `InlineEdit-03` | Streaming AI Inline Edit | `inline-edit-stream` | 444 | [Usage](../components/inline-edit.md) |
| `InlineEdit-04` | Review AI Inline Edit | `inline-edit-review` | 445 | [Usage](../components/inline-edit.md) |
| `InlineEdit-05` | Inline Edit Recovery | `inline-edit-error` | 446 | [Usage](../components/inline-edit.md) |
| `InlineEdit-06` | AI Inline Edit Deletion | `inline-edit-deletion` | 447 | [Usage](../components/inline-edit.md) |
| `Recorder-01` | Expanding Voice Recorder | `recorder-expanding` | 448 | [Usage](../components/recorder.md) |
| `Recorder-02` | Sliding Voice Recorder | `recorder-sliding` | 449 | [Usage](../components/recorder.md) |
| `CommandPalette-01` | Command Palette | `command-palette` | 450 | [Usage](../components/command-palette.md) |
| `SearchResults-01` | Search Results | `search-results` | 451 | [Usage](../components/search-results.md) |
| `Tabs-03` | Draggable Tabs | `tabs-draggable` | 452 | [Usage](../components/tabs.md) |
| `ColorPicker-01` | Color Picker | `color-picker` | 453 | [Usage](../components/color-picker.md) |
| `Dropzone-01` | Upload File Dropzone | `file-dropzone-upload` | 454 | [Usage](../components/file-dropzone.md) |
| `Dropzone-02` | Collapsing File Dropzone | `file-dropzone-folding` | 455 | [Usage](../components/file-dropzone.md) |
| `DateReel-01` | Schedule Date Reel | `date-reel-schedule` | 456 | [Usage](../components/date-reel.md) |
| `DateReel-02` | Calendar Date-Time Reel | `date-reel-calendar` | 457 | [Usage](../components/date-reel.md) |
| `DateReel-03` | Date-Time Wheel Picker | `date-reel-picker` | 458 | [Usage](../components/date-reel.md) |
| `TagInput-01` | Free Tag Input | `tag-input` | 459 | [Usage](../components/tag-input.md) |
| `Table-02` | Column Visibility Table | `table-columns` | 460 | [Usage](../components/table.md#column-visibility) |
| `TagInput-02` | Tag Suggestions | `tag-input-suggestions` | 461 | [Usage](../components/tag-input.md) |
| `IconPicker-01` | Icon Picker | `icon-picker` | 462 | [Usage](../components/icon-picker.md) |
| `DateReel-04` | Time Reel Picker | `date-reel-time` | 468 | [Usage](../components/date-reel.md) |
| `TableOfContents-01` | Article Table of Contents | `table-of-contents` | 470 | [Usage](../components/table-of-contents.md) |
| `CapacityBar-01` | Capacity Bar | `capacity-bar` | 480 | [Usage](../components/usage-meter.md) |
| `ReadingRow-01` | Aligned Reading Rows | `reading-rows` | 481 | [Usage](../components/usage-meter.md) |
| `ReadingRow-03` | Cycle Meter | `cycle-readings` | 482 | [Usage](../components/usage-meter.md) |
| `List-01` | Compact Information List | `information-list` | 500 | [Usage](../components/list.md) |
| `List-02` | Information List Actions | `information-list-actions` | 501 | [Usage](../components/list.md) |
| `List-03` | Expandable Information List | `information-list-window` | 502 | [Usage](../components/list.md) |
| `List-04` | Compact Timeline | `information-timeline` | 503 | [Usage](../components/list.md) |
| `ExpandableCard-06` | Flat Information Section | `expandable-card-flat` | 520 | [Usage](../components/expandable-card.md) |
| `ExpandableCard-07` | Stacked Information Sections | `expandable-card-flat-stack` | 521 | [Usage](../components/expandable-card.md) |
| `Descriptions-08` | Compact Icon Descriptions | `descriptions-icons` | 540 | [Usage](../components/descriptions.md) |
| `Descriptions-09` | Interactive Description Values | `descriptions-interactive` | 541 | [Usage](../components/descriptions.md) |
| `Select-09` | Minimal Select | `select-minimal` | 542 | [Usage](../components/picker.md) |
| `Select-10` | Minimal Searchable Select | `select-minimal-search` | 543 | [Usage](../components/picker.md) |
| `Descriptions-04` | Compact Bordered Descriptions | `descriptions-compact-bordered` | 544 | [Usage](../components/descriptions.md) |
| `DiffStats-01` | Exact Change Statistics | `inline-stats-numbers` | 560 | [Usage](../components/diff-statistics.md) |
| `DiffStats-02` | Five-Cell Change Overview | `inline-stats-bar` | 561 | [Usage](../components/diff-statistics.md) |
| `DiffStats-03` | Compact Change Statistics | `inline-stats-compact` | 562 | [Usage](../components/diff-statistics.md) |
| `RelativeTime-01` | Relative Event Time | `inline-relative-time` | 563 | [Usage](../components/relative-time.md) |
| `RelativeTime-02` | Relative Time Boundaries | `inline-relative-boundaries` | 564 | [Usage](../components/relative-time.md) |
| `ThreadPanel-01` | Thread Info | `thread-info` | 580 | [Usage](../components/thread-info.md) |
| `Sparkline-01` | Metric Sparkline | `sparkline-metric` | 581 | [Usage](../components/sparkline.md) |
| `Sparkline-02` | Inline Row Sparkline | `sparkline-inline` | 582 | [Usage](../components/sparkline.md) |
| `Sparkline-03` | Bar Sparkline | `sparkline-bar` | 583 | [Usage](../components/sparkline.md) |
| `EditableText-01` | Editable Names | `editable-text-name` | 590 | [Usage](../components/editable-text.md) |
| `EditableText-02` | Editable Description | `editable-text-description` | 591 | [Usage](../components/editable-text.md) |
| `ReorderList-01` | Priority Reorderable List | `reorderable-list-priority` | 600 | [Usage](../components/reorderable-list.md) |
| `ReorderList-02` | Actionable Reorderable List | `reorderable-list-actions` | 601 | [Usage](../components/reorderable-list.md) |
| `ShortcutKeys-01` | Shortcut Keycaps | `shortcut-keys` | 602 | [Usage](../components/shortcut-recorder.md) |
| `ShortcutRecorder-01` | Shortcut Recorder | `shortcut-recorder` | 603 | [Usage](../components/shortcut-recorder.md) |
| `ShortcutRecorder-02` | Scoped Shortcut Rows | `shortcut-recorder-conflict` | 604 | [Usage](../components/shortcut-recorder.md) |
| `Keybindings-01` | Keybindings Settings | `keybindings-settings` | 605 | [Usage](../components/keybindings-settings.md) |
| `ReorderList-03` | Compact Reorderable List | `reorderable-list-compact` | 606 | [Usage](../components/reorderable-list.md) |
| `ReorderList-04` | Grouped Reorderable List | `reorderable-list-groups` | 607 | [Usage](../components/reorderable-list.md) |
| `ReorderList-05` | Visibility Groups | `reorderable-list-visibility` | 608 | [Usage](../components/reorderable-list.md) |
| `Filter-01` | Condition Filter | `condition-filter` | 610 | [Usage](../components/filter.md) |
| `Filter-02` | Sidebar Condition Filter | `condition-filter-sidebar` | 611 | [Usage](../components/filter.md) |
| `Filter-03` | Cascading Condition Filter | `condition-filter-cascading` | 612 | [Usage](../components/filter.md) |
| `MarkdownReader-13` | Find in Markdown Document | `markdown-reader-find` | 613 | [Usage](../components/markdown-reader.md) |
| `MarkdownReader-14` | Reading Focus Margin Rail | `markdown-focus-rail` | 801 | [Usage](../components/markdown-reader.md) |
| `ToggleGroup-01` | Formatting Toggle Group | `toggle-group-formatting` | 615 | [Usage](../components/toggle-group.md) |
| `ToggleGroup-02` | Labeled Icon Toggle Group | `toggle-group-labels` | 616 | [Usage](../components/toggle-group.md) |
| `ToggleGroup-03` | Toggle Group Sizes | `toggle-group-sizes` | 617 | [Usage](../components/toggle-group.md) |
| `HoverCard-01` | Inline Reference Hover Card | `hover-card-inline` | 620 | [Usage](../components/hover-card.md) |
| `HoverCard-02` | Scoped List Hover Card | `hover-card-handoff` | 621 | [Usage](../components/hover-card.md) |
| `HoverCard-03` | Scrollable Hover Card | `hover-card-placement` | 622 | [Usage](../components/hover-card.md) |
| `Drawer-01` | Right Drawer | `drawer-right` | 623 | [Usage](../components/drawer.md) |
| `Drawer-02` | Left Drawer | `drawer-left` | 624 | [Usage](../components/drawer.md) |
| `Pagination-01` | Page Number Pagination | `pagination-pages` | 630 | [Usage](../components/pagination.md) |
| `Pagination-02` | Load More Pagination | `pagination-load-more` | 631 | [Usage](../components/pagination.md) |
| `SpeechBubble-04` | Attachment Messages | `message-images-single` | 632 | [Usage](../components/speech-bubble.md) |
| `SpeechBubble-05` | Inline Tag Messages | `speech-bubble-inline-tags` | 800 | [Usage](../components/speech-bubble.md) |
| `Notification-07` | Collapsible Notification Stack | `notification-collapsible` | 640 | [Usage](../components/notification.md) |
| `ExpandableText-01` | Expandable Text | `expandable-text-0` | 650 | [Usage](../components/expandable-text.md) |
| `ExpandableText-02` | Compact Instructions | `expandable-text-1` | 651 | [Usage](../components/expandable-text.md) |
| `ExpandableText-03` | Multi-Paragraph Text | `expandable-text-2` | 652 | [Usage](../components/expandable-text.md) |
| `Toolbar-01` | Adaptive Action Toolbar | `toolbar-basic` | 700 | [Usage](../components/toolbar.md) |
| `Toolbar-02` | Compact Session Toolbar | `toolbar-session-strip` | 701 | [Usage](../components/toolbar.md) |
| `Toolbar-03` | Badged Overflow Toolbar | `toolbar-badges` | 702 | [Usage](../components/toolbar.md) |
| `Toolbar-04` | Pinned Submenu Toolbar | `toolbar-pinned` | 703 | [Usage](../components/toolbar.md) |
| `CheckboxCards-01` | Icon Checkbox Cards | `checkbox-cards-icons` | 704 | [Usage](../components/checkbox-cards.md) |
| `CheckboxCards-02` | Metadata Checkbox Cards | `checkbox-cards-meta` | 705 | [Usage](../components/checkbox-cards.md) |
| `CheckboxCards-03` | List Checkbox Cards | `checkbox-cards-list` | 706 | [Usage](../components/checkbox-cards.md) |
| `SelectionBar-01` | Selection Toolbar | `selection-toolbar` | 707 | [Usage](../components/selection-toolbar.md) |
| `NotificationCenter-01` | Notification Center | `notification-center` | 708 | [Usage](../components/notification-center.md) |
| `ImageViewer-01` | Standard Image Zoom | `image-viewer-standard` | 709 | [Usage](../components/image-viewer.md) |
| `ImageViewer-02` | Image Pan Bounds | `image-viewer-bounds` | 710 | [Usage](../components/image-viewer.md) |
| `TaskCard-01` | Sent Task Card | `taskcard-sent` | 720 | [Usage](../components/task-card.md) |
| `TaskCard-02` | Received Task Card | `taskcard-received` | 721 | [Usage](../components/task-card.md) |
| `Divider-01` | Single Line Divider | `divider-single` | 722 | [Usage](../components/divider.md) |
| `Divider-02` | Double Line Divider | `divider-double` | 723 | [Usage](../components/divider.md) |
| `Divider-03` | Filled Divider | `divider-filled` | 724 | [Usage](../components/divider.md) |
| `Divider-04` | Divider with Controls | `divider-content` | 725 | [Usage](../components/divider.md) |
| `Divider-05` | Event Divider | `divider-notice` | 726 | [Usage](../components/divider.md) |
| `Divider-06` | Inset Action Divider | `divider-inset-action` | 727 | [Usage](../components/divider.md) |
| `Todo-01` | AI Checklist Popover | `ai-todo-popover` | 730 | [Usage](../components/todo.md) |
| `Spinner-01` | Arc Glow Spinner | `spinner-arc` | 731 | [Usage](../components/spinner.md) |
| `Menu-11` | Descriptive Action Menu | `menu-descriptive` | 732 | [Usage](../components/menu.md) |
| `Menu-09` | Workspace Identity Menu | `menu-team` | 733 | [Usage](../components/menu.md) |
| `Menu-10` | Account Switcher Menu | `menu-account` | 734 | [Usage](../components/menu.md) |
| `SendButton-01` | Send and Stop Button | `send-button-standard` | 735 | [Usage](../components/send-button.md) |
| `MessageNav-01` | Wave Message Rail | `message-turn-rail` | 736 | [Usage](../components/message-navigation.md) |
| `MessageNav-02` | Message and Chapter Rail | `message-chapter-rail` | 737 | [Usage](../components/message-navigation.md) |
| `ProgressRing-01` | Segmented Progress Ring | `progress-ring` | 738 | [Usage](../components/progress-ring.md) |
| `PageTransition-01` | Page Transition | `page-transition` | 739 | [Usage](../components/page-transition.md) |
| `ExpandableCard-08` | Summary Strip Card | `expandable-card-summary-strip` | 740 | [Usage](../components/expandable-card.md) |
| `PixelButton-01` | Pixel Field Button | `button-pixel` | 741 | [Usage](../components/button.md) |
| `EnvEditor-01` | Environment Editor | `env-editor` | 742 | [Usage](../components/env-editor.md) |
| `Composer-01` | Composer Shell | `composer-shell` | 743 | [Usage](../components/composer.md) |
| `Composer-02` | Completion and Mentions | `composer-completion` | 744 | [Usage](../components/composer.md) |
| `Composer-03` | Attachments and Pasted Cards | `composer-attachments` | 745 | [Usage](../components/composer.md) |
| `Composer-04` | Toolbar & Model Selector | `composer-toolbar` | 746 | [Usage](../components/composer.md) |
| `ModelPicker-01` | Session Model Selector | `model-selector-session` | 747 | [Usage](../components/model-selector.md) |
| `ModelPicker-03` | Codex Ultra Reasoning Bar | `model-selector-codex-ultra` | 748 | [Usage](../components/model-selector.md) |
| `Composer-08` | AI Composer Settings | `composer-settings` | 749 | [Usage](../components/composer.md) |
| `ToolCall-02` | Tool Card Overview | `tool-call` | 750 | [Usage](../components/tool-call.md) |
| `ToolCall-01` | Tool Card States | `tool-call-states` | 751 | [Usage](../components/tool-call.md) |
| `ToolCall-04` | Tool Call Flow | `tool-call-story` | 752 | [Usage](../components/tool-call.md) |
| `ToolCall-03` | Execution Groups | `tool-call-groups` | 753 | [Usage](../components/tool-call.md) |
| `ToolCall-06` | Tool Execution Effects | `tool-call-effects` | 754 | [Usage](../components/tool-call.md) |
| `ToolCall-07` | Tool Card Appearance Settings | `tool-call-icon-colors` | 755 | [Usage](../components/tool-call.md) |
| `ToolCall-05` | Q&A Flow | `tool-call-question-story` | 756 | [Usage](../components/tool-call.md) |
| `FileTree-01` | File Tree Icons | `file-tree-icons` | 760 | [Usage](../components/file-tree.md) |
| `Settings-01` | Settings Sections and Rows | `settings-sections` | 761 | [Usage](../components/settings.md) |
| `Settings-02` | Sticky Settings Preview | `settings-subnav` | 762 | [Usage](../components/settings.md) |
| `Composer-05` | Composer Utility Rail | `composer-utility-rail` | 763 | [Usage](../components/composer.md) |
| `Composer-06` | Input Orchestration | `composer-orchestration` | 764 | [Usage](../components/composer.md) |
| `TaskMonitor-01` | Background Task Monitor | `task-monitor` | 765 | [Usage](../components/task-monitor.md) |
| `FloatingPanel-01` | Session Rename Panel | `floating-panel-rename` | 766 | [Usage](../components/floating-panel.md) |
| `FloatingPanel-02` | Quick Note Panel | `floating-panel-note` | 767 | [Usage](../components/floating-panel.md) |
| `FloatingPanel-03` | Composable Form Panel | `floating-panel-form` | 768 | [Usage](../components/floating-panel.md) |
| `Spoiler-03` | Pixel Spoiler Text | `spoiler-pixel` | 769 | [Usage](../components/spoiler.md) |
| `Composer-07` | Complete Composer | `composer-conversation` | 770 | [Usage](../components/composer.md) |
| `CapacityBar-02` | Slim Capacity Bar | `capacity-bar-slim` | 771 | [Usage](../components/usage-meter.md) |
| `ReadingRow-02` | Slim Aligned Reading Rows | `reading-rows-slim` | 772 | [Usage](../components/usage-meter.md) |
| `ReadingRow-04` | Slim Cycle Meter | `cycle-readings-slim` | 773 | [Usage](../components/usage-meter.md) |
| `ShortcutRecorder-03` | Compact Shortcut Rows | `shortcut-recorder-compact` | 774 | [Usage](../components/shortcut-recorder.md) |
| `DesignFoundation-02` | Semantic Color System | `foundation-color-system` | 775 | [Usage](../components/foundation.md) |
| `DesignFoundation-03` | Typography & Scales | `foundation-scales` | 776 | [Usage](../components/foundation.md) |
| `DesignFoundation-04` | States & Governance | `foundation-governance` | 777 | [Usage](../components/foundation.md) |
| `QuotaPool-01` | Corner Badge Quota Pool | `quota-pool-badge` | 778 | [Usage](../components/quota-pool.md) |
| `QuotaPool-02` | Submerged Logo Quota Pool | `quota-pool-submerged` | 779 | [Usage](../components/quota-pool.md) |
| `QuotaPool-03` | Quota Pool Rail & Popover | `quota-pool-rail` | 780 | [Usage](../components/quota-pool.md) |
| `QuotaPool-04` | Workbench Quota Settings | `quota-pool-workbench` | 781 | [Usage](../components/quota-pool.md) |
| `Recorder-03` | In-Place Voice Recorder | `recorder-inplace` | 782 | [Usage](../components/recorder.md) |
| `ModelPicker-02` | Basic Reasoning Bar | `model-selector-basic-reasoning` | 783 | [Usage](../components/model-selector.md) |
| `Table-03` | Value Bar Ranking Table | `table-value-bars` | 784 | [Usage](../components/table.md#value-bar-ranking) |
| `Motion-01` | Text Motion | `text-motion` | 785 | [Usage](../components/text-motion.md) |
| `PathPicker-01` | Path Browser and Dialog | `path-picker-dialog` | 786 | [Usage](../components/path-picker.md) |
| `PathPicker-02` | Inline Path Input | `path-picker-input` | 787 | [Usage](../components/path-picker.md) |
| `HelpTip-01` | Markdown Help Bubble | `help-tip-basic` | 788 | [Usage](../components/help-tip.md) |
| `HelpTip-02` | Grouped Shortcut Bubble | `help-tip-shortcuts` | 789 | [Usage](../components/help-tip.md) |
| `HelpTip-03` | Custom Legend Bubble | `help-tip-sections` | 790 | [Usage](../components/help-tip.md) |
| `Tag-07` | Animated Transfer Tags | `tag-animated` | 791 | [Usage](../components/tag.md#dual-zone-animated-transfer-tags) |
| `SlideConfirm-01` | Slide to Confirm Button | `button-slide-confirm` | 792 | [Usage](../components/button.md#slide-to-confirm) |
| `Session-02` | Session Runtime and Badges | `session-runtime-badges` | 793 | [Usage](../components/session-status.md#runtime-kinds-and-navigation-badges) |
| `Session-03` | Navigation Row Elements | `project-navigation-row-elements` | 794 | [Usage](../components/project-navigation.md#navigation-row-elements) |
| `Sidebar-11` | Navigation Hover Cards | `project-navigation-hover-cards` | 795 | [Usage](../components/project-navigation.md#session-and-worktree-hover-cards) |
| `WorkspaceTree-01` | Worktree & Session Tree | `project-navigation-workbench` | 796 | [Usage](../components/project-navigation.md#worktree-and-session-tree) |
| `WorkspaceTree-02` | Navigation & List Settings | `project-navigation-settings` | 798 | [Usage](../components/project-navigation.md#navigation-and-list-settings) |
| `Menu-12` | View & Filter Menu | `menu-control` | 799 | [Usage](../components/menu.md#view-and-filter-control-menu) |
| `ScrollProgress-01` | Scroll Progress | `scroll-progress` | 803 | [Usage](../components/scroll-progress.md) |
| `FloatInput-01` | Floating Label Input | `input-float` | 804 | [Usage](../components/input.md#floating-label-input) |
| `Icons-01` | Morphing Icons | `morph-icon` | 805 | [Usage](../components/morph-icon.md) |
| `StatusBar-01` | Service Status Bar | `status-bar` | 806 | [Usage](../components/status-bar.md) |
| `MachineView-01` | Machine Status View | `machine-view` | 807 | [Usage](../components/machine-view.md) |
| `Compare-01` | Comparison Slider | `compare-slider` | 808 | [Usage](../components/compare.md) |
| `Compare-02` | Interactive Dual Viewport | `compare-live` | 809 | [Usage](../components/compare.md) |
| `Compare-03` | Curtain Wipe Transition | `compare-wipe` | 810 | [Usage](../components/compare.md) |
| `PanelReveal-01` | Panel Reveal | `panel-reveal` | 811 | [Usage](../components/panel-reveal.md) |
| `ActionCluster-01` | Liquid Fan Cluster | `action-cluster-fan` | 812 | [Usage](../components/action-cluster.md) |
| `ActionCluster-02` | Bottom-Right Corner Cluster | `action-cluster-corner` | 813 | [Usage](../components/action-cluster.md) |
| `ActionCluster-03` | Vertical Action Cluster | `action-cluster-rail` | 814 | [Usage](../components/action-cluster.md) |
| `BarChart-08` | Segmented Stacked Bar Chart | `bar-segmented` | 815 | [Usage](../components/bar-chart.md#segmented-blocks-compact-chrome-and-breakdown-readouts) |
| `BarChart-09` | Horizontal Segmented Bar Chart | `bar-segmented-horizontal` | 816 | [Usage](../components/bar-chart.md#segmented-blocks-compact-chrome-and-breakdown-readouts) |
| `Tabs-04` | Plucked Underline Tabs | `tabs-plucked` | 817 | [Usage](../components/tabs.md) |
| `TurnChanges-01` | File Change Summary | `turn-changes-card` | 818 | [Usage](../components/turn-changes.md) |
| `Appearance-02` | Appearance & Display Settings | `settings-appearance` | 819 | [Usage](../components/appearance.md) |
| `ShellLayout-02` | Mac Shell Layout | `shell-layout-mac` | 820 | [Usage](../components/shell-layout.md) |
| `ShellLayout-03` | Web Shell Layout | `shell-layout-web` | 821 | [Usage](../components/shell-layout.md) |
| `Backdrop-01` | Hexagon Backdrop | `hexagon-backdrop` | 822 | [Usage](../components/backdrop.md) |
| `ThreadPanel-02` | Git Panel | `thread-info-git` | 823 | [Usage](../components/thread-info.md) |
| `ChangesPanel-01` | Changes Panel | `thread-info-changes` | 824 | [Usage](../components/changes-panel.md) |
| `ThreadPanel-03` | Artifacts Panel | `thread-info-artifacts` | 825 | [Usage](../components/thread-info.md) |
| `MarkdownEditor-01` | Rich Markdown Editor | `markdown-editor-rich` | 826 | [Usage](../components/markdown-editor.md) |
| `MarkdownEditor-02` | Frameless Embedded Editor | `markdown-editor-frameless` | 827 | [Usage](../components/markdown-editor.md) |
| `FilePanel-01` | Files Panel | `thread-info-files` | 828 | [Usage](../components/file-panel.md) |
| `ThreadPanel-04` | Collaboration Panel | `thread-info-collaboration` | 829 | [Usage](../components/thread-info.md) |
| `Segmented-08` | Integrated Menu Segmented | `segmented-menu` | 830 | [Usage](../components/segmented.md) |
| `NumberInput-02` | Auto Value Input | `input-autovalue` | 831 | [Usage](../components/input.md) |
| `ReorderList-07` | Reorderable Grid | `reorderable-grid` | 832 | [Usage](../components/reorderable-list.md) |
| `ReorderList-06` | Header Drag List | `reorderable-list-header` | 833 | [Usage](../components/reorderable-list.md) |
| `Table-04` | Inline Row Details | `table-details` | 834 | [Usage](../components/table.md) |
| `CapacityBar-03` | Actual and Projected Values | `capacity-projection` | 835 | [Usage](../components/usage-meter.md) |
| `ReadingRow-05` | Reading with Reset Time | `reading-reset` | 836 | [Usage](../components/usage-meter.md) |
| `ReadingRow-06` | Stacked Reading | `reading-stacked` | 837 | [Usage](../components/usage-meter.md) |
| `Statistic-01` | Statistic | `descriptions-statistic` | 838 | [Usage](../components/descriptions.md) |
| `BarStrip-01` | Selectable Bar Strip | `bar-strip` | 839 | [Usage](../components/usage-meter.md) |
| `Approval-01` | Command Execution Approval | `request-review` | 850 | [Usage](../components/approval.md) |
| `Approval-02` | File Change Approval | `file-change-approval` | 851 | [Usage](../components/approval.md) |
| `Approval-03` | File Change Result | `file-change-result` | 852 | [Usage](../components/approval.md) |
| `Approval-04` | Pending Questions | `pending-questions` | 853 | [Usage](../components/approval.md) |
| `ToolCall-08` | Translated Thinking Card | `tool-call-thinking` | 910 | [Usage](../components/tool-call.md) |
| `SpeechBubble-06` | Session Translation View | `speech-bubble-translation` | 911 | [Usage](../components/speech-bubble.md) |
| `Composer-09` | Verbatim Protection Block | `composer-verbatim` | 912 | [Usage](../components/composer.md) |
