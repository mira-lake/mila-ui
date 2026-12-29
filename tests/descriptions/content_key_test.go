package descriptions_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type contentTarget struct{ hits int }

func (target *contentTarget) render() {
	ui.Button("Open").OnClick(func() { target.hits++ })
}

func TestContentKeyChangesReceiver(t *testing.T) {
	var file, folder contentTarget
	items := ui.NewSignalFunc([]descriptions.DescriptionItem{
		{ID: "target", Content: file.render, ContentKey: "file"},
	}, nil)
	h := testkit.New(t, func() {
		descriptions.Descriptions(items, descriptions.Options{})
	})
	items.Set([]descriptions.DescriptionItem{
		{ID: "target", Content: folder.render, ContentKey: "folder"},
	})
	h.Frame()
	h.MustClick("Open")
	if file.hits != 0 || folder.hits != 1 {
		t.Errorf("Open reached file %d times and folder %d times", file.hits, folder.hits)
	}
}

func TestContentRefreshKeepsMountAndFocus(t *testing.T) {
	builds := 0
	label := ui.NewSignal("Initial")
	h := testkit.New(t, func() {
		descriptions.Descriptions(func() []descriptions.DescriptionItem {
			return []descriptions.DescriptionItem{{ID: "target", Label: prop.Str(label.Get()), Content: func() {
				builds++
				ui.Button("Open")
			}}}
		}, descriptions.Options{})
	})
	h.MustFocus("Open")
	label.Set("Updated")
	h.Frame()
	if !h.HasText("Updated") {
		t.Fatal("row did not refresh")
	}
	if builds != 1 || !h.Focused("Open") {
		t.Errorf("builds=%d focused=%v", builds, h.Focused("Open"))
	}
}
