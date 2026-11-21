package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RowOptions configures a standard horizontal setting row (label and
// description on the leading side, interactive control on the trailing side).
// Badge and BadgeTone attach concise provenance or status metadata beside Title.
// Notice and NoticeTone display a quiet inline status, restart reminder, or
// validation message beneath Description. When Modified is true, a quiet
// borderless inline reset action appears beside Title (or a subtle accent dot
// when OnReset is nil) and brightens on hover. Disabled natively disables both
// row chrome and the control subtree.
type RowOptions struct {
	Title         string
	Description   string
	Leading       func()
	Badge         string
	BadgeTone     Tone
	Notice        string
	NoticeTone    Tone
	Modified      bool
	ResetLabel    string
	OnReset       func()
	Disabled      bool
	MinLabelWidth float32
}

// StackedRowOptions configures a vertically stacked setting row with title,
// optional badge, optional inline reset, and optional tabular value readout
// above a full-width control slot (for sliders, card selectors, swatch rows,
// or text areas). Notice and NoticeTone render inline validation or status
// feedback directly beneath the control slot. Disabled natively disables row
// chrome, HeaderTrailing, and the control subtree.
type StackedRowOptions struct {
	Title          string
	Description    string
	Leading        func()
	Badge          string
	BadgeTone      Tone
	Value          string
	HeaderTrailing func()
	Notice         string
	NoticeTone     Tone
	Modified       bool
	ResetLabel     string
	OnReset        func()
	Disabled       bool
}

// DisclosureRowOptions configures a collapsible progressive-disclosure setting
// row. Folded content stays inert and inaccessible until expanded. When
// expanded is nil, DisclosureRow retains its toggle state in keyed local state.
// Disabled natively disables the trigger, inline reset, and expanded content.
type DisclosureRowOptions struct {
	Title        string
	Description  string
	Leading      func()
	Summary      string
	Modified     bool
	ResetLabel   string
	OnReset      func()
	Disabled     bool
	ReduceMotion bool
}

// BlockOptions configures a custom full-width content slot inside a Section.
// Set Flush to omit default row padding for edge-to-edge nested lists or tables.
type BlockOptions struct {
	Flush    bool
	Disabled bool
}

// Row renders a standalone horizontal setting row using grouped padding.
func Row(c *ui.Context, o RowOptions, control func()) ui.Element {
	return renderRow(c, SurfaceGrouped, false, o, control)
}

// StackedRow renders a standalone header-over-control setting row.
func StackedRow(c *ui.Context, o StackedRowOptions, control func()) ui.Element {
	return renderStackedRow(c, SurfaceGrouped, false, o, control)
}

// DisclosureRow renders a standalone collapsible setting row.
func DisclosureRow(c *ui.Context, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	return renderDisclosureRow(c, SurfaceGrouped, false, expanded, o, content)
}

// Block renders a standalone full-width custom settings block.
func Block(c *ui.Context, o BlockOptions, content func()) ui.Element {
	return renderBlock(c, SurfaceGrouped, false, o, content)
}

func rowPadding(surface SectionSurface, nested bool) (v, start, end float32) {
	if nested {
		// Compact cadence inside progressive-disclosure bodies: aligns trailing
		// controls flush with parent section rows while keeping the indent rail clean.
		return 9, 0, 0
	}
	if surface == SurfaceFlat {
		// Leave a clean 12-DIP leading track for the modified accent bar while
		// aligning trailing controls flush with section reset and page actions.
		return 14, 12, 0
	}
	return 14, 18, 18
}

func rowHoverColor(t *ui.Theme) ui.Color {
	if theme.ModeOf(t) == theme.AppearanceBlack {
		return ui.Transparent
	}
	if t.Dark {
		return t.Text.Alpha(.032)
	}
	return t.Text.Alpha(.024)
}

func drawModifiedGutter(c *ui.Context, el ui.Element, t *ui.Theme, surface SectionSurface, modified, disabled bool) {
	if !modified {
		return
	}
	pv, _, _ := rowPadding(surface, false)
	rtl := c.Direction() == ui.RightToLeft
	ink := modifiedAccent(t).Alpha(.86)
	if disabled {
		ink = t.TextMuted.Alpha(.30)
	}
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		var y, h float32
		if r.H > 76 {
			// On tall stacked rows (sliders, radio card grids), anchor a calm
			// header-height capsule beside title+description instead of a tall pole.
			y = r.Y + pv
			h = min(float32(38), max(float32(0), r.H-pv*2))
		} else {
			insetY := min(pv, r.H*0.24)
			y = r.Y + insetY
			h = max(float32(0), r.H-insetY*2)
		}
		if h <= 0 {
			return
		}
		const barW float32 = 2.5
		var x float32
		if rtl {
			x = r.X + r.W - 1.5 - barW
			if surface == SurfaceFlat {
				x = r.X + r.W - barW
			}
		} else {
			x = r.X + 1.5
			if surface == SurfaceFlat {
				x = r.X
			}
		}
		p.Fill(ui.Rect{X: x, Y: y, W: barW, H: h}, ink, 1.25)
	})
}

func renderRow(c *ui.Context, surface SectionSurface, nested bool, o RowOptions, control func()) ui.Element {
	t := c.Theme()
	pv, phStart, phEnd := rowPadding(surface, nested)
	minLabel := o.MinLabelWidth
	if minLabel <= 0 {
		minLabel = 190
		if nested {
			minLabel = 160
		}
	}

	row := ui.Row(c).FillWidth().MinWidth(0).Wrap().Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd).Gap(16).
		AlignItems(ui.Center).Justify(ui.SpaceBetween)
	if !o.Disabled && surface == SurfaceGrouped && !nested && row.Hovered() {
		if hoverBg := rowHoverColor(t); hoverBg.A != 0 {
			row.Background(hoverBg)
		}
	}
	if !nested {
		drawModifiedGutter(c, row, t, surface, o.Modified, o.Disabled)
	}
	rowActive := !o.Disabled && (row.Hovered() || row.FocusWithin())

	return row.Children(func() {
		renderRowMetadata(c, o, minLabel, nested, rowActive)
		if control != nil {
			ui.Row(c.Key("control")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Wrap().AlignItems(ui.Center).Gap(8).
				Disabled(o.Disabled).Children(control)
		}
	})
}

func renderRowMetadata(c *ui.Context, o RowOptions, labelWidth float32, nested, active bool) {
	// Use the preferred label width to decide where the row wraps, then let
	// the label fill whatever actually fits, including widths below that basis.
	ui.Row(c.Key("meta")).Basis(labelWidth).Grow(1).MinWidth(0).MaxWidthPercent(100).
		Gap(12).AlignItems(ui.Center).Children(func() {
		if o.Leading != nil {
			ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).
				Disabled(o.Disabled).Children(o.Leading)
		}
		ui.Column(c.Key("copy")).Grow(1).MinWidth(0).Gap(4).Children(func() {
			renderTitleLine(c, o.Title, o.Badge, o.BadgeTone, o.Modified, o.ResetLabel, o.OnReset, o.Disabled, active, false, nested)
			if o.Description != "" {
				ink := c.Theme().TextMuted
				if o.Disabled {
					ink = ink.Alpha(.58)
				}
				size := theme.FontCaption
				if nested {
					size = 11.5
				}
				ui.Text(c, o.Description).FontSize(size).TextColor(ink).LineHeight(1.45)
			}
			if o.Notice != "" {
				renderRowNotice(c, o.Notice, o.NoticeTone, o.Disabled)
			}
		})
	})
}

func renderStackedRow(c *ui.Context, surface SectionSurface, nested bool, o StackedRowOptions, control func()) ui.Element {
	t := c.Theme()
	p := theme.PaletteFor(t)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	pv, phStart, phEnd := rowPadding(surface, nested)

	col := ui.Column(c).FillWidth().MinWidth(0).Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd).Gap(10)
	if !o.Disabled && surface == SurfaceGrouped && !nested && col.Hovered() {
		if hoverBg := rowHoverColor(t); hoverBg.A != 0 {
			col.Background(hoverBg)
		}
	}
	if !nested {
		drawModifiedGutter(c, col, t, surface, o.Modified, o.Disabled)
	}
	rowActive := !o.Disabled && (col.Hovered() || col.FocusWithin())

	return col.Children(func() {
		ui.Row(c.Key("head")).FillWidth().MinWidth(0).Wrap().Gap(12).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			renderRowMetadata(c, RowOptions{
				Title: o.Title, Description: o.Description, Leading: o.Leading, Badge: o.Badge, BadgeTone: o.BadgeTone,
				Modified: o.Modified, ResetLabel: o.ResetLabel, OnReset: o.OnReset, Disabled: o.Disabled,
			}, 160, nested, rowActive)
			if o.Value != "" || o.HeaderTrailing != nil {
				ui.Row(c.Key("trailing")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(8).AlignItems(ui.Center).
					Disabled(o.Disabled).Children(func() {
					if o.Value != "" {
						accent := modifiedAccent(t)
						valBg, valInk := t.Text.Alpha(.048), p.Secondary
						padH := float32(7)
						switch {
						case o.Disabled:
							valBg = t.Text.Alpha(.03)
							valInk = t.TextMuted.Alpha(.55)
							if black {
								valBg = ui.Transparent
								valInk = t.TextMuted.Alpha(.48)
								padH = 0
							}
						case black && o.Modified:
							// On OLED black, render passive readouts as crisp
							// unboxed tabular typography so they never mimic inputs.
							valBg = ui.Transparent
							valInk = t.Text
							padH = 0
						case black:
							valBg = ui.Transparent
							valInk = p.Secondary
							padH = 0
						case o.Modified:
							valBg = accent.Alpha(.12)
							valInk = accent
						}
						ui.Row(c.Key("value-pill")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Padding(2, padH).Radius(6).AlignItems(ui.Center).
							Background(valBg).Children(func() {
							ui.Text(c, o.Value).FontSize(theme.FontCaption).FontWeight(600).
								FontFeatures("tnum").TextColor(valInk).MinWidth(0).SingleLine().Ellipsis("…")
						})
					}
					if o.HeaderTrailing != nil {
						o.HeaderTrailing()
					}
				})
			}
		})
		if control != nil {
			ui.Column(c.Key("control")).FillWidth().MinWidth(0).Gap(8).
				Disabled(o.Disabled).Children(control)
		}
		if o.Notice != "" {
			renderRowNotice(c, o.Notice, o.NoticeTone, o.Disabled)
		}
	})
}

type disclosureLocal struct {
	fallbackOpen bool
}

func renderDisclosureRow(c *ui.Context, surface SectionSurface, nested bool, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	pv, phStart, phEnd := rowPadding(surface, nested)
	rtl := c.Direction() == ui.RightToLeft

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	local := ui.Local(root, "settings-disclosure", func() disclosureLocal { return disclosureLocal{} })
	triggerHandle := handlepool.Local(c, root, "triggerHandle-handle")
	if expanded == nil {
		expanded = &local.fallbackOpen
	}

	return root.Children(func() {
		header := ui.Column(c.Key("header")).FillWidth().MinWidth(0).Gap(0)
		if !o.Disabled && surface == SurfaceGrouped && header.Hovered() {
			if hoverBg := rowHoverColor(t); hoverBg.A != 0 {
				header.Background(hoverBg)
			}
		}
		if !nested {
			drawModifiedGutter(c, header, t, surface, o.Modified, o.Disabled)
		}
		rowActive := !o.Disabled && (header.Hovered() || header.FocusWithin())

		renderTrailingMeta := func(hidden bool, chevronProgress float32) {
			right := ui.Row(c.Key("right")).Shrink(0).Gap(8).AlignItems(ui.Center)
			if hidden {
				right.Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
			}
			right.Children(func() {
				if o.Summary != "" {
					accent := modifiedAccent(t)
					sumInk := t.TextMuted
					if o.Modified && !o.Disabled {
						if black {
							sumInk = t.Text
						} else {
							sumInk = accent.Mix(t.Text, .18)
						}
					}
					sum := ui.Text(c, o.Summary).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").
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
				chevInk := t.TextMuted.Alpha(.82)
				if rowActive {
					chevInk = t.Text.Mix(t.TextMuted, .28)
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
			if o.ReduceMotion || c.Preferences().ReduceMotion {
				if *expanded {
					progress = 1
				} else {
					progress = 0
				}
			}
			trigger := parts.Trigger.Bind(triggerHandle).
				FillWidth().MinWidth(0).Column().AlignItems(ui.Stretch).
				Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd).Gap(4).
				FocusRingOffset(-max(t.FocusRingWidth, 2) - 2).
				Disabled(o.Disabled)
			if o.Title != "" {
				trigger.Label(o.Title)
			}
			if !o.Disabled {
				trigger.Cursor(ui.CursorPointer)
				if black && !o.Modified && trigger.Hovered() {
					// On OLED black, give interactive disclosure rows a subtle
					// leading hover bar (matching ToolCall headers) without
					// painting gray fills or clashing with the modified gutter.
					hoverInk := t.TextMuted.Alpha(.72)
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
							leading := ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).Children(o.Leading)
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
						renderTitleLine(c, o.Title, "", ToneNeutral, o.Modified, o.ResetLabel, o.OnReset, o.Disabled, rowActive, true, nested)
					})
					renderTrailingMeta(false, progress)
				})
				if o.Description != "" {
					descInk := t.TextMuted
					if o.Disabled {
						descInk = t.TextMuted.Alpha(.58)
					}
					ui.Text(c, o.Description).FillWidth().FontSize(theme.FontCaption).TextColor(descInk).LineHeight(1.45)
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
						renderOverlayResetLine(c, o.Title, o.ResetLabel, o.OnReset, o.Disabled, rowActive, nested)
					})
					renderTrailingMeta(true, progress)
				})
			}
		})

		closed := !*expanded
		clip := ui.Column(c.Key("body-clip")).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY().
			Disabled(closed || o.Disabled).DimDisabled(!closed && o.Disabled).AccessHidden(closed).
			Hidden(content == nil || (closed && progress == 0))
		if closed && clip.FocusWithin() {
			triggerHandle.Focus(c)
		}
		// Keep the hidden subtree mounted so editors retain native undo and selection.
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c.Key("body-inner")).FillWidth().MinWidth(0).Shrink(0).Gap(10).
				Padding(8, 0, 10).PaddingStart(phStart + 14).PaddingEnd(phEnd)
			railInk := t.Border.Alpha(.56)
			if black {
				railInk = t.Border.Alpha(.48)
			}
			if surface == SurfaceGrouped {
				if black {
					inner.Background(t.Background)
				} else if t.Dark {
					inner.Background(t.Background.Alpha(.45))
				} else {
					inner.Background(t.Surface.Alpha(.48))
				}
				seamInk := t.Border.Alpha(.42)
				if black {
					seamInk = t.Border.Alpha(.38)
				}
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
			clip.Height(progress * inner.Bounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.18)/.82)))
	})
}

func renderBlock(c *ui.Context, surface SectionSurface, nested bool, o BlockOptions, content func()) ui.Element {
	pv, phStart, phEnd := rowPadding(surface, nested)
	box := ui.Column(c).FillWidth().MinWidth(0).Gap(8).Disabled(o.Disabled)
	if !o.Flush {
		box.Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd)
	}
	return box.Children(func() {
		if content != nil {
			content()
		}
	})
}

func passThroughHitTest(float32, float32, ui.Rect) bool { return false }

func rowTitleSize(nested bool) float32 {
	if nested {
		return 13
	}
	return 13.5
}

func renderTitleLine(c *ui.Context, title, badge string, badgeTone Tone, modified bool, resetLabel string, onReset func(), disabled, rowActive, reserveResetOnly, nested bool) {
	t := c.Theme()
	titleInk := t.Text
	if disabled {
		titleInk = t.TextMuted
	}
	// Single-line title row with locked MinHeight(20) ensures toggling Modified
	// or narrow container widths never wrap Reset onto a new line or shift row height.
	ui.Row(c.Key("title-line")).FillWidth().MinWidth(0).MinHeight(20).Gap(6).
		AlignItems(ui.Center).Children(func() {
		if title != "" {
			el := ui.Text(c, title).FontSize(rowTitleSize(nested)).FontWeight(500).TextColor(titleInk).
				MinWidth(0).SingleLine().Ellipsis("…")
			if !reserveResetOnly {
				el.Tooltip(title)
			}
		}
		if badge != "" {
			renderBadge(c, badge, badgeTone, disabled)
		}
		if modified {
			if reserveResetOnly {
				renderInlineResetSpacer(c.Key("reset-spacer"), onReset)
			} else {
				renderInlineReset(c.Key("reset"), title, resetLabel, onReset, disabled, rowActive)
			}
		}
	})
}

func renderBadge(c *ui.Context, badge string, tone Tone, disabled bool) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	bg, edge, ink := t.Surface, t.Border.Alpha(.50), t.TextMuted
	switch tone {
	case ToneAccent:
		accent := modifiedAccent(t)
		if black {
			bg, edge, ink = t.Background, t.Focus.Alpha(.54), t.Text
		} else {
			bg, edge, ink = accent.Alpha(.11), accent.Alpha(.28), accent
		}
	case ToneWarning:
		if black {
			bg, edge, ink = t.Background, t.Warning.Alpha(.62), t.Warning
		} else {
			bg, edge, ink = t.Warning.Alpha(.12), t.Warning.Alpha(.30), t.Warning
		}
	case ToneDanger:
		if black {
			bg, edge, ink = t.Background, t.Danger.Alpha(.62), t.Danger
		} else {
			bg, edge, ink = t.Danger.Alpha(.12), t.Danger.Alpha(.30), t.Danger
		}
	default:
		if black {
			bg, edge = t.Background, t.Border.Alpha(.40)
		}
	}
	if disabled {
		ink = t.TextMuted.Alpha(.52)
		edge = t.Border.Alpha(.34)
		if black {
			bg = t.Background
		} else {
			bg = t.Surface.Alpha(.60)
		}
	}
	ui.Row(c.Key("badge")).Shrink(0).MaxWidth(104).Padding(1, 6).Radius(4).
		Background(bg).Border(1, edge).Children(func() {
		ui.Text(c, badge).FontSize(11).FontWeight(500).TextColor(ink).
			MinWidth(0).SingleLine().Ellipsis("…")
	})
}

func renderRowNotice(c *ui.Context, notice string, tone Tone, disabled bool) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	icon := icons.Info()
	ink := t.TextMuted
	switch tone {
	case ToneDanger:
		icon = icons.CircleAlert()
		ink = t.Danger
	case ToneWarning:
		icon = icons.TriangleAlert()
		ink = t.Warning
	case ToneAccent:
		icon = icons.Info()
		ink = modifiedAccent(t)
		if black {
			ink = t.Focus
		}
	}
	if disabled {
		ink = t.TextMuted.Alpha(.50)
	}
	ui.Row(c.Key("notice")).FillWidth().MinWidth(0).Gap(5).Padding(2, 0, 0).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icon).Size(12, 12).Margin(2.5, 0, 0, 0).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, notice).FontSize(11.5).FontWeight(500).TextColor(ink).LineHeight(1.45).Grow(1).MinWidth(0)
	})
}

func renderOverlayResetLine(c *ui.Context, title, resetLabel string, onReset func(), disabled, rowActive, nested bool) {
	ui.Row(c.Key("title-line")).FillWidth().MinWidth(0).MinHeight(20).Gap(6).
		AlignItems(ui.Center).HitTest(passThroughHitTest).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(rowTitleSize(nested)).FontWeight(500).
				MinWidth(0).SingleLine().Ellipsis("…").
				Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
		}
		renderInlineReset(c.Key("reset"), title, resetLabel, onReset, disabled, rowActive)
	})
}

func renderInlineResetSpacer(c *ui.Context, onReset func()) {
	if onReset == nil {
		ui.Box(c).Size(6, 6).Shrink(0).Opacity(0).AccessHidden(true)
		return
	}
	shortText := i18nui.Text(c, "settingsResetShort", nil)
	ui.Row(c).Height(20).Padding(0, 6).Gap(3.5).Shrink(0).AlignItems(ui.Center).
		Opacity(0).AccessHidden(true).Children(func() {
		ui.Box(c).Size(11, 11).Shrink(0)
		ui.Text(c, shortText).FontSize(11.5).FontWeight(500).SingleLine()
	})
}

func renderInlineReset(c *ui.Context, title, resetLabel string, onReset func(), disabled, rowActive bool) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	accent := modifiedAccent(t)
	if onReset == nil {
		// Read-only modified marker when no reset callback is supplied.
		dotInk := accent.Alpha(.85)
		if disabled {
			dotInk = t.TextMuted.Alpha(.30)
		}
		dot := ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(dotInk).
			Tooltip(i18nui.Text(c, "settingsModified", nil))
		if title != "" {
			dot.Label(title + " · " + i18nui.Text(c, "settingsModified", nil))
		}
		return
	}

	tip := resetLabel
	if tip == "" {
		tip = i18nui.Text(c, "settingsReset", nil)
	}
	shortText := i18nui.Text(c, "settingsResetShort", nil)
	ariaLabel := tip
	if title != "" {
		ariaLabel = title + " · " + tip
	}

	// Quiet tinted ghost micro-action built on ui.ButtonBase: restrained chip
	// at rest, deepening gently on row hover and brightening crisply on direct
	// hover/focus/press.
	btn := ui.ButtonBase(c).Height(20).Padding(0, 6).Gap(3.5).Radius(5).
		Shrink(0).AlignItems(ui.Center).
		Label(ariaLabel).Tooltip(tip).Disabled(disabled)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	bg, edge, ink := ui.Transparent, ui.Transparent, accent.Mix(t.TextMuted, .22)
	switch {
	case disabled:
		ink = t.TextMuted.Alpha(.42)
	case black:
		// Stay borderless at rest on OLED black so multiple modified rows never
		// form noisy wireframe boxes; reveal subtle perimeter on row hover and
		// crisp focus stroke on direct pointer/keyboard focus.
		ink = t.TextMuted
		if btn.Pressed() || btn.Hovered() || btn.Focused() {
			edge = t.Focus
			ink = t.Text
		} else if rowActive {
			edge = t.Border.Alpha(.48)
			ink = t.Text
		}
	case btn.Pressed():
		bg = accent.Alpha(.24)
		ink = accent
	case btn.Hovered() || btn.Focused():
		bg = accent.Alpha(.16)
		ink = accent
	case rowActive:
		bg = accent.Alpha(.11)
		ink = accent.Mix(t.Text, .08)
	default:
		bg = accent.Alpha(.06)
	}
	btn.Background(bg)
	if edge.A != 0 {
		btn.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			pt.Stroke(r, edge, 5, 1)
		})
	}
	btn.OnClick(onReset).Children(func() {
		ui.Icon(c, icons.RotateCcw()).Size(11, 11).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, shortText).FontSize(11.5).FontWeight(500).TextColor(ink).SingleLine().AccessHidden(true)
	})
}

func modifiedAccent(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Focus
	}
	return t.Accent
}
