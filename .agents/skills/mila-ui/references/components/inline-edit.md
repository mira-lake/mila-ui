---
packages: ["ui/inlineedit"]
---

# Inline Edit (`ui/inlineedit`)

Selection-anchored AI rewrite prompt and inline diff review inside selectable prose, supporting streaming previews, retries, and exact-source acceptance.

## Use / Do Not Use

- Use `inlineedit.View` when users select a prose span to prompt an AI rewrite, stream or review a prepared `textdiff.Comparison`, and accept or discard the edit in place.
- Use `inlineedit.Options{Embedded: true}` for constrained hosts where an in-flow bar fits better than a selection-anchored floating popover.
- Do not use `ui/inlineedit` for unvirtualized large-file code editing (> 256 KiB); use `ui/codeeditor` instead.
- Do not compute large `textdiff` comparisons inside `View` or perform model I/O synchronously inside `OnRequest`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/inlineedit`.
- Primary call: `inlineedit.View(c, &state, o)` with `inlineedit.State`, `inlineedit.Options`, `inlineedit.Preset`, `inlineedit.Labels`, `inlineedit.Selection`, `inlineedit.Request`, and `inlineedit.Change`.
- Placement & phases: `inlineedit.PlacementBelow` (default), `inlineedit.PlacementAbove`, `inlineedit.PlacementAuto`; `inlineedit.Idle`, `inlineedit.Prompt`, `inlineedit.Generating`, `inlineedit.Review`, `inlineedit.Failed`; errors `inlineedit.ErrDocumentChanged`, `inlineedit.ErrStaleRequest`.
- Forms: `AIInlineEdit-01..AIInlineEdit-06` (selection rewrite popover, preset instruction bar, streaming preview, diff review/accept, retry/failure recovery, embedded and read-only modes).

## State, Identity & Host Ownership

- Key every `inlineedit.View` call with `c.Key(...)` and retain one `inlineedit.State` per document and window (zero value is ready; pass `nil` for read-only rendering).
- No public `Close()` method exists on `ui/inlineedit`; unmount discards pending control-started requests via captured `OnCancel`, and the host must cancel remaining background jobs when disposing the owner.
- Host owns the authoritative document text, AI provider calls (`Options.OnRequest`), cancellation (`Options.OnCancel`), and document writes (`Options.OnAccept` checking `Change.Before` before applying `Change.After`).
- Publish async worker outcomes back on the original UI thread via `Window.Update` using `State.Preview`, `State.Resolve`, or `State.Fail`.

## Key Contracts & Pitfalls

- `State.Select` uses half-open rune offsets (`inlineedit.Selection{Start, End}`), rejects documents above 256 KiB or invalid UTF-8, and requires exact source matching rather than substring search.
- `State.Preview` displays partial results in the bar while keeping the prose reference stable; only `State.Resolve` installs a reviewable inline diff, and `State.Accept` rejects partial previews or changed source documents (`inlineedit.ErrDocumentChanged`).
- `State.Stop` and `State.Discard` return `(Request, bool)` so the host cancels obsolete provider work; stale replies return `inlineedit.ErrStaleRequest` (or `false` from `State.Fail`).
- Keyboard selection supports `Ctrl+K` / `Super+K` to open the prompt; `State.EditInstruction` returns to prompt editing without discarding an existing completed proposal.

## Related & Next Hop

- AI streaming, cancellation, and diff patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Overlay anchoring and keyboard dismissal: [patterns-overlays.md](../patterns-overlays.md)
