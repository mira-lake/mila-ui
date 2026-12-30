---
packages: ["x/composer"]
extended: true
---

# Composer (`x/composer`)

Experimental native AI message composer shell with multiline editing, four-symbol trigger completion (`@`, `#`, `$`, `/`), inline variant cycling, attachments and pasted snippet cards, execution/model toolbar, docked top utility rail, and input orchestration queue.

## Use / Do Not Use

- Use `composer.Composer` for interactive AI conversation input needing structured references, attachments, slash commands, model/execution controls, or queued turn orchestration.
- Do not use `composer.Composer` for plain single-line or multiline form fields; use `ui/input` or `ui/textarea`.
- Do not expect `x/composer` to run LLM requests, upload files, persist history, or record audio; those belong to the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/composer` (experimental `x/*` package).
- Primary calls: `composer.Composer(state, o)`.
- Helpers: `composer.NewState`, `composer.ShortcutGuide`, `composer.DraftBoxShortcutRows`, `composer.DefaultDraftPrevShortcut`, `composer.DefaultDraftNextShortcut`, `composer.ExtractVerbatimSpans`, `composer.KeepVerbatimAction`, `composer.VerbatimSpan`, `composer.TriggerVerbatim`, and `State.WrapSelectionVerbatim()`.
- Key option structs: `composer.Options` (`Label`/`Placeholder` as `prop.Text`, `Status` as `func() Status`, `HasAttachments`/`AllowEmptySubmit`/`SubmitDisabled`/`StopDisabled`/`ReadOnly`/`VerbatimWrap` as `prop.Bool`, `CollapseOnSubmit`, `DisablePlanMode`, `PlanTint` as `func() theme.Tint`, `MaxHeight`/`ExpandedHeight` as `func() float32`, `DraftBox` `DraftBoxOptions`, `OnTextChange` as `func(string)`), `composer.CompletionOptions` (`Items`/`Categories` getters, `CategoryPrefixes` for `#` overrides, `MaxVisible` row cap defaulting to 7 when `<= 0`, `Loading`/`DisableShortRefs` as `prop.Bool`, `EmptyText` as `prop.Text`), `composer.AttachmentOptions` (`Enabled`/`DisableLongPasteCollapse`/`InlineAnchors` as `prop.Bool`, `DropLabel` as `prop.Text`, `OnAttachmentsChange` firing on UI/editor changes—direct `State.AddPastedSnippet`/`RemovePastedSnippet` calls only `Refresh()`), `composer.ToolbarOptions` (`Actions` getter; `ToolbarAction.WrapVerbatim` triggers `WrapSelectionVerbatim`), `composer.ContextOptions` (`State` `*contextmeter.ContextCapacityState` carrying `Buffer` and `Compaction` on `contextmeter.ContextSnapshot`, `CompactDisabled` as `prop.Bool`, `ReserveLabel` as `prop.Text`), `composer.UsageBorderOptions` (`Remaining` as `func() float64`, `Unknown` as `prop.Bool`), `composer.OrchestrationOptions` (`Paused`/`HasInFlightWork` as `prop.Bool`, `OnReject` for disallowed drop merges), `composer.DraftBoxOptions` (`Slots: 1` disables multi-slot cycling; `OnSlotChange` fires on keyboard slot switches), `composer.DockOptions` (`ShowReferences` as `prop.Bool`, `DefaultCollapsed` mount default), `composer.VoiceOptions` (`Phase`/`Elapsed`/`Samples` getters).
- Border & tint options: `composer.UsageBorderStyle` (`composer.UsageBorderMonochrome`, `composer.UsageBorderSemantic`), `composer.DefaultUsageWarnAt`, `composer.DefaultUsageDangerAt`, `Options.PlanTint`. Disable via native `Element.Disabled` on returned elements or ancestors, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Composer-01..09` (composer shell, completion, attachments/anchors, toolbar/model selector, top utility rail, input orchestration, complete conversation composer, composer settings, auto-paired `[[...]]` verbatim protection wrapper).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `composer.Composer(state, o)` when needed among siblings or for automation.
- Retain one `*composer.State` (`composer.NewState()` or zero-value `&composer.State{}`) per composer instance and window; never share a state across views or allocate it inside a render closure. A `nil` state gives that mount its own draft. A draft retains its selection across remounts and restores it before `Options.OnEditor`. While files are being prepared for that draft, `State.SelectDraftSlot` and `State.CheckoutBlock` can return false. If the draft unmounts, pending files wait for its return. Clearing or replacing the draft discards them.
- Use `SubmitDisabled` to block submission while preserving editing and Stop, and `StopDisabled` to block Stop and `EscapeStop` while keeping editing and follow-up submits available. `CaptureTarget` can bind a press to its original destination and veto release after a change.
- Pass live signal getters directly on the single-channel option fields (`Status`, `AllowEmptySubmit`, `PlanTint`, `MaxHeight`, `ExpandedHeight`, `Voice`, `Completion`, `Attachments`, `DockOptions.ShowReferences`, `Toolbar`, `UsageBorder`, `Orchestration`) to update without remounting the editor. Wrap in `ui.DynamicOn` to switch `*composer.State` owners between conversations or reconfigure mount-time structural options (`SendModeVisibility`, `DraftBoxOptions.Slots`, `OrchestrationOptions.Enabled`); chain native `.Style(style.MaxWidth(...))` for dynamic width and call `State.SetLineBounds` for dynamic line bounds. Either call `State.SetDockCollapsed` / `State.SetExpanded` / `State.SetPlanMode` / `State.SetSendMode` directly, or write exported fields directly and call `State.Refresh()` on the UI thread (never assign the field first and then call the setter, which early-returns on equality).
- Call `State.Close()` when permanently retiring a composer instance to cancel background attachment preparation, release internal thumbnails/viewer resources, and clear draft/checkout stashes; a closed `State` cannot be reused. Caller-owned external `dropzone.State` must still be closed with `Close()`, and external `imageviewer.State` dismissed with `Dismiss()`.
- The host owns completion candidate loading, message delivery (`OnSubmit`), streaming cancellation (`OnStop`), upload networking, draft persistence, voice capture, and external context snapshots. For background work, capture `c := ui.Current()` on the UI thread and apply updates via `c.Post`.

## Key Contracts & Pitfalls

- `SubmitShortcut` defaults to `composer.SubmitModEnter`. Use `composer.SubmitEnter` for chat-style Enter-to-send with IME handling. Set `Options.SubmitShortcut` and `Options.UsageBorder.Enabled` on each mount. On the window thread, `State.SetSubmitShortcut` and `State.SetUsageBorderEnabled` preserve selection and undo history. `Options.AllowEmptySubmit` (`prop.Bool`) enables empty submissions outside `composer.StatusStreaming`, where an empty draft still exposes Stop.
- `CompletionOptions.Items` (`func() []CompletionItem`) supports four trigger kinds: `composer.TriggerMention` (`@`), `composer.TriggerEntity` (`#`), `composer.TriggerSkill` (`$`), and `composer.TriggerCommand` (`/`). Commands with `ExecuteOnSelect: true` fire `OnCommand` immediately. `CompletionOptions.OnMentionQuery(query, active)` enables on-demand `@` suggestions. Update `Items` and `Loading` signals on the UI thread. The root sends `("", true)`, closing sends `("", false)`. Reject stale results. `DisableMentionQuery` (`prop.Bool`) disables this entry point while preserving static items and `Query`.
- With `OrchestrationOptions.Enabled`, handle `ev.Mode == composer.SendModeSteer` immediately in `OnSubmit` and queue normal turns via `State.EnqueueSubmissionWithPolicy`, `State.EnqueueBlock`, or `State.EnqueueBlockWithPolicy`. User-initiated enqueues inside `OnSubmit` or toolbar actions automatically scroll the newly created block into view, whereas programmatic `Enqueue*` calls keep the leading item anchored. Read metadata via `composer.QueuedAttachment.FileSummary` without copying bytes, or read the payload via `composer.QueuedAttachment.File` or `composer.QueuedAttachment.PastedSnippet`.
- `TopTray` renders synchronously above the card (e.g. a docked `working.Bar` with trailing `goal.Popover`, todo, and task monitor popovers); keep tray closures lightweight.
- `Options.PlanTint` (`func() theme.Tint`) defaults to OFF (a nil reader or unset `theme.Tint{}` keeps Plan mode card surface and border neutral while retaining the toolbar Plan pill); return an explicit `theme.TintPercent(...)` to opt into a Plan mode tint wash and border. `UsageBorder` turns the card outer perimeter into an ambient, non-interactive remaining-usage ring (default `UsageBorderMonochrome` stays neutral at rest and switches the full perimeter to the theme focus color with bright remaining and subdued used segments when focused, using monochrome white/gray-white in pure black; `UsageBorderSemantic` colors green/amber/red by threshold and an explicit `PlanTint` overrides the ring color in Plan mode, each keeping its hue with a subdued used track when focused above 0% and using the subdued focus track at 0%).
- With `AttachmentOptions.InlineAnchors`, each drop or paste anchors its own files at the captured selection. Insertion waits for active IME composition to finish. If you type over the selection before an image arrives, its reference follows the new text. While attachments are disabled, an inline file reference disables Send and blocks keyboard submission. Re-enable attachments or remove the reference before sending. A nonempty file or image payload consumes the paste even when queue admission fails. Once the app accepts a submission, call `State.ClearDraft()` in `OnSubmit` before waiting for server confirmation. Deferring the clear with `Post` can lose the first characters of the next message. If delivery fails, use `State.ReplaceDraft(ev.Text)` only if the same draft is still empty. Wait for input method composition to finish before clearing or replacing a draft externally.

## Layout & Sizing

- Bound the composer inside a centered conversation column (e.g. `MaxWidth(720)`) with `MinLines` and `MaxLines` controlling editor growth; set `DisableExpand: true` in compact previews.

## Related & Next Hop

- [Model selector](model-selector.md) for `ToolbarOptions.Execution` and [Goal](goal.md) for a status popover in `TopTray`.

- AI composer, streaming, and tool patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Semantic tokens and OLED surface behavior: [theme-and-tokens.md](../theme-and-tokens.md)
