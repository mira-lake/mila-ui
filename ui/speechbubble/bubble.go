package speechbubble

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Alignment selects the horizontal position of a bubble and its footer.
type Alignment int

const (
	// End places the bubble at the trailing edge; it is the default for user messages.
	End Alignment = iota
	// Start places the bubble at the leading edge.
	Start
	// Center places the bubble in the middle of the available row.
	Center
)

// Options configures a message presentation. Text is literal, selectable text;
// Content, when supplied, builds the body instead. Metadata is caller-localized
// supporting text such as a turn number or timestamp. Actions builds independent
// native controls below the body. Both slots run synchronously in this build.
// MaxWidth defaults to 640 DIPs and is constrained by the available row width.
// Message storage, clipboard policy and action effects belong to the caller.
type Options struct {
	Text, Metadata   string
	Alignment        Alignment
	MaxWidth         float32
	Content, Actions func()
}

// Bubble renders a content-sized message with a quiet, rounded surface and an
// optional footer outside it. It fills the available row, leaving alignment and
// width ownership inside the component. Key each original message before calling
// Bubble; never retain its returned build-scoped element. Body selection excludes
// the metadata and actions. Custom content owns its own text selection semantics.
func Bubble(c *ui.Context, o Options) ui.Element {
	align := ui.End
	switch o.Alignment {
	case Start:
		align = ui.Start
	case Center:
		align = ui.Center
	}
	width := o.MaxWidth
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 640
	}
	t := c.Theme()
	root := ui.Row(c).FillWidth().MinWidth(0).Justify(align).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Column(c).MinWidth(0).MaxWidth(width).Shrink(1).Gap(theme.SpaceMicro).Children(func() {
			c.Key("body")
			body := ui.Column(c).MinWidth(0).Padding(theme.SpaceControl, 16).
				Gap(theme.SpaceControl).Radius(20).Background(t.Surface).
				Border(1, t.Border.Mix(t.Surface, .65)).TextColor(t.Text).
				FontSize(theme.FontBody).LineHeight(1.6)
			if o.Content == nil {
				body.Selectable()
			}
			body.Children(func() {
				if o.Content != nil {
					o.Content()
				} else {
					ui.Text(c, o.Text).MinWidth(0)
				}
			})
			if o.Metadata != "" || o.Actions != nil {
				c.Key("footer")
				ui.Row(c).MinWidth(0).Wrap().Justify(align).AlignItems(ui.Center).
					Gap(theme.SpaceMicro).Children(func() {
					c.Key("metadata")
					if o.Metadata != "" {
						ui.Text(c, o.Metadata).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted)
					}
					c.Key("actions")
					if o.Actions != nil {
						ui.Row(c).Wrap().MinWidth(0).Gap(theme.SpaceMicro).Children(o.Actions)
					}
				})
			}
		})
	})
}
