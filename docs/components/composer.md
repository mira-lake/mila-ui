# AI Composer

`github.com/mira-lake/mila-ui/x/composer` combines a multiline editor, completion, attachments,
execution settings and delivery controls for AI conversations. Packages under
`x/*` are experimental, are not covered by the stable `ui/*` v1 compatibility
commitment, and may change as domain patterns evolve.
See [Composer ownership](../architecture/composer-design.md) for the
division of responsibilities between the host and the controls.

In the Gallery, open **AI Conversation → AI Composer** for the shell,
completion, attachments, toolbar, utility rail, input orchestration,
complete conversation, settings, and verbatim protection block (`Composer-09`)
examples. **AI Conversation → Model
Selector** shows the standalone session selector and both reasoning bars.

## Verbatim protection blocks

Enable `Options.VerbatimWrap` (`prop.Bool`) when input translation is active so
typing `[[` (or fullwidth `【【`) automatically inserts `]]` with the caret
inside `[[|]]` and highlights paired spans as editable purple inline pills
(`composer.TriggerVerbatim`). Add `composer.KeepVerbatimAction(group)` (or set
`ToolbarAction.WrapVerbatim: true`) in the leading `+` menu to wrap the active
selection or insert an empty `[[]]` block via `State.WrapSelectionVerbatim()`.
Call `composer.ExtractVerbatimSpans(ev.Text)` inside `OnSubmit` to strip outer
delimiters and obtain exact UTF-8 byte ranges (`PlainStart`, `PlainEnd`) for
the host translation pipeline and `speechbubble.TagVerbatim` echo chips.

The OLED appearance uses a black draft card and black attachment chips. A brighter neutral edge marks draft focus and follows the pointer or keyboard target in completion, action and execution lists. Attachment scope uses a check mark for inclusion. Send and recording controls retain their action styling.

## WorkingBar settings in the Gallery

Open **Composer Utility Rail** for the WorkingBar
example and settings. The page shows the interactive example, state controls,
and **WorkingBar settings** before the usage code. The settings control
the activity mark, reduced motion, inline reading visibility and order, detail
group order and per-group readings, and the tools on the right. Drag a
32-DIP grip or use the arrow keys on it to set priority. The lists use the
[Compact Reorderable List](reorderable-list.md) pattern. Narrow bars give
up space in inline priority order, while **Details** follows its own display
settings. In **State controls**, change the execution state and Goal state
independently. Mount `composer.GoalPopover` with a retained `GoalState`
and call `GoalState.Dismiss()` to close the popover. Supply live goal fields
(`Status`, `Title`, `Summary`, `Elapsed`, `Rounds`, `Usage`, `BudgetRatio`) as
getters on `GoalOptions` and handle pause, resume, cancel and
clear through its callbacks. The **Input Orchestration** example places
the queue controls below the WorkingBar preview.

Queue blocks share a fixed width and trailing Remove slot. When the next block
takes the same place, its Remove button stays under the pointer. The title and
badges use the full block at rest. Hover or focus a block to open its preview and
reveal its trailing actions. The title stays visible up to the action buttons,
with a short fade at their edge. The return arrow withdraws the turn to the
editor. Scroll the queue horizontally in a narrow composer. When the focused
block is removed, focus follows the next block, the previous block at the end,
or the editor when the queue is empty. After removal, the remaining titles
settle into place and an empty rail closes smoothly. Remove is immediately
available in the replacement slot, including at the scrolled end of the queue.
The preview follows the pointer while keyboard focus stays on its control.
Reduced motion applies the layout at once.

## Complete conversation example

The [composer architecture](../architecture/composer-design.md#composition) maps the editor, actions, completion and queued drafts to their owners.

In `OnSubmit`, use `state.EnqueueSubmission(event)` before clearing the draft
when the host accepts a message for later dispatch. The queued turn carries
structured references, accepted attachment metadata, copies of in-memory file
bytes, original paths for disk files, and collapsed text. Read file metadata
with `QueuedAttachment.FileSummary` to display a name and size without
copying file bytes. Use `QueuedAttachment.File` or
`QueuedAttachment.PastedSnippet` for the original contents after dispatch.
Keep disk paths accessible for the lifetime of the queue. A file
preview bitmap belongs to the active editor and is rebuilt when a turn is
checked out.

Checkout exchanges the active draft with the selected pending turn. Saving or
canceling restores the original draft, including its files, collapsed text and
lightweight attachment inclusion choices. A checked-out head pauses dispatch.
If the host hides the queue during checkout, the editor retains its Save and
Cancel actions. Both return to the stashed draft before ordinary submission
resumes. The host controls when to call `PopNextBlock` and owns session status,
execution settings and real dispatch.

## Controlled ownership

Create the model once with `NewModel()` and pass `m.View` as the window
view. Each time MyGo mounts the view, `View` creates one composer.
Pass live getters directly on `Options` (`Status`, `Voice.Phase`,
`Voice.Elapsed`, etc.). Changing the status or voice phase updates the controls
while the editor stays mounted.

```go
package composerexample

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

type Model struct {
	Composer     composer.State
	Status       *ui.Signal[composer.Status]
	VoicePhase   *ui.Signal[recorder.Phase]
	VoiceElapsed *ui.Signal[time.Duration]
}

func NewModel() *Model {
	return &Model{
		Status:       ui.NewSignal(composer.StatusIdle),
		VoicePhase:   ui.NewSignal(recorder.Idle),
		VoiceElapsed: ui.NewSignal(time.Duration(0)),
	}
}

func (m *Model) View() {
	composer.Composer(&m.Composer, composer.Options{
		Status:         m.Status.Get,
		SubmitShortcut: composer.SubmitModEnter,
		Voice: composer.VoiceOptions{
			Enabled:   true,
			Phase:     m.VoicePhase.Get,
			Elapsed:   m.VoiceElapsed.Get,
			OnStart:   func() { m.VoicePhase.Set(recorder.Recording) },
			OnConfirm: func() { m.VoicePhase.Set(recorder.Processing) },
			OnCancel:  func() { m.VoicePhase.Set(recorder.Idle) },
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			m.Composer.ClearDraft()
			m.Status.Set(composer.StatusStreaming)
		},
		OnStop: func() {
			m.Status.Set(composer.StatusIdle)
		},
	}).Key("chat-composer")
}
```

Keep one [`State`](../../x/composer/state.go) at a stable address per
conversation and window. Its zero value is ready to use. To switch
conversations, wrap `composer.Composer` in `ui.DynamicOn` keyed by the active
`*composer.State`. A nil state gives the mount its own
draft. Call `Close()` when permanently disposing of a host-owned state.
The optional `.Key(...)` on the returned element names it for automation.

The host owns session status, persistence, voice capture, transcription
and request execution. The example simulates immediate streaming and
cancellation. In a live session, update the signals from confirmed events.
Capture `c := ui.Current()` before starting background work and use `c.Post`
to check the current request and apply its results on the UI thread.

Submission leaves the draft intact until the host clears or replaces it.
`ClearDraft`, `ReplaceDraft`, `ReplaceDraftWithReferences` and queue
operations publish their own changes. After writing exported fields such
as `State.PlanMode` directly, call `State.Refresh()` on the UI thread.

## Editing ergonomics and shortcuts

Call `State.SetSubmitShortcut` and `State.SetUsageBorderEnabled` on the window
thread to update the mounted composer. Both preserve the editor, selection,
and undo history. Calls while unmounted have no effect. Initialize
`Options.SubmitShortcut` and `Options.UsageBorder.Enabled` from the current
preferences on each mount.

- **Default submit shortcut (`SubmitModEnter`)**: `Enter` inserts a newline;
  `Ctrl+Enter` or `Cmd+Enter` (`Super+Enter`) submits a non-empty draft.
- **Chat submit shortcut (`SubmitEnter`)**: plain `Enter` submits; `Shift+Enter`
  inserts a newline.
- **IME composition guard**: while native input-method preedit is active,
  submission shortcuts, `Shift+Tab`, draft-slot shortcuts, and `Escape` voice
  cancellation defer to the input method.
- **Plan mode (`Shift+Tab`)**: toggles `State.PlanMode` and notifies
  `OnPlanModeChange`. The toolbar shows a clickable Plan pill and the
  card stays neutral by default. Pass `Options.PlanTint` (`func() theme.Tint`)
  returning `theme.TintPercent(100)` for full tint or a smaller percentage for a
  subtler effect. The dark theme keeps its neutral surface and tints the
  border. With the usage border enabled, Plan tint changes the arc color
  while the arc length continues to show remaining quota.
- **Perimeter usage border (`UsageBorderOptions`)**: set `UsageBorder.Enabled: true`
  with `Remaining` (`func() float64`, `0..100`) to turn the composer card's outer perimeter into
  an ambient, non-interactive remaining-usage progress ring (e.g. bound to the
  active model's shortest usable quota window). `100` closes the full perimeter
  and depletes clockwise from the top-left corner while keeping a quiet base
  track underneath; `Unknown` (`prop.Bool`) returning true (or a non-finite `Remaining`) falls back to
  a full neutral border. `UsageBorderMonochrome` (default) uses quiet neutral
  strokes, elevating luminance and focus stroke width on hover/focus without
  filling the depleted gap. `UsageBorderSemantic`
  colors the arc green above `WarnAt` (default `DefaultUsageWarnAt`, 25), amber
  at or below `WarnAt`, and red at or below `DangerAt` (default
  `DefaultUsageDangerAt`, 10).
- **Multi-slot draft box (`DraftBoxOptions`)**: enabled by default with 2 cyclic
  slots (up to 32). Switching is blocked during active checkout. Slots are switched via `Alt+Up` / `Alt+Down` (customizable through `PrevShortcut`
  and `NextShortcut`, or disabled by setting `Slots: 1`). Each slot isolates its
  own text, structured references, pasted snippets, draft attachments, and
  attachment files; calling `ClearDraft()` on submit clears only the active
  slot. A non-interactive indicator appears in the top-right corner whenever a
  non-primary slot is active or another slot holds unsent content (micro
  vertical bars for up to 4 slots, or a compact progress ring and `N/M` counter
  above 4 slots) and yields smoothly left of the hover-reveal expand button.
  Switching slots also shows a brief read-only floating preview strip above the
  composer (unless `HidePreview: true`) that fades out after ~1.2 s or
  immediately when typing resumes. `State.SelectDraftSlot`,
  `State.StepDraftSlot`, `State.DraftSlotIndex`, `State.DraftSlotSummaries`,
  and `State.ClearAllDraftSlots` expose controlled inspection and switching.
- **Expand and collapse**: a quiet top-right toggle switches between compact
  auto-grow (`MinLines`..`MaxLines`, default 2..8 lines) and an expanded height
  (`ExpandedHeight` `func() float32`, default 280 DIP) while keeping the editor's text, focus,
  selection, undo history and attachments. The height transition takes
  120 ms and follows the system's reduce-motion preference. In a bounded host,
  pass `MaxHeight` (`func() float32`) for the space available to the whole Composer. The editor
  yields height to the surrounding controls and scrolls internally. Leave
  room for the slots you supply and at least one line of editing.

## Send, stop, and delivery mode

Outside checkout, `Composer` uses [`sendbutton.Button`](send-button.md)
for the primary action. During checkout, Save commits the edited turn.

Bind `SubmitDisabled` to a permission or queue check when users may still
edit text or stop a running turn. It suppresses both the send button and
the submit shortcut. Bind `StopDisabled` to temporarily block the Stop button
and `EscapeStop` shortcut without preventing editing or follow-up submits.
`CaptureTarget` can record the session and permission
revision on press. Return a predicate that rejects release after either
has changed. Always check the destination again in the host callback.

- **`StatusIdle`**. A non-empty draft (or `HasAttachments` returning true) submits
  via `OnSubmit`. Pass `AllowEmptySubmit` (`prop.Bool`) returning true to allow the button and the
  submit shortcut to send an empty draft in this state.
- **`StatusStreaming`**. An empty draft turns the primary button into Stop and
  routes clicks to `OnStop`. Typing any non-empty draft immediately switches the
  primary button back to Send, submitting with `State.SendMode` (`SendModeQueue`,
  `SendModeSteer`, or `SendModeInterrupt`). Empty submit shortcuts never
  call `OnStop`. With an empty streaming editor, `EscapeStopSingle` stops
  on Escape and `EscapeStopDouble` requires two presses within 700 ms.
  The default is off.
- **`StatusSubmitting`**. The primary button shows progress and ignores
  activation. Submit shortcuts stay inactive until the host changes status.

Switching `State.SendMode` from the upward-opening delivery menu updates the
selected mode and calls `OnSendModeChange` without submitting the draft. By
default (`SendModeWhenStreaming`), the selector appears only while
`StatusStreaming` is active. Callers can opt into `SendModeAlways` or
`SendModeHidden`.

## Voice capture and narrow containers

When `Voice.Enabled` is true, `Composer` mounts the public in-place
`recorder.Recorder` (`Expansion: recorder.InPlace`, `Size: recorder.SizeSmall`,
`Appearance: recorder.Quiet`) in a fixed 28-DIP slot immediately to the left of
the primary action button (`Idle` shows the quiet microphone, `Recording`
switches in place to a calm `Accent.Blue`-tinted live listening button with four
animated vertical equalizer bars driven by `Voice.Samples` when supplied—or a
calm simulated vocal cadence when `Samples` is `nil`—plus a subtle inner
breathing ring and elapsed time in the tooltip and accessible value, and
`Processing` shows a calm neutral waiting ring with an `Accent.Blue.Mark` arc)
so toolbar siblings never shift or overlap. The host continues to
own capture, permissions, elapsed timing, transcription receipts, and draft
updates. While recording or processing, `Escape` inside the composer editor (when
IME composition is not active) or on the focused voice button invokes
`Voice.OnCancel`.

At container widths of 420 DIP or less, the delivery-mode trigger collapses to an
icon-only trigger with a tooltip so toolbar controls remain single-row without
clipping or overlap.

## Extension slots

`TopTray`, `Header`, `LeadingToolbar`, `TrailingToolbar` and `Footer`
are synchronous `func()` callbacks that mount application controls.
`Footer` sits below the card. Bind changing properties inside a slot to
signals. A new options value can remount the slot, so use `ui.OnCleanup`
for slot-local resources. `OnEditor` receives a `*ui.TextAreaElement`
once per mounted draft slot. Use it only while that editor is mounted.

## Four-symbol triggers and structured references

Pass `Options.Completion` (`CompletionOptions`) to enable anchored completion
popups (opening upward by default, flipping automatically below to
`surface.PlacementBelowStart` when space above is constrained and room below is
larger, and clamping safely to zero height when no space remains) for workspace
files (`@`), live entities such as model/channel profiles
and sessions (`#`), skills (`$`), and leading slash commands (`/`).

Initialize the candidate list with `NewModel(items)`. Publish a fresh list
with `m.Candidates.Set(items)` when the host loads new results. The mounted
editor keeps its draft and the next submission records the selected references.

```go
package composercompletionexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

type Model struct {
	Composer   composer.State
	Candidates *ui.Signal[[]composer.CompletionItem]
	LastRefs   []composer.Reference
}

func NewModel(items []composer.CompletionItem) *Model {
	return &Model{Candidates: ui.NewSignalFunc(items, nil)}
}

func (m *Model) View() {
	composer.Composer(&m.Composer, composer.Options{
		Completion: composer.CompletionOptions{
			Items: m.Candidates.Get,
			Categories: func() []composer.CompletionCategory {
				return []composer.CompletionCategory{
					{ID: "model", Label: "Models"},
					{ID: "session", Label: "Sessions"},
				}
			},
			OnCommand: func(item composer.CompletionItem, _ string) {
				if item.ID == "clear" {
					m.Composer.ClearDraft()
				}
			},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			m.LastRefs = ev.References
			m.Composer.ClearDraft()
		},
	}).Key("completion-composer")
}
```

- **File and folder mentions**. Set `CompletionItem.Trigger` to `TriggerMention`
  and use `"file"` or `"folder"` for the category. Give folders and files their
  full paths in `ShortToken` so they can be browsed together. The `"dir"` category
  and a label or token ending in `/` also identify folders. The `@f:` and `@d:`
  shortcuts still filter files and folders. A line reference such as
  `@main.go:42` remains a literal query. Override the shortcuts through
  `CompletionOptions.MentionCategoryPrefixes`. With two or more available
  categories, the popup shows filter tabs and groups the empty All view.
  Set `CompletionCategory.Trigger` to `TriggerMention` to supply custom tabs.
  Dynamic providers can declare tabs this way to keep them visible as results
  narrow. An empty `Trigger` scopes configured tabs to `#`.
- **Folder browsing**. Press `Tab` on a folder or click its chevron to expand
  the draft to a path such as `@docs/` and keep the popup open. Press `Enter`
  or click the folder name to commit it as a structured reference with a
  trailing space. `Tab` still accepts a file. Set `DisableFolderDrillDown`
  to make `Tab` accept folders and hide the chevron.
  With static `Items`, queries ending in `/` show direct children with folders
  first, or deeper descendants if the catalog has no matching direct children.
  Queries such as `@docs/res` use fuzzy search. Paths such as
  `@../workspace/docs/` and `@~/notes/` are supported. With a dynamic `Query`,
  the host receives the new path and supplies results in display order.
- **Shared mention icons**. Suggestions with no custom `Icon` and mention chips
  use the [File Tree icon standard](file-tree.md#file-type-icons).
  `icons.DrawFolder` handles folder or dir categories and labels or tokens
  ending in `/`. `icons.DrawFileType` uses the filename or path for other mentions.
- **Markdown-safe `#` parsing**: `# Heading`, `## Subheading`, and mid-word
  `url#anchor` never open the popup. Shorthand prefixes (`#m:`, `#s:`) and
  inline variant hints (`#general:high`) filter directly from the keyboard.
- **Active-row inline variant capsules**: Inactive model rows show only their
  resolved variant label; the highlighted row expands clickable variant
  capsules. `VariantCycleKey` defaults to `Tab` (leaving `←`/`→` free for native
  caret movement and `Shift+Tab` free for Plan mode). `Ctrl+Tab` and
  `Ctrl+Shift+Tab` move between category tabs. A custom variant shortcut on
  the highlighted row takes precedence when it can cycle a variant.
- **Compact inline short tags and structured reconciliation**: By default,
  path-like `@` file/folder mentions (including dragged FileTree references) and
  path-prefixed `$` skills insert their shortest unambiguous leaf name inline
  (such as `@searchresults_test.go` or `@searchresults/`), automatically adding
  the minimum distinguishing parent segments when distinct paths share a leaf
  name in the same draft and shrinking back when a colliding reference is
  removed. Set `CompletionOptions.DisableShortRefs = true` to display full
  paths inline; toggling the option rewrites tracked references in the active
  draft immediately. `Reference.FullToken` and `Reference.Meta` always preserve
  the full canonical target losslessly in `SubmitEvent.References` and
  `State.References()`. Every inline semantic span (`@`, `#`, `$`, leading `/`,
  and `[Image 1]` / `[Paste 1]` attachment anchors) renders as a rounded
  underlay pill behind native text, selection, and caret (tinted surface with a
  subtle border on Light/Dark and a black face with a semantic border on
  OLED), scaling smoothly with `Options.TagTint` (default `40%`).
  Hovering a shortened or metadata-rich inline tag shows its full path and
  metadata in a non-interactive tooltip without interrupting typing. Pressing
  `Backspace` at a token's end (or right after its single trailing space) or
  `Delete` at its start first highlights the full token (and matching dock chip
  when visible); a second press removes the whole token and adjacent space
  cleanly, while `Escape` cancels the selection. Moving the caret inside a token
  still allows direct editing and drops stale metadata automatically.
- **Bottom toolbar dock and inline collapse**: Configure `Options.Dock`
  (`DockOptions`) to control the compact bottom-toolbar dock. By default
  (`ShowReferences: nil` / `prop.False`), image, file, collapsed long-paste, and lightweight
  draft attachments remain in the dock while duplicated completion reference
  chips (`@`, `#`, `$`, `/`) are omitted so inline pills stay deduplicated; set
  `ShowReferences: prop.True` (or a reactive `prop.Bool` getter) to restore completion reference chips in the dock. When
  the dock holds visible items (unless `DisableCollapse: true`), a leading
  toggle button anchored beside the `+` menu folds the dock inline into a
  compact icon-and-count button (`State.DockCollapsed`) and expands it back in
  place without shifting focus or adding floating badges. Use
  `DockOptions.DefaultCollapsed` and `DockOptions.OnCollapsedChange` to connect
  host preferences, `State.EditorScroll()` to inspect the native editor's
  viewport offsets in DIPs, and `State.TextSelection()` to read canonical
  rune selection offsets into `State.Text`.

For on-demand file suggestions, set `CompletionOptions.OnMentionQuery`.
Typing `@` or opening the toolbar mention chooser starts a query even when
`Items` is empty and `Loading` is false. The callback receives `("", true)`
at the root. Draft queries omit `@` and recognized category prefixes.
The chooser passes its literal filter. Case, dots and trailing slashes are
preserved, so Tab into a folder can request its children.

The callback runs on the UI thread and may update signals backing `Items`
and `Loading`. Publishing results for the same query does not trigger it
again. While the query is loading with no matching rows, pressing Enter
keeps the draft intact. Once a row is available, Enter selects it.
Closing the query, unmounting or setting `DisableMentionQuery` to true
reports `("", false)` once. Cancel stale work or check a request generation
before publishing results on the UI thread. The switch leaves ordinary
`Items`, `Query` and `Loading` behavior intact.

For popup matches, `CompletionOptions.Query(kind, query)` replaces `Items`.
The query omits the trigger symbol, a recognized entity or mention category prefix,
and any entity variant suffix. The host supplies matching results in ranked order.
Composer skips fuzzy matching on these results but still applies trigger, category,
and variant rules. For directory queries the host supplies the children. An empty grouped view may regroup rows by category.

`CompletionItem.ArgHint` displays argument guidance. For static candidates with
equal match scores and pin priority, a higher `RecentRank` sorts earlier (zero is
unranked). A nonzero `ReplaceTrigger` inserts that trigger instead of a reference.
Selecting an instant non-folder item (`ExecuteOnSelect` with zero `ReplaceTrigger`)
calls `OnCommand` with trimmed trailing arguments, or empty arguments from the
explicit picker. Selection never calls `OnSubmit`, even when `OnCommand` is nil.
Ordinary command completions remain in the draft for normal submission.

## Attachments, drag-and-drop, and long-paste cards

| Draft content | Ownership and submission |
| --- | --- |
| Files and images | `AttachmentOptions.Files` is a caller-owned `*dropzone.State`. When nil, Composer owns the file state. `SubmitEvent.Attachments` contains file summaries. |
| Long-paste cards | Composer retains collapsed text in the active slot. `SubmitEvent.PastedSnippets` contains the cards and their text. |
| Lightweight cards | Use `AddDraftAttachment` and inspect `DraftAttachments()`. Both `IncludedDraftAttachments()` and `SubmitEvent.DraftAttachments` omit excluded cards. `ConsumeIncludedDraftAttachments()` removes the included cards, while `ClearDraftAttachments()` removes all of them. |

The host decides when to clear a submitted draft. `ClearDraft()` consumes included
lightweight cards and calls `ClearAttachments(nil)`, clearing internal files and
pasted snippets. Caller-owned files require explicit cleanup. `EnqueueSubmission(ev)`
clones the event's lightweight attachments into the queued submission. Call it inside
`OnSubmit` before clearing the draft so it can also read the original file data.

With `InlineAnchors` enabled, clipboard file/image pastes and collapsed long
pastes insert linked tokens at the caret. For host additions, use
`InsertAttachmentAnchor` with rune offsets or `QueueAttachmentAnchor` for
localized insertion on the next update. Use category `image`, `file` or `paste`.
Intact anchors appear in `SubmitEvent.References` as `TriggerAttachment`.
Removing a chip removes its token, and deleting a tracked anchor removes the
backing file or snippet.

Set `Options.Attachments.Enabled = prop.True` (or a reactive `prop.Bool` getter
on `AttachmentOptions`) to enable
whole-card file drag-and-drop and text-safe clipboard image/file paste. Files,
images, and auto-collapsed long pastes appear in the bottom toolbar. Callers may supply retained `*dropzone.State`
and `*imageviewer.State` instances for full upload/lifecycle control, or leave
both `nil` for local drafts. This example retains both. Call `m.Close()`
after the view unmounts when the host retires this model permanently.

```go
package composerattachmentsexample

import (
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Model struct {
	Composer composer.State
	Files    *dropzone.State
	Viewer   imageviewer.State
}

func (m *Model) View() {
	if m.Files == nil {
		m.Files = dropzone.NewState()
	}
	composer.Composer(&m.Composer, composer.Options{
		Attachments: composer.AttachmentOptions{
			Enabled:     prop.True,
			Files:       m.Files,
			ImageViewer: &m.Viewer,
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			for _, att := range ev.Attachments {
				_, _ = ev.AttachmentData(att.ID)
			}
			_ = ev.PastedSnippets
			m.Composer.ClearDraft()
			m.Composer.ClearAttachments(m.Files)
		},
	}).Key("attachments-composer")
}

func (m *Model) Close() {
	m.Composer.Close()
	m.Viewer.Dismiss()
	m.Files.Close()
}
```

- **Drag-and-drop from `ui/filetree`**: dragging one file, multiple selected
  files, or folders from a [`FileTree`](file-tree.md) onto the composer card
  inserts structured `@` mention tokens (`TriggerMention`) and, with
  `Dock.ShowReferences` enabled, matching dock chips. Enable
  `AllowExternalDrag` on the tree and keep it enabled through release.
  Drops preserve existing draft text and attachments. `Reference.Meta`
  records available source fields (`path`, `server`, `session`, `root`,
  `source`, `window`), the item ID (`item_id`) when present, and `directory`
  for folders. This keeps identically named files from different directories
  distinct in `SubmitEvent.References`.
- **Whole-card drag-and-drop without layout shift**: Dragging files over the
  composer renders an elevated inset veil directly over the card without
  changing editor height. Folder drops and `dropzone.Options` validation
  refusals surface in a quiet, dismissible inline notice. Submission is gated
  while dropped or pasted attachments are still preparing in the background.
- **Text-safe clipboard paste**: `Ctrl+V` / `Cmd+V` attaches clipboard file
  lists and pure image screenshots while deferring mixed image+text copies and
  ordinary plain-text copies to native editor paste. Raw in-memory attachment
  bytes are readable inside `OnSubmit` via `ev.AttachmentData(att.ID)` in both
  the default mode (`Files: nil`) and with caller-owned `dropzone.State`.
  Slot switches and queue checkouts stash file selections in the active
  dropzone, including caller-owned `Files`. Call `State.Close()` on permanent
  disposal to release those stashes and internal resources. The host still
  closes its own `Files`.
- **Image chips and `ImageViewer`**. A ready image preview appears as a
  16-DIP thumbnail. Clicking it opens `ui/imageviewer` with the decoded image
  at its source resolution. Images awaiting a preview, or without one, show
  an image icon. Removing, replacing, or disabling an image closes its viewer. Non-empty file
  attachments or collapsed pasted cards enable submission even when `State.Text`
  is empty. Chip remove/retry actions and notice dismissal are keyboard
  focusable via `Tab` and restore focus deterministically after removal.
- **Long-paste auto-collapse**: Pasting non-whitespace text whose length is at
  least `LongPasteThreshold` (default `600` runes, inclusive `>=`) or whose line
  count is at least `LongPasteLineThreshold` (default `10` lines, inclusive
  `>=`) collapses into a line-count chip that opens an anchored preview with
  **Restore to editor** and **Remove** actions. A `0` value uses the default;
  a negative value (`-1`) disables that limit. Setting `LongPasteThreshold: -1`
  with `LongPasteLineThreshold: 0` disables both limits, while setting only
  `LongPasteLineThreshold: -1` disables the line limit and still enforces the
  rune limit. Set both to `-1` or use `DisableLongPasteCollapse: prop.True`
  to disable auto-collapse.

## Bottom toolbar and session execution

The bottom toolbar's leading group holds the `+` menu, pinned actions,
`LeadingToolbar`, the active Plan pill, and the horizontally scrolling
draft chips. It lists images, other attachments, long pastes, then commands
and references. The `···` button controls which lightweight draft attachments
to include in the next submission. A lightweight image attachment can reuse a
ready dropzone preview with the same ID. Removing a lightweight reference
also removes its editor token when its ID and name match a single tracked
reference. The trailing group holds
`TrailingToolbar`, `ExecutionPicker`, context capacity, delivery mode, voice,
and Send. Configure optional controls through `Options.Toolbar`.
Pass live getters directly on `Toolbar.Execution` (`ModelID`, `Effort`,
`PermissionID`, etc.) so changing model, effort, speed, or permissions updates
reactively without remounting the editor. Built-in reasoning sliders remount
only on `ModelID` changes and preserve active drags across same-model effort,
speed, and fast updates.

```go
package composertoolbarexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type Model struct {
	Composer composer.State
	Context  meter.ContextCapacityState
	Perm     *ui.Signal[string]
	ModelID  *ui.Signal[string]
	Effort   *ui.Signal[string]
}

func NewModel() *Model {
	return &Model{
		ModelID: ui.NewSignal("general"),
		Effort:  ui.NewSignal("medium"),
		Perm:    ui.NewSignal("ask"),
	}
}

func (m *Model) View() {
	items := []composer.CompletionItem{
		{ID: "readme", Trigger: composer.TriggerMention, Category: "file", Label: "README.md", ShortToken: "README.md"},
		{ID: "docs", Trigger: composer.TriggerMention, Category: "folder", Label: "docs/", ShortToken: "docs/"},
	}
	actions := []composer.ToolbarAction{
		{ID: "folder", Label: "Reference a folder", Icon: icons.FolderPlus(), Completion: composer.TriggerMention, CompletionCategory: "folder"},
		{ID: "references", Label: "References", Shortcut: "@", Icon: icons.AtSign(), Completion: composer.TriggerMention},
		{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
	}
	models := []composer.ExecutionModel{
		{ID: "general", Label: "General", SupportedEfforts: []slider.ReasoningLevel{
			{ID: "medium", Label: "Medium"},
			{ID: "high", Label: "High"},
		}},
		{ID: "quick", Label: "Quick"},
	}
	perms := []composer.ExecutionPermission{
		{ID: "ask", Label: "Ask before edits"},
		{ID: "auto", Label: "Full access"},
	}
	composer.Composer(&m.Composer, composer.Options{
		Completion: composer.CompletionOptions{
			Items: func() []composer.CompletionItem { return items },
		},
		Toolbar: composer.ToolbarOptions{
			Actions: func() []composer.ToolbarAction { return actions },
			Execution: composer.ExecutionOptions{
				Models:             func() []composer.ExecutionModel { return models },
				ModelID:            m.ModelID.Get,
				OnModelChange:      m.ModelID.Set,
				Effort:             m.Effort.Get,
				OnEffortChange:     m.Effort.Set,
				Permissions:        func() []composer.ExecutionPermission { return perms },
				PermissionID:       m.Perm.Get,
				OnPermissionChange: m.Perm.Set,
			},
			Context: composer.ContextOptions{
				State: &m.Context,
			},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			m.Composer.ClearDraft()
		},
	}).Key("toolbar-composer")
}
```

- **Leading `+` menu and Pin-to-Toolbar**: `Toolbar.Actions` populates an
  upward `+` menu. A row with `Completion` opens the existing completion list
  for that trigger with an inline filter input, preserving the draft until
  selection. `CompletionCategory`
  can preselect the folder category. A reference is appended to the draft.
  Choosing a command preserves the existing arguments or body. Other rows
  invoke `OnAction(id)`. `IsPlanMode` also toggles `State.PlanMode`. Rows with
  `Pinnable: true` expose a right-aligned pin button that calls
  `State.TogglePinAction(id)` and notifies `OnPinnedChange` without closing the
  menu, surfacing the action directly beside `+` in the inner toolbar. When a
  Plan action is pinned, it replaces the standalone active Plan pill so Plan
  never appears twice.
- **Session execution controls**. Configure `Toolbar.Execution` to place a
  28-DIP pill just before the context ring. For standalone use, mount
  `composer.ExecutionPicker(state, options)` for the popover or
  `composer.ExecutionPanel(state, options, width)` for an inline panel.
  Both require a non-nil `*composer.ExecutionState` and panic on a nil
  owner. Call `state.Dismiss()` to close the picker and clear its search
  query and highlight while keeping the state reusable. A nonpositive panel width selects the desktop default
  of 564 DIP with providers or 520 DIP without them. The panel stacks its
  columns at narrow widths.

  1. **Provider rail**. The optional 44-DIP column starts with a Favorites
     shortcut. The scrollable provider buttons have tooltips and support
     two-character account badges such as `"EU"`. On narrow screens the
     column becomes a horizontally scrolling top bar.
  2. **Search and model list**. The header shows the provider scope and
     model count. Click the search icon, press `/` or start typing to
     search across all providers. Use the arrow keys to move the highlight,
     Enter to select and Escape to close search. The list scrolls to the
     highlighted row. Each row shows the model icon and capacity, with the
     provider name added to distinguish duplicate names. A gold dot marks
     favorites. Supply `OnToggleFavorite` to let users toggle the star on
     hover or with the keyboard.
  3. **Level, speed and permissions**. The level slot uses the first
     available renderer in this order — `ExecutionModel.RenderLevel`,
     `ExecutionOptions.RenderLevel`, then
     `slider.BasicReasoningSlider`. Set `RenderLevel` to
     `composer.ReasoningLevelRenderer()` for the capsule-style
     `slider.ReasoningSlider` with Ultra highlighting and Fast or Ultrafast
     particles. Both sliders use a 24-DIP track, 36-DIP hit box, 6-DIP gap
     and 18-DIP label row. The slot reserves 60 DIP under a 24-DIP header
     even for the automatic-reasoning card, keeping permissions in place
     across model changes.

     The 24-DIP Fast and Ultrafast header buttons are mutually exclusive.
     Ultrafast uses `composer.UltrafastIcon()`. An enabled Standard tier
     lets the user toggle off the active booster. Models with an empty tier
     list can offer a binary Fast switch through `SupportsFast`.
     On desktop, up to three permission modes use a single
     `segmented.Segmented` row. Four or more modes, or narrow layouts,
     use a two-column `ui.RadioGroup` grid.

The host owns `ModelID`, `Effort`, `Speed`, and `Fast`. `DefaultEffort` is an
optional hint for the host when initializing effort or adopting a different
model. A host can validate the hint against `SupportedEfforts` and choose its
own fallback if it is empty or unknown. The built-in sliders show a small dot
under the default label when both levels are valid and the selection differs
from the default. Changing the default leaves the selection intact.
Pass `ExecutionOptions.Effort`
(`prop.Text`: `prop.Str(...)` for a fixed value or a `func() string` getter for
a live selection). An empty or unknown effort leaves the slider unselected. An
empty effort catalog shows the automatic-reasoning card. For a persistent
custom control, `RenderLevel` (`ExecutionLevelRenderer`, i.e.,
`func(ui.Reader[*ExecutionLevelContext])`) receives a live reader over the
current `ExecutionLevelContext` and stays mounted across effort, speed, and
fast updates.

For a model with a non-empty `SupportedSpeeds` list, the picker and panel use
the first applicable choice in this order:

1. The enabled tier named by `ExecutionOptions.Speed`.
2. The first enabled Fast tier if `Fast` is true.
3. The enabled tier named by `ExecutionModel.DefaultSpeed`.
4. The first enabled tier in catalog order.

Empty, unknown, and disabled IDs cannot select a tier. If no tier is enabled,
the trigger has no speed icon or accessible speed suffix, and custom level
renderers receive Standard visuals, an empty `SpeedID`, and
`HasActiveSpeed == false`. Disabled booster pills remain unchecked and
unavailable. A resolved Standard tier also uses neutral visuals, with
`HasActiveSpeed == true` and its ID available to the level renderer. An empty
tier list uses the binary `SupportsFast` and `Fast` contract.

`DefaultSpeed` supplies a display fallback, and a host may also adopt a valid
default into its own state. Rendering and fallback selection leave host values
and callbacks untouched. A user action on a tier pill sends `OnSpeedChange`
with the requested tier ID and `OnFastChange` with its boosted state when
provided. The binary switch sends only `OnFastChange`. The host can adopt or
decline those requests.

For a standalone picker or panel, pass live getters directly on
`ExecutionOptions` (`Providers`, `Models`, `Permissions`, `ProviderID`,
`ModelID`, `Effort`, `Speed`, `Fast`, `PermissionID`). Wrap in `ui.DynamicOn`
to switch between non-nil `*ExecutionState` owners. Update exported
`ExecutionState` fields either by calling `SetOpen` / `SetQuery` directly, or
by mutating `Open`, `Query`, or `ActiveProvider` directly and calling
`Refresh()` (never assign a field first and then call its setter, which
early-returns on equality).

```go
package composerexecutionexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type Model struct {
	Exec       composer.ExecutionState
	ProviderID *ui.Signal[string]
	ModelID    *ui.Signal[string]
	Effort     *ui.Signal[string]
	Speed      *ui.Signal[string]
	PermID     *ui.Signal[string]
}

func NewModel() *Model {
	return &Model{
		ProviderID: ui.NewSignal("local"),
		ModelID:    ui.NewSignal("general"),
		Effort:     ui.NewSignal("medium"),
		Speed:      ui.NewSignal("standard"),
		PermID:     ui.NewSignal("ask"),
	}
}

func (m *Model) View() {
	providers := []composer.ExecutionProvider{
		{ID: "local", Label: "Local", Icon: icons.Laptop()},
		{ID: "remote", Label: "Remote", Icon: icons.Server()},
		{ID: "cloud", Label: "Cloud", Badge: "EU", Icon: icons.Cloud()},
	}
	models := []composer.ExecutionModel{
		{
			ID:          "general",
			Label:       "General",
			ProviderID:  "local",
			Provider:    "Local",
			Meta:        "1M ctx",
			Icon:        icons.Laptop(),
			Favorite:    true,
			RenderLevel: composer.ReasoningLevelRenderer(),
			SupportedSpeeds: []composer.ExecutionSpeedMode{
				{ID: "standard", Label: "Standard", Speed: slider.ReasoningSpeedStandard},
				{ID: "fast", Label: "Fast", Icon: icons.Zap(), Speed: slider.ReasoningSpeedFast},
				{ID: "ultrafast", Label: "Ultrafast", Icon: composer.UltrafastIcon(), Speed: slider.ReasoningSpeedUltrafast},
			},
			SupportedEfforts: []slider.ReasoningLevel{
				{ID: "low", Label: "low"},
				{ID: "medium", Label: "medium", ShortLabel: "med"},
				{ID: "high", Label: "high"},
				{ID: "xhigh", Label: "xhigh"},
				{ID: "max", Label: "max"},
				{ID: "ultra", Label: "ultra", Ultra: true},
			},
		},
	}
	perms := []composer.ExecutionPermission{
		{ID: "read-only", Label: "Read-only", Icon: icons.Eye(), Tone: composer.PermissionToneMuted},
		{ID: "ask", Label: "Ask before edits", ShortLabel: "Ask", Icon: icons.Shield()},
		{ID: "auto-review", Label: "Auto Review", Icon: icons.ShieldCheck()},
		{ID: "full-access", Label: "Full Access", ShortLabel: "Full", Icon: icons.ShieldAlert(), Tone: composer.PermissionToneWarning},
	}
	composer.ExecutionPicker(&m.Exec, composer.ExecutionOptions{
		Providers:          func() []composer.ExecutionProvider { return providers },
		ProviderID:         m.ProviderID.Get,
		OnProviderChange:   m.ProviderID.Set,
		Models:             func() []composer.ExecutionModel { return models },
		ModelID:            m.ModelID.Get,
		OnModelChange:      m.ModelID.Set,
		Effort:             m.Effort.Get,
		OnEffortChange:     m.Effort.Set,
		Speed:              m.Speed.Get,
		OnSpeedChange:      m.Speed.Set,
		Permissions:        func() []composer.ExecutionPermission { return perms },
		PermissionID:       m.PermID.Get,
		OnPermissionChange: m.PermID.Set,
	}).Key("session-execution")
}
```

- **Context capacity ring**. Pass `Toolbar.Context.State` to mount the
  28×28 `meter.ContextCapacity` control. Its detail popover wires `Read` and
  compaction callbacks through `meter.ContextCapacityOptions` (matching
  `ContextWindow`'s compaction contract). At 420 DIP or less, the toolbar
  uses a compact `ExecutionPicker` trigger to keep controls in view.

## Input orchestration, master pause toggle, and batch progress cards

The Steer action calls `SteerBlock` before `OnSteer(popped)`. Dispatch the supplied
block directly inside the callback. With orchestration enabled and no checkout
active, the opposite-mode shortcut submits once with Steer when Queue is
selected, or Queue when Steer or Interrupt is selected. Use Ctrl/Cmd+Enter
with `SubmitEnter` or Alt+Enter with `SubmitModEnter`.

Set `Options.Orchestration.Enabled = true` (`OrchestrationOptions`) to display
the horizontal single-row orchestration rail above `TopTray` (default) or
integrated flush inside the top edge of the card (`OrchestrationInsideCardTop`):

- **Master pause/resume toggle**: Supply `Orchestration.Paused` and
  `Orchestration.OnPausedChange` to show a leftmost pause/resume button on the
  rail. While paused, the rail highlights in warning styling, the button
  switches to an amber resume control, and `sendbutton.Button` stays unchanged.
  Pass the pause signal getter directly as `Orchestration.Paused` (`prop.Bool`)
  and update it in `OnPausedChange`.
  Hosts typically pause inside `OnStop` when turns remain queued and resume
  dispatch when `OnPausedChange(false)` fires. Pass
  `HasInFlightWork` (`prop.Bool`) returning true to keep the pause toggle reachable even before the
  first queued block arrives.
- **Work batch progress cards (`TurnBlockBatch`) and system callbacks (`TurnSourceAgentCallback`)**:
  Call `State.EnqueueBatch(label, BatchProgress{...})` and `State.UpdateBatch`
  to track parallel background batches inline alongside user turns, system
  callbacks, and `/compact` barriers. Silent batches (`BatchSilent`) render as
  calm neutral progress cards (for example `5/8`) and are skipped by
  `NextDispatchableBlock` / `PopNextBlock` until updated to `BatchReady` or
  `BatchAttention` so ready turns behind them are not blocked. Both system
  callbacks and work batch cards appear as read-only locked entries in the `···`
  overview popover, omit inline delete and checkout controls, cannot merge with
  user turns, and are preserved by `State.ClearUserOrchestration` (triggered by
  the popover's Clear action; call `State.ClearOrchestration` for a full host
  reset). Set `Orchestration.HideBatchCards = true` to hide batch cards without
  deleting them from `State`.
- **Queue policies**: `State.EnqueueBlockWithPolicy` inserts new turns using
  `QueuePriorityAgentFirst`, `QueuePriorityFIFO`, or `QueuePriorityUserFirst`.
  Under `QueuePriorityAgentFirst`, incoming `TurnSourceAgentCallback` turns
  jump directly to the front of the queue (ahead of pending user turns and
  queued barriers, stopping only after a checked-out head or earlier front
  callbacks) and optionally auto-merge adjacent callbacks while leaving user
  turns unmerged.
