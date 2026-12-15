package dropzoneexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	dropzoneexamples "github.com/mira-lake/mila-ui/examples/dropzone"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileDropzoneExamplesSmoke(t *testing.T) {
	t.Run("FileDropzone-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		attachments := dropzone.NewState()
		defer attachments.Close()
		uploaded := 0
		removed := ""
		pick := func(dropzone.PickerRequest) {
			attachments.AddCandidates([]dropzone.Candidate{
				{Name: "brief.pdf", MIMEType: "application/pdf", Data: []byte("pdf-data")},
			})
		}
		startUpload := func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
			uploaded++
			attempt.Complete()
			return nil
		}
		detach := func(it dropzone.Item) { removed = it.Name }

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(560), style.Padding(theme.SpaceGroup)).Children(func() {
				dropzoneexamples.FileDropzone01(attachments, pick, startUpload, detach)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Add files"); err != nil {
			t.Fatalf("click Add files: %v", err)
		}
		if attachments.Len() != 1 || uploaded != 1 {
			t.Fatalf("len=%d uploaded=%d, want 1 and 1", attachments.Len(), uploaded)
		}
		if err := tt.Click("Remove brief.pdf"); err != nil {
			t.Fatalf("click Remove brief.pdf: %v", err)
		}
		if attachments.Len() != 0 || removed != "brief.pdf" {
			t.Fatalf("len=%d removed=%q", attachments.Len(), removed)
		}
	})

	t.Run("FileDropzone-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		attachments := dropzone.NewState()
		defer attachments.Close()
		noteDraft := ui.NewSignal("")
		pick := func(dropzone.PickerRequest) {
			attachments.AddCandidates([]dropzone.Candidate{
				{Name: "notes.md", MIMEType: "text/markdown", Data: []byte("# Notes")},
			})
		}
		startUpload := func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
			attempt.Complete()
			return nil
		}

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(560), style.Gap(12), style.Padding(theme.SpaceGroup)).Children(func() {
				dropzoneexamples.FileDropzone02(attachments, noteDraft, pick, startUpload)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Release note"); err != nil {
			t.Fatalf("click Release note: %v", err)
		}
		tt.Type("Ship summary")
		if noteDraft.Peek() != "Ship summary" {
			t.Fatalf("noteDraft = %q, want Ship summary", noteDraft.Peek())
		}
		if err := tt.Click("Add files"); err != nil {
			t.Fatalf("click Add files: %v", err)
		}
		if attachments.Len() != 1 {
			t.Fatalf("attachments len = %d, want 1", attachments.Len())
		}
	})
}
