package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFooterBar(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	inDialog bool,
	reduced bool,
	highContrast bool,
	onDismiss func(),
) {
	c.Key("browser-footer")
	footerBg := neutralFace(tok, tok.Surface.Subtle)
	ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
		Background(footerBg).
		BorderWidth(1, 0, 0, 0).BorderColor(dividerColor(tok, highContrast)).
		Padding(10, 14).Gap(8).Children(func() {
		// Resolved target readout on the left + Cancel & Primary CTA on the right.
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
			ui.Column(c).Grow(1).MinWidth(140).Gap(2).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					label := i18n.Text(c, "pathPickerTargetLabel", nil)
					ink := tok.Text.Muted
					if sess.target.willCreate {
						ink = tok.Status.Info.Text
						ui.Icon(c, icons.FolderPlus()).Size(12, 12).TextColor(tok.Status.Info.Mark).Shrink(0).AccessHidden(true)
					} else if sess.target.notFound {
						ink = tok.Status.Warning.Text
						ui.Icon(c, icons.TriangleAlert()).Size(12, 12).TextColor(tok.Status.Warning.Mark).Shrink(0).AccessHidden(true)
					}
					ui.Text(c, label).FontSize(tok.Typography.Micro).FontWeight(600).TextColor(ink).SingleLine()

					if sess.target.willCreate {
						ui.Text(c, "· "+i18n.Text(c, "pathPickerWillCreateHint", nil)).
							FontSize(tok.Typography.Micro).TextColor(tok.Status.Info.Text).
							SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
					} else if sess.target.notFound {
						ui.Text(c, "· "+i18n.Text(c, "pathPickerNotFound", nil)).
							FontSize(tok.Typography.Micro).TextColor(tok.Status.Warning.Text).
							SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
					}
				})

				targetPath := sess.target.path
				if targetPath == "" {
					targetPath = sess.parts.FullTarget
				}
				pathInk := tok.Text.Primary
				if !sess.target.canConfirm {
					pathInk = tok.Text.Muted
				}
				ui.Text(c, targetPath).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(500).
					TextColor(pathInk).SingleLine().MinWidth(0).Ellipsis("…")
			})

			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(8).Children(func() {
				if inDialog || o.OnCancel != nil {
					c.Key("footer-cancel")
					cancelButton := button.Button(c, i18n.Text(c, "pathPickerCancel", nil), button.Options{
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							Disabled:     o.Disabled,
							ReduceMotion: reduced,
						},
					})
					onVisibleClick(cancelButton, func() {
						if onDismiss != nil {
							onDismiss()
						} else if o.OnCancel != nil {
							o.OnCancel()
						}
					})
				}

				confirmLabel := resolveConfirmButtonLabel(c, o, sess.target)
				c.Key("footer-confirm")
				glyph := icons.Check()
				if sess.target.willCreate {
					glyph = icons.FolderPlus()
				}
				confirmBtn := button.Button(c, confirmLabel, button.Options{Icon: glyph, Style: button.Style{
					Variant: button.Primary, Size: button.Small, Disabled: o.Disabled || !sess.target.canConfirm, ReduceMotion: reduced,
				}}).Padding(0, 12)
				if sess.target.willCreate || tok.Traits.FlatRestingSurfaces {
					fill, ink, edge := confirmCTAFace(tok, sess.target.willCreate, confirmBtn.IsDisabled(), confirmBtn.Hovered(), confirmBtn.Pressed())
					confirmBtn.Background(fill).TextColor(ink).BorderColor(edge)
				}
				onVisibleClick(confirmBtn, func() {
					if sess.target.canConfirm {
						confirmItem(state, o, sess.style, sess.target.path, sess.target.isDir, sess.target.willCreate, false)
					}
				})
			})
		})
	})
}

func confirmCTAFace(tok theme.Tokens, willCreate, disabled, hovered, pressed bool) (fill, ink, edge ui.Color) {
	if disabled {
		return tok.Disabled.Surface, tok.Disabled.Text, tok.Disabled.Border
	}
	fill, ink, edge = tok.Action.Primary, tok.Action.OnPrimary, tok.Selection.Border
	hover, press := tok.Action.PrimaryHover, tok.Action.PrimaryPressed
	if willCreate {
		info := tok.Status.Info
		fill, ink, edge = info.Fill, info.OnFill, info.Border
		hover, press = info.FillHover, info.FillPressed
	}
	if tok.Traits.FlatRestingSurfaces || tok.Traits.StrokeElevation {
		outFill, outInk, outEdge := fill, ink, edge
		if tok.Traits.FlatRestingSurfaces {
			outFill, outInk = tok.Surface.Canvas, tok.Text.Primary
		} else {
			switch {
			case pressed:
				outFill = press
			case hovered:
				outFill = hover
			}
		}
		if tok.Traits.StrokeElevation {
			if pressed {
				outEdge = tok.Text.Primary
			} else if hovered {
				outEdge = tok.Border.Strong
			}
		} else {
			outEdge = outFill
		}
		return outFill, outInk, outEdge
	}
	switch {
	case pressed:
		fill = press
	case hovered:
		fill = hover
	}
	return fill, ink, fill
}

func resolveConfirmButtonLabel(c *ui.Context, o Options, target resolvedTarget) string {
	name := truncateLabel(target.name, 22)
	if target.willCreate {
		if name != "" {
			return i18n.Text(c, "pathPickerCreateAndSelect", map[string]any{"name": name})
		}
		return i18n.Text(c, "pathPickerCreateAndSelectGeneric", nil)
	}
	if o.ConfirmLabel != "" {
		return o.ConfirmLabel
	}
	if name != "" {
		return i18n.Text(c, "pathPickerConfirmNamed", map[string]any{"name": name})
	}
	return i18n.Text(c, "pathPickerConfirmDir", nil)
}

func truncateLabel(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-1]) + "…"
}
