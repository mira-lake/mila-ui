package speechbubble

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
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

// Options configures a message presentation. Text is literal plain text;
// Content, when supplied, builds the body instead. Metadata is caller-localized
// supporting text such as a turn number or timestamp. Actions builds independent
// native controls below the body. All slots run synchronously in this build.
// MaxWidth defaults to 640 DIPs and is constrained by the available row width.
// Message storage, clipboard policy and action effects belong to the caller.
type Options struct {
	Text, Metadata   string
	Alignment        Alignment
	MaxWidth         float32
	Content, Actions func()
	// Unframed omits the message surface and its padding for responses that
	// read directly on their host canvas. Disclosure and footer stay intact;
	// cropped content uses a plain clip without an opaque preview fade.
	// Alignment remains independent; use Start for assistant responses.
	Unframed bool
	// PreviewLines sets the complete message preview budget; zero uses six.
	// Plain text uses measured lines. Content and attachments share the same
	// typography-derived reading height. A negative value keeps everything open.
	// Trailing empty plain-text rows at the preview boundary are omitted.
	PreviewLines int
	// Expanded optionally binds disclosure to host-owned per-message state.
	// Nil retains local state under the bubble's stable key.
	Expanded *bool
	// Attachments builds native attachment controls after the body text/content.
	// It runs synchronously and folds together with the text or custom content.
	Attachments func()
	// AttachmentCount is the host's total number of attachments, including images.
	// Positive values add a localized count beside the complete-message disclosure.
	// Zero or negative values omit it; the component does not inspect slot children.
	AttachmentCount int
}

// Bubble renders a content-sized message with a quiet, rounded surface and an
// optional footer outside it. It fills the available row, leaving alignment and
// width ownership inside the component. Key each original message before calling
// Bubble; never retain its returned build-scoped element. Body selection excludes
// the metadata and actions. Custom content owns selection when fully visible.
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
	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.Local(root, "expanded", func() bool { return false })
	}
	return root.Children(func() {
		ui.Column(c).MinWidth(0).MaxWidth(width).Shrink(1).Gap(8).Children(func() {
			c.Key("body")
			body := ui.Column(c).MinWidth(0).Gap(theme.SpaceControl).TextColor(t.Text).
				FontSize(theme.FontBody).LineHeight(1.6)
			background := ui.Transparent
			if !o.Unframed {
				background = t.Surface
				edge, highlight := t.Text.Alpha(.07), ui.RGB(255, 255, 255).Alpha(.75)
				contact, lift := float32(.07), float32(.035)
				if t.Dark {
					edge, highlight = t.Text.Alpha(.09), t.Text.Alpha(.045)
					contact, lift = .24, .12
				} else {
					background = t.Background.Mix(ui.RGB(255, 255, 255), .7)
				}
				if theme.ModeOf(t) == theme.AppearanceBlack {
					background, edge = t.Background, t.Border
				} else {
					body.InsetShadow(0, 1, 0, 0, highlight).
						Shadow(0, 2, 3, -1, ui.RGBA(0, 0, 0, contact)).
						Shadow(0, 4, 10, -2, ui.RGBA(0, 0, 0, lift))
				}
				body.Padding(theme.SpaceControl, 16).Radius(22).Background(background).Border(1, edge)
				if o.Alignment == Start {
					body.Radius(22, 22, 22, 8)
				} else if o.Alignment != Center {
					body.Radius(22, 22, 8, 22)
				}
			}
			body.Children(func() {
				if o.Content != nil || o.Attachments != nil {
					messageContent(c, expanded, o, background)
				} else if o.PreviewLines < 0 {
					ui.Text(c, o.Text).MinWidth(0).Selectable()
				} else if o.Text != "" {
					lines := o.PreviewLines
					if lines == 0 {
						lines = 6
					}
					c.Key("text")
					expandabletext.Text(c, expanded, o.Text, expandabletext.Options{
						Lines: lines, FontSize: theme.FontBody, LineHeight: 1.6,
						FadeBackground: background,
						MoreLabel:      i18n.Text(c, "speechBubbleMore", nil),
						LessLabel:      i18n.Text(c, "speechBubbleLess", nil),
					})
				}
			})
			if o.Metadata != "" || o.Actions != nil {
				c.Key("footer")
				ui.Row(c).MinWidth(0).Wrap().Justify(align).AlignItems(ui.Center).
					Gap(8).GapY(theme.SpaceMicro).Children(func() {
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
