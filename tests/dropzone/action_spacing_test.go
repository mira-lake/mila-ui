package dropzone_test

import (
	"fmt"
	"hash/fnv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDropzoneRowActionButtonsHaveAdequateSpacing(t *testing.T) {
	upload := func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
		attempt.Fail("Network error", true)
		return nil
	}
	st := dropzone.NewState()
	defer st.Close()
	st.Configure(dropzone.Rules{OnUpload: upload})
	st.AddCandidates([]dropzone.Candidate{{Name: "report.pdf", Size: 2048}})

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:    prop.Str("Upload"),
				OnUpload: upload,
			})
		})
	}, testkit.WithSize(520, 280))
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

func TestDropzoneAdversarialSiblingItemIDsDoNotCollide(t *testing.T) {
	h := fnv.New64a()
	_, _ = h.Write([]byte("bad\x00id"))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())
	st := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "bad\x00id", Name: "first.txt", Size: 10, Status: dropzone.StatusUploaded},
		{ID: hashLookalike, Name: "second.txt", Size: 20, Status: dropzone.StatusUploaded},
	})
	defer st.Close()
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{Label: prop.Str("Upload")})
	}, testkit.WithSize(520, 300))
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove first.txt"); !ok {
		t.Fatal("missing first.txt remove button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove second.txt"); !ok {
		t.Fatal("missing second.txt remove button")
	}
}
