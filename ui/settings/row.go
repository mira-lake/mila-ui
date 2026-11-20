package settings

import (
	"time"

	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RowOptions configures a standard horizontal setting row (label and
// description on the leading side, interactive control on the trailing side).
// When Modified is true, a quiet borderless inline reset action appears beside
// Title (or a subtle accent dot when OnReset is nil) and brightens on hover.
// Disabled natively disables both row chrome and the control subtree.
type RowOptions struct {
	Title         string
	Description   string
	Leading       func()
	Badge         string
	Modified      bool
	ResetLabel    string
	OnReset       func()
	Disabled      bool
	MinLabelWidth float32
}

// StackedRowOptions configures a vertically stacked setting row with title,
// optional inline reset, and optional tabular value readout above a full-width
// control slot (for sliders, card selectors, swatch rows, or text areas).
// Disabled natively disables row chrome, HeaderTrailing, and the control subtree.
type StackedRowOptions struct {
	Title          string
	Description    string
	Leading        func()
	Value          string
	HeaderTrailing func()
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
	return renderRow(c, SurfaceGrouped, o, control)
}

// StackedRow renders a standalone header-over-control setting row.
func StackedRow(c *ui.Context, o StackedRowOptions, control func()) ui.Element {
	return renderStackedRow(c, SurfaceGrouped, o, control)
}

// DisclosureRow renders a standalone collapsible setting row.
func DisclosureRow(c *ui.Context, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	return renderDisclosureRow(c, SurfaceGrouped, expanded, o, content)
}

// Block renders a standalone full-width custom settings block.
func Block(c *ui.Context, o BlockOptions, content func()) ui.Element {
	return renderBlock(c, SurfaceGrouped, o, content)
}

func rowPadding(surface SectionSurface) (v, h float32) {
	if surface == SurfaceFlat {
		return 14, 12
	}
	return 14, 18
}

func drawModifiedGutter(c *ui.Context, el ui.Element, t *ui.Theme, surface SectionSurface, modified, disabled bool) {
	if !modified {
		return
	}
	pv, _ := rowPadding(surface)
	rtl := c.Direction() == ui.RightToLeft
	ink := modifiedAccent(t).Alpha(.78)
	if disabled {
		ink = t.TextMuted.Alpha(.30)
	}
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		insetY := min(pv, r.H*0.24)
		h := max(float32(0), r.H-insetY*2)
		if h <= 0 {
			return
		}
		var x float32
		if rtl {
			x = r.X + r.W - 7
			if surface == SurfaceFlat {
				x = r.X + r.W - 3
			}
		} else {
			x = r.X + 5
			if surface == SurfaceFlat {
				x = r.X + 1
			}
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + insetY, W: 2, H: h}, ink, 1)
	})
}

func renderRow(c *ui.Context, surface SectionSurface, o RowOptions, control func()) ui.Element {
	t := c.Theme()
	pv, ph := rowPadding(surface)
	minLabel := o.MinLabelWidth
	if minLabel <= 0 {
		minLabel = 190
	}

	row := ui.Row(c).FillWidth().MinWidth(0).Wrap().Padding(pv, ph).Gap(16).
		AlignItems(ui.Center).Justify(ui.SpaceBetween)
	if !o.Disabled && surface == SurfaceGrouped && row.Hovered() {
		row.Background(t.SurfaceHover.Alpha(.24))
	}
	drawModifiedGutter(c, row, t, surface, o.Modified, o.Disabled)
	row.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})
	rowActive := !o.Disabled && (row.Hovered() || row.FocusWithin())

	return row.Children(func() {
		ui.Row(c.Key("meta")).Grow(1).MinWidth(minLabel).Gap(12).AlignItems(ui.Center).Children(func() {
			if o.Leading != nil {
				ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).Children(o.Leading)
			}
			ui.Column(c.Key("copy")).Grow(1).MinWidth(0).Gap(4).Children(func() {
				renderTitleLine(c, o.Title, o.Badge, o.Modified, o.ResetLabel, o.OnReset, o.Disabled, rowActive, false)
				if o.Description != "" {
					descInk := t.TextMuted
					if o.Disabled {
						descInk = t.TextMuted.Alpha(.58)
					}
					ui.Text(c, o.Description).FontSize(theme.FontCaption).TextColor(descInk).LineHeight(1.45)
				}
			})
		})
		if control != nil {
			ui.Row(c.Key("control")).Shrink(0).AlignItems(ui.Center).Gap(8).
				Disabled(o.Disabled).Children(control)
		}
	})
}

func renderStackedRow(c *ui.Context, surface SectionSurface, o StackedRowOptions, control func()) ui.Element {
	t := c.Theme()
	pv, ph := rowPadding(surface)

	col := ui.Column(c).FillWidth().MinWidth(0).Padding(pv, ph).Gap(12)
	if !o.Disabled && surface == SurfaceGrouped && col.Hovered() {
		col.Background(t.SurfaceHover.Alpha(.20))
	}
	drawModifiedGutter(c, col, t, surface, o.Modified, o.Disabled)
	col.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})
	rowActive := !o.Disabled && (col.Hovered() || col.FocusWithin())

	return col.Children(func() {
		ui.Row(c.Key("head")).FillWidth().MinWidth(0).Wrap().Gap(12).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("meta")).Grow(1).MinWidth(160).Gap(12).AlignItems(ui.Center).Children(func() {
				if o.Leading != nil {
					ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).Children(o.Leading)
				}
				ui.Column(c.Key("copy")).Grow(1).MinWidth(0).Gap(4).Children(func() {
					renderTitleLine(c, o.Title, "", o.Modified, o.ResetLabel, o.OnReset, o.Disabled, rowActive, false)
					if o.Description != "" {
						descInk := t.TextMuted
						if o.Disabled {
							descInk = t.TextMuted.Alpha(.58)
						}
						ui.Text(c, o.Description).FontSize(theme.FontCaption).TextColor(descInk).LineHeight(1.45)
					}
				})
			})
			if o.Value != "" || o.HeaderTrailing != nil {
				ui.Row(c.Key("trailing")).Shrink(0).Gap(8).AlignItems(ui.Center).
					Disabled(o.Disabled).Children(func() {
					if o.Value != "" {
						valInk := t.TextMuted
						if o.Modified && !o.Disabled {
							valInk = modifiedAccent(t)
						} else if o.Disabled {
							valInk = t.TextMuted.Alpha(.55)
						}
						ui.Text(c, o.Value).FontSize(theme.FontCaption).FontWeight(500).
							FontFeatures("tnum").TextColor(valInk)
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
	})
}

type disclosureLocal struct {
	trigger      ui.Handle
	fallbackOpen bool
}

func renderDisclosureRow(c *ui.Context, surface SectionSurface, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	t := c.Theme()
	pv, ph := rowPadding(surface)
	rtl := c.Direction() == ui.RightToLeft

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	local := ui.Local(root, "settings-disclosure", func() disclosureLocal { return disclosureLocal{} })
	if expanded == nil {
		expanded = &local.fallbackOpen
	}

	return root.Children(func() {
		progress := float32(0)
		if *expanded {
			progress = 1
		}

		header := ui.Column(c.Key("header")).FillWidth().MinWidth(0).Gap(0)
		if !o.Disabled && surface == SurfaceGrouped && header.Hovered() {
			header.Background(t.SurfaceHover.Alpha(.28))
		}
		drawModifiedGutter(c, header, t, surface, o.Modified, o.Disabled)
		header.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})
		rowActive := !o.Disabled && (header.Hovered() || header.FocusWithin())

		renderTrailingMeta := func(hidden bool) {
			right := ui.Row(c.Key("right")).Shrink(0).Gap(6).AlignItems(ui.Center)
			if hidden {
				right.Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
			}
			right.Children(func() {
				if o.Summary != "" {
					sumInk := t.TextMuted
					if o.Modified && !o.Disabled {
						sumInk = t.Text.Mix(t.TextMuted, .35)
					}
					sum := ui.Text(c, o.Summary).FontSize(theme.FontCaption).FontFeatures("tnum").
						TextColor(sumInk).MaxWidth(96).MinWidth(0).SingleLine().Ellipsis("…")
					if !hidden {
						sum.Tooltip(o.Summary)
					} else {
						sum.HitTest(passThroughHitTest)
					}
				}
				chevron := icons.ChevronRight()
				if rtl {
					chevron = icons.ChevronLeft()
				}
				if *expanded {
					chevron = icons.ChevronDown()
				}
				ic := ui.Icon(c.Key("chevron"), chevron).Size(14, 14).Shrink(0).
					TextColor(t.TextMuted.Alpha(.85)).AccessHidden(true)
				if hidden {
					ic.HitTest(passThroughHitTest)
				}
			})
		}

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
			trigger := parts.Trigger.Bind(&local.trigger).
				FillWidth().MinWidth(0).Column().Padding(pv, ph).Gap(4).
				FocusRingOffset(-max(t.FocusRingWidth, 2) - 2).
				Disabled(o.Disabled)
			if o.Title != "" {
				trigger.Label(o.Title)
			}
			if !o.Disabled {
				trigger.Cursor(ui.CursorPointer)
			}
			trigger.Children(func() {
				// Top line: [Leading + Title (+ invisible reset spacer if Modified)] ... [Summary + Chevron].
				// Description sits full-width below so changing Summary or Modified
				// never squeezes description lines or alters row height.
				ui.Row(c.Key("top")).FillWidth().MinWidth(0).MinHeight(20).Gap(10).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c.Key("meta")).Grow(1).MinWidth(0).Gap(10).AlignItems(ui.Center).Children(func() {
						if o.Leading != nil {
							ui.Row(c.Key("leading")).Shrink(0).Center().AccessHidden(true).Children(o.Leading)
						}
						renderTitleLine(c, o.Title, "", o.Modified, o.ResetLabel, o.OnReset, o.Disabled, rowActive, true)
					})
					renderTrailingMeta(false)
				})
				if o.Description != "" {
					descInk := t.TextMuted
					if o.Disabled {
						descInk = t.TextMuted.Alpha(.58)
					}
					ui.Text(c, o.Description).FontSize(theme.FontCaption).TextColor(descInk).LineHeight(1.45)
				}
			})

			// Sibling overlay (mounted only when Modified): places the interactive
			// inline reset button at the exact title-adjacent coordinate without
			// nesting interactive controls inside trigger, keeping trigger 1st and
			// reset 2nd in keyboard Tab order.
			if o.Modified {
				overlay := ui.Row(c.Key("reset-overlay")).
					Absolute().Start(0).End(0).Top(0).Padding(pv, ph).Gap(10).
					MinHeight(20 + pv*2).AlignItems(ui.Start).Justify(ui.SpaceBetween).
					ZIndex(1).HitTest(passThroughHitTest)
				overlay.Children(func() {
					ui.Row(c.Key("meta-mirror")).Grow(1).MinWidth(0).MinHeight(20).Gap(10).
						AlignItems(ui.Center).HitTest(passThroughHitTest).Children(func() {
						if o.Leading != nil {
							ui.Row(c.Key("leading-mirror")).Shrink(0).Center().
								Opacity(0).AccessHidden(true).HitTest(passThroughHitTest).Children(o.Leading)
						}
						renderOverlayResetLine(c, o.Title, o.ResetLabel, o.OnReset, o.Disabled, rowActive)
					})
					renderTrailingMeta(true)
				})
			}
		})

		closed := !*expanded
		clip := ui.Column(c.Key("body-clip")).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY().
			Disabled(closed || o.Disabled).DimDisabled(!closed && o.Disabled).AccessHidden(closed).
			Hidden(content == nil || (closed && progress == 0))
		if closed && clip.FocusWithin() {
			local.trigger.Focus(c)
		}
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c.Key("body-inner")).FillWidth().MinWidth(0).Shrink(0).Gap(12).
				Padding(12, ph, 14).PaddingStart(ph + 12)
			if surface == SurfaceGrouped {
				if t.Dark {
					inner.Background(t.Background.Alpha(.34))
				} else {
					inner.Background(t.Surface.Alpha(.45))
				}
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X + ph, Y: r.Y, W: max(0, r.W-ph*2), H: 1}, t.Border.Alpha(.34), 0)
				})
			}
			inner.Children(func() {
				if content != nil {
					content()
				}
			})
		})
		if progress < 1 {
			clip.Height(progress * inner.Bounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.18)/.82)))
	})
}

func renderBlock(c *ui.Context, surface SectionSurface, o BlockOptions, content func()) ui.Element {
	pv, ph := rowPadding(surface)
	box := ui.Column(c).FillWidth().MinWidth(0).Gap(8).Disabled(o.Disabled)
	if !o.Flush {
		box.Padding(pv, ph)
	}
	return box.Children(func() {
		if content != nil {
			content()
		}
	})
}

func passThroughHitTest(float32, float32, ui.Rect) bool { return false }

func renderTitleLine(c *ui.Context, title, badge string, modified bool, resetLabel string, onReset func(), disabled, rowActive, reserveResetOnly bool) {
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
			el := ui.Text(c, title).FontSize(13.5).FontWeight(500).TextColor(titleInk).
				MinWidth(0).SingleLine().Ellipsis("…")
			if !reserveResetOnly {
				el.Tooltip(title)
			}
		}
		if badge != "" {
			ui.Row(c.Key("badge")).Shrink(0).MaxWidth(96).Padding(1, 6).Radius(4).
				Background(t.Surface).Border(1, t.Border.Alpha(.50)).Children(func() {
				ui.Text(c, badge).FontSize(11).FontWeight(500).TextColor(t.TextMuted).
					MinWidth(0).SingleLine().Ellipsis("…")
			})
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

func renderOverlayResetLine(c *ui.Context, title, resetLabel string, onReset func(), disabled, rowActive bool) {
	ui.Row(c.Key("title-line")).FillWidth().MinWidth(0).MinHeight(20).Gap(6).
		AlignItems(ui.Center).HitTest(passThroughHitTest).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(13.5).FontWeight(500).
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
	ui.Row(c).Height(20).Padding(0, 5).Gap(3.5).Shrink(0).AlignItems(ui.Center).
		Opacity(0).AccessHidden(true).Children(func() {
		ui.Box(c).Size(11, 11).Shrink(0)
		ui.Text(c, shortText).FontSize(11.5).FontWeight(500).SingleLine()
	})
}

func renderInlineReset(c *ui.Context, title, resetLabel string, onReset func(), disabled, rowActive bool) {
	t := c.Theme()
	accent := modifiedAccent(t)
	if onReset == nil {
		// Read-only modified marker when no reset callback is supplied.
		dotInk := accent.Alpha(.80)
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

	// Quiet borderless ghost micro-action built on ui.ButtonBase (no default
	// bordered button chrome): subtle muted-accent link at rest, forms a gentle
	// tinted pill on row hover and brightens crisply on hover/focus.
	btn := ui.ButtonBase(c).Height(20).Padding(0, 5).Gap(3.5).Radius(5).
		Shrink(0).AlignItems(ui.Center).
		Label(ariaLabel).Tooltip(tip).Disabled(disabled)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	ink := accent.Mix(t.TextMuted, .32)
	if disabled {
		ink = t.TextMuted.Alpha(.42)
	} else if btn.Pressed() {
		btn.Background(accent.Alpha(.22))
		ink = accent
	} else if btn.Hovered() || btn.Focused() {
		btn.Background(accent.Alpha(.14))
		ink = accent
	} else if rowActive {
		btn.Background(accent.Alpha(.08))
		ink = accent.Mix(t.Text, .12)
	}
	btn.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 110 * time.Millisecond}})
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
