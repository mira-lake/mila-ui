package speechbubble

import (
	"path"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AttachmentOptions configures a sent attachment card. Name is the original
// filename; Metadata is caller-localized size or availability text. Image is an
// optional live decoded thumbnail reader; without it, the filename selects a
// type glyph. OnOpen belongs to the host (for example, opening an image viewer
// or a file); a nil OnOpen renders a noninteractive card. Unavailable marks
// Metadata as an error. Disable an interactive card by chaining
// Element.Disabled on the returned element or an ancestor, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
type AttachmentOptions struct {
	// Name sets the original attachment filename shown as the primary title.
	Name prop.Text
	// Metadata sets caller-localized supporting details such as file size or availability.
	Metadata prop.Text
	// IconTint scales the semantic color concentration of the fallback file-type badge.
	IconTint theme.Tint
	// Image supplies an optional live decoded thumbnail image; nil displays a file-type glyph.
	Image func() ui.ImageSource
	// OnOpen runs when the user activates the attachment card; nil renders a noninteractive card.
	OnOpen func()
	// Unavailable marks Metadata with error styling to indicate a missing or unreadable attachment.
	Unavailable prop.Bool
}

const (
	fileGeneric = iota
	filePDF
	fileDocument
	fileImage
	fileCode
	fileArchive
)

func attachmentKind(name string) int {
	switch strings.ToLower(path.Ext(name)) {
	case ".pdf":
		return filePDF
	case ".doc", ".docx", ".txt", ".md", ".rtf", ".odt":
		return fileDocument
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".heic":
		return fileImage
	case ".json", ".csv", ".xls", ".xlsx":
		return fileCode
	case ".zip", ".tar", ".gz", ".7z":
		return fileArchive
	}
	return fileGeneric
}

func attachmentTone(kind int, tok *theme.Tokens) theme.Tone {
	switch kind {
	case filePDF:
		return tok.Accent.Rose
	case fileDocument:
		return tok.Accent.Blue
	case fileImage:
		return tok.Accent.Purple
	case fileCode:
		return tok.Accent.Green
	}
	return tok.Accent.Amber
}

var attachmentIcons = [...]func() *ui.SVG{
	fileGeneric:  icons.File,
	filePDF:      icons.FileText,
	fileDocument: icons.FileText,
	fileImage:    icons.FileImage,
	fileCode:     icons.FileCode,
	fileArchive:  icons.FileArchive,
}

// Attachment renders a sent file with a 40-DIP preview. Use the returned
// element as the focus-return target. Give each occurrence its own ui.For
// key. Loading, retries and opening the original remain host actions.
func Attachment(o AttachmentOptions) ui.Element {
	name := ui.NewMemo(func() string { return prop.ReadText(o.Name) })
	meta := ui.NewMemo(func() string { return prop.ReadText(o.Metadata) })
	tokens := theme.TokensOf()
	reduced := motion.Reduced()

	fallbackGlyph := func() {
		kind := ui.NewMemo(func() int { return attachmentKind(name.Get()) })
		ui.Column().Style(
			s.Size(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(2),
			theme.Style(func(t *theme.Tokens) s.Attr {
				tone := t.TintTone(attachmentTone(kind.Get(), t), o.IconTint)
				return s.Of(s.Radius(t.Radius.Control), s.Background(tone.Surface), s.TextColor(tone.Text), s.Disabled(s.Background(t.Disabled.Surface), s.TextColor(t.Disabled.Icon)))
			}),
		).AccessHidden(true).Children(func() {
			ui.Icon(func() *ui.SVG { return attachmentIcons[kind.Get()]() }).Style(s.Size(16))
			ui.Text("PDF").Hidden(func() bool { return kind.Get() != filePDF }).Style(s.FontSize(8), s.FontWeight(s.Semibold), s.LineHeight(1))
		})
	}

	content := func() {
		if o.Image != nil {
			ui.Show(func() bool { return o.Image() != nil }, func() {
				ui.Image(o.Image).Fit(ui.Cover).Style(s.Size(40), s.NoShrink(true), paintutil.ControlRadius(tokens)).AccessHidden(true)
			}, fallbackGlyph)
		} else {
			fallbackGlyph()
		}
		ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(name.Get).Style(
				s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Medium), s.LineHeight(1.4),
				theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(t.Typography.Body), s.TextColor(t.Text.Primary), s.Disabled(s.TextColor(t.Disabled.Text)))
				}),
			)
			ui.Text(meta.Get).Hidden(func() bool { return meta.Get() == "" }).Style(
				s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.LineHeight(1.5),
				theme.Style(func(t *theme.Tokens) s.Attr {
					ink := t.Text.Muted
					if prop.ReadBool(o.Unavailable) {
						ink = t.Status.Danger.Text
					}
					return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(ink), s.Disabled(s.TextColor(t.Disabled.Text)))
				}),
			)
		})
	}

	var card ui.Element
	if o.OnOpen != nil {
		card = button.Button(name.Get, button.Options{Style: button.Style{Variant: button.Quiet}, Content: content})
		bindProtectedClick(card, name.Any, o.OnOpen)
	} else {
		card = ui.Row().Role(ui.RoleGroup).Label(name.Get).Children(content)
	}

	tr := ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 140 * time.Millisecond}})
	return card.Description(meta.Get).DimDisabled(false).Style(
		s.Width(s.Fill), s.MinWidth(0), s.Height(66), s.NoShrink(true), s.Padding(12), s.Gap(12), s.Align(s.Center), s.BorderWidth(1),
		theme.Style(func(t *theme.Tokens) s.Attr {
			var transition s.Attr
			if !reduced.Get() {
				transition = tr
			}
			base := s.Of(
				s.Radius(t.Radius.Card),
				s.Background(t.Surface.Subtle),
				s.BorderColor(t.Border.Subtle),
				t.Shadow.LightSubtle.Attr(),
				transition,
			)
			if o.OnOpen != nil {
				return s.Of(
					t.Recipes.ButtonNeutral,
					s.Radius(t.Radius.Card),
					s.Background(t.Surface.Subtle),
					t.Shadow.LightSubtle.Attr(),
					transition,
				)
			}
			return base
		}),
	)
}

// A nil target disables activation. A changed target, focus loss or a
// temporary loss of availability invalidates both pointer and Space presses.
func bindProtectedClick(el ui.Element, target func() any, run func()) {
	gate := overlay.TrackAvailability(el, nil, nil)
	var generation uint64
	ui.Watch(el.Focused, func(now, prev bool) {
		if prev && !now {
			generation++
		}
	})
	readers.WatchChange(func() any {
		a := gate.Get()
		if a.Hidden || a.Inactive || a.Disabled || !a.InView {
			return nil
		}
		return target()
	}, func() { generation++ })
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		gen := generation
		enabled := gate.Peek().CanAct() && target() != nil
		return func() bool { return enabled && generation == gen }
	})
	el.OnClick(func() {
		if !blocked() && gate.Peek().CanAct() && target() != nil {
			run()
		}
	})
}
