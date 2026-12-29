---
packages: ["ui/dropzone"]
---

# Dropzone (`ui/dropzone`)

Native file drop target, clipboard attachment paste handler, extension/MIME/size validator, and upload-tracked attachment list with off-thread file/PNG preparation.

## Use / Do Not Use

- Use `dropzone.View` for dedicated file drop areas with OS file-picker hooks (`Options.OnPickFiles`), clipboard image/file paste, validation feedback, and per-item upload progress rows.
- Use `dropzone.PreparePaths` and `dropzone.PreparePNGBytes` off the UI thread (or `State.EnqueuePaths` / `State.EnqueuePNGBytes`) so metadata reads and bounded thumbnail decoding never stall rendering.
- Do not use for standalone attachment strips already hosted inside `x/composer`; `composer.Composer` ([composer.md](composer.md)) integrates attachment management directly.
- Do not expect `dropzone.View` to read raw bytes from `Options.OnChange`; `OnChange` receives `[]dropzone.ItemSummary` metadata only—fetch cloned bytes via `State.ItemData(id)`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/dropzone`.
- Primary call: `dropzone.View(s, o)` returning `ui.Element`, with `*dropzone.State`, `dropzone.NewState`, `dropzone.NewStateWithItems`, `dropzone.Options` (`Label`, `Description`, `Note`, `DropLabel`, `Accept`, `PickerUnavailableMessage` `prop.Text`; `SingleFile prop.Bool`; `MaxFiles func() int`; `MaxSize func() int64`; `ListPlacement`, `CompactAt`, `Accent`, `OnPickFiles`, `OnUpload`, `OnChange`, `OnRemove`), `dropzone.Rules`, and `dropzone.ListPlacement` (`dropzone.ListBelow`, `dropzone.ListInside`). Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Data, validation & upload types: `dropzone.Item`, `dropzone.ItemSummary`, `dropzone.Candidate`, `dropzone.UploadAttempt`, `dropzone.UploadHandler`, `dropzone.PickerFunc`, `dropzone.PickerRequest`, `dropzone.FilterSpec`, `dropzone.Status`, `dropzone.SourceKind`, `dropzone.FileCategory`, `dropzone.PreparePaths`, `dropzone.PreparePNGBytes`, `dropzone.ParseAccept`, `dropzone.MatchesAccept`, `dropzone.ClassifyFile`, `dropzone.FileIcon`, `dropzone.InferMIMEType`, `dropzone.FormatFileSize`, and selection stash helpers `State.StashSelection`, `State.RestoreSelection`, `State.DiscardSelection`.
- Forms: `Dropzone-01..02` (upload file dropzone with progress/retry, folding compact dropzone via `Options.CompactAt`).

## State, Identity & Host Ownership

- Retain one `*dropzone.State` per instance on the owning window (wrap in `ui.DynamicOn` to switch `*dropzone.State` owners); passing `nil` owns a fallback `State` for the element's lifetime (when both `State` and `OnUpload` are `nil`, `OnChange` delivers `[]ItemSummary` metadata only and pasted bytes are inaccessible). Chain `.Key(...)` on the returned `ui.Element` when multiple dropzones can appear under the same parent.
- Call `State.Close` on the owning UI thread when retiring a dropzone to cancel queued background preparation and active uploads and release owned preview bitmaps across both live and stashed selections. Read `dropzone.State.Closed()` in a binding or `ui.Effect` to disable host actions after permanent disposal. It returns true only after `Close()` and stays false for a nil receiver or a selection emptied by `Clear()`.
- The host owns native OS picker dialogs (`Options.OnPickFiles`), upload execution (`Options.OnUpload`), and deleting persisted server/disk records (`State.Remove` only drops the UI attachment).

## Key Contracts & Pitfalls

- When `Options.OnPickFiles == nil`, activating the prompt displays `Options.PickerUnavailableMessage` (or a localized boundary notice) rather than fabricating file selections.
- In `Options.OnUpload`, report progress/results back on the owning UI thread via `UploadAttempt.SetProgress`, `UploadAttempt.Complete`, or `UploadAttempt.Fail`; `Replace`/`Clear` cancel only the live selection, while stashed selections (including items stashed synchronously during batch `OnChange`/`OnUpload`) continue uploading silently until `DiscardSelection` or `Close`, and stale receipts are ignored automatically.
- `State.EnqueuePaths(c, paths, batch)` and `State.EnqueuePNGBytes(c, name, pngBytes, batch)` prepare inputs off the UI thread and wake `c` (when non-nil, via `ui.Current()` in handlers) to apply ready batches in order within each draft. `State.PendingAsync()` excludes canceled work and batches owned by other drafts. `Options.MaxFiles` defaults to 5 in multi-file mode when nil or returning `<= 0`, and `Options.MaxSize` returning `<= 0` disables individual size limits, while oversized files enter as `StatusFailed`.
- Use `dropzone.BatchOptions{}` for defaults. Close the optional `Done` channel to cancel one batch. The UI thread checks `Valid` before admission and delivery. `OnApplied` receives this batch’s `[]dropzone.ItemSummary` once in order, including failed rows and borrowed thumbnails. Full validation refusal yields an empty result. Unqueued, canceled or superseded batches skip the callback.
- `State.PasteClipboard(c, allowWithText, batch)` prefers files over PNG. Only `dropzone.PasteNone` permits text fallback. Both other `dropzone.PasteOutcome` values consume the paste. `dropzone.PasteAdmitted` queues validation and `dropzone.PasteRejected` skips delivery.
- If you discard a `Candidate` from `PreparePaths` or `PreparePNGBytes` before calling `State.AddCandidates`, call `Candidate.Thumbnail.ReleasePixels` when `Candidate.Thumbnail != nil`.

## Related & Next Hop

- Forms and attachment data retrieval: [patterns-forms.md](../patterns-forms.md)
- AI composer attachments: [composer.md](composer.md)
