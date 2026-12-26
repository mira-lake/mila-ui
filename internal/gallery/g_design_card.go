package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/tag"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

type foundationTryOnAction struct {
	key, hex string
}

type foundationTryOnCardState struct {
	query       *ui.Signal[string]
	selection   foundationInputSelection
	lastAction  *ui.Signal[*foundationTryOnAction]
	selectedRow *ui.Signal[string]
	scroll      *ui.ScrollState
}

func newFoundationTryOnCard() *foundationTryOnCardState {
	return &foundationTryOnCardState{
		query:       ui.NewSignal(""),
		lastAction:  ui.NewSignalFunc(&foundationTryOnAction{}, func(a, b *foundationTryOnAction) bool { return *a == *b }),
		selectedRow: ui.NewSignal(tryOnDeferredRows[0].label),
		scroll:      ui.NewScrollState(),
	}
}

func renderTryOnPresetCard(state *foundationTryOnCardState, info uitheme.PresetInfo, candidate func() *uitheme.Appearance, width func() float32, fill bool, use func()) ui.Element {
	c := ui.Current()
	name := func() string { return foundationPresetLabel(c.Locale(), info) }
	desc := func() string { return foundationPresetTag(c.Locale(), info) }
	outer := uitheme.TokensOf()
	// Resolve the active preset outside the preview. A binding first read
	// inside WithAppearance sees the candidate's native theme.
	active := ui.NewSignal(false)
	ui.Watch(func() bool { return tryOnActive(outer.Get(), info) }, func(on, _ bool) {
		active.Set(on)
	})
	compact := func() bool { return width() < 380 }
	var inner ui.Reader[*uitheme.Tokens]
	card := uitheme.WithAppearance(candidate, func() {
		inner = uitheme.TokensOf()
		renderTryOnCardHeader(name, desc, active.Get, compact, use)
		ui.Row().Key("workbench").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Stretch),
			style.Direction(func() style.Axis {
				if compact() {
					return style.Vertical
				}
				return style.Horizontal
			})).Children(func() {
			renderTryOnSidebar(info.Mode == uitheme.AppearanceBlack, width, compact)
			ui.Column().Key("mini-pane").Style(style.Grow(1), style.MinWidth(0), style.Padding(10), style.Gap(9)).Children(func() {
				renderTryOnControls(state, name, compact, use)
				renderTryOnInkSwatchRow()
				renderTryOnDeferredList(state, name, compact)
			})
		})
	})
	card.Role(ui.RoleGroup).Label(name).Style(style.MinWidth(0), style.Overflow(style.Clip), style.Dynamic(func() style.Attr {
		tok := inner.Get()
		if tok.Mode == uitheme.AppearanceBlack {
			frame := uitheme.OLEDFrameRest
			if active.Get() {
				frame = uitheme.OLEDFrameFocus
			}
			return tok.OLEDFrameStyle(tok.Radius.Panel, frame)
		}
		edge := tok.Border.Base
		if active.Get() {
			edge = tok.Action.Primary
		}
		return style.Of(style.Background(tok.Surface.Canvas), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(edge), style.Radius(tok.Radius.Panel))
	}))
	if fill {
		card.Style(style.Width(style.Fill))
	} else {
		card.Style(style.Width(width), style.MaxWidth(style.Percent(100)))
	}
	return card
}

func tryOnMicro() style.Attr {
	return uitheme.Style(func(t *uitheme.Tokens) style.Attr {
		return style.Of(style.FontSize(t.Typography.Micro), style.LineHeight(uitheme.LineHeightCompact), style.SingleLine(true))
	})
}

func renderTryOnCardHeader(name, desc func() string, active, compact func() bool, use func()) {
	c := ui.Current()
	tokens := uitheme.TokensOf()
	full := func() bool { return !compact() }
	ui.Column().Key("header").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(9, 12), style.Gap(4), style.BorderWidth(0, 0, 1, 0),
		style.BorderColor(uitheme.Color(func(t *uitheme.Tokens) style.Color { return t.Border.Hairline }))).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Row().Style(style.Gap(7), style.Align(style.Center), style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Box().Style(style.Width(3), style.Height(15), style.Radius(uitheme.RadiusPill), style.Background(uitheme.Color(func(t *uitheme.Tokens) style.Color { return t.Brand.Primary })), style.NoShrink(true)).AccessHidden(true)
				foundationLiveText(name, uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(style.Semibold), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
			})
			ui.Row().Style(style.Gap(5), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				ui.Show(full, func() {
					ui.Row().Style(style.Padding(1, 5), tryOnPill()).Children(func() {
						foundationLiveText(func() string {
							action := tokens.Get().Action
							return fmt.Sprintf("Btn %.1f:1", uitheme.ContrastRatio(action.OnPrimary, action.Primary))
						}, uitheme.TextMono, foundationSecondary).Style(style.FontFeatures("tnum"), style.SingleLine(true))
					})
					ui.Row().Style(style.Padding(1, 5), tryOnPill()).Children(func() {
						foundationLiveText(func() string { return uitheme.FormatHex(tokens.Get().Surface.Canvas) }, uitheme.TextMono, foundationTertiary).Style(style.SingleLine(true))
					})
				})
				label := func() string {
					if active() {
						return foundationCopy(c.Locale(), "TryOnActivePreset")
					}
					return foundationCopy(c.Locale(), "TryOnUsePreset")
				}
				type headerActionMode struct {
					variant     button.Variant
					compactIcon bool
				}
				ui.DynamicOn(func() headerActionMode {
					on := active()
					v := button.Quiet
					if on {
						v = button.Neutral
					}
					return headerActionMode{variant: v, compactIcon: on && compact()}
				}, func(mode headerActionMode) {
					if mode.compactIcon {
						// Keep 4-up preset names unclipped by using a compact check
						// indicator while preserving the full accessible label.
						button.IconButton(func() string { return name() + " · " + label() }, icons.Check(), button.Style{
							Size:    button.Compact,
							Variant: mode.variant,
						}).Key("use-preset").Tooltip(label).OnClick(use)
						return
					}
					button.Button(label, button.Options{
						Icon: func() *ui.SVG {
							if active() {
								return icons.Check()
							}
							return nil
						},
						Style: button.Style{Size: button.Small, Variant: mode.variant},
					}).Key("use-preset").Style(style.Height(24), style.Padding(0, 7), paintutil.MicroSize(tokens)).
						Label(func() string { return name() + " · " + label() }).OnClick(use)
				})
			})
		})
		ui.Show(full, func() {
			ui.Text(desc).Style(tryOnMicro(), style.TextColor(uitheme.Color(foundationTertiary)), style.Ellipsis("…"), style.PaddingStart(10))
		})
	})
}

func renderTryOnSidebar(oled bool, width func() float32, compact func() bool) {
	ui.Column().Key("mini-sidebar").Style(style.Padding(10, 7), style.Gap(4), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
		bg := t.Surface.Subtle
		switch t.Mode {
		case uitheme.AppearanceDark:
			bg = t.Surface.Inset
		case uitheme.AppearanceBlack:
			bg = t.Surface.Canvas
		}
		return style.Of(style.Background(bg), style.BorderColor(t.Border.Hairline))
	}), style.Dynamic(func() style.Attr {
		if compact() {
			return style.Of(style.Width(style.Fill), style.BorderWidth(0, 0, 1, 0))
		}
		w := float32(104)
		if width() >= 480 {
			w = 120
		}
		if oled {
			w = 168
		}
		return style.Of(style.Width(w), style.NoShrink(true), style.BorderWidth(0, 1, 0, 0))
	})).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(5), style.Align(style.Center), style.Padding(0, 6, 3, 6)).Children(func() {
			ui.Box().Style(style.Width(2), style.Height(10), style.Radius(uitheme.RadiusPill), style.Background(uitheme.Color(func(t *uitheme.Tokens) style.Color { return t.Brand.Primary }))).AccessHidden(true)
			ui.Text(liveFoundation("TryOnSidebarSection")).Style(tryOnMicro(), style.FontWeight(style.Semibold), style.TextColor(uitheme.Color(foundationTertiary)))
		})
		ui.DynamicOn(compact, func(tight bool) {
			nav := ui.Column().Style(style.Width(style.Fill), style.Gap(3))
			if tight {
				nav.Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(4))
			}
			nav.Children(func() {
				row := func() ui.Element {
					el := ui.Row().Style(style.Padding(4, 8), style.Align(style.Center))
					if !tight {
						el.Style(style.Width(style.Fill))
					}
					return el
				}
				foundationInteractive(row().Style(style.PaddingStart(11), style.Gap(5)), true, false, false).Children(func() {
					ui.Text(liveFoundation("TryOnNavActive")).Style(tryOnMicro(), style.FontWeight(style.Semibold), style.TextColor(uitheme.Color(func(t *uitheme.Tokens) style.Color { return t.Selection.Text })))
				})
				row().Style(uitheme.Style(func(t *uitheme.Tokens) style.Attr {
					if oled {
						return style.Of(style.Radius(t.Radius.Control), style.Background(t.Surface.Canvas), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
					}
					return style.Of(style.Radius(t.Radius.Control), style.Background(t.Surface.Hover))
				})).Children(func() {
					ui.Text(liveFoundation("TryOnNavHover")).Style(tryOnMicro(), style.TextColor(uitheme.Color(foundationSecondary)))
				})
				if !tight {
					row().Style(paintutil.ControlRadius(uitheme.TokensOf())).Children(func() {
						ui.Text(liveFoundation("TryOnNavRest")).Style(tryOnMicro(), style.TextColor(uitheme.Color(foundationTertiary)))
					})
				}
			})
		})
	})
}

func renderTryOnControls(state *foundationTryOnCardState, name func() string, compact func() bool, use func()) {
	c := ui.Current()
	ui.Column().Key("controls-surface").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(9), style.Gap(8), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
		return style.Of(style.Radius(t.Radius.Card), style.Background(browserCatalogSurface(*t)), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(browserCatalogBorder(*t)))
	})).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(5), style.Align(style.Center)).Children(func() {
			action := func(id, key string, variant button.Variant, pad float32) {
				label := liveFoundation(key)
				button.Button(label, button.Options{Style: button.Style{Variant: variant, Size: button.Small}}).Key(id).
					Style(style.Padding(0, pad)).Label(func() string { return name() + " · " + label() }).OnClick(func() {
					if variant == button.Quiet {
						state.query.Set("")
						state.selectedRow.Set(tryOnDeferredRows[0].label)
					}
					state.lastAction.Set(&foundationTryOnAction{key: key})
				})
			}
			action("btn-primary", "TryOnBtnPrimary", button.Primary, 8)
			action("btn-secondary", "TryOnBtnSecondary", button.Neutral, 8)
			ui.Show(func() bool { return !compact() }, func() { action("btn-quiet", "TryOnBtnQuiet", button.Quiet, 6) })
			renderTryOnMenu(state, name, use)
		})
		filter := input.Input(state.query, input.Options{
			Label: func() string { return name() + " · " + foundationCopy(c.Locale(), "TryOnInputLabel") },
			Placeholder: func() string {
				if compact() {
					return foundationCopy(c.Locale(), "TryOnInputPlaceholderCompact")
				}
				return foundationCopy(c.Locale(), "TryOnInputPlaceholder")
			},
			Icon: icons.Search, Size: button.Small,
		})
		filter.Key("try-on-input")
		state.selection.bind(filter, state.query)
		galleryReduced(true, func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(5), style.Align(style.Center)).Children(func() {
					tag.Tag(liveFoundation("TryOnTagBrand"), tag.Options{Tone: func() tag.Tone { return tag.Brand }}).Key("tag-brand")
					tag.Tag(liveFoundation("TryOnTagReady"), tag.Options{Tone: func() tag.Tone { return tag.Success }}).Key("tag-ok")
					tag.Tag(liveFoundation("TryOnTagReview"), tag.Options{Tone: func() tag.Tone { return tag.Warning }}).Key("tag-warn")
					tag.Tag(liveFoundation("TryOnTagAlert"), tag.Options{Tone: func() tag.Tone { return tag.Danger }}).Key("tag-risk")
				})
				// Reserve a single-line action readout slot so card height stays
				// constant across 2-up and 4-up cards when actions fire.
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(16), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
					ui.Show(func() bool { return state.lastAction.Get().key != "" }, func() {
						foundationLiveText(func() string {
							action := *state.lastAction.Get()
							text := "· " + foundationCopy(c.Locale(), action.key)
							if action.hex != "" {
								text += " " + action.hex
							}
							return text
						}, uitheme.TextMono, foundationTertiary).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
					})
				})
			})
		}, style.Width(style.Fill))
	})
}

func renderTryOnMenu(state *foundationTryOnCardState, name func() string, use func()) {
	c := ui.Current()
	tokens := uitheme.TokensOf()
	overlay := ui.NewMemo(func() string { return uitheme.FormatHex(tokens.Get().Surface.Overlay) })
	groups := func() []menu.MenuGroup {
		locale := c.Locale()
		return []menu.MenuGroup{{
			ID: "scoped-actions", Label: foundationCopy(locale, "TryOnMenuGroup"),
			Items: []menu.Entry{
				{ID: "inspect", Label: foundationCopy(locale, "TryOnMenuInspect"), Icon: icons.Compass(), Value: overlay.Get()},
				{ID: "apply", Label: foundationCopy(locale, "TryOnMenuApply"), Icon: icons.Check()},
				{ID: "clear", Label: foundationCopy(locale, "TryOnMenuReset"), Icon: icons.RotateCcw(), Danger: true},
			},
		}}
	}
	label := liveFoundation("TryOnMenuTrigger")
	menu.DropdownMenu(ui.NewSignal(false), groups, menu.Options{
		Label: label, Title: name,
		Detail: func() string {
			tok := tokens.Get()
			material := "MaterialSolid"
			if tok.PanelMaterial == uitheme.PanelTranslucent && tok.Mode != uitheme.AppearanceBlack {
				material = "MaterialTranslucent"
			}
			return foundationCopy(c.Locale(), material) + " · " + overlay.Get()
		},
		Trigger: button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}},
		OnAction: func(id string) {
			switch id {
			case "inspect":
				state.lastAction.Set(&foundationTryOnAction{key: "TryOnMenuInspect", hex: overlay.Peek()})
			case "apply":
				use()
			case "clear":
				state.query.Set("")
				state.selectedRow.Set(tryOnDeferredRows[0].label)
				state.lastAction.Set(&foundationTryOnAction{})
			}
		},
	}).Key("portal-menu").Label(func() string { return name() + " · " + label() })
}

func tryOnMoss(tok *uitheme.Tokens) uitheme.Tone {
	return uitheme.Tone{
		Text:           tok.Accent.Green.Text.Mix(tok.Accent.Amber.Text, 0.45),
		Mark:           tok.Accent.Green.Mark.Mix(tok.Accent.Amber.Mark, 0.45),
		Surface:        tok.Accent.Green.Surface.Mix(tok.Accent.Amber.Surface, 0.45),
		SurfaceHover:   tok.Accent.Green.SurfaceHover.Mix(tok.Accent.Amber.SurfaceHover, 0.45),
		SurfacePressed: tok.Accent.Green.SurfacePressed.Mix(tok.Accent.Amber.SurfacePressed, 0.45),
		Border:         tok.Accent.Green.Border.Mix(tok.Accent.Amber.Border, 0.45),
		Fill:           tok.Accent.Green.Fill.Mix(tok.Accent.Amber.Fill, 0.45),
		FillHover:      tok.Accent.Green.FillHover.Mix(tok.Accent.Amber.FillHover, 0.45),
		FillPressed:    tok.Accent.Green.FillPressed.Mix(tok.Accent.Amber.FillPressed, 0.45),
		OnFill:         tok.Accent.Green.OnFill,
	}
}

func renderTryOnInkSwatchRow() {
	tokens := uitheme.TokensOf()
	families := []struct {
		name string
		icon *ui.SVG
		tone func(*uitheme.Tokens) uitheme.Tone
	}{
		{"Brand", icons.Pencil(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Brand }},
		{"Blue", icons.Search(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Blue }},
		{"Indigo", icons.Layers(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Indigo }},
		{"Purple", icons.Sparkles(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Purple }},
		{"Teal", icons.Globe(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Teal }},
		{"Green", icons.Terminal(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Green }},
		{"Moss", icons.Cpu(), tryOnMoss},
		{"Amber", icons.FileText(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Amber }},
		{"Rose", icons.Flag(), func(t *uitheme.Tokens) uitheme.Tone { return t.Accent.Rose }},
	}

	ui.Column().Key("ink-swatches").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text(liveFoundation("TryOnInkRowTitle")).Style(tryOnMicro(), style.FontWeight(style.Semibold), style.TextColor(uitheme.Color(foundationTertiary)), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
			foundationLiveText(func() string {
				return fmt.Sprintf("Tint %d%%", int(tokens.Get().DefaultTint.Percent(uitheme.DefaultTintAmount)+0.5))
			}, uitheme.TextMono, foundationTertiary).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true))
		})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(4), style.Align(style.Center)).Children(func() {
			for _, f := range families {
				glyph := func() style.Color {
					t := tokens.Get()
					return t.TintColor(f.tone(t).Mark, t.Text.Tertiary, t.DefaultTint)
				}
				ui.Row().Key("ink-"+strings.ToLower(f.name)).Style(style.Padding(3, 6), style.Gap(4), style.Align(style.Center), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
					return t.ToneSurfaceStyle(t.TintTone(f.tone(t), t.DefaultTint), false)
				})).Tooltip(func() string { return f.name + " · " + uitheme.FormatHex(glyph()) }).Children(func() {
					ui.Icon(f.icon).Style(style.Width(uitheme.IconMicro), style.Height(uitheme.IconMicro), style.TextColor(glyph)).AccessHidden(true)
					ui.Text(f.name).Style(tryOnMicro())
				})
			}
		})
	})
}
