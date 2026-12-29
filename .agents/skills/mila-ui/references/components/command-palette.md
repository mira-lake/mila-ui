---
packages: ["ui/commandpalette"]
---

# CommandPalette (`ui/commandpalette`)

Grouped, searchable modal command launcher with keyboard navigation, decorative shortcut keycaps, loading/error states, and optional workspace-search handoff.

## Use / Do Not Use

- Use `commandpalette.Palette` for global `Cmd/Ctrl+K` command execution, file/route jumping, or action discovery over a flat or contiguous-grouped `[]commandpalette.Item`.
- Use `Options.HostFiltered` (a `prop.Bool` getter such as `prop.True`) when the host runs asynchronous or custom ranking and hands prepared results into `items`.
- Do not use for multi-line workspace text search results; hand off via `Options.OnSearch` to `ui/searchresults`.
- Do not use for inline select dropdowns or anchored context menus; use `ui/picker` or `ui/menu`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/commandpalette`.
- Primary call & constructor: `commandpalette.Palette(state, items, o)` (`func Palette[V ui.ListValue[Item]](state *State, items V, o Options) ui.Element`) and `commandpalette.NewState() *State`. `items` accepts a static `[]commandpalette.Item`, a slice getter, or a signal/memo via `ui.ListValue`.
- Types: `commandpalette.State` (`Open *ui.Signal[bool]`, `Query *ui.Signal[string]`, `Scope *ui.Signal[string]`), `commandpalette.Item`, `commandpalette.Scope`, `commandpalette.Options`.
- Dynamic option fields on `Options` use `prop.Text`, `prop.Bool`, and getter functions directly (`Title`, `Placeholder`, `EmptyText`, `LoadingText`, `Error`, `Loading`, `HostFiltered`, `Scopes`), plus `Configure func(ui.Element)` (runs on the dialog panel at each opening).
- Forms: `CommandPalette-01` (grouped searchable command modal with optional bottom `Options.Scopes` category tabs, keyboard hints, and optional search handoff).

## State, Identity & Host Ownership

- Mount `commandpalette.Palette` once alongside its opener, even while `State.Open` is false; passing `state == nil` mounts nothing (returns an empty `ui.Element`). Swap `*commandpalette.State` owners cleanly via `ui.DynamicOn`.
- Retain one `*commandpalette.State` per palette and window on the host model; never share a `State` across windows. A zero-value `State` initializes its `Open`, `Query`, and `Scope` signals on mount; call `commandpalette.NewState()` if you need those signals earlier.
- No public `Close()` method exists on `ui/commandpalette`; native modal dismissal handles focus return to the opener automatically, and unmount sets `State.Open` to `false`.
- The host owns item availability, execution (`Options.OnChoose`), async filtering (`Options.Loading`, `Options.Error`), scope change handling (`Options.OnScopeChange`), and `Options.OnSearch` workflows. Publish catalog edits (including in-place slice edits) via a reactive `items` source (slice getter or signal).

## Key Contracts & Pitfalls

- `State.Query` and `State.Scope` persist across modal dismissals; clear them explicitly (`State.Query.Set("")`) before reopening if each session should start blank/default.
- `Options.Scopes` renders a bottom `ui.RoleTabList` category filter strip (`Scope.ID == ""` matches all items; nonempty ID matches `Item.Scope` unless `Options.HostFiltered` is true) and locks the modal height to the resolved `MaxHeight` so switching scopes or filtering never shifts the footer. Entries with blank `Label` or duplicate `ID` after the first are ignored. Automatic fallback leaves `State.Scope` unchanged. Selecting that fallback updates the signal and calls `Options.OnScopeChange`. Clicking a scope pill preserves editor focus (`KeepFocus`), and `Left`/`Right`/`Home`/`End` navigate enabled tabs when focused.
- `Item.ID` must be non-empty and unique (duplicate IDs after the first are skipped); contiguous items sharing `Item.Group` render under one group heading. `Item.Shortcut` is decorative keycap text only and never registers global hotkeys.
- `Up`/`Down` wrap and skip `Item.Disabled` entries; when a refresh replaces or moves the active item offscreen, the first `Up`, `Down`, or `Enter` scrolls it into view without advancing or invoking. Once the active item has been visible (including after manually scrolling away), `Enter` closes the modal and invokes `Options.OnChoose(id)` once. `Escape` and backdrop clicks dismiss without invoking. During IME composition, `Enter`, `Tab`, and `Escape` leave the palette open without dispatching a command or search.
- Setting `Options.OnSearch` turns `Tab` into a dismiss-and-handoff trigger passing the current query; leave `Options.OnSearch` nil to preserve normal native `Tab` focus movement.
- `Options.Loading` or non-empty `Options.Error` replaces the result list and blocks item invocation; `Options.Width` defaults to 640 DIP and `Options.MaxHeight` to 600 DIP (both clamped to viewport, with top offset 14% clamped to 12–120 DIP).

## Related & Next Hop

- AI workbench and search handoff: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Overlay modality and focus traps: [patterns-overlays.md](../patterns-overlays.md)
