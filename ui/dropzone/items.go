package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

// Status describes the upload lifecycle of a selected file row.
type Status uint8

const (
	// StatusNone indicates a local selection with no upload lifecycle attached.
	StatusNone Status = iota
	// StatusUploading indicates an active host-driven upload in progress.
	StatusUploading
	// StatusUploaded indicates the host confirmed upload completion.
	StatusUploaded
	// StatusFailed indicates validation refusal (such as size limit) or upload failure.
	StatusFailed
)

// SourceKind identifies how an item entered the current selection.
type SourceKind uint8

const (
	// SourceInitial marks items supplied by the host as initial state.
	SourceInitial SourceKind = iota
	// SourcePath marks items added from a local or virtual dropped file path.
	SourcePath
	// SourceClipboardImage marks screenshots pasted from clipboard image bytes.
	SourceClipboardImage
	// SourceMemory marks in-memory candidates supplied directly by the caller.
	SourceMemory
)

// Candidate describes an incoming file before validation and unique ID assignment.
// If discarding a prepared candidate before handing it to State.AddCandidates,
// call Thumbnail.ReleasePixels when the prepared thumbnail is non-nil.
type Candidate struct {
	// Name is the display filename (for example, "launch-deck.pdf").
	Name string
	// Size is the file length in bytes.
	Size int64
	// MIMEType optionally specifies the media type; empty infers from Name.
	MIMEType string
	// Path is the local filesystem path when backed by a file on disk.
	Path string
	// Data holds optional in-memory bytes. Nonempty Data takes precedence over Path.
	Data []byte
	// Source records how this candidate originated; zero defaults to SourceMemory or SourcePath.
	Source SourceKind
	// Thumbnail optionally supplies a preview bitmap. A prepared candidate transfers its original
	// bitmap to State on AddCandidates. Caller-supplied previews remain caller-owned.
	Thumbnail *ui.Bitmap
	// ReadError optionally marks an unreadable local file so the row surfaces a clear failure reason.
	ReadError string

	readFailure  string // Original built-in reason, unless overridden by the host.
	prepared     *candidatePreparation
	modNano      int64
	thumbChecked bool
	borrowed     bool // Only during staging, until admitted bytes are copied.
}

// Item represents one occurrence in the dropzone's current attachment selection.
type Item struct {
	// ID uniquely identifies this selection entry; never derived from Name alone.
	ID string
	// Name is the human-readable file basename.
	Name string
	// Size is the file length in bytes.
	Size int64
	// MIMEType is the normalized or inferred media type.
	MIMEType string
	// Source records how this item entered the selection.
	Source SourceKind
	// Path is the local file path when selected or dropped from the OS; empty otherwise.
	Path string
	// Data holds copied bytes for in-memory or pasted items; nil for path-backed items.
	Data []byte
	// Status reports upload or size-validation state; StatusNone means plain local selection.
	Status Status
	// Progress is upload percentage in [0, 100].
	Progress float32
	// Error describes why validation or upload failed when Status is StatusFailed.
	Error string
	// Retryable reports whether a failed row may be retried through UploadHandler.
	Retryable bool
	// Thumbnail holds an optional preview bitmap for image items. Snapshots share
	// the bitmap with the selection and may pass it back to the same State.
	Thumbnail *ui.Bitmap

	category   FileCategory
	attemptSeq uint64
	modNano    int64
	fresh      bool
	shakeSeq   uint64
}

// ItemSummary describes one selected item without cloning its in-memory Data bytes.
// Use State.ForEach or State.Summaries during rendering and call State.ItemData
// on demand when reading raw bytes for submission or upload.
type ItemSummary struct {
	// ID uniquely identifies this selection entry.
	ID string
	// Name is the human-readable file basename.
	Name string
	// Path is the local file path when backed by a file on disk.
	Path string
	// Size is the file length in bytes.
	Size int64
	// MIMEType is the normalized or inferred media type.
	MIMEType string
	// Category classifies the file for iconography and preview handling.
	Category FileCategory
	// Source records how this item entered the selection.
	Source SourceKind
	// Status reports upload or validation state.
	Status Status
	// Progress is upload percentage in [0, 100].
	Progress float32
	// Error describes why validation or upload failed when Status is StatusFailed.
	Error string
	// Retryable reports whether a failed item may be retried.
	Retryable bool
	// Thumbnail holds an optional preview bitmap retained by State.
	Thumbnail *ui.Bitmap
	// HasData reports whether the item holds in-memory bytes accessible via State.ItemData.
	HasData bool
}

func previewValue(bmp *ui.Bitmap) any {
	if bmp == nil {
		return nil
	}
	return bmp
}

func entryPreview(p any) *ui.Bitmap {
	bmp, _ := p.(*ui.Bitmap)
	return bmp
}

func entryFromItem(it Item) dropzonecore.Entry {
	return dropzonecore.Entry{
		ID:         it.ID,
		Name:       it.Name,
		Size:       it.Size,
		MIMEType:   it.MIMEType,
		Source:     dropzonecore.SourceKind(it.Source),
		Path:       it.Path,
		Data:       it.Data,
		Status:     dropzonecore.Status(it.Status),
		Progress:   it.Progress,
		Error:      it.Error,
		Retryable:  it.Retryable,
		Preview:    previewValue(it.Thumbnail),
		Category:   dropzonecore.FileCategory(it.category),
		AttemptSeq: it.attemptSeq,
		ModNano:    it.modNano,
		Fresh:      it.fresh,
		ShakeSeq:   it.shakeSeq,
	}
}

func itemFromEntry(e dropzonecore.Entry) Item {
	return Item{
		ID:         e.ID,
		Name:       e.Name,
		Size:       e.Size,
		MIMEType:   e.MIMEType,
		Source:     SourceKind(e.Source),
		Path:       e.Path,
		Data:       e.Data,
		Status:     Status(e.Status),
		Progress:   e.Progress,
		Error:      e.Error,
		Retryable:  e.Retryable,
		Thumbnail:  entryPreview(e.Preview),
		category:   FileCategory(e.Category),
		attemptSeq: e.AttemptSeq,
		modNano:    e.ModNano,
		fresh:      e.Fresh,
		shakeSeq:   e.ShakeSeq,
	}
}

func entrySummary(it *dropzonecore.Entry) ItemSummary {
	return ItemSummary{
		ID:        it.ID,
		Name:      it.Name,
		Path:      it.Path,
		Size:      it.Size,
		MIMEType:  it.MIMEType,
		Category:  FileCategory(it.Category),
		Source:    SourceKind(it.Source),
		Status:    Status(it.Status),
		Progress:  it.Progress,
		Error:     it.Error,
		Retryable: it.Retryable,
		Thumbnail: entryPreview(it.Preview),
		HasData:   len(it.Data) > 0,
	}
}

// Len returns the number of items currently in the selection.
func (s *State) Len() int {
	if s == nil {
		return 0
	}
	s.observe()
	return s.core.Len()
}

// Items returns a snapshot copy of the current items in display order.
func (s *State) Items() []Item {
	if s == nil {
		return nil
	}
	s.observe()
	items := s.core.LiveItems()
	if len(items) == 0 {
		return nil
	}
	out := make([]Item, len(items))
	for i := range items {
		out[i] = itemFromEntry(items[i].Clone())
	}
	return out
}

// ForEach visits every selected item in display order without allocating or cloning
// in-memory Data bytes. Iteration stops early when fn returns false or if fn
// structurally mutates the selection (for example via Clear, Remove, Replace, or Add*).
func (s *State) ForEach(fn func(ItemSummary) bool) {
	if s == nil || fn == nil {
		return
	}
	s.observe()
	gen := s.core.Gen()
	items := s.core.LiveItems()
	for i := 0; i < len(items); i++ {
		if !fn(entrySummary(&items[i])) || s.core.Gen() != gen {
			return
		}
	}
}

// Summaries returns lightweight metadata views for all selected items in display order
// without cloning in-memory Data bytes.
func (s *State) Summaries() []ItemSummary {
	if s == nil {
		return nil
	}
	s.observe()
	return s.summariesRaw()
}

func (s *State) summariesRaw() []ItemSummary {
	return entrySummaries(s.core.LiveItems())
}

func entrySummaries(items []dropzonecore.Entry) []ItemSummary {
	if len(items) == 0 {
		return nil
	}
	out := make([]ItemSummary, len(items))
	for i := range items {
		out[i] = entrySummary(&items[i])
	}
	return out
}

// ItemData returns a cloned copy of the in-memory bytes stored for the item with id.
// It returns nil, false when the item is missing or holds no in-memory bytes.
func (s *State) ItemData(id string) ([]byte, bool) {
	if s == nil {
		return nil, false
	}
	s.observe()
	return s.core.ItemData(id)
}
