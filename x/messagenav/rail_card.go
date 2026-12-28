package messagenav

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (p *railPreview) mountAnchor() ui.Element {
	// Invisible zero-input anchor positioned at the active/hovered tick band
	// so MyGo's native AttachTo layout computes clamped coordinates before frame 1.
	return ui.Box().
		Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Width(s.Fill),
			s.Top(p.anchorTop.Get),
			s.Height(p.anchorHeight.Get),
		).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
}

func (p *railPreview) mount(root, anchor ui.Element, tokens ui.Reader[*theme.Tokens], rtlReader ui.Reader[bool], activeID prop.Text, totalTurns prop.Int, escape func()) {
	winSize := ui.Current().Size()
	fading := func() bool { return p.phase.Get() == previewFading }
	ui.Show(func() bool { return p.phase.Get() != previewHidden }, func() {
		const edge, gap = 12, 8
		bounds := overlay.WatchAnchorLayout(root).Bounds()
		geometry := func() (float32, float32, bool) {
			sz := winSize.Get()
			rb := bounds.Get()
			return messagenavcore.PreviewGeometry(sz.Width, sz.Height, rb.X, rb.W, edge, gap)
		}
		const (
			beside = 1 << iota
			rtl
			reduced
		)
		mount.KeyedInt(func() int {
			k := 0
			if _, _, side := geometry(); side {
				k |= beside
			}
			if rtlReader.Get() {
				k |= rtl
			}
			if p.reduced.Get() {
				k |= reduced
			}
			return k
		}, func(k int) {
			side := ui.SideRight
			shift := float32(-6)
			if k&rtl != 0 {
				side = ui.SideLeft
				shift = -shift
			}
			place := ui.Placement{
				Side:       side,
				Align:      s.Center,
				Offset:     gap,
				EdgeMargin: edge,
			}
			if k&beside == 0 {
				place = ui.Placement{
					Side:       ui.SideBottom,
					Align:      s.Start,
					Offset:     0,
					EdgeMargin: edge,
				}
			}

			ui.AttachTo(anchor, place, func(tip ui.Element) {
				tip.Role(ui.RoleTooltip).
					IgnoreInput(true).
					AccessHidden(fading).
					OverlayShortcut(0, ui.KeyEscape, escape)

				paintutil.FloatingSurface(tip, tokens)
				tip.Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					width, maxHeight, _ := geometry()
					attrs := []s.Attr{
						s.Width(width),
						s.MaxHeight(maxHeight),
						s.Padding(10, 13),
						s.Gap(5),
						s.Overflow(s.Clip),
						tok.Shadow.Card.Attr(),
					}
					if k&reduced == 0 {
						enterOff := s.X(shift)
						if k&beside == 0 {
							enterOff = s.Y(-6)
						}
						attrs = append(attrs,
							ui.Animate(previewGlideTransition),
							s.Enter(s.Opacity(0), enterOff, s.Scale(0.965)),
						)
					}
					return s.Of(attrs...)
				}))
				if k&reduced == 0 {
					tip.Style(
						ui.LiveOpacity(p.fade),
						ui.LivePose(func() s.Transform {
							fade := p.fade.Get()
							if fade >= 1 {
								return s.Transform{}
							}
							t := 1 - fade
							pose := s.Transform{Scale: 1 - 0.015*t}
							switch tip.AttachedPlacement().Side {
							case ui.SideLeft:
								pose.X = 4 * t
							case ui.SideRight:
								pose.X = -4 * t
							case ui.SideTop:
								pose.Y = 4 * t
							case ui.SideBottom:
								pose.Y = -4 * t
							default:
								shiftX := float32(-4) * t
								if k&rtl != 0 {
									shiftX = -shiftX
								}
								pose.X = shiftX
							}
							return pose
						}),
					)
				}

				p.content(tokens, activeID, totalTurns)
			})
		})
	})
}

func (p *railPreview) content(tokens ui.Reader[*theme.Tokens], activeID prop.Text, totalTurns prop.Int) {
	// Preview content updates reactively on warm handoff without remounting tip.
	position := ui.NewMemo(func() string {
		e := p.entry.Get()
		total := readOptionalInt(totalTurns)
		if e.Round <= 0 || e.Round > total || e.Reverted {
			return ""
		}
		return i18n.Text("messageNavPosition", map[string]any{"round": e.Round, "total": total})
	})
	ui.Show(func() bool { return p.entry.Get().Meta != "" || position.Get() != "" }, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(6),
			s.Align(s.Center),
		).Children(func() {
			ui.Show(func() bool { return p.entry.Get().Kind == Chapter }, func() {
				ui.Box().Style(
					s.Size(s.Px(5), s.Px(5)),
					s.NoShrink(true),
					paintutil.MicroRadius(tokens),
					s.Background(func() s.Color { return tokens.Get().Action.InlineText }),
				)
			})
			ui.Show(func() bool {
				e := p.entry.Get()
				aid := prop.ReadText(activeID)
				return e.Kind != Chapter && aid != "" && e.ID == aid
			}, func() {
				ui.Box().Style(
					s.Size(s.Px(4), s.Px(4)),
					s.Radius(theme.RadiusPill),
					s.NoShrink(true),
					s.Background(func() s.Color { return tokens.Get().Selection.Mark }),
				)
			})
			ui.Text(func() string { return p.entry.Get().Meta }).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					e := p.entry.Get()
					col := tok.Text.Muted
					weight := s.Regular
					if e.Kind == Chapter {
						col = tok.Action.InlineText
						weight = s.Medium
					}
					return s.Of(s.FontSize(tok.Typography.Micro), s.FontWeight(weight), s.TextColor(col))
				}),
			)
			ui.Show(func() bool { return position.Get() != "" }, func() {
				ui.Text(position).Style(
					s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0),
					s.Shrink(0), s.MaxWidth(s.Percent(100)), paintutil.MicroCaption(tokens),
				)
			})
		})
	})

	ui.Text(func() string { return p.entry.Get().Label }).Style(
		s.FontWeight(s.Semibold),
		s.LineHeight(1.38),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MaxLines(3),
		s.Ellipsis("…"),
		paintutil.PrimaryLabel(tokens),
	)

	ui.Show(func() bool { return p.entry.Get().Detail != "" }, func() {
		ui.Text(func() string { return p.entry.Get().Detail }).Style(
			s.LineHeight(1.5),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MaxLines(6),
			s.Ellipsis("…"),
			paintutil.Caption(tokens),
		)
	})
}
