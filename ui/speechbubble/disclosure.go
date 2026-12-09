package speechbubble

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contentGeometry struct {
	width, height float32
	preview       textPreview
	lineFont      ui.Font
	lineHeight    float32
	lineValid     bool
	labelFont     ui.Font
	moreLabel     string
	lessLabel     string
	moreWidth     float32
	lessWidth     float32
	labelValid    bool
}

func (g *contentGeometry) measureLineHeight(font ui.Font) float32 {
	if g.lineValid && g.lineFont == font {
		return g.lineHeight
	}
	_, lh := ui.ShapeText("M", font, 0).Size()
	g.lineFont = font
	g.lineHeight = lh
	g.lineValid = true
	return lh
}

func (g *contentGeometry) measureToggleLabels(font ui.Font, more, less string) (moreWidth, lessWidth float32) {
	if g.labelValid && g.labelFont == font && g.moreLabel == more && g.lessLabel == less {
		return g.moreWidth, g.lessWidth
	}
	mw, _ := ui.ShapeText(more, font, 0).Size()
	lw, _ := ui.ShapeText(less, font, 0).Size()
	g.labelFont = font
	g.moreLabel = more
	g.lessLabel = less
	g.moreWidth = mw
	g.lessWidth = lw
	g.labelValid = true
	return mw, lw
}

// messageContent clips the combined message, including attachment controls.
// A cropped preview is inert: invisible or partially painted controls cannot
// receive pointer, keyboard or accessibility actions before expansion finishes.
func messageContent(c *ui.Context, expanded *bool, o Options, inlineTags []resolvedInlineTag, maxContentWidth float32, background ui.Color, tok *theme.Tokens) {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(4).Role(ui.RoleGroup)
	state := ui.Local(root, "geometry", func() contentGeometry { return contentGeometry{} })
	contentHandle := handlepool.Local(c, root, "content-handle")
	toggleHandle := handlepool.Local(c, root, "toggle-handle")
	root.Children(func() {
		c.Key("viewport")
		clip := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Clip()
		var content ui.Element
		allowTagInput := !c.WindowHidden()
		clip.Children(func() {
			c.Key("content")
			content = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(theme.SpaceControl).Bind(contentHandle)
			content.Children(func() {
				if o.Content != nil {
					o.Content()
				} else if len(inlineTags) > 0 {
					renderInlineTagText(c, o, inlineTags, maxContentWidth, &allowTagInput, tok)
				} else if o.Text != "" {
					ui.Text(c, o.Text).MinWidth(0).Selectable()
				}
				if o.Attachments != nil {
					c.Key("attachments")
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(o.Attachments)
				}
			})
		})
		bounds := content.LayoutBounds()
		services := c.Services()
		content.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W != bounds.W || r.H != bounds.H {
				services.Invalidate()
			}
		})
		lines := o.PreviewLines
		if lines == 0 {
			lines = 6
		}
		// Attachments have no text line count. Use the same typography's line
		// height as a shared reading-height budget for the complete message.
		font := ui.Font{Family: tok.Typography.ReadingFont, Size: readingSize(o, tok.Typography), LineHeight: theme.LineHeightBody, Lang: c.Locale()}
		lineHeight := state.measureLineHeight(font)
		limit := float32(lines) * lineHeight
		full := bounds.H
		overflow := o.PreviewLines >= 0 && full > limit+.5
		trimmed := false
		if overflow && o.Content == nil && len(inlineTags) == 0 && o.Text != "" && bounds.W > 0 {
			if end := state.preview.end(o.Text, font, bounds.W, lines); end > 0 && end < limit-.5 {
				limit, trimmed = end, true
			}
		} else {
			state.preview = textPreview{}
		}
		open := !overflow || *expanded
		target := full
		if !open {
			target = limit
		}
		height := target
		changed := state.width != bounds.W || state.height != full
		// When a host update removes disclosure, reveal the complete body
		// immediately so its actions become available with the new geometry.
		if !overflow || changed || motion.Reduced(c, o.ReduceMotion) || c.WindowHidden() || !c.WindowActive() || !root.InView() {
			clip.Jump("height", target)
		} else {
			height = clip.AnimateTo("height", target, ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut})
		}
		state.width, state.height = bounds.W, full
		if full > 0 {
			clip.Height(height)
		} else if o.PreviewLines >= 0 {
			// Until layout reports the natural height, cap the preview
			// without reserving space for a slot that may be empty.
			clip.MaxHeight(limit)
		}
		cropped := overflow && (!open || height < full-.5)
		allowTagInput = !cropped && !c.WindowHidden()
		content.IgnoreInput(cropped).AccessHidden(cropped)
		if cropped {
			root.Label(o.Text)
			// A gradient clip over native cards/images makes the WebGL builder
			// rasterize nested clip textures on the CPU as the height changes.
			// The message owns this opaque surface, so a small painted fade has
			// the same appearance without masking every descendant. Translucent
			// custom surfaces keep the hard preview clip instead of hiding them
			// behind an invented opaque background.
			bg := background
			// A trimmed text edge ends on a complete line, not a partial card.
			// Keep that line readable; fade only while travelling beyond it.
			if bg.A == 255 && (!trimmed || height > limit+.5) {
				clip.DrawOver(func(p *ui.Painter, r ui.Rect) {
					h := min(lineHeight, r.H)
					r.Y, r.H = r.Y+r.H-h, h
					p.FillGradient(r, ui.LinearGradient{From: paintutil.TransparentOf(bg), To: bg, Angle: 180}, 0)
				})
			}
			if contentHandle.FocusWithin(c) {
				toggleHandle.Focus(c)
			}
		}
		if !overflow {
			return
		}
		more, less := i18n.Text(c, "speechBubbleMore", nil), i18n.Text(c, "speechBubbleLess", nil)
		if o.Attachments != nil || o.AttachmentCount > 0 {
			more = i18n.Text(c, "speechBubbleMoreContent", nil)
		}
		label := more
		glyph := icons.ChevronDown()
		if open {
			label = less
			glyph = icons.ChevronUp()
		}
		// Keep content-sized messages at the same width across the label swap;
		// otherwise geometry changes would jump the height transition to its end.
		font.Family = tok.Typography.UIFont
		font.Size = tok.Typography.Label
		moreWidth, lessWidth := state.measureToggleLabels(font, more, less)
		c.Key("disclosure")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			c.Key("toggle")
			radius := tok.Radius.Control
			b := ui.ButtonBase(c).Shrink(0).MinWidth(max(moreWidth, lessWidth)+12+5+8).MinHeight(28).Padding(2, 4).Gap(5).
				AlignItems(ui.Center).Justify(ui.Start).Label(label).Expanded(open).Bind(toggleHandle).Cursor(ui.CursorPointer)
			tok.ConfigureFocusRing(b, false)
			ink := tok.Text.Muted
			var perimeter ui.Color
			if !b.IsDisabled() {
				if tok.Mode == theme.AppearanceBlack {
					switch {
					case b.Pressed():
						ink = tok.Text.Primary
						b.Background(tok.Surface.Base)
						perimeter = tok.Action.GhostBorderPressed
					case b.Hovered():
						ink = tok.Text.Primary
						b.Background(tok.Surface.Base)
						perimeter = tok.Action.GhostBorderHover
					case b.Focused():
						ink = tok.Text.Primary
						b.Background(tok.Surface.Base)
						perimeter = tok.Border.Control
					}
				} else {
					switch {
					case b.Pressed():
						ink = tok.Text.Primary
						b.Background(tok.Action.GhostPressed)
					case b.Hovered():
						ink = tok.Text.Primary
						b.Background(tok.Action.GhostHover)
					case b.Focused():
						ink = tok.Text.Primary
					}
				}
			}
			if perimeter.A != 0 {
				b.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Stroke(r, perimeter, radius, theme.BorderWidthBase)
				})
			}
			b.Radius(radius).Children(func() {
				ui.Text(c, label).Font(tok.Typography.UIFont).FontSize(tok.Typography.Label).TextColor(ink)
				ui.Icon(c, glyph).Size(12, 12).TextColor(ink)
			})
			b.OnClick(func() { *expanded = !*expanded })
			if o.AttachmentCount > 0 {
				c.Key("attachment-count")
				ui.Text(c, i18n.Text(c, "speechBubbleAttachments", map[string]any{"count": o.AttachmentCount})).
					MinWidth(0).MaxWidthPercent(100).SingleLine().Ellipsis("…").Font(tok.Typography.UIFont).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted)
			}
		})
	})
}
