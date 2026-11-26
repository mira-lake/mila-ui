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
	// Queued presents a pending message waiting to dispatch after the active
	// turn finishes: a restrained dashed neutral frame without elevation shadow,
	// subdued secondary body ink, and a default localized queued caption when
	// Metadata is empty.
	Queued bool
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
	tok := theme.TokensFor(c.Theme())
	root := ui.Row(c).FillWidth().MinWidth(0).Justify(align).Role(ui.RoleGroup)
	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.Local(root, "expanded", func() bool { return false })
	}
	return root.Children(func() {
		ui.Column(c).MinWidth(0).MaxWidth(width).Shrink(1).Gap(8).Children(func() {
			c.Key("body")
			bodyInk := tok.Text.Primary
			if o.Queued {
				bodyInk = tok.Text.Secondary
			}
			body := ui.Column(c).MinWidth(0).Gap(theme.SpaceControl).TextColor(bodyInk).
				FontSize(theme.FontBody).LineHeight(1.6)
			background := ui.Transparent
			if !o.Unframed {
				background = tok.Surface.Raised
				border := tok.Border.Subtle
				if o.Queued {
					background = tok.Surface.Subtle
					border = tok.Border.Base
				}
				if tok.Mode == theme.AppearanceBlack {
					background = tok.Surface.Base
					border = tok.OLEDCornerSpec(false, theme.CornerBracketRest).MidBorder
				}
				body.Padding(theme.SpaceControl, 16).Radius(theme.RadiusPanel).Background(background).Border(1, border)
				if o.Queued {
					body.BorderStyle(ui.BorderDashed)
				} else if tok.Mode != theme.AppearanceBlack {
					tok.Shadow.Card.Apply(body)
				}
				if align != ui.Center {
					left, right := theme.RadiusPanel, theme.RadiusMicro
					senderOnLeft := (align == ui.Start) != (c.Direction() == ui.RightToLeft)
					if senderOnLeft {
						left, right = right, left
					}
					body.Radius(theme.RadiusPanel, theme.RadiusPanel, right, left)
				}
			}
			body.Children(func() {
				if o.Content != nil || o.Attachments != nil {
					messageContent(c, expanded, o, background, &tok)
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
			metadata := o.Metadata
			if metadata == "" && o.Queued {
				metadata = i18n.Text(c, "speechBubbleQueued", nil)
			}
			if metadata != "" || o.Actions != nil {
				c.Key("footer")
				ui.Row(c).MinWidth(0).Wrap().Justify(align).AlignItems(ui.Center).
					Gap(8).GapY(theme.SpaceMicro).Children(func() {
					c.Key("metadata")
					if metadata != "" {
						ui.Text(c, metadata).MinWidth(0).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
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
