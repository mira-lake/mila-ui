package settings

import (
	"github.com/egoist/mygo/ui"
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

func drawModifiedGutter(c *ui.Context, el ui.Element, tok *theme.Tokens, surface SectionSurface, modified, disabled bool) {
	if !modified {
		return
	}
	pv, _, _ := rowPadding(surface, false)
	rtl := c.Direction() == ui.RightToLeft
	ink := tok.Selection.Mark
	if disabled {
		ink = tok.Disabled.Icon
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
	tok := theme.TokensOf(c)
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
	disabled, sampleDisabled := effectiveDisabled(c, row, o.Disabled)
	if !disabled && surface == SurfaceGrouped && !nested && tok.Mode != theme.AppearanceBlack && row.Hovered() {
		row.Background(tok.Surface.Hover)
	}
	if !nested {
		drawModifiedGutter(c, row, &tok, surface, o.Modified, disabled)
	}
	rowActive := !disabled && (row.Hovered() || row.FocusWithin())

	return row.Children(func() {
		renderRowMetadata(c, &tok, o, minLabel, nested, rowActive, disabled).Draw(sampleDisabled)
		if control != nil {
			ui.Row(c.Key("control")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Wrap().AlignItems(ui.Center).Gap(8).
				Disabled(o.Disabled).Children(control)
		}
	})
}

func renderRowMetadata(c *ui.Context, tok *theme.Tokens, o RowOptions, labelWidth float32, nested, active, disabled bool) ui.Element {
	// Use the preferred label width to decide where the row wraps, then let
	// the label fill whatever actually fits, including widths below that basis.
	return ui.Row(c.Key("meta")).Basis(labelWidth).Grow(1).MinWidth(0).MaxWidthPercent(100).
		Gap(12).AlignItems(ui.Center).Children(func() {
		if o.Leading != nil {
			// Native slots inherit ancestor dimming. Only the local option adds it here.
			ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).
				Disabled(o.Disabled).Children(o.Leading)
		}
		ui.Column(c.Key("copy")).Grow(1).MinWidth(0).Gap(4).Children(func() {
			renderTitleLine(c, tok, o.Title, o.Badge, o.BadgeTone, o.Modified, o.ResetLabel, o.OnReset, disabled, active, false, nested)
			if o.Description != "" {
				ink := tok.Text.Tertiary
				if disabled {
					ink = tok.Disabled.Text
				}
				size := tok.Typography.Caption
				if nested {
					size = max(tok.Typography.Micro, tok.Typography.Caption-0.5)
				}
				ui.Text(c, o.Description).FontSize(size).TextColor(ink).LineHeight(1.45)
			}
			if o.Notice != "" {
				renderRowNotice(c, tok, o.Notice, o.NoticeTone, disabled)
			}
		})
	})
}

func renderStackedRow(c *ui.Context, surface SectionSurface, nested bool, o StackedRowOptions, control func()) ui.Element {
	col, disabled, sampleDisabled := buildStackedRowShell(c, surface, nested, o.Disabled)
	return populateStackedRow(c, col, surface, nested, o, disabled, sampleDisabled, control)
}

func buildStackedRowShell(c *ui.Context, surface SectionSurface, nested, optDisabled bool) (ui.Element, bool, func(*ui.Painter, ui.Rect)) {
	pv, phStart, phEnd := rowPadding(surface, nested)
	col := ui.Column(c).FillWidth().MinWidth(0).Padding(pv, 0).PaddingStart(phStart).PaddingEnd(phEnd).Gap(10)
	disabled, sampleDisabled := effectiveDisabled(c, col, optDisabled)
	return col, disabled, sampleDisabled
}

func populateStackedRow(c *ui.Context, col ui.Element, surface SectionSurface, nested bool, o StackedRowOptions, disabled bool, sampleDisabled func(*ui.Painter, ui.Rect), control func()) ui.Element {
	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	if !disabled && surface == SurfaceGrouped && !nested && !black && col.Hovered() {
		col.Background(tok.Surface.Hover)
	}
	if !nested {
		drawModifiedGutter(c, col, &tok, surface, o.Modified, disabled)
	}
	rowActive := !disabled && (col.Hovered() || col.FocusWithin())

	return col.Children(func() {
		ui.Row(c.Key("head")).FillWidth().MinWidth(0).Gap(12).Draw(sampleDisabled).
			AlignItems(ui.Center).Children(func() {
			if o.Leading != nil {
				// Native slots inherit ancestor dimming. Only the local option adds it here.
				ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).
					Disabled(o.Disabled).Children(o.Leading)
			}
			ui.Column(c.Key("copy")).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Row(c.Key("title-bar")).FillWidth().MinWidth(0).Wrap().Gap(12).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Box(c.Key("title-wrap")).Basis(160).Grow(1).MinWidth(0).MaxWidthPercent(100).Children(func() {
						renderTitleLine(c, &tok, o.Title, o.Badge, o.BadgeTone, o.Modified, o.ResetLabel, o.OnReset, disabled, rowActive, false, nested)
					})
					if o.Value != "" || o.HeaderTrailing != nil {
						ui.Row(c.Key("trailing")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(8).AlignItems(ui.Center).
							Disabled(o.Disabled).Children(func() {
							if o.Value != "" {
								valBg, valInk := tok.Surface.Inset, tok.Text.Secondary
								padH := float32(7)
								if o.Modified {
									valBg, valInk = tok.Selection.Surface, tok.Selection.Text
								}
								if disabled {
									valBg, valInk = tok.Disabled.Surface, tok.Disabled.Text
								}
								if black {
									// Keep passive OLED readouts as unboxed tabular typography.
									valBg = ui.Transparent
									padH = 0
								}
								ui.Row(c.Key("value-pill")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Padding(2, padH).Radius(tok.Radius.Small).AlignItems(ui.Center).
									Background(valBg).Children(func() {
									ui.Text(c, o.Value).FontSize(tok.Typography.Caption).FontWeight(600).
										FontFeatures("tnum").TextColor(valInk).MinWidth(0).SingleLine().Ellipsis("…")
								})
							}
							if o.HeaderTrailing != nil {
								o.HeaderTrailing()
							}
						})
					}
				})
				if o.Description != "" {
					ink := tok.Text.Tertiary
					if disabled {
						ink = tok.Disabled.Text
					}
					size := tok.Typography.Caption
					if nested {
						size = max(tok.Typography.Micro, tok.Typography.Caption-0.5)
					}
					ui.Text(c, o.Description).FontSize(size).TextColor(ink).LineHeight(1.45)
				}
			})
		})
		if control != nil {
			ui.Column(c.Key("control")).FillWidth().MinWidth(0).Gap(8).
				Disabled(o.Disabled).Children(control)
		}
		if o.Notice != "" {
			renderRowNotice(c, &tok, o.Notice, o.NoticeTone, disabled)
		}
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

func rowTitleSize(tok *theme.Tokens, nested bool) float32 {
	if nested {
		return tok.Typography.Label
	}
	return tok.Typography.Label + 0.5
}

func renderTitleLine(c *ui.Context, tok *theme.Tokens, title, badge string, badgeTone Tone, modified bool, resetLabel string, onReset func(), disabled, rowActive, reserveResetOnly, nested bool) {
	titleInk := tok.Text.Primary
	if disabled {
		titleInk = tok.Disabled.Text
	}
	// Single-line title row with locked MinHeight(20) ensures toggling Modified
	// or narrow container widths never wrap Reset onto a new line or shift row height.
	ui.Row(c.Key("title-line")).FillWidth().MinWidth(0).MinHeight(20).Gap(6).
		AlignItems(ui.Center).Children(func() {
		if title != "" {
			el := ui.Text(c, title).FontSize(rowTitleSize(tok, nested)).FontWeight(500).TextColor(titleInk).
				MinWidth(0).SingleLine().Ellipsis("…")
			if !reserveResetOnly {
				el.Tooltip(title)
			}
		}
		if badge != "" {
			renderBadge(c, tok, badge, badgeTone, disabled)
		}
		if modified {
			if reserveResetOnly {
				renderInlineResetSpacer(c.Key("reset-spacer"), onReset)
			} else {
				renderInlineReset(c.Key("reset"), tok, title, resetLabel, onReset, disabled, rowActive)
			}
		}
	})
}

func renderBadge(c *ui.Context, tok *theme.Tokens, badge string, tone Tone, disabled bool) {
	colors := statusTone(tok, tone)
	chip := ui.Row(c.Key("badge")).Shrink(0).MaxWidth(104).Padding(1, 6)
	ink := colors.Text
	if disabled {
		tok.ApplyDisabled(chip).Radius(tok.Radius.Small)
		ink = tok.Disabled.Text
	} else {
		tok.ApplyToneSurface(chip, colors, false)
	}
	chip.Children(func() {
		ui.Text(c, badge).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(ink).
			MinWidth(0).SingleLine().Ellipsis("…")
	})
}

func renderRowNotice(c *ui.Context, tok *theme.Tokens, notice string, tone Tone, disabled bool) ui.Element {
	icon := icons.Info()
	switch tone {
	case ToneDanger:
		icon = icons.CircleAlert()
	case ToneWarning:
		icon = icons.TriangleAlert()
	}
	colors := statusTone(tok, tone)
	ink, iconInk := colors.Text, colors.Mark
	if disabled {
		ink, iconInk = tok.Disabled.Text, tok.Disabled.Icon
	}
	return ui.Row(c.Key("notice")).FillWidth().MinWidth(0).Gap(5).Padding(2, 0, 0).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icon).Size(12, 12).Margin(2.5, 0, 0, 0).Shrink(0).TextColor(iconInk).AccessHidden(true)
		ui.Text(c, notice).FontSize(11.5).FontWeight(500).TextColor(ink).LineHeight(1.45).Grow(1).MinWidth(0)
	})
}

func renderOverlayResetLine(c *ui.Context, tok *theme.Tokens, title, resetLabel string, onReset func(), disabled, rowActive, nested bool) {
	ui.Row(c.Key("title-line")).FillWidth().MinWidth(0).MinHeight(20).Gap(6).
		AlignItems(ui.Center).HitTest(passThroughHitTest).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(rowTitleSize(tok, nested)).FontWeight(500).
				MinWidth(0).SingleLine().Ellipsis("…").
				Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
		}
		renderInlineReset(c.Key("reset"), tok, title, resetLabel, onReset, disabled, rowActive)
	})
}

func renderInlineResetSpacer(c *ui.Context, onReset func()) {
	if onReset == nil {
		ui.Box(c).Size(6, 6).Shrink(0).Opacity(0).AccessHidden(true)
		return
	}
	shortText := i18nui.Text(c, "settingsResetShort", nil)
	ui.Row(c).MinHeight(20).Padding(0, 6).Gap(3.5).Shrink(0).AlignItems(ui.Center).
		Opacity(0).AccessHidden(true).Children(func() {
		ui.Box(c).Size(11, 11).Shrink(0)
		ui.Text(c, shortText).FontSize(11.5).FontWeight(500).SingleLine()
	})
}

func renderInlineReset(c *ui.Context, tok *theme.Tokens, title, resetLabel string, onReset func(), disabled, rowActive bool) {
	if onReset == nil {
		// Read-only modified marker when no reset callback is supplied.
		dotInk := tok.Selection.Mark
		if disabled {
			dotInk = tok.Disabled.Icon
		}
		dot := ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Shrink(0).Background(dotInk).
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
	radius := tok.Radius.Control
	btn := ui.ButtonBase(c).MinHeight(20).Padding(0, 6).Gap(3.5).Radius(radius).
		Shrink(0).AlignItems(ui.Center).
		Label(ariaLabel).Tooltip(tip).Disabled(disabled).DimDisabled(false)
	tok.ConfigureFocusRing(btn, false)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	bg, edge, ink := ui.Transparent, ui.Transparent, tok.Status.Info.Text
	switch {
	case disabled:
		ink = tok.Disabled.Text
	case tok.Mode == theme.AppearanceBlack:
		// Keep the quiet OLED resting action borderless.
		ink = tok.Text.Tertiary
		switch {
		case btn.Pressed():
			edge, ink = tok.Action.GhostBorderPressed, tok.Action.OnGhost
		case btn.Hovered():
			edge, ink = tok.Action.GhostBorderHover, tok.Action.OnGhost
		case rowActive:
			edge, ink = tok.Border.Subtle, tok.Action.OnGhost
		}
	case btn.Pressed():
		bg, ink = tok.Selection.SurfacePressed, tok.Selection.Text
	case btn.Hovered():
		bg, ink = tok.Selection.SurfaceHover, tok.Selection.Text
	case rowActive:
		bg, ink = tok.Selection.Surface, tok.Selection.Text
	default:
		bg = tok.Status.Info.Surface
	}
	btn.Background(bg)
	if edge.A != 0 {
		btn.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			pt.Stroke(r, edge, radius, 1)
		})
	}
	btn.OnClick(onReset).Children(func() {
		ui.Icon(c, icons.RotateCcw()).Size(11, 11).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, shortText).FontSize(11.5).FontWeight(500).TextColor(ink).SingleLine().AccessHidden(true)
	})
}
