package pathpicker

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderPathCompletionPopover(h *binding, anchor ui.Element) {
	c, state := h.c, h.state
	layout := overlay.WatchAnchorLayout(anchor)
	type bounds struct {
		w, height float32
		place     surface.Placement
	}
	room := ui.NewMemoFunc(func() *bounds {
		v := h.view.Get()
		size := c.Size().Get()
		r := layout.Bounds().Get()
		maxVis := v.MaxSuggestions
		if maxVis <= 0 {
			maxVis = defaultMaxSuggest
		}
		height := min(popoverMaxHeight, 38+float32(maxVis)*34)
		above, below := overlay.VerticalRoom(size.Height, r, 12, 6)
		place := surface.PlacementBelowStart
		if below < height && above > below {
			place = surface.PlacementAboveStart
			below = above
		}
		return &bounds{min(max(r.W, popoverMinWidth), max(0, size.Width-24)), min(height, max(1, below)), place}
	}, func(a, b *bounds) bool { return *a == *b })
	popupAvailable := func() bool {
		return h.popup.Peek() && h.allowed() && !readers.Resolve(h.opts.ReadOnly, h.opts.ReadOnlyFunc)
	}
	ui.DynamicOn(func() uint64 {
		b := room.Get()
		return (uint64(math.Float32bits(b.w)) << 32) | uint64(math.Float32bits(b.height))
	}, func(bits uint64) {
		w := math.Float32frombits(uint32(bits >> 32))
		mh := math.Float32frombits(uint32(bits))
		ui.DynamicOn(func() surface.Placement { return room.Get().place }, func(pl surface.Placement) {
			surface.PopoverWith(anchor, h.popup, surface.PopoverOptions{
				Width: w, MaxHeight: mh,
				Placement: pl, NoPadding: true, NoScroll: true,
				Label: func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerPopupLabel", nil) },
				Configure: func(panel ui.Element) {
					panel.KeepFocus().ObserveInput(func(ui.InputEvent) {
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
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Align(s.Center), s.Gap(6), s.Padding(7, 10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(func() s.Color { v := h.view.Get(); return dividerColor(*v.tok, v.high) })).Children(func() {
						ui.DynamicOn(h.view.Get, func(v *view) {
							tok, sess, inputOpts, reduced := *v.tok, &v.sess, v.Options, v.reduced
							ui.Icon(icons.FolderOpen()).Style(s.Width(12.5), s.Height(12.5), s.TextColor(tok.Text.Muted), s.Shrink(0)).AccessHidden(true)
							displayDir := pathcore.CompactHome(sess.parts.Dir, inputOpts.HomePath, sess.style)
							ui.Text(displayDir).Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.TextColor(tok.Text.Secondary), s.SingleLine(true), s.MinWidth(0), s.Grow(1), s.Ellipsis("…"))

							// Dotfiles quick toggle inside popover (unified icon + dot pill grammar).
							autoDot := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)
							dotBtn := renderDotfilesToggle(c, state, tok, autoDot, reduced, false, true)
							h.click(dotBtn, func() {
								if !popupAvailable() {
									return
								}
								state.showHidden = !state.showHidden
								h.focus()
							})
						})
						ui.DynamicOn(func() string { return i18n.ResolveLocaleIn(c) }, func(string) { h.completionHelp() })
					})
					ui.DynamicOn(h.view.Get, func(v *view) {
						if v.sess.parts.Query == "" && (len(v.Favorites) > 0 || len(v.Recent) > 0) {
							renderPopoverQuickPlaces(c, state, v.Options, *v.tok, &v.sess, popupAvailable, v.high)
						}
					})
					renderDirectoryViewport(h, true, popupAvailable)
				})
			})
		})
	})
}

func renderPopoverQuickPlaces(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	popupAvailable func() bool,
	highContrast bool,
) {
	type quickEntry struct {
		place Place
		isFav bool
	}
	var quick []quickEntry
	for _, f := range o.Favorites {
		quick = append(quick, quickEntry{f, true})
		if len(quick) >= 4 {
			break
		}
	}
	for _, r := range o.Recent {
		if len(quick) >= 6 {
			break
		}
		dup := false
		for _, q := range quick {
			if pathcore.EqualPath(q.place.Path, r.Path, sess.style) {
				dup = true
				break
			}
		}
		if !dup {
			quick = append(quick, quickEntry{r, false})
		}
	}
	if len(quick) == 0 {
		return
	}

	ui.ScrollView().Style(s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0)).Scrollbars(false).Style(s.Padding(5, 8), s.BorderWidth(0, 0, 1, 0), s.BorderColor(dividerColor(tok, highContrast))).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
				for _, q := range quick {
					place := q.place
					label := place.Label
					if label == "" {
						label = pathcore.BaseName(place.Path, sess.style)
					}

					glyph := place.Icon
					if glyph == nil {
						glyph = icons.Clock()
						if q.isFav {
							glyph = icons.Star()
						}
					}
					chip := button.Button(label, button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
						Variant: button.Neutral, Size: button.Compact,
					}}).Tooltip(place.Path).KeepFocus().TabStop(false)
					o.host.click(chip, func() {
						if !popupAvailable() {
							return
						}
						next := pathcore.WithTrailingSep(place.Path, sess.style)
						state.navigateTo(place.Path, sess.style, false, false, o.OnLoadDirectory)
						state.inputText = next
						state.lastInputText = next
						state.setCaretToEnd(next)
						o.host.focus()
					})
				}
			})
		})
}

// The help panel is nested in the completion popover. Keep its native
// preview and keyboard popover in the anchor's theme scope.
func (h *binding) completionHelp() {
	st := h.state
	st.ensureHelpContent(h.c)
	trigger := button.IconButton(st.helpTitle, icons.CircleHelp(), button.Style{
		Variant: button.Quiet, Size: button.Mini,
	}).Style(s.Size(20)).KeepFocus().TabStop(false)
	hover := ui.NewSignal(false)
	ui.Watch(func() bool { return h.help.Get() || hover.Get() }, func(open, _ bool) { st.helpOpen = open })
	ui.Watch(h.help.Get, func(open, _ bool) {
		if open {
			hover.Set(false)
		}
	})
	h.click(trigger, func() { h.help.Set(!h.help.Peek()) })
	content := func() {
		helptip.RenderContent(helptip.Options{Title: prop.Str(st.helpTitle), Markdown: prop.Str(st.helpSummary), Sections: st.helpSections})
	}
	ui.Show(func() bool { return !h.help.Get() }, func() {
		ui.PreviewCardBase(trigger, func(panel ui.Element) {
			panel.AccessHidden(false).Role(ui.RoleTooltip).Label(st.helpTitle).Style(
				s.Width(268), s.MaxHeight(360), s.Overflow(s.Scroll), s.Padding(12), s.Dynamic(func() s.Attr {
					tok := *h.view.Get().tok
					tok.Surface.Overlay = theme.WithAlpha8(tok.Surface.Overlay, 255)
					return tok.FloatingStyle()
				})).Children(content)
		}, ui.PreviewCardOptions{Open: hover, Delay: overlay.HoverOpenDelay, CloseDelay: overlay.HoverPanelCloseDelay, Placement: ui.Placement{Align: s.End}})
	})
	surface.PopoverWith(trigger, h.help, surface.PopoverOptions{
		Width: 268, MaxHeight: 360, Placement: surface.PlacementBelowEnd, Role: ui.RoleTooltip,
		Label: prop.Str(st.helpTitle), Configure: func(p ui.Element) { p.KeepFocus() },
	}, content)
}
