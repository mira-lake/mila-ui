# AI Composer

Design spec: [AI Composer architecture & interaction design](../architecture/composer-design.md).

`ui/composer` is a composite input shell for AI conversations. `Composer-01`
(Composer Shell, `composer-shell`, page 743), `Composer-02` (Command Palette &
Completion, `composer-completion`, page 744), `Composer-03` (Attachments, Pasted
Cards & Inline Anchors, `composer-attachments`, page 745), `Composer-04`
(Toolbar & Model Selector, `composer-toolbar`, page 746), `Composer-05` (Top
Utility Rail & WorkingBar, `composer-utility-rail`, page 763), `Composer-06`
(Input Orchestration, `composer-orchestration`, page 764), `Composer-07`
(Complete Composer, `composer-conversation`, page 770), and `Composer-08` (AI
Composer Settings, `composer-settings`, page 749) live in **AI Conversation → AI
Composer**. Standalone
model selection and thinking-bar showcases `ModelSelector-01` (Session Model
Selector, `model-selector-session`, page 747), `ModelSelector-02` (Basic
Reasoning Bar, `model-selector-basic-reasoning`, page 783), and
`ModelSelector-03` (Codex Ultra Reasoning Bar, `model-selector-codex-ultra`,
page 748) live in **AI Conversation → Model Selector**.

The OLED appearance uses a black draft card and black attachment chips. A brighter neutral edge marks draft focus and follows the pointer or keyboard target in completion, action and execution lists. Attachment scope uses a check mark for inclusion. Send and recording controls retain their action styling.

## WorkingBar settings in Composer-05

Open **Top Utility Rail & WorkingBar** (Composer-05) for the WorkingBar
example and settings. The page shows the interactive example, state controls,
and **WorkingBar settings** before the usage code. The settings control
the activity mark, reduced motion, inline reading visibility and order, detail
group order and per-group readings, and the tools on the right. Drag a
32-DIP grip or use the arrow keys on it to set priority. The lists use the
[Compact Reorderable List](reorderable-list.md) pattern. Narrow bars give
up space in inline priority order, while **Details** follows its own display
settings. In **State controls**, change the execution state and Goal state
independently. Mount the reusable `composer.GoalPopover` with a retained `GoalState` for disclosure, and call `GoalState.Close()` when dismissing or retiring its owner. The host supplies goal status and handles pause, resume, cancel and clear through `GoalOptions` callbacks. Composer-06 uses this WorkingBar in the orchestration example,
with queue controls below the preview.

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
bytes, original paths for disk files, and collapsed text. Read native contents
through `QueuedAttachment.File` or `QueuedAttachment.PastedSnippet` after
dispatch. Keep disk paths accessible for the lifetime of the queue. A file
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

```go
package composerexample

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

type Model struct {
	Composer     composer.State
	Status       composer.Status
	VoicePhase   recorder.Phase
	VoiceElapsed time.Duration
}

func (m *Model) View(c *ui.Context) {
	c.Key("chat-composer")
	composer.Composer(c, &m.Composer, composer.Options{
		Status:         m.Status,
		SubmitShortcut: composer.SubmitModEnter,
		Voice: composer.VoiceOptions{
			Enabled:   true,
			Phase:     m.VoicePhase,
			Elapsed:   m.VoiceElapsed,
			OnStart:   func() { m.VoicePhase = recorder.Recording },
			OnConfirm: func() { m.VoicePhase = recorder.Processing },
			OnCancel:  func() { m.VoicePhase = recorder.Idle },
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			m.Composer.ClearDraft()
			m.Status = composer.StatusStreaming
		},
		OnStop: func() {
			m.Status = composer.StatusIdle
		},
	})
}
```

Retain one zero-ready [`State`](../../ui/composer/state.go) at a stable address
per conversation and window. The host owns session lifecycle (`Status`), draft
clearing, persistence, voice capture/transcription, and actual network or model
execution. `Composer` never clears `State.Text` implicitly on submit and never
starts background work or timers.

## Editing ergonomics and shortcuts

- **Default submit shortcut (`SubmitModEnter`)**: `Enter` inserts a newline;
  `Ctrl+Enter` or `Cmd+Enter` (`Super+Enter`) submits a non-empty draft.
- **Chat submit shortcut (`SubmitEnter`)**: plain `Enter` submits; `Shift+Enter`
  inserts a newline.
- **IME composition guard**: while native input-method preedit is active,
  submission shortcuts, `Shift+Tab`, draft-slot shortcuts, and `Escape` voice
  cancellation defer to the input method.
- **Plan mode (`Shift+Tab`)**: toggles `State.PlanMode` and notifies
  `OnPlanModeChange`. By default the card uses the theme's Plan wash on the
  conversation canvas with a constant 1-DIP border and a clickable Plan pill in
  the inner bottom toolbar. Set `Options.PlanTint` to `theme.TintPercent(0)` to
  suppress the card surface wash and border tint while keeping the toolbar Plan
  pill active, or supply an intermediate percentage to scale the tint.
- **Perimeter usage border (`UsageBorderOptions`)**: set `UsageBorder.Enabled: true`
  with `Remaining` (`0..100`) to turn the composer card's outer perimeter into
  an ambient, non-interactive remaining-usage progress ring (e.g. bound to the
  active model's shortest usable quota window). `100` closes the full perimeter
  and depletes clockwise from the top-left corner while keeping a quiet base
  track underneath; `Unknown: true` (or a non-finite `Remaining`) falls back to
  a full neutral border. `UsageBorderMonochrome` (default) uses quiet neutral
  strokes and omits OLED corner brackets, elevating luminance and focus stroke
  width on hover/focus without filling the depleted gap. `UsageBorderSemantic`
  colors the arc green above `WarnAt` (default `DefaultUsageWarnAt`, 25), amber
  at or below `WarnAt`, and red at or below `DangerAt` (default
  `DefaultUsageDangerAt`, 10).
- **Multi-slot draft box (`DraftBoxOptions`)**: enabled by default with 2 cyclic
  slots (up to 32). Switching is blocked during active checkout. Slots are switched via `Alt+Up` / `Alt+Down` (customizable through `PrevShortcut`
  and `NextShortcut`, or disabled via `Disabled: true`). Each slot isolates its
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
  (`ExpandedHeight`, default 280 DIP) while keeping the editor's text, focus,
  selection, undo history and attachments. The height transition takes
  120 ms and follows the system's reduce-motion preference. In a bounded host,
  set `MaxHeight` to the space available to the whole Composer. The editor
  yields height to the surrounding controls and scrolls internally. Leave
  room for the slots you supply and at least one line of editing.

## Send, stop, and delivery mode

`Composer` embeds `button.SendButton` and enforces an explicit send/stop split:

- **`StatusIdle`**: empty draft disables sending; non-empty draft (or
  `HasAttachments: true`) submits via `OnSubmit`.
- **`StatusStreaming`**: an empty draft turns the primary button into Stop and
  routes clicks to `OnStop`. Typing any non-empty draft immediately switches the
  primary button back to Send, submitting with `State.SendMode` (`SendModeQueue`,
  `SendModeSteer`, or `SendModeInterrupt`). Empty submit shortcuts never call `OnStop`. With an empty streaming editor, `EscapeStopSingle` stops on Escape and `EscapeStopDouble` requires two presses within 700 ms. The default is off.
- **`StatusSubmitting`**: locks the primary button in submitting state and
  ignores duplicate submit shortcuts until the host transitions to another
  status.

Switching `State.SendMode` from the upward-opening delivery menu updates the
selected mode and calls `OnSendModeChange` without submitting the draft. By
default (`SendModeWhenStreaming`), the selector appears only while
`StatusStreaming` is active; callers can opt into `SendModeAlways` or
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

Below `420` DIP container width, the delivery-mode trigger collapses to an
icon-only trigger with a tooltip so toolbar controls remain single-row without
clipping or overlap.

## Extension slots

Synchronous slot callbacks (`TopTray`, `Header`, `LeadingToolbar`,
`TrailingToolbar`, `Footer`) run during construction and let the host mount
application controls. `Footer` is a custom slot below the card. Keep
build-scoped `ui.Element` values inside the current build.

## Four-symbol triggers and structured references

Pass `Options.Completion` (`CompletionOptions`) to enable anchored completion
popups (opening upward by default, flipping automatically below to
`surface.PopoverBelowStart` when space above is constrained and room below is
larger, and clamping safely to zero height when no space remains) for workspace
files (`@`), live entities such as model/channel profiles
and sessions (`#`), skills (`$`), and leading slash commands (`/`):

```go
package composercompletionexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

type Model struct {
	Composer   composer.State
	Candidates []composer.CompletionItem
	LastRefs   []composer.Reference
}

func (m *Model) View(c *ui.Context) {
	c.Key("completion-composer")
	composer.Composer(c, &m.Composer, composer.Options{
		Completion: composer.CompletionOptions{
			Items: m.Candidates,
			Categories: []composer.CompletionCategory{
				{ID: "model", Label: "Models"},
				{ID: "session", Label: "Sessions"},
			},
			OnCommand: func(item composer.CompletionItem, args string) {
				if item.ID == "clear" {
					m.Composer.ClearDraft()
				}
				_ = args
			},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			m.LastRefs = ev.References
			m.Composer.ClearDraft()
		},
	})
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
  inline variant hints (`#codex:xhigh`) filter directly from the keyboard.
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
  (`ShowReferences: false`), image, file, collapsed long-paste, and lightweight
  draft attachments remain in the dock while duplicated completion reference
  chips (`@`, `#`, `$`, `/`) are omitted so inline pills stay deduplicated; set
  `ShowReferences: true` to restore completion reference chips in the dock. When
  the dock holds visible items (unless `DisableCollapse: true`), a leading
  toggle button anchored beside the `+` menu folds the dock inline into a
  compact icon-and-count button (`State.DockCollapsed`) and expands it back in
  place without shifting focus or adding floating badges. Use
  `DockOptions.DefaultCollapsed` and `DockOptions.OnCollapsedChange` to connect
  host preferences, `State.EditorScroll()` to inspect the native editor's
  vertical scroll state without replacing its `TrackScroll` binding, and
  `State.TextSelection()` to read canonical rune selection offsets into
  `State.Text`.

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
localized insertion on the next build. Use category `image`, `file` or `paste`.
Intact anchors appear in `SubmitEvent.References` as `TriggerAttachment`.
Removing a chip removes its token, and deleting a tracked anchor removes the
backing file or snippet.

Set `Options.Attachments.Enabled = true` (`AttachmentOptions`) to enable
whole-card file drag-and-drop and text-safe clipboard image/file paste. Files,
images, and auto-collapsed long pastes appear in the bottom toolbar. Callers may supply retained `*dropzone.State`
and `*imageviewer.State` instances for full upload/lifecycle control, or leave
both `nil` for zero-boilerplate local drafts:

```go
package composerattachmentsexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

type Model struct {
	Composer composer.State
	Files    *dropzone.State
	Viewer   imageviewer.State
}

func (m *Model) View(c *ui.Context) {
	if m.Files == nil {
		m.Files = dropzone.NewState()
	}
	c.Key("attachments-composer")
	composer.Composer(c, &m.Composer, composer.Options{
		Attachments: composer.AttachmentOptions{
			Enabled:     true,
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
	})
}
```

- **Drag-and-drop from `ui/filetree`**: dragging one file, multiple selected
  files, or folders from a [`FileTree`](file-tree.md) (with `AllowExternalDrag`
  or `Action` enabled) onto the composer card inserts structured `@` mention
  tokens (`TriggerMention`) and matching dock reference chips while preserving
  existing draft text and attachments. Each inserted `Reference.Meta` retains
  the source `FileRef` fields (`path`, `server`, `session`, `root`, `source`,
  `window`, `item_id`, and `directory`) so identically named files from
  different directories remain distinct in `SubmitEvent.References`.
- **Whole-card drag-and-drop without layout shift**: Dragging files over the
  composer renders an elevated inset veil directly over the card without
  changing editor height. Folder drops and `dropzone.Options` validation
  refusals surface in a quiet, dismissible inline notice. Submission is gated
  while dropped or pasted attachments are still preparing in the background.
- **Text-safe clipboard paste**: `Ctrl+V` / `Cmd+V` attaches clipboard file
  lists and pure image screenshots while deferring mixed image+text copies and
  ordinary plain-text copies to native editor paste. Raw in-memory attachment
  bytes are readable inside `OnSubmit` via `ev.AttachmentData(att.ID)` in both
  default zero-boilerplate mode (`Files: nil`) and caller-owned `dropzone.State`
  mode. Slot switches and queue checkouts stash file selections in the active dropzone, including caller-owned `Files`. Call `State.Close()` on permanent disposal to release those stashes and internal resources. The host still closes its own `Files`.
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
  rune limit—set both to `-1` to disable auto-collapse explicitly.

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

```go
package composertoolbarexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type Model struct {
	Composer composer.State
	Context  meter.ContextCapacityState
	Perm     string
	ModelID  string
	Effort   string
}

func (m *Model) View(c *ui.Context) {
	c.Key("toolbar-composer")
	composer.Composer(c, &m.Composer, composer.Options{
		Completion: composer.CompletionOptions{
			Items: []composer.CompletionItem{
				{ID: "readme", Trigger: composer.TriggerMention, Category: "file", Label: "README.md", ShortToken: "README.md"},
				{ID: "docs", Trigger: composer.TriggerMention, Category: "folder", Label: "docs/", ShortToken: "docs/"},
			},
		},
		Toolbar: composer.ToolbarOptions{
			Actions: []composer.ToolbarAction{
				{ID: "folder", Label: "Reference a folder", Icon: icons.FolderPlus(), Completion: composer.TriggerMention, CompletionCategory: "folder"},
				{ID: "references", Label: "References", Shortcut: "@", Icon: icons.AtSign(), Completion: composer.TriggerMention},
				{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Shortcut: "Shift+Tab", Icon: icons.Compass(), Toggle: true, Pinnable: true, IsPlanMode: true},
			},
			Execution: composer.ExecutionOptions{
				ModelID: m.ModelID,
				Models: []composer.ExecutionModel{
					{ID: "gpt-5.4", Label: "GPT-5.4", SupportedEfforts: []slider.ReasoningLevel{
						{ID: "medium", Label: "Medium"},
						{ID: "high", Label: "High"},
					}},
					{ID: "claude-opus", Label: "Claude Opus"},
				},
				OnModelChange:  func(id string) { m.ModelID = id },
				Effort:         m.Effort,
				OnEffortChange: func(id string) { m.Effort = id },
				PermissionID:   m.Perm,
				Permissions: []composer.ExecutionPermission{
					{ID: "ask", Label: "Ask before edits"},
					{ID: "auto", Label: "Full access"},
				},
				OnPermissionChange: func(id string) { m.Perm = id },
			},
			Context: composer.ContextOptions{
				State: &m.Context,
			},
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			m.Composer.ClearDraft()
		},
	})
}
```

- **Leading `+` menu and Pin-to-Toolbar**: `Toolbar.Actions` populates an
  upward `+` menu. A row with `Completion` opens the existing completion list
  for that trigger with an inline filter input, preserving the draft until
  selection. `CompletionCategory`
  can preselect the folder category. A reference is appended to the draft.
  Choosing a command preserves the existing arguments or body. Other rows
  invoke `OnAction(id)`; `IsPlanMode` also toggles `State.PlanMode`. Rows with
  `Pinnable: true` expose a right-aligned pin button that calls
  `State.TogglePinAction(id)` and notifies `OnPinnedChange` without closing the
  menu, surfacing the action directly beside `+` in the inner toolbar. When a
  Plan action is pinned, it replaces the standalone active Plan pill so Plan
  never appears twice.
- **Unified Session Execution Box (`ExecutionPicker` / `ExecutionPanel` / `Toolbar.Execution`)**:
  Configure `Toolbar.Execution` (`ExecutionOptions`) to place a single calm
  28-DIP pill capsule on the right side of the inner toolbar directly after
  the compact context ring (and optionally render the same panel standalone via
  `ExecutionPanel` or `ExecutionPicker`, both of which require a non-nil
  `*ExecutionState` and panic if `state == nil`; call `ExecutionState.Close()`
  to dismiss the popover and reset transient search query and highlight state).
  Opening the capsule reveals a unified
  control panel (`564` DIP 3-column desktop layout when `Providers` is supplied,
  `520` DIP 2-pane without providers, automatically stacking on narrow widths):
  1. **Vertical Provider Icon Rail (`44` DIP, optional)**: Pinned `★` Favorites
     shortcut at the top followed by a full-height scrollable provider column
     with right-anchored floating tooltips (supporting optional 2-character
     account badges such as `"GP"` / `"GU"`), converting to a horizontally
     scrollable top bar in narrow mode.
  2. **Unified Search & Single-Line Model List**: Compact header showing the
     active provider scope and model count with a right-aligned search icon
     (expands in-place on click, `/`, or direct type-to-search, searching
     **globally across all providers** with `ArrowUp`/`ArrowDown`/`Enter`/`Esc`,
     auto-scrolling the highlighted row into view), plus a scoped scrollable
     list with brand icons, right-aligned compact capacity specs (automatically
     adding the provider name on cross-provider duplicate model names), warm-gold
     favorite indicator dots at rest, and hover/keyboard-accessible favorite star
     toggles (`OnToggleFavorite`).
  3. **Pluggable Level Slot, Lightweight Speed Toggles & Adaptive Permissions**:
     Active model header paired with a replaceable Level slot
     (`ExecutionModel.RenderLevel` → `ExecutionOptions.RenderLevel` → default
     neutral `slider.BasicReasoningSlider` built from the model's supplied
     stops; attach `composer.CodexLevelRenderer` on Codex models for the
     24-DIP blue/Ultra capsule `slider.ReasoningSlider` with Fast/Ultrafast
     particles; all reasoning bars and the automatic-reasoning fallback card
     follow the unified `ui/slider` height contract — 24 DIP visual track,
     36 DIP hit box, 6 DIP gap, 18 DIP label row, 60 DIP total — under a
     fixed 24 DIP header row so switching models never shifts panel height;
     and lightweight
     mutually-exclusive 24-DIP header toggle pills `⚡ Fast` / `⚡⚡ Ultrafast`
     using `composer.UltrafastIcon()` for Ultrafast. The active booster can
     toggle off when an enabled Standard tier is available. Models with an
     empty tier list can expose the legacy `⚡ Fast` switch via
     `SupportsFast`), above an adaptive permission selector (`segmented.Segmented`
     single row for `<= 3` modes on desktop; crisp 2-column `ui.RadioGroup` tile
     grid for `4+` modes such as Read-only / Ask / Auto Review / Full Access or
     narrow viewports).

The host owns `ModelID`, `Effort`, `Speed`, and `Fast`. `DefaultEffort` is an
optional hint for the host when initializing effort or adopting a different
model. A host can validate the hint against `SupportedEfforts` and choose its
own fallback if it is empty or unknown. The picker and panel read
`ExecutionOptions.Effort` directly. An empty or unknown effort leaves the
slider unselected. An empty effort catalog shows the automatic-reasoning card.

For a model with a non-empty `SupportedSpeeds` list, the picker and panel use
the first applicable choice in this order:

1. The enabled tier named by `ExecutionOptions.Speed`.
2. The first enabled Fast tier if the compatibility flag `Fast` is true.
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

```go
package composerexecutionexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type Model struct {
	Exec       composer.ExecutionState
	ProviderID string
	ModelID    string
	Effort     string
	Speed      string
	PermID     string
}

func (m *Model) View(c *ui.Context) {
	c.Key("session-execution")
	composer.ExecutionPicker(c, &m.Exec, composer.ExecutionOptions{
		Providers: []composer.ExecutionProvider{
			{ID: "codex", Label: "Codex", Icon: brands.OpenAI()},
			{ID: "opencode", Label: "OpenCode", Icon: brands.OpenCode()},
			{ID: "gemini-ultra", Label: "Gemini Ultra", Badge: "GU", Icon: brands.Gemini()},
		},
		ProviderID:       m.ProviderID,
		OnProviderChange: func(id string) { m.ProviderID = id },
		Models: []composer.ExecutionModel{
			{
				ID:         "gpt-6.2-sol",
				Label:      "GPT-6.2 Sol",
				ProviderID: "codex",
				Provider:   "Codex",
				Meta:       "1M ctx",
				Icon:       brands.OpenAI(),
				Favorite:   true,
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
		},
		ModelID:        m.ModelID,
		OnModelChange:  func(id string) { m.ModelID = id },
		Effort:         m.Effort,
		OnEffortChange: func(id string) { m.Effort = id },
		Speed:          m.Speed,
		OnSpeedChange:  func(id string) { m.Speed = id },
		Permissions: []composer.ExecutionPermission{
			{ID: "read-only", Label: "Read-only", Icon: icons.Eye(), Tone: composer.PermissionToneMuted},
			{ID: "ask", Label: "Ask before edits", ShortLabel: "Ask", Icon: icons.Shield()},
			{ID: "auto-review", Label: "Auto Review", Icon: icons.ShieldCheck()},
			{ID: "full-access", Label: "Full Access", ShortLabel: "Full", Icon: icons.ShieldAlert(), Tone: composer.PermissionToneWarning},
		},
		PermissionID:       m.PermID,
		OnPermissionChange: func(id string) { m.PermID = id },
	})
}
```

- **Context capacity ring**. Pass `Toolbar.Context.State` to mount the
  28×28 `meter.ContextCapacityWith` control. Its detail popover uses the
  `ContextWindow` read and compaction callbacks. Below 420 DIP,
  `ExecutionPicker` uses a compact trigger to keep trailing controls in view.

## Input orchestration, master pause toggle, and batch progress cards

The Steer action calls `SteerBlock` before `OnSteer(popped)`. Dispatch the supplied
block directly inside the callback. Outside checkout, the opposite-mode shortcut
submits once with Steer when Queue is selected, or Queue when Steer or Interrupt
is selected. Use Ctrl/Cmd+Enter with `SubmitEnter` or Alt+Enter with `SubmitModEnter`.

Set `Options.Orchestration.Enabled = true` (`OrchestrationOptions`) to display
the horizontal single-row orchestration rail above `TopTray` (default) or
integrated flush inside the top edge of the card (`OrchestrationInsideCardTop`):

- **Master pause/resume toggle**: Supply `Orchestration.Paused` and
  `Orchestration.OnPausedChange` to show a leftmost pause/resume button on the
  rail. While paused, the rail highlights in warning styling, the button
  switches to an amber resume control, and `button.SendButton` stays unchanged.
  Hosts typically set `Paused = true` inside `OnStop` when turns remain queued
  and resume dispatch when `OnPausedChange(false)` fires. Set
  `HasInFlightWork: true` to keep the pause toggle reachable even before the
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
