package speechbubble

import (
	"path"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func attachmentGlyph(name string, tok *theme.Tokens) (*ui.SVG, theme.Tone, string) {
	glyph, tone, format := icons.File(), tok.Accent.Amber, ""
	switch strings.ToLower(path.Ext(name)) {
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
	return glyph, tone, format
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
		ui.Column().Style(
			s.Size(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(2),
			theme.Style(func(t *theme.Tokens) s.Attr {
				_, tone, _ := attachmentGlyph(name.Get(), t)
				tone = t.TintTone(tone, o.IconTint)
				return s.Of(s.Radius(t.Radius.Control), s.Background(tone.Surface), s.TextColor(tone.Text), s.Disabled(s.Background(t.Disabled.Surface), s.TextColor(t.Disabled.Icon)))
			}),
		).AccessHidden(true).Children(func() {
			ui.Icon(func() *ui.SVG { g, _, _ := attachmentGlyph(name.Get(), tokens.Get()); return g }).Style(s.Size(16))
			format := func() string { _, _, f := attachmentGlyph(name.Get(), tokens.Get()); return f }
			ui.Text(format).Hidden(func() bool { return format() == "" }).Style(s.FontSize(8), s.FontWeight(s.Semibold), s.LineHeight(1))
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
		bindProtectedClick(card, nil, o.OnOpen)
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

// bindProtectedClick rejects clicks from mid-press disable, secondary-button
// hijack, focus loss during a pointer hold, or hidden windows without claiming
// the host's own InputObserver or Disabled slot.
func bindProtectedClick(el ui.Element, available func() bool, run func()) {
	if !el.Valid() || run == nil {
		return
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	sentinel := paintutil.DisabledProbe(el)
	alive := true

	var (
		primaryDown    bool
		releaseEnabled bool
		blockClick     bool
	)
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if !alive || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			releaseEnabled = false
			blockClick = false
		case ui.InputPointerUp:
			releaseEnabled = !ev.Canceled
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				primaryDown = true
				releaseEnabled = false
				blockClick = false
			} else {
				primaryDown = false
			}
		case ui.PointerCancel:
			primaryDown = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryDown
			primaryDown = false
			r := el.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			blocked := !wasPrimary || (inBox && ((obsMounted && !releaseEnabled) || paintutil.DisabledNow(el, sentinel)))
			if blocked && inBox {
				blockClick = true
				c.Post(func() {
					if alive {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
			releaseEnabled = false
		}
	})
	el.OnFocusLeave(func() {
		primaryDown = false
	})
	el.OnKey(func(ui.KeyEvent) bool {
		blockClick = false
		return false
	})
	el.OnClick(func() {
		if blockClick {
			blockClick = false
			return
		}
		if !alive || hidden.Peek() {
			return
		}
		if available != nil && !available() {
			return
		}
		run()
	})
	ui.OnCleanup(func() {
		alive = false
		sentinel = ui.Element{}
		el = ui.Element{}
	})
}
