package speechbubble

import (
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Image          ui.ImageSource
	OnOpen         func()
	Disabled       bool
	Unavailable    bool
}

// Attachment renders a compact attachment with a 40-DIP preview, filename and
// supporting metadata. Place it inside Bubble.Attachments and key each occurrence
// before calling. The card fills its parent width, truncates long filenames
// visually while retaining their accessible name, and has no remove control.
// Bind its returned build-scoped element to a host Handle when focus return or
// an image viewer needs an activation origin. Loading, retries and file I/O
// remain host-owned; they may update Metadata and OnOpen without changing keys.
func Attachment(c *ui.Context, o AttachmentOptions) ui.Element {
	t := c.Theme()
	var card ui.Element
	if o.OnOpen != nil {
		card = ui.ButtonBase(c).Disabled(o.Disabled).OnClick(o.OnOpen)
	} else {
		card = ui.Row(c).Role(ui.RoleGroup)
	}
	card.FillWidth().MinWidth(0).Height(66).Shrink(0).Padding(12).
		Gap(12).AlignItems(ui.Center).Radius(16).Label(o.Name).Description(o.Metadata)
	bg := t.Background.Mix(t.Surface, .35)
	border := t.Border.Mix(bg, .65)
	if o.OnOpen != nil && !o.Disabled {
		card.Cursor(ui.CursorPointer)
		if card.Pressed() {
			bg, border = t.SurfacePressed, t.Accent.Alpha(.4)
		} else if card.Hovered() {
			bg, border = t.SurfaceHover, t.Border
		}
	}
	if theme.ModeOf(t) == theme.AppearanceBlack {
		card.FocusRingColor(t.TextMuted)
		bg, border = t.Background, t.Border
		if o.OnOpen != nil && !o.Disabled && (card.Hovered() || card.Focused() || card.Pressed()) {
			border = t.TextMuted
		}
	}
	card.Background(bg).Border(1, border)
	if o.OnOpen != nil && o.Disabled {
		card.Opacity(.55)
	}
	if !t.Dark {
		card.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .04))
	}
	if !c.Preferences().ReduceMotion {
		card.Transition(ui.ElementTransition{Colors: true, Duration: 140 * time.Millisecond})
	}
	return card.Children(func() {
		if o.Image != nil {
			ui.Image(c, o.Image).Size(40, 40).Shrink(0).Fit(ui.Cover).Radius(6).AccessHidden(true)
		} else {
			glyph, color, format := icons.File(), t.Warning, ""
			switch strings.ToLower(path.Ext(o.Name)) {
			case ".pdf":
				glyph, color, format = icons.FileText(), t.Danger, "PDF"
			case ".doc", ".docx", ".txt", ".md", ".rtf", ".odt":
				glyph, color = icons.FileText(), t.Accent
			case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".heic":
				glyph, color = icons.FileImage(), t.Accent.Mix(t.Danger, .45)
			case ".json", ".csv", ".xls", ".xlsx":
				glyph, color = icons.FileCode(), t.Success
			case ".zip", ".tar", ".gz", ".7z":
				glyph = icons.FileArchive()
			}
			tileBg := color.Alpha(.10)
			if theme.ModeOf(t) == theme.AppearanceBlack {
				tileBg = t.Background
			}
			ui.Column(c).Size(40, 40).Shrink(0).Radius(6).Center().Gap(2).
				Background(tileBg).TextColor(color).AccessHidden(true).Children(func() {
				ui.Icon(c, glyph).Size(16, 16)
				if format != "" {
					ui.Text(c, format).FontSize(8).FontWeight(600).LineHeight(1)
				}
			})
		}
		ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, o.Name).FillWidth().MinWidth(0).SingleLine().FontSize(theme.FontBody).
				FontWeight(500).LineHeight(1.4).TextColor(t.Text)
			if o.Metadata != "" {
				color := t.TextMuted
				if o.Unavailable {
					color = t.Danger
				}
				ui.Text(c, o.Metadata).FillWidth().MinWidth(0).SingleLine().
					FontSize(theme.FontCaption).LineHeight(1.5).TextColor(color)
			}
		})
	})
}
