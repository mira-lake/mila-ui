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

Publish a fresh pointer for each phase. Append during Writing, then freeze Markdown in Ready. In OnDecide, publish Submitting synchronously before starting work. Return to Ready with Error to retry. Use Decided with Result for completion, or Replaced and a fresh State for a revision. The host owns persistence, link handling and execution.

## Key Contracts & Pitfalls

- Use `State.Restore` to replace a ready review from a matching decision. It validates the entire draft and recomputes the Markdown from the edits.
- Keep each version in its own state so history stays readable.
- Preserve quoted feedback when SourceChanged is true. Its original offsets may be stale.
- Return to Ready with the original source after a failed decision so review drafts remain available.
