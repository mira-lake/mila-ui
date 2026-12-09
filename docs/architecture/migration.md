# Subpackage Migration & Lifecycle Rules

Mila UI moved from the historical single-root `package mila` to focused
`ui/<component>` packages with mirrored external tests in `tests/<component>`.

## Updating component callers

| Previous API | Current usage |
| --- | --- |
| `notification.State.Close(c, id)` | Call `Dismiss(c, id)` for one notice or `DismissAll(c)` for the active stack. |
| `Presentation(c, state)` in `ui/status` | Read the localized label with `state.Text(c)`, the icon with `state.Glyph()`, and its color with `state.Color(c)`. |
| Dropzone `OnChange` receiving full items | Accept `[]dropzone.ItemSummary` and fetch bytes on demand with `state.ItemData(id)`. |
| Embedded `DatePickerOptions` in `calendar.DateRangePickerOptions` | Set the range picker’s fields directly in keyed literals. |
| `menu.ActionMenuState.Armed` and `Dispatched` | Read `ArmedID()` and `DispatchedID()`. The menu manages both values. |
| `card.ToolCallOptions.PixelOutline` | Set `RetryField`. |

## Package-scoped public type names

Exported option, state, style, item, tone, size, and variant types use
package-scoped names across the `ui/` packages. If upgrading from earlier
prefixed names, keep the import path and replace the type name in
declarations, parameters, and composite literals. For example,
`button.ButtonOptions{Style: button.ButtonStyle{}}` becomes
`button.Options{Style: button.Style{}}`. Keep retained state on its existing
owner when changing its type name.

| Package under `ui/` | Previous name → current name |
| --- | --- |
| `badge` | `BadgeTone` → `Tone`, `BadgeSize` → `Size`, `BadgeOptions` → `Options` |
| `breadcrumb` | `BreadcrumbItem` → `Item`, `BreadcrumbOptions` → `Options` |
| `button` | `ButtonStyle` → `Style`, `ButtonOptions` → `Options` |
| `calendar` | `CalendarOptions` → `Options`, `CalendarState` → `State` |
| `checkbox` | `CheckboxOptions` → `Options`, `CheckboxItem` → `Item` |
| `codeblock` | `CodeBlockOptions` → `Options`, `CodeBlockState` → `State` |
| `codeeditor` | `CodeEditorOptions` → `Options` |
| `colorpicker` | `ColorPickerOptions` → `Options`, `ColorPickerState` → `State` |
| `descriptions` | `DescriptionsOptions` → `Options` |
| `diffviewer` | `DiffViewerOptions` → `Options` |
| `filetree` | `FileTreeState` → `State`, `FileTreeItem` → `Item`, `FileTreeOptions` → `Options` |
| `gauge` | `GaugeTone` → `Tone`, `GaugeOptions` → `Options` |
| `input` | `InputOptions` → `Options` |
| `link` | `LinkOptions` → `Options` |
| `markdown` | `MarkdownState` → `State` |
| `menu` | `MenuEntry` → `Entry`, `MenuOptions` → `Options` |
| `menubar` | `MenuBarOptions` → `Options` |
| `notification` | `NotificationTone` → `Tone`, `NotificationOptions` → `Options`, `NotificationState` → `State` |
| `recorder` | `RecorderOptions` → `Options` |
| `segmented` | `SegmentedOptions` → `Options` |
| `sidebar` | `SidebarOptions` → `Options` |
| `slider` | `SliderOptions` → `Options` |
| `split` | `SplitOptions` → `Options` |
| `status` | `StatusState` → `State` |
| `stepper` | `StepperState` → `State`, `StepperStyle` → `Style`, `StepperOptions` → `Options` |
| `surface` | `SurfaceOptions` → `Options` |
| `table` | `TableOptions` → `Options` |
| `tabs` | `TabsVariant` → `Variant`, `TabsOptions` → `Options` |
| `tag` | `TagVariant` → `Variant`, `TagTone` → `Tone`, `TagOptions` → `Options` |
| `textarea` | `TextAreaOptions` → `Options` |
| `timer` | `TimerOptions` → `Options` |
| `treetable` | `TreeTableState` → `State`, `TreeTableOptions` → `Options` |

Form-specific names such as `menu.ActionMenuOptions` keep their qualifiers.
Run your app's build and interaction tests after upgrading. The
[API conventions](api-conventions.md) explain the naming and cleanup policy.

## Package Mapping Summary

| Former Root / Legacy Names | Active Package & Files |
| --- | --- |
| `theme.go` | `ui/theme/theme.go` |
| `icons/` | `ui/icons/` and `ui/icons/brands/` |
| `button*.go` | `ui/button/{button.go, content.go, choice.go, menu.go, progress.go, hold.go, copy.go, expand.go}` |
| `fields.go`, `input_*.go`, `number_input.go`, `otp_input.go` | `ui/input/{input.go, field.go, group.go, number.go, code.go}` |
| `switch*.go` | `ui/toggle/toggle.go` |
| `select*.go`, `selection.go` | `ui/picker/{picker.go, single.go, multi.go, search.go}` |
| `panels.go`, `overlays.go` | `ui/surface/{surface.go, dialog.go, drawer.go}` |
| Root action-menu composition | `ui/menu/action.go` (`ActionMenu*`, `ActionItem`) |
| Root shell-layout composition | `ui/split/shell.go` (`ShellLayout*`) |
| `collections.go`, `table*.go` | `ui/table/{table.go, pagination.go}` |
| `reading.go`, `markdown_reader*.go` | `ui/markdown/{reader.go, media.go, raw.go}` |
| `chart_parts.go`, `{line,area,bar,pie}_chart*.go` | `ui/chart/{axis.go, line.go, line_state.go, line_motion.go, area.go, bar.go, bar_state.go, pie.go, pie_state.go, pie_motion.go}` |

## Reduced-motion option rename

`messagenav.Options.ReducedMotion` and `tableofcontents.Options.ReducedMotion`
were renamed to `ReduceMotion`. This is a source-breaking change. Update keyed
literals, field reads and assignments, including selectors promoted through
`messagenav.NavigatorOptions` and `messagenav.DirectoryOptions`. Both components
continue to honor the system reduced-motion preference alongside the option.

## Retained Instance & Lazy-Construction Rules

- **Caller-owned state**: Every stateful widget accepts caller-retained `*State` (or value pointer) rather than hiding mutable state inside global maps.
- **Lazy native construction**: Catalogue previews, module overview stages, and detail pages are distinct mounted instances. Native editor buffers, trees, and handles are constructed lazily when rendered and preserved across route changes until `Close()` is called.
- **Gallery routes** use current component codes, entry slugs and registered numeric page indices. For example, `#components/86` resolves to `#components/Button-01`.

## Component Implementation Ownership and Filetree Model Migration

`filetree`, `gauge`, `terrain` and `working` now define their public state/options and render directly in their `ui/<component>` packages. Existing public component functions, options, semantic constants and retained host state keep their names and behavior. Internal implementation imports are unsupported. Only independent numeric algorithms remain in `internal/uikernel`; no UI component should use a full internal implementation plus alias facade.

The file-tree state's `Model()` and `Prepare()` methods previously escaped through a public alias even though they returned a private rendering model. Those methods are now private. No application or gallery consumer in this repository uses them. This is an intentional source compatibility change for callers that relied on inferred access to `Rows`, `Outline`, `Chosen`, `Edit` or `Name`.

Use `FileTree` to build the native outline, `Selection()` and `Selected` to observe choice, `Reveal()` and `CollapseAll()` to navigate, and `Edit()` / `CancelEdit()` to start or cancel native name editing. Enter and the confirmation button emit an original-object `FileTreeActionRequest`; `ResolveAction()` rejects mismatched/stale receipts and retains the current draft on failure. The renderer owns native focus, text selection and undo. There is no replacement public projection object or second draft store.

Host snapshot methods (`Begin`, `Apply`, `CancelReads`, `Replace`, `Invalidate`, `Subscription`) and original-source identity (`filetree.FileRef`, `filetree.Item`, and `State.Item`) remain public. `Request` and `CanMove` retain their intent/validation semantics on the current rendered snapshot; neither performs filesystem I/O or replaces host authorization.

`RetainFileNodes` and `NaturalCompareFiles` keep their existing public names. Numeric geometry, paint caches, glyph/highlight helpers and animation integrators are implementation details, not new advanced public APIs. Mirrored tests now verify public API and native interaction; pure numeric regression tests live with the algorithms they exercise.

Terrain's MyGo rectangle adaptation is internal SDK integration in `internal/uishared/terrainnative`, separate from the zero-UI numeric kernel. The production adapter maps camera coordinates and ordered box faces to native transforms; its tests retain the 8-yaw × 4-pitch four-corner comparison against numeric projections. Scene ownership, caching, input and painting remain in `ui/terrain`. This boundary adds no public geometry or rendering-model API, and the public top-view selection test remains a separate interaction regression.

## v0 appearance and display API changes

| Previous API or setting | Replacement |
| --- | --- |
| Per-component `Options.Appearance` or appearance arguments | Call `theme.Adopt(c, app)` each build, or build children inside `theme.WithAppearance`. Read `theme.TokensOf(c)` in the subtree. |
| Surface package's `StyleFloating` | Apply the tokens' `ApplyFloating` recipe. Use `ApplyFloatingMaterial` or `ApplyFloatingFill` when the caller owns corner geometry. |
| Theme package's `Palette`, `Colors`, `PaletteFor`, `FloatingBorderColor`, `PopupHighlightColor`, `EmphasisColor`, `OverlayColor`, `OverlaySurfaceColor` | Use scoped tokens, including `Border.Floating`, `Surface.Hover`, `Focus.Ring` and `Surface.Overlay`. Each preset supplies its own brand color. |
| `TokensForOptions`, `TokensForAppearance`, `CatalogForAppearance` | Use `NewAppearance` and its `Tokens()` and `Catalog()` methods outside a build. `TokensFor` accepts a bare native theme. |
| Package-level styling recipes and `ToneFromSeed` | Apply recipes on the resolved tokens and call `tok.ToneFromSeed(seed)`. |
| `StatusTone` | This was an alias for `theme.Tone`. Use that type and select values from `tok.Status` or `tok.Accent`. |
| Static radius and font-size constants, mutable Type styles and the TextStyle Apply method | Use the scoped radius ladder, typography role sizes, and typography's `Style`, `Apply` and `ApplyStyle` methods. |
| `PanelAuto`, `OverlayOpacity` and appearance-level `ReduceTransparency` | Choose solid or translucent panel material. Window preferences can require opacity. |
| `DefaultTagTintPercent`, `DefaultTagTintAmount`, explicit default argument to tint helpers | Use `theme.DefaultTintPercent` and `theme.DefaultTintAmount`. Call `tok.TintTone(base, local)` or `tok.TintColor(base, neutral, local)`. |
| Icon helpers `DrawFileTypeTinted` and `DrawFolderTinted`, and the original boolean monochrome arguments | Use `icons.DrawFileType` and `icons.DrawFolder` with a `theme.Tint`. Use `card.ToolIconTint(c, tone, tint)`, the sidebar’s `BadgeTint`, the status badges’ `Tint`, and the filetree and diffviewer options’ `IconTint`. Session status dots retain their saturation enum. |
| The appearance pointer returned by the codeblock state’s `Resolve` method | The first result is a shallow appearance snapshot. Pass its address to `theme.WithAppearance` when mounting the local code surface. |
| Fixed default syntax palette and no-argument reading options | Use `codeblock.CodeStyleAuto` for preset pairing and `markdown.ReadingMarkdown(c)` for scoped typography. |
| Reasoning level's `Warning` field | Remove the field from level declarations. `Ultra` identifies the highest effort treatment. |
| Local frame-rate hints | Adopt a `motion.Policy`. Set `MaxFPS` for the foreground limit and `NoBackgroundThrottle` to opt out of the inactive-window cap. |

## Pre-1.0 public API unification

The following source-breaking changes unify render slot signatures, event callback prefixes, placement enums, optional count fields, motion reduction options, and concise package-scoped type/constant names.

### Render slots, nil-state contracts, and shared options

For the current stable rules, see [Public API conventions](api-conventions.md).

- **Render slot callbacks drop `*ui.Context`**: All public per-frame render slots on `ui/*` option and item structs (including `composer.ExecutionLevelRenderer`) changed from `func(*ui.Context)` to `func()`, and parameterized render slots dropped their leading `*ui.Context` parameter (preserving business parameters and return values such as `searchresults.Options.Preview func(Preview) ui.Element`). Close over the current frame's `c` instead of taking it as a parameter; pass `composer.CodexLevelRenderer(c)` where a per-frame Codex level renderer is needed.
- **Standardized nil-state panics and sentinels**: Stateful components that require caller-owned state panic immediately at entry with `"<pkg>: <Func> requires a non-nil *<Type>"`; in this unification pass, entry-point nil guards were added or standardized on `chart.AreaChart`, `chart.LineChart`, `chart.PieChart`, `codeblock.CodeBlock`, `codeeditor.CodeEditor`, `diffviewer.DiffViewer`, `editabletext.Text`, `enveditor.Editor`, `filetree.FileTree`, `filter.Editor`, `iconpicker.Picker`, `input.CodeInput`, `meter.ContextCapacity`, `meter.ContextCapacityWith`, `picker.TreeSelect`, `picker.TreeMultiSelect`, `searchresults.Panel`, `threadpanel.Overview`, and `threadpanel.ArtifactsPanel` (this lists the updated entries rather than every stateful renderer in the library). For the four empty-render nil branches updated in the same pass (`annotation.Reader`, `annotation.Review`, `sidebar.WorkspaceSectionBar`, `sidebar.WorkspaceEmptyFilterFooter`), passing `nil` now emits a zero-size, out-of-flow hidden sentinel (`Absolute().Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)`) to consume any pending `c.Key(...)` and retire prior mounts without introducing flex gaps, then returns a zero `ui.Element{}`; see each function's GoDoc and [Public API conventions](api-conventions.md#nil-state-contract) for the full optional-state contract.
- **Explicit `ReduceMotion` and `Disabled` options**: `ReduceMotion` was added to `card.ExpandableCardOptions`, `checkbox.Options`, `checkbox.IconCheckboxOptions`, `checkbox.CheckboxGroupOptions`, `codeblock.Options`, `diffviewer.Options`, `filetree.Options`, `filter.Options`, `menu.Options`, `menu.ActionMenuOptions`, `meter.UsageMeterOptions`, `meter.ContextUsageOptions`, `notification.NotificationViewportOptions`, `picker.SelectOptions`, `picker.TreeSelectOptions`, `settings.SubNavOptions`, `settings.TintRowOptions`, `speechbubble.Options`, `speechbubble.AttachmentOptions`, and `surface.DrawerOptions`. `Disabled` was added to `filetree.Options`, `menu.ActionMenuOptions`, `sidebar.SessionMenuOptions`, `sidebar.WorktreeMenuOptions`, `table.PageOptions`, and `quotapool.IndicatorOptions`.

### Renamed fields, types, and constants

| Previous API | Replacement |
| --- | --- |
| Divider `Options.Action` | `divider.Options.Actions` |
| Status `LocalFeedbackOptions.Action` | `status.LocalFeedbackOptions.OnAction` |
| Code editor `Options.Save` | `codeeditor.Options.OnSave` |
| Surface `PanelHeaderOptions` fields `Expand` and `Close` | `surface.PanelHeaderOptions.OnExpand`, `OnClose` |
| Table `PageOptions` fields `Previous` and `Next` | `table.PageOptions.OnPrevious`, `OnNext` |
| File tree `Options` fields `Open`, `OpenInTab`, `Activate`, `Action`, `Refresh` | `filetree.Options.OnOpen`, `OnOpenInTab`, `OnActivate`, `OnAction`, `OnRefresh` |
| Checklist `TaskChecklistOptions.Action` | `checklist.TaskChecklistOptions.OnAction` |
| Input `ActionInputOptions.Submit` | `input.ActionInputOptions.OnSubmit` |
| Markdown `MediaItem.Download` | `markdown.MediaItem.OnDownload` |
| Menu `ActionItem.Invoke` | `menu.ActionItem.OnInvoke` |
| Working `MetricsOptions.Settings` | `working.MetricsOptions.OnSettings` |
| Surface `PopoverPlacement` (`PopoverAuto`, `PopoverBelowStart`, `PopoverBelowEnd`, `PopoverAboveStart`, `PopoverAboveEnd`) | `surface.Placement` (`PlacementAuto`, `PlacementBelowStart`, `PlacementBelowEnd`, `PlacementAboveStart`, `PlacementAboveEnd`) |
| `helptip.Placement`, `picker.SelectPlacement` (independent enums) | Type aliases for `surface.Placement` |
| Badge `Options.AnchorSet` and zero-value `BadgeTopEnd` | Removed `AnchorSet`; `badge.BadgeAnchorAuto` (`0`) is now the zero value (defaults to `badge.BadgeBottomEnd` for presence badges and `badge.BadgeTopEnd` for count, text, and icon badges), shifting `BadgeTopEnd`..`BadgeBottomStart` by `+1` |
| `button.Size` and `timer.Size` (`uint8` in `ui/timer`) | Type aliases for `theme.ControlSize` (`int`) |
| Composer `ExecutionLevelRenderer` (`func(*ui.Context, ExecutionLevelContext)`) and `CodexLevelRenderer(c, ctx)` | `composer.ExecutionLevelRenderer` (`func(ExecutionLevelContext)`) and `composer.CodexLevelRenderer(c)` |
| Sidebar `HoverPlacement` (`HoverPlacement*`) | `hovercard.Placement` (`PlacementAuto` = `0` shifts prior numeric enum values by `+1` and defaults to `hovercard.BottomStart` in `hovercard` and `hovercard.EndStart` in `sidebar`; migrate any persisted raw integers by enum semantics rather than numeric constants) |
| Floating panel `PlacementRight` | `floatingpanel.PlacementEnd` |
| Notification `NotificationPlacement` | `notification.Placement` |
| Menu `MenuPlacement` | `menu.Placement` |
| Sidebar `WorkspaceSectionBarOptions` `AttentionCount` / `AttentionCountSet` | `AttentionCount *int` (omit the field or pass `nil` to derive automatically, replacing `AttentionCountSet: false`; pass `new(int)` for an explicit `0` that omits the numeric suffix, or `n := ...; &n` where `n > 0` shows the suffix and non-positive values hide it) |
| Sidebar `WorkspaceSectionBarOptions` `CollapsedCount` / `CollapsedCountSet` | `CollapsedCount *int` (omit the field or pass `nil` to derive automatically, replacing `CollapsedCountSet: false`; pass `new(int)` for an explicit `0` or `n := ...; &n` for a non-zero override—positive shows that count, `new(int)` renders `0`, negative hides) |
| Tabs `TabItem`; `TabsLine`, `TabsCard`, `TabsDeck`, `TabsPlucked` | `tabs.Item`; `tabs.Line`, `Card`, `Deck`, `Plucked` |
| Tag `TagSubtle`, `TagSolid`, `TagOutline` | `tag.Subtle`, `Solid`, `Outline` |
| Input `InputAppearance` (`InputOutlined`, `InputFilled`, `InputUnderlined`, `InputBorderless`) | `input.Appearance` (`Outlined`, `Filled`, `Underlined`, `Borderless`) |
| Working `WorkingActivityVariant`, `WorkingActivityOptions`, `WorkingBarOptions` | `working.ActivityVariant`, `ActivityOptions`, `BarOptions` |
| Working `WorkingCodex`, `WorkingKimi`, `WorkingClaude`, `WorkingGemini`, `WorkingRaster`, `WorkingOrb`, `WorkingParticles`, `WorkingParticleRing` | `working.ActivityCodex`, `ActivityKimi`, `ActivityClaude`, `ActivityGemini`, `ActivityRaster`, `ActivityOrb`, `ActivityParticles`, `ActivityParticleRing` |
| Radio card `RadioCardOption`, `RadioCardsLayout`, `RadioCardsOptions`, `RadioCardsGrid`, `RadioCardsList` | `radiocard.Option`, `Layout`, `Options`, `Grid`, `List` |

See [Theming and display](theming-and-display.md) for host wiring.
