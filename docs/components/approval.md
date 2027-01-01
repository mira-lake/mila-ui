# Approval card

The [approval package](../../x/approval) builds on the [tool call card](tool-call.md). The Tool Calls module includes four [interactive examples](../../examples/approval/approval.go).

| Form | Interaction |
| --- | --- |
| `Approval-01` | Inspect the working directory and command, then allow once, decline, or use the arrow beside Decline to decline and stop. |
| `Approval-02` | Compare two patches and decide for both files. Source shows the full proposed text, even after you decline. |
| `Approval-03` | Inspect the read-only result of an independent simulated run. Your choice in the approval example has no effect on this result. |
| `Approval-04` | Choose an export format and enter a report title. Submit to see both answers or reset to start again. |

Decisions and answers stay local. The examples never run the command or write files.

## Basic use

```go
package review

import (
    "github.com/mira-lake/mila-ui/ui/prop"
    "github.com/mira-lake/mila-ui/x/approval"
)

func Preview(state *approval.State, command approval.Command) {
    approval.Card(state, approval.Options{
        Name: prop.Str("Command"),
        Command: &command,
        ReadOnly: prop.True,
    })
}
```

The host retains an `approval.State` for each immutable request in a window. Its zero value is collapsed. Use `SetOpen(true)` before mounting to reveal pending details. When a new request supersedes an earlier one, replace both the state and the keyed row. Unmounting releases the view resources. Discard the state when the request expires.

## Question answers

Read each answer with `state.Answer(index)` using the question's zero-based index. A question with options accepts one choice by default and returns its exact label. Set `approval.Question.Other` to allow a custom answer. A question without options always accepts free-form text.

Set `approval.Question.Optional` to let users clear a single-choice answer. On an editable card, **Clear selection** appears when a choice is selected or a recorded answer matches none of the available options. Clearing discards any Other draft and returns the answer to `""`. The host remains responsible for validating required answers.

Set `approval.Question.MultiSelect` to show checkboxes. The answer is a JSON array of checked labels in option order, such as `["Build","Test"]`. Enable `Other` as well to let users add a custom answer alongside presets. Checking Other appends the trimmed text last if it is nonempty and distinct from the checked labels. Unchecking Other preserves the draft. With no entries the answer is `""`.

Pass the same format to `state.SetAnswer(index, value)` to prefill or replace a selection. Preset labels take precedence, and repeated labels match successive options in order. With Other enabled, one distinct nonblank unmatched label restores the custom draft. Two or more leave Other unchecked and display the full recorded answer alongside any matched presets. The card also displays the recorded value if it cannot restore any choices, including when the JSON is malformed. Empty multi-select answers (`""`, `[]` or JSON `null`) return `""` and show no record. Restored nonempty answers keep their original encoding until the user edits the selection.

## Exact source and actions

- Supply the original command and its complete working directory. Copy controls preserve the original strings.
- Keep files in source order. Each record carries raw text and may also carry a verified patch. If the structured data is incomplete, preserve the raw view, explain the problem, and withhold approval by setting `Action.Disabled` on consent actions. Set `Options.MissingDetail` (`prop.Bool`) to force the missing-detail warning callout even when partial metadata is present (zero value `nil` shows it only when no payload is present; non-empty `Options.Warning` takes precedence, and the callout itself does not block bound actions).
- Pass non-secret questions and exact option labels in source order. Only offer a custom answer when the question permits one.
- The footer shows the total file count beside the actions for editable multi-file requests without commands, questions, warnings or missing details. If an action grants wider access, such as a directory or session, set `Options.Scope` to describe that access or use `func() string { return "" }` to hide the text (`prop.Str("")` selects the default).
- Supply only actions the host offers. Each callback must verify request identity, revision and access again. Display decisions and tool execution outcomes independently.
- The card preserves the left-to-right order of `Options.Actions`. Put approval or continuation on the far right and rejection to its left.
- Set `Action.Menu` to a short list of `approval.MenuItem` values. The main button runs `Action.OnClick`. Tab reaches the adjacent arrow next. Down opens the menu, and Escape dismisses it without a decision. Give each item a unique stable `Key`, a localized `Label`, and its own `OnClick`. Use `Danger` for destructive choices. Reserve the main button's key with a `-menu` suffix for the arrow. Existing button keys take precedence if keys collide.
- A nil `Action.OnClick`, `Action.Disabled` returning true, or a read-only card disables both halves. A nil `MenuItem.OnClick` disables that item.
- Mounting or expanding the card does not move focus to a decision button. Press Enter once on a focused, enabled button or menu item to activate it. Clicks and assistive presses also work.
- Supply `Options.OnConfirmKey` (`func(ui.KeyEvent) bool`) to allow additional modified Enter shortcuts. Plain Enter works without it. Space, Escape, key repeats and active IME composition never confirm a decision.

## Layout

Allow the card to fill the reading column and leave room for expanded content.
The working directory wraps. The file index scrolls within the card, and the
selected file owns the current preview. The file header keeps the path on one
line and truncates long paths with an ellipsis. Hover over a truncated path
to see it in full. The copy button beside the path always copies the full path.
