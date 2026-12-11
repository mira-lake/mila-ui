package pathpicker

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFooterBar(h *binding, v *view, onDismiss func(), kind listingKind) {
	c, state, o, tok, sess := h.c, h.state, v.Options, *v.tok, &v.sess
	inDialog, reduced, highContrast := onDismiss != nil, v.reduced, v.high
	browser := kind == browserList
	footerBg := neutralFace(tok, tok.Surface.Subtle)
	foot := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Background(footerBg), s.BorderWidth(1, 0, 0, 0), s.BorderColor(dividerColor(tok, highContrast)), s.Padding(10, 14), s.Gap(8))
	if browser {
		foot.Style(s.Padding(12, 16))
	}
	foot.Children(func() {
		// Resolved target readout on the left + Cancel & Primary CTA on the right.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
			targetPath := sess.target.Path
			if targetPath == "" {
				targetPath = sess.parts.FullTarget
			}
			readout := func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					label := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTargetLabel", nil)
					ink := tok.Text.Muted
					if sess.target.WillCreate {
						ink = tok.Status.Info.Text
						ui.Icon(icons.FolderPlus()).Style(s.Width(12), s.Height(12), s.TextColor(tok.Status.Info.Mark), s.Shrink(0)).AccessHidden(true)
					} else if sess.target.NotFound {
						ink = tok.Status.Warning.Text
						ui.Icon(icons.TriangleAlert()).Style(s.Width(12), s.Height(12), s.TextColor(tok.Status.Warning.Mark), s.Shrink(0)).AccessHidden(true)
					}
					ui.Text(label).Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.TextColor(ink), s.SingleLine(true))

					if sess.target.WillCreate {
						ui.Text("· "+i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerWillCreateHint", nil)).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Status.Info.Text), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
					} else if sess.target.NotFound {
						ui.Text("· "+i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFound", nil)).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Status.Warning.Text), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
					}
				})

				if browser {
					descriptions.PathValue(targetPath, descriptions.PathValueOptions{Compact: true})
					return
				}
				pathInk := tok.Text.Primary
				if !sess.target.CanConfirm {
					pathInk = tok.Text.Muted
				}
				ui.Text(targetPath).Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(pathInk), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
			}
			if browser {
				ui.Row().Style(s.Grow(1), s.MinWidth(140), s.Gap(10), s.Align(s.Center)).Children(func() {
					if !sess.target.IsDir && o.Mode == ModeFile {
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
							Variant:      button.Quiet,
							Size:         button.Small,
							Disabled:     o.Disabled,
							ReduceMotion: reduced,
						},
					})
					o.host.click(cancelButton, func() {
						if onDismiss != nil {
							onDismiss()
						} else if o.OnCancel != nil {
							o.OnCancel()
						}
					})
				}

				confirmLabel := resolveConfirmButtonLabel(c, o, sess.target)

				confirm := button.Options{Icon: icons.Check(), Style: button.Style{
					Variant: button.Primary, Size: button.Small, Disabled: o.Disabled || !sess.target.CanConfirm, ReduceMotion: reduced,
				}}
				if sess.target.WillCreate {
					confirm.Icon = icons.FolderPlus()
				} else if browser {
					confirm.Icon, confirm.EndIcon = nil, icons.CornerDownLeft()
					if ui.Untrack(c.Direction) == ui.RightToLeft {
						confirm.EndIcon = icons.CornerDownRight()
					}
				}
				confirmBtn := button.Button(confirmLabel, confirm).Style(s.Padding(0, 12))
				if sess.target.WillCreate || tok.Traits.FlatRestingSurfaces {
					face := func(hover, press bool) s.Attr {
						fill, ink, edge := confirmCTAFace(tok, sess.target.WillCreate, o.Disabled || !sess.target.CanConfirm, hover, press)
						return s.Of(s.Background(fill), s.TextColor(ink), s.BorderColor(edge))
					}
					confirmBtn.Style(face(false, false), s.Hover(face(true, false)), s.Pressed(face(true, true)))
				}
				o.host.click(confirmBtn, func() {
					if sess.target.CanConfirm {
						confirmItem(state, o, sess.style, sess.target.Path, sess.target.IsDir, sess.target.WillCreate, false)
					}
				})
			})
		})
	})
}

func confirmCTAFace(tok theme.Tokens, willCreate, disabled, hovered, pressed bool) (fill, ink, edge s.Color) {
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
	name := truncateLabel(target.Name, 22)
	if target.WillCreate {
		if name != "" {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateAndSelect", map[string]any{"name": name})
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateAndSelectGeneric", nil)
	}
	if o.ConfirmLabel != "" {
		return o.ConfirmLabel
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
