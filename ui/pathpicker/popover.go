package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func suggestionRowsHeight(maxVis int) float32 {
	if maxVis <= 0 {
		maxVis = defaultMaxSuggest
	}
	return float32(maxVis) * (compactRowHeight + entryRowGap)
}

func renderPathCompletionPopover(h *binding, anchor ui.Element) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	layout := overlay.WatchAnchorLayout(anchor)
	const headerAndPadding = 48
	rowHeight := compactRowHeight + entryRowGap
	quickHeight := button.Compact.Height() + 11
	desired := headerAndPadding + suggestionRowsHeight(h.opts.MaxSuggestions)
	// Keep the room budget stable as the shortcut strip appears and
	// disappears. The list caps its own height while filtering.
	hasQuickPlaces := ui.NewMemo(func() bool {
		v := h.view.Get()
		return h.opts.OnToggleFavorite != nil && h.opts.Favorites != nil || len(v.favorites) > 0 || len(v.recent) > 0
	})

	var (
		curW, curH float32
		curPlace   surface.Placement
		rev        uint64
		hasRoom    bool
	)
	roomKey := func() uint64 {
		targetHeight := desired
		if hasQuickPlaces.Get() {
			targetHeight += quickHeight
		}
		targetHeight = min(popoverMaxHeight, targetHeight)
		size := c.Size().Get()
		r := layout.Bounds().Get()
		above, below := overlay.VerticalRoom(size.Height, r, 12, 6)
		place := surface.PlacementBelowStart
		if below < targetHeight && above > below {
			place = surface.PlacementAboveStart
			below = above
		}
		w := min(max(r.W, popoverMinWidth), max(0, size.Width-24))
		mh := min(targetHeight, max(1, below))
		if !hasRoom || w != curW || mh != curH || place != curPlace {
			curW, curH, curPlace = w, mh, place
			hasRoom = true
			rev++
		}
		return rev
	}
	popupAvailable := func() bool {
		return h.popup.Peek() && h.allowed() && !readers.PeekBool(h.opts.ReadOnly)
	}
	ui.DynamicOn(roomKey, func(uint64) {
		surface.PopoverWith(anchor, h.popup, surface.PopoverOptions{
			Width: curW, MaxHeight: curH,
			Placement: curPlace, NoPadding: true, NoScroll: true,
			Label: i18n.Live(c, "pathPickerPopupLabel"),
			Configure: func(panel ui.Element) {
				panel.KeepFocus()
				mount.ObserveInput(panel, func(ui.InputEvent) {
					if !popupAvailable() {
						h.popup.Set(false)
					}
				})
			},
			OnDismiss: func() {
				state.popupOpen = false
				state.popupDismissed = true
				state.dismissedText = state.inputText
				state.changed()
			},
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Align(s.Center), s.Gap(6), s.Padding(7, 10),
					s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
					s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
				).Children(func() {
					ui.Icon(icons.FolderOpen()).Style(s.Width(12.5), s.Height(12.5), paintutil.MutedText(tokens), s.Shrink(0)).AccessHidden(true)
					ui.Text(func() string {
						v := h.view.Get()
						return pathcore.CompactHome(v.sess.parts.Dir, v.homePath, v.sess.style)
					}).Style(
						s.Font(func() string { return tokens.Get().Typography.MonoFont }),
						paintutil.MicroSize(tokens),
						s.FontWeight(600),
						paintutil.SecondaryText(tokens),
						s.SingleLine(true), s.MinWidth(0), s.Grow(1), s.Ellipsis("…"),
					)

					// Dotfiles quick toggle inside popover (unified icon + dot pill grammar).
					type popoverDotKey struct {
						showHidden bool
						autoDot    bool
					}
					var dot popoverDotKey
					dotKey := readers.VersionMemo(func() bool {
						v := h.view.Get()
						next := popoverDotKey{
							showHidden: state.showHidden,
							autoDot:    !state.showHidden && pathcore.ShouldRevealHidden(false, v.sess.parts.Query),
						}
						if next == dot {
							return false
						}
						dot = next
						return true
					})
					mount.KeyedUint64(dotKey.Get, func(uint64) {
						k := dot
						dotBtn := renderDotfilesToggle(h, k.autoDot, nil, true)
						h.click(dotBtn, func() {
							if !popupAvailable() {
								return
							}
							state.showHidden = !state.showHidden
							h.focus()
						})
					})
					h.completionHelp()
				})
				quickKey := func() popoverQuickKey {
					v := h.view.Get()
					if curH < headerAndPadding+rowHeight+quickHeight || v.sess.parts.Query != "" || !hasQuickPlaces.Get() {
						return popoverQuickKey{}
					}
					k := popoverQuickKey{visible: true, style: v.sess.style}
					for _, f := range v.favorites {
						if k.count >= 4 {
							break
						}
						k.items[k.count] = quickPlaceKey{label: f.Label, branch: f.GitBranch, path: f.Path, icon: f.Icon, isFav: true}
						k.count++
					}
					for _, r := range v.recent {
						if k.count >= 6 {
							break
						}
						dup := false
						for i := range k.count {
							if pathcore.EqualPath(k.items[i].path, r.Path, v.sess.style) {
								dup = true
								break
							}
						}
						if !dup {
							k.items[k.count] = quickPlaceKey{label: r.Label, branch: r.GitBranch, path: r.Path, icon: r.Icon, isFav: false}
							k.count++
						}
					}
					return k
				}
				var quick popoverQuickKey
				quickVersion := readers.VersionMemo(func() bool {
					next := quickKey()
					if quick == next {
						return false
					}
					quick = next
					return true
				})
				mount.KeyedUint64(quickVersion.Get, func(uint64) {
					k := quick
					if k.visible {
						renderPopoverQuickPlaces(h, k, popupAvailable)
					}
				})
				renderDirectoryViewport(h, true, popupAvailable)
			})
		})
	})
}

type quickPlaceKey struct {
	label  string
	branch string
	path   string
	icon   *ui.SVG
	isFav  bool
}

type popoverQuickKey struct {
	visible bool
	style   pathcore.Style
	count   int
	items   [6]quickPlaceKey
}

func renderPopoverQuickPlaces(h *binding, k popoverQuickKey, popupAvailable func() bool) {
	tokens := h.gate.tokens
	style := k.style

	ui.ScrollView().Style(
		s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0), s.Shrink(0),
		s.Padding(5, 8), s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
	).Scrollbars(false).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
			if k.count == 0 {
				renderEmptyFavorites(h)
			}
			for _, q := range k.items[:k.count] {
				targetPath := q.path
				label := q.label
				if label == "" {
					label = pathcore.BaseName(targetPath, style)
				}

				glyph := q.icon
				if glyph == nil {
					glyph = icons.Clock()
					if q.isFav {
						glyph = icons.StarFilled()
					}
				}
				chip := button.Button(label, button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
					Variant: button.Neutral, Size: button.Compact, NoTabStop: true,
				}}).Tooltip(placeTip(targetPath, q.branch)).KeepFocus()
				h.click(chip, func() {
					if !popupAvailable() {
						return
					}
					h.jump(targetPath, style)
					h.focusAfterAction()
				})
			}
		})
	})
}

// The help panel is nested in the completion popover. Keep its native
// preview and keyboard popover in the anchor's theme scope.
func (h *binding) completionHelp() {
	c, st := h.c, h.state
	title := i18n.Live(c, "pathPickerHelpTitle")
	trigger := button.IconButton(title, icons.CircleHelp(), button.Style{
		Variant: button.Quiet, Size: button.Mini, NoTabStop: true,
	}).Style(s.Size(20)).KeepFocus()
	hover := ui.NewSignal(false)
	ui.Watch(func() bool { return h.help.Get() || hover.Get() }, func(open, _ bool) { st.helpOpen = open })
	ui.Watch(h.help.Get, func(open, _ bool) {
		if open {
			hover.Set(false)
		}
	})
	h.click(trigger, func() { h.help.Set(!h.help.Peek()) })
	content := func() {
		helptip.RenderContent(helpTipOptions(c, h.gate.tokens))
	}
	ui.Show(func() bool { return !h.help.Get() }, func() {
		ui.PreviewCardBase(trigger, func(panel ui.Element) {
			panel.AccessHidden(false).Role(ui.RoleTooltip).Label(title).Style(
				s.Width(268), s.MaxHeight(360), s.Overflow(s.Scroll), s.Padding(12),
				theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.FloatingOpaque }),
			).Children(content)
		}, ui.PreviewCardOptions{Open: hover, Delay: overlay.HoverOpenDelay, CloseDelay: overlay.HoverPanelCloseDelay, Placement: ui.Placement{Align: s.End}})
	})
	surface.PopoverWith(trigger, h.help, surface.PopoverOptions{
		Width: 268, MaxHeight: 360, Placement: surface.PlacementBelowEnd, Role: ui.RoleTooltip,
		Label: title, Configure: func(p ui.Element) { p.KeepFocus() },
	}, content)
}
