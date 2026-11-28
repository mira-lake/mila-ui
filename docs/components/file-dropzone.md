# File dropzone

`ui/dropzone` provides a native file attachment target (`dropzone.View`) and
caller-retained selection model (`dropzone.State`) for bringing files and pasted
screenshots into a MyGo interface. `FileDropzone-01` (**Upload File Dropzone**)
under Foundation → File Dropzone demonstrates an upload workflow with image
thumbnails, progress, failure recovery, and explicit selection replacement.
`FileDropzone-02` (**Folding Compact File Dropzone**) demonstrates an empty
stacked-sheet prompt that folds into a slim horizontal strip once `CompactAt`
files are present, enforces type and per-file size limits, and coexists with a
companion text field without hijacking text paste.

Unlike `ui/markdown` (`MediaCard` and `ImagePreview`), which presents existing
read-only document media, `ui/dropzone` owns the entry and attachment-selection
surface before or alongside host submission.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Composer struct {
	Attachments *dropzone.State
	StoredNames []string
}

func NewComposer() *Composer {
	return &Composer{Attachments: dropzone.NewState()}
}

func (m *Composer) Close() {
	m.Attachments.Close()
}

func (m *Composer) View(c *ui.Context) {
	c.SetTheme(theme.Theme(false))
	c.Key("attachments")
	dropzone.View(c, m.Attachments, dropzone.Options{
		Accept:        "image/*,.pdf,.md",
		MaxFiles:      4,
		MaxSize:       10 << 20,
		CompactAt:     2,
		ListPlacement: dropzone.ListInside,
		OnPickFiles: func(req dropzone.PickerRequest) {
			// Desktop hosts invoke mygo.Dialog.Open in a goroutine, prepare chosen
			// paths off the UI thread via dropzone.PreparePaths, and publish them
			// on the UI thread with m.Attachments.AddCandidates.
			_ = req
		},
		OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
			attempt.SetProgress(35)
			attempt.Complete()
			m.StoredNames = append(m.StoredNames, item.Name)
			return nil
		},
	})
}
```

## Entry paths and platform boundaries

`dropzone.View` connects three native entry paths without faking selection
through synthetic state toggles:

1. **Drag and drop (`Element.DroppedFiles` / `Element.FileDragOver`)**:
   - Native desktop builds receive OS file paths directly from GTK, Win32, or
     AppKit drag operations.
   - Official MyGo WebAssembly builds stage dropped OS files into the in-memory
     `/mygo-drop/...` virtual filesystem before invoking `DroppedFiles`, so
     `os.Stat`, size validation, and image thumbnail decoding work identically
     in the browser preview.
   - Dropped paths are prepared off the UI thread via bounded background workers
     and woken back onto the window via `Services.Invalidate()`.
2. **Clipboard paste (`Services.ClipboardFormats` / `Services.ReadClipboardData`)**:
   - Pressing `Ctrl+V` / `Cmd+V` (without auto-repeat) while hovering the
     dropzone or holding focus inside it inspects `transfer.FileList`,
     `transfer.URIList`, and `transfer.PNG`, preparing pasted files or PNG
     screenshots off the UI thread.
   - Whenever focus sits inside a text-editing widget (`c.FocusTakesText()`),
     the dropzone yields immediately so ordinary prose or code paste is never
     intercepted.
3. **Platform file selection (`Options.OnPickFiles`)**:
   - `ui/dropzone` stays inside `ui/` and never imports root `mygo` window globals.
     Desktop hosts bind `mygo.Dialog.Open` (passing `PickerRequest.Filter.Extensions`,
     `MIMETypes`, and `Multiple`), run `dropzone.PreparePaths` on the dialog
     goroutine, and publish candidates on the UI thread via `State.AddCandidates`.
   - The WebAssembly Gallery binds a browser file input and delivers selected
     contents as in-memory candidates. The host validates the retained
     selection before adding those candidates to the current form.
   - With no picker callback, the prompt surfaces `PickerUnavailableMessage`.
     Drag-and-drop and clipboard input are still available.

## Background preparation limits

Native drop and clipboard entry share a process-wide admission budget: at most
8 waiting, running or ready batches, at most 128 paths per batch, and 64 MiB of
reserved input and preview storage. Admission happens before the component
copies input or starts a goroutine. Two batches may prepare concurrently.
Excess input is refused as a whole with a localized busy/batch-too-large alert;
already admitted batches remain eligible for selection. This is separate from
`MaxFiles` and `MaxSize`, which still determine selection and failure rows.

The storage budget includes copied PNG bytes, path/candidate metadata allowances,
encoded file previews and estimated RGBA pixels. If only a preview cannot fit,
the file keeps its metadata and can be selected without a thumbnail. Types or
sizes already rejected by the captured validation rules skip preview decoding;
final selection uses the current rules on the UI thread. Reservations remain
held until results are applied or discarded, so completed batches cannot build
an unbounded ready queue.

`Replace`, `Clear`, single-file replacement and `Close` cancel the previous
selection generation. Waiting work exits without acquiring a worker, and
running batches check cancellation between files and before costly decoding.
An OS call or decoder already running may finish; its stale result is released.
`FlushAsync` can wait for these operations and is intended for tests or explicit
host synchronization, not the normal rendering path.

These limits govern the component's automatic background preparation, not all
process memory: clipboard/platform staging, decoder scratch and selected items
remain separate. Hosts using synchronous `PreparePaths`, `PreparePNGBytes`,
`AddPaths` or `AddPNGBytes` own input admission and scheduling themselves.

## Selection identity, validation, and host-owned uploads

- **Constraints and rejection feedback**:
  - `Accept` filters files using `MatchesAccept` / `ParseAccept` (extensions such
    as `.pdf` and media types or wildcards such as `image/*`, `video/mp4`).
    Disallowed types are refused before entering the list and trigger an inline
    alert plus a finite horizontal shake cue.
  - `MaxFiles` (default `5` when `SingleFile` is `false`) caps total entries and
    surfaces a count-limit alert when exceeded.
  - `MaxSize` caps per-file byte size. Oversized files enter the list as
    non-retryable `StatusFailed` rows showing the concise size-limit reason while
    exposing the full `"Failed: ..."` label to assistive technology.
- **Identity beyond filenames**:
  - Every accepted candidate receives a collision-free `Item.ID` that avoids any
    explicit or restored IDs (`NewStateWithItems`, `Replace`). Identically named
    files from distinct paths, modified disk snapshots, or repeated clipboard
    screenshots retain distinct identities; removing or retrying one row never
    mutates a sibling with the same basename.
- **Local selection vs. host upload**:
  - When `OnUpload` is `nil`, added files remain `StatusNone` (plain local
    selections with size metadata and remove actions, without upload progress).
  - When `OnUpload` is provided, the host drives progress (`attempt.SetProgress`),
    completion (`attempt.Complete`), or failure (`attempt.Fail(reason, retryable)`).
  - `UploadAttempt` binds receipts to `(selectionEpoch, attemptSeq)`. Late
    callbacks arriving after `Remove`, `Retry`, `Replace`, `Clear`, or `Close`
    return `false` and cannot resurrect or overwrite another selection.
- **Direct replacement, clear, and resource lifetime**:
  - Following Mila's input-attachment rules, explicit user actions (`SingleFile`
    re-selection, `State.Replace`, `State.Clear`) overwrite the current
    attachment list immediately without empty-checks, concatenation, or extra
    confirmation prompts.
  - Removing or clearing an item from `dropzone.State` detaches it only from the
    current attachment selection; persisted host files, sent messages, and
    application records remain under host authority.
  - Raster image previews (`png`, `jpg`, `gif`, `webp`, `bmp` up to 16 MiB and
    4096×4096 pixels, verified via `image.DecodeConfig` prior to full decode) are
    decoded into owned `ui.Bitmap` thumbnails over cloned byte slices and released
    via `ReleasePixels()` as soon as an item is removed, rejected, replaced,
    cleared, or closed (`State.Close()`). Deleted and truncated item slots are
    cleared as well, so a retained State does not keep removed attachment bytes
    alive. Host snapshots or callbacks that retain their own copies remain
    caller-owned.

## Layout, motion, keyboard, accessibility, and RTL

- **Prompt and list forms**:
  - Empty or expanded state shows three fanned paper sheets (`-10°`, `0°`, `+10°`)
    with an upload arrow. Dragging files over the target lifts the fanned sheets,
    closes the measured-perimeter `Path.Dash` strokes into a solid emphasis edge,
    and tracks pointer coordinates with a subtle Oklab radial wash.
  - Setting `CompactAt > 0` folds the vertical prompt (collapsing the illustration
    and bottom constraints note while keeping the heading and guidance line) into
    a slim horizontal strip once `State.Len() >= CompactAt`, pairing naturally with
    `ListPlacement: dropzone.ListInside` for compact composers.
  - At or below `440` DIPs list width, the `Retry` action collapses to a 30×30
    icon button so failure reasons keep room; at or below `300` DIPs, the leading
    file icon or thumbnail steps aside with logical `PaddingStart(14)` so the
    filename, size, status, and actions fit cleanly.
- **Keyboard, announcements, and focus continuity**:
  - `Enter` or `Space` on the focused prompt triggers `OnPickFiles`; expanded
    prompts wire both description and constraints note via `Element.DescribedBy`.
  - Progress bars expose numeric `Range(0, 100, percent)` alongside `RoleProgress`,
    and state transitions emit one-shot polite screen-reader announcements via
    `Context.Announce`.
  - Inside the file list, `ArrowDown` and `ArrowUp` move focus directly between
    matching row actions (`Retry` to `Retry`, `Remove` to `Remove`).
  - Pressing `Delete` or `Backspace` on a focused row action removes that item
    and restores keyboard focus to the next remaining row's Remove button, the
    previous row's Remove button, or the dropzone prompt trigger when the list
    becomes empty.
- **RTL and reduced motion**:
  - Row order and inline paddings (`PaddingStart` / `PaddingEnd`) follow logical
    layout direction so `ui.RightToLeft` mirrors icons, metadata, and actions.
  - System reduced-motion preferences or `Options.ReduceMotion: true` disable
    spring sheet travel, progress smoothing, and rejection shake keyframes while
    keeping every border, status badge, and focus ring intact; idle states leave
    zero pending animation frames.

## Headless attachment state and zero-copy per-frame reads

Hosts that compose their own attachment strip or composer surface without
rendering `dropzone.View` can drive `dropzone.State` directly while reusing the
same bounded background worker pool, validation rules, and bitmap lifetime
guarantees:

- **Per-frame synchronization (`State.Sync` / `State.DrainAsync`)**: Call
  `State.Sync(c, o)` once per frame (or `Configure` + `DrainAsync`) to update
  active rules, `OnUpload`, and locale, and drain ready FIFO preparation batches
  onto the UI thread.
- **Bounded off-thread ingestion (`State.EnqueuePaths`, `State.EnqueuePNGBytes`)**:
  Admit dropped local paths or pasted PNG bytes into the shared preparation
  budget and worker pool without blocking the UI thread; saturated or oversized
  batches surface the localized busy error and return `false`.
- **Text-focus-safe clipboard helpers (`State.HasClipboardAttachment`, `State.PasteClipboard`)**:
  Inspect `Services.ClipboardFormats()` without blindly consuming plain-text
  paste. `transfer.FileList` and `transfer.URIList` always enqueue files and
  return `true`. `transfer.PNG` yields (`false`) when `allowWithText` is
  `false` and `transfer.Text` is also present so text editors keep ordinary text
  paste; plain-text-only clipboards return `false` immediately.
- **Zero-copy per-frame reads (`ItemSummary`, `State.ForEach`, `State.Summaries`, `State.ItemData`)**:
  `ForEach` visits `ItemSummary` metadata (`ID`, `Name`, `Path`, `Size`,
  `MIMEType`, `Category`, `Source`, `Status`, `Progress`, `Error`, `Retryable`,
  `Thumbnail`, `HasData`) with zero allocations and without cloning in-memory
  `Data` bytes. Read cloned bytes on demand at send/upload time with
  `State.ItemData(id)`.
- **Summary change callback (`OnChange func([]ItemSummary)`)**: Receives a detached metadata snapshot
  (`nil` for an empty selection). Use `State.ItemData(id)` for a private copy of file bytes or read the
  uploaded item's bytes in `OnUpload`.
- **Sequence counters (`State.AnnounceSeq`, `State.ErrorSeq`)**: Monotonic
  counters advance on every non-empty announcement or dropzone-level error,
  allowing headless hosts to emit `Context.Announce` or error cues even when
  consecutive messages have identical text.
- **Code/config classification and folder-only refusal**: `InferMIMEType`,
  `ClassifyFile`, and `FileIcon` classify common source, script, config, and
  patch extensions (`.go`, `.ts`, `.tsx`, `.js`, `.jsx`, `.py`, `.rs`, `.yaml`,
  `.yml`, `.toml`, `.sh`, `.sql`, `.diff`, `.patch`, `.c`, `.h`, `.cpp`,
  `.java`, `.rb`, `.php`, `.swift`, `.kt`) as `CategoryCode` with
  `icons.FileCode()`. Dropping or adding a batch that contains only directories
  surfaces a localized folder-unsupported refusal error instead of silently
  no-oping, while mixed directory-and-file batches attach the files cleanly.

Native black-box tests in `tests/dropzone` verify accept/size/count rules, ID
collision avoidance, off-thread drop/paste preparation (`FlushAsync`), headless
`Sync`/`EnqueuePaths`/`EnqueuePNGBytes` draining, text-safe clipboard helpers,
zero-allocation `ForEach` and on-demand `ItemData`, `AnnounceSeq`/`ErrorSeq`,
code-file classification, folder-only refusal, pixel-cap guards, WebP previews,
`Candidate.Data` isolation, polite announcements, `DescribedBy` / `Range`
semantics, text-focus paste protection, keyboard focus restoration, RTL
geometry, and idle settling. For WebAssembly screen-reader boundaries, see the
[Web accessibility limitation](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/dropzone)
