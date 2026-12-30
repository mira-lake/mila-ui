---
packages: ["x/planreview"]
---

# Plan review (`x/planreview`)

Use `github.com/mira-lake/mila-ui/x/planreview` for a versioned Markdown proposal before execution (PlanReview-01).

## Use / Do Not Use

- Use for proposals before execution.
- For progress during execution see [todo.md](todo.md).

## Entry Points & Forms

Import `github.com/mira-lake/mila-ui/x/planreview` for PlanReview-01.

Retain one zero-value `planreview.State` per version and share it between `planreview.Card` and a bounded `planreview.Panel`. Pass the same reader of immutable `*planreview.Plan` values in `planreview.CardOptions` and `planreview.PanelOptions`. Use OnOpen and OnClose to control the panel.

## State, Identity & Host Ownership

Supply a nonempty ID and Version. Publish a fresh pointer for each phase. Each pointer can deliver one decision per State. Append during Writing, then freeze Markdown in Ready. In OnDecide, publish Submitting synchronously before starting work. Set Action on Submitting and Decided. A zero Action displays execution. Return to Ready with Error and a fresh pointer to retry. Use Decided with Result for completion, or Replaced and a fresh State for a revision. The host owns persistence, link handling and execution.

## Key Contracts & Pitfalls

- Use `State.Restore` to replace a ready review from a matching decision. It validates block edits and range shape, preserves rendered quotes and recomputes Markdown from edits. Ambiguous quotes can remain unhighlighted.
- Keep each version in its own state so history stays readable.
- Preserve quoted feedback when SourceChanged is true. Its original offsets may be stale.
- Escape dismisses the selection menu first, then saves a draft and returns focus to its block. With neither open, Escape requests panel closure. Cancel discards the draft.
