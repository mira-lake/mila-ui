---
packages: ["ui/messagenav"]
---

# Message Navigation (`ui/messagenav`)

Compact wave-tick conversation turn and chapter rail with an anchored, searchable source directory popover for long AI threads.

## Use / Do Not Use

- Use `messagenav.Navigator` for the full turn/chapter wave rail paired with its anchored directory popover, turn counters, refresh/latest actions, and reverted-history filter.
- Use `messagenav.Rail` or `messagenav.Directory` directly only when mounting the tick rail or searchable directory panel independently.
- Do not use `ui/messagenav` for document outline headings; use `ui/tableofcontents` instead.
- Do not migrate a chapter ID onto another turn during compaction; chapters carry independent anchor identities.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/messagenav`.
- Primary calls: `messagenav.Navigator(c, &navState, entries, navOpts)`, `messagenav.Rail(c, &state, entries, opts)`, `messagenav.Directory(c, &state, entries, dirOpts)`.
- Types: `messagenav.NavigatorState`, `messagenav.NavigatorPrefs`, `messagenav.State`, `messagenav.NavigatorOptions`, `messagenav.DirectoryOptions`, `messagenav.Options`, `messagenav.Entry`, `messagenav.Kind` (`messagenav.Turn`, `messagenav.Chapter`).
- Forms: `MessageNavigation-01..MessageNavigation-02` (wave turn rail, turn and chapter rail with anchored searchable directory).

## State, Identity & Host Ownership

- Key every `messagenav.Navigator`, `messagenav.Rail`, or `messagenav.Directory` with `c.Key(...)`, and retain one `messagenav.NavigatorState` (or `messagenav.State`) per conversation and window.
- Supply unique, stable `Entry.ID` values in conversation order; display labels and `Entry.Round` numbers are not identities.
- No public `Close()` method exists on `ui/messagenav`; wave springs and popover dismissal clean up automatically on unmount.
- Host owns full-text indexing, `Options.ActiveID` (current reading position), `Options.PendingID` (locating target), `TotalTurns`, `SavedTurns`, actual scrolling in `Options.OnNavigate(id)`, `OnRefresh`, `OnLatest`, and persistent `NavigatorOptions.Prefs` (`*messagenav.NavigatorPrefs`, zero value marshals to `{}`) + `NavigatorOptions.OnPrefsChange` (fires only on user toggles of `Pinned` or `IncludeReverted`; nil `Prefs` falls back to local `NavigatorState` storage).

## Key Contracts & Pitfalls

- `TotalTurns` and `SavedTurns` are independent host facts (negative means unknown); filtering or changing `ActiveID` never alters those counts.
- Typing in the directory search box filters supplied entries (including exact `#N` or `N` queries against `Entry.Round`) without scrolling; `Enter` or `Down` activates the first matching anchor.
- An unpinned directory selection closes the panel and returns focus to the trigger; pinned panels stay open across navigation until `Escape` or Close.
- `Options.ReduceMotion` (converged with system `ReduceMotion`) disables wave crest and floating preview motion while keeping zero idle animation frames at rest.

## Related & Next Hop

- AI thread shells and navigation patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Anchored overlay dismissal rules: [patterns-overlays.md](../patterns-overlays.md)
