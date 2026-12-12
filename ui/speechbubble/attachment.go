package speechbubble

import (
	"path"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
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
	// Func fields override their static values. ImageFunc supplies the
	// current thumbnail. The host owns decoding and source lifetime.
	NameFunc     func() string
	MetadataFunc func() string
	IconTintFunc func() theme.Tint
	ImageFunc    func() ui.ImageSource
	// OnOpenFunc can revoke or replace the opener without replacing the card.
	OnOpenFunc       func() func()
	DisabledFunc     func() bool
	UnavailableFunc  func() bool
	ReduceMotionFunc func() bool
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
	name := ui.NewMemo(func() string { return readers.Resolve(o.Name, o.NameFunc) })
	meta := ui.NewMemo(func() string { return readers.Resolve(o.Metadata, o.MetadataFunc) })
	open := func() func() { return readers.Resolve(o.OnOpen, o.OnOpenFunc) }
	disabled := func() bool { return readers.Resolve(o.Disabled, o.DisabledFunc) || open() == nil }
	reduced := motion.Reduced(func() bool { return readers.Resolve(o.ReduceMotion, o.ReduceMotionFunc) })
	var card ui.Element
	content := func() {
		image := ui.NewMemoFunc(func() ui.ImageSource { return readers.Resolve(o.Image, o.ImageFunc) }, nil)
		ui.Show(func() bool { return image.Get() != nil }, func() {
			ui.Image(image.Get).Fit(ui.Cover).Style(s.Size(40), s.NoShrink(true), theme.Style(func(t *theme.Tokens) s.Attr { return s.Radius(t.Radius.Control) })).AccessHidden(true)
		}, func() {
			tok := theme.TokensOf()
			ui.Column().Style(s.Size(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(2), theme.Style(func(t *theme.Tokens) s.Attr {
				_, tone, _ := attachmentGlyph(name.Get(), t)
				tone = t.TintTone(tone, readers.Resolve(o.IconTint, o.IconTintFunc))
				return s.Of(s.Radius(t.Radius.Control), s.Background(tone.Surface), s.TextColor(tone.Text), s.Disabled(s.Background(t.Disabled.Surface), s.TextColor(t.Disabled.Icon)))
			})).AccessHidden(true).Children(func() {
				ui.Icon(func() *ui.SVG { g, _, _ := attachmentGlyph(name.Get(), tok.Get()); return g }).Style(s.Size(16))
				format := func() string { _, _, f := attachmentGlyph(name.Get(), tok.Get()); return f }
				ui.Text(format).Hidden(func() bool { return format() == "" }).Style(s.FontSize(8), s.FontWeight(s.Semibold), s.LineHeight(1))
			})
		})
		ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(name.Get).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Medium), s.LineHeight(1.4), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(t.Typography.Body), s.TextColor(t.Text.Primary), s.Disabled(s.TextColor(t.Disabled.Text)))
			}))
			ui.Text(meta.Get).Hidden(func() bool { return meta.Get() == "" }).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.LineHeight(1.5), theme.Style(func(t *theme.Tokens) s.Attr {
				ink := t.Text.Muted
				if readers.Resolve(o.Unavailable, o.UnavailableFunc) {
					ink = t.Status.Danger.Text
				}
				return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(ink), s.Disabled(s.TextColor(t.Disabled.Text)))
			}))
		})
	}
	if o.OnOpen != nil || o.OnOpenFunc != nil {
		build := func() {
			card = button.Button(name.Get, button.Options{Style: button.Style{Variant: button.Quiet, ReduceMotionFunc: reduced.Get}, Content: content})
			if o.OnOpenFunc != nil {
				ui.Watch(func() bool { return open() != nil }, func(interactive, _ bool) {
					if interactive {
						card.Role(ui.RoleButton)
					} else {
						card.Role(ui.RoleGroup)
					}
				})
			}
			bindClick(card, func() bool { return !ui.Untrack(disabled) }, func() {
				if fn := open(); fn != nil {
					fn()
				}
			})
		}
		if o.Disabled || o.DisabledFunc != nil || o.OnOpenFunc != nil {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Disabled(disabled).DimDisabled(false).Children(build)
		} else {
			build()
		}
	} else {
		card = ui.Row().Role(ui.RoleGroup).Label(name.Get).Children(content)
	}
	tr := ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 140 * time.Millisecond}})
	return card.Description(meta.Get).DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(66), s.NoShrink(true), s.Padding(12), s.Gap(12), s.Align(s.Center), s.BorderWidth(1), theme.Style(func(t *theme.Tokens) s.Attr {
		bg, edge := t.Surface.Subtle, t.Border.Subtle
		var shadow, states, transition s.Attr
		if !reduced.Get() {
			transition = tr
		}
		if t.Mode == theme.AppearanceLight {
			shadow = t.Shadow.Subtle.Attr()
		}
		if open() != nil {
			edge = t.Border.Control
			hover, pressed, off := t.Action.SecondaryHover, t.Action.SecondaryPressed, t.Disabled.Surface
			if t.Traits.FlatRestingSurfaces {
				hover, pressed, off = t.Surface.Base, t.Surface.Base, t.Surface.Base
			}
			states = s.Of(s.Hover(s.Background(hover), s.BorderColor(t.Action.SecondaryBorderHover)), s.Pressed(s.Background(pressed), s.BorderColor(t.Action.SecondaryBorderPressed)), s.Disabled(s.Background(off), s.BorderColor(t.Disabled.Border)))
		}
		if t.Traits.FlatRestingSurfaces {
			bg = t.Surface.Base
		}
		return s.Of(s.Radius(t.Radius.Card), s.Background(bg), s.BorderColor(edge), shadow, states, transition)
	}))
}

// bindClick rejects a release captured by a different button or delivered
// after focus loss. Keyboard and accessibility activation need no press.
func bindClick(el ui.Element, available func() bool, run func()) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var probe ui.Element
	el.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(1), s.Disabled(s.Skew(45, 45))).AccessHidden(true).IgnoreInput(true)
	})
	enabled := func() bool {
		if !probe.Valid() || hidden.Peek() || !available() {
			return false
		}
		_, _, ok := probe.WindowToLocal(0, 0)
		return ok
	}
	var down, blocked bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			down = ev.Button == 0 && enabled()
			blocked = false
		case ui.PointerCancel:
			down = false
		case ui.PointerRelease:
			if ev.Button == 0 {
				blocked = !down || !enabled()
				down = false
				if blocked {
					c.Post(func() { blocked = false })
				}
			}
		}
	})
	el.OnFocus(func(in bool) {
		if !in {
			down = false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool { blocked = false; return false })
	el.OnClick(func() {
		if !blocked && enabled() {
			run()
		}
	})
}
