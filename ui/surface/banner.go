package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BannerTone selects the semantic surface, border, and ink tokens for Banner.
type BannerTone uint8

const (
	// BannerNeutral renders a quiet informational surface using neutral tokens.
	BannerNeutral BannerTone = iota
	// BannerInfo renders an informational banner using Status.Info tokens.
	BannerInfo
	// BannerWarning renders a cautionary banner using Status.Warning tokens.
	BannerWarning
	// BannerDanger renders an error or blocking banner using Status.Danger tokens.
	BannerDanger
	// BannerSuccess renders a confirmation banner using Status.Success tokens.
	BannerSuccess
)

// BannerOptions configures an inline semantic callout or status banner.
// Borderless renders a quiet icon-and-caption strip without an outer card frame
// (useful for subtle inline hints below inputs or composers). Wrap allows
// Borderless text to wrap across multiple lines instead of truncating with an
// ellipsis. Flush removes the rounded four-sided border in favor of a square
// edge-to-edge bar with a 1-DIP bottom hairline while keeping the semantic fill,
// padding, and actions. HideIcon omits both the default and custom icon without
// reserving an empty gap, preserving alert/status semantics.
// Actions optionally renders trailing inline buttons or pickers that wrap
// cleanly on narrow widths.
// Optional *Func fields override their static counterparts reactively when non-nil.
type BannerOptions struct {
	Tone         BannerTone
	ToneFunc     func() BannerTone
	Icon         *ui.SVG
	IconFunc     func() *ui.SVG
	HideIcon     bool
	HideIconFunc func() bool
	Title        string
	TitleFunc    func() string
	Message      string
	MessageFunc  func() string
	Borderless   bool
	Wrap         bool
	Flush        bool
	Actions      func()
	Role         ui.AccessRole
}

func resolveBannerPalette(tok theme.Tokens, tone BannerTone) (bg, border, iconInk, textInk s.Color, defaultIcon *ui.SVG) {
	switch tone {
	case BannerInfo:
		t := tok.Status.Info
		return t.Surface, t.Border, t.Text, t.Text, icons.Info()
	case BannerWarning:
		t := tok.Status.Warning
		return t.Surface, t.Border, t.Text, tok.Text.Primary, icons.TriangleAlert()
	case BannerDanger:
		t := tok.Status.Danger
		return t.Surface, t.Border, t.Text, t.Text, icons.AlertCircle()
	case BannerSuccess:
		t := tok.Status.Success
		return t.Surface, t.Border, t.Text, t.Text, icons.CheckCircle2()
	default:
		return tok.Surface.Raised, tok.Border.Subtle, tok.Text.Muted, tok.Text.Secondary, icons.Info()
	}
}

func resolveBannerRole(explicit ui.AccessRole, tone BannerTone) ui.AccessRole {
	if explicit != 0 {
		return explicit
	}
	if tone == BannerDanger {
		return ui.RoleAlert
	}
	return ui.RoleStatus
}

// Banner renders an inline semantic notice, warning, or error banner with an
// icon, wrapping message text, optional title, and optional trailing actions.
func Banner(o BannerOptions) ui.Element {
	readTone := func() BannerTone { return o.Tone }
	toneDyn := false
	if o.ToneFunc != nil {
		m := ui.NewMemo(o.ToneFunc)
		readTone = m.Get
		toneDyn = true
	}
	readIcon, iconDyn, initIcon := readers.Initial(o.Icon, o.IconFunc)
	readHide, hideDyn, initHide := readers.InitialBool(o.HideIcon, o.HideIconFunc)
	readTitle, titleDyn, initTitle := readers.InitialString(o.Title, o.TitleFunc)
	readMsg, msgDyn, initMsg := readers.InitialString(o.Message, o.MessageFunc)

	initTone := o.Tone
	if toneDyn {
		initTone = ui.Untrack(readTone)
	}
	initRole := resolveBannerRole(o.Role, initTone)

	glyphDyn := toneDyn || iconDyn || hideDyn
	resolveGlyph := func() *ui.SVG {
		if readHide() {
			return nil
		}
		if g := readIcon(); g != nil {
			return g
		}
		_, _, _, _, def := resolveBannerPalette(theme.Tokens{}, readTone())
		return def
	}

	if o.Borderless {
		row := ui.Row().
			Style(s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).
			Role(initRole)
		if toneDyn && o.Role == 0 {
			readers.WatchSnapshot(readTone, func(next, _ BannerTone) {
				if row.Valid() {
					row.Role(resolveBannerRole(0, next))
				}
			})
		}
		probe := attachHostProbe(row, false)
		tokens := probe.Tokens()

		row.Children(func() {
			iconColorAttr := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				tone := readTone()
				_, _, iconInk, _, _ := resolveBannerPalette(*tok, tone)
				if tone == BannerNeutral {
					iconInk = tok.Text.Muted
				}
				return s.TextColor(iconInk)
			})
			if glyphDyn {
				hasGlyph := ui.NewMemo(func() bool { return resolveGlyph() != nil })
				ui.Show(hasGlyph, func() {
					ui.Icon(resolveGlyph).
						Style(s.Size(s.Px(theme.IconMicro), s.Px(theme.IconMicro)), s.NoShrink(true), iconColorAttr).
						AccessHidden(true)
				})
			} else if !initHide {
				glyph := initIcon
				if glyph == nil {
					_, _, _, _, glyph = resolveBannerPalette(theme.Tokens{}, initTone)
				}
				if glyph != nil {
					ui.Icon(glyph).
						Style(s.Size(s.Px(theme.IconMicro), s.Px(theme.IconMicro)), s.NoShrink(true), iconColorAttr).
						AccessHidden(true)
				}
			}

			textDyn := titleDyn || msgDyn
			combineText := func(title, msg string) string {
				if title != "" && msg != "" {
					return title + " · " + msg
				}
				if title != "" {
					return title
				}
				return msg
			}
			captionStyle := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				tone := readTone()
				_, _, _, textInk, _ := resolveBannerPalette(*tok, tone)
				if tone == BannerNeutral {
					textInk = tok.Text.Muted
				}
				return s.Of(
					tok.Typography.Attr(theme.TextCaption),
					s.TextColor(textInk),
					s.MinWidth(0),
					s.Shrink(1),
				)
			})
			if textDyn {
				combined := ui.NewMemo(func() string { return combineText(readTitle(), readMsg()) })
				hasText := ui.NewMemo(func() bool { return combined.Get() != "" })
				ui.Show(hasText, func() {
					txt := ui.Text(combined).Style(captionStyle)
					if !o.Wrap {
						txt.Style(s.SingleLine(true), s.Ellipsis("…")).Tooltip(combined)
					}
				})
			} else if text := combineText(initTitle, initMsg); text != "" {
				txt := ui.Text(text).Style(captionStyle)
				if !o.Wrap {
					txt.Style(s.SingleLine(true), s.Ellipsis("…")).Tooltip(text)
				}
			}
			if o.Actions != nil {
				o.Actions()
			}
		})
		return row
	}

	row := ui.Row().
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(theme.SpaceTight),
			s.Wrap(true),
			s.Padding(theme.SpaceTight, theme.SpaceControl),
		).
		Role(initRole)
	if toneDyn && o.Role == 0 {
		readers.WatchSnapshot(readTone, func(next, _ BannerTone) {
			if row.Valid() {
				row.Role(resolveBannerRole(0, next))
			}
		})
	}
	probe := attachHostProbe(row, false)
	tokens := probe.Tokens()

	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		tone := readTone()
		bg, border, _, _, _ := resolveBannerPalette(*tok, tone)
		if o.Flush {
			if tok.Traits.FlatRestingSurfaces && tone == BannerNeutral {
				bg = tok.Surface.Canvas
			}
			return s.Of(
				s.Background(bg),
				s.Radius(0),
				s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
				s.BorderColor(tok.Border.Subtle),
			)
		}
		if tone == BannerNeutral {
			if tok.Traits.FlatRestingSurfaces {
				bg = tok.Surface.Canvas
			}
			if tok.Traits.StrokeElevation {
				border = tok.Border.Control
			}
		}
		return s.Of(
			s.Background(bg),
			s.Radius(tok.Radius.Control),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(border),
		)
	}))

	row.Children(func() {
		iconColorAttr := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			_, _, iconInk, _, _ := resolveBannerPalette(*tok, readTone())
			return s.TextColor(iconInk)
		})
		if glyphDyn {
			hasGlyph := ui.NewMemo(func() bool { return resolveGlyph() != nil })
			ui.Show(hasGlyph, func() {
				ui.Icon(resolveGlyph).
					Style(s.Size(s.Px(theme.IconSmall), s.Px(theme.IconSmall)), s.NoShrink(true), iconColorAttr).
					AccessHidden(true)
			})
		} else if !initHide {
			glyph := initIcon
			if glyph == nil {
				_, _, _, _, glyph = resolveBannerPalette(theme.Tokens{}, initTone)
			}
			if glyph != nil {
				ui.Icon(glyph).
					Style(s.Size(s.Px(theme.IconSmall), s.Px(theme.IconSmall)), s.NoShrink(true), iconColorAttr).
					AccessHidden(true)
			}
		}

		minW := float32(0)
		if o.Actions != nil {
			minW = 180
		}
		titleStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			_, _, _, textInk, _ := resolveBannerPalette(*tok, readTone())
			return s.Of(tok.Typography.Attr(theme.TextCaption), s.FontWeight(s.Semibold), s.TextColor(textInk))
		})
		msgStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			_, _, _, textInk, _ := resolveBannerPalette(*tok, readTone())
			return s.Of(tok.Typography.Attr(theme.TextCaption), s.TextColor(textInk))
		})

		renderCopy := func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(minW), s.Gap(2)).Children(func() {
				if titleDyn {
					hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
					ui.Show(hasTitle, func() {
						ui.Text(readTitle).Style(titleStyle)
					})
				} else if initTitle != "" {
					ui.Text(initTitle).Style(titleStyle)
				}
				if msgDyn {
					hasMsg := ui.NewMemo(func() bool { return readMsg() != "" })
					ui.Show(hasMsg, func() {
						ui.Text(readMsg).Style(msgStyle)
					})
				} else if initMsg != "" {
					ui.Text(initMsg).Style(msgStyle)
				}
			})
		}
		if titleDyn || msgDyn {
			hasCopy := ui.NewMemo(func() bool { return readTitle() != "" || readMsg() != "" })
			ui.Show(hasCopy, renderCopy)
		} else if initTitle != "" || initMsg != "" {
			renderCopy()
		}

		if o.Actions != nil {
			o.Actions()
		}
	})
	return row
}
