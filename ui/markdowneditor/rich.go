package markdowneditor

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *view) richBody() {
	ui.Show(func() bool { return v.Info().HasLossyBlocks() && !v.lossyNoticeDismissed }, func() {
		surface.Banner(surface.BannerOptions{
			Tone: func() surface.BannerTone { return surface.BannerInfo }, Message: v.label("LossyNotice"), Flush: true,
			Actions: func() {
				style := button.Style{Variant: button.Neutral, Size: button.Compact}
				v.action(button.Button(v.label("SwitchToSource"), button.Options{Style: style}), func() { v.changeMode(ModeSource) })
				style.Variant = button.Quiet
				v.action(button.IconButton(v.label("DismissNotice"), icons.X(), style), func() {
					v.lossyNoticeDismissed = true
					v.publish()
				})
			},
		}).Style(s.NoShrink(true), s.Padding(theme.SpaceMicro, theme.SpaceControl))
	})
	host := ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0),
		s.Align(s.Stretch), s.Justify(s.Center), s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			if tok := v.tokens.Get(); !v.frameless() && tok.Mode == theme.AppearanceLight {
				return s.Background(tok.Surface.Raised)
			}
			return s.Attr{}
		}))
	host.Children(func() {
		col := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
			pad := s.Padding(theme.SpacePanel, theme.SpaceSection)
			if v.frameless() {
				pad = s.Padding(theme.SpaceControl, theme.SpaceGroup)
			}
			w := readers.Resolve(v.o.MaxWidth, v.o.MaxWidthFunc)
			if w == 0 {
				w = defaultReadingWidth
			}
			if w > 0 && w <= math.MaxFloat32 {
				return s.Of(pad, s.MaxWidth(w))
			}
			return pad
		}))
		col.Children(func() {
			canvas := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
			canvas.Children(func() {
				theme.WithTokens(ui.NewMemo(v.canvasTokens), func() {
					mount.Keyed(v.richConfig, v.mountRich)
				}).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))
				v.overlays(canvas)
			})
		})
		ui.Show(v.FormattingOpen, func() {
			ui.DynamicOn(func() *richtext.Document { v.revisionSignal().Get(); return v.doc }, func(doc *richtext.Document) {
				v.formatBar(host.Size(), doc)
			})
		})
	})
}

// Only native constructor options belong in this key. Colors, selection,
// text, labels and the toolbar never replace the editing surface.
type richConfig struct {
	doc                       *richtext.Document
	family, mono, placeholder string
	size                      float32
	readOnly                  bool
}

func (v *view) richConfig() richConfig {
	v.revisionSignal().Get()
	t := v.tokens.Get().Typography
	size := readers.Resolve(v.o.BodySize, v.o.BodySizeFunc)
	if !(size > 0 && size <= math.MaxFloat32) {
		size = t.ReadingSize
	}
	return richConfig{v.doc, t.ReadingFont, t.MonoFont, readers.Resolve(v.o.Placeholder, v.o.PlaceholderFunc), size, v.readOnly()}
}

func (v *view) mountRich(cfg richConfig) {
	doc := cfg.doc
	var el ui.Element
	live := func() bool {
		return el.Valid() && v.input == el && v.doc == doc && v.Mode() == ModeRich && v.available()
	}
	var pressed, hit, open bool
	var pressEpoch uint64
	el = richtext.EditorBase(doc, richtext.EditorOptions{
		Font: cfg.family, FontSize: cfg.size, LineHeight: theme.LineHeightReading, Theme: buildRichTheme(cfg.mono),
		ReadOnly: cfg.readOnly, Placeholder: cfg.placeholder,
		OnChange: func() {
			if live() && !v.readOnly() {
				v.updateSlash()
				v.changed()
			}
		},
		OnLink: func(url string) {
			if !live() || !open || pressEpoch != v.epoch {
				return
			}
			if v.o.OnLink != nil {
				v.o.OnLink(url)
			} else if ui.SafeToOpen(url) {
				v.c.OpenURL(url)
			}
		},
		OnLinkCommand: func() {
			if live() {
				v.openLink()
			}
		},
		OnCommand: func(name string) bool {
			if !live() {
				return true
			}
			if name == "link" && !v.readOnly() {
				v.openLink()
				return true
			}
			return false
		},
		OnKey: func(key ui.Key, mods ui.Modifiers) bool {
			if !live() {
				return true
			}
			if key == ui.KeyK && (mods == ui.Cmd || mods == ui.Ctrl) && !v.readOnly() {
				v.openLink()
				return true
			}
			return v.slashKey(key, mods)
		},
	}).Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).FocusRing(false).
		Label(func() string { return v.editorLabel("Label") })
	v.input = el
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			pressed = ev.Button == 0
		case ui.InputPointerUp:
			hit = ev.Button == 0 && !ev.Canceled
		case ui.InputKeyDown:
			// The native read-only client consumes Undo without editing.
			// Send this key up the normal host chain, then restore focus
			// only if the host hasn't moved it elsewhere.
			if cfg.readOnly && ev.Key == ui.KeyZ && ev.Mods&^ui.Shift == ui.Cmd && el.Focused() {
				v.body.TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
				v.c.Post(func() {
					if live() && v.body.Focused() {
						el.Focus(ui.FocusOptions{PreventScroll: true})
					}
				})
			}
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		open = false
		switch ev.Kind {
		case ui.PointerPress:
			pressEpoch = v.epoch
			pressed, hit = ev.Button == 0, false
		case ui.PointerRelease:
			open, pressed, hit = pressed && hit && ev.Button == 0, false, false
		case ui.PointerCancel:
			pressed, hit = false, false
		}
	})
}

func (v *view) edit(fn func(*richtext.Document)) {
	if !v.available() || v.readOnly() || v.Mode() != ModeRich {
		return
	}
	doc := v.doc
	before := doc.Version()
	fn(doc)
	if v.doc != doc || v.Mode() != ModeRich || !v.available() {
		return
	}
	if v.input.Valid() && !v.input.Focused() {
		v.input.Focus()
	}
	if v.doc == doc && doc.Version() != before {
		v.changed()
	}
}
