---
name: mila-ui
description: Choose and compose Mila UI themes, native MyGo controls, shared layouts and domain widgets from github.com/mira-lake/mila-ui/ui/*. Use for MyGo interfaces consuming this library. Applications own their data, persistence and execution.
---

# Mila UI Skill

Import each component from `github.com/mira-lake/mila-ui/ui/<component>` (never a root package). Check `go.mod` in your application or Mila UI checkout for the pinned MyGo release (`v0.10.0`). Official MyGo and the optional enhanced SDK share Mila UI’s public Go API; `docs/architecture/sdk-enhancements.md` describes capability differences and the build wrapper.

## 1. Quick Setup

Create one `theme.Appearance` per window with `theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})`. Retain it on the window model and bind it at the start of each build.

```go
theme.Adopt(c, app)
tok := theme.TokensOf(c)
tok.ApplyPanel(ui.Column(c).Padding(theme.SpaceGroup)).Children(func() {
    tok.Typography.Apply(ui.Text(c, "Session"), theme.TextSubheading).TextColor(tok.Text.Primary)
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
| Floating circular quick-action cluster (fan, 90° corner, vertical stack) | `actioncluster.Cluster` (`ActionCluster-01`–`03`) | Host owns `open *bool`; liquid adhesion, optional `1`/`2`/`3` key badges & `HoverOpen` |
| Anchored interactive controls | `surface.Popover` / `PopoverWith` | Host owns `open *bool` and dismissal |
| Anchored rename / quick form w/ helpers | `floatingpanel.Panel` / `TextPanel` | Retain `State`; call `State.Close()` |
| Content-sized modal task or form | `surface.Dialog` | Explicit submit/cancel; host validates |
| Destructive or irreversible confirm | `surface.AlertDialog` | Backdrop stays open; cancel `AutoFocus` |
| Window-edge inspector or multi-step sheet | `surface.Drawer` | Left/right edge (`DrawerLeft` / `DrawerRight`) |
| Collapsible push or persistent edge overlay panel | `motion.PanelReveal` (`PanelReveal-01`) | Four physical edges, retained state, shared with `split.ShellLayout` |
| Interactive hexagonal honeycomb surface backdrop | `backdrop.Hexagon` (`Backdrop-01`) | Zero idle frames, single-cell hover glow with 1s fade, optional perimeter falloff |

### Inputs & Choices ([patterns-forms.md](references/patterns-forms.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Single-line text, floating-label, password or number | `input.Input` / `FloatInput` / `PasswordInput` / `NumberInput` | Key before build and bind host `*string` |
| Verification code (OTP) | `input.CodeInput` | Retain the `*input.CodeInputState` returned by `input.NewCodeInput(length)` |
| Multi-line prose or notes | `textarea.TextArea` | Enter inserts newline; host actions outside |
| Click/F2 in-place object rename | `editabletext.Text` | Bind `Source` ID/revision + retained `State` |
| Free-text or suggested tag chips | `taginput.Input` | Nil `Suggestions` = free entry; non-nil = pick/create |
| Plaintext `.env` / key-value pairs | `enveditor.Editor` | Unique stable row IDs; sync full list |
| Dropdown, search, or tree selection | `picker.Select` / `MultiSelect` / `TreeSelect` | Typing filters only; never invents options |
| Async directory or file path selection | `pathpicker.Browser` / `PathPickerDialog` / `PathInput` | Handle `OnLoadDirectory` and echo `RequestID` to `ApplyDirectoryResult`. Stale replies are discarded. Call `State.Close()` on retirement |
| 2–5 exclusive visible modes | `segmented.Segmented` | Generic `T ~string`; preserves unknown IDs |
| Multi-select compact bordered strip | `button.ToggleGroup` | Direct `*bool` per item; single Tab stop |
| Two-state geometric morphing icon | `icons.Morph` (`MorphIcon-01`) | Decorative `active` bool; host owns button & label |
| Rich single / multi choice cards | `radiocard.RadioCards` / `checkboxcard.CheckboxCards` | Preserve disabled/unknown host selections |
| Theme mode/preset picker or full appearance settings | `appearance.ThemePicker` / `SettingsPanel` (`AppearanceCards-01`, `Settings-03`) | Pass `theme.AppearanceOptions` by value; default-collapsed preview |

### Lists, Trees & Tables ([patterns-data.md](references/patterns-data.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Non-tree items, actions, or timeline rail | `list.List` | Finite `Limit` window; host owns selection |
| User-reordered short priority sequence | `reorderlist.List` / `Groups` | Grip drag + keyboard reorder; `MoveSlice` |
| Virtualized sortable multi-column grid | `table.Table` + `ColumnLayout` | Host owns sorting, rows, and `ui.ListState` |
| Hierarchical table with cascading checks | `treetable.TreeTable` | `NewTreeTableState`; call `State.Close()` |
| Workspace files, status, and reveal | `filetree.FileTree` | Virtualized outline; `RetainFileNodes` on diff |

### Code, Diffs & AI Workbench ([patterns-code-and-ai.md](references/patterns-code-and-ai.md))

| Need | Choose | Key Contract |
| --- | --- | --- |
| Read-only syntax-highlighted snippet/log | `codeblock.CodeBlock` | Scoped `CodeStyle`; `FollowOutput` for tails |
| Editable buffer, gutter, find, folding | `codeeditor.CodeEditor` | Host owns `editor.State` & `FileDocument` |
| Side-by-side / unified code diff | `diffviewer.DiffViewer` / `DiffStats` | Host owns `editor.DiffState` and buffers |
| Inline prose word/grapheme diff | `textdiff.Compare` + `textdiff.View` | Compare once; render immutable snapshot |
| Streaming or long Markdown document | `markdown.MarkdownReader` | `Streaming` / `Paused` flags; no hidden I/O |
| Hybrid rich-text & raw-source Markdown editor | `markdowneditor.MarkdownEditor` (`MarkdownEditor-01`–`02`) | Retain `markdowneditor.State`; call `State.Close()`; byte-exact until edited |
| Global scroll reading progress (bar, ring, or wrapped scroll) | `scrollprogress.Scroll` / `Bar` / `Ring` | Four-edge `Bar` (`Top`/`Bottom`/`Right`/`Left`, optional `Scrub`), compact `Ring`, and `HideScrollbar` wrapper |
| Before/after viewport comparison or curtain-wipe switch | `compare.Compare` / `Wipe` | Caller-owned `*float64` `[0,1]`; `SurfaceDrag` or `HandleOnly` live pass-through; `Wipe` switches `Before`/`After` with a pure sweep hairline |
| Chat input, queue, attachments, model/goal | `composer.Composer` + `button.SendButton` | Retain `composer.State`; host runs requests |
| Tool invocation or grouped execution stage | `card.ToolCall` / `card.ToolGroup` | Share `NameWidth` across sibling rows |
| Live activity indicator or status bar | `working.WorkingBar` / `WorkingActivity` | Truthful host `ExecutionState`; no timers |
| Token budget & compaction trigger | `meter.ContextPercent` / `ContextWindow` | Observed counts only; host runs compaction |
| Multi-provider quota rail & detail card | `quotapool.Rail` / `Indicator` | Retain `RailState`; call `RailState.Close()` |
| Discrete service uptime history bar & legend | `status.Bar` / `BarLegend` (`StatusBar-01`) | Share `*status.BarInspection` for bidirectional legend spotlighting; stable segment `ID` enables in-place color updates |
| Collapsible multi-machine service status overview | `machineview.View` (`MachineView-01`) | Retain `machineview.State`; collapsed rows synthesize worst-case rollup bars with affected-service tooltips |

## 3. State, identity and appearance

1. **Zero-value `Options` structs**: Use keyed struct literals (`pkg.Options{...}`). Omitted fields resolve to documented defaults or disable optional behavior.
2. **Host-owned `State` & idempotent `Close()`**: Store mutable `State` on the window/object model—never in build closures—and call `Close()` on retirement for stateful types that own timers, handles, or hooks (`composer.State`, `floatingpanel.State`, `treetable.State`, `codeeditor.FileDocument`, `taskmonitor.State`, `quotapool.RailState`, `searchresults.State`, `hovercard.Scope`, `dropzone.State`, `shortcut.RecorderState`, `keybindings.State`, `imageviewer.State`, `pathpicker.State`, `status.PreferenceField[T]`, `button.UndoButtonState`, `markdown.ImagePreview`, `markdowneditor.State`). The reusable `card.ToolGroupState.Close()` and `toolbar.State.Close()` only dismiss their overflow menus.
3. **Semantic colors**: Bind the window appearance with `theme.Adopt(c, app)` for each build and read the current scope with `theme.TokensOf(c)`, including child overrides from `theme.WithAppearance`. Use `tok.ToneFromSeed` for custom categorical colors.
4. **Stable `c.Key(...)` & host pointers**: Call `c.Key(id)` before dynamic rows, inputs, sliders (`Slider`/`RangeSlider`), and overlays. It sets the key for the next control and returns the same context, so it can also be passed inline. Bind pointers from stable window/item structs, using an object per ID when slices can reallocate or reorder during editing.
5. **Never assume `ui/` internals or retain build Elements**: Never store `ui.Element` or `*ui.Context` across frames; keep I/O, timers, persistence, and cancellation in host handlers outside rendering. Background goroutines must use `Window.Update` to apply state changes on the UI thread.
6. **Render slots, callbacks, `Disabled`, nil state & reduced motion**: Per-frame render slots take no `*ui.Context` (`func()` or business-parameter closures over `c`); event callbacks use `On*`. Stateful renderers that require caller-owned state panic at entry on `nil` state, while components documented as accepting `nil` render empty, degrade read-only, or fall back to element-local state (check each function's GoDoc). Top-level availability `Disabled: true` disables native pointer/keyboard input, closes popups/menus, blocks `On*` callbacks, settles animations, and prefers `tok.Disabled` on interactive controls (narrow sub-feature `Disabled` fields and decorative indicators follow their own GoDoc). `motion.Reduced(c, o.ReduceMotion)` combines component `ReduceMotion`, window `motion.Policy.ReduceMotion`, and system `c.Preferences().ReduceMotion` via logical OR.
7. **Verify live symbols**: Look up exact Go symbols and catalog codes via [references/catalog-index.md](references/catalog-index.md) or the `cmd/mila-ui-mcp` server in a matching Mila UI checkout before writing code.

## 4. Progressive References Map

This Skill is organized in three progressive tiers so you only load what the task needs:

1. **Overview (`SKILL.md`)**: Quick setup, selection decision trees, and global state/theme invariants.
2. **Domain Patterns & Catalog Index (`references/patterns-*.md`, `references/theme-and-tokens.md`, `references/catalog-index.md`)**: Cross-component composition recipes, token contracts, and the full table of public packages, Gallery form codes, and component guide paths.
3. **Per-Component Guides (`references/components/<slug>.md`)**: Compact, self-contained API, ownership, `Close()` lifecycle, and pitfall guides per component (for example [button](references/components/button.md), [composer](references/components/composer.md), [helptip](references/components/helptip.md)).

| Guide | Covers |
| --- | --- |
| [references/catalog-index.md](references/catalog-index.md) | Public packages, selected exports, Gallery codes, guide paths, and source paths |
| [references/theme-and-tokens.md](references/theme-and-tokens.md) | Semantic tokens, three base modes, high contrast, floating materials, focus rings, and 6 IDE syntax palettes |
| [references/patterns-overlays.md](references/patterns-overlays.md) | Dialogs, alert dialogs, drawers, popovers, floating panels, hover cards, menus, notifications |
| [references/patterns-forms.md](references/patterns-forms.md) | Buttons, inputs, pickers, toggles, sliders, calendars, color/icon pickers, dropzones, settings |
| [references/patterns-data.md](references/patterns-data.md) | Tables, tree tables, file trees, lists, reorderable lists, badges, tags, meters, charts, gauges |
| [references/patterns-code-and-ai.md](references/patterns-code-and-ai.md) | Code blocks/editors, diffs, annotations, Markdown, composers, tool calls, working bars, quota pools |

> **Live MCP Lookup (`cmd/mila-ui-mcp`)**: From a matching Mila UI checkout, run `go run ./cmd/mila-ui-mcp` (configured as the `mila-ui-mcp` MCP server) as a live equivalent to these files:

- `search_components`: Find Gallery forms by name, package, topic, guide slug, or copied Gallery link.
- `get_component_guide`: Read the full English component guide(s) directly from `references/components/<slug>.md` by form code (`Button-19`), stable form ID (`button-hold-archive`), guide slug (`button`), or public package (`ui/button`, `ui/surface`).
- `get_component_api`: Read live package GoDoc, exported declarations, methods, and constants directly from `ui/*`.
- `get_component_example`: Read Gallery routes, copyable Go snippets, source locations, and discovery `guide_paths` for a form code, topic, or public package (compositions may have empty `package` and `examples`; inspect `controls` and query each package with `get_component_api` / `get_component_guide`).
- `list_theme_tokens`: Read semantic token contracts, appearance options, and built-in syntax styles.
