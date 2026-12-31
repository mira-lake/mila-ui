package speechbubble

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type preview struct {
	width, full, limit, line float32
	overflow, trimmed        bool
}

// The viewport clips one natural-height column. Its children keep their
// identity throughout disclosure, but remain inert until fully visible.
func (m *message) composite(custom func()) {
	c := ui.Current()
	reduced := motion.Reduced()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Role(ui.RoleGroup)
	gate := overlay.TrackAvailability(root, nil, nil)
	root.Children(func() {
		clip := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Overflow(s.Clip))
		var content, toggle ui.Element
		clip.Children(func() {
			content = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(theme.SpaceControl))
		})
		size := content.Size()
		geometry := readers.MemoFunc(func() *preview {
			n := m.lines
			sz := size.Get()
			p := &preview{width: sz.Width, full: sz.Height}
			if n < 0 {
				return p
			}
			_ = c.Locale()
			_ = c.Zoom()
			tok := m.tokens.Get()
			font := s.Of(s.Font(tok.Typography.ReadingFont), s.FontSize(m.readingSize(tok)), s.LineHeight(theme.LineHeightBody))
			p.line = c.ShapeText("M", font, 0).Height
			p.limit = float32(n) * p.line
			p.overflow = p.full > p.limit+.5
			if p.overflow && custom == nil && !m.hasInlineTags() && m.text.Get() != "" && p.width > 0 {
				height, trimmed := measurePreview(c, m.text.Get(), font, p.width, n)
				if trimmed && height < p.limit-.5 {
					p.limit = height
					p.trimmed = true
				}
			}
			return p
		}, func(a, b *preview) bool { return *a == *b })

		anim := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut})
		type animSnap struct {
			p    preview
			open bool
			snap bool
		}
		readers.WatchAny(func() any {
			p := *geometry.Get()
			p.width = normFloat32(p.width)
			p.full = normFloat32(p.full)
			p.limit = normFloat32(p.limit)
			p.line = normFloat32(p.line)
			a := gate.Get()
			return animSnap{
				p:    p,
				open: m.expanded.Get(),
				snap: reduced.Get() || a.Disabled || a.Hidden || a.Inactive || !a.InView,
			}
		}, func(nextRaw, prevRaw any) {
			next := nextRaw.(animSnap)
			prev, hasPrev := prevRaw.(animSnap)
			h := next.p.full
			if next.p.overflow && !next.open {
				h = next.p.limit
			}
			if !hasPrev || next.snap || !next.p.overflow || prev.p != next.p {
				anim.Jump(h)
			} else if next.open != prev.open {
				anim.Set(h)
			}
		})

		cropped := ui.NewMemo(func() bool { return geometry.Get().overflow && (!m.expanded.Get() || !anim.Settled()) })
		probe := paintutil.DisabledProbe(content)
		ui.Watch(cropped.Get, func(inert, _ bool) {
			if !inert {
				return
			}
			if toggle.Valid() && content.Valid() && content.FocusWithin() {
				toggle.Focus()
			}
			mount.CancelPress(content, probe)
		})
		content.IgnoreInput(cropped.Get).AccessHidden(cropped.Get)
		if custom == nil {
			root.Label(func() string {
				if cropped.Get() {
					return m.text.Get()
				}
				return ""
			})
		}
		clip.Style(s.Dynamic(func() s.Attr {
			p := geometry.Get()
			if cropped.Get() {
				return s.Height(anim.Get())
			}
			if p.full == 0 && p.limit > 0 && !m.expanded.Get() {
				return s.MaxHeight(p.limit)
			}
			// Fully visible inline actions can paint their focus ring past
			// the last line of text. Keep previews clipped during disclosure.
			if custom == nil && m.OnInlineTagClick != nil && m.hasInlineTags() {
				return s.Overflow(s.Visible)
			}
			return s.Attr{}
		}))
		content.Children(func() {
			if custom != nil {
				readers.Untrack(custom)
			} else if m.runs != nil {
				ui.Show(func() bool { return m.hasInlineTags() }, func() {
					m.inline(cropped)
				}, func() {
					ui.Show(func() bool { return m.text.Get() != "" }, func() { ui.Text(m.text.Get).PreserveSpaces().Style(s.MinWidth(0)).Selectable() })
				})
			} else {
				ui.Show(func() bool { return m.text.Get() != "" }, func() { ui.Text(m.text.Get).PreserveSpaces().Style(s.MinWidth(0)).Selectable() })
			}
			if m.Attachments != nil {
				readers.Untrack(m.Attachments)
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
			type fadeSnap struct {
				tokStamp uint64
				fade     float32
				queued   bool
			}
			paintutil.RepaintOn(func() any {
				return fadeSnap{
					tokStamp: paintutil.TokenStamp(m.tokens.Get()),
					fade:     normFloat32(fade.Get()),
					queued:   m.queued.Get(),
				}
			}, clip)
			clip.DrawOver(func(p *ui.Painter, r ui.Rect) {
				h := fade.Peek()
				if h <= 0 {
					return
				}
				var bg s.Color
				readers.Untrack(func() { bg = m.background(paintutil.PaintTokens(m.tokens.Peek(), p.Theme())) })
				paintFadeOverlay(p, r, bg, 1, h)
			})
		}
		ui.Show(func() bool { return geometry.Get().overflow }, func() { toggle = m.disclosure() })
		ui.OnCleanup(func() {
			content = ui.Element{}
			toggle = ui.Element{}
			clip = ui.Element{}
			root = ui.Element{}
		})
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
			Style: button.Style{Size: button.Small, Variant: button.Quiet},
			Content: func() {
				ui.Text(label).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(t *theme.Tokens) s.Attr {
					return s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Label), s.FontWeight(s.Medium))
				}))
				ui.Icon(func() *ui.SVG {
					if m.expanded.Get() {
						return icons.ChevronUp()
					}
					return icons.ChevronDown()
				}).Style(s.Size(12), s.NoShrink(true)).AccessHidden(true)
			},
		}).Style(s.Height(28), s.MinHeight(28), s.Padding(2, 4), s.Gap(5), s.Justify(s.Start), theme.Style(func(t *theme.Tokens) s.Attr {
			_ = c.Zoom()
			font := s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Label), s.FontWeight(s.Medium))
			w := max(c.ShapeText(m.more(), font, 0).Width, c.ShapeText(m.less(), font, 0).Width)
			return s.Of(s.Width(w+12+5+8+4), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Shrink(1), s.TextColor(t.Text.Muted), s.Hover(s.TextColor(t.Action.OnGhost)), s.Focused(s.TextColor(t.Action.OnGhost)), s.Disabled(s.TextColor(t.Disabled.Text)))
		})).Expanded(m.expanded)
		bindProtectedClick(toggle, m.expanded.Any, func() { m.expanded.Set(!m.expanded.Peek()) })
		if m.AttachmentCount > 0 {
			ui.Text(func() string {
				return i18n.TextFor(m.locale(), "speechBubbleAttachments", map[string]any{"count": m.AttachmentCount})
			}).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.SingleLine(true), s.Ellipsis("…"), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Label), s.TextColor(t.Text.Muted))
			}))
		}
	})
	return toggle
}

func normFloat32(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return 0
	}
	return v
}
