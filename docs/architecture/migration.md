# Subpackage Migration & Lifecycle Rules

Mila UI moved from the historical single-root `package mila` to focused
`ui/<component>` packages with mirrored external tests in `tests/<component>`.

## Mounting a reactive view

Use the MyGo version pinned in [go.mod](../../go.mod). A window mounts its
view and updates the parts that read changing data. Remove the leading
context argument from component calls. Retain the signals a control edits,
and use a reader or an options callback for changing host values. For example,
a switch can edit a boolean signal created once with `ui.NewSignal(false)`.
Pass that signal to `toggle.Switch` and read its value in dependent bindings.

- Give `ui.For` a stable key for each logical row. A label, sort position or
  revision can change while an editor still owns focus and undo history.
- Use `ui.Show` for conditional content. Use `ui.DynamicOn` when the key
  identifies a new mount. Changing the key retires the previous subtree.
- Publish asynchronous results on the owning window with `window.Update`.
  Match the request to its owner before applying a reply.
- Keep long-lived drafts with the tab or document. Release transient resources
  on unmount and call `Close()` on permanent resource owners (or `Reset()` /
  `Dismiss()` on reusable states) when retiring them. For example,
  `filepanel.ViewOptions.RetainOnUnmount` keeps the same document's
  draft when inactive tabs are unmounted until `filepanel.ViewState.Reset()` discards it.

## Updating component callers

| Previous API | Current usage |
| --- | --- |
| `notification.State.Close(c, id)` | Call `Dismiss(id)` for one notice or `DismissAll()` for the active stack. |
| `Presentation(c, state)` in `ui/status` | Read the localized label with `state.Text()`, the icon with `state.Glyph()`, and its color with `state.Color(tok)`. |
| Dropzone `OnChange` receiving full items | Accept `[]dropzone.ItemSummary` and fetch bytes on demand with `state.ItemData(id)`. |
| Embedded `DatePickerOptions` in `calendar.DateRangePickerOptions` | Set the range picker’s fields directly in keyed literals. |
| `menu.ActionMenuState.Armed` and `Dispatched` | Read `ArmedID()` and `DispatchedID()`. The menu manages both values. |
| `ui/card` field `ToolCallOptions.PixelOutline` | Set `toolcall.Options.RetryField`. |

## Package-scoped public type names

Exported option, state, style, item, tone, size, and variant types use
package-scoped names across the `ui/` packages. If upgrading from earlier
prefixed names, keep the import path and replace the type name in
declarations, parameters, and composite literals. For example,
`button.ButtonOptions{Style: button.ButtonStyle{}}` becomes
`button.Options{Style: button.Style{}}`. Keep retained state on its existing
owner when changing its type name.

| Package (`ui/` or `x/`) | Previous name → current name |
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
| `x/sidebar` | `SidebarOptions` → `Options` |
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
| `button*.go` | `ui/button/{button.go, content.go, choice.go, menu.go, copy.go, expand.go, group.go}`, plus sibling packages `ui/holdbutton/`, `ui/slideconfirm/`, `ui/undobutton/`, `ui/pixelbutton/` (and `x/sendbutton/`) |
| `fields.go`, `input_*.go`, `number_input.go`, `otp_input.go` | `ui/input/{input.go, field.go, group.go, query.go, search.go, slots.go}`, plus sibling packages `ui/floatinput/`, `ui/numberinput/`, `ui/codeinput/` |
| `switch*.go` | `ui/toggle/toggle.go` |
| `select*.go`, `selection.go` | `ui/picker/{picker.go, single.go, multi.go, search.go}` |
| `panels.go`, `overlays.go` | `ui/surface/{surface.go, dialog.go, drawer.go}` |
| Root action-menu composition | `ui/menu/action.go` (`ActionMenu*`, `ActionItem`) |
| Root shell-layout composition | `x/shell/{shell.go, panes.go}` (`Layout`, `Options`, `Prefs`, `Slots`, `Pane`) |
| `collections.go`, `table*.go` | `ui/table/{table.go, pagination.go}` |
| `reading.go`, `markdown_reader*.go` | `ui/markdown/{reader.go, raw.go}` |
| `chart_parts.go`, `{line,area,bar,pie}_chart*.go` | `ui/chart/{axis.go, line.go, line_state.go, line_motion.go, area.go, bar.go, bar_state.go, pie.go, pie_state.go, pie_motion.go}` |

## v1.0 five-channel API and identifier unification

Mila UI 1.0 unifies every public package under `ui/*` and `x/*` around the [Five-Channel API](../guides/five-channel-api.md) and removes package-stuttering constants and constructors:

- **Reactive options via `ui/prop`**: Optional reactive string, boolean, and numeric fields on `Options` structs use zero-cost type aliases (`prop.Text`, `prop.Bool`, `prop.Int`, `prop.Float32`, `prop.Float64`) instead of paired `*Func` fields or `OptionsValue` unions. Pass `prop.Str(...)`, `prop.True` / `prop.False` / `prop.Flag(...)`, `prop.IntVal(...)`, `prop.Float32Val(...)`, `prop.Float64Val(...)`, or a live `sig.Get` getter directly.
- **Native `.Disabled(...)` chaining**: Per-component `Options.Disabled` fields were removed so components never write `.Disabled` on their returned root element. Chain `.Disabled(...)` on the returned `ui.Element` (or an ancestor container) instead.
- **Scoped reduced motion**: Per-component `Options.ReduceMotion` fields were removed and `motion.Reduced()` takes zero arguments. Configure reduced motion via `theme.AppearanceOptions{ReduceMotion: true}`, `theme.WithReducedMotion`, or `motion.Adopt(motion.Policy{ReduceMotion: true})`.
- **Ambient context for `motion.TrackedAnimated`**: Removed the leading `*ui.Context` parameter; `motion.TrackedAnimated(init, anim, target)` reads `ui.Current()` inside the mounted view.
- **Non-stuttering package identifiers**: Legacy package-prefixed constants and constructors were shortened across 14 packages:
  - `badge`: `BadgeAccent`..`BadgeWarning`, `BadgeAnchorAuto`..`BadgeTopStart`, `BadgeBox` → `badge.Box`, `BadgeDisplayText` → `badge.DisplayText`, `BadgeVisible` → `badge.Visible`, `BadgeDefaultMax` → `badge.DefaultMax`, `BadgeNoMax` → `badge.NoMax`, `BadgeCircular` → `badge.Circular`, `BadgeRectangular` → `badge.Rectangular`, `BadgeSmall` → `badge.Small`, `BadgeMedium` → `badge.Medium`
  - `calendar`: `CalendarDay`..`CalendarYear` → `calendar.Day`..`calendar.Year`
  - `checkbox`: `CheckboxGroup` → `checkbox.Group`, `CheckboxState` → `checkbox.TriState`
  - `gauge`: `GaugeAccent`..`GaugeWarning` → `gauge.Accent`..`gauge.Warning`
  - `input`: `InputGroup` → `input.Group`
  - `markdown`: `MarkdownReader` → `markdown.Reader`
  - `menu`: `MenuAboveEnd`..`MenuBelowStart` → `menu.AboveEnd`..`menu.BelowStart`, `MenuControl*` → `menu.Control*`
  - `notification`: `NotificationBottomEnd`, `NotificationTopEnd` → `notification.BottomEnd`, `notification.TopEnd`, `NotificationError`/`Info`/`Plain`/`Success`/`Warning` → `notification.Error`..`Warning`, `NotificationStackCollapsible`/`Expanded` → `notification.StackCollapsible`/`Expanded`, `NotificationViewport` → `notification.Viewport`
  - `slider`: `SliderInput` → `slider.Input`
  - `split`: `SplitBoth`/`Main`/`Side` → `split.Both`/`Main`/`Side`, `SplitLayout` → `split.Layout`
  - `status`: `StatusDone`/`Failed`/`Pending`/`Running`/`Unknown` → `status.Done`..`Unknown`, `StatusIndicator` → `status.Indicator`
  - `stepper`: `StepperDots`/`Icons`/`Numbers` → `stepper.Dots`/`Icons`/`Numbers`
  - `tag`: `TagBrand`/`Danger`/`Medium`/`Micro`/`Neutral`/`Processing`/`Success`/`Warning` → `tag.Brand`..`Warning`
  - `x/working`: `WorkingActivity` → `working.Activity`, `WorkingBar` → `working.Bar`

## Retained Instance & Lazy-Construction Rules

- **Caller-owned state**: Every stateful widget accepts caller-retained `*State` (or value pointer) rather than hiding mutable state inside global maps.
- **Lazy native construction**: Catalogue previews, module overview stages, and detail pages are distinct mounted instances. Native editor buffers, trees, and handles are constructed lazily when rendered and preserved across route changes until `Close()` is called.
- **Gallery routes** use current component codes, entry slugs and registered numeric page indices. For example, `#components/86` resolves to `#components/Button-01`.

## Component Implementation Ownership and Filetree Model Migration

`filetree`, `gauge`, `terrain` (`ui/<component>`) and `working` (`x/working`) now define their public state/options and render directly in their public component packages. Existing public component functions, options, semantic constants and retained host state keep their names and behavior. Internal implementation imports are unsupported. Only independent numeric algorithms remain in `internal/uikernel`; no UI component should use a full internal implementation plus alias facade.

The file-tree state's `Model()` and `Prepare()` methods previously escaped through a public alias even though they returned a private rendering model. Those methods are now private. No application or gallery consumer in this repository uses them. This is an intentional source compatibility change for callers that relied on inferred access to `Rows`, `Outline`, `Chosen`, `Edit` or `Name`.

Use `FileTree` to build the native outline, `Selection()` and `Selected` to observe choice, `Reveal()` and `CollapseAll()` to navigate, and `Edit()` / `CancelEdit()` to start or cancel native name editing. Enter and the confirmation button emit an original-object `FileTreeActionRequest`; `ResolveAction()` rejects mismatched/stale receipts and retains the current draft on failure. The renderer owns native focus, text selection and undo. There is no replacement public projection object or second draft store.

Host snapshot methods (`Begin`, `Apply`, `CancelReads`, `Replace`, `Invalidate`, `Subscription`) and original-source identity (`filetree.FileRef`, `filetree.Item`, and `State.Item`) remain public. `Request` and `CanMove` retain their intent/validation semantics on the current rendered snapshot; neither performs filesystem I/O or replaces host authorization.

`RetainFileNodes` and `NaturalCompareFiles` keep their existing public names. Numeric geometry, paint caches, glyph/highlight helpers and animation integrators are implementation details, not new advanced public APIs. Mirrored tests now verify public API and native interaction; pure numeric regression tests live with the algorithms they exercise.

Terrain's MyGo rectangle adaptation is internal SDK integration in `internal/uishared/terrainnative`, separate from the zero-UI numeric kernel. The production adapter maps camera coordinates and ordered box faces to native transforms; its tests retain the 8-yaw × 4-pitch four-corner comparison against numeric projections. Scene ownership, caching, input and painting remain in `ui/terrain`. This boundary adds no public geometry or rendering-model API, and the public top-view selection test remains a separate interaction regression.

## v0 appearance and display API changes

| Previous API or setting | Replacement |
| --- | --- |
| Per-component `Options.Appearance` or appearance arguments | Call `theme.AdoptAppearance(app)` at the window root, or use `theme.WithAppearance` for a subtree. Capture `theme.TokensOf()` in that scope and read the returned reader in bindings. |
| Surface package's `StyleFloating` | Apply the tokens' `ApplyFloating` recipe. Use `ApplyFloatingMaterial` or `ApplyFloatingFill` when the caller owns corner geometry. |
| Theme package's `Palette`, `Colors`, `PaletteFor`, `FloatingBorderColor`, `PopupHighlightColor`, `EmphasisColor`, `OverlayColor`, `OverlaySurfaceColor` | Use scoped tokens, including `Border.Floating`, `Surface.Hover`, `Focus.Ring` and `Surface.Overlay`. Each preset supplies its own brand color. |
| `TokensForOptions`, `TokensForAppearance`, `CatalogForAppearance` | Use `NewAppearance` and its `Tokens()` and `Catalog()` methods outside a build. `TokensFor` accepts a bare native theme. |
| Package-level styling recipes and `ToneFromSeed` | Apply recipes on the resolved tokens and call `tok.ToneFromSeed(seed)`. |
| `StatusTone` | This was an alias for `theme.Tone`. Use that type and select values from `tok.Status` or `tok.Accent`. |
| Static radius and font-size constants, mutable Type styles and the TextStyle Apply method | Use the scoped radius ladder, typography role sizes, and typography's `Style`, `Apply` and `ApplyStyle` methods. |
| `PanelAuto`, `OverlayOpacity` and appearance-level `ReduceTransparency` | Choose solid or translucent panel material. Window preferences can require opacity. |
| `DefaultTagTintPercent`, `DefaultTagTintAmount`, explicit default argument to tint helpers | Use `theme.DefaultTintPercent` and `theme.DefaultTintAmount`. Call `tok.TintTone(base, local)` or `tok.TintColor(base, neutral, local)`. |
| Icon helpers `DrawFileTypeTinted` and `DrawFolderTinted`, and the original boolean monochrome arguments | Use `icons.DrawFileType` and `icons.DrawFolder` with a `theme.Tint`. Use `toolcall.IconTint(tok, tone, tint)`, the sidebar’s `BadgeTint`, the status badges’ `Tint`, and the filetree and diffviewer options’ `IconTint`. Session status dots retain their saturation enum. |
| The appearance pointer returned by the codeblock state’s `Resolve` method | The first result is a shallow appearance snapshot. Pass its address to `theme.WithAppearance` when mounting the local code surface. |
| Fixed default syntax palette and no-argument reading options | Use `codeblock.CodeStyleAuto` for preset pairing and `markdown.ReadingMarkdown()` for scoped typography. |
| Reasoning level's `Warning` field | Remove the field from level declarations. `Ultra` identifies the highest effort treatment. |
| Local frame-rate hints | Adopt a `motion.Policy`. Set `MaxFPS` for the foreground limit and `NoBackgroundThrottle` to opt out of the inactive-window cap. |

## Pre-1.0 public API unification

The following source-breaking changes unify render slot signatures, event callback prefixes, placement enums, optional count fields, motion reduction options, and concise package-scoped type/constant names.

### Render slots, nil-state contracts, and shared options

For the current stable rules, see [Public API conventions](api-conventions.md).

- **Render callbacks** now run in the mounted view. Remove the leading context parameter and keep the callback's other parameters and return type. For example, the preview callback in `searchresults.Options` takes a `searchresults.Preview` and returns a `ui.Element`. Use `ui.Current()` inside a builder when it needs window services.
- Check the [nil-state contract](api-conventions.md#nil-state-contract) before migrating a state pointer. Required owners must be non-nil. `codeblock.CodeBlock` accepts a nil state for a local snippet. Pass an explicit state to retain its search and display choices.

### Renamed fields, types, and constants

| Previous API | Replacement |
| --- | --- |
| Divider `Options.Action` | `divider.Options.Actions` |
| Code editor `Options.Save` | `codeeditor.Options.OnSave` |
| Surface `PanelHeaderOptions` fields `Expand` and `Close` | `surface.PanelHeaderOptions.OnExpand`, `OnClose` |
| Table `PageOptions` fields `Previous` and `Next` | `table.PageOptions.OnPrevious`, `OnNext` |
| File tree `Options` fields `Open`, `OpenInTab`, `Activate`, `Action`, `Refresh` | `filetree.Options.OnOpen`, `OnOpenInTab`, `OnActivate`, `OnAction`, `OnRefresh` |
| Checklist `TaskChecklistOptions.Action` | `checklist.TaskChecklistOptions.OnAction` |
| Input `ActionInputOptions.Submit` | `input.ActionInputOptions.OnSubmit` |
| Menu `ActionItem.Invoke` | `menu.ActionItem.OnInvoke` |
| Working `MetricsOptions.Settings` | `working.MetricsOptions.OnSettings` |
| Surface `PopoverPlacement` (`PopoverAuto`, `PopoverBelowStart`, `PopoverBelowEnd`, `PopoverAboveStart`, `PopoverAboveEnd`) | `surface.Placement` (`PlacementAuto`, `PlacementBelowStart`, `PlacementBelowEnd`, `PlacementAboveStart`, `PlacementAboveEnd`) |
| `helptip.Placement`, `picker.SelectPlacement` (independent enums) | Type aliases for `surface.Placement` |
| Badge `Options.AnchorSet` and zero-value top-end anchor | Removed `AnchorSet`; `badge.AnchorAuto` (`0`) is now the zero value (defaults to `badge.BottomEnd` for presence badges and `badge.TopEnd` for count, text, and icon badges), shifting `badge.TopEnd`..`badge.BottomStart` by `+1` |
| `button.Size` and `timer.Size` (`uint8` in `ui/timer`) | Type aliases for `theme.ControlSize` (`int`) |
| Composer `ExecutionLevelRenderer` (`func(*ui.Context, ExecutionLevelContext)`) and `CodexLevelRenderer(c, ctx)` | `modelpicker.LevelRenderer` (`func(ui.Reader[*modelpicker.LevelContext])`) and `modelpicker.ReasoningLevelRenderer()` |
| Sidebar `HoverPlacement` (`HoverPlacement*`) | `hovercard.Placement` (`PlacementAuto` = `0` shifts prior numeric enum values by `+1` and defaults to `hovercard.BottomStart` in `hovercard` and `hovercard.EndStart` in `sidebar`; migrate any persisted raw integers by enum semantics rather than numeric constants) |
| Floating panel `PlacementRight` | `floatingpanel.PlacementEnd` |
| Notification `NotificationPlacement` | `notification.Placement` |
| Menu `MenuPlacement` | `menu.Placement` |
| Sidebar `WorkspaceSectionBarOptions` `AttentionCount` / `AttentionCountSet` | `AttentionCount prop.Int` (omit or pass `nil` to derive automatically; pass `prop.IntVal(0)` for an explicit `0` that omits the numeric suffix, or a live `func() int` reader) |
| Sidebar `WorkspaceSectionBarOptions` `CollapsedCount` / `CollapsedCountSet` | `CollapsedCount prop.Int` (omit or pass `nil` to derive automatically; pass `prop.IntVal(0)` for an explicit `0`, positive for a non-zero override, or negative to hide) |
| Tabs `TabItem`; `TabsLine`, `TabsCard`, `TabsDeck`, `TabsPlucked` | `tabs.Item`; `tabs.Line`, `Card`, `Deck`, `Plucked` |
| Tag `TagSubtle`, `TagSolid`, `TagOutline` | `tag.Subtle`, `Solid`, `Outline` |
| Input `InputAppearance` (`InputOutlined`, `InputFilled`, `InputUnderlined`, `InputBorderless`) | `input.Appearance` (`Outlined`, `Filled`, `Underlined`, `Borderless`) |
| Working `WorkingActivityVariant`, `WorkingActivityOptions`, `WorkingBarOptions` | `working.ActivityVariant`, `ActivityOptions`, `BarOptions` |
| Working `WorkingCodex`, `WorkingKimi`, `WorkingClaude`, `WorkingGemini`, `WorkingRaster`, `WorkingOrb`, `WorkingParticles`, `WorkingParticleRing` | `working.ActivityCodex`, `ActivityKimi`, `ActivityClaude`, `ActivityGemini`, `ActivityRaster`, `ActivityOrb`, `ActivityParticles`, `ActivityParticleRing` |
| Radio card `RadioCardOption`, `RadioCardsLayout`, `RadioCardsOptions`, `RadioCardsGrid`, `RadioCardsList` | `radiocard.Option`, `Layout`, `Options`, `Grid`, `List` |
| Slide confirm `Options.TargetKey` | Removed; wrap `slideconfirm.Confirm` in `ui.DynamicOn` keyed by both the target's stable business ID and the owner `*ui.Signal[bool]` pointer so switching targets or swapping signals under the same ID remounts the control and cancels any armed gesture. |

### Lifecycle verb unification (`Close`, `Dismiss`, `Reset`)

Public state lifecycle methods now separate permanent resource disposal from reusable dismissal and state resets. All three verbs are nil-receiver safe and idempotent:

- **`Close()` (permanent disposal, not reusable)**: Permanently releases timers, channels, bitmaps, background preparation jobs, or terminal receipt guards. After `Close()`, subsequent mounts and mutations are ignored or rejected and never revive the state. Retained by seven public owners: `codeeditor.FileDocument.Close()`, `composer.State.Close()`, `dropzone.State.Close()`, `pathpicker.State.Close()`, `settings.PreferenceField.Close()`, `sidebar.ArchivedSessionsState.Close()`, and `treetable.State.Close()`.
  - Behavioral tightening: `pathpicker.State` and `composer.State` now enforce terminal closed state permanently; do not call `SetPath`, `Navigate`, `Refresh`, or remount a closed `pathpicker.State`, and do not remount or mutate a closed `composer.State`.
- **`Dismiss()` (reusable transient UI dismissal)**: Closes open popovers, menus, floating panels, hover cards, or image lightboxes so the same state can be opened again.
- **`Reset()` (reusable state reset)**: Clears transient caches, active requests, mounted handles, or countdown/animation timers so the state stays reusable or remountable.

| Package & type (previous `Close()`) | Replacement | Behavior summary |
| --- | --- | --- |
| `x/toolcall` `GroupState` | `toolcall.GroupState.Dismiss()` | Dismisses the category overflow menu; preserves disclosure and filter. |

| `x/toolcall` `GroupState` | `toolcall.GroupState.Dismiss()` | Dismisses the category overflow menu; preserves disclosure and filter. |
| `x/todo` `State` | `todo.State.Dismiss()` | Dismisses the to-do popover. |
| `ui/colorpicker` `State` | `colorpicker.State.Dismiss()` | Dismisses the picker popover and clears clamped feedback. |
| `ui/floatingpanel` `State` | `floatingpanel.State.Dismiss()` | Dismisses the floating panel and schedules focus return to its anchor. |
| `ui/hovercard` `Scope` | `hovercard.Scope.Dismiss()` | Dismisses active previews, cancels pending hover, and clears warm handoff. |
| `ui/iconpicker` `State` | `iconpicker.State.Dismiss()` | Removed redundant alias; use existing `Dismiss()`. |
| `ui/imageviewer` `State` | `imageviewer.State.Dismiss()` | Dismisses the lightbox, advances request generation, and releases item/trigger refs. |
| `ui/markdowneditor` `State` | `markdowneditor.State.Dismiss()` | Dismisses open editor popovers/menus and releases editing focus. |
| `ui/menu` `ActionMenuState` | `menu.ActionMenuState.Dismiss()` | Dismisses button/context popups and clears confirmation and dispatch guards. |
| `ui/toolbar` `State` | `toolbar.State.Dismiss()` | Dismisses open overflow and inline dropdown menus. |
| `x/modelpicker` `State` | `modelpicker.State.Dismiss()` | Dismisses the execution picker popover and clears transient search/highlight state. |
| `x/goal` `State` | `goal.State.Dismiss()` | Dismisses the goal control popover. |
| `x/contextmeter` `ContextCapacityState` | `contextmeter.ContextCapacityState.Dismiss()` | Dismisses the local capacity popover while preserving disclosure preferences. |
| `x/taskmonitor` `State` | `taskmonitor.State.Dismiss()` | Dismisses the floating task monitor popover. |
| `x/todo` `State` | `todo.State.Dismiss()` | Dismisses the to-do popover. |
| `ui/keybindings` `State` | `keybindings.State.Reset()` | Resets `AddRecorder` and row recorders, clears caches/handles, and advances mount generation. |
| `ui/markdown` `FocusRailState` | `markdown.FocusRailState.Reset()` | Stops focus-rail animation loops and clears tracked markers/caches. |
| `ui/markdown` `State` | `markdown.State.Reset()` | Detaches mounted runtime refs, stops animation/jump timers, and resets transient find/outline/focus-rail state. |
| `ui/searchresults` `State` | `searchresults.State.Reset()` | Invalidates active request, clears batch/selection, and advances epochs for reuse via `Begin`. |
| `ui/shortcut` `RecorderState` | `shortcut.RecorderState.Reset()` | Cancels active capture and detaches mount/handoff while preserving the bound chord. |
| `ui/tableofcontents` `State` | `tableofcontents.State.Reset()` | Clears retained row slots and resets transient navigation/glide state. |
| `ui/undobutton` `State` | `undobutton.State.Reset()` | Merged synchronous timer cancellation into `Reset()`; returns to `Idle` while staying mounted and reusable. |
| `x/quotapool` `RailState` | `quotapool.RailState.Reset()` | Stops scroll momentum, clears timers, and settles motion until next selection (use `quotapool.RailState.Dismiss()` for lightweight card dismissal). |
| `x/threadpanel` `ArtifactViewState` | `threadpanel.ArtifactViewState.Reset()` | Resets the embedded Markdown reader state for reuse. |
| `x/threadpanel` `ArtifactsState` | `threadpanel.ArtifactsState.Reset()` | Resets embedded Markdown preview state and clears prepared snapshot cache. |
| `x/threadpanel` `CollaborationState` | `threadpanel.CollaborationState.Reset()` | Resets transient search, hover card, hold-to-stop, and order-hold state while preserving prefs. |
| `x/filepanel` `ViewState` | `filepanel.ViewState.Reset()` | Cancels auto-save timers, dismisses embedded overlays, and clears retained draft/undo state. |
| `x/filepanel` `State` | `filepanel.State.Reset()` | Cancels directory reads and auto-save timers, dismisses overlays, and clears view handles. |
| `x/threadpanel` `GitState` | `threadpanel.GitState.Reset()` | Dismisses the Git action menu and clears diff preview caches/handles. |
| `x/sessioncanvas` `LaunchState` | `sessioncanvas.LaunchState.Reset()` | Removed redundant alias; use existing `Reset()`. |

## Package boundary cleanup and experimental moves

Before v1.0, AI-specific conversation and editing packages moved out of the stable `ui/*` namespace into `x/*` and zero-caller legacy APIs were removed directly without compatibility shims or type aliases (keeping the `ui/*` packages strictly independent of `x/*`).

### Moved packages (import path change only)

Package names and all exported types, functions, constants, and methods remain identical; update only the import path:

| Previous import path | New import path |
| --- | --- |
| `github.com/mira-lake/mila-ui/ui/inlineedit` | `github.com/mira-lake/mila-ui/x/inlineedit` |
| `github.com/mira-lake/mila-ui/ui/messagenav` | `github.com/mira-lake/mila-ui/x/messagenav` |
| `github.com/mira-lake/mila-ui/ui/speechbubble` | `github.com/mira-lake/mila-ui/x/speechbubble` |

Run the following command from your module root to update imports across Go source files and re-sort import blocks:

```sh
git grep -lE '"github\.com/mira-lake/mila-ui/ui/(inlineedit|messagenav|speechbubble)"' -- '*.go' \
  | xargs -r perl -pi -e 's#"github\.com/mira-lake/mila-ui/ui/(inlineedit|messagenav|speechbubble)"#"github.com/mira-lake/mila-ui/x/$1"#g' \
  && gofmt -w .
```

### Split packages (import path and symbol renames)

Tool invocation rows, chronological execution groups, reasoning cards, and conversation recap cards moved out of `ui/card` into `x/toolcall` with package-scoped symbol names (`ui/card` retains `card.ExpandableCard`, `card.ExpandableCardOptions`, `card.OverviewStyle`, `card.OverviewInline`, and `card.OverviewStrip`).

| Previous package | Previous symbol | New package and symbol |
| --- | --- | --- |
| `ui/card` | `ToolCall` | `x/toolcall` `toolcall.ToolCall` |
| `ui/card` | `ToolCallOptions`, `ToolCallStyle` | `x/toolcall` `toolcall.Options`, `toolcall.Style` |
| `ui/card` | `ToolCallQuiet`, `ToolCallSoft`, `ToolCallOutlined` | `x/toolcall` `toolcall.Quiet`, `toolcall.Soft`, `toolcall.Outlined` |
| `ui/card` | `ToolCallAction`, `ToolCallDiffStats` | `x/toolcall` `toolcall.Action`, `toolcall.DiffStats` |
| `ui/card` | `ToolIconTone`, `ToolIconTones`, `ToolIconTint` | `x/toolcall` `toolcall.IconTone`, `toolcall.IconTones`, `toolcall.IconTint` |
| `ui/card` | `ToolIconNeutral`, `ToolIconInspect`, `ToolIconMutate`, `ToolIconExecute`, `ToolIconThink`, `ToolIconTeal`, `ToolIconSand`, `ToolIconIndigo`, `ToolIconMoss` | `x/toolcall` `toolcall.IconNeutral`, `toolcall.IconInspect`, `toolcall.IconMutate`, `toolcall.IconExecute`, `toolcall.IconThink`, `toolcall.IconTeal`, `toolcall.IconSand`, `toolcall.IconIndigo`, `toolcall.IconMoss` |
| `ui/card` | `ToolGroup`, `ToolGroupState`, `NewToolGroupState`, `ToolGroupOptions`, `ToolGroupStyle` | `x/toolcall` `toolcall.Group`, `toolcall.GroupState`, `toolcall.NewGroupState`, `toolcall.GroupOptions`, `toolcall.GroupStyle` |
| `ui/card` | `ToolGroupContained`, `ToolGroupSeparated` | `x/toolcall` `toolcall.GroupContained`, `toolcall.GroupSeparated` |
| `ui/card` | `ToolGroupFilter`, `ToolGroupFilterPriority`, `ToolGroupFilterCompleted`, `ToolGroupFilterRunning`, `ToolGroupFilterFailed`, `ToolGroupFilterPending` | `x/toolcall` `toolcall.GroupFilter`, `toolcall.GroupFilterPriority`, `toolcall.GroupFilterCompleted`, `toolcall.GroupFilterRunning`, `toolcall.GroupFilterFailed`, `toolcall.GroupFilterPending` |
| `ui/card` | `ThinkingCard`, `ThinkingCardOptions` | `x/toolcall` `toolcall.Thinking`, `toolcall.ThinkingOptions` |
| `ui/card` | `TranslationView`, `TranslationViewTranslated`, `TranslationViewOriginal` | `x/toolcall` `toolcall.TranslationView`, `toolcall.TranslationViewTranslated`, `toolcall.TranslationViewOriginal` |
| `ui/card` | `Recap`, `RecapState`, `NewRecapState` | `x/toolcall` `toolcall.Recap`, `toolcall.RecapState`, `toolcall.NewRecapState` |

Run the following command from your module root to update Go source files that call the migrated tool-call symbols (files that also use `card.ExpandableCard` automatically keep `"github.com/mira-lake/mila-ui/ui/card"` alongside `"github.com/mira-lake/mila-ui/x/toolcall"`):

```sh
git grep -lE '\bcard\.(ToolCall|ToolGroup|NewToolGroupState|ToolIcon|Recap|NewRecapState|ThinkingCard|TranslationView)' -- '*.go' \
  | xargs -r perl -0777 -pi -e '
      if (/\bcard\.(?:ExpandableCard|Overview)/) {
        s#("github\.com/mira-lake/mila-ui/ui/card")#$1\n\t"github.com/mira-lake/mila-ui/x/toolcall"#;
      } else {
        s#"github\.com/mira-lake/mila-ui/ui/card"#"github.com/mira-lake/mila-ui/x/toolcall"#g;
      }
      s#\bcard\.ToolGroupFilter(Completed|Running|Failed|Pending|Priority)\b#toolcall.GroupFilter$1#g;
      s#\bcard\.ToolGroupFilter\b#toolcall.GroupFilter#g;
      s#\bcard\.ToolGroup(Contained|Separated|Options|State|Style)\b#toolcall.Group$1#g;
      s#\bcard\.NewToolGroupState\b#toolcall.NewGroupState#g;
      s#\bcard\.ToolGroup\b#toolcall.Group#g;
      s#\bcard\.ToolCall(DiffStats|Outlined|Options|Action|Quiet|Style|Soft)\b#toolcall.$1#g;
      s#\bcard\.ToolCall\b#toolcall.ToolCall#g;
      s#\bcard\.ToolIcon(Neutral|Inspect|Execute|Mutate|Indigo|Think|Tones|Teal|Sand|Moss|Tone|Tint)\b#toolcall.Icon$1#g;
      s#\bcard\.NewRecapState\b#toolcall.NewRecapState#g;
      s#\bcard\.RecapState\b#toolcall.RecapState#g;
      s#\bcard\.ThinkingCard(Options)?\b#toolcall.Thinking$1#g;
      s#\bcard\.TranslationView(Translated|Original)?\b#toolcall.TranslationView$1#g;
      s#\bcard\.Recap\b#toolcall.Recap#g;
    ' \
  && gofmt -w .
```

### Removed APIs and replacements

| Package | Removed symbols | Replacement |
| --- | --- | --- |
| `ui/markdown` | `MediaCard`, `ImagePreviewSurface`, `ImagePreview`, `MediaItem`, `MediaRef`, `MediaRequest`, `MediaAvailability`, `MediaReady`, `MediaLoading`, `MediaMissing`, `MediaFailed`, `MediaDenied`, `MediaUnsupported`, `MediaPartial` | Use `ui/imageviewer` (`imageviewer.Thumbnail`, `imageviewer.Viewer`, `imageviewer.State`) for single-image zoom inspection and compose attachment cards in the host (or `speechbubble.Attachment` in `x/speechbubble`). |
| `ui/codeeditor` | `FileSnapshot` field `Media` | Manage image preview state on the host with `ui/imageviewer`. |
| `ui/radiocard` | `AppearanceCards`, `AppearanceCardsOptions` | Use `appearance.ThemePicker` in `ui/appearance`. |
| `ui/status` | `Kbd` | Use `shortcut.Kbd` in `ui/shortcut` (`shortcut.KbdOptions{Size: shortcut.CapSmall}`). |
| `ui/status` | `StableValue`, `ValueOptions` | Use `descriptions.Statistic` in `ui/descriptions` or host-formatted `ui.Text` with tabular numerals (`tnum`). |
| `ui/status` | `LocalFeedback`, `LocalFeedbackOptions` | Use `status.SaveFeedback` for persistence receipts, `notification.Viewport` (`ui/notification`) for transient notices, or a host inline status row with `button.Button`. |
| `ui/status` | `CompositionBar` | Use `meter.UsageMeter` / `meter.CapacityBar` (`ui/meter`), or pair `meter.CompositionTrack` with caller-supplied legends. |

### Workbench shell split (`ui/split` → `x/shell`)

The multi-region workbench shell (`ShellLayout*` and `WorkbenchPane*`) moved out of `ui/split` into the experimental `x/shell` package with non-stuttering package-scoped names and zero compatibility aliases. Generic two-pane splits (`split.Layout`, `split.Options`, `split.SplitMode`) and frameless window chrome (`split.TitleBar`, `split.TitleBarOptions`, `split.ChromeStyle`, `split.ResolveChromeStyle`, `split.ChromeSurface`, `split.WindowControls`, `split.WindowControlsOptions`) remain in `ui/split`.

| Previous symbol (`github.com/mira-lake/mila-ui/ui/split`) | New symbol (`github.com/mira-lake/mila-ui/x/shell`) |
| --- | --- |
| `ShellLayout` | `shell.Layout` |
| `ShellLayoutOptions` | `shell.Options` |
| `ShellLayoutPrefs` | `shell.Prefs` |
| `ShellLayoutSlots` | `shell.Slots` |
| `WorkbenchPane` | `shell.Pane` |
| `WorkbenchAll` | `shell.PaneAll` |
| `WorkbenchNavigation` | `shell.PaneNavigation` |
| `WorkbenchConversation` | `shell.PaneConversation` |
| `WorkbenchTool` | `shell.PaneTool` |

Run the following command from your module root to update references and imports across Go source files (files that also call `split.Layout`, `split.TitleBar`, or `split.WindowControls` keep their `ui/split` import alongside `x/shell`):

```sh
git grep -lE '\bsplit\.(ShellLayout(Options|Prefs|Slots)?|Workbench(Pane|All|Navigation|Conversation|Tool))\b' -- '*.go' \
  | xargs -r perl -0777 -pi -e '
    s#\bsplit\.ShellLayoutOptions\b#shell.Options#g;
    s#\bsplit\.ShellLayoutPrefs\b#shell.Prefs#g;
    s#\bsplit\.ShellLayoutSlots\b#shell.Slots#g;
    s#\bsplit\.ShellLayout\b#shell.Layout#g;
    s#\bsplit\.WorkbenchPane\b#shell.Pane#g;
    s#\bsplit\.WorkbenchAll\b#shell.PaneAll#g;
    s#\bsplit\.WorkbenchNavigation\b#shell.PaneNavigation#g;
    s#\bsplit\.WorkbenchConversation\b#shell.PaneConversation#g;
    s#\bsplit\.WorkbenchTool\b#shell.PaneTool#g;
    my $has_shell = m#"github\.com/mira-lake/mila-ui/x/shell"#;
    if (!/\bsplit\./) {
      s#(?:\w+\s+)?"github\.com/mira-lake/mila-ui/ui/split"#($has_shell ? "" : "\"github.com/mira-lake/mila-ui/x/shell\"")#e;
    } elsif (!$has_shell) {
      s#("github\.com/mira-lake/mila-ui/ui/split")#$1\n\t"github.com/mira-lake/mila-ui/x/shell"#;
    }
  ' && gofmt -w .
```

### Split `ui/status`: service status bars to `ui/statusbar` and `PreferenceField` to `ui/settings`

Discrete service status history bars moved out of `ui/status` into their own
stable package `github.com/mira-lake/mila-ui/ui/statusbar` with redundant `Bar`
prefixes removed, and versioned preference field state (`PreferenceField`,
`PreferenceRef`, `PreferenceRequest`, `PreferenceChange`) moved into
`github.com/mira-lake/mila-ui/ui/settings` alongside `settings.AutoSaveSwitch`.
Task indicators (`Indicator`, `TaskMarker`, `Symbol`, `State`) and `SaveFeedback`
(`SaveState`) remain in `ui/status`. No compatibility
shims or aliases are kept in `ui/status`.

| Previous symbol (`ui/status`) | Current package & symbol |
| --- | --- |
| `Bar` | `statusbar.Bar` (`ui/statusbar`) |
| `BarLegend` | `statusbar.Legend` (`ui/statusbar`) |
| `BarOptions` | `statusbar.Options` (`ui/statusbar`) |
| `BarLegendOptions` | `statusbar.LegendOptions` (`ui/statusbar`) |
| `BarStatusID` | `statusbar.StatusID` (`ui/statusbar`) |
| `BarOperational`, `BarDegraded`, `BarOutage`, `BarMaintenance`, `BarUnknown` | `statusbar.Operational`, `Degraded`, `Outage`, `Maintenance`, `Unknown` (`ui/statusbar`) |
| `BarTone` | `statusbar.Tone` (`ui/statusbar`) |
| `BarToneNeutral`, `BarToneSuccess`, `BarToneWarning`, `BarToneDanger`, `BarToneInfo` | `statusbar.ToneNeutral`, `ToneSuccess`, `ToneWarning`, `ToneDanger`, `ToneInfo` (`ui/statusbar`) |
| `BarStyle` | `statusbar.Style` (`ui/statusbar`) |
| `BarStyleStrip`, `BarStyleBlock` | `statusbar.StyleStrip`, `StyleBlock` (`ui/statusbar`) |
| `BarStatus` | `statusbar.Status` (`ui/statusbar`) |
| `BarSegment` | `statusbar.Segment` (`ui/statusbar`) |
| `BarInspection` (`ActiveStatus`, `Pinned`, `SetPinned`, `Clear`) | `statusbar.Inspection` (`ActiveStatus`, `Pinned`, `SetPinned`, `Clear`) (`ui/statusbar`) |
| `DefaultBarStatuses` | `statusbar.DefaultStatuses` (`ui/statusbar`) |
| `ResolveBarTone` | `statusbar.ResolveTone` (`ui/statusbar`) |
| `CountBarSegments` | `statusbar.CountSegments` (`ui/statusbar`) |
| `PreferenceField[T]` (`Revision`, `Refresh`, `Edit`, `Begin`, `Receive`, `ReceiptDetail`, `Close`, `Closed`, `PendingRequest`) | `settings.PreferenceField[T]` (`ui/settings`) |
| `PreferenceRef`, `PreferenceRequest`, `PreferenceChange` | `settings.PreferenceRef`, `settings.PreferenceRequest`, `settings.PreferenceChange` (`ui/settings`) |

Run the following commands from your module root to migrate callers (then add
`github.com/mira-lake/mila-ui/ui/statusbar` or `github.com/mira-lake/mila-ui/ui/settings`
imports where needed—for example via `goimports -w .`—and remove unused `ui/status` imports):

```sh
git grep -lE '\bstatus\.(Bar|DefaultBarStatuses|CountBarSegments|ResolveBarTone)' -- '*.go' \
  | xargs -r perl -pi -e '
    s#\bstatus\.DefaultBarStatuses\b#statusbar.DefaultStatuses#g;
    s#\bstatus\.CountBarSegments\b#statusbar.CountSegments#g;
    s#\bstatus\.ResolveBarTone\b#statusbar.ResolveTone#g;
    s#\bstatus\.BarLegendOptions\b#statusbar.LegendOptions#g;
    s#\bstatus\.BarLegend\b#statusbar.Legend#g;
    s#\bstatus\.BarOptions\b#statusbar.Options#g;
    s#\bstatus\.BarInspection\b#statusbar.Inspection#g;
    s#\bstatus\.BarSegment\b#statusbar.Segment#g;
    s#\bstatus\.BarStatusID\b#statusbar.StatusID#g;
    s#\bstatus\.BarStatus\b#statusbar.Status#g;
    s#\bstatus\.BarOperational\b#statusbar.Operational#g;
    s#\bstatus\.BarDegraded\b#statusbar.Degraded#g;
    s#\bstatus\.BarOutage\b#statusbar.Outage#g;
    s#\bstatus\.BarMaintenance\b#statusbar.Maintenance#g;
    s#\bstatus\.BarUnknown\b#statusbar.Unknown#g;
    s#\bstatus\.BarTone(Neutral|Success|Warning|Danger|Info)\b#statusbar.Tone$1#g;
    s#\bstatus\.BarTone\b#statusbar.Tone#g;
    s#\bstatus\.BarStyle(Strip|Block)\b#statusbar.Style$1#g;
    s#\bstatus\.BarStyle\b#statusbar.Style#g;
    s#\bstatus\.Bar\b#statusbar.Bar#g;
  ' \
  && git grep -lE '\bstatus\.Preference(Field|Ref|Request|Change)\b' -- '*.go' \
  | xargs -r perl -pi -e 's#\bstatus\.Preference(Field|Ref|Request|Change)\b#settings.Preference$1#g' \
  && gofmt -w .
```

### Split packages (path and identifier changes)

#### `ui/checklist` Todo APIs → `x/todo`

External AI plan controls moved out of `ui/checklist` into `x/todo`, removing package-name stuttering from every moved identifier. General finite checklists (`checklist.TaskChecklist`, `checklist.TaskChecklistItem`, `checklist.TaskChecklistOptions`) stay in `ui/checklist`.

| Previous symbol in `ui/checklist` | New API in `x/todo` |
| --- | --- |
| `TodoList` | `todo.List` |
| `TodoPopover` | `todo.Popover` |
| `TodoRail` | `todo.Rail` |
| `TodoStatus` | `todo.Status` |
| `TodoPending` | `todo.Pending` |
| `TodoInProgress` | `todo.InProgress` |
| `TodoCompleted` | `todo.Completed` |
| `TodoItem` | `todo.Item` |
| `TodoState` | `todo.State` (`IsOpen()`, `SetOpen(open)`, `Dismiss()`) |
| `NewTodoState` | `todo.NewState` |
| `TodoOptions` | `todo.Options` |

`sessioncanvas.CompanionPlanCard` (`x/sessioncanvas`) accepts `ui.ListValue[todo.Item]`.

Run the following command from your module root to rewrite moved `ui/checklist` Todo references and add the `x/todo` import (then remove unused `ui/checklist` imports from files that do not reference `checklist.TaskChecklist*`, for example with `goimports -w .`):

```sh
git grep -lE '\bchecklist\.(NewTodoState|Todo(List|Popover|Rail|Status|Item|State|Options|Pending|InProgress|Completed))\b' -- '*.go' \
  | xargs -r perl -pi -e '
    s#\bchecklist\.NewTodoState\b#todo.NewState#g;
    s#\bchecklist\.Todo(List|Popover|Rail|Status|Item|State|Options|Pending|InProgress|Completed)\b#todo.$1#g;
    s#"github\.com/mira-lake/mila-ui/ui/checklist"#"github.com/mira-lake/mila-ui/ui/checklist"\n\t"github.com/mira-lake/mila-ui/x/todo"#g;
  ' \
  && gofmt -w .
```

#### `x/threadpanel` split into `x/filepanel`, `x/changespanel`, `x/sessioncanvas`, and `x/session`

`x/threadpanel` was split into four focused experimental packages with non-stuttering package-scoped names and zero compatibility aliases:

- `x/filepanel` (base layer, zero `x/*` dependencies): workspace file browser, multi-file editor tabs, and standalone single-file view.
- `x/changespanel` (base layer, zero `x/*` dependencies): multi-file diff stream, revision-bound review tracking, inline review notes, and standalone diff view.
- `x/sessioncanvas` (depends on `x/session`, `x/speechbubble`, `x/todo`): primary reading and virtualized canvases, inline replies, launch dissolve, floating companion panes and cards, environment footer, and cache policy control.
- `x/session` (base layer): receives the four shared collaboration enums (`CollabRelation`, `CollabSubscription`, `CollabDeliveryMode`, `CollabOrigin`) so `x/sessioncanvas` and `x/threadpanel` share them without depending on each other.
- `x/threadpanel` (depends on `x/session`): retains `Overview`, `GitPanel`, `ArtifactsPanel`, `ArtifactView`, `CollaborationPanel`, `PanelHeader`, `PanelFeedbackBar`, and `WideSplitThreshold`.

##### File panel symbols (`x/threadpanel` → `x/filepanel`)

| Previous symbol in `x/threadpanel` | New API in `x/filepanel` |
| --- | --- |
| `FilesPanel` | `filepanel.Panel` |
| `FilesState` | `filepanel.State` |
| `FilesOptions` | `filepanel.Options` |
| `FilesData` | `filepanel.Data` |
| `FilesPrefs` | `filepanel.Prefs` |
| `FilesEditorPrefs` | `filepanel.EditorPrefs` |
| `FilesTreePosition`, `FilesTreeRight`, `FilesTreeLeft` | `filepanel.TreePosition`, `filepanel.TreeRight`, `filepanel.TreeLeft` |
| `FileView`, `FileViewState`, `FileViewOptions` | `filepanel.View`, `filepanel.ViewState`, `filepanel.ViewOptions` |
| `FileDocument` | `filepanel.Document` |
| `FileLocation` | `filepanel.Location` |
| `FileKind`, `FileKindAuto`, `FileKindMarkdown`, `FileKindCode`, `FileKindImage`, `FileKindHTML`, `FileKindBinary` | `filepanel.Kind`, `filepanel.KindAuto`, `filepanel.KindMarkdown`, `filepanel.KindCode`, `filepanel.KindImage`, `filepanel.KindHTML`, `filepanel.KindBinary` |
| `ResolveFileKind` | `filepanel.ResolveKind` |

##### Changes panel symbols (`x/threadpanel` → `x/changespanel`)

| Previous symbol in `x/threadpanel` | New API in `x/changespanel` |
| --- | --- |
| `ChangesPanel` | `changespanel.Panel` |
| `ChangesState` | `changespanel.State` |
| `ChangesOptions` | `changespanel.Options` |
| `ChangesData` | `changespanel.Data` |
| `ChangesPrefs` | `changespanel.Prefs` |
| `FilesTreePosition`, `FilesTreeRight`, `FilesTreeLeft` (when used for `ChangesPrefs.IndexPosition`) | `changespanel.IndexPosition`, `changespanel.IndexRight`, `changespanel.IndexLeft` |
| `ChangeScope`, `ChangeScopeUncommitted`, `ChangeScopeBranch`, `ChangeScopeTurn`, `ChangeScopeCommit` | `changespanel.Scope`, `changespanel.ScopeUncommitted`, `changespanel.ScopeBranch`, `changespanel.ScopeTurn`, `changespanel.ScopeCommit` |
| `ChangeFile` | `changespanel.File` |
| `ChangeFileKind`, `ChangeFileModified`, `ChangeFileAdded`, `ChangeFileDeleted`, `ChangeFileRenamed`, `ChangeFileBinary` | `changespanel.FileKind`, `changespanel.FileModified`, `changespanel.FileAdded`, `changespanel.FileDeleted`, `changespanel.FileRenamed`, `changespanel.FileBinary` |
| `ChangeSelectionRef` | `changespanel.SelectionRef` |
| `ChangeReviewNote` | `changespanel.ReviewNote` |
| `DiffSplitPreference`, `DiffSplitUnified`, `DiffSplitSideBySide` | `changespanel.DiffSplitPreference`, `changespanel.DiffSplitUnified`, `changespanel.DiffSplitSideBySide` |
| `DiffView`, `DiffViewState`, `DiffViewOptions` | `changespanel.DiffView`, `changespanel.DiffViewState`, `changespanel.DiffViewOptions` |

##### Session canvas, launch, and companion symbols (`x/threadpanel` → `x/sessioncanvas`)

| Previous symbol in `x/threadpanel` | New API in `x/sessioncanvas` |
| --- | --- |
| `SessionCanvas`, `SessionCanvasState`, `SessionCanvasOptions` | `sessioncanvas.Canvas`, `sessioncanvas.State`, `sessioncanvas.Options` |
| `SessionCanvasDefaultMaxWidth`, `SessionCanvasDefaultLeftRailTop`, `SessionCanvasDefaultLeftRailLeft`, `SessionCanvasDefaultLeftRailMinWidth`, `SessionCanvasDefaultLeftRailClearance` | `sessioncanvas.DefaultMaxWidth`, `sessioncanvas.DefaultLeftRailTop`, `sessioncanvas.DefaultLeftRailLeft`, `sessioncanvas.DefaultLeftRailMinWidth`, `sessioncanvas.DefaultLeftRailClearance` |
| `SessionListCanvas` | `sessioncanvas.ListCanvas` |
| `SessionReply`, `SessionReplyOptions` | `sessioncanvas.Reply`, `sessioncanvas.ReplyOptions` |
| `TranslationToggle`, `TranslationToggleOptions`, `TranslationToggleLabels`, `TranslationView`, `TranslationViewTranslated`, `TranslationViewOriginal` | `sessioncanvas.TranslationToggle`, `sessioncanvas.TranslationToggleOptions`, `sessioncanvas.TranslationToggleLabels`, `sessioncanvas.TranslationView`, `sessioncanvas.TranslationViewTranslated`, `sessioncanvas.TranslationViewOriginal` |
| `SessionEnvFooter`, `SessionEnvFooterOptions` | `sessioncanvas.EnvFooter`, `sessioncanvas.EnvFooterOptions` |
| `SessionEnvRestoreButton`, `SessionEnvRestoreOptions` | `sessioncanvas.EnvRestoreButton`, `sessioncanvas.EnvRestoreOptions` |
| `LaunchCanvas`, `LaunchState`, `LaunchCanvasOptions`, `LaunchMode`, `LaunchModeChat`, `LaunchModeCLI`, `LaunchCanvasDefaultMaxWidth` | `sessioncanvas.LaunchCanvas`, `sessioncanvas.LaunchState`, `sessioncanvas.LaunchCanvasOptions`, `sessioncanvas.LaunchMode`, `sessioncanvas.LaunchModeChat`, `sessioncanvas.LaunchModeCLI`, `sessioncanvas.LaunchCanvasDefaultMaxWidth` |
| `CompanionPane`, `CompanionState`, `CompanionOptions`, `CompanionPrefs`, `CompanionCard`, `CompanionLabels`, `CompanionMetrics`, `ResolveCompanionMetrics`, `CompanionDefaultWidth`..`CompanionDefaultOverlayWidth` | `sessioncanvas.CompanionPane`, `sessioncanvas.CompanionState`, `sessioncanvas.CompanionOptions`, `sessioncanvas.CompanionPrefs`, `sessioncanvas.CompanionCard`, `sessioncanvas.CompanionLabels`, `sessioncanvas.CompanionMetrics`, `sessioncanvas.ResolveCompanionMetrics`, `sessioncanvas.CompanionDefaultWidth`..`sessioncanvas.CompanionDefaultOverlayWidth` |
| `EnvironmentCard`, `EnvironmentCardOptions`, `EnvironmentCardLabels`, `CompanionCollabCard`, `CompanionCollabCardOptions`, `CompanionCollabCardLabels`, `WorkerItem`, `CompanionPlanCard`, `CompanionPlanCardOptions`, `CompanionPlanCardLabels` | `sessioncanvas.EnvironmentCard`, `sessioncanvas.EnvironmentCardOptions`, `sessioncanvas.EnvironmentCardLabels`, `sessioncanvas.CompanionCollabCard`, `sessioncanvas.CompanionCollabCardOptions`, `sessioncanvas.CompanionCollabCardLabels`, `sessioncanvas.WorkerItem`, `sessioncanvas.CompanionPlanCard`, `sessioncanvas.CompanionPlanCardOptions`, `sessioncanvas.CompanionPlanCardLabels` |
| `CachePolicyControl`, `CachePolicyState`, `CachePolicyOptions`, `CachePolicyLabels`, `CachePolicyMode`, `CachePolicyOff`, `CachePolicyAutoCompact`, `CachePolicyKeepWarm` | `sessioncanvas.CachePolicyControl`, `sessioncanvas.CachePolicyState`, `sessioncanvas.CachePolicyOptions`, `sessioncanvas.CachePolicyLabels`, `sessioncanvas.CachePolicyMode`, `sessioncanvas.CachePolicyOff`, `sessioncanvas.CachePolicyAutoCompact`, `sessioncanvas.CachePolicyKeepWarm` |

##### Shared collaboration enums (`x/threadpanel` → `x/session`)

| Previous symbol in `x/threadpanel` | New API in `x/session` |
| --- | --- |
| `CollabRelation`, `CollabRelationParent`, `CollabRelationCurrent`, `CollabRelationSibling`, `CollabRelationChildSession`, `CollabRelationSubagent` | `session.CollabRelation`, `session.CollabRelationParent`, `session.CollabRelationCurrent`, `session.CollabRelationSibling`, `session.CollabRelationChildSession`, `session.CollabRelationSubagent` |
| `CollabSubscription`, `CollabSubscriptionSubscribed`, `CollabSubscriptionUnwatched` | `session.CollabSubscription`, `session.CollabSubscriptionSubscribed`, `session.CollabSubscriptionUnwatched` |
| `CollabDeliveryMode`, `CollabDeliveryQueued`, `CollabDeliveryImmediate` | `session.CollabDeliveryMode`, `session.CollabDeliveryQueued`, `session.CollabDeliveryImmediate` |
| `CollabOrigin`, `CollabOriginFresh`, `CollabOriginFork`, `CollabOriginCrossModelFork` | `session.CollabOrigin`, `session.CollabOriginFresh`, `session.CollabOriginFork`, `session.CollabOriginCrossModelFork` |

##### Manual changes (runtime defaults and split types)

The following changes either do not produce compile errors or cannot be disambiguated mechanically and must be reviewed manually:

| Old value or usage | New value or API | Affected host usage |
| --- | --- | --- |
| `"threadpanel-files"` | `"filepanel"` (`filepanel.DefaultSource`) | Dispatching on `filetree.FileRef.Source` (default `filepanel.State.Tree.Ref.Source`) and calling `imageviewer.State.Invalidate` with `imageviewer.Origin` for `filepanel.Panel` thumbnails |
| `"threadpanel-file-view"` | `"filepanel-view"` (`filepanel.DefaultViewSource`) | Calling `imageviewer.State.Invalidate` with `imageviewer.Origin` or matching the default `filepanel.ViewOptions.OriginSource` on `filepanel.View` thumbnails |
| `FilesTreePosition`, `FilesTreeRight`, `FilesTreeLeft` assigned to `ChangesPrefs.IndexPosition` | `changespanel.IndexPosition`, `changespanel.IndexRight`, `changespanel.IndexLeft` | The mechanical rewrite maps `FilesTree*` to `filepanel.Tree*`; manually update `changespanel.Prefs.IndexPosition` sites (and prune unused `x/filepanel` imports if `FilesTree*` was the only match) |

Run the following command from your module root to rewrite moved `x/threadpanel` references and imports (if a file passes `FilesTreePosition`/`FilesTreeRight`/`FilesTreeLeft` to `changespanel.Prefs.IndexPosition`, update those sites manually to `changespanel.IndexPosition`/`changespanel.IndexRight`/`changespanel.IndexLeft` as noted above):

```sh
git grep -l '\bthreadpanel\.' -- '*.go' \
  | xargs -r perl -0777 -pi -e '
    my %need;
    $need{session} = 1 if s#\bthreadpanel\.(Collab(?:Relation|Subscription|Delivery|Origin)\w*)\b#session.$1#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesPanel\b#filepanel.Panel#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesState\b#filepanel.State#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesOptions\b#filepanel.Options#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesData\b#filepanel.Data#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesPrefs\b#filepanel.Prefs#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesEditorPrefs\b#filepanel.EditorPrefs#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesTreePosition\b#filepanel.TreePosition#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesTreeRight\b#filepanel.TreeRight#g;
    $need{filepanel} |= s#\bthreadpanel\.FilesTreeLeft\b#filepanel.TreeLeft#g;
    $need{filepanel} |= s#\bthreadpanel\.FileViewState\b#filepanel.ViewState#g;
    $need{filepanel} |= s#\bthreadpanel\.FileViewOptions\b#filepanel.ViewOptions#g;
    $need{filepanel} |= s#\bthreadpanel\.FileView\b#filepanel.View#g;
    $need{filepanel} |= s#\bthreadpanel\.FileDocument\b#filepanel.Document#g;
    $need{filepanel} |= s#\bthreadpanel\.FileLocation\b#filepanel.Location#g;
    $need{filepanel} |= s#\bthreadpanel\.ResolveFileKind\b#filepanel.ResolveKind#g;
    $need{filepanel} |= s#\bthreadpanel\.FileKind(Auto|Markdown|Code|Image|HTML|Binary)?\b#filepanel.Kind$1#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangesPanel\b#changespanel.Panel#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangesState\b#changespanel.State#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangesOptions\b#changespanel.Options#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangesData\b#changespanel.Data#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangesPrefs\b#changespanel.Prefs#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangeScope(Uncommitted|Branch|Turn|Commit)?\b#changespanel.Scope$1#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangeFileKind\b#changespanel.FileKind#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangeFile(Modified|Added|Deleted|Renamed|Binary)?\b#changespanel.File$1#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangeSelectionRef\b#changespanel.SelectionRef#g;
    $need{changespanel} |= s#\bthreadpanel\.ChangeReviewNote\b#changespanel.ReviewNote#g;
    $need{changespanel} |= s#\bthreadpanel\.DiffSplit(Preference|Unified|SideBySide)\b#changespanel.DiffSplit$1#g;
    $need{changespanel} |= s#\bthreadpanel\.DiffView(State|Options)?\b#changespanel.DiffView$1#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionCanvasDefault(\w+)\b#sessioncanvas.Default$1#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionCanvasState\b#sessioncanvas.State#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionCanvasOptions\b#sessioncanvas.Options#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionCanvas\b#sessioncanvas.Canvas#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionListCanvas\b#sessioncanvas.ListCanvas#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionReply(Options)?\b#sessioncanvas.Reply$1#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionEnvFooter(Options)?\b#sessioncanvas.EnvFooter$1#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.SessionEnvRestore(Button|Options)\b#sessioncanvas.EnvRestore$1#g;
    $need{sessioncanvas} |= s#\bthreadpanel\.(Launch\w+|Companion\w*|ResolveCompanionMetrics|EnvironmentCard\w*|WorkerItem|Translation\w+|CachePolicy\w+)\b#sessioncanvas.$1#g;
    my @add;
    for my $p (qw(filepanel changespanel sessioncanvas session)) {
      push @add, "\t\"github.com/mira-lake/mila-ui/x/$p\"" if $need{$p} && !m#"github\.com/mira-lake/mila-ui/x/\Q$p\E"#;
    }
    if (@add) {
      s#^import[ \t]+("github\.com/mira-lake/mila-ui/x/threadpanel")[ \t]*$#import (\n\t$1\n)#m;
      my $ins = join("\n", @add);
      s#("github\.com/mira-lake/mila-ui/x/threadpanel")#$1\n$ins#;
    }
    if (!/\bthreadpanel\./) {
      s#^[ \t]*"github\.com/mira-lake/mila-ui/x/threadpanel"\n##m;
    }
  ' && gofmt -w .
```

#### Goal popover and model selection

Use `github.com/mira-lake/mila-ui/x/goal` for [goal status](../components/goal.md)
and `github.com/mira-lake/mila-ui/x/modelpicker` for [model selection and reasoning bars](../components/model-selector.md).
The editor stays in `x/composer`. Its `ToolbarOptions.Execution` now takes
`modelpicker.Options`. Numeric sliders stay in `ui/slider`.

| Previous package | Previous symbols | Replacement |
| --- | --- | --- |
| `x/composer` | `GoalPopover`, `GoalStatus`, `GoalState`, `GoalOptions` | `goal.Popover`, `Status`, `State`, `Options` |
| `x/composer` | `GoalInactive`, `GoalActive`, `GoalPaused`, `GoalCompleted`, `GoalStopped` | `goal.Inactive`, `Active`, `Paused`, `Completed`, `Stopped` |
| `x/composer` | `ExecutionPicker`, `ExecutionPanel`, `ExecutionState`, `ExecutionOptions` | `modelpicker.Picker`, `Panel`, `State`, `Options` |
| `x/composer` | `ExecutionModel`, `ExecutionProvider`, `ExecutionProviderFavorites` | `modelpicker.Model`, `Provider`, `ProviderFavorites` |
| `x/composer` | `ExecutionSpeedMode`, `ExecutionLevelContext`, `ExecutionLevelRenderer` | `modelpicker.SpeedMode`, `LevelContext`, `LevelRenderer` |
| `x/composer` | `ExecutionPermission`, `ExecutionPermissionTone` | `modelpicker.Permission`, `PermissionTone` |
| `x/composer` | `PermissionToneDefault`, `PermissionToneMuted`, `PermissionToneWarning`, `PermissionToneDanger`, `ReasoningLevelRenderer`, `UltrafastIcon` | Same names under `modelpicker` |
| `ui/slider` | `ReasoningSlider`, `ReasoningSliderOptions` | `modelpicker.ReasoningSlider`, `ReasoningSliderOptions` |
| `ui/slider` | `BasicReasoningSlider`, `BasicReasoningSliderOptions`, `ReasoningLevel` | `modelpicker.BasicSlider`, `BasicSliderOptions`, `Level` |
| `ui/slider` | `ReasoningSpeed`, `ReasoningSpeedStandard`, `ReasoningSpeedFast`, `ReasoningSpeedUltrafast` | `modelpicker.Speed`, `SpeedStandard`, `SpeedFast`, `SpeedUltrafast` |
| `ui/slider` | `ReasoningBarControlHeight`, `ReasoningBarTrackHeight`, `ReasoningBarGap`, `ReasoningBarLabelHeight`, `ReasoningBarTotalHeight` | `modelpicker.BarControlHeight`, `BarTrackHeight`, `BarGap`, `BarLabelHeight`, `BarTotalHeight` |

Keep each state at a stable address. Both states retain `SetOpen`, `Refresh`
and `Dismiss`. The model picker state also retains `SetQuery`.
`modelpicker.Options.HasChoices()` reports whether the catalog has entries.
Replace `CompactTrigger: true` with `CompactTrigger: prop.True` or supply
a live getter such as `narrow.Get`. Omit the field for the default width.
The inline panel ignores this option.

Run this from a consuming Git module with standard import names and one
import path per line. Review aliases and local names that shadow packages
separately. The command skips comments and string literals.

```sh
git grep -lzE '\b(composer|slider)\.' -- '*.go' |
  xargs -0 -r perl -0777 -pi -e '
    my $root = "github.com/mira-lake/mila-ui";
    my $import = qr{^([ \t]*(?:import[ \t]+)?)"\Q$root\E/(x/composer|ui/slider|x/goal|x/modelpicker)"[ \t]*(?://[^\n]*)?\n}m;
    my $literal = qr{//[^\n]*|/\*.*?\*/| \x60[^\x60]*\x60 | "(?:\\.|[^"\\])*" | \x27(?:\\.|[^\x27\\])*\x27}sx;
    my %have;
    while (/$import|$literal/g) { $have{$2} = 1 if defined $2 }
    my ($goal, $picker, $bar);
    if ($have{"x/composer"}) {
      $goal = s#$literal(*SKIP)(*F)|\bcomposer\.Goal(Popover|Status|State|Options|Inactive|Active|Paused|Completed|Stopped)\b#goal.$1#g;
      $picker = s#$literal(*SKIP)(*F)|\bcomposer\.Execution(Picker|Panel|State|Options|Model|ProviderFavorites|Provider|PermissionTone|Permission|SpeedMode|LevelContext|LevelRenderer)\b#modelpicker.$1#g;
      $picker += s#$literal(*SKIP)(*F)|\bcomposer\.(PermissionTone(?:Default|Muted|Warning|Danger)|ReasoningLevelRenderer|UltrafastIcon)\b#modelpicker.$1#g;
    }
    if ($have{"ui/slider"}) {
      $bar = s#$literal(*SKIP)(*F)|\bslider\.(ReasoningSlider(?:Options)?)\b#modelpicker.$1#g;
      $bar += s#$literal(*SKIP)(*F)|\bslider\.BasicReasoningSlider(Options)?\b#modelpicker.BasicSlider$1#g;
      $bar += s#$literal(*SKIP)(*F)|\bslider\.Reasoning(Level|Speed(?:Standard|Fast|Ultrafast)?|Bar(?:ControlHeight|TrackHeight|Gap|LabelHeight|TotalHeight))\b#modelpicker.$1#g;
    }
    my $code = $_;
    $code =~ s#$literal# #g;
    my $update = sub {
      my ($line, $prefix, $path) = @_;
      my $composer = $path eq "x/composer";
      return $line unless $composer ? ($goal || $picker) : ($path eq "ui/slider" && $bar);
      my $out = "";
      $out .= qq{$prefix"$root/x/goal"\n} if $composer && $goal && !$have{"x/goal"};
      $out .= qq{$prefix"$root/x/modelpicker"\n} if ($composer ? $picker : $bar) && !$have{"x/modelpicker"}++;
      my $name = $composer ? "composer" : "slider";
      return $out . ($code =~ /\b$name\s*\./ ? $line : "");
    };
    s#$import|$literal#defined($2) ? $update->($&, $1, $2) : $&#ge;

#### Turn changes summary card split (`ui/diffviewer` → `x/turnchanges`)

End-of-turn file-change summary cards moved out of `ui/diffviewer` into the experimental base-layer package `github.com/mira-lake/mila-ui/x/turnchanges` with non-stuttering package-scoped names and zero compatibility aliases. `ui/diffviewer` retains `DiffViewer`, `Options`, `DiffStats`, `DiffStatsOptions`, `DiffCounts`, `CountsValue`, `StatsStatus`, and `StatsVariant`, and adds `diffviewer.ReadOnlyPreview` with `diffviewer.PreviewOptions` for isolated read-only mirroring of a caller's `*editor.DiffState`.

| Previous symbol (`github.com/mira-lake/mila-ui/ui/diffviewer`) | New symbol (`github.com/mira-lake/mila-ui/x/turnchanges`) |
| --- | --- |
| `TurnChanges` | `turnchanges.Card` |
| `TurnChangesState` (`FileExpanded`, `SetFileExpanded`, `ToggleFile`, `CollapseFiles`, `Refresh`) | `turnchanges.State` (`FileExpanded`, `SetFileExpanded`, `ToggleFile`, `CollapseFiles`, `Refresh`) |
| `TurnChangesOptions` | `turnchanges.Options` |
| `FileChange` | `turnchanges.FileChange` |
| `FileChangeKind` | `turnchanges.FileChangeKind` |
| `FileModified`, `FileAdded`, `FileDeleted`, `FileRenamed` | `turnchanges.FileModified`, `turnchanges.FileAdded`, `turnchanges.FileDeleted`, `turnchanges.FileRenamed` |

`turnchanges.FileChange.Stats` and `turnchanges.Options.Total` continue to use `diffviewer.DiffCounts` from `github.com/mira-lake/mila-ui/ui/diffviewer`.

Run the following command from your module root to update references and imports across Go source files (files that still reference `diffviewer.DiffCounts`, `diffviewer.Stats*`, `diffviewer.DiffViewer`, `diffviewer.ReadOnlyPreview`, or `diffviewer.DiffStats` keep `"github.com/mira-lake/mila-ui/ui/diffviewer"` alongside `"github.com/mira-lake/mila-ui/x/turnchanges"`):

```sh
git grep -lE '\bdiffviewer\.(TurnChanges(State|Options)?|FileChange(Kind)?|File(Modified|Added|Deleted|Renamed))\b' -- '*.go' \
  | xargs -r perl -0777 -pi -e '
    s#\bdiffviewer\.TurnChangesState\b#turnchanges.State#g;
    s#\bdiffviewer\.TurnChangesOptions\b#turnchanges.Options#g;
    s#\bdiffviewer\.TurnChanges\b#turnchanges.Card#g;
    s#\bdiffviewer\.FileChangeKind\b#turnchanges.FileChangeKind#g;
    s#\bdiffviewer\.FileChange\b#turnchanges.FileChange#g;
    s#\bdiffviewer\.File(Modified|Added|Deleted|Renamed)\b#turnchanges.File$1#g;
    my $has_tc = m#"github\.com/mira-lake/mila-ui/x/turnchanges"#;
    if (!/\bdiffviewer\./) {
      if ($has_tc) {
        s#^[ \t]*(?:import[ \t]+)?"github\.com/mira-lake/mila-ui/ui/diffviewer"\n##m;
      } else {
        s#"github\.com/mira-lake/mila-ui/ui/diffviewer"#"github.com/mira-lake/mila-ui/x/turnchanges"#;
      }
    } elsif (!$has_tc) {
      s#^import[ \t]+("github\.com/mira-lake/mila-ui/ui/diffviewer")[ \t]*$#import (\n\t$1\n)#m;
      s#("github\.com/mira-lake/mila-ui/ui/diffviewer")#$1\n\t"github.com/mira-lake/mila-ui/x/turnchanges"#;
    }
  ' && gofmt -w .
```

See [Theming and display](theming-and-display.md) for host wiring.

#### Usage and context meters

The former `github.com/mira-lake/mila-ui/x/meter` package has split into
stable resource meters and experimental context meters. Composition tracks
moved alongside the other capacity bars. All names below keep their spelling.

| Previous package | New package | Symbols |
| --- | --- | --- |
| `x/meter` | `ui/meter` | `UsageMeter`, `UsageMeterOptions`, `UsageSegment`, `UsageColor` |
| `x/meter` | `ui/meter` | `CapacityBar`, `CapacityBarOptions`, `CapacityBarSize`, `CapacityBarDefault`, `CapacityBarCompact`, `CapacityBarRegular` |
| `x/meter` | `ui/meter` | `CapacityReading`, `CapacityReadingOptions`, `ReadingRow`, `ReadingRowOptions`, `CapacityLegend`, `CapacityLegendOptions` |
| `x/meter` | `ui/meter` | `BarStrip`, `BarStripOptions`, `BarStripItem` |
| `x/meter` | `x/contextmeter` | `ContextCapacity`, `ContextCapacityOptions`, `ContextCapacityState`, `NewContextCapacityState`, `ContextCapacityTrack` |
| `x/meter` | `x/contextmeter` | `ContextPercent`, `ContextPercentColor`, `ContextRatio`, `ContextRing`, `ContextUsage`, `ContextWindow`, `ContextWindowOptions` |
| `x/meter` | `x/contextmeter` | `ContextSnapshot`, `ContextAmount`, `ContextCategory`, `ContextRead`, `ContextRef` |
| `x/meter` | `x/contextmeter` | `ContextCompaction`, `ContextCompactionTarget`, `ContextCompactionPhase`, `ContextCompactionIdle`, `ContextCompactionRunning`, `ContextCompactionDone`, `ContextCompactionFailed`, `ContextCompactionCancelled` |
| `ui/status` | `ui/meter` | `CompositionTrack`, `CompositionOptions`, `CompositionPart` |

For example, `meter.UsageMeter` keeps its qualifier and the former `ContextWindow`
becomes `contextmeter.ContextWindow`. All twelve methods on
`ContextCapacityState` stay with the type. Composer toolbar state and read
callbacks now use `contextmeter.ContextCapacityState` and `contextmeter.ContextRead`.

For files with default import names, run this in each affected directory.
It handles single imports and grouped imports, including files that use both
kinds of meter. Update aliases, dot imports and local name collisions manually.

```sh
gofmt -w ./*.go &&
perl -0777 -pi -e '
  my $base = "github.com/mira-lake/mila-ui";
  my $import = qr{^([ \t]*(?:import[ \t]+)?)"\Q$base\E/(x/meter|ui/status|ui/meter|x/contextmeter)"([ \t]*(?://[^\n]*|/\*[^\n]*?\*/[ \t]*)?)$}m;
  my $literal = qr{//[^\n]*|/\*.*?\*/|\x60[^\x60]*\x60|"(?:\\.|[^"\\])*"|\x27(?:\\.|[^\x27\\])*\x27}sx;
  my %have;
  while (/$import|$literal/g) { $have{$2} = 1 if defined $2 }
  my ($general, $context, $composition, $keep);
  s#$literal(*SKIP)(*F)|(?<![.\w])(meter|status)\.([A-Z]\w*)#
    my ($pkg, $name) = ($1, $2);
    if ($pkg eq "meter" && $have{"x/meter"}) {
      if ($name =~ /^(?:New)?Context/) { $context = 1; $pkg = "contextmeter" }
      else { $general = 1 }
    } elsif ($pkg eq "status" && $have{"ui/status"}) {
      if ($name =~ /^Composition(?:Track|Options|Part)$/) { $composition = 1; $pkg = "meter" }
      else { $keep = 1 }
    }
    "$pkg.$name"
  #ge;
  my $update = sub {
    my ($line, $prefix, $path, $comment) = @_;
    my @paths;
    if ($path eq "x/meter") {
      push @paths, "ui/meter" if $general && !$have{"ui/meter"}++;
      push @paths, "x/contextmeter" if $context && !$have{"x/contextmeter"}++;
    } elsif ($path eq "ui/status" && $composition) {
      push @paths, "ui/status" if $keep;
      push @paths, "ui/meter" unless $have{"ui/meter"}++;
    } else { return $line }
    return $comment unless @paths;
    my @lines = map { qq{$prefix"$base/$_"} } @paths;
    $lines[0] .= $comment;
    return join "\n", @lines;
  };
  s#$import|$literal#defined($2) ? $update->($&, $1, $2, $3) : $&#ge;
' ./*.go && gofmt -w ./*.go
```
