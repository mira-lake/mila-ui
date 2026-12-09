package speechbubble

import (
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AttachmentOptions configures a sent attachment card. Name is the original
// filename; Metadata is caller-localized size or availability text. Image is an
// optional decoded thumbnail. Without it, the filename selects a type glyph.
// OnOpen belongs to the host (for example, opening an image viewer or a file).
// A nil OnOpen renders a noninteractive card; Disabled preserves a supplied
// action's native disabled semantics. Unavailable marks Metadata as an error.
type AttachmentOptions struct {
	Name, Metadata string
	IconTint       theme.Tint
	Image          ui.ImageSource
	OnOpen         func()
	Disabled       bool
	Unavailable    bool
	ReduceMotion   bool
}

// Attachment renders a compact attachment with a 40-DIP preview, filename and
// supporting metadata. Place it inside Bubble.Attachments and key each occurrence
// before calling. The card fills its parent width, truncates long filenames
// visually while retaining their accessible name, and has no remove control.
// Bind its returned build-scoped element to a host Handle when focus return or
// an image viewer needs an activation origin. Loading, retries and file I/O
// remain host-owned; they may update Metadata and OnOpen without changing keys.
func Attachment(c *ui.Context, o AttachmentOptions) ui.Element {
	tok := theme.TokensOf(c)
	var card ui.Element
	if o.OnOpen != nil {
		card = ui.ButtonBase(c).Disabled(o.Disabled).DimDisabled(false).OnClick(o.OnOpen)
	} else {
		card = ui.Row(c).Role(ui.RoleGroup)
	}
	card.FillWidth().MinWidth(0).Height(66).Shrink(0).Padding(12).
		Gap(12).AlignItems(ui.Center).Radius(tok.Radius.Card).Label(o.Name).Description(o.Metadata)
	bg, border := tok.Surface.Subtle, tok.Border.Subtle
	if o.OnOpen != nil {
		tok.ConfigureFocusRing(card, false)
		if o.Disabled {
			bg, border = tok.Disabled.Surface, tok.Disabled.Border
		} else {
			card.Cursor(ui.CursorPointer)
			border = tok.Border.Control
			switch {
			case card.Pressed():
				bg, border = tok.Action.SecondaryPressed, tok.Action.SecondaryBorderPressed
			case card.Hovered():
				bg, border = tok.Action.SecondaryHover, tok.Action.SecondaryBorderHover
			}
		}
	}
	if tok.Mode == theme.AppearanceBlack {
		bg = tok.Surface.Base
	}
	card.Background(bg).Border(1, border)
	if tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Apply(card)
	}
	if !motion.Reduced(c, o.ReduceMotion) {
		card.Transition(ui.ElementTransition{Colors: true, Duration: 140 * time.Millisecond})
	}
	return card.Children(func() {
		if o.Image != nil {
			ui.Image(c, o.Image).Size(40, 40).Shrink(0).Fit(ui.Cover).Radius(tok.Radius.Control).AccessHidden(true)
		} else {
			glyph, tone, format := icons.File(), tok.Accent.Amber, ""
			switch strings.ToLower(path.Ext(o.Name)) {
			case ".pdf":
				glyph, tone, format = icons.FileText(), tok.Accent.Rose, "PDF"
			case ".doc", ".docx", ".txt", ".md", ".rtf", ".odt":
				glyph, tone = icons.FileText(), tok.Accent.Blue
			case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".heic":
				glyph, tone = icons.FileImage(), tok.Accent.Purple
			case ".json", ".csv", ".xls", ".xlsx":
				glyph, tone = icons.FileCode(), tok.Accent.Green
			case ".zip", ".tar", ".gz", ".7z":
				glyph = icons.FileArchive()
			}
			tone = tok.TintTone(tone, o.IconTint)
			ink := tone.Text
			if o.Disabled || card.IsDisabled() {
				tone.Surface = tok.Disabled.Surface
				ink = tok.Disabled.Icon
			}
			ui.Column(c).Size(40, 40).Shrink(0).Radius(tok.Radius.Control).Center().Gap(2).
				Background(tone.Surface).TextColor(ink).AccessHidden(true).Children(func() {
				ui.Icon(c, glyph).Size(16, 16)
				if format != "" {
					ui.Text(c, format).FontSize(8).FontWeight(600).LineHeight(1)
				}
			})
		}
		ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(2).Children(func() {
			nameInk, metadataInk := tok.Text.Primary, tok.Text.Muted
			if o.Unavailable {
				metadataInk = tok.Status.Danger.Text
			}
			if card.IsDisabled() {
				nameInk, metadataInk = tok.Disabled.Text, tok.Disabled.Text
			}
			ui.Text(c, o.Name).FillWidth().MinWidth(0).SingleLine().FontSize(tok.Typography.Body).
				FontWeight(500).LineHeight(1.4).TextColor(nameInk)
			if o.Metadata != "" {
				ui.Text(c, o.Metadata).FillWidth().MinWidth(0).SingleLine().
					FontSize(tok.Typography.Caption).LineHeight(1.5).TextColor(metadataInk)
			}
		})
	})
}
