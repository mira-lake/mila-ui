package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SwitchRowOptions adds wrapping caller-owned text to the same native switch.
// The whole row is one input target and one Tab stop. Icon is optional leading
// decoration for scanning a settings list and never becomes another input or
// focus stop. Card adds a shared border and selected surface; Warning highlights
// the card border in the warning status mark when Card is enabled; Error is
// associated with the switch and implies Invalid.
type SwitchRowOptions struct {
	// Switch configures the embedded switch track, colors, icons, and busy/locked state.
	Switch SwitchOptions
	// Icon returns an optional decorative leading SVG glyph for scanning settings rows.
	Icon func() *ui.SVG
	// Title supplies the primary row label and accessible name for the switch.
	Title prop.Text
	// Description provides optional wrapping supporting text beneath Title.
	Description prop.Text
	// Error provides optional validation error copy associated with the switch and implies Invalid.
	Error prop.Text
	// Warning highlights the card border in the warning status mark when Card is true.
	Warning prop.Bool
	// Card wraps the row in a bordered surface card that highlights while active.
	Card bool
}

// SwitchRow places descriptive text at the start and the switch at the end.
// Description and error share the title's visible content edge, including in
// cards. The keyboard focus ring stays on the switch track rather than wrapping
// the entire row. Like Switch, a held press is canceled on value change or
// loss of availability. Observe changes with OnChange. Setting OnClick
// replaces the internal click and keyboard handlers.
func SwitchRow(on *ui.Signal[bool], o SwitchRowOptions) ui.Element {
	var readInvalid prop.Bool
	if o.Switch.Invalid != nil || o.Error != nil {
		readInvalid = func() bool {
			return prop.ReadBool(o.Switch.Invalid) || prop.ReadText(o.Error) != ""
		}
	}

	opts := o.Switch
	if o.Title != nil {
		opts.Label = o.Title
	}
	opts.Invalid = readInvalid
	core := buildSwitchCore(on, opts, rowSwitch)
	e := core.el
	e.FocusRing(false)
	e.Style(
		s.MinWidth(0),
		s.Width(s.Fill),
		s.MinHeight(36),
		s.Gap(theme.SpaceSection),
		s.Align(s.Start),
	)
	if o.Card {
		e.Style(s.Dynamic(func() s.Attr {
			tok := core.tokens.Get()
			unavailable := core.effectiveDisabled.Get()
			bg := s.Transparent
			border := tok.Border.Control
			if unavailable {
				bg = tok.Disabled.Surface
				border = tok.Disabled.Border
			} else if core.readOn() {
				bg = tok.Surface.Base
			}
			if !unavailable && prop.ReadBool(o.Warning) {
				border = tok.Status.Warning.Mark
			}
			return s.Of(
				s.Padding(theme.SpaceControl),
				s.Radius(tok.Radius.Control),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(border),
				s.Background(bg),
				s.Disabled(s.Background(tok.Disabled.Surface), s.BorderColor(tok.Disabled.Border)),
			)
		}))
	} else {
		e.Style(
			s.Padding(0),
			s.Radius(theme.RadiusPill),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Background(s.Transparent),
		)
	}

	e.Children(func() {
		ui.Row().Style(
			s.MinWidth(0),
			s.Grow(1),
			s.Gap(theme.SpaceControl),
			s.Align(s.Start),
		).Children(func() {
			if o.Icon != nil {
				ui.Show(func() bool { return o.Icon() != nil }, func() {
					ui.Box().Style(
						s.Height(36),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.NoShrink(true),
					).Children(func() {
						ui.DynamicOn(o.Icon, func(g *ui.SVG) {
							if g == nil {
								return
							}
							ui.Icon(g).Style(
								s.Width(theme.IconLarge),
								s.Height(theme.IconLarge),
								s.Dynamic(func() s.Attr {
									tok := core.tokens.Get()
									if core.effectiveDisabled.Get() {
										return s.TextColor(tok.Disabled.Text)
									}
									return s.Of(s.TextColor(tok.Text.Muted), s.Disabled(s.TextColor(tok.Disabled.Text)))
								}),
							).AccessHidden(true)
						})
					})
				})
			}

			ui.Column().Style(
				s.MinWidth(0),
				s.Grow(1),
				s.PaddingY(7),
				s.Gap(theme.SpaceMicro),
			).Children(func() {
				titleEl := mount.Text(o.Title,
					paintutil.BodySize(core.tokens),
					s.FontWeight(500),
					s.LineHeight(1.5),
					s.Dynamic(func() s.Attr {
						tok := core.tokens.Get()
						if core.effectiveDisabled.Get() {
							return s.TextColor(tok.Disabled.Text)
						}
						return s.Of(s.TextColor(tok.Text.Primary), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}),
				)
				e.LabelledBy(titleEl)
				titleEl.OnPress(func(down bool) {
					// LabelledBy forwards a click even if input was suppressed before release.
					if g := core.gesture; !down && g != nil && g.phase == gestureObserved {
						g.reset()
						g.suppressClickOnce()
					}
				})

				if o.Description != nil {
					hasDesc := ui.NewMemo(func() bool { return o.Description() != "" })
					help := ui.Text(o.Description).Style(
						paintutil.CaptionSize(core.tokens),
						s.LineHeight(1.6),
						s.Dynamic(func() s.Attr {
							tok := core.tokens.Get()
							if core.effectiveDisabled.Get() {
								return s.TextColor(tok.Disabled.Text)
							}
							return s.Of(s.TextColor(tok.Text.Muted), s.Disabled(s.TextColor(tok.Disabled.Text)))
						}),
					).Hidden(func() bool { return !hasDesc.Get() })
					e.DescribedBy(help)
				}

				if o.Error != nil {
					hasErr := ui.NewMemo(func() bool { return o.Error() != "" })
					errEl := ui.Text(o.Error).Style(
						paintutil.DangerCaption(core.tokens),
						s.LineHeight(1.6),
					).Hidden(func() bool { return !hasErr.Get() })
					e.ErrorMessage(errEl)
				}
			})
		})

		ui.Box().Style(
			s.Height(36),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			mountSwitchFace(core, true)
		})
	})

	return e
}
