---
packages: ["ui/taginput"]
---

# Tag Input (`ui/taginput`)

Free-text tag entry field (`taginput.Input`) that turns typed values into removable tag pills, with case-insensitive duplicate feedback, optional trailing-comma commit, and local suggestion/creation popups.

## Use / Do Not Use

- Use `taginput.Input` for free entry or local suggestions (`Options.Suggestions func() []string`). A nil getter or nil slice enables free entry; even an empty non-nil slice enables completion.
- Use `ui/picker` when selection is restricted to a finite catalog without free-text creation, or `ui/tag` (`CheckableTag` / `AnimatedTags`) for fixed pill toggles.
- In free entry, `Options.Comma` commits a draft ending in an ASCII comma. Interior commas stay literal. A paste creates at most one tag. Commas stay literal throughout completion mode.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/taginput`.
- Primary call & types: `taginput.Input(state, values, o) ui.Element` with `*taginput.State` (`taginput.NewState`, `State.Draft *ui.Signal[string]`, `State.EnsureDraft()`), `*ui.Signal[[]string]`, and `taginput.Options`.
- Options & modifiers: `taginput.Options` uses `prop.Text` (`Label`, `Placeholder`, `Description`), `prop.Bool` (`ReadOnly`, `Invalid`), `Comma`, `OnChange`, and `Suggestions func() []string`. Disable the field via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `TagInput-01..02` (free tag entry with `Comma`, `ReadOnly`, and `Disabled` states; local substring `Suggestions` popup with explicit **Create** row).

## State, Identity & Host Ownership

- Keep one `*taginput.State` per mounted instance and window (zero value is ready—`Input` initializes `State.Draft` on mount if nil; never share a `State` across windows).
- Caller owns both `*taginput.State` (holding uncommitted `State.Draft`) and the confirmed `*ui.Signal[[]string]` slice; call `Set(next)` or `Set(text)` on `State.Draft` directly from host code to replace or clear them (even while `Disabled` or `ReadOnly`). Passing `nil` for `state` or `values` renders a disabled, read-only field without panicking.
- No public `Close()` method exists on `taginput.State`; popup and edge-transition states clean up automatically on unmount.
- The host owns business validation, persistence, and `Options.Suggestions` (returning `nil` disables completion, while returning a non-nil empty slice keeps completion and creation active).

## Key Contracts & Pitfalls

- In free entry, `Enter` trims leading/trailing Unicode whitespace, clears whitespace-only drafts without adding a tag, and rejects `strings.EqualFold` duplicates (marking the matching tag neutrally without overwriting `State.Draft`), while externally supplied duplicate values render verbatim with per-occurrence focus and removal; blur preserves `State.Draft` uncommitted, and `Tab` never commits.
- `OnChange` receives an independent cloned `[]string` snapshot once per user add or removal—never on draft edits, duplicate rejections, or host-side signal updates.
- With an empty `Draft`, `Left` (or `Right` in RTL) or `Backspace` focuses the last tag without deleting it; on a focused tag, `Backspace`/`Delete` or click removes it, while typing printable text forwards into `State.Draft`. Holding Backspace stops at an empty draft. Removing a tag consumes repeats of the same deletion key even after focus returns to the draft.
- Active IME composition suppresses `Enter` confirmation, trailing-comma auto-commit, tag deletion, and the suggestion popup until composition completes.
- Completion mode trims the query, filters without regard to case and omits duplicates and selected tags. Queries that are empty after trimming do not auto-highlight a row; `Enter` without an active row leaves whitespace untouched, while `Up`/`Down` navigate and can still select and commit a candidate or **Create**.

## Related & Next Hop

- Display, checkable, and animated tags: [tag.md](tag.md)
- Form validation and input ergonomics: [patterns-forms.md](../patterns-forms.md)
