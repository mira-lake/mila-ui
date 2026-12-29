package composer

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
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

func TestHistoryByteBudget(t *testing.T) {
	s := NewState()
	defer s.Close()
	block := make([]byte, (64<<20)+1)
	for _, size := range []int{len(block), len(block) - 1} {
		s.ed.refArchive = nil
		for _, n := range []int{0, 1, size} {
			file := dropzonecore.HistoryItem{Entry: dropzonecore.Entry{Path: "test", Data: block[:n:n]}}
			s.ed.refArchive = append(s.ed.refArchive, refArchiveEntry{materials: materialHistory{files: []dropzonecore.HistoryItem{file}}})
		}
		s.trimHistoryData()
		for i, keep := range []bool{true, size == len(block), size < len(block)} {
			if (len(s.ed.refArchive[i].materials.files) > 0) != keep {
				t.Errorf("size %d entry %d want retained %t", size, i, keep)
			}
		}
	}
}

func TestHistoryRelease(t *testing.T) {
	ui.TakeTurn(t)
	files := dropzone.NewState()
	defer files.Close()
	s := NewState()
	defer s.Close()
	enabled := ui.NewSignal(true)
	tt := ui.NewTester(func() { Composer(s, Options{Attachments: AttachmentOptions{Enabled: enabled.Get, Files: files}}) }, 640, 320)
	defer tt.Close()
	tt.Frame()
	for _, op := range []string{"hidden", "clear", "replace"} {
		s.bindFileSelection(files)
		s.ed.refArchive = []refArchiveEntry{{materials: materialHistory{files: []dropzonecore.HistoryItem{{Entry: dropzonecore.Entry{Data: []byte("held")}}}}}}
		switch op {
		case "hidden":
			enabled.Set(false)
			tt.Frame()
			files.Clear()
			tt.Frame()
		case "clear":
			s.ClearAttachments(files)
		case "replace":
			s.ReplaceDraft("new")
		}
		for _, e := range s.ed.refArchive {
			if len(e.materials.files) > 0 {
				t.Errorf("%s retained bytes", op)
			}
		}
	}
}
