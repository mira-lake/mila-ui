package composer

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMaterialArchiveLifetime(t *testing.T) {
	ui.TakeTurn(t)
	s := NewState()
	defer s.Close()
	tt := ui.NewTester(func() {
		Composer(s, Options{Attachments: AttachmentOptions{Enabled: prop.True}, OnSubmit: func(SubmitEvent) {}})
	}, 640, 320)
	defer tt.Close()
	tt.Frame()
	seed := func() {
		s.ed.refArchive = []refArchiveEntry{{materials: materialHistory{files: []dropzonecore.HistoryItem{{Entry: dropzonecore.Entry{Data: []byte("payload")}}}}}}
	}
	check := func(op string) {
		for _, entry := range s.ed.refArchive {
			if len(entry.materials.files) > 0 {
				t.Fatalf("%s retained file data", op)
			}
		}
	}
	seed()
	for range maxRefArchiveEntries {
		s.archiveRefsSnapshot("draft", "draft", nil, false)
	}
	check("eviction")
	seed()
	s.ClearDraft()
	check("clear")
	s.ReplaceDraft("draft")
	tt.Frame()
	seed()
	s.ed.editorHandle.Focus()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	check("submission")
	seed()
	s.Close()
	check("close")
}
