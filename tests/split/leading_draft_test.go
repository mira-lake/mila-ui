package split_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
)

func TestLeadingDraft(t *testing.T) {
	var value *ui.Signal[string]
	builds := 0
	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.TitleBar(split.TitleBarOptions{
			Chrome: split.ChromeWindows, Height: 48, RailWidth: 280,
			HideLeading: func() bool { return size.Get().Width < 600 },
			Leading: func() {
				builds++
				value = ui.NewSignal("")
				ui.TextInput(value).Label("Draft")
			},
		})
	}, testkit.WithSize(800, 240))
	h.MustClick("Draft")
	h.SetClipboard("draft A")
	h.Key(ui.Ctrl, ui.KeyV)
	h.Frame()
	if value.Peek() != "draft A" {
		t.Fatalf("paste=%q", value.Peek())
	}
	h.Resize(500, 240)
	h.Frame()
	if _, visible := h.AccessNamed("Draft"); visible {
		t.Fatal("hidden draft remains accessible")
	}
	h.Resize(800, 240)
	h.Frame()
	h.MustClick("Draft")
	if builds != 1 || value.Peek() != "draft A" {
		t.Fatalf("builds=%d restored=%q", builds, value.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	h.Frame()
	if value.Peek() != "" {
		t.Errorf("undo left %q", value.Peek())
	}
}
