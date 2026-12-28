package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Browser mounts a path browser. Retain one State per picker.
// A nil state or closed state returns an empty element.
func Browser(state *State, o Options) ui.Element {
	if state == nil || state.closed {
		return ui.Element{}
	}
	w := s.Fill
	if o.Width > 0 {
		w = s.Length(uimath.FinitePositiveOr(o.Width, defaultDialogWidth))
	}
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(uimath.FinitePositiveOr(o.Height, defaultBrowserHeight)),
		s.MaxWidth(w),
		s.Overflow(s.Clip),
	).DimDisabled(false)
	g := mountGate(root)
	root.Style(paintutil.Panel(g.tokens))
	h := bind(g, state, nil, nil, nil, InputOptions{Options: o})
	mountBrowserSurface(h, root, nil)
	return root
}

func renderBrowserSurface(h *binding, onDismiss func()) {
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Grow(1), s.MinHeight(0)).
		Disabled(func() bool { return h.view.Get().disabled }).DimDisabled(false)
	mountBrowserSurface(h, container, onDismiss)
}

func renderInputDialog(h *binding, onDismiss func()) {
	tokens := h.gate.tokens
	nav := browserNavigation(h)
	places := browserPlaces(h)
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Grow(1), s.MinHeight(0)).
		Disabled(func() bool { return h.view.Get().disabled }).DimDisabled(false)
	narrow := browserNarrow(h, container, true)
	container.Children(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Padding(12, 14, 8, 14), s.Gap(8),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			s.Background(func() s.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Surface.Overlay) }),
			s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		).Children(func() {
			renderBrowserTitleRow(h, onDismiss, draftList, nil, nil)
			renderOmnibar(h, true, draftList)
			ui.DynamicOn(nav.Get, func(v *view) {
				renderBreadcrumbBar(h, v, draftList)
			})
		})
		ui.Show(narrow.Get, func() {
			ui.DynamicOn(places.Get, func(p *placesSnapshot) {
				if p.hasPlaces() {
					renderPlacesStrip(h, p)
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			ui.Show(func() bool { return !narrow.Get() }, func() {
				ui.DynamicOn(places.Get, func(p *placesSnapshot) {
					if p.hasPlaces() {
						renderPlacesRail(h, p, draftList)
					}
				})
			})
			renderDirectoryViewport(h, false, nil)
		})
		bindFooter(h, onDismiss, draftList)
	})
}

// Track only structural breadcrumb inputs so selection, places, header copy,
// loading status, and toolbar states never remount the breadcrumb bar.
func browserNavigation(h *binding) ui.Reader[*view] {
	type navigation struct {
		dir, home string
		style     pathcore.Style
		direction ui.Direction
	}
	var last navigation
	var previous *view
	return ui.NewMemo(func() *view {
		v := h.view.Get()
		next := navigation{
			dir:       v.sess.parts.Dir,
			home:      v.homePath,
			style:     v.sess.style,
			direction: h.gate.dir.Get(),
		}
		if previous != nil && next == last {
			return previous
		}
		snapshot := *v
		snapshot.sess.listing = &emptyListing
		snapshot.shortcuts = nil
		snapshot.favorites = nil
		snapshot.recent = nil
		previous, last = &snapshot, next
		return previous
	})
}

func browserNarrow(h *binding, container ui.Element, dialog bool) ui.Reader[bool] {
	size := container.Size()
	return ui.NewMemo(func() bool {
		width := size.Get().Width
		if width <= 0 {
			width = h.c.Size().Get().Width
			if dialog {
				width = max(0, width-24)
			}
			if w := h.opts.Width; w > 0 {
				width = min(width, w)
			}
		}
		return width < narrowBreakpoint
	})
}

func mountBrowserSurface(h *binding, container ui.Element, onDismiss func()) {
	nav := browserNavigation(h)
	places := browserPlaces(h)
	inDialog := onDismiss != nil
	var showHeader ui.Reader[bool]
	if !inDialog {
		showHeader = ui.NewMemo(func() bool {
			v := h.view.Get()
			return v.title != "" || v.contextSubtitle != ""
		})
	}
	narrow := browserNarrow(h, container, inDialog)
	container.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(12, 16), s.Gap(10)).Children(func() {
			renderBrowserTitleRow(h, onDismiss, browserList, narrow, showHeader)
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
				renderOmnibar(h, inDialog, browserList)
				if inDialog {
					renderDirectoryTools(h, browserList, narrow)
				} else {
					ui.Show(func() bool { return !showHeader.Get() }, func() {
						renderDirectoryTools(h, browserList, narrow)
						renderPathPickerHelpTip(h, 24)
					})
				}
			})
			ui.Show(narrow.Get, func() {
				ui.DynamicOn(places.Get, func(p *placesSnapshot) {
					if p.hasPlaces() {
						renderPlacesStrip(h, p)
					}
				})
			})
			ui.Column().Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip),
				paintutil.SurfaceRaised(h.gate.tokens),
				paintutil.SubtleBorder(h.gate.tokens),
				paintutil.ControlRadius(h.gate.tokens),
			).Children(func() {
				ui.DynamicOn(nav.Get, func(v *view) { renderBreadcrumbBar(h, v, browserList) })
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					ui.Show(func() bool { return !narrow.Get() }, func() {
						ui.DynamicOn(places.Get, func(p *placesSnapshot) {
							if p.hasPlaces() {
								renderPlacesRail(h, p, browserList)
							}
						})
					})
					renderListing(h, browserList, nil)
				})
			})
		})
		if inDialog || !h.opts.HideFooter {
			bindFooter(h, onDismiss, browserList)
		}
	})
}

func renderBrowserTitleRow(h *binding, onDismiss func(), kind listingKind, narrow ui.Reader[bool], showHeader ui.Reader[bool]) {
	c := h.c
	tokens := h.gate.tokens
	inDialog := onDismiss != nil
	hasTitle := ui.NewMemo(func() bool { return inDialog || h.view.Get().title != "" })
	hasSubtitle := ui.NewMemo(func() bool { return h.view.Get().contextSubtitle != "" })

	renderRow := func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
			if kind == browserList {
				ui.Icon(icons.FolderOpen()).Style(
					s.Size(20),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						if h.view.Get().disabled {
							return tok.Disabled.Icon
						}
						return tok.Accent.Blue.Text
					}),
					s.Shrink(0),
				).AccessHidden(true)
			}
			ui.Show(hasTitle, func() {
				titleText := func() string {
					if t := h.view.Get().title; t != "" {
						return t
					}
					if !inDialog {
						return ""
					}
					if h.opts.Mode == ModeFile {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTitleFile", nil)
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerTitleDir", nil)
				}
				heading := ui.Text(titleText).Style(
					s.FontSize(func() float32 { return tokens.Get().Typography.Subheading }),
					s.FontWeight(600),
					paintutil.PrimaryText(tokens),
					s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
				)
				if narrow != nil {
					heading.Style(s.When(narrow.Get, s.Shrink(0), s.MaxWidth(s.Percent(48))))
				}
			})
			ui.Show(hasSubtitle, func() {
				subtitleText := func() string { return h.view.Get().contextSubtitle }
				if kind == browserList {
					ui.Text(subtitleText).Style(
						paintutil.CaptionSize(tokens),
						paintutil.MutedText(tokens),
						s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
					)
				} else {
					tag.Tag(subtitleText, tag.Options{
						Size: tag.Micro,
						Pill: true,
					}).Style(
						s.Shrink(1), s.MinHeight(22), s.Padding(0, 8),
						s.Background(func() s.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Surface.Base) }),
						paintutil.SubtleBorder(tokens),
					)
				}
			})
			ui.Spacer().Style(s.MinWidth(4))
			if !inDialog {
				renderDirectoryTools(h, kind, narrow)
			}
			ui.Row().Style(s.Shrink(0), s.Align(s.Center), s.Gap(4)).Children(func() {
				renderPathPickerHelpTip(h, 26)
				if inDialog {
					overlaychrome.CloseButton(c, "dialogClose", func() {
						if h.allowed() {
							onDismiss()
						}
					}).Style(s.Width(26), s.Height(26))
				}
			})
		})
	}

	if showHeader != nil {
		ui.Show(showHeader.Get, renderRow)
		return
	}
	renderRow()
}
