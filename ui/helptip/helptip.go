package helptip

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	var btnLabel prop.Text
	if o.Label != nil {
		btnLabel = func() string {
			if l := o.Label(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), defaultLabelKey, nil)
		}
	} else {
		btnLabel = i18n.Live(c, defaultLabelKey)
	}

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

		btn.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hc := tok.HighContrast || c.Preferences().HighContrast
			active := popOpen != nil && popOpen.Get()

			btnRadius := float32(theme.RadiusPill)
			if tok.Traits.StrokeElevation {
				btnRadius = tok.Radius.Small
			}

			restInk := tok.Text.Muted
			if tok.Traits.FlatRestingSurfaces {
				restInk = tok.Text.Secondary
			}
			if active {
				restInk = tok.Selection.Mark
			}
			hoverInk := tok.Text.Primary
			if active {
				hoverInk = tok.Selection.Mark
			}

			base := s.Of(
				s.Width(triggerSize),
				s.Height(triggerSize),
				s.Padding(0),
				s.Radius(btnRadius),
				s.Cursor(s.CursorPointer),
				s.TextColor(restInk),
				s.Hover(s.TextColor(hoverInk)),
				s.Pressed(s.TextColor(hoverInk)),
				s.Focused(s.TextColor(hoverInk)),
				s.Disabled(s.TextColor(tok.Disabled.Icon), s.Cursor(s.CursorDefault)),
			)

			if tok.Traits.StrokeElevation {
				return s.Of(base, oledStrokeAttr(*tok, false, active))
			}

			if active {
				edge := s.Transparent
				if hc {
					edge = tok.Selection.Border
				}
				return s.Of(
					base,
					s.Background(tok.Selection.Surface),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(edge),
					s.Hover(s.Background(tok.Selection.Surface), s.BorderColor(edge)),
					s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(s.Transparent)),
					s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				)
			}
			hoverEdge := s.Transparent
			if hc {
				hoverEdge = tok.Border.Control
			}
			return s.Of(
				base,
				s.Background(s.Transparent),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(s.Transparent),
				s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(hoverEdge)),
				s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(s.Transparent)),
				s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
			)
		}))

		syncFocusRing := func(tok *theme.Tokens) {
			if !btn.Valid() || tok == nil {
				return
			}
			if tok.Traits.StrokeElevation {
				btn.FocusRing(false)
			} else {
				tok.ConfigureFocusRing(btn, false)
			}
		}
		syncFocusRing(tokens.Peek())
		readers.WatchUint64(func() uint64 {
			return paintutil.TokenStamp(tokens.Get())
		}, func(_, _ uint64) {
			syncFocusRing(tokens.Peek())
		})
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
		host.Children(func() {
			btn := buildTrigger(nil)
			hovercard.HoverCard(btn, hovercard.Options{
				Placement:    toHoverCard(o.Placement),
				Width:        wantW,
				MaxHeight:    hoverMaxH,
				Scope:        o.Scope,
				OpenDelay:    o.OpenDelay,
				Disabled:     readHoverDis,
				OnOpenChange: o.OnOpenChange,
			}, func() {
				renderCardBody(bodyCfg, nil, nil, nil, tokens)
			})
		})
		return host
	}

	// TriggerClick mode.
	hostDisabled := paintutil.EffectiveDisabled(host)
	activeSig := o.Open
	if activeSig == nil {
		activeSig = ui.NewSignal(false)
	}
	popOpen := ui.NewSignal(false)
	winHidden := c.WindowHidden()
	hostInView := host.InView(ui.InViewOptions{})

	var (
		reportedOpen bool
		openGen      uint64 = 1
		seenInView   bool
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
		actual := activeSig.Peek() && !isHostDisabledSync() && !winHidden.Peek()
		if popOpen.Peek() != actual {
			popOpen.Set(actual)
		}
	}

	beginClose := func() func() {
		oGen := openGen
		return func() {
			ui.Flush()
			if !alive || openGen != oGen {
				return
			}
			emitOpen(false)
		}
	}

	readers.WatchInt(func() int {
		bits := 0
		if activeSig.Get() {
			bits |= 1 << 0
		}
		if hostDisabled.Get() {
			bits |= 1 << 1
		}
		if winHidden.Get() {
			bits |= 1 << 2
		}
		if hostInView.Get() {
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
		iv := next&(1<<3) != 0

		if iv {
			seenInView = true
		}
		if curOpen && !reportedOpen {
			openGen++
		}
		// Direct host writes sync reportedOpen silently without firing OnOpenChange.
		reportedOpen = curOpen

		freshAncestorDisable := sessionInit && probeDis && !prevProbeDis
		sessionInit = true
		leftView := seenInView && !iv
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
		mount.BindGuardedClick(btn, func() bool {
			ui.Flush()
			return alive && !isHostDisabledSync()
		}, func() {
			emitOpen(!activeSig.Peek())
		})

		winSize := c.Size()
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(btn), hostDisabled)

		checkAvailable := func() bool {
			ui.Flush()
			if !alive || !host.Valid() || !btn.Valid() || winHidden.Peek() || (seenInView && !hostInView.Peek()) {
				return false
			}
			if isHostDisabledSync() {
				emitOpen(false)
				return false
			}
			return true
		}

		contentMaxHMemo := ui.NewMemo(func() float32 {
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

		var dlgLabel prop.Text
		if o.Title != nil {
			dlgLabel = func() string {
				if t := o.Title(); t != "" {
					return t
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "helpTipDialogLabel", nil)
			}
		} else {
			dlgLabel = i18n.Live(c, "helpTipDialogLabel")
		}

		popOpts := surface.PopoverOptions{
			Placement: o.Placement,
			Width:     wantW,
			MaxHeight: clickMaxH,
			NoPadding: true,
			Role:      ui.RoleDialog,
			Label:     dlgLabel,
			OnDismiss: func() {
				emitOpen(false)
			},
			Configure: func(panel ui.Element) {
				if o.KeepFocus {
					panel.KeepFocus()
				}
			},
		}
		surface.PopoverWith(btn, popOpen, popOpts, func() {
			renderCardBody(bodyCfg, beginClose, checkAvailable, contentMaxHMemo, tokens)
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

func neutralFace(tok theme.Tokens, face s.Color) s.Color {
	return tok.RestingSurface(face)
}

func quietBorderColor(tok theme.Tokens, highContrast bool) s.Color {
	if tok.Traits.StrongBorders || highContrast {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

func oledStrokeAttr(tok theme.Tokens, framed, active bool) s.Attr {
	if !tok.Traits.StrokeElevation {
		return s.Attr{}
	}
	restShadow := s.Shadow(s.BoxShadow{})
	if active {
		restShadow = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Selection.Border)
	} else if framed {
		restShadow = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Control)
	}
	focusWidth := theme.BorderWidthBase
	if tok.Focus.Width > theme.BorderWidthStrong {
		focusWidth = tok.Focus.Width
	}
	hoverStroke := theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Strong)
	if active {
		hoverStroke = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Selection.Border)
	}
	return s.Of(
		s.Background(tok.Surface.Canvas),
		s.BorderColor(s.Transparent),
		restShadow,
		s.Hover(s.Background(tok.Surface.Canvas), hoverStroke),
		s.Pressed(s.Background(tok.Surface.Canvas), hoverStroke),
		s.Focused(hoverStroke),
		s.FocusVisible(theme.InsideStrokeStyle(focusWidth, tok.Focus.Ring)),
		s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Shadow(s.BoxShadow{})),
	)
}
