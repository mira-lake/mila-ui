---
packages: ["ui/dropzone"]
---

# Dropzone (`ui/dropzone`)

Native file drop target, clipboard attachment paste handler, extension/MIME/size validator, and upload-tracked attachment list with off-thread file/PNG preparation.

## Use / Do Not Use

- Use `dropzone.View` for dedicated file drop areas with OS file-picker hooks (`Options.OnPickFiles`), clipboard image/file paste, validation feedback, and per-item upload progress rows.
- Use `dropzone.PreparePaths` and `dropzone.PreparePNGBytes` off the UI thread (or `State.EnqueuePaths` / `State.EnqueuePNGBytes`) so metadata reads and bounded thumbnail decoding never stall rendering.
- Do not use for standalone attachment strips already hosted inside `ui/composer`; `composer.Composer` ([composer.md](composer.md)) integrates attachment management directly.
- Do not expect `dropzone.View` to read raw bytes from `Options.OnChange`; `OnChange` receives `[]dropzone.ItemSummary` metadata only—fetch cloned bytes via `State.ItemData(id)`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/dropzone`.
- Primary call: `dropzone.View(c, s, o)` with `*dropzone.State`, `dropzone.NewState`, `dropzone.NewStateWithItems`, `dropzone.Options`, `dropzone.Rules`, and `dropzone.ListPlacement` (`dropzone.ListBelow`, `dropzone.ListInside`).
- Data, validation & upload types: `dropzone.Item`, `dropzone.ItemSummary`, `dropzone.Candidate`, `dropzone.UploadAttempt`, `dropzone.UploadHandler`, `dropzone.PickerFunc`, `dropzone.PickerRequest`, `dropzone.FilterSpec`, `dropzone.Status`, `dropzone.SourceKind`, `dropzone.FileCategory`, `dropzone.PreparePaths`, `dropzone.PreparePNGBytes`, `dropzone.ParseAccept`, `dropzone.MatchesAccept`, `dropzone.ClassifyFile`, `dropzone.FileIcon`, `dropzone.InferMIMEType`, `dropzone.FormatFileSize`, and selection stash helpers `State.StashSelection`, `State.RestoreSelection`, `State.DiscardSelection`.
- Forms: `FileDropzone-01..02` (upload file dropzone with progress/retry, folding compact dropzone via `Options.CompactAt`).

## State, Identity & Host Ownership

- Key `dropzone.View` with `c.Key(...)` when multiple dropzones can appear under the same parent, and retain one `*dropzone.State` per instance on the owning window (if `s == nil`, `OnChange` delivers metadata only and pasted bytes are inaccessible).
- Call `State.Close` on the owning UI thread when retiring a dropzone to cancel queued background preparation and active uploads and release owned preview bitmaps across both live and stashed selections.
- The host owns native OS picker dialogs (`Options.OnPickFiles`), upload execution (`Options.OnUpload`), and deleting persisted server/disk records (`State.Remove` only drops the UI attachment).

## Key Contracts & Pitfalls

- When `Options.OnPickFiles == nil`, activating the prompt displays `Options.PickerUnavailableMessage` (or a localized boundary notice) rather than fabricating file selections.
- In `Options.OnUpload`, report progress/results back on the owning UI thread via `UploadAttempt.SetProgress`, `UploadAttempt.Complete`, or `UploadAttempt.Fail`; `Replace`/`Clear` cancel only the live selection, while stashed selections (including items stashed synchronously during batch `OnChange`/`OnUpload`) continue uploading silently until `DiscardSelection` or `Close`, and stale receipts are ignored automatically.
- Multi-file `Options.MaxFiles` defaults to 5 when `<= 0`; `Options.MaxSize <= 0` disables individual size limits, while oversized files enter as `StatusFailed`.
- If you discard a `Candidate` from `PreparePaths` or `PreparePNGBytes` before calling `State.AddCandidates`, call `Candidate.Thumbnail.ReleasePixels` when `Candidate.Thumbnail != nil`.

## Related & Next Hop

- Forms and attachment data retrieval: [patterns-forms.md](../patterns-forms.md)
- AI composer attachments: [composer.md](composer.md)
