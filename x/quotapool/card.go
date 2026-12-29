package quotapool

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultCardWidth float32 = 316

type cardSpec struct {
	width               float32
	widthLive           func() float32
	maxHeight           float32
	maxHeightLive       func() float32
	showClose           bool
	showCloseLive       func() bool
	displayMode         func() DisplayMode
	onDisplayModeChange func(DisplayMode)
	onClose             func()
	onRefresh           func()
	renderFooter        func(pool ui.Reader[Pool])
	item                *railItem
	stillOverride       ui.Reader[bool]
}

type detail struct {
	root                ui.Element
	accent              refreshColor
	visible             ui.Reader[bool]
	resetTip            *ui.Signal[uint64]
	resetSelected       *ui.Selector[uint64]
	c                   *ui.Context
	host                *host
	pool                ui.Reader[Pool]
	still               ui.Reader[bool]
	displayMode         func() DisplayMode
	showClose           bool
	showCloseLive       func() bool
	onDisplayModeChange func(DisplayMode)
	onClose             func()
	onRefresh           func()
	renderFooter        func(pool ui.Reader[Pool])
	item                *railItem
}

func (card *detail) mode() DisplayMode {
	if card.displayMode == nil {
		return DisplayUsed
	}
	return card.displayMode()
}

func (card *detail) available() bool {
	return !card.host.disabledNow() && !card.pool.Peek().Disabled && (card.item == nil || card.item.owns())
}

type cardAction struct {
	id         string
	generation uint64
}

func (card *detail) owner() cardAction {
	var target cardAction
	if card.item != nil {
		target = card.item.rail.action()
	}
	target.id = card.pool.Peek().ID
	return target
}

// DetailCard renders the grouped quota breakdown with compact capacity bars.
// MaxHeight bounds the scrolling body while the header and footer stay visible.
func DetailCard(pool func() Pool, o DetailCardOptions) ui.Element {
	return buildCard(source(pool), cardSpec{
		width:               o.Width,
		maxHeight:           o.MaxHeight,
		showClose:           o.ShowClose,
		displayMode:         o.DisplayMode,
		onDisplayModeChange: o.OnDisplayModeChange,
		onClose:             o.OnClose,
		onRefresh:           o.OnRefresh,
		renderFooter:        o.RenderFooter,
	})
}

func buildCard(pool ui.Reader[Pool], spec cardSpec) ui.Element {
	root := ui.Column()
	poolDisabled := func() bool { return pool.Get().Disabled }

	var (
		gate  *overlay.AvailabilityGate
		h     *host
		still ui.Reader[bool]
	)
	if spec.item == nil {
		h = observeHost(root)
		gate = h.gate
		still = ui.NewMemo(func() bool {
			a := gate.Get()
			return a.Disabled || a.Inactive || a.Hidden || !a.InView || poolDisabled() || h.reduced.Get()
		})
	} else {
		h = spec.item.rail.host
		gate = overlay.TrackAvailability(root, nil, nil)
		still = ui.NewMemo(func() bool {
			return spec.stillOverride.Get() || poolDisabled() || !gate.Get().InView
		})
	}

	card := &detail{
		root: root,
		visible: ui.NewMemo(func() bool {
			a := gate.Get()
			return a.InView && !a.Hidden && (spec.item == nil || spec.item.rail.selected.Is(spec.item.id))
		}),
		resetTip:            ui.NewSignal(uint64(0)).OwnedWrite(),
		c:                   ui.Current(),
		host:                h,
		pool:                pool,
		still:               still,
		displayMode:         spec.displayMode,
		showClose:           spec.showClose,
		showCloseLive:       spec.showCloseLive,
		onDisplayModeChange: spec.onDisplayModeChange,
		onClose:             spec.onClose,
		onRefresh:           spec.onRefresh,
		renderFooter:        spec.renderFooter,
		item:                spec.item,
	}

	card.resetSelected = ui.NewSelector(card.resetTip)
	card.bindRefreshColor()
	root.Style(s.MinWidth(0))
	if spec.widthLive != nil {
		root.Style(s.Width(func() s.Length { return s.Px(metercore.PositiveOr(spec.widthLive(), defaultCardWidth)) }))
	} else {
		root.Style(s.Width(s.Px(metercore.PositiveOr(spec.width, defaultCardWidth))))
	}
	paintutil.FloatingSurface(root, h.tokens)

	staticMaxH := metercore.PositiveOrZero(spec.maxHeight)
	if spec.maxHeightLive != nil {
		root.Style(s.Dynamic(func() s.Attr {
			if maxH := metercore.PositiveOrZero(spec.maxHeightLive()); maxH > 0 {
				return s.Of(s.MaxHeight(maxH), s.Overflow(s.Clip))
			}
			return s.Attr{}
		}))
	} else if staticMaxH > 0 {
		root.Style(s.MaxHeight(staticMaxH), s.Overflow(s.Clip))
	}

	root.Children(func() {
		ui.Column().Disabled(poolDisabled).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1), s.Padding(14, 16), s.Gap(11)).Children(func() {
			card.header()
			// The rail always supplies a positive viewport bound.
			mount.KeyedString(func() string { return pool.Get().ID }, func(string) {
				if spec.maxHeightLive != nil || staticMaxH > 0 {
					// Leave room for the reset button's focus ring inside the clip.
					ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1),
						s.Margin(-theme.SpaceMicro), s.Padding(theme.SpaceMicro)).Scrollbars(false).Children(func() { card.groups() })
				} else {
					card.groups()
				}
			})
			card.footer(root)
		})
	})
	card.sweep(root)
	return root
}

func (card *detail) footer(root ui.Element) {
	render := card.renderFooter
	if render == nil {
		return
	}
	if card.item == nil {
		root.Role(ui.RoleGroup).TabStop(false).Label(func() string { return poolLabel(card.c, card.pool.Get()) })
		paintutil.BindFocusRing(root, card.host.tokens, nil)
	}
	var footer ui.Element
	mount.KeyedString(func() string { return card.pool.Get().ID }, func(id string) {
		// DynamicOn would otherwise restore focus by child position, even if
		// the new pool uses that position for a different action.
		if card.item == nil && footer.Valid() && ui.Untrack(footer.FocusWithin) {
			root.AutoFocus(ui.FocusOptions{PreventScroll: true, FocusVisible: true})
		}
		pool := &footerReader{src: card.pool, id: id}
		ui.OnCleanup(func() { pool.src = nil })
		footer = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(11))
		if card.item != nil {
			card.item.rail.footer = footer
		}
		footer.Children(func() {
			divider.Divider(divider.Options{Hairline: true, Decorative: true})
			render(pool)
		})
	})
}

func poolLabel(c *ui.Context, p Pool) string {
	if p.Label != "" {
		return p.Label
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "quotaPoolLabel", nil)
}

func (card *detail) header() {
	tokens, pool := card.host.tokens, card.pool.Get
	hasMode := card.onDisplayModeChange != nil
	hasStaticRefresh := card.onRefresh != nil
	hasStaticClose := card.showCloseLive == nil && card.showClose && card.onClose != nil
	hasLiveClose := card.showCloseLive != nil && card.onClose != nil

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
		ui.Box().Style(s.Width(24), s.Height(24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			paintutil.ControlRadius(tokens), paintutil.SurfaceInset(tokens)).
			Hidden(func() bool { return pool().Icon == nil }).AccessHidden(true).Children(func() {
			ui.Icon(func() *ui.SVG { return pool().Icon }).Style(s.Width(14), s.Height(14), paintutil.PrimaryText(tokens)).AccessHidden(true)
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(func() string { return poolLabel(card.c, pool()) }).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"), paintutil.BodySize(tokens), s.FontWeight(600), s.LineHeight(1.25))
				badge := func() string { return metercore.ShortBadgeText(pool().Badge) }
				ui.Show(func() bool { return badge() != "" }, func() { tag.Tag(badge, tag.Options{Size: tag.Micro, Borderless: true}) })
			})
			account := func() string { return pool().Account }
			status := func() string {
				if pool().Refreshing {
					return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolRefreshing", nil)
				}
				return pool().Updated
			}
			sub := ui.Row().Hidden(func() bool { return account() == "" && status() == "" }).Style(
				s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Overflow(s.Clip),
				paintutil.CaptionSize(tokens), s.LineHeight(1.25), paintutil.MutedText(tokens))
			sub.Children(func() {
				line := s.Of(s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
				// Let the separator collapse with the account when the update fills the row.
				identity := ui.Row().Hidden(func() bool { return account() == "" }).
					Style(s.MinWidth(0), s.Shrink(1), s.Align(s.Baseline), s.Overflow(s.ClipX))
				identity.Children(func() {
					ui.Text(account).Style(line, s.Shrink(1))
					ui.Text("·").AccessHidden(true).Hidden(func() bool { return status() == "" }).Style(s.NoShrink(true), s.Margin(0, 3))
				})
				update := ui.Text(status).Label(status).Hidden(func() bool { return status() == "" }).Style(line, s.NoShrink(true), s.MaxWidth(s.Fill), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(func() s.Color {
					tok := tokens.Get()
					if p := pool(); p.Refreshing {
						card.accent.version.Get()
						return card.accent.ink
					}
					return tok.Text.Secondary
				}))
				readers.WatchBool(func() bool { return pool().Refreshing }, func(on, _ bool) {
					if !update.Valid() {
						return
					}
					if on {
						update.Role(ui.RoleStatus)
					} else {
						update.Role(ui.RoleText)
					}
				})
			})
		})

		actions := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(2))
		if !hasMode && !hasStaticRefresh && !hasStaticClose {
			actions.Hidden(func() bool {
				return !pool().Refreshing && (!hasLiveClose || !card.showCloseLive())
			})
		}
		actions.Children(func() {
			if hasMode {
				card.modeButton()
			}
			controls := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(2))
			if !hasStaticRefresh && !hasStaticClose {
				controls.Hidden(func() bool {
					return !pool().Refreshing && (!hasLiveClose || !card.showCloseLive())
				})
			}
			controls.Children(func() {
				if hasStaticRefresh {
					card.refreshButton()
				} else {
					ui.Show(func() bool { return pool().Refreshing }, func() { card.refreshButton() })
				}
				if hasStaticClose {
					card.closeButton()
				} else if hasLiveClose {
					ui.Show(card.showCloseLive, func() { card.closeButton() })
				}
			})
		})
	})
}

func (card *detail) closeButton() {
	label := i18n.Live(card.c, "quotaPoolCloseDetail")
	btn := button.IconButton(label, icons.X(),
		button.Style{Variant: button.Quiet, Size: button.Small}).Key("quotapool-card-close")
	card.tooltip(btn, label)
	bindAction(btn, func() cardAction { return card.owner() }, func() bool { return card.available() }, func(pointer bool) {
		if card.onClose != nil && (card.showCloseLive == nil || ui.Untrack(card.showCloseLive)) {
			if !pointer && card.item != nil {
				card.item.escape()
				return
			}
			card.onClose()
		}
	})
}

func (card *detail) modeButton() {
	remaining := func() bool { return card.mode() == DisplayRemaining }
	label := func() string {
		if remaining() {
			return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolModeSwitchToUsed", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolModeSwitchToRemaining", nil)
	}
	text := func() string {
		if remaining() {
			return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolModeRemaining", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(card.c), "quotaPoolModeUsed", nil)
	}
	btn := button.Button(label, button.Options{
		Style: button.Style{Size: button.Mini, Variant: button.Quiet},
		Content: func() {
			ui.Box().Style(s.Size(5), s.NoShrink(true), s.Radius(theme.RadiusPill),
				s.Dynamic(func() s.Attr {
					tok := card.host.tokens.Get()
					ink := tok.Text.Muted
					if remaining() {
						ink = tok.Status.Info.Fill
					}
					return s.Of(s.Background(ink), s.Disabled(s.Background(tok.Text.Muted)))
				})).IgnoreInput(true).AccessHidden(true)
			ui.Text(text).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
		},
	}).Key("quotapool-card-display-mode").KeepFocus()
	card.tooltip(btn, label)
	btn.Style(s.Height(22), s.Padding(s.Pad(0, 6, 0, 5).Logical()), s.Gap(5), s.FontWeight(600),
		s.Dynamic(func() s.Attr {
			tok := card.host.tokens.Get()
			tone, highlight := tok.Status.Neutral, tok.Text.Primary
			if remaining() {
				tone = tok.Status.Info
				highlight = tone.Text
			}
			return s.Of(s.FontSize(tok.Typography.Micro), s.Background(tone.Surface), s.BorderColor(tone.Border), s.TextColor(tone.Text),
				s.Hover(s.Background(tone.SurfaceHover), s.TextColor(highlight)),
				s.Pressed(s.Background(tone.SurfacePressed), s.TextColor(highlight)),
				s.Disabled(s.Background(tok.Disabled.Surface), s.TextColor(tok.Text.Muted), s.BorderColor(tok.Disabled.Border)))
		}))
	bindAction(btn, func() cardAction { return card.owner() }, func() bool { return card.available() }, func(bool) {
		mode := ui.Untrack(func() DisplayMode { return card.mode() })
		card.onDisplayModeChange(DisplayMode(metercore.NextDisplayMode(metercore.DisplayMode(mode))))
	})
}

// A native tooltip is above the dialog in the Escape stack. Register the
// same dismissal on its layer without changing the native tooltip layout.
func (card *detail) tooltip(el ui.Element, label func() string) {
	el.OnPointerMove(func(_, _ float32) { card.moveToTip() }).OnFocus(func(focused bool) {
		if focused {
			card.resetTip.Set(0)
		}
	})
	ui.TooltipBase(el, label, func(tip ui.Element) { card.prepareTip(tip) })
}

// A scroll or a focus change can reopen a native tooltip under a stationary
// pointer. Keep the keyboard hint until the pointer actually moves.
func (card *detail) moveToTip() {
	if card.resetTip.Peek() != 0 {
		card.resetTip.Set(0)
	}
}

func (card *detail) prepareTip(tip ui.Element) {
	hidden := func() bool {
		return card.resetTip.Get() != 0 || card.item != nil && card.item.rail.state.current().key != card.item.key
	}
	tip.Hidden(hidden).IgnoreInput(hidden).AccessHidden(hidden)
	if card.item != nil {
		tip.OverlayShortcut(0, ui.KeyEscape, func() { card.item.escape() })
	}
}
