package speechbubble

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The viewport clips one natural-height column. Its children keep their
// identity throughout disclosure, but remain inert until fully visible.
func (m *message) composite(custom func()) {
	c := ui.Current()
	hidden, active := c.WindowHidden(), c.WindowActive()
	reduced := motion.Reduced(func() bool { return readers.Resolve(m.ReduceMotion, m.ReduceMotionFunc) })
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Role(ui.RoleGroup)
	visible := root.InView(ui.InViewOptions{})
	root.Children(func() {
		clip := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Overflow(s.Clip))
		var content, toggle ui.Element
		clip.Children(func() {
			content = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(theme.SpaceControl))
		})
		size := content.Size()
		geometry := ui.NewMemoFunc(func() *preview {
			n := m.lines.Get()
			sz := size.Get()
			p := &preview{width: sz.Width, full: sz.Height}
			if n < 0 {
				return p
			}
			_ = c.Locale()
			_ = c.Zoom()
			font := s.Of(s.Font(m.tokens.Get().Typography.ReadingFont), s.FontSize(m.readingSize()), s.LineHeight(theme.LineHeightBody))
			p.line = c.ShapeText("M", font, 0).Height
			p.limit = float32(n) * p.line
			p.overflow = p.full > p.limit+.5
			if p.overflow && custom == nil && len(m.runs.Get().keys) == 0 && m.text.Get() != "" && p.width > 0 {
				p.trim(c, m.text.Get(), font, n)
			}
			return p
		}, func(a, b *preview) bool { return *a == *b })
		anim := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut})
		type target struct {
			p          preview
			open, snap bool
		}
		readers.WatchSnapshot(func() target {
			return target{*geometry.Get(), m.expanded.Get(), reduced.Get() || hidden.Get() || !active.Get() || !visible.Get()}
		}, func(next, prev target) {
			p := next.p
			h := p.full
			if p.overflow && !next.open {
				h = p.limit
			}
			if next.snap || !p.overflow || prev.p != p {
				anim.Jump(h)
			} else if next.open != prev.open {
				anim.Set(h)
			}
		})
		cropped := ui.NewMemo(func() bool { return geometry.Get().overflow && (!m.expanded.Get() || !anim.Settled()) })
		ui.Watch(cropped.Get, func(inert, _ bool) {
			if inert && toggle.Valid() && content.FocusWithin() {
				toggle.Focus()
			}
		})
		content.IgnoreInput(cropped.Get).AccessHidden(cropped.Get)
		root.Label(func() string {
			if cropped.Get() {
				return m.text.Get()
			}
			return ""
		})
		clip.Style(s.Dynamic(func() s.Attr {
			p := geometry.Get()
			if cropped.Get() {
				return s.Height(anim.Get())
			}
			if p.full == 0 && p.limit > 0 && !m.expanded.Get() {
				return s.MaxHeight(p.limit)
			}
			return s.Attr{}
		}))
		content.Children(func() {
			if custom != nil {
				readers.Untrack(custom)
			} else {
				ui.Show(func() bool { return len(m.runs.Get().keys) > 0 }, func() {
					m.inline(cropped)
				}, func() {
					ui.Show(func() bool { return m.text.Get() != "" }, func() { ui.Text(m.text.Get).PreserveSpaces().Style(s.MinWidth(0)).Selectable() })
				})
			}
			if m.Attachments != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
					readers.Untrack(m.Attachments)
				})
			}
		})
		if !m.Unframed {
			// Paint only the bottom line. A trimmed preview already ends on a
			// complete line, so keep it clear until the viewport moves past it.
			fade := ui.NewMemo(func() float32 {
				p := geometry.Get()
				if !cropped.Get() || p.trimmed && anim.Get() <= p.limit+.5 {
					return 0
				}
				return p.line
			})
			ui.Effect(func() { _ = fade.Get(); _ = m.queued.Get(); clip.Repaint() })
			clip.DrawOver(func(p *ui.Painter, r ui.Rect) {
				h := min(fade.Peek(), r.H)
				if h <= 0 {
					return
				}
				var bg s.Color
				readers.Untrack(func() { bg = m.background(theme.TokensPtrFor(p.Theme())) })
				if bg.A != 255 {
					return
				}
				r.Y, r.H = r.Y+r.H-h, h
				p.FillGradient(r, ui.LinearGradient{From: paintutil.TransparentOf(bg), To: bg, Angle: 180}, 0)
			})
		}
		ui.Show(func() bool { return geometry.Get().overflow }, func() { toggle = m.disclosure() })
	})
}

func (m *message) disclosure() ui.Element {
	c := ui.Current()
	var toggle ui.Element
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8)).Children(func() {
		label := func() string {
			if m.expanded.Get() {
				return m.less()
			}
			return m.more()
		}
		toggle = button.Button(label, button.Options{
			Style: button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: m.ReduceMotion, ReduceMotionFunc: m.ReduceMotionFunc},
			Content: func() {
				ui.Text(label).Style(theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Label), s.FontWeight(s.Medium))
				}))
				ui.Icon(func() *ui.SVG {
					if m.expanded.Get() {
						return icons.ChevronUp()
					}
					return icons.ChevronDown()
				}).Style(s.Size(12)).AccessHidden(true)
			},
		}).Style(s.Height(28), s.MinHeight(28), s.Padding(2, 4), s.Gap(5), s.Justify(s.Start), theme.Style(func(t *theme.Tokens) s.Attr {
			_ = c.Zoom()
			font := s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Label), s.FontWeight(s.Medium))
			w := max(c.ShapeText(m.more(), font, 0).Width, c.ShapeText(m.less(), font, 0).Width)
			return s.Of(s.MinWidth(w+12+5+8+4), s.TextColor(t.Text.Muted), s.Hover(s.TextColor(t.Action.OnGhost)), s.Focused(s.TextColor(t.Action.OnGhost)), s.Disabled(s.TextColor(t.Disabled.Text)))
		})).Expanded(m.expanded)
		bindClick(toggle, func() bool { return true }, func() { m.expanded.Set(!m.expanded.Peek()) })
		if m.AttachmentCountFunc != nil || m.AttachmentCount > 0 {
			count := ui.NewMemo(m.count)
			ui.Show(func() bool { return count.Get() > 0 }, func() {
				ui.Text(func() string {
					return i18n.TextFor(m.locale(), "speechBubbleAttachments", map[string]any{"count": count.Get()})
				}).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Label), s.TextColor(t.Text.Muted))
				}))
			})
		}
	})
	return toggle
}
