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
| `filepanel.Options.OnSave` and `filepanel.ViewOptions.OnSave` taking two strings | Accept `req filepanel.SaveRequest` and `complete func(revision string, err error)`. Write `req.Content` to `req.Path` against `req.Revision`. Each state sends one write at a time per document. Call complete once on the UI thread with the new revision (required if changed) or a non-nil error. Publish snapshots before or after completion. |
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

For a package split, migrate one file at a time.

1. Rewrite selectors first. The examples below use `view.go` and default
   package names. Substitute your filename and repeat the rule for each
   symbol you use from the tables. `gofmt -r` matches Go syntax and leaves
   string literals and comment text alone. It cannot resolve names. Check
   import aliases and shadowed package names before applying a rule. Edit
   ambiguous uses and dot imports by hand.
2. Update the imports separately with `goimports` or by hand. Use the paths
   in the tables under `github.com/mira-lake/mila-ui/`. Keep the original
   import if the file still uses that package. Verify the selected paths
   when multiple packages share a name.
3. Review the diff, then build and test the affected packages.

### Moved packages (import path change only)

Package names and all exported types, functions, constants, and methods remain identical; update only the import path:

| Previous import path | New import path |
| --- | --- |
| `github.com/mira-lake/mila-ui/ui/inlineedit` | `github.com/mira-lake/mila-ui/x/inlineedit` |
| `github.com/mira-lake/mila-ui/ui/messagenav` | `github.com/mira-lake/mila-ui/x/messagenav` |
| `github.com/mira-lake/mila-ui/ui/speechbubble` | `github.com/mira-lake/mila-ui/x/speechbubble` |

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

```sh
gofmt -r 'card.ToolCall -> toolcall.ToolCall' -w view.go
gofmt -r 'card.ToolCallOptions -> toolcall.Options' -w view.go
```

If the file still uses `card.ExpandableCard`, keep its `ui/card` import and add
`github.com/mira-lake/mila-ui/x/toolcall` in a grouped import declaration.

### Removed APIs and replacements

| Package | Removed symbols | Replacement |
| --- | --- | --- |
| `ui/markdown` | `MediaCard`, `ImagePreviewSurface`, `ImagePreview`, `MediaItem`, `MediaRef`, `MediaRequest`, `MediaAvailability`, `MediaReady`, `MediaLoading`, `MediaMissing`, `MediaFailed`, `MediaDenied`, `MediaUnsupported`, `MediaPartial` | Use `ui/imageviewer` (`imageviewer.Thumbnail`, `imageviewer.Viewer`, `imageviewer.State`) for single-image zoom inspection and compose attachment cards in the host (or `speechbubble.Attachment` in `x/speechbubble`). `ImagePreview.Scroll()` has no equivalent. Replace `ImagePreview.Invalidate(ref)` with `imageviewer.State.Invalidate(origin)`, which takes an `imageviewer.Origin` and returns a `bool` indicating whether it closed the matching viewer. |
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

```sh
gofmt -r 'split.ShellLayout -> shell.Layout' -w view.go
gofmt -r 'split.ShellLayoutOptions -> shell.Options' -w view.go
gofmt -r 'split.ShellLayoutSlots -> shell.Slots' -w view.go
```

Replace the `ui/split` import with `x/shell` if only shell calls remain.
Keep both imports when the file also uses `split.Layout` or window chrome.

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

```sh
gofmt -r 'status.Bar -> statusbar.Bar' -w view.go
gofmt -r 'status.BarSegment -> statusbar.Segment' -w view.go
gofmt -r 'status.BarOptions -> statusbar.Options' -w view.go
gofmt -r 'status.PreferenceField -> settings.PreferenceField' -w view.go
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

```sh
gofmt -r 'checklist.TodoList -> todo.List' -w view.go
gofmt -r 'checklist.TodoItem -> todo.Item' -w view.go
gofmt -r 'checklist.TodoOptions -> todo.Options' -w view.go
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
| `FilesTreePosition`, `FilesTreeRight`, `FilesTreeLeft` (for `ChangesPrefs.IndexPosition` or the result of `ChangesPrefs.EffectiveIndexPosition()`) | `changespanel.IndexPosition`, `changespanel.IndexRight`, `changespanel.IndexLeft` |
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
| `FilesTreePosition`, `FilesTreeRight`, `FilesTreeLeft` used with `ChangesPrefs.IndexPosition` or `ChangesPrefs.EffectiveIndexPosition()` | `changespanel.IndexPosition`, `changespanel.IndexRight`, `changespanel.IndexLeft` | Update assignments, return types, comparisons and switch cases. `changespanel.Prefs.EffectiveIndexPosition()` returns `changespanel.IndexPosition`. |

Rewrite the unambiguous selectors first.

```sh
gofmt -r 'threadpanel.FilesPrefs -> filepanel.Prefs' -w view.go
gofmt -r 'threadpanel.ChangesPrefs -> changespanel.Prefs' -w view.go
gofmt -r 'threadpanel.SessionCanvas -> sessioncanvas.Canvas' -w view.go
gofmt -r 'threadpanel.CollabRelation -> session.CollabRelation' -w view.go
```

Choose the position type by hand at each use. For a change index, set
`prefs.IndexPosition = changespanel.IndexLeft` and compare
`prefs.EffectiveIndexPosition() == changespanel.IndexLeft`. For a file tree,
set `prefs.TreePosition = filepanel.TreeLeft` and compare
`prefs.EffectiveTreePosition() == filepanel.TreeLeft`. The two methods return
distinct types even when both panels are docked on the same side.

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

```sh
gofmt -r 'composer.GoalPopover -> goal.Popover' -w view.go
gofmt -r 'composer.GoalOptions -> goal.Options' -w view.go
gofmt -r 'composer.ExecutionPicker -> modelpicker.Picker' -w view.go
gofmt -r 'composer.ExecutionOptions -> modelpicker.Options' -w view.go
gofmt -r 'slider.BasicReasoningSlider -> modelpicker.BasicSlider' -w view.go
gofmt -r 'slider.BasicReasoningSliderOptions -> modelpicker.BasicSliderOptions' -w view.go
gofmt -r 'slider.ReasoningLevel -> modelpicker.Level' -w view.go
```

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

```sh
gofmt -r 'diffviewer.TurnChanges -> turnchanges.Card' -w view.go
gofmt -r 'diffviewer.TurnChangesState -> turnchanges.State' -w view.go
gofmt -r 'diffviewer.TurnChangesOptions -> turnchanges.Options' -w view.go
gofmt -r 'diffviewer.FileChange -> turnchanges.FileChange' -w view.go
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

For a file with both resource and context meters, change the context selectors first.

```sh
gofmt -r 'meter.ContextWindow -> contextmeter.ContextWindow' -w view.go
gofmt -r 'meter.ContextWindowOptions -> contextmeter.ContextWindowOptions' -w view.go
gofmt -r 'status.CompositionTrack -> meter.CompositionTrack' -w view.go
gofmt -r 'status.CompositionOptions -> meter.CompositionOptions' -w view.go
gofmt -r 'status.CompositionPart -> meter.CompositionPart' -w view.go
```

Replace the old meter import with `github.com/mira-lake/mila-ui/ui/meter` for
resource meters and composition tracks. Add `github.com/mira-lake/mila-ui/x/contextmeter`
for context controls. A file that uses only context controls needs only the latter.
