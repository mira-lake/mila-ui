package dropzone_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDropzoneRowActionButtonsHaveAdequateSpacing(t *testing.T) {
	upload := func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
		attempt.Fail("Network error", true)
		return nil
	}
	s := dropzone.NewState()
	defer s.Close()
	s.Configure(dropzone.Rules{OnUpload: upload})
	s.AddCandidates([]dropzone.Candidate{{Name: "report.pdf", Size: 2048}})

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			dropzone.View(c, s, dropzone.Options{
				Label:    "Upload",
				OnUpload: upload,
			})
		})
	}, 520, 280)
	tt.SetLocale("en")
	tt.Frame()

	var retryBtn, removeBtn ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleButton {
			continue
		}
		if info.Name == "Retry report.pdf" || info.Name == "Retry" {
			retryBtn = info
		}
		if info.Name == "Remove report.pdf" || info.Name == "Remove" {
			removeBtn = info
		}
	}
	if retryBtn.Bounds.W <= 0 || removeBtn.Bounds.W <= 0 {
		t.Fatalf("missing row action buttons: retry=%+v remove=%+v", retryBtn, removeBtn)
	}
	gap := removeBtn.Bounds.X - (retryBtn.Bounds.X + retryBtn.Bounds.W)
	if gap < float32(theme.SpaceTight) {
		t.Fatalf("adjacent dropzone action gap = %.1f, want >= %.1f so focus rings do not collide", gap, theme.SpaceTight)
	}
}
