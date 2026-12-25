# Tool calls and execution groups

`card.ToolCall` renders a single invocation with caller-localized name, status, detail and optional actions. Retain disclosure state per invocation and key `ui.For` by invocation ID when the surrounding list changes order. The host supplies the input, output and execution outcome. [Tool call implementation](../../ui/card/tool_call.go)

Set `OnOpenSummary` to make the summary a focusable action. `DiffStats` shows additions and deletions inline. Hovering the header or focusing the header or its trailing button with the keyboard reveals `TrailingAction` in the status slot. It can cover the spinner while work is running without moving the other columns. Pass `nil` for `Detail` and `Actions` on `card.ToolCall` to render a header-only row. `ToolCallOptions.Style` selects the resting frame (`ToolCallQuiet`, `ToolCallSoft`, or `ToolCallOutlined`). Running, attention, failed, action-bearing, compaction-field, and expanded rows always retain their frame.

## Status and disclosure

Use `Busy` while work is running, `Attention` while a blocking decision halts progress, `SoftAttention` for a deferrable or optional prompt (neutral card border/surface, quiet neutral status pill, and a subdued amber indicator dot), and `Succeeded` when the host has a successful result. `Status` stays in the accessible header name. While the trailing action occupies the status slot, its tooltip uses the action's `Tooltip` or falls back to its `Label`. Supply `CompactStatus` for a shorter badge on narrow rows. Keep one `*ui.Signal[bool]` per invocation for disclosure. Text and boolean fields (`Name`, `Summary`, `Status`, `Elapsed`, `CompactStatus`, `Busy`, `Succeeded`, `Failed`, `Attention`, `HideStatusText`) accept `prop.Text` / `prop.Bool` getter closures directly (use `prop.Str` / `prop.True` / `prop.Flag` for static values or pass a signal getter for live updates). `HideStatusText` suppresses the visible label while retaining the accessible status. Narrow rows compress the summary first, then release `NameWidth` padding or degrade the title to icon-only before truncating the status badge or elapsed readout. The detail and action slots build their elements when mounted. Bind changing content inside the slots.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
expanded := ui.NewSignal(false)
card.ToolCall(expanded, card.ToolCallOptions{
	Name:      prop.Str("Compile"),
	Status:    prop.Str("Finished"),
	Succeeded: prop.True,
	Detail:    func() { ui.Text("Build completed.") },
})
```

## Input, output and decisions

Use separate [code readers](code-block.md) for input and output, or a [Markdown reader](markdown-reader.md) for formatted text. A host that accepts a decision can supply action buttons and update the invocation when it receives the result. Keep drafts with the request's identity. The [task card](task-card.md) presents a delegated task and its own state.

## Execution groups

The [group implementation](../../ui/card/tool_group.go) renders related calls in a disclosure section, tightening nested child indentation automatically on narrow containers. Passing `nil` for `state` in `card.ToolGroup(nil, o)` renders nothing and returns a zero `ui.Element{}`. `ToolGroupOptions.Header` (`ToolCallOptions`) configures the parent summary `ToolCall` rendered at the top of the group, `ToolGroupOptions.Style` chooses between a unified container (`ToolGroupContained`, default) and separated cards (`ToolGroupSeparated`), while `FailureText` surfaces a localized failure summary on the collapsed header. Call `ToolGroupState.Dismiss()` before unmounting or retiring to close the category overflow menu while keeping disclosure and active filter state intact for reuse. The host supplies row order, categories and summary counts. [Category controls](../../ui/card/tool_group_filter.go) present the available filters and accept a `ToolGroupFilterPriority` (`ToolGroupFilterPending` > `ToolGroupFilterFailed` > `ToolGroupFilterRunning` > `ToolGroupFilterCompleted`) so urgent categories stay visible outside the overflow menu while completed categories fold first. The [Gallery implementation](../../internal/gallery/tool_call.go) shows how to compose calls and groups.

## Recap

`card.Recap(state, o)` renders a conversation recap using the standard tool header and paints a lower-edge beam while `Busy`. Passing `nil` for `state` (`*card.RecapState`) returns a zero `ui.Element{}`. The first settled successful result with non-nil `Detail` opens automatically, and subsequent updates preserve the reader's disclosure choice.

## Translated thinking card

`card.ThinkingCard(expanded, o)` (`ui/card/thinking.go`, Gallery `ToolCall-08`) renders a `ToolCall` variant for reasoning traces with optional post-completion translation. While `Busy` is true or `TranslationReady` is false, it displays the original summary and ordinary running or settled indicator without flashing partial translations. Once settled with `TranslationReady` true, the 16-DIP status slot (`ResultMark`) displays a compact `icons.Languages` mark aligned with sibling `ToolCall` rows (purple when viewing translated, muted when viewing original), reveals a clickable quick-toggle on hover/focus (`TrailingAction`), and appends a hairline-separated translation footer inside the expanded detail to switch between `card.TranslationViewTranslated` and `card.TranslationViewOriginal`.

## Icon color

`ToolIconTint(tok, tone, tint)` resolves a category color against resolved `*theme.Tokens` (falling back to the active window or default Light tokens when `tok` is `nil`). Set `ToolCallOptions.IconTone` to a category and optionally override the appearance tint with `IconTint`. A nontransparent `IconColor` takes precedence over the category. An ordinary running call retains a supplied nontransparent icon tint, mixed slightly toward primary ink. Set `BusyIconAccent` to use the info accent. Attention and failure take priority. [Public card tests](../../tests/card)
