---
packages: ["ui/taginput"]
---

# Tag Input (`ui/taginput`)

Free-text tag entry field (`taginput.Input`) that turns typed values into removable tag pills, with case-insensitive duplicate feedback, optional trailing-comma commit, and local suggestion/creation popups.

## Use / Do Not Use

- Use `taginput.Input` when users enter arbitrary tags (`Options.Suggestions == nil`) or pick from and create new entries in a local directory (`Options.Suggestions != nil`, even if empty).
- Use `ui/picker` when selection is restricted to a finite catalog without free-text creation, or `ui/tag` (`CheckableTag` / `AnimatedTags`) for fixed pill toggles.
- Do not expect `taginput.Input` to bulk-parse comma-separated pastes into multiple tags; `Options.Comma` only commits a draft ending in a single trailing ASCII comma (and commas stay literal when `Suggestions` is non-nil).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/taginput`.
- Primary call & types: `taginput.Input(c, state, values, o)` with `*taginput.State` (`State.Draft`), `*[]string`, and `taginput.Options`.
- Forms: `TagInput-01..02` (free tag entry with `Comma`, `ReadOnly`, and `Disabled` states; local substring `Suggestions` popup with explicit **Create** row).

## State, Identity & Host Ownership

- Key every `taginput.Input` with `c.Key(...)`; keep one `*taginput.State` per instance and window (never share a `State` across windows).
- Caller owns both `*taginput.State` (holding uncommitted `State.Draft`) and the confirmed `*[]string` slice; assign `values` or `state.Draft` directly from host code to replace or clear them (even while `Disabled` or `ReadOnly`).
- No public `Close()` method exists on `taginput.State`; popup and edge-transition states clean up automatically on unmount.
- The host owns business validation, persistence, and the `Options.Suggestions` slice (read each frame without requiring a state reset).

## Key Contracts & Pitfalls

- `Enter` trims leading/trailing Unicode whitespace and rejects empty or `strings.EqualFold` duplicates (marking the matching tag neutrally without overwriting `State.Draft`), while externally supplied duplicate values render verbatim with per-occurrence focus and removal; blur preserves `State.Draft` uncommitted, and `Tab` never commits.
- `OnChange` receives an independent cloned `[]string` snapshot once per user add or removal—never on draft edits, duplicate rejections, or host-side assignments.
- With an empty `Draft`, `Left` (or `Right` in RTL) or `Backspace` focuses the last tag without deleting it; on a focused tag, `Backspace`/`Delete` or click removes it, while typing printable text forwards into `State.Draft`.
- Active IME composition suppresses `Enter` confirmation, trailing-comma auto-commit, tag deletion, and the suggestion popup until composition completes.
- When `Options.Suggestions` is non-nil, typing filters case-insensitively after trimming (collapsing directory duplicates and omitting already-selected tags), `Up`/`Down` navigates suggestions, and `Enter` confirms either the active suggestion or the **Create** row—never both.

## Related & Next Hop

- Display, checkable, and animated tags: [tag.md](tag.md)
- Form validation and input ergonomics: [patterns-forms.md](../patterns-forms.md)
