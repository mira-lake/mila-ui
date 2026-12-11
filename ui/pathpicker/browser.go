package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Browser mounts a path browser. Retain one State per picker.
func Browser(state *State, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	g := mountGate(root)
	key, current := trackOwner(func() owner { return owner{state: source(state, o.StateFunc)} })
	root.Children(func() {
		ui.DynamicOn(key.Get, func(id owner) {
			if id.state == nil {
				return
			}
			h := bind(g, id, current, InputOptions{Options: o})
			renderBrowserSurface(h, nil)
		})
	})
	return root
}

func renderBrowserSurface(h *binding, onDismiss func()) {
	c, state := h.c, h.state
	inDialog := onDismiss != nil
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Disabled(func() bool { return h.view.Get().Disabled }).DimDisabled(false)
	if inDialog {
		root.Style(s.Grow(1), s.MinHeight(0))
	} else {
		root.Style(s.Dynamic(func() s.Attr {
			v := h.view.Get()
			w := s.Fill
			if v.Width > 0 {
				w = s.Length(uimath.FinitePositiveOr(v.Width, defaultDialogWidth))
			}
			return s.Of(v.tok.PanelStyle(), s.Height(uimath.FinitePositiveOr(v.Height, defaultBrowserHeight)), s.MaxWidth(w), s.Overflow(s.Clip))
		}))
	}
	narrow := ui.NewMemo(func() bool {
		w := c.Size().Get().Width
		if width := h.view.Get().Width; width > 0 {
			w = min(width, w)
		}
		return w > 0 && w < narrowBreakpoint
	})
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Padding(12, 14, 8, 14), s.Gap(8), s.BorderWidth(0, 0, 1, 0), s.Dynamic(func() s.Attr {
			v := h.view.Get()
			tok := *v.tok
			bg := tok.Surface.Subtle
			if inDialog {
				bg = tok.Surface.Overlay
			}
			return s.Of(s.Background(neutralFace(tok, bg)), s.BorderColor(dividerColor(tok, v.high)))
		})).Children(func() {
			ui.DynamicOn(h.view.Get, func(v *view) { renderBrowserTitleRow(c, state, v.Options, *v.tok, inDialog, v.reduced, onDismiss) })
			renderOmnibar(h, inDialog)
			ui.DynamicOn(h.view.Get, func(v *view) {
				renderBreadcrumbAndTools(c, state, v.Options, *v.tok, &v.sess, v.reduced, !inDialog && v.Title == "" && v.ContextSubtitle == "")
			})
		})
		ui.Dynamic(func() {
			v := h.view.Get()
			if narrow.Get() && hasPlaces(v.Options) {
				renderPlacesStrip(c, state, v.Options, *v.tok, &v.sess, v.high)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			ui.Dynamic(func() {
				v := h.view.Get()
				if !narrow.Get() && hasPlaces(v.Options) {
					renderPlacesRail(c, state, v.Options, *v.tok, &v.sess, v.high)
				}
			})
			renderDirectoryViewport(h, false, nil)
		})
		ui.DynamicOn(h.view.Get, func(v *view) {
			if inDialog || !v.HideFooter {
				renderFooterBar(c, state, v.Options, *v.tok, &v.sess, inDialog, v.reduced, v.high, onDismiss)
			}
		})
	})
}

func renderBrowserTitleRow(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	inDialog bool,
	reduced bool,
	onDismiss func(),
) bool {
	title := o.Title
	if title == "" && inDialog {
		if o.Mode == ModeFile {
			title = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTitleFile", nil)
		} else {
			title = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTitleDir", nil)
		}
	}
	if title == "" && o.ContextSubtitle == "" && !inDialog {
		return false
	}

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontSize(tok.Typography.Subheading), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
		}
		if o.ContextSubtitle != "" {
			tag.Tag(o.ContextSubtitle, tag.Options{
				Size: tag.TagMicro,
				Pill: true,
			}).Style(s.Shrink(1), s.MinHeight(22), s.Padding(0, 8), s.Background(neutralFace(tok, tok.Surface.Base)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
		}
		ui.Spacer().Style(s.MinWidth(4))
		ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(4)).Children(func() {
			renderPathPickerHelpTip(c, state, o, reduced, 26)
			if inDialog && onDismiss != nil {
				closeButton := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "dialogClose", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: reduced,
				}).Style(s.Width(26), s.Height(26))
				o.host.click(closeButton, onDismiss)
			}
		})
	})
	return true
}
