# Tool calls and execution groups

`card.ToolCall` renders a single invocation with caller-localized name, status, detail and optional actions. Retain disclosure state per invocation and use a stable key when the surrounding list changes order. The host supplies the input, output and execution outcome. [Tool call implementation](../../ui/card/tool_call.go)

## Status and disclosure

Use `Busy` while work is running, `Attention` while a decision is pending and `Succeeded` when the host has a successful result. Supply `Status` for the accessible description and hover text. Retain `expanded` as a bool on the host. `HideStatusText` suppresses the visible label while retaining that description. The detail and action callbacks build their elements synchronously for the current frame.

```go
card.ToolCall(c.Key("compile"), &expanded, card.ToolCallOptions{
    Name:      "Compile",
    Status:    "Finished",
    Succeeded: true,
})
```

## Input, output and decisions

Use separate [code readers](code-block.md) for input and output, or a [Markdown reader](markdown-reader.md) for formatted text. A host that accepts a decision can supply action buttons and update the invocation when it receives the result. Keep drafts with the request's identity. The [task card](task-card.md) presents a delegated task and its own state.

## Execution groups

The [group implementation](../../ui/card/tool_group.go) renders related calls in a disclosure section. The host supplies row order, categories and summary counts. [Category controls](../../ui/card/tool_group_filter.go) present the available filters. The [Gallery implementation](../../internal/gallery/tool_call.go) shows how to compose calls and groups.

## Icon color

`ToolIconColor` and `ToolIconTint` resolve a semantic icon tone through the active theme. A zero `IconColor` uses monochrome resting icons. Running, attention and failed states keep their own state colors. [Public card tests](../../tests/card)
