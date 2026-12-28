---
name: mila-ui
description: Choose and compose Mila UI themes, native MyGo controls, shared layouts, and experimental domain widgets from github.com/mira-lake/mila-ui/ui/* and github.com/mira-lake/mila-ui/x/*. Use for MyGo interfaces consuming this library. Applications own their data, persistence and execution.
---

# Mila UI Skill

Import stable components from `github.com/mira-lake/mila-ui/ui/<component>` and experimental domain/shell packages from `github.com/mira-lake/mila-ui/x/<component>`. Use the MyGo version pinned in `go.mod` (`v1.0.0-beta.17`) and build with `CGO_ENABLED=0` without local SDK `replace` overrides.

## 1. Quick Setup

Retain one `theme.Appearance` per window, created with `theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})`. In the view, import MyGo’s `ui` and `style` packages and install the appearance before mounting the controls.

```go
theme.AdoptAppearance(app)
ui.Column().Style(
    theme.Style(func(tok *theme.Tokens) style.Attr { return tok.PanelStyle() }),
    style.Padding(theme.SpaceGroup),
).Children(func() {
    ui.Text("Session").Style(theme.TextRoleStyle(theme.TextSubheading),
        style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Primary })))
})
```

See [references/theme-and-tokens.md](references/theme-and-tokens.md) and the `ui/theme` package for Light, Dark, OLED Black, High Contrast, and IDE syntax palettes.

## 2. Component Selection Decision Trees

### Overlays & Popups ([patterns-overlays.md](references/patterns-overlays.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Short plain hover label | `ui.Element.Tooltip` | Native hint only; no layout or focus |
| Read-only rich preview on hover/focus | `hovercard.HoverCard` | Read-only by default. Set `Interactive: true` for an interactive panel |
| Contextual `?` / `i` help & shortcut bubble | `helptip.HelpTip` | Lightweight Markdown + divider-separated groups |
| Floating circular quick-action cluster (fan, 90° corner, vertical stack) | `actioncluster.Cluster` (`ActionCluster-01`–`03`) | Host owns `open *ui.Signal[bool]`; liquid adhesion, optional `1`/`2`/`3` key badges & `HoverOpen` |
| Anchored interactive controls | `surface.Popover` / `PopoverWith` | Host owns `open *ui.Signal[bool]` and dismissal |
| Anchored rename / quick form w/ helpers | `floatingpanel.Panel` / `TextPanel` | Retain `State`; call `State.Dismiss()` |
| Content-sized modal task or form | `surface.Dialog` | Explicit submit/cancel; host validates |
| Destructive or irreversible confirm | `surface.AlertDialog` | Backdrop stays open; cancel `AutoFocus` |
| Window-edge inspector or multi-step sheet | `surface.Drawer` | Left/right edge (`DrawerLeft` / `DrawerRight`) |
| Collapsible push or persistent edge overlay panel | `motion.PanelReveal` (`PanelReveal-01`) | Four physical edges, retained state, shared with `shell.Layout` (`x/shell`) |
| Interactive hexagonal honeycomb surface backdrop | `backdrop.Hexagon` (`Backdrop-01`) | Zero idle frames, single-cell hover glow with 1s fade, optional perimeter falloff |

### Inputs & Choices ([patterns-forms.md](references/patterns-forms.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Single-line text, floating-label, password or number | `input.Input` / `input.PasswordInput` (`ui/input`), `floatinput.Input` (`ui/floatinput`), `numberinput.NumberInput` / `DecimalInput` / `AutoValue` (`ui/numberinput`) | Bind `*ui.Signal[string]` and keep it stable |
| Verification code (OTP) | `codeinput.Input` | Retain the `*codeinput.State` returned by `codeinput.NewState(length)` |
| Multi-line prose or notes | `textarea.TextArea` | Enter inserts newline; host actions outside |
| Click/F2 in-place object rename | `editabletext.Text` | Bind `Source` ID/revision + retained `State` |
| Free-text or suggested tag chips | `taginput.Input` | Nil `Suggestions` = free entry; non-nil = pick/create |
| Plaintext `.env` / key-value pairs | `enveditor.Editor` | Unique stable row IDs; sync full list |
| Dropdown, search, or tree selection | `picker.Select` / `MultiSelect` / `TreeSelect` | Typing filters only; never invents options |
| Async directory or file path selection | `pathpicker.Browser` / `PathPickerDialog` / `PathInput` | Handle `OnLoadDirectory` and echo `RequestID` to `ApplyDirectoryResult`. Stale replies are discarded. Call `State.Close()` on retirement |
| 2–5 exclusive visible modes | `segmented.Segmented` | Generic `T ~string`; preserves unknown IDs |
| Multi-select compact bordered strip | `button.ToggleGroup` | Writable `*ui.Signal[bool]` per item, one Tab stop |
| Two-state geometric morphing icon | `icons.Morph` (`Icons-01`) | Decorative `active` bool; host owns button & label |
| Rich single / multi choice cards | `radiocard.RadioCards` / `checkboxcard.CheckboxCards` | Preserve disabled/unknown host selections |
| Theme mode/preset picker or full appearance settings | `appearance.ThemePicker` / `SettingsPanel` (`Appearance-01`, `Appearance-02`) | Pass `theme.AppearanceOptions` by value; default-collapsed preview |

### Lists, Trees & Tables ([patterns-data.md](references/patterns-data.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Non-tree items, actions, or timeline rail | `list.List` | Finite `Limit` window; host owns selection |
| User-reordered short priority sequence | `reorderlist.List` / `Groups` | Grip drag + keyboard reorder; `MoveSlice` |
| Drag across rows of tiles, or drag just a card header | `reorderlist.Grid` / `reorderlist.HandleHeader` | Bounded grid, stable IDs, host applies `MoveSlice` |
| Full-width details under a sortable table row | `table.DetailTable` | Retain keys in `*ui.Set[string]`. Set `FitContent` for short lists in a scrolling page |
| Observed vs forecast total, elapsed tick, reset time | `meter.CapacityBar` / `meter.ReadingRow` (`ui/meter`) | Use `Projection` for totals, `Comparison` for an open shared scale, `Reference` for a tick, `Meta` for times |
| Variable-length headings above aligned bars | `meter.ReadingRow` + `meter.CapacityLegend` | Set `Stacked` and share `ValueWidth` across rows |
| One prominent value with a label and note | `descriptions.Statistic` | Supply formatted text. Use `ValueEnd` for trailing alignment |
| Tinted icon or initials | `badge.PresenceAvatar` | Set `AvatarTile` and `TileTint`. Presence is optional |
| Short durations and countdowns | `timer.FormatDuration` / `timer.FormatCountdown` | `timer.Compact` shows up to two units such as `14d 9h`. The host owns the clock |
| Virtualized sortable multi-column grid | `table.Table` + `ColumnLayout` | Host supplies rows, unique keys and sort signals |
| Hierarchical table with cascading checks | `treetable.TreeTable` | `NewState`; call `State.Close()` |
| Workspace files, status, and reveal | `filetree.FileTree` | Virtualized outline; `RetainFileNodes` on diff |

### Code, Diffs & AI Workbench ([patterns-code-and-ai.md](references/patterns-code-and-ai.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Read-only syntax-highlighted snippet/log | `codeblock.CodeBlock` | Scoped `CodeStyle`; `FollowOutput` for tails |
| Editable buffer, gutter, find, folding | `codeeditor.CodeEditor` | Host owns `editor.State` & `FileDocument` |
| Side-by-side / unified code diff | `diffviewer.DiffViewer` / `ReadOnlyPreview` / `DiffStats` | Host owns `editor.DiffState` and buffers |
| End-of-turn file change summary | `turnchanges.Card` (`x/turnchanges`, `TurnChanges-01`) | Retain `turnchanges.State`; inline read-only diff previews |
| Inline prose word/grapheme diff | `textdiff.Compare` + `textdiff.View` | Compare once; render immutable snapshot |
| Streaming or long Markdown document | `markdown.Reader` | `Streaming` / `Paused` flags; no hidden I/O |
| Hybrid rich-text & raw-source Markdown editor | `markdowneditor.MarkdownEditor` (`MarkdownEditor-01`–`02`) | Retain `markdowneditor.State`; call `State.Dismiss()`; byte-exact until edited |
| Global scroll reading progress (bar, ring, or wrapped scroll) | `scrollprogress.Scroll` / `Bar` / `Ring` | Four-edge `Bar` (`Top`/`Bottom`/`Right`/`Left`, optional `Scrub`), compact `Ring`, and `HideScrollbar` wrapper |
| Before/after viewport comparison or curtain-wipe switch | `compare.Compare` / `Wipe` | Bind a `*ui.Signal[float64]` in `[0,1]` for `Compare`. `SurfaceDrag` or `HandleOnly` controls dragging. `Wipe` switches `Before`/`After` with a pure sweep hairline |
| Chat input, queue, attachments | `composer.Composer` + `sendbutton.Button` (`x/composer`, `x/sendbutton`) | Retain `composer.State`; host runs requests |
| Tool invocation or grouped execution stage | `toolcall.ToolCall` / `toolcall.Group` (`x/toolcall`) | Share `NameWidth` across sibling rows |
| Session model and reasoning controls | `modelpicker.Picker` / `modelpicker.Panel` (`x/modelpicker`) | Retain one `modelpicker.State` per control |
| Goal status and actions | `goal.Popover` (`x/goal`) | Retain `goal.State` and supply live status |
| Live activity indicator or status bar | `working.Bar` / `Activity` (`x/working`) | Truthful host `working.ExecutionState`; no timers |
| Token budget & compaction trigger | `contextmeter.ContextPercent` / `contextmeter.ContextWindow` (`x/contextmeter`) | Observed counts only; host runs compaction |
| Multi-provider quota rail & detail card | `quotapool.Rail` / `Indicator` (`x/quotapool`) | Retain `RailState`; call `RailState.Dismiss()` or `RailState.Reset()` |
| Discrete service uptime history bar & legend | `statusbar.Bar` / `Legend` (`ui/statusbar`, `StatusBar-01`) | Share `*statusbar.Inspection` for bidirectional legend spotlighting; stable segment `ID` enables in-place color updates |
| Collapsible multi-machine service status overview | `machineview.View` (`x/machineview`, `MachineView-01`) | Retain `machineview.State`; collapsed rows synthesize worst-case rollup bars with affected-service tooltips |
| Workspace & session inspector panels, diff/file editors, and session canvases | `threadpanel.Overview` / `GitPanel` / `ArtifactsPanel` / `CollaborationPanel` (`x/threadpanel`), `filepanel.Panel` / `View` (`x/filepanel`), `changespanel.Panel` / `DiffView` (`x/changespanel`), `sessioncanvas.Canvas` / `ListCanvas` / `LaunchCanvas` / `CompanionPane` (`x/sessioncanvas`) (`ThreadPanel-01..04`, `ChangesPanel-01`, `FilePanel-01`) | Host owns per-panel `*State`; call `Reset()` to clear transient mount state (`filepanel.State`, `filepanel.ViewState`, `threadpanel.GitState`, `threadpanel.ArtifactsState`, `threadpanel.ArtifactViewState`, `threadpanel.CollaborationState`, `sessioncanvas.LaunchState`) and `DismissTransient()` on `sessioncanvas.State`, `CompanionState`, `CachePolicyState` |

## 3. State, identity and appearance

1. **Zero-value `Options` structs & `ui/prop` aliases**: Use keyed struct literals (`pkg.Options{...}`). Optional reactive fields use `ui/prop` aliases (`prop.Text`, `prop.Bool`, `prop.Int`, `prop.Float32`, `prop.Float64`) with static helpers (`prop.Str`, `prop.True`, `prop.False`, `prop.Flag`, `prop.IntVal`, `prop.Float32Val`, `prop.Float64Val`) or direct `sig.Get` readers. Omitted fields resolve to documented defaults or disable optional behavior.
2. **Host-owned `State` & explicit lifecycle verbs (`Close()`, `Dismiss()`, `Reset()`)**: Store mutable `State` on the window/object model—never in build closures. All lifecycle methods are nil-safe and idempotent:
   - **`Close()` (permanent disposal, not reusable)**: Call on retirement for every resource/terminal owner (`codeeditor.FileDocument`, `composer.State`, `dropzone.State`, `pathpicker.State`, `settings.PreferenceField[T]`, `sidebar.ArchivedSessionsState`, `treetable.State`). Closed owners reject subsequent mounts and mutations.
   - **`Dismiss()` (close transient UI, reusable)**: Call to close popovers, menus, panels, or lightboxes without retiring the owner (`colorpicker.State`, `modelpicker.State`, `goal.State`, `filter.State`, `floatingpanel.State`, `hovercard.Scope`, `iconpicker.State`, `imageviewer.State`, `markdowneditor.State`, `menu.ActionMenuState`, `contextmeter.ContextCapacityState`, `quotapool.RailState`, `taskmonitor.State`, `todo.State`, `toolbar.State`, `toolcall.GroupState`).
   - **`Reset()` (clear transient state/timers/caches, reusable)**: Call to detach mounts, stop transient timers/animations, or clear cached batches while keeping the state reusable (`filepanel.State`, `filepanel.ViewState`, `keybindings.State`, `markdown.FocusRailState`, `markdown.State`, `quotapool.RailState`, `searchresults.State`, `sessioncanvas.LaunchState`, `shortcut.RecorderState`, `sidebar.WorkspaceFilterState`, `spoiler.State`, `tableofcontents.State`, `threadpanel.ArtifactViewState`, `threadpanel.ArtifactsState`, `threadpanel.CollaborationState`, `threadpanel.GitState`, `undobutton.State`).
3. Bind the window appearance with `theme.AdoptAppearance(app)`. Resolve the current scope in bindings with `theme.TokensOf().Get()` or use `theme.Style`, `theme.Color` and `theme.TextRoleStyle`.
4. Use stable keys in keyed collections and keep input signals on the owning model. Read signals with `Get()` in reactive bindings and `Peek()` for a one-time sample in a handler. Assign updates with `Set(value)`.
5. Keep I/O, persistence and cancellation in the host. Post asynchronous results with `Window.Update`. Check `ui.Element.Valid()` before using a retained element after a deferred boundary.
6. Render slots run in the current UI scope. Check each renderer’s GoDoc for nil state, dismissal and availability rules. Use `motion.Reduced()` for the combined scoped theme, window, and system motion preference.
7. **Theme & paint boundaries**: Let `ui/theme` own system contrast and transparency preferences (`HighContrast`, `ReduceTransparency`); consume semantic tokens and recipes from `theme.TokensOf()` instead of branching on `theme.Tokens.Traits`, `theme.Tokens.HighContrast`, or `theme.AppearanceMode`, or mixing colors with static weights outside `ui/theme` (dynamic animation interpolation is fine). Keep `.Draw` / `.DrawOver` callbacks free of uncached `ShapeText`, formatting, or sorting.
8. **Verify live symbols**. Look up exact Go symbols and catalog codes via [references/catalog-index.md](references/catalog-index.md) or the `cmd/mila-ui-mcp` server in a matching Mila UI checkout before writing code.

## 4. Progressive References Map

This Skill is organized in three progressive tiers so you only load what the task needs:

1. **Overview (`SKILL.md`)**: Quick setup, selection decision trees, and global state/theme invariants.
2. **Domain Patterns & Catalog Index (`references/patterns-*.md`, `references/theme-and-tokens.md`, `references/catalog-index.md`)**: Cross-component composition recipes, token contracts, and the full table of public packages, Gallery form codes, and component guide paths.
3. **Per-Component Guides (`references/components/<slug>.md`)**: Compact, self-contained API, ownership, lifecycle (`Close()` / `Dismiss()` / `Reset()`), and pitfall guides per component (for example [button](references/components/button.md), [composer](references/components/composer.md), [helptip](references/components/helptip.md)).

| Guide | Covers |
| --- | --- |
| [references/five-channel-api.md](references/five-channel-api.md) | One-page 1.0 five-channel API contract: positional data, native chaining, `ui/prop`, `*State` lifecycle, scoped reduced motion |
| [references/catalog-index.md](references/catalog-index.md) | Public packages, selected exports, Gallery codes, guide paths, and source paths |
| [references/theme-and-tokens.md](references/theme-and-tokens.md) | Semantic tokens, three base modes, high contrast, floating materials, focus rings, and 6 IDE syntax palettes |
| [references/patterns-overlays.md](references/patterns-overlays.md) | Dialogs, alert dialogs, drawers, popovers, floating panels, hover cards, menus, notifications |
| [references/patterns-forms.md](references/patterns-forms.md) | Buttons, inputs, pickers, toggles, sliders, calendars, color/icon pickers, dropzones, settings |
| [references/patterns-data.md](references/patterns-data.md) | Tables, tree tables, file trees, lists, reorderable lists, badges, tags, meters, charts, gauges |
| [references/patterns-code-and-ai.md](references/patterns-code-and-ai.md) | Code blocks/editors, diffs, annotations, Markdown, composers, tool calls, working bars, quota pools |

> **Live MCP Lookup (`cmd/mila-ui-mcp`)**: From a matching Mila UI checkout, run `go run ./cmd/mila-ui-mcp` (configured as the `mila-ui-mcp` MCP server) as a live equivalent to these files:

- `search_components`: Find Gallery forms by name, package, topic, guide slug, or copied Gallery link.
- `get_component_guide`: Read the full English component guide(s) directly from `references/components/<slug>.md` by form code (`SlideConfirm-01`), stable form ID (`button-hold-archive`), guide slug (`button`), or public package (`ui/button`, `ui/surface`).
- `get_component_api`: Read live package GoDoc, exported declarations, methods, and constants directly from `ui/*` and `x/*`.
- `get_component_example`: Read Gallery routes, copyable Go snippets, source locations, and discovery `guide_paths` for a form code, topic, or public package (compositions may have empty `package` and `examples`; inspect `controls` and query each package with `get_component_api` / `get_component_guide`).
- `list_theme_tokens`: Read semantic token contracts, appearance options, and built-in syntax styles.
