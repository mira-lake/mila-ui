---
packages: ["x/approval"]
---

# Approval Card (`x/approval`)

A desktop review surface for commands, file changes, and non-secret questions. This package is experimental.

## Use / Do Not Use

- Use a card for a single immutable request, including a read-only result.
- Do not collect secrets or use a button label, summary, or displayed path to reconstruct a request.
- Choose a general tool card for a compact status row without review controls.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/approval`.
- `approval.Card(state, options)` renders a retained `approval.State` and `approval.Options`. The card fills the available width.
- Pass the full `approval.Command`, ordered `approval.File` records, or ordered `approval.Question` records with their original `approval.Option` values.
- `Approval-01` previews a command and its working directory with local allow, decline, and decline-and-stop choices.
- `Approval-02` reviews two patches under one decision. Source shows each file's proposed text even after a decline. `Approval-03` shows an independent simulated result with `ReadOnly: prop.True` and no actions. Both support switching files.
- `Approval-04` collects a preset and a free-form answer without preselecting a choice. Use `approval.State.SetAnswer(index, "")` to clear each answer when resetting.

## State, Identity & Host Ownership

- Keep a separate state per window and proposal. Replace it when the request, choices, or permission changes.
- `approval.State.SetOpen(true)` reveals pending details. `approval.State.SelectFile(index)` selects a file by its zero-based index.
- `approval.State.Answer(index)` returns the exact answer for the question at that index. Read all answers in the original order.
- Questions with options default to single choice. Set `approval.Question.MultiSelect` to show checkboxes. Questions without options always accept free-form text.
- Set `approval.Question.Optional` to let users clear a single-choice answer on an editable card, including an unmatched recorded answer. Clearing discards any Other draft and restores `approval.State.Answer(index)` to `""`.
- For multiple selections, `approval.State.Answer` returns a JSON array of checked labels in option order or `""` for no entries. Enable `approval.Question.Other` to append trimmed custom text when checked, nonempty and distinct from the checked labels. Unchecking Other preserves the draft.
- Pass the same format to `approval.State.SetAnswer`. Once the card identifies a multi-select question, `State.Answer` returns `""` for empty arrays and JSON `null`. Restored nonempty answers retain their original encoding until the user edits the selection. Repeated labels match successive presets first. With Other enabled, one distinct nonblank unmatched label restores the draft. Multiple such labels leave Other unchecked and display the full recorded answer alongside matched presets.
- The host supplies `approval.Action` callbacks. Validate the original request and authorization again on each invocation.
- A state needs no explicit close. Release it with its owner and drop any pending text when its request expires.

## Key Contracts & Pitfalls

- Supply only offered actions. Use `ReadOnly` for history, and disable acceptance via `Action.Disabled` when scope or details are incomplete. While an asynchronous `ReadOnly` or `Action.Disabled` check is pending or has failed, the affected controls stay unavailable. `Options.MissingDetail` (`prop.Bool`) forces the warning callout even with partial metadata (non-empty `Options.Warning` takes precedence; `nil` warns only with no payload) and does not block bound actions.
- Supply `approval.Options.Actions` in visual order, with approval or continuation on the far right and rejection to its left. Set `approval.Action.Menu` to a few `approval.MenuItem` values with distinct stable keys and callbacks. Mark destructive choices with `Danger`. The main button keeps its action. Tab reaches the arrow next, Down opens the menu, and Escape dismisses it. Read-only or disabled actions block both halves.
- Mounting or expanding the card does not move focus to a decision button. Press Enter once on a focused, enabled button or menu item to activate it. Clicks and assistive presses also work.
- Supply `Options.OnConfirmKey` (`func(ui.KeyEvent) bool`) to allow additional modified Enter shortcuts. Plain Enter works without it. Space, Escape, key repeats and active IME composition never confirm a decision.
- Leave `Options.Summary` unset to show a single file path or the localized file count in the header. The footer shows the count for editable multi-file requests without commands, questions, warnings or missing details. For wider grants such as a directory or session, describe the actual scope in `approval.Options.Scope` or hide it with `Scope: func() string { return "" }`. `prop.Str("")` returns nil and selects the default.
- Set `File.Navigation` to an `approval.FileNavigation` with `OnOpen` for source and `OnOpenDiff` for the change snapshot. Omit unavailable callbacks. A single named file with default summaries uses the header. Custom summaries and multi-file reviews put the actions beside the selected file’s controls. Navigation remains available in read-only cards and never confirms a decision.
- Provide the raw source along with any validated patch. Keep command text and paths intact. Long file names shorten visually beside the path copy button, which always copies the full path. The toolbar copies the visible diff or source.
- A choice, delivery receipt, and execution result are independent observations.

## Related & Next Hop

- [Tool cards](tool-call.md), [diff viewer](diff-viewer.md), [radio cards](radio-cards.md)
