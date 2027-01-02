package helptip

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultWidth           float32 = 264
	defaultMaxHeight       float32 = 360
	defaultFooterMaxHeight float32 = 480
	defaultTriggerSize     float32 = 24
	minBubbleWidth         float32 = 180
)

var disabledLayoutStyle = s.Of(
	s.Position(s.Absolute),
	s.Size(0),
	s.Disabled(s.Width(1)),
)

func fallbackLabel(c *ui.Context, text prop.Text, key string) prop.Text {
	if text == nil {
		return i18n.Live(c, key)
	}
	return func() string {
		if v := text(); strings.TrimSpace(v) != "" {
			return v
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
}

type bodyHooks struct {
	scrollKey         func(ui.KeyEvent) bool
	footer            ui.Element
	link, spaceHeld   bool
	closeBeforeAction func() bool
	sessionGen        func() uint64
	available         func(commit bool) bool
}

// Enter activates a focused link or button on press. Only a button
// activates on Space, and only when the matching release arrives.
func (h *bodyHooks) activation(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerUp:
		return ev.Button == 0 && !ev.Canceled
	case ui.InputKeyDown:
		if ev.Repeat {
			return false
		}
		if ev.Key == ui.KeySpace {
			h.spaceHeld = ev.Mods == 0 && !h.link && h.footer.Focused()
		}
		return ev.Key == ui.KeyEnter && ev.Mods == 0 && h.footer.Focused()
	case ui.InputKeyUp:
		if ev.Key == ui.KeySpace && h.spaceHeld {
			h.spaceHeld = false
			return h.footer.Focused()
		}
	}
	return false
}

type bodyConfig struct {
	readOnlyHover bool
	title         prop.Text
	markdown      prop.Text
	sections      []Section
	footer        *Action
}

// HelpTip renders a compact circular "?" or "i" icon button anchored to a
// structured contextual help bubble with lightweight Markdown, hairline
// dividers, grouped shortcut rows, and optional footer actions.
func HelpTip(o Options) ui.Element {
	c := ui.Current()
	alive := true

	sections := slices.Clone(o.Sections)
	footer := o.Footer
	triggerSize := uimath.FinitePositiveOr(o.TriggerSize, defaultTriggerSize)
	wantW := uimath.FinitePositiveOr(o.Width, defaultWidth)
	fallbackMaxH := defaultMaxHeight
	if actionHasLabel(footer) {
		fallbackMaxH = defaultFooterMaxHeight
	}
	clickMaxH := uimath.FinitePositiveOr(o.MaxHeight, fallbackMaxH)
	hoverMaxH := uimath.FinitePositiveOr(o.MaxHeight, defaultMaxHeight)

	glyph := o.Icon
	if glyph == nil {
		if o.Variant == VariantInfo {
			glyph = icons.Info()
		} else {
			glyph = icons.CircleHelp()
		}
	}

	host := ui.Box().Style(s.NoShrink(true)).DimDisabled(false)
	overlay.BindAnchorLifecycle(host)
	tokens := paintutil.ObserveTheme(host)
	hostSentinel := paintutil.DisabledProbe(host)
	isHostDisabledSync := func() bool {
		return paintutil.DisabledNow(host, hostSentinel)
	}

	bodyCfg := bodyConfig{
		readOnlyHover: o.Trigger == TriggerHover,
		title:         o.Title,
		markdown:      o.Markdown,
		sections:      sections,
		footer:        footer,
	}

	btnStyle := button.Style{
		Size:     button.Compact,
		Variant:  button.Quiet,
		IconOnly: true,
		Pill:     true,
	}

	var defaultLabelKey string
	if o.Variant == VariantInfo {
		defaultLabelKey = "helpTipInfoLabel"
	} else {
		defaultLabelKey = "helpTipHelpLabel"
	}
	btnLabel := fallbackLabel(c, o.Label, defaultLabelKey)

	buildTrigger := func(popOpen *ui.Signal[bool]) ui.Element {
		btn := button.Button("", button.Options{
			Icon:  func() *ui.SVG { return glyph },
			Style: btnStyle,
		})
		if o.KeepFocus {
			btn.KeepFocus()
		}
		btn.Label(btnLabel)
		btn.HasPopup(ui.PopupDialog)
		if popOpen != nil {
			if o.Tooltip != nil {
				btn.Tooltip(func() string {
					if popOpen.Get() {
						return ""
					}
					return o.Tooltip()
				})
			}
			btn.Expanded(popOpen.Get)
		} else {
			btn.Expanded(false)
		}

		readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
			btn.FocusRing(themerecipe.HintTrigger(tok).NativeRing)
		})
		var selectedRow paintutil.SelectedRow
		btn.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			active := popOpen != nil && popOpen.Get()

			trigger := themerecipe.HintTrigger(tok)
			restInk := trigger.Ink
			hoverInk := tok.Text.Primary
			recipe := tok.Recipes.QuietInteractive
			if active {
				recipe = selectedRow.Style(tok)
				restInk, hoverInk = tok.Selection.Mark, tok.Selection.Mark
			}

			return s.Of(
				recipe,
				s.Width(triggerSize),
				s.Height(triggerSize),
				s.Padding(0),
				s.Radius(trigger.Radius),
				s.Cursor(s.CursorPointer),
				s.TextColor(restInk),
				s.Hover(s.TextColor(hoverInk)),
				s.Pressed(s.TextColor(hoverInk)),
				s.Focused(s.TextColor(hoverInk)),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.Shadow(s.BoxShadow{}),
					s.TextColor(tok.Disabled.Icon),
					s.Cursor(s.CursorDefault),
				),
			)
		}))
		return btn
	}

	if o.Trigger == TriggerHover {
		disLeaf, hasLeaf := paintutil.PassiveCanvas(host, disabledLayoutStyle)
		var readHoverDis func() bool
		if hasLeaf {
			disSize := disLeaf.Size()
			readHoverDis = func() bool {
				if !alive || !host.Valid() || !disLeaf.Valid() {
					return true
				}
				if disSize.Get().Width > 0 {
					return true
				}
				return isHostDisabledSync()
			}
		} else {
			effDis := paintutil.EffectiveDisabled(host)
			readHoverDis = func() bool {
				return !alive || !host.Valid() || effDis.Get() || isHostDisabledSync()
			}
		}
		ui.OnCleanup(func() {
			alive = false
			hostSentinel = ui.Element{}
			disLeaf = ui.Element{}
		})
		hoverOpen := ui.NewSignal(false).OwnedWrite()
		host.Children(func() {
			btn := buildTrigger(nil)
			btn.Expanded(hoverOpen.Get)
			if o.Tooltip != nil {
				btn.Tooltip(func() string {
					if hoverOpen.Get() {
						return ""
					}
					return o.Tooltip()
				})
			}
			hovercard.HoverCard(btn, hovercard.Options{
				Placement: toHoverCard(o.Placement),
				Width:     wantW,
				MaxHeight: hoverMaxH,
				Scope:     o.Scope,
				OpenDelay: o.OpenDelay,
				Disabled:  readHoverDis,
				OnOpenChange: func(open bool) {
					if alive && hoverOpen.Peek() != open {
						hoverOpen.Set(open)
					}
					if o.OnOpenChange != nil {
						o.OnOpenChange(open)
					}
				},
			}, func() {
				renderCardBody(bodyCfg, &bodyHooks{}, nil, tokens)
			})
		})
		return host
	}

	// TriggerClick mode.
	hostDisabled := paintutil.EffectiveDisabled(host)
	avail := overlay.TrackAvailability(host, hostDisabled, nil)
	activeSig := o.Open
	if activeSig == nil {
		activeSig = ui.NewSignal(false)
	}
	popOpen := ui.NewSignal(false)

	var (
		reportedOpen bool
		openGen      uint64 = 1
		sessionInit  bool
	)

	emitOpen := func(next bool) {
		if !alive {
			return
		}
		prev := reportedOpen
		if next && !prev {
			openGen++
		}
		if activeSig.Peek() != next {
			activeSig.Set(next)
		}
		reportedOpen = next
		if prev != next && o.OnOpenChange != nil {
			o.OnOpenChange(next)
			// Re-sync in case a reentrant callback synchronously vetoed or reopened.
			after := activeSig.Peek()
			if after && !next {
				openGen++
			}
			reportedOpen = after
		}
		if !alive {
			return
		}
		actual := activeSig.Peek() && !isHostDisabledSync() && !avail.Peek().Hidden
		if popOpen.Peek() != actual {
			popOpen.Set(actual)
		}
	}

	closeBeforeAction := func() bool {
		oGen := openGen
		emitOpen(false)
		ui.Flush()
		return alive && openGen == oGen
	}

	readers.WatchInt(func() int {
		a := avail.Get()
		bits := 0
		if activeSig.Get() {
			bits |= 1 << 0
		}
		if a.Disabled {
			bits |= 1 << 1
		}
		if a.Hidden {
			bits |= 1 << 2
		}
		if !a.BeforeLayout && !a.InView {
			bits |= 1 << 3
		}
		return bits
	}, func(next, prev int) {
		if !alive {
			return
		}
		curOpen := next&(1<<0) != 0
		probeDis := next&(1<<1) != 0
		prevProbeDis := prev&(1<<1) != 0
		hid := next&(1<<2) != 0
		leftView := next&(1<<3) != 0

		if curOpen && !reportedOpen {
			openGen++
		}
		// Direct host writes sync reportedOpen silently without firing OnOpenChange.
		reportedOpen = curOpen

		freshAncestorDisable := sessionInit && probeDis && !prevProbeDis
		sessionInit = true
		if (hid || freshAncestorDisable || leftView) && curOpen {
			emitOpen(false)
			return
		}
		if curOpen && probeDis {
			host.Repaint()
			c.Post(func() {
				if !alive || !activeSig.Peek() {
					return
				}
				if isHostDisabledSync() {
					emitOpen(false)
				}
			})
		}
		wantPop := curOpen && !hid && !leftView
		if popOpen.Peek() != wantPop {
			popOpen.Set(wantPop)
		}
	})

	ui.OnCleanup(func() {
		alive = false
		wasOpen := activeSig.Peek() || reportedOpen
		reportedOpen = false
		if popOpen.Peek() {
			popOpen.Set(false)
		}
		if activeSig.Peek() {
			activeSig.Set(false)
		}
		if wasOpen && o.OnOpenChange != nil {
			o.OnOpenChange(false)
		}
		hostSentinel = ui.Element{}
	})

	host.Children(func() {
		btn := buildTrigger(popOpen)
		var escape mount.EscapePress
		var popup ui.Element
		escape.Trigger(btn, func() bool { return popOpen.Peek() && popup.Valid() })
		mount.BindAvailableClick(btn, func() bool {
			if !alive || !host.Valid() || !btn.Valid() {
				return true
			}
			if !avail.Get().CanAct() {
				return true
			}
			return isHostDisabledSync()
		}, func() {
			emitOpen(!activeSig.Peek())
		})

		checkAvailable := func(commit bool) bool {
			if !alive || !host.Valid() || !btn.Valid() || !avail.Peek().CanAct() {
				return false
			}
			if isHostDisabledSync() {
				if commit {
					emitOpen(false)
				}
				return false
			}
			return true
		}

		var contentMaxHMemo ui.Reader[float32]
		if actionHasLabel(footer) {
			winSize := c.Size()
			anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(btn), hostDisabled)
			contentMaxHMemo = ui.NewMemo(func() float32 {
				sz := winSize.Get()
				r := anchorLayout.Bounds().Get()
				if r.W == 0 && r.H == 0 && btn.Valid() {
					r = btn.Bounds()
				}
				clampedW := wantW
				if sz.Width > 0 {
					clampedW = min(clampedW, max(minBubbleWidth, sz.Width-24))
				}
				return popoverContentMaxHeight(sz.Width, sz.Height, r, o.Placement, clampedW, clickMaxH)
			})
		}

		dlgLabel := fallbackLabel(c, o.Title, "helpTipDialogLabel")

		hooks := &bodyHooks{
			closeBeforeAction: closeBeforeAction,
			sessionGen:        func() uint64 { return openGen },
			available:         checkAvailable,
		}
		btn.OnKey(func(k ui.KeyEvent) bool {
			return popOpen.Peek() && btn.Focused() && hooks.scrollKey != nil && hooks.scrollKey(k)
		})
		register := overlay.CardPanelRegistration()
		popOpts := surface.PopoverOptions{
			Placement: o.Placement,
			Width:     wantW,
			MaxHeight: clickMaxH,
			NoPadding: true,
			NoScroll:  true,
			Role:      ui.RoleDialog,
			Label:     dlgLabel,
			OnDismiss: func() {
				emitOpen(false)
			},
			Configure: func(panel ui.Element) {
				popup = panel
				escape.Panel(panel)
				if register != nil {
					register(panel)
				}
				if o.KeepFocus {
					panel.KeepFocus()
				}
				// The surface can suppress the footer click during capture.
				// Retire the session before a posted update re-enables the host.
				mount.ObserveInput(panel, func(ev ui.InputEvent) {
					if hooks.activation(ev) && isHostDisabledSync() {
						emitOpen(false)
					}
				})
			},
		}
		surface.PopoverWith(btn, popOpen, popOpts, func() {
			// Without a pinned footer the whole bubble scrolls as one unit.
			scroll := ui.NewScrollState()
			body := ui.ScrollView().TrackScroll(scroll).Style(s.MinHeight(0), s.Shrink(1))
			hooks.scrollKey = func(k ui.KeyEvent) bool { return overlay.ScrollBodyKey(k, body, scroll) }
			ui.OnCleanup(func() {
				hooks.scrollKey = nil
				hooks.footer = ui.Element{}
			})
			body.Children(func() { renderCardBody(bodyCfg, hooks, contentMaxHMemo, tokens) })
		})
	})

	return host
}

func popoverContentMaxHeight(w, h float32, anchorBounds ui.Rect, placement Placement, width, maxHeight float32) float32 {
	if h <= 0 {
		return maxHeight
	}
	edge := min(float32(12), max(float32(0), min(w, h)/4))
	gap := float32(6)
	pref := overlay.PreferRoomier
	switch placement {
	case PlacementAboveStart, PlacementAboveEnd:
		gap = 4
		pref = overlay.PreferAbove
	case PlacementBelowStart, PlacementBelowEnd:
		pref = overlay.PreferBelow
	}
	room := overlay.AnchoredVerticalRoom(h, anchorBounds, pref, maxHeight, edge, gap)
	availW := max(float32(0), w-2*edge)
	clampedW := min(width, availW)
	border := min(float32(1), clampedW/2, room/2)
	return max(float32(0), room-2*border)
}
