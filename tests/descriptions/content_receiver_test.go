package descriptions_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type contentSlotRenderer interface {
	Render()
}

type contentSlotFile struct {
	hits int
}

type contentSlotFolder struct {
	hits int
}

func (f *contentSlotFile) Render() {
	ui.Button("Open").OnClick(func() {
		f.hits++
	})
}

func (f *contentSlotFolder) Render() {
	ui.Button("Open").OnClick(func() {
		f.hits++
	})
}

func TestContentReceiver(t *testing.T) {
	file, folder := &contentSlotFile{}, &contentSlotFolder{}
	var a, b contentSlotRenderer = file, folder

	old := descriptions.DescriptionItem{
		ID:      "target",
		Label:   prop.Str("File"),
		Content: a.Render,
	}

	next := descriptions.DescriptionItem{
		ID:      "target",
		Label:   prop.Str("Folder"),
		Content: b.Render,
	}

	items := ui.NewSignalFunc(
		[]descriptions.DescriptionItem{old}, nil,
	)

	h := testkit.New(t, func() {
		descriptions.Descriptions(items, descriptions.Options{})
	}, testkit.WithSize(380, 180))

	if !h.HasText("File") {
		t.Fatal("initial row missing")
	}

	for _, key := range []string{"", "folder:2"} {
		next.ContentKey = key
		items.Set([]descriptions.DescriptionItem{next})
		h.Frame()

		if !h.HasText("Folder") || h.HasText("File") {
			t.Fatal("wrong label")
		}

		file.hits, folder.hits = 0, 0
		h.MustClick("Open")

		if file.hits != 0 || folder.hits != 1 {
			t.Errorf(
				"key=%q label=Folder file=%d folder=%d",
				key, file.hits, folder.hits,
			)
		}
	}
}
