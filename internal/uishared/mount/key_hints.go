package mount

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// KeyHint describes one keyboard shortcut hint rendered by MountKeyHints.
type KeyHint struct {
	// Keys lists the keycap glyphs or names shown before the caption.
	Keys []string
	// Caption is the static text displayed beside Keys when CaptionText is nil.
	Caption string
	// CaptionText optionally supplies a reactive or localized caption string.
	CaptionText prop.Text
}

// MountKeyHints mounts a wrapping keyboard shortcut hint row styled from the
// active theme tokens. Each hint renders compact token-styled keycaps paired
// with a muted caption and an accessible group label combining both.
func MountKeyHints(c *ui.Context, hints []KeyHint) ui.Element {
	if c == nil {
		c = ui.Current()
	}
	tokens := theme.TokensOf()
	capStyle := theme.Style(func(tok *theme.Tokens) s.Attr {
		bg := tok.Surface.Subtle
		border := tok.Border.Base
		if tok.Traits.FlatRestingSurfaces {
			bg = tok.Surface.Canvas
			border = tok.Border.Control
		}
		return s.Of(
			s.Font(tok.Typography.MonoFont),
			s.FontSize(tok.Typography.Micro),
			s.FontWeight(s.Medium),
			s.TextColor(tok.Text.Muted),
			s.Background(bg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(border),
			s.Radius(tok.Radius.Micro),
		)
	})

	row := ui.Row().Style(
		s.NoShrink(true),
		s.MinWidth(0),
		s.GapX(14),
		s.GapY(4),
		s.Align(s.Center),
		s.Wrap(true),
	)
	row.Children(func() {
		for _, item := range hints {
			if len(item.Keys) == 0 && item.Caption == "" && item.CaptionText == nil {
				continue
			}
			keys := append([]string(nil), item.Keys...)
			joinedKeys := strings.Join(keys, " ")
			staticCaption := item.Caption
			captionFn := item.CaptionText

			group := ui.Row().
				Style(s.MaxWidth(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(5), s.Align(s.Center)).
				Role(ui.RoleGroup)
			if captionFn != nil {
				group.Label(func() string {
					capText := captionFn()
					if joinedKeys == "" {
						return capText
					}
					if capText == "" {
						return joinedKeys
					}
					return joinedKeys + " " + capText
				})
			} else {
				full := staticCaption
				if joinedKeys != "" && staticCaption != "" {
					full = joinedKeys + " " + staticCaption
				} else if joinedKeys != "" {
					full = joinedKeys
				}
				group.Label(full)
			}

			group.Children(func() {
				for _, k := range keys {
					if k == "" {
						continue
					}
					ui.Text(k).
						Style(
							s.MinWidth(18),
							s.Padding(1, 5),
							s.TextAlign(s.Center),
							s.SingleLine(true),
							capStyle,
						).
						AccessHidden(true)
				}
				if captionFn != nil {
					ui.Text(captionFn).
						Style(
							s.MinWidth(0),
							paintutil.CaptionSize(tokens),
							paintutil.MutedText(tokens),
							s.SingleLine(true),
							s.Ellipsis("…"),
						).
						AccessHidden(true)
				} else if staticCaption != "" {
					ui.Text(staticCaption).
						Style(
							s.MinWidth(0),
							paintutil.CaptionSize(tokens),
							paintutil.MutedText(tokens),
							s.SingleLine(true),
							s.Ellipsis("…"),
						).
						AccessHidden(true)
				}
			})
		}
	})
	return row
}
