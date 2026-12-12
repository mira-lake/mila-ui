package pathpicker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Browser mounts a path browser. Retain one State per picker.
// A nil state without StateFunc returns an empty element.
func Browser(state *State, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	g := mountGate(root)
	key, current := trackOwner(func() owner { return owner{state: readers.Resolve(state, o.StateFunc)} })
	root.Children(func() {
		mount.Keyed(key.Get, func(id owner) {
			if id.state == nil {
				return
			}
			h := bind(g, id, current, InputOptions{Options: o})
			renderBrowserSurface(h, nil)
		})
	})
	return root
}

func browserRoot(h *binding, inDialog bool) ui.Element {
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
	return root
}

func renderInputDialog(h *binding, onDismiss func()) {
	c, state := h.c, h.state
	root := browserRoot(h, true)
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
			bg := tok.Surface.Overlay
			return s.Of(s.Background(neutralFace(tok, bg)), s.BorderColor(dividerColor(tok, v.high)))
		})).Children(func() {
			ui.DynamicOn(h.view.Get, func(v *view) { renderBrowserTitleRow(h, v, onDismiss, draftList, false) })
			renderOmnibar(h, true, draftList, h.view)
			ui.DynamicOn(h.view.Get, func(v *view) {
				renderBreadcrumbBar(h, v, draftList)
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
					renderPlacesRail(h, v, draftList)
				}
			})
			renderDirectoryViewport(h, false, nil)
		})
		ui.DynamicOn(h.view.Get, func(v *view) {
			renderFooterBar(h, v, onDismiss, draftList)
		})
	})
}

// Selection and host receipts can change the listing while the navigation
// controls stay the same. Keep those buttons, their focus and scroll positions
// mounted. The summary and footer follow the live target separately.
func browserNavigation(h *binding) ui.Reader[*view] {
	type navigation struct {
		dir, home, title, subtitle, locale                          string
		style                                                       pathcore.Style
		mode                                                        Mode
		policy                                                      CreatePolicy
		status                                                      pathcore.LoadStatus
		direction                                                   ui.Direction
		disabled, reduced, high, creating, hidden, filtered, reveal bool
	}
	var last navigation
	var previous *view
	return ui.NewMemo(func() *view {
		v := h.view.Get()
		next := navigation{
			dir: v.sess.parts.Dir, home: v.HomePath, title: v.Title, subtitle: v.ContextSubtitle, locale: h.c.Locale(),
			style: v.sess.style, mode: v.Mode, policy: v.CreatePolicy, status: h.state.dir.Status,
			direction: h.c.Direction(), disabled: v.Disabled, reduced: v.reduced, high: v.high,
			creating: h.state.create.Open, hidden: h.state.showHidden, filtered: v.sess.parts.Query != "",
			reveal: pathcore.ShouldRevealHidden(false, v.sess.parts.Query),
		}
		// Hosts may edit lists in place. Keep an independent copy, but
		// don't allocate new lists on every change of selection.
		if previous != nil && previous.tok == v.tok && next == last && slices.Equal(previous.Shortcuts, v.Shortcuts) &&
			slices.Equal(previous.Favorites, v.Favorites) && slices.Equal(previous.Recent, v.Recent) {
			return previous
		}
		snapshot := *v
		snapshot.sess.items = nil
		snapshot.Shortcuts = slices.Clone(v.Shortcuts)
		snapshot.Favorites = slices.Clone(v.Favorites)
		snapshot.Recent = slices.Clone(v.Recent)
		previous, last = &snapshot, next
		return previous
	})
}

func renderBrowserSurface(h *binding, onDismiss func()) {
	root := browserRoot(h, onDismiss != nil)
	size := root.Size()
	nav := browserNavigation(h)
	narrow := ui.NewMemo(func() bool {
		width := size.Get().Width
		if width <= 0 {
			width = h.c.Size().Get().Width
			if w := h.view.Get().Width; w > 0 {
				width = min(width, w)
			}
		}
		return width < narrowBreakpoint
	})
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(12, 16), s.Gap(10)).Children(func() {
			ui.Dynamic(func() { renderBrowserTitleRow(h, nav.Get(), onDismiss, browserList, narrow.Get()) })
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
				renderOmnibar(h, onDismiss != nil, browserList, nav)
				ui.Dynamic(func() {
					v := nav.Get()
					if onDismiss != nil || v.Title == "" && v.ContextSubtitle == "" {
						renderDirectoryTools(h, v, browserList, narrow.Get())
						if onDismiss == nil {
							renderPathPickerHelpTip(h.c, h.state, v.Options, v.reduced, 24)
						}
					}
				})
			})
			ui.Dynamic(func() {
				v := nav.Get()
				if narrow.Get() && hasPlaces(v.Options) {
					renderPlacesStrip(h.c, h.state, v.Options, *v.tok, &v.sess, v.high)
				}
			})
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip), s.BorderWidth(theme.BorderWidthBase), s.Dynamic(func() s.Attr {
				v := h.view.Get()
				return s.Of(s.Background(v.tok.Surface.Raised), s.BorderColor(v.tok.Border.Subtle), s.Radius(v.tok.Radius.Control))
			})).Children(func() {
				ui.DynamicOn(nav.Get, func(v *view) { renderBreadcrumbBar(h, v, browserList) })
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					ui.Dynamic(func() {
						v := nav.Get()
						if !narrow.Get() && hasPlaces(v.Options) {
							renderPlacesRail(h, v, browserList)
						}
					})
					renderListing(h, browserList, nil)
				})
			})
		})
		ui.DynamicOn(h.view.Get, func(v *view) {
			if onDismiss != nil || !v.HideFooter {
				renderFooterBar(h, v, onDismiss, browserList)
			}
		})
	})
}

func renderBrowserTitleRow(h *binding, v *view, onDismiss func(), kind listingKind, narrow bool) {
	c, state, o, tok, reduced := h.c, h.state, v.Options, *v.tok, v.reduced
	inDialog := onDismiss != nil
	title := o.Title
	if title == "" && inDialog {
		if o.Mode == ModeFile {
			title = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTitleFile", nil)
		} else {
			title = i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTitleDir", nil)
		}
	}
	if title == "" && o.ContextSubtitle == "" && !inDialog {
		return
	}

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
		if kind == browserList {
			ui.Icon(icons.FolderOpen()).Style(s.Size(20), s.TextColor(tok.Accent.Blue.Text), s.Shrink(0)).AccessHidden(true)
		}
		if title != "" {
			heading := ui.Text(title).Style(s.FontSize(tok.Typography.Subheading), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
			if narrow {
				heading.Style(s.Shrink(0), s.MaxWidth(s.Percent(48)))
			}
		}
		if kind == browserList && o.ContextSubtitle != "" {
			ui.Text(o.ContextSubtitle).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
		} else if o.ContextSubtitle != "" {
			tag.Tag(o.ContextSubtitle, tag.Options{
				Size: tag.TagMicro,
				Pill: true,
			}).Style(s.Shrink(1), s.MinHeight(22), s.Padding(0, 8), s.Background(neutralFace(tok, tok.Surface.Base)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
		}
		ui.Spacer().Style(s.MinWidth(4))
		if !inDialog {
			renderDirectoryTools(h, v, kind, narrow)
		}
		ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(4)).Children(func() {
			renderPathPickerHelpTip(c, state, o, reduced, 26)
			if inDialog {
				closeButton := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "dialogClose", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: reduced,
				}).Style(s.Width(26), s.Height(26))
				o.host.click(closeButton, onDismiss)
			}
		})
	})
}
