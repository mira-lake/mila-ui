# Tool calls and execution groups

`toolcall.ToolCall` (`github.com/mira-lake/mila-ui/x/toolcall`) renders a single invocation with caller-localized name, status, detail and optional actions. Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1 compatibility commitment, and may change as domain patterns evolve. Retain disclosure state per invocation and key `ui.For` by invocation ID when the surrounding list changes order. The host supplies the input, output and execution outcome. [Tool call implementation](../../x/toolcall/toolcall.go)

Set `OnOpenSummary` to make the summary a focusable action. If a card switches files, give each file a stable `OpenSummaryLabel`. Without it, switching targets during a press opens the new target on release. `DiffStats` shows additions and deletions inline. Hovering the header or focusing the header or its trailing button with the keyboard reveals `TrailingAction` in the status slot. It can cover the spinner while work is running without moving the other columns. A pending press is canceled if the action disappears or its label, icon, or visibility changes. Pass `nil` for `Detail` and `Actions` on `toolcall.ToolCall` to render a header-only row. `toolcall.Options.Style` selects the resting frame (`toolcall.Quiet`, `toolcall.Soft`, or `toolcall.Outlined`). Running, attention, failed, action-bearing, compaction-field, and expanded rows always retain their frame.

## Status and disclosure

When collapsing a row removes the focused control in `Detail`, focus returns to the header unless the user has moved it elsewhere. Put the reply button in `Detail` and call `expanded.Set(false)` after the host accepts the answer.

Use `Busy` while work is running, `Attention` while a blocking decision halts progress, `SoftAttention` for a deferrable or optional prompt (neutral card border/surface, quiet neutral status pill, and a subdued amber indicator dot), and `Succeeded` when the host has a successful result. `Status` stays in the accessible header name. While the trailing action occupies the status slot, its tooltip uses the action's `Tooltip` or falls back to its `Label`. Supply `CompactStatus` for a shorter badge on narrow rows. Keep one `*ui.Signal[bool]` per invocation for disclosure. Text and boolean fields (`Name`, `Summary`, `Status`, `Elapsed`, `CompactStatus`, `Busy`, `Succeeded`, `Failed`, `Attention`, `HideStatusText`) accept `prop.Text` / `prop.Bool` getter closures directly (use `prop.Str` / `prop.True` / `prop.Flag` for static values or pass a signal getter for live updates). `HideStatusText` suppresses the visible label while retaining the accessible status. Narrow rows compress the summary first, then release `NameWidth` padding or degrade the title to icon-only before truncating the status badge or elapsed readout. The detail and action slots build their elements when mounted. Bind changing content inside the slots.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)
```

```go
expanded := ui.NewSignal(false)
toolcall.ToolCall(expanded, toolcall.Options{
	Name:      prop.Str("Compile"),
	Status:    prop.Str("Finished"),
	Succeeded: prop.True,
	Detail:    func() { ui.Text("Build completed.") },
})
```

## Input, output and decisions

Use separate [code readers](code-block.md) for input and output, or a [Markdown reader](markdown-reader.md) for formatted text. A host that accepts a decision can supply action buttons and update the invocation when it receives the result. Keep drafts with the request's identity. The [task card](task-card.md) presents a delegated task and its own state.

## Execution groups

The [group implementation](../../x/toolcall/group.go) renders related calls in a disclosure section, tightening nested child indentation automatically on narrow containers. Passing `nil` for `state` in `toolcall.Group(nil, o)` renders nothing and returns a zero `ui.Element{}`. `toolcall.GroupOptions.Header` (`toolcall.Options`) configures the parent summary `ToolCall` rendered at the top of the group, `toolcall.GroupOptions.Style` chooses between a unified container (`toolcall.GroupContained`, default) and separated cards (`toolcall.GroupSeparated`), while `FailureText` surfaces a localized failure summary on the collapsed header. Read `toolcall.GroupState.Open()` to track expansion. Call `toolcall.GroupState.Dismiss()` before unmounting or retiring to close the category overflow menu while keeping disclosure and active filter state intact for reuse. The host supplies row order, categories and summary counts. [Category controls](../../x/toolcall/group_filter.go) present the available filters and accept a `toolcall.GroupFilterPriority` (`toolcall.GroupFilterPending` > `toolcall.GroupFilterFailed` > `toolcall.GroupFilterRunning` > `toolcall.GroupFilterCompleted`) so urgent categories stay visible outside the overflow menu while completed categories fold first. The [Gallery implementation](../../internal/gallery/tool_call.go) shows how to compose calls and groups.

## Recap

`toolcall.Recap(state, o)` renders a conversation recap using the standard tool header and paints a lower-edge beam while `Busy`. Passing `nil` for `state` (`*toolcall.RecapState`) returns a zero `ui.Element{}`. The first settled successful result with non-nil `Detail` opens automatically, and subsequent updates preserve the reader's disclosure choice.

## Translated thinking card

`toolcall.Thinking(expanded, o)` ([implementation](../../x/toolcall/thinking.go), Gallery `ToolCall-08`) displays `OriginalSummary` and original detail while `Busy` is true or `TranslationReady` is false; when `TranslationReady` is true and `TranslationFailed` is false, `TranslatedSummary` replaces `OriginalSummary` (falling back to `OriginalSummary` if empty) only while `Busy` is false and `View` selects `toolcall.TranslationViewTranslated`. Set `toolcall.ThinkingOptions.TranslationFailed` to mark a translation error and keep the original visible, even if `TranslationReady` is still true. `Failed` reports a reasoning invocation error and leaves an available translation usable.

The header reports translation progress, completion, or failure with a read-only indicator and an accessible description. Once a translation is available, the expanded detail footer provides the only translation toggle, displaying `TranslatedBadgeLabel` or `OriginalBadgeLabel` as its compact view caption and `ShowOriginalLabel` / `ShowTranslatedLabel` as the toggle button label (all four `prop.Text` fields fall back to localized defaults when empty). Its pressed state means the translated text is visible. Selecting the original leaves the translation completion indicator in place. Use `View` and `OnViewChange` to control the choice between `toolcall.TranslationViewTranslated` and `toolcall.TranslationViewOriginal`.

## Icon color

`toolcall.IconTint(tok, tone, tint)` resolves a category color against resolved `*theme.Tokens` (falling back to the active window or default Light tokens when `tok` is `nil`). Set `toolcall.Options.IconTone` to a category and optionally override the appearance tint with `IconTint`. Bind `IconColor` to a color getter for live updates. A nontransparent result takes precedence over the category. A nil getter or transparent result uses the category and state colors. An ordinary running call retains a supplied nontransparent icon tint, mixed slightly toward primary ink. Set `BusyIconAccent` to use the info accent. Attention and failure take priority. [Public toolcall tests](../../tests/x/toolcall)
