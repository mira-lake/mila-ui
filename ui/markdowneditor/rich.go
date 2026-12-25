package markdowneditor

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *view) richBody() {
	ui.Show(func() bool { return v.Info().HasLossyBlocks() && !v.lossyNoticeDismissed }, func() {
		surface.Banner(surface.BannerOptions{
			Tone: func() surface.BannerTone { return surface.BannerInfo }, Message: v.label("LossyNotice"), Flush: true,
			Actions: func() {
				style := button.Style{Variant: button.Neutral, Size: button.Compact}
				bindAction(v, button.Button(v.label("SwitchToSource"), button.Options{Style: style}), func() { v.changeMode(ModeSource) })
				style.Variant = button.Quiet
				bindAction(v, button.IconButton(v.label("DismissNotice"), icons.X(), style), func() {
					v.lossyNoticeDismissed = true
					v.publish()
				})
			},
		}).Style(s.NoShrink(true), s.Padding(theme.SpaceMicro, theme.SpaceControl))
	})
	host := ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0),
		s.Align(s.Stretch), s.Justify(s.Center), s.Overflow(s.Clip))
	if !v.o.Frameless {
		host.Style(s.Background(func() s.Color {
			return v.tokens.Get().Surface.Card
		}))
	}
	pad := s.Padding(theme.SpacePanel, theme.SpaceSection)
	if v.o.Frameless {
		pad = s.Padding(theme.SpaceControl, theme.SpaceGroup)
	}
	colStyle := pad
	maxW := v.o.MaxWidth
	if maxW == 0 {
		maxW = defaultReadingWidth
	}
	if maxW > 0 && maxW <= math.MaxFloat32 {
		colStyle = s.Of(pad, s.MaxWidth(maxW))
	}
	host.Children(func() {
		col := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip), colStyle)
		col.Children(func() {
			canvas := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
			canvas.Children(func() {
				theme.WithTokens(readers.MemoFunc(func() *theme.Tokens { return v.canvasTokens() }, func(a, b *theme.Tokens) bool { return a == b }), func() {
					mount.KeyedString(func() string {
						v.revisionSignal().Get()
						t := v.tokens.Get().Typography
						size := uimath.FinitePositiveOr(v.o.BodySize, t.ReadingSize)
						return richKey(v.generation, t.ReadingFont, t.MonoFont, prop.ReadText(v.o.Placeholder), size, v.readOnly())
					}, func(_ string) {
						var cfg richConfig
						readers.Untrack(func() { cfg = v.readRichConfig() })
						v.mountRich(cfg)
					})
				}).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))
				v.overlays(canvas)
			})
		})
		ui.Show(func() bool { return v.FormattingOpen() }, func() {
			mount.KeyedAny(func() any { v.revisionSignal().Get(); return v.doc }, func(raw any) {
				doc, _ := raw.(*richtext.Document)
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

func richKey(gen uint64, family, mono, placeholder string, size float32, readOnly bool) string {
	var b strings.Builder
	b.Grow(len(family) + len(mono) + len(placeholder) + 32)
	b.WriteString(strconv.FormatUint(gen, 16))
	b.WriteByte(':')
	b.WriteString(strconv.FormatUint(uint64(math.Float32bits(size)), 16))
	b.WriteByte(':')
	if readOnly {
		b.WriteByte('1')
	} else {
		b.WriteByte('0')
	}
	for _, part := range [3]string{family, mono, placeholder} {
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(len(part)))
		b.WriteByte(':')
		b.WriteString(part)
	}
	return b.String()
}

func (v *view) readRichConfig() richConfig {
	t := v.tokens.Get().Typography
	size := uimath.FinitePositiveOr(v.o.BodySize, t.ReadingSize)
	return richConfig{
		doc:         v.doc,
		family:      t.ReadingFont,
		mono:        t.MonoFont,
		placeholder: prop.ReadText(v.o.Placeholder),
		size:        size,
		readOnly:    v.readOnly(),
	}
}

func (v *view) mountRich(cfg richConfig) {
	doc := cfg.doc
	var el ui.Element
	live := func() bool {
		return el.Valid() && v.input == el && v.doc == doc && v.Mode() == ModeRich && v.available()
	}
	var pressed, hit, open bool
	mark := v.richComposition()
	var marking bool
	var beforeMark int
	clearMark := func() {
		if v.State.view == v && v.input == el && mark.Peek() {
			mark.Set(false)
		}
	}
	var pressEpoch uint64
	el = richtext.EditorBase(doc, richtext.EditorOptions{
		Font: cfg.family, FontSize: cfg.size, LineHeight: theme.LineHeightReading, Theme: buildRichTheme(cfg.mono),
		ReadOnly: cfg.readOnly, Placeholder: cfg.placeholder,
		OnChange: func() {
			if live() && !v.readOnlyPeek() {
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
				if ctx := v.ctx(); ctx != nil {
					ctx.OpenURL(url)
				}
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
			if name == "link" && !v.readOnlyPeek() {
				v.openLink()
				return true
			}
			return false
		},
		OnKey: func(key ui.Key, mods ui.Modifiers) bool {
			if !live() {
				return true
			}
			if key == ui.KeyK && (mods == ui.Cmd || mods == ui.Ctrl) && !v.readOnlyPeek() {
				v.openLink()
				return true
			}
			return v.slashKey(key, mods)
		},
	}).Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).FocusRing(false).
		Label(func() string { return v.editorLabel("Label") })
	v.input = el
	clearMark()
	// A mark can replace a selection in the same input event. Once the
	// event settles, any further document or selection change ends that
	// mark, including native client commands that bypass ObserveInput.
	readers.WatchFunc(func() bool {
		active := mark.Get()
		if active {
			doc.Selection()
		}
		return active
	}, func(active, prev bool) {
		// Only a deletion can be the start of a composition over a
		// selection. A native client can also commit text before the
		// next frame, without an intervening input event.
		if active && prev && (!marking || doc.Text().Len() >= beforeMark) {
			clearMark()
		}
	}, nil)
	ui.OnCleanup(func() {
		clearMark()
		if v.input == el {
			v.input = ui.Element{}
		}
		el = ui.Element{}
		doc = nil
	})
	el.OnFocusLeave(clearMark)
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			if ev.Kind == ui.InputCompose && ev.Text != "" && !cfg.readOnly && el.Focused() && live() {
				beforeMark = doc.Text().Len()
				if !marking {
					marking = true
					ui.Current().Post(func() { marking = false })
				}
				mark.Set(true)
			} else {
				clearMark()
			}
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
				if ctx := v.ctx(); ctx != nil {
					ctx.Post(func() {
						if live() && v.body.Focused() {
							el.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
				}
			}
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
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
	if !v.available() || v.readOnlyPeek() || v.Mode() != ModeRich {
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
