package pathpicker

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Refreshing a listing can replace thousands of entries without changing
// the confirmation target. Keep the control and its keyboard focus in place
// for that case, but retire held clicks when the target itself changes.
type footerView struct {
	style                            pathcore.Style
	target                           resolvedTarget
	fullTarget, confirmLabel, locale string
	direction                        ui.Direction
	tokens                           uint64
	disabled                         bool
}

func bindFooter(h *binding, onDismiss func(), kind listingKind) {
	ui.DynamicOn(func() footerView {
		v := h.view.Get()
		return footerView{style: v.sess.style, target: v.sess.target, fullTarget: v.sess.parts.FullTarget,
			confirmLabel: v.confirmLabel, locale: i18n.ResolveLocaleIn(h.c), direction: h.c.Direction(),
			tokens: paintutil.TokenStamp(h.gate.tokens.Get()), disabled: v.disabled}
	}, func(v footerView) { renderFooterBar(h, v, onDismiss, kind) })
}

func renderFooterBar(h *binding, v footerView, onDismiss func(), kind listingKind) {
	c, o := h.c, h.opts.Options
	tokens := h.gate.tokens
	inDialog := onDismiss != nil
	browser := kind == browserList
	foot := ui.Column().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Shrink(0),
		s.Background(func() s.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Surface.Subtle) }),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		s.Padding(10, 14), s.Gap(8),
	)
	if browser {
		foot.Style(s.Padding(12, 16))
	}
	foot.Children(func() {
		// Resolved target readout on the left + Cancel & Primary CTA on the right.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
			targetPath := v.target.Path
			if targetPath == "" {
				targetPath = v.fullTarget
			}
			willCreate := v.target.WillCreate
			notFound := v.target.NotFound
			canConfirm := v.target.CanConfirm
			readout := func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					label := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTargetLabel", nil)
					if willCreate {
						ui.Icon(icons.FolderPlus()).Style(s.Width(12), s.Height(12), s.TextColor(func() s.Color { return tokens.Get().Status.Info.Mark }), s.Shrink(0)).AccessHidden(true)
					} else if notFound {
						ui.Icon(icons.TriangleAlert()).Style(s.Width(12), s.Height(12), s.TextColor(func() s.Color { return tokens.Get().Status.Warning.Mark }), s.Shrink(0)).AccessHidden(true)
					}
					ui.Text(label).Style(paintutil.MicroSize(tokens), s.FontWeight(600), s.TextColor(func() s.Color {
						tok := tokens.Get()
						if willCreate {
							return tok.Status.Info.Text
						}
						if notFound {
							return tok.Status.Warning.Text
						}
						return tok.Text.Muted
					}), s.SingleLine(true))

					if willCreate {
						ui.Text("· "+i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerWillCreateHint", nil)).Style(
							paintutil.MicroSize(tokens),
							s.TextColor(func() s.Color { return tokens.Get().Status.Info.Text }),
							s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
						)
					} else if notFound {
						ui.Text("· "+i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFound", nil)).Style(
							paintutil.MicroSize(tokens),
							s.TextColor(func() s.Color { return tokens.Get().Status.Warning.Text }),
							s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
						)
					}
				})

				if browser {
					descriptions.PathValue(targetPath, descriptions.PathValueOptions{Compact: true})
					return
				}
				ui.Text(targetPath).Style(
					s.Font(func() string { return tokens.Get().Typography.MonoFont }),
					paintutil.CaptionSize(tokens),
					s.FontWeight(500),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						if !canConfirm {
							return tok.Text.Muted
						}
						return tok.Text.Primary
					}),
					s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"),
				)
			}
			if browser {
				ui.Row().Style(s.Grow(1), s.MinWidth(140), s.Gap(10), s.Align(s.Center)).Children(func() {
					if !v.target.IsDir && o.Mode == ModeFile {
						icons.DrawFileType(targetPath, 20, o.IconTint)
					} else {
						icons.DrawFolder(true, 20, o.IconTint)
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(readout)
				})
			} else {
				ui.Column().Style(s.Grow(1), s.MinWidth(140), s.Gap(2)).Children(readout)
			}

			ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(8)).Children(func() {
				if inDialog || o.OnCancel != nil {
					cancelButton := button.Button(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCancel", nil), button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
					}).Disabled(v.disabled)
					h.click(cancelButton, func() {
						if onDismiss != nil {
							onDismiss()
						} else if o.OnCancel != nil {
							o.OnCancel()
						}
					})
				}

				confirmLabel := resolveConfirmButtonLabel(c, v.confirmLabel, v.target)

				confirm := button.Options{Icon: icons.Check, Style: button.Style{
					Variant: button.Primary, Size: button.Small,
				}}
				if willCreate {
					confirm.Icon = icons.FolderPlus
				} else if browser {
					confirm.Icon, confirm.EndIcon = nil, icons.CornerDownLeft
					if peekDirection(c) == ui.RightToLeft {
						confirm.EndIcon = icons.CornerDownRight
					}
				}
				ctaDisabled := v.disabled || !canConfirm
				confirmBtn := button.Button(confirmLabel, confirm).Disabled(ctaDisabled).Style(s.Padding(0, 12))
				tok := tokens.Peek()
				flat := tok.Traits.FlatRestingSurfaces
				if willCreate || flat {
					confirmBtn.Style(confirmCTAStyle(*tok, willCreate, ctaDisabled, flat))
				}
				h.click(confirmBtn, func() {
					if canConfirm {
						confirmItem(h, v.style, v.target.Path, v.target.IsDir, willCreate, false)
					}
				})
			})
		})
	})
}

func confirmCTAStyle(tok theme.Tokens, willCreate, disabled, flat bool) s.Attr {
	restFill, restInk, restEdge := confirmCTAFace(tok, willCreate, disabled, flat, false, false)
	hoverFill, hoverInk, hoverEdge := confirmCTAFace(tok, willCreate, disabled, flat, true, false)
	pressFill, pressInk, pressEdge := confirmCTAFace(tok, willCreate, disabled, flat, true, true)
	return s.Of(
		s.Background(restFill), s.TextColor(restInk), s.BorderColor(restEdge),
		s.Hover(s.Background(hoverFill), s.TextColor(hoverInk), s.BorderColor(hoverEdge)),
		s.Pressed(s.Background(pressFill), s.TextColor(pressInk), s.BorderColor(pressEdge)),
	)
}

func confirmCTAFace(tok theme.Tokens, willCreate, disabled, flat, hovered, pressed bool) (fill, ink, edge s.Color) {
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
	if flat {
		outEdge := edge
		if pressed {
			outEdge = tok.Text.Primary
		} else if hovered {
			outEdge = tok.Border.Strong
		}
		return tok.Surface.Canvas, tok.Text.Primary, outEdge
	}
	switch {
	case pressed:
		fill = press
	case hovered:
		fill = hover
	}
	return fill, ink, fill
}

func resolveConfirmButtonLabel(c *ui.Context, confirmLabel string, target resolvedTarget) string {
	name := truncateLabel(target.Name, 22)
	if target.WillCreate {
		if name != "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateAndSelect", map[string]any{"name": name})
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateAndSelectGeneric", nil)
	}
	if confirmLabel != "" {
		return confirmLabel
	}
	if name != "" {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerConfirmNamed", map[string]any{"name": name})
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerConfirmDir", nil)
}

func truncateLabel(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	// Keep the last rune unless there is another one beyond the limit.
	count, cut := 0, 0
	for offset := range s {
		if count == maxRunes {
			prefix := s[:cut]
			if utf8.ValidString(prefix) {
				return prefix + "…"
			}
			// Each malformed byte used to contribute one replacement rune.
			var label strings.Builder
			for _, r := range prefix {
				label.WriteRune(r)
			}
			label.WriteRune('…')
			return label.String()
		}
		count++
		if count == maxRunes {
			cut = offset
		}
	}
	return s
}
