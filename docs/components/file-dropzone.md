# File dropzone

`ui/dropzone` provides a native file attachment target (`dropzone.View`) and
caller-retained selection model (`dropzone.State`) for bringing files and pasted
screenshots into a MyGo interface. `FileDropzone-01` (**Upload File Dropzone**)
under **Input & Editing → File Dropzone** demonstrates an upload workflow with image
thumbnails, progress, failure recovery, and explicit selection replacement.
`FileDropzone-02` (**Collapsing File Dropzone**) demonstrates an empty
stacked-sheet prompt that folds into a slim horizontal strip once `CompactAt`
files are present, enforces type and per-file size limits, and coexists with a
companion text field without hijacking text paste.

The host submits the selected attachments. For read-only single-image zoom
previews, `ui/imageviewer` provides `Thumbnail` and `Viewer`.

Create one `Composer` per window. Assign `PickFiles` before mounting `View` to
enable the platform picker. This example simulates an upload and records each
accepted completion. Call `Close` when the composer is permanently retired.
For changing constraints, pass signal readers directly to `Accept`, `MaxFiles`,
`MaxSize`, or `SingleFile`.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type Composer struct {
	Attachments *dropzone.State
	PickFiles   dropzone.PickerFunc
	StoredNames []string
}

func NewComposer() *Composer {
	return &Composer{Attachments: dropzone.NewState()}
}

func (m *Composer) Close() {
	m.Attachments.Close()
}

func (m *Composer) View() {
	ui.Current().SetTheme(theme.Theme(false))
	dropzone.View(m.Attachments, dropzone.Options{
		Accept:        prop.Str("image/*,.pdf,.md"),
		MaxFiles:      func() int { return 4 },
		MaxSize:       func() int64 { return 10 << 20 },
		CompactAt:     2,
		ListPlacement: dropzone.ListInside,
		OnPickFiles:   m.PickFiles,
		OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
			attempt.SetProgress(35)
			if attempt.Complete() {
				m.StoredNames = append(m.StoredNames, item.Name)
			}
			return nil
		},
	})
}
```

## Entry paths and platform boundaries

`dropzone.View` supports three entry paths.

1. **Drag and drop (`Element.OnFileDrop` / `Element.OnFileDragOver`)**:
   - Native desktop builds receive OS file paths directly from GTK, Win32, or
     AppKit drag operations.
   - MyGo WebAssembly builds stage dropped OS files into the in-memory
     virtual filesystem before invoking `OnFileDrop`, so
     `os.Stat`, size validation, and image thumbnail decoding work identically
     in the browser preview.
   - Bounded background workers prepare dropped paths and use `Context.Post`
     to apply ready batches on the UI thread in input order.
2. **Clipboard paste (`c.Clipboard().Formats()` / `c.Clipboard().Data(...)`)**:
   - With `c := ui.Current()`, the component reads the window clipboard.
     Pressing `Ctrl+V` / `Cmd+V` (without auto-repeat) while hovering the
     dropzone or holding focus inside it inspects `transfer.FileList`,
     `transfer.URIList`, and `transfer.PNG`, preparing pasted files or PNG
     screenshots off the UI thread.
   - Whenever focus sits inside a text-editing widget (`c.FocusTakesText()`),
     the dropzone yields immediately so ordinary prose or code paste is never
     intercepted.
3. **Platform file selection (`Options.OnPickFiles`)**:
   - `ui/dropzone` stays inside `ui/` and never imports root `mygo` window globals.
     Desktop hosts map `PickerRequest.Filter.Extensions` and `MIMETypes` to
     a `mygo.FileFilter` and copy `Multiple` into `mygo.OpenDialogOptions`.
     Run `mygo.Dialog.Open` off the UI thread. Post the result to the owning
     window and call `State.EnqueuePaths(c, paths, batch)`. Pass a
     `dropzone.BatchOptions` with a `Done` channel to close on cancellation
     and a read-only `Valid` check for the active selection and disabled state.
     Both fields are optional. The UI thread checks validity before admission
     and again before delivery.
   - The WebAssembly Gallery binds a browser file input and delivers selected
     contents as in-memory candidates. The host validates the retained
     selection before adding those candidates to the current form.
   - With no picker callback, the prompt surfaces `PickerUnavailableMessage`.
     Drag-and-drop and clipboard input are still available.

## Background preparation limits

Native drops, queued picker results and clipboard input share a process-wide budget of up to 8
waiting, running or ready batches, up to 128 paths per batch, and 64 MiB of
reserved input and preview storage. Admission happens before the component
copies input or starts a goroutine. Two batches may prepare concurrently.
Excess input is refused as a whole with a localized busy/batch-too-large alert;
already admitted batches remain eligible for selection. This is separate from
`MaxFiles` and `MaxSize`, which still determine selection and failure rows.

The storage budget includes copied PNG bytes, path/candidate metadata allowances,
encoded file previews and estimated RGBA pixels. If only a preview cannot fit,
the file keeps its metadata and can be selected without a thumbnail. Types or
sizes already rejected by the captured validation rules skip preview decoding.
Queued paths also skip previews for duplicates and files beyond the remaining
slots at admission. Final selection uses the current rules on the UI thread. Reservations remain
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
  - `MaxFiles` caps total entries and surfaces a count-limit alert when exceeded.
    In multi-file mode, zero and negative values default to `5`.
  - A positive `MaxSize` caps per-file byte size. Zero and negative values leave
    file size uncapped by this rule. Oversized files enter the list as
    non-retryable `StatusFailed` rows showing the concise size-limit reason while
    exposing the full `"Failed: ..."` label to assistive technology.
- **Identity beyond filenames**:
  - Every accepted candidate receives a collision-free `Item.ID` that avoids any
    explicit or restored IDs (`NewStateWithItems`, `Replace`). Identically named
    files from distinct paths, modified disk snapshots, or repeated clipboard
    screenshots retain distinct identities; removing or retrying one row never
    mutates a sibling with the same basename.
- **Local selection and host uploads**:
  - When `OnUpload` is `nil`, added files remain `StatusNone` (plain local
    selections with size metadata and remove actions, without upload progress).
  - When `OnUpload` is provided, report progress (`attempt.SetProgress`),
    completion (`attempt.Complete`), and failure (`attempt.Fail(reason, retryable)`)
    on the owning window's UI thread, including results from asynchronous work.
  - `UploadAttempt` binds receipts to a selection epoch, item ID, and attempt
    sequence. Receipts for retired attempts return `false`.
- **Direct replacement, clear, and resource lifetime**:
  - A new selection in `SingleFile` mode, `State.Replace`, and `State.Clear`
    replace the live attachment list. `Replace` and `Clear` retire the
    superseded live attempts and leave stashed attempts active.
  - `StashSelection` moves the live items, preview bitmaps, and active attempts
    into a stash and returns its ID. If the host calls `StashSelection`
    synchronously inside a batch `OnChange` or `OnUpload` callback, remaining
    unstarted items from that batch still start and bind their cancellation
    callbacks on the stashed selection. Completion or failure updates stashed
    items silently. `RestoreSelection(id)` brings those items and their latest
    status back and cancels uploads and releases owned previews for the live
    selection it replaces. `DiscardSelection(id)` cancels uploads and releases
    owned previews for that stash. Call `Close()` on disposal to cancel queued
    preparation and uploads and release owned previews across both live and
    stashed selections.
  - Removing or clearing an item from `dropzone.State` detaches it only from the
    current attachment selection; persisted host files, sent messages, and
    application records remain under host authority.
  - Raster image previews (`png`, `jpg`, `gif`, `webp`, `bmp` up to 16 MiB and
    4096×4096 pixels, verified via `image.DecodeConfig` prior to full decode) are
    decoded into owned `ui.Bitmap` thumbnails over cloned byte slices and released
    via `ReleasePixels()` once their last retaining selection is removed or
    discarded. Rejected prepared previews with no retaining selection are also
    released. Deleted and truncated item slots are cleared as well, so a
    retained State does not keep removed attachment bytes alive. Host snapshots
    or callbacks that retain their own copies remain caller-owned.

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
  - System reduced-motion preferences, `theme.WithReducedMotion`, or `motion.Adopt` disable
    spring sheet travel, progress smoothing, and rejection shake keyframes while
    keeping every border, status badge, and focus ring intact; idle states leave
    zero pending animation frames.

## Headless attachment state and zero-copy reads

Hosts that compose their own attachment strip or composer surface without
rendering `dropzone.View` can drive `dropzone.State` directly while reusing the
same bounded background worker pool, validation rules, and bitmap lifetime
guarantees:

- Use `State.Configure` to install rules and callbacks. `State.Sync(c, o)`
  resolves the current options and locale and drains ready batches. Call it
  when settings change. A mounted `View` maintains its own bindings.
- Pass the window context from `ui.Current()` to the enqueue methods to
  schedule automatic delivery. With a nil context, the host must call
  `State.DrainAsync` on the owning thread to apply ready batches in order,
  or `State.FlushAsync` to wait for all outstanding work.
- Read `State.Len()` or `State.Summaries()` in a binding to follow selection
  changes. `State.Version()` also tracks progress, errors, announcements and
  disposal. A custom strip can subscribe to progress this way even though
  `OnChange` skips intermediate updates.
- `State.EnqueuePaths(c, paths, batch)` and
  `State.EnqueuePNGBytes(c, name, pngBytes, batch)` report admission to the
  shared preparation queue. Saturated or oversized batches set a localized
  busy error. Use `dropzone.BatchOptions{}` for ordinary input.
- All three asynchronous entry points accept `BatchOptions.OnApplied`.
  After delivery the UI thread calls it once in queue order with a detached
  `[]dropzone.ItemSummary` of this batch's added rows, including failed rows.
  A corrupt PNG or fully filtered batch yields an empty result. Thumbnails
  are borrowed. A row removed synchronously retains its metadata without a
  preview. Refusal at admission, cancellation, invalidation before delivery,
  or superseding the batch with `Replace`, `Clear` or `Close` skips the callback.
- `State.HasClipboardAttachment` probes advertised formats without reading the
  payload. It prefers file-list formats and reports PNG only when
  `allowWithText` is true or the clipboard offers no `transfer.Text` format.
- `State.PasteClipboard(c, allowWithText, batch)` checks validity before
  reading files, then tries PNG with the same text guard only if no paths
  were read. Its `dropzone.PasteOutcome` allows text fallback only for
  `dropzone.PasteNone`. Both `dropzone.PasteAdmitted` (queued for validation)
  and `dropzone.PasteRejected` (read but refused) consume the paste.
- `State.ForEach` visits live `ItemSummary` entries in display order with zero
  allocations. `State.Summaries` allocates a metadata slice for a nonempty
  selection. In both APIs, thumbnail pointers are borrowed and state-owned
  previews follow the selection's lifetime. `OnRemove` also receives a borrowed
  thumbnail whose pixels may already have been released. It runs for a
  successful `Remove`, including a row action. `Clear` and `Replace` skip it.
- `State.ItemData(id)` copies stored in-memory bytes on demand. It returns
  `nil, false` when the item is absent or has no in-memory bytes, as with a
  path-only item.
- `OnChange func([]ItemSummary)` receives a detached metadata slice (`nil` for an
  empty selection) on additions, removals, replacement, clear, stash, and
  restore, and on live upload start, completion, or failure. Intermediate
  progress updates and disposal with `Close` are silent.
- **Sequence counters (`State.AnnounceSeq`, `State.ErrorSeq`)**: Monotonic
  counters advance on every non-empty announcement or dropzone-level error,
  allowing headless hosts to emit `Context.Announce` or error cues even when
  consecutive messages have identical text.
- **Code/config classification and folder-only refusal**: `InferMIMEType`,
  `ClassifyFile`, and `FileIcon` classify common source, script, config, and
  patch extensions (`.go`, `.ts`, `.tsx`, `.js`, `.jsx`, `.py`, `.rs`, `.yaml`,
  `.yml`, `.toml`, `.sh`, `.sql`, `.diff`, `.patch`, `.c`, `.h`, `.cpp`,
  `.java`, `.rb`, `.php`, `.swift`, `.kt`) as `CategoryCode` with
  `icons.FileCode()`. `EnqueuePaths` and `AddPaths` report a localized error
  when the batch contains only directories. Calling `PreparePaths` directly
  skips directories and returns candidates without reporting a directory count.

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
