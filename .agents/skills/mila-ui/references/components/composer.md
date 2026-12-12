---
packages: ["ui/composer"]
extended: true
---

# Composer (`ui/composer`)

Native AI message composer shell with multiline editing, four-symbol trigger completion (`@`, `#`, `$`, `/`), inline variant cycling, attachments and pasted snippet cards, execution/model toolbar, docked top utility rail, and input orchestration queue.

## Use / Do Not Use

- Use `composer.Composer` for interactive AI conversation input needing structured references, attachments, slash commands, model/execution controls, or queued turn orchestration.
- Use `composer.ExecutionPicker`, `composer.ExecutionPanel`, and `composer.GoalPopover` when mounting the session execution selector or `/goal` status popover in host toolbars or top trays.
- Do not use `composer.Composer` for plain single-line or multiline form fields; use `ui/input` or `ui/textarea`.
- Do not expect `ui/composer` to run LLM requests, upload files, persist history, or record audio; those belong to the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/composer`.
- Primary calls: `composer.Composer(state, o)`, `composer.ExecutionPicker(state, o)`, `composer.ExecutionPanel(state, o, width)`, `composer.GoalPopover(state, o)`.
- Helpers: `composer.NewState`, `composer.ShortcutGuide`, `composer.DraftBoxShortcutRows`, `composer.DefaultDraftPrevShortcut`, `composer.DefaultDraftNextShortcut`, `composer.ReasoningLevelRenderer`, `composer.UltrafastIcon`.
- Key option structs: `composer.Options`, `composer.CompletionOptions`, `composer.AttachmentOptions`, `composer.ToolbarOptions`, `composer.ExecutionOptions`, `composer.ContextOptions`, `composer.UsageBorderOptions`, `composer.OrchestrationOptions`, `composer.DraftBoxOptions`, `composer.DockOptions`, `composer.VoiceOptions`, `composer.GoalOptions`.
- Border & tint options: `composer.UsageBorderStyle` (`composer.UsageBorderMonochrome`, `composer.UsageBorderSemantic`), `composer.DefaultUsageWarnAt`, `composer.DefaultUsageDangerAt`, `Options.PlanTint`.
- Forms: `Composer-01..08` (composer shell, completion, attachments/anchors, toolbar/model selector, top utility rail, input orchestration, complete conversation composer, composer settings).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `composer.Composer(state, o)`, `composer.ExecutionPicker(state, o)`, `composer.ExecutionPanel(state, o, width)`, and `composer.GoalPopover(state, o)` when needed among siblings or for automation.
- Retain one `*composer.State` (`composer.NewState()` or zero-value `&composer.State{}`) per composer instance and window; never share a state across views or allocate it inside a render closure. A `nil` state gives that mount its own draft.
- Use outer `Options.StateFunc` to switch active `*composer.State` owners between conversations, and `Options.OptionsFunc` (reading host signals) to publish live configuration (`Status`, `Voice`, `Orchestration`, `UsageBorder`, etc.) without remounting the editor. Draft/queue methods publish their own updates; call `State.Refresh()` on the UI thread after writing exported fields such as `State.PlanMode` directly.
- Call `State.Close()` when retiring a composer instance to cancel background attachment preparation, release internal thumbnails/viewer resources, and clear draft/checkout stashes. Caller-owned external `dropzone.State` / `imageviewer.State` must still be closed by the caller.
- `composer.ExecutionPicker` and `composer.ExecutionPanel` panic with a nil `*composer.ExecutionState`. Call `ExecutionState.Close()` when retiring an `ExecutionPicker` or `ExecutionPanel` to reset popover open state, search query, and highlights (use `ExecutionOptions.OptionsFunc`, `StateFunc`, `EffortFunc`, and `ExecutionState.Refresh()` for live updates).
- `composer.GoalPopover` hides its trigger when `state` is `nil` or `Status == composer.GoalInactive` (with `ShowWhenInactive: false`); use `GoalOptions.OptionsFunc` / `StateFunc` for live updates and call `GoalState.Close()` when retiring a `GoalPopover` to dismiss its control popover.
- The host owns completion candidate loading, message delivery (`OnSubmit`), streaming cancellation (`OnStop`), upload networking, draft persistence, voice capture, and external context snapshots. For background work, capture `c := ui.Current()` on the UI thread and apply updates via `c.Post`.

## Key Contracts & Pitfalls

- `SubmitShortcut` defaults to `composer.SubmitModEnter`; choose `composer.SubmitEnter` for chat-style Enter-to-send while keeping IME composition safe. Set `Options.AllowEmptySubmit` to let the submit shortcut and send button invoke `OnSubmit` on an empty draft outside `composer.StatusStreaming` (while streaming, empty drafts still expose Stop).
- `CompletionOptions.Items` supports four trigger kinds: `composer.TriggerMention` (`@`), `composer.TriggerEntity` (`#`), `composer.TriggerSkill` (`$`), and `composer.TriggerCommand` (`/`). Commands with `ExecuteOnSelect: true` fire `OnCommand` immediately.
- When `OrchestrationOptions.Enabled` is true, handle `ev.Mode == composer.SendModeSteer` in `OnSubmit` for immediate steering and enqueue normal turns via `State.EnqueueSubmissionWithPolicy`, `State.EnqueueBlock`, or `State.EnqueueBlockWithPolicy`.
- `TopTray` renders synchronously above the card (e.g. a docked `working.WorkingBar` with trailing `GoalPopover`, todo, and task monitor popovers); keep tray closures lightweight.
- `Options.PlanTint` defaults to OFF (unset `theme.Tint{}` keeps Plan mode card surface and border neutral while retaining the toolbar Plan pill); pass an explicit `theme.TintPercent(...)` to opt into a Plan mode tint wash and border. `UsageBorder` turns the card outer perimeter into an ambient, non-interactive remaining-usage ring (default `UsageBorderMonochrome` tracks hover/focus via subtle neutral luminance, while an explicit `PlanTint` overrides the ring color in Plan mode; `UsageBorderSemantic` colors green/amber/red by threshold).
- Call `State.ClearDraft()` inside `OnSubmit` only after accepting the submission so rejected inputs stay editable.

## Layout & Sizing

- Bound the composer inside a centered conversation column (e.g. `MaxWidth(720)`) with `MinLines` and `MaxLines` controlling editor growth; set `DisableExpand: true` in compact previews.

## Related & Next Hop

- AI composer, streaming, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Semantic tokens and OLED surface behavior: [theme-and-tokens.md](../theme-and-tokens.md)
