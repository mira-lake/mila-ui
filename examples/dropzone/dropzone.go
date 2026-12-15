// Package dropzoneexamples contains canonical, compilable Mila UI file dropzone usage examples.
package dropzoneexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// FileDropzone01 demonstrates a multi-file upload dropzone with list placement below the target.
//
//mila:example FileDropzone-01
func FileDropzone01(
	attachments *dropzone.State,
	openSystemFilePicker dropzone.PickerFunc,
	startUpload dropzone.UploadHandler,
	detachFromDraft func(dropzone.Item),
) {
	// Retain attachments (*dropzone.State) for the draft and call attachments.Close() on teardown.
	// Desktop hosts can use mygo.Dialog.Open inside openSystemFilePicker.
	dropzone.View(attachments, dropzone.Options{
		MaxFiles:      func() int { return 5 },
		MaxSize:       func() int64 { return 25 << 20 },
		SingleFile:    prop.False,
		ListPlacement: dropzone.ListBelow,
		OnPickFiles:   openSystemFilePicker,
		OnUpload:      startUpload,
		OnRemove:      detachFromDraft,
	})
}

// FileDropzone02 demonstrates a folding inside-list dropzone paired with a companion text input.
//
//mila:example FileDropzone-02
func FileDropzone02(
	attachments *dropzone.State,
	noteDraft *ui.Signal[string],
	openSystemFilePicker dropzone.PickerFunc,
	startUpload dropzone.UploadHandler,
) {
	// Retain noteDraft (*ui.Signal[string]) and attachments (*dropzone.State) on the owning model,
	// and call attachments.Close() on teardown. The note keeps its own text paste while the
	// dropzone accepts files and images when hovered or focused outside text fields.
	input.Input(noteDraft, input.Options{
		Label:       prop.Str("Release note"),
		Placeholder: prop.Str("Paste prose here without triggering file attachment..."),
		Size:        button.Small,
	})
	dropzone.View(attachments, dropzone.Options{
		Accept:        prop.Str("image/*,.pdf,.md,.txt"),
		MaxFiles:      func() int { return 4 },
		MaxSize:       func() int64 { return 5 << 20 },
		CompactAt:     2,
		ListPlacement: dropzone.ListInside,
		OnPickFiles:   openSystemFilePicker,
		OnUpload:      startUpload,
	})
}
