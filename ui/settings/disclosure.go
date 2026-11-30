package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type disclosureLocal struct {
	fallbackOpen bool
}

func renderDisclosureRow(c *ui.Context, surface SectionSurface, nested bool, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	pv, phStart, phEnd := rowPadding(surface, nested)
	rtl := c.Direction() == ui.RightToLeft

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	disabled, sampleDisabled := effectiveDisabled(c, root, o.Disabled)
	snap := disabled || motion.Reduced(c, o.ReduceMotion) || !canAnimate(c, root)
	local := ui.Local(root, "settings-disclosure", func() disclosureLocal { return disclosureLocal{} })
	triggerHandle := handlepool.Local(c, root, "triggerHandle-handle")
	if expanded == nil {
		expanded = &local.fallbackOpen
	}

	return root.Children(func() {
		header := ui.Column(c.Key("header")).FillWidth().MinWidth(0).Gap(0).Draw(sampleDisabled)
		if !disabled && surface == SurfaceGrouped && !black && header.Hovered() {
			header.Background(tok.Surface.Hover)
		}
		if !nested {
			drawModifiedGutter(c, header, &tok, surface, o.Modified, disabled)
		}
		rowActive := !disabled && (header.Hovered() || header.FocusWithin())

		renderTrailingMeta := func(hidden bool, chevronProgress float32) {
			right := ui.Row(c.Key("right")).Shrink(0).Gap(8).AlignItems(ui.Center)
			if hidden {
				right.Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
			}
			right.Children(func() {
				if o.Summary != "" {
					sumInk := tok.Text.Tertiary
					if disabled {
						sumInk = tok.Disabled.Text
					} else if o.Modified {
						sumInk = tok.Selection.Text
					}
					sum := ui.Text(c, o.Summary).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").
						TextColor(sumInk).MaxWidth(96).MinWidth(0).SingleLine().Ellipsis("…")
					if !hidden {
						sum.Tooltip(o.Summary)
					} else {
						sum.HitTest(passThroughHitTest)
					}
				}
				chevron, rotation := icons.ChevronRight(), 90*chevronProgress
				if rtl {
					chevron, rotation = icons.ChevronLeft(), -90*chevronProgress
				}
				chevInk := tok.Text.Muted
				if disabled {
					chevInk = tok.Disabled.Icon
				} else if rowActive {
					chevInk = tok.Text.Secondary
				}
				ic := ui.Icon(c.Key("chevron"), chevron).Size(14, 14).Shrink(0).
					TextColor(chevInk).Rotate(rotation).AccessHidden(true)
				if hidden {
					ic.HitTest(passThroughHitTest)
				}
			})
		}

		var progress float32
		header.Children(func() {
			// Primary flow child: CollapsibleBase.Trigger owns full-row sizing,
			// click/hover/focus ring, and comes FIRST in keyboard Tab order.
			parts := ui.CollapsibleBase(c.Key("trigger"), expanded)
			progress = parts.Progress()
			if snap {
				target := float32(0)
				if *expanded {
					target = 1
				}
				// CollapsibleBase drives Progress on the trigger's "open" channel.
				progress = parts.Trigger.Jump("open", target)
			}
			trigger := parts.Trigger.Bind(triggerHandle).
				FillWidth().MinWidth(0).Column().AlignItems(ui.Stretch).
				Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd).Gap(4).
				DimDisabled(false).
				Disabled(o.Disabled)
			tok.ConfigureFocusRing(trigger, false).FocusRingOffset(-max(tok.Focus.Width, theme.BorderWidthStrong) - 2)
			if o.Title != "" {
				trigger.Label(o.Title)
			}
			if !disabled {
				trigger.Cursor(ui.CursorPointer)
				if black && !o.Modified && trigger.Hovered() {
					// On OLED black, give interactive disclosure rows a subtle
					// leading hover bar (matching ToolCall headers) without
					// painting gray fills or clashing with the modified gutter.
					hoverInk := tok.Border.Control
					trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
						insetY := min(pv, r.H*0.24)
						h := max(float32(0), r.H-insetY*2)
						if h <= 0 {
							return
						}
						x := r.X + 1.5
						if rtl {
							x = r.X + r.W - 3
						}
						if surface == SurfaceFlat {
							if rtl {
								x = r.X + r.W - 1.5
							} else {
								x = r.X
							}
						}
						p.Fill(ui.Rect{X: x, Y: r.Y + insetY, W: 1.5, H: h}, hoverInk, .75)
					})
				}
			}
			var leadingBounds ui.Rect
			trigger.Children(func() {
				// Top line: [Leading + Title (+ invisible reset spacer if Modified)] ... [Summary + Chevron].
				// Description sits full-width below so changing Summary or Modified
				// never squeezes description lines or alters row height.
				ui.Row(c.Key("top")).FillWidth().MinWidth(0).MinHeight(20).Gap(10).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c.Key("meta")).Grow(1).MinWidth(0).Gap(10).AlignItems(ui.Center).Children(func() {
						if o.Leading != nil {
							leading := ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).
								Disabled(o.Disabled).Children(o.Leading)
							if o.Modified {
								leadingBounds = leading.LayoutBounds()
								services := c.Services()
								leading.DrawOver(func(_ *ui.Painter, r ui.Rect) {
									if r.W != leadingBounds.W || r.H != leadingBounds.H {
										services.Invalidate()
									}
								})
							}
						}
						renderTitleLine(c, &tok, o.Title, "", ToneNeutral, o.Modified, o.ResetLabel, o.OnReset, disabled, rowActive, true, nested)
					})
					renderTrailingMeta(false, progress)
				})
				if o.Description != "" {
					descInk := tok.Text.Tertiary
					if disabled {
						descInk = tok.Disabled.Text
					}
					ui.Text(c, o.Description).FillWidth().FontSize(tok.Typography.Caption).TextColor(descInk).LineHeight(1.45)
				}
			})

			// Sibling overlay (mounted only when Modified): places the interactive
			// inline reset button at the exact title-adjacent coordinate without
			// nesting interactive controls inside trigger, keeping trigger 1st and
			// reset 2nd in keyboard Tab order.
			if o.Modified {
				overlay := ui.Row(c.Key("reset-overlay")).
					Absolute().Start(0).End(0).Top(0).
					Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd).Gap(10).
					MinHeight(20 + pv*2).AlignItems(ui.Start).Justify(ui.SpaceBetween).
					ZIndex(1).HitTest(passThroughHitTest)
				overlay.Children(func() {
					ui.Row(c.Key("meta-mirror")).Grow(1).MinWidth(0).MinHeight(20).Gap(10).
						AlignItems(ui.Center).HitTest(passThroughHitTest).Children(func() {
						if o.Leading != nil {
							// Reserve the slot without mounting its caller-owned controls twice.
							ui.Box(c.Key("leading-mirror")).Size(leadingBounds.W, leadingBounds.H).
								Shrink(0).AccessHidden(true).HitTest(passThroughHitTest)
						}
						renderOverlayResetLine(c, &tok, o.Title, o.ResetLabel, o.OnReset, disabled, rowActive, nested)
					})
					renderTrailingMeta(true, progress)
				})
			}
		})

		closed := !*expanded
		clip := ui.Column(c.Key("body-clip")).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY().
			Disabled(closed || o.Disabled).DimDisabled(!closed && o.Disabled).AccessHidden(closed).
			Hidden(content == nil || (closed && progress == 0))
		if closed && !disabled && clip.FocusWithin() {
			triggerHandle.Focus(c)
		}
		// Keep the hidden subtree mounted so editors retain native undo and selection.
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c.Key("body-inner")).FillWidth().MinWidth(0).Shrink(0).Gap(10).
				Padding(8, 0, 10).PaddingStart(phStart + 14).PaddingEnd(phEnd)
			railInk := tok.Border.Subtle
			if surface == SurfaceGrouped {
				inner.Background(tok.Surface.Inset)
				seamInk := tok.Border.Hairline
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
					// Full-bleed top seam aligns cleanly with the recessed band edges.
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, seamInk, 0)
					// Structural indent guide rail anchors nested controls to the parent title edge.
					railH := max(float32(0), r.H-24)
					if railH > 0 {
						railX := r.X + phStart
						if rtl {
							railX = r.X + r.W - phStart - 2
						}
						p.Fill(ui.Rect{X: railX, Y: r.Y + 12, W: 2, H: railH}, railInk, 1)
					}
				})
			} else {
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
					railH := max(float32(0), r.H-20)
					if railH > 0 {
						railX := r.X + phStart
						if rtl {
							railX = r.X + r.W - phStart - 2
						}
						p.Fill(ui.Rect{X: railX, Y: r.Y + 8, W: 2, H: railH}, railInk, 1)
					}
				})
			}
			inner.Children(content)
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.18)/.82)))
	})
}
