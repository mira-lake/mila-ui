package pathpicker

import (
	"slices"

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
	c := h.c
	tokens := h.gate.tokens
	nav := browserNavigation(h)
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Grow(1), s.MinHeight(0)).
		Disabled(func() bool { return nav.Get().disabled }).DimDisabled(false)
	narrow := ui.NewMemo(func() bool {
		w := c.Size().Get().Width
		if width := h.opts.Width; width > 0 {
			w = min(width, w)
		}
		return w > 0 && w < narrowBreakpoint
	})
	container.Children(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Padding(12, 14, 8, 14), s.Gap(8),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			s.Background(func() s.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Surface.Overlay) }),
			s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		).Children(func() {
			ui.DynamicOn(nav.Get, func(v *view) { renderBrowserTitleRow(h, v, onDismiss, draftList, nil) })
			renderOmnibar(h, true, draftList, nav)
			ui.DynamicOn(nav.Get, func(v *view) {
				renderBreadcrumbBar(h, v, draftList)
			})
		})
		ui.Show(narrow, func() {
			ui.DynamicOn(nav.Get, func(v *view) {
				if hasPlaces(v) {
					renderPlacesStrip(h, v)
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			ui.Show(func() bool { return !narrow.Get() }, func() {
				ui.DynamicOn(nav.Get, func(v *view) {
					if hasPlaces(v) {
						renderPlacesRail(h, v, draftList)
					}
				})
			})
			renderDirectoryViewport(h, false, nil)
		})
		bindFooter(h, onDismiss, draftList)
	})
}

// Selection and host receipts can change the listing while the navigation
// controls stay the same. Keep those buttons, their focus and scroll positions
// mounted. The summary and footer follow the live target separately.
func browserNavigation(h *binding) ui.Reader[*view] {
	type navigation struct {
		dir, home                                  string
		hasTitle, hasSubtitle                      bool
		style                                      pathcore.Style
		status                                     pathcore.LoadStatus
		direction                                  ui.Direction
		disabled, creating, hidden, filtered, auto bool
	}
	var last navigation
	var previous *view
	return ui.NewMemo(func() *view {
		v := h.view.Get()
		next := navigation{
			dir: v.sess.parts.Dir, home: v.homePath,
			hasTitle: v.title != "", hasSubtitle: v.contextSubtitle != "",
			style: v.sess.style, status: h.state.dir.Status,
			direction: h.c.Direction(),
			disabled:  v.disabled,
			creating:  h.state.create.Open, hidden: h.state.showHidden, filtered: v.sess.parts.Query != "",
			auto: pathcore.ShouldRevealHidden(false, v.sess.parts.Query),
		}
		// Hosts may edit lists in place. Keep an independent copy, but
		// don't allocate new lists on every change of selection.
		if previous != nil && next == last && slices.Equal(previous.shortcuts, v.shortcuts) &&
			slices.Equal(previous.favorites, v.favorites) && slices.Equal(previous.recent, v.recent) {
			return previous
		}
		snapshot := *v
		snapshot.sess.items = nil
		snapshot.sess.rowKeys = nil
		snapshot.sess.rowIndex = nil
		snapshot.shortcuts = slices.Clone(v.shortcuts)
		snapshot.favorites = slices.Clone(v.favorites)
		snapshot.recent = slices.Clone(v.recent)
		previous, last = &snapshot, next
		return previous
	})
}

func mountBrowserSurface(h *binding, container ui.Element, onDismiss func()) {
	size := container.Size()
	nav := browserNavigation(h)
	narrow := ui.NewMemo(func() bool {
		width := size.Get().Width
		if width <= 0 {
			width = h.c.Size().Get().Width
			if w := h.opts.Width; w > 0 {
				width = min(width, w)
			}
		}
		return width < narrowBreakpoint
	})
	container.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(12, 16), s.Gap(10)).Children(func() {
			ui.DynamicOn(nav.Get, func(v *view) { renderBrowserTitleRow(h, v, onDismiss, browserList, narrow) })
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
				renderOmnibar(h, onDismiss != nil, browserList, nav)
				ui.DynamicOn(nav.Get, func(v *view) {
					if onDismiss != nil || v.title == "" && v.contextSubtitle == "" {
						renderDirectoryTools(h, v, browserList, narrow)
						if onDismiss == nil {
							renderPathPickerHelpTip(h, 24)
						}
					}
				})
			})
			ui.Show(narrow, func() {
				ui.DynamicOn(nav.Get, func(v *view) {
					if hasPlaces(v) {
						renderPlacesStrip(h, v)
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
						ui.DynamicOn(nav.Get, func(v *view) {
							if hasPlaces(v) {
								renderPlacesRail(h, v, browserList)
							}
						})
					})
					renderListing(h, browserList, nil)
				})
			})
		})
		if onDismiss != nil || !h.opts.HideFooter {
			bindFooter(h, onDismiss, browserList)
		}
	})
}

func renderBrowserTitleRow(h *binding, v *view, onDismiss func(), kind listingKind, narrow ui.Reader[bool]) {
	c := h.c
	tokens := h.gate.tokens
	inDialog := onDismiss != nil
	hasTitle := v.title != "" || inDialog
	hasSubtitle := v.contextSubtitle != ""
	if !hasTitle && !hasSubtitle && !inDialog {
		return
	}

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
		if kind == browserList {
			ui.Icon(icons.FolderOpen()).Style(
				s.Size(20),
				s.TextColor(func() s.Color { return tokens.Get().Accent.Blue.Text }),
				s.Shrink(0),
			).AccessHidden(true)
		}
		if hasTitle {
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
		}
		subtitleText := func() string { return h.view.Get().contextSubtitle }
		if kind == browserList && hasSubtitle {
			ui.Text(subtitleText).Style(
				paintutil.CaptionSize(tokens),
				paintutil.MutedText(tokens),
				s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
			)
		} else if hasSubtitle {
			tag.Tag(subtitleText, tag.Options{
				Size: tag.Micro,
				Pill: true,
			}).Style(
				s.Shrink(1), s.MinHeight(22), s.Padding(0, 8),
				s.Background(func() s.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Surface.Base) }),
				paintutil.SubtleBorder(tokens),
			)
		}
		ui.Spacer().Style(s.MinWidth(4))
		if !inDialog {
			renderDirectoryTools(h, v, kind, narrow)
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
