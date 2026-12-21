# Approval card

[Approval-01](../../examples/approval/approval.go) displays a command review whose decisions stay local. The [approval package](../../x/approval) also supports file inspections, ordered questions and read-only results. It builds on the [tool call card](tool-call.md).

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

## Exact source and actions

- Supply the original command and its complete working directory. Copy controls preserve the original strings.
- Keep files in source order. Each record carries raw text and may also carry a verified patch. If the structured data is incomplete, preserve the raw view, explain the problem, and withhold approval.
- Pass non-secret questions and exact option labels in source order. Read the answer for each question by its zero-based index. Only offer a custom answer when the question permits one.
- Supply only actions the host offers. Each callback must verify request identity, revision and access again. Display decisions and tool execution outcomes independently.
- Activation requires a direct click or a host-approved modified Enter on a focused button. Keep the key callback unset for click-only operation. Unmodified Enter, Space, Escape, repeated key events and active composition do not grant approval.

## Layout

Allow the card to fill the reading column. Full paths wrap, the file index scrolls within the card and the selected file owns the current preview. Leave enough vertical space for expanded content.
