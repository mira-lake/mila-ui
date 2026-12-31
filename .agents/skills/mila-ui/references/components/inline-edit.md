---
packages: ["x/inlineedit"]
---

# Inline Edit (`x/inlineedit`)

Selection-anchored AI rewrite prompt and inline diff review inside selectable prose, supporting streaming previews, retries, and exact-source acceptance.

## Use / Do Not Use

- Use `inlineedit.View` when users select a prose span to prompt an AI rewrite, stream or review a prepared `textdiff.Comparison`, and accept or discard the edit in place.
- Use `inlineedit.Options{Embedded: true}` for constrained hosts where an in-flow bar fits better than a selection-anchored floating popover.
- Do not use `x/inlineedit` for unvirtualized large-file code editing (> 256 KiB); use `ui/codeeditor` instead.
- Do not compute large `textdiff` comparisons inside `View` or perform model I/O synchronously inside `OnRequest`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/inlineedit` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary call: `inlineedit.View(state, text, o)` (`func View[S ui.StringValue](state *State, text S, o Options) ui.Element`) with `*inlineedit.State`, `inlineedit.Options`, `inlineedit.Preset`, `inlineedit.Labels`, `inlineedit.Selection`, `inlineedit.Request`, and `inlineedit.Change`. `text` accepts `string`, `func() string`, `*ui.Signal[string]`, `*ui.Memo[string]`, or `*ui.Async[string]` (for an interface `ui.Reader[string]`, pass its Get method as the getter).
- Options channels: `Options.Description` is `prop.Text` (`prop.Str` or `func() string`) and `Options.ReadOnly` is `prop.Bool` (`prop.True`, `prop.Flag`, or `func() bool`); `FontSize`, `LineHeight`, `Placement`, `Embedded`, `Labels`, initial `Presets`, `OnRequest`, `OnCancel`, and `OnAccept` are mount-time static options (update presets live via `State.SetPresets`).
- Placement & phases: `inlineedit.PlacementBelow` (zero-value default) and `inlineedit.PlacementAuto` both prefer below the selection and flip above automatically when space below cannot fit, `inlineedit.PlacementAbove`; `inlineedit.Idle`, `inlineedit.Prompt`, `inlineedit.Generating`, `inlineedit.Review`, `inlineedit.Failed`; errors `inlineedit.ErrDocumentChanged`, `inlineedit.ErrStaleRequest`.
- Forms: `InlineEdit-01..InlineEdit-06` (selection rewrite, embedded controls, streaming preview, review/accept, failure recovery, deletion).

## State, Identity & Host Ownership

- Retain one `inlineedit.State` per document and window (zero value is ready; never copy after use; pass `nil` for read-only selectable text, or wrap in `ui.DynamicOn` to switch state owners). Chain native `.Disabled(...)` on the returned `ui.Element` to disable interaction, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No public `Close()` method exists on `x/inlineedit`; unmount cancels only view-started requests via the captured `OnCancel`. Entering `ReadOnly` stops even a host-started request, invokes `OnCancel` if supplied and returns to the last completed proposal or instruction. Cancel remaining jobs when disposing the owner.
- Host owns the authoritative document text, AI provider calls (`Options.OnRequest`), cancellation (`Options.OnCancel`), and document writes (`Options.OnAccept` checking `Change.Before` before applying `Change.After`).
- Publish async worker outcomes back on the original UI thread via `Window.Update` (or `ui.Current().Post` captured on the UI thread) using `State.Preview`, `State.Resolve`, or `State.Fail`.

## Key Contracts & Pitfalls

- `State.Select` uses half-open rune offsets (`inlineedit.Selection{Start, End}`), rejects documents above 256 KiB or invalid UTF-8, and requires exact source matching rather than substring search.
- `State.Preview` displays partial results in the bar while keeping the prose reference stable; only `State.Resolve` installs a reviewable inline diff, and `State.Accept` rejects partial previews or changed source documents (`inlineedit.ErrDocumentChanged`).
- `State.Stop` and `State.Discard` return `(Request, bool)` so the host cancels obsolete provider work; stale replies return `inlineedit.ErrStaleRequest` (or `false` from `State.Fail`).
- Enter activates the focused action. When focus follows a changed result, an empty replacement focuses Discard to prevent accidental deletion. Other changes focus Accept when available.
- Keyboard selection supports `Ctrl+K` / `Super+K` to open the prompt; `State.EditInstruction` returns to prompt editing without discarding an existing completed proposal. `Ctrl+Enter` / `Super+Enter` accepts a completed proposal during review (including after a failed retry). While editing instructions, the control consumes the shortcut without accepting or forwarding it. Multi-line selections and wrapped diffs keep the floating bar anchored horizontally to the start of the selection's first line.

## Related & Next Hop

- AI streaming, cancellation, and diff patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Overlay anchoring and keyboard dismissal: [patterns-overlays.md](../patterns-overlays.md)
