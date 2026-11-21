package codechrome

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// CopyTool builds the reading toolbar's compact action. Each caller supplies
// its payload and labels. The suffix identifies named tools in compact blocks.
func CopyTool[T comparable](c *ui.Context, source T, text func() string, idleKey, copiedKey, suffix string) (ui.Element, clipboard.Status) {
	style := button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}
	b := button.StyleButton(c, ui.ButtonBase(c), style).Size(24, 24).KeepFocus()
	status := clipboard.Bind(c, b, source, text, 2*time.Second)
	key, glyph := idleKey, icons.Copy()
	switch status {
	case clipboard.Succeeded:
		key, glyph = copiedKey, icons.Check()
	case clipboard.Failed:
		key, glyph = "copyFailed", icons.TriangleAlert()
	}
	label := i18n.Text(c, key, nil) + suffix
	b.Label(label).Tooltip(label)
	button.RenderContent(c, b, label, button.ButtonOptions{Style: style, Icon: glyph})
	return b, status
}

// CopyBufferTool exports the current normalized buffer only on activation.
func CopyBufferTool(c *ui.Context, buffer *editor.Buffer, idleKey, copiedKey string) (ui.Element, clipboard.Status) {
	source := struct {
		*editor.Buffer
		version uint64
	}{buffer, buffer.Version()}
	b, status := CopyTool(c, source, buffer.String, idleKey, copiedKey, "")
	if status == clipboard.Succeeded {
		StyleActiveTool(c, b, .1)
	}
	return b, status
}
