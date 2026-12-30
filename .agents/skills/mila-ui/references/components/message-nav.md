---
packages: ["x/messagenav"]
---

# Message Navigation (`x/messagenav`)

Compact wave-tick conversation turn and chapter rail with an anchored, searchable source directory popover for long AI threads.

## Use / Do Not Use

- Use `messagenav.Navigator` for the full turn/chapter wave rail paired with its anchored directory popover, turn counters, refresh/latest actions, and reverted-history filter. Use `messagenav.IndexedNavigator` when the host can search a large history without reading every message body.
- Use `messagenav.Rail` or `messagenav.Directory` directly only when mounting the tick rail or searchable directory panel independently.
- Do not use `x/messagenav` for document outline headings; use `ui/tableofcontents` instead.
- Do not migrate a chapter ID onto another turn during compaction; chapters carry independent anchor identities.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/messagenav`.
- Primary calls: `messagenav.Navigator(s, entries, navOpts)`, `messagenav.Rail(s, entries, opts)`, `messagenav.Directory(s, entries, dirOpts)` (generic over a `ui.ListValue` of `messagenav.Entry`: `[]Entry`, `func() []Entry`, `*ui.Signal[[]Entry]`, `*ui.Memo[[]Entry]`, or `*ui.Async[[]Entry]`).
- `messagenav.IndexedNavigator(s, read, navOpts)` takes a reactive `func(messagenav.IndexQuery) messagenav.EntryIndex`. Supply all eligible keys for an empty query. Honor `IncludeReverted` and exact positive `Round`. For lowercase trimmed `Text`, use `messagenav.IndexQuery.Matches` for label, detail and metadata or search extra fields such as attachment names. Publish results only for the current query.
- Types: `messagenav.NavigatorState` (`Open()`, `SetOpen(open)`, `OpenSignal()`), `messagenav.NavigatorPrefs`, `messagenav.State` (`Query()`, `SetQuery(q)`, `QuerySignal()`), `messagenav.NavigatorOptions`, `messagenav.DirectoryOptions`, `messagenav.Options`, `messagenav.Entry`, `messagenav.Kind` (`messagenav.Turn`, `messagenav.Chapter`).
- Forms: `MessageNav-01..MessageNav-02` (Wave Message Rail; Message and Chapter Rail with anchored searchable directory).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `messagenav.Navigator`, `messagenav.Rail`, or `messagenav.Directory` among siblings, and retain one `messagenav.NavigatorState` (or `messagenav.State`) per conversation and window (zero values and nil receivers are safe; passing a `nil` state returns a zero `ui.Element{}`). Use `ui.DynamicOn` to switch state owners cleanly while mounted.
- Supply unique, stable `Entry.ID` values in conversation order across live `entries` signal updates; display labels and `Entry.Round` numbers are not identities.
- Publish immutable `messagenav.EntryIndex.Keys` in strictly increasing order, with a stable nonzero key per anchor across searches and page changes. Use `messagenav.EntryLookup` to resolve `Entry(key)` from metadata and return zero from `Key(id)` for unknown IDs. Provide the non-reverted turn count in `IndexedTurns` and the largest round in `MaxRound`. Keep callbacks synchronous and fetch missing data outside rendering.
- Dynamic option fields on `Options`, `DirectoryOptions`, and `NavigatorOptions` use `prop.Text`, `prop.Bool`, and getter functions directly (`Label`, `ActiveID`, `PendingID`, `Incomplete`, `Summary`, `TotalTurns`, `SavedTurns`, `Refreshing`, `Error`), updating in place without rebuilding.
- No public `Close()` method exists on `x/messagenav`; wave springs and popover dismissal clean up automatically on unmount.
- Host owns full-text indexing, `Options.ActiveID` (current reading position), `Options.PendingID` (locating target), `TotalTurns`, `SavedTurns`, actual scrolling in `Options.OnNavigate(id)`, `OnRefresh`, `OnLatest`, and persistent `NavigatorOptions.Prefs` (`*ui.Signal[messagenav.NavigatorPrefs]`, zero `NavigatorPrefs` marshals to `{}`) + `NavigatorOptions.OnPrefsChange` (fires only on user toggles of `Pinned` or `IncludeReverted`; nil `Prefs` falls back to local `NavigatorState` storage).

## Key Contracts & Pitfalls

- `TotalTurns` and `SavedTurns` come from the host (negative means unknown). Filtering and `ActiveID` leave them unchanged. Previews show `Entry.Round` against `TotalTurns` for a known, in-range turn.
- Supply a reactive `Options.AvailableHeight` in DIPs to fit whole ticks below the directory button. `Options.Height` caps the tick area (default 320). Drive `ActiveID` from the reading viewport, keeping explicit jumps selected until the reader moves.
- Typing in the directory search box filters supplied entries without scrolling; integrated `Navigator` enables exact `#N` or `N` queries against `Entry.Round` automatically, while standalone `Directory` requires `DirectoryOptions.Numbered: true` alongside `Search: true` for exact round matching. `Enter` or `Down` activates the first matching anchor.
- In indexed mode use the search box to find text. Focused list rows support arrows and activation without scanning offscreen names on letter keys. If new matches remove the focused Clear search button, focus returns to the search field.
- An unpinned directory selection closes the panel and returns focus to the trigger unless `OnNavigate` or `OnLatest` moves focus elsewhere; pinned panels stay open across navigation until `Escape` or Close.
- `theme.WithReducedMotion` (converged with system `ReduceMotion`) disables wave crest and floating preview motion while keeping zero idle animation frames at rest.

## Related & Next Hop

- AI thread shells and navigation patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Anchored overlay dismissal rules: [patterns-overlays.md](../patterns-overlays.md)
