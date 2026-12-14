package helptip

import (
	"math"
	"time"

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
	"github.com/mira-lake/mila-ui/ui/motion"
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

type clickSession struct {
	inClick            bool
	boundSig           *ui.Signal[bool]
	activeSig          *ui.Signal[bool]
	reportedOpen       bool
	retireOnOpenChange func(bool)
	sessionGen         uint64
	openGen            uint64
}

func (st *clickSession) retire(localOpen, popOpen *ui.Signal[bool]) {
	if !st.inClick {
		if localOpen.Peek() {
			localOpen.Set(false)
		}
		if popOpen.Peek() {
			popOpen.Set(false)
		}
		return
	}
	sig := st.activeSig
	fn := st.retireOnOpenChange
	wasOpen := (sig != nil && sig.Peek()) || st.reportedOpen
	st.inClick = false
	st.boundSig = nil
	st.activeSig = nil
	st.reportedOpen = false
	st.retireOnOpenChange = nil
	if popOpen.Peek() {
		popOpen.Set(false)
	}
	if sig != nil && sig.Peek() {
		sig.Set(false)
	}
	if localOpen.Peek() {
		localOpen.Set(false)
	}
	if wasOpen && fn != nil {
		fn(false)
	}
}

type resolvedBodyOpts struct {
	readTrigger  func() TriggerMode
	triggerDyn   bool
	readTitle    func() string
	titleDyn     bool
	readMarkdown func() string
	mdDyn        bool
	readSections func() []Section
	sectionsDyn  bool
	readFooter   func() *Action
	footerDyn    bool
	readDisabled func() bool
	disabledDyn  bool
	initDisabled bool
}

// HelpTip renders a compact circular "?" or "i" icon button anchored to a
// structured contextual help bubble with lightweight Markdown, hairline
// dividers, grouped shortcut rows, and optional footer actions.
func HelpTip(o Options) ui.Element {
	c := ui.Current()
	readVariant := readers.Live(o.Variant, o.VariantFunc)
	readTrigger, triggerDyn := readers.Live(o.Trigger, o.TriggerFunc), o.TriggerFunc != nil
	readPlacement, placementDyn := readers.Live(o.Placement, o.PlacementFunc), o.PlacementFunc != nil
	var initTrigger TriggerMode
	var initPlacement Placement
	readers.Untrack(func() { initTrigger = readTrigger(); initPlacement = readPlacement() })
	readIcon, _, _ := readers.Initial(o.Icon, o.IconFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readTooltip, _, _ := readers.InitialString(o.Tooltip, o.TooltipFunc)
	readTitle, titleDyn, _ := readers.InitialString(o.Title, o.TitleFunc)
	readMarkdown, mdDyn, _ := readers.InitialString(o.Markdown, o.MarkdownFunc)
	readSections, sectionsDyn := sectionSource(o)
	readFooter, footerDyn := readers.Replace(o.Footer, o.FooterFunc)
	readWidth, _, _ := readers.Initial(o.Width, o.WidthFunc)
	readMaxHeight, _, _ := readers.Initial(o.MaxHeight, o.MaxHeightFunc)
	readTriggerSize, _, _ := readers.Initial(o.TriggerSize, o.TriggerSizeFunc)
	readKeepFocus, keepFocusDyn, initKeepFocus := readers.InitialBool(o.KeepFocus, o.KeepFocusFunc)
	readOpenSig, _, _ := readers.Initial(o.Open, o.OpenFunc)
	readOpenDelay, _, _ := readers.Initial(o.OpenDelay, o.OpenDelayFunc)
	readDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readReduceLocal, reduceDyn, initReduce := readers.InitialBool(o.ReduceMotion, o.ReduceMotionFunc)
	readOnOpenChange := openChangeOpt(o.OnOpenChange, o.OnOpenChangeFunc)

	var reduced ui.Reader[bool]
	if reduceDyn {
		reduced = motion.Reduced(readReduceLocal)
	} else {
		reduced = motion.Reduced(initReduce)
	}

	localOpen := ui.NewSignal(false)
	popOpen := ui.NewSignal(false)
	alive := true
	st := &clickSession{sessionGen: 1, openGen: 1}

	probe := paintutil.NewHostProbe(true, readDisabled, nil)
	tokens := probe.Tokens()

	syncDisabled := readers.Pair[bool]{
		Read:   func() bool { return readDisabled() || probe.Get() },
		Sample: func() bool { return ui.Untrack(readDisabled) || probe.Peek() },
	}

	emitOpen := func(next bool) {
		if !alive || !st.inClick || st.activeSig == nil {
			return
		}
		sig := st.activeSig
		prev := st.reportedOpen
		if next && !prev {
			st.openGen++
		}
		if sig.Peek() != next {
			sig.Set(next)
		}
		st.reportedOpen = next
		// Always invoke the live OnOpenChange callback on user/dismiss transitions
		// so replacing or clearing OnOpenChangeFunc takes effect immediately.
		liveCb := readOnOpenChange.Peek().fn
		st.retireOnOpenChange = liveCb
		if prev != next && liveCb != nil {
			liveCb(next)
			// Re-sync in case a reentrant callback synchronously vetoed,
			// reopened, or switched sessions.
			if st.activeSig == sig {
				after := sig.Peek()
				if after && !next {
					st.openGen++
				}
				st.reportedOpen = after
			}
		}
		if !alive || !st.inClick || st.activeSig != sig {
			return
		}
		actual := sig.Peek() && !syncDisabled.Peek() && !probe.IsDisabledSync() && !c.WindowHidden().Peek()
		if popOpen.Peek() != actual {
			popOpen.Set(actual)
		}
	}

	beginClose := func() func() {
		sGen := st.sessionGen
		oGen := st.openGen
		sig := st.activeSig
		return func() {
			ui.Flush()
			if !alive || !st.inClick || st.sessionGen != sGen || st.openGen != oGen || st.activeSig != sig {
				return
			}
			emitOpen(false)
		}
	}

	host := ui.Box().Style(s.NoShrink(true)).DimDisabled(false)
	overlay.BindAnchorLifecycle(host)
	probe.Attach(host)

	btnStyle := button.Style{
		Size:     button.Compact,
		Variant:  button.Quiet,
		IconOnly: true,
		Pill:     true,
	}

	glyphFn := func() *ui.SVG {
		if ic := readIcon(); ic != nil {
			return ic
		}
		if readVariant() == VariantInfo {
			return icons.Info()
		}
		return icons.CircleHelp()
	}

	// Reconcile TriggerClick binding, host signal sync, mode switches, and
	// disabled/hidden/offscreen retirement cleanly inside one unified watch.
	type sessionSnap struct {
		mode      TriggerMode
		boundSig  *ui.Signal[bool]
		activeVal bool
		ownDis    bool
		probeDis  bool
		winHidden bool
		inView    bool
		onOpenRev uint64
	}
	winHidden := c.WindowHidden()
	hostInView := host.InView(ui.InViewOptions{})
	seenInView := false
	sessionInit := false
	prevMode := initTrigger
	probe.IsOpen = func() bool {
		return st.inClick && st.activeSig != nil && st.activeSig.Peek()
	}
	probe.Close = func() { emitOpen(false) }
	readers.WatchSnapshot(func() sessionSnap {
		mode := readTrigger()
		bound := readOpenSig()
		ownDis := readDisabled()
		probeDis := probe.Get()
		hid := winHidden.Get()
		iv := hostInView.Get()
		cbVer := readOnOpenChange.Get()
		activeVal := false
		if mode == TriggerClick {
			if bound != nil {
				activeVal = bound.Get()
			} else {
				activeVal = localOpen.Get()
			}
		}
		return sessionSnap{
			mode:      mode,
			boundSig:  bound,
			activeVal: activeVal,
			ownDis:    ownDis,
			probeDis:  probeDis,
			winHidden: hid,
			inView:    iv,
			onOpenRev: cbVer.rev,
		}
	}, func(next, prev sessionSnap) {
		if !alive {
			return
		}
		if next.inView {
			seenInView = true
		}
		modeChanged := sessionInit && next.mode != prevMode
		prevMode = next.mode
		sessionInit = true

		if next.mode != TriggerClick {
			if modeChanged {
				st.sessionGen++
				st.openGen++
			}
			if st.inClick {
				st.retire(localOpen, popOpen)
			}
			return
		}
		bindingSwapped := st.inClick && st.boundSig != next.boundSig
		if modeChanged || bindingSwapped {
			if bindingSwapped {
				st.retire(localOpen, popOpen)
			}
			st.sessionGen++
			st.openGen++
		}
		wasInClick := st.inClick
		prevReported := st.reportedOpen
		st.inClick = true
		st.boundSig = next.boundSig
		if next.boundSig != nil {
			st.activeSig = next.boundSig
		} else {
			st.activeSig = localOpen
		}
		// Refresh retired-session callback whenever we are on the active session.
		st.retireOnOpenChange = readOnOpenChange.Peek().fn

		curOpen := st.activeSig.Peek()
		if curOpen && (!wasInClick || !prevReported) {
			st.openGen++
		}
		// Direct host mutations sync reportedOpen silently without firing OnOpenChange.
		st.reportedOpen = curOpen

		// Own disabled, window-hidden, offscreen/hidden-route, or a fresh
		// paint-observed ancestor disable retires an open popover immediately.
		// When the host re-opens in the same turn it re-enables an ancestor
		// (before paint clears probeDis), let the paint pass confirm before
		// retiring so valid same-turn reopens succeed.
		freshAncestorDisable := next.probeDis && !prev.probeDis
		leftView := seenInView && !next.inView
		if (next.ownDis || next.winHidden || freshAncestorDisable || leftView) && curOpen {
			emitOpen(false)
			return
		}
		if curOpen && next.probeDis {
			probe.Repaint()
		}
		wantPop := curOpen && !next.ownDis && !next.winHidden && !leftView
		if popOpen.Peek() != wantPop {
			popOpen.Set(wantPop)
		}
	})

	ui.OnCleanup(func() {
		alive = false
		st.retire(localOpen, popOpen)
	})

	bodyOpts := resolvedBodyOpts{
		readTrigger:  readTrigger,
		triggerDyn:   triggerDyn,
		readTitle:    readTitle,
		titleDyn:     titleDyn,
		readMarkdown: readMarkdown,
		mdDyn:        mdDyn,
		readSections: readSections,
		sectionsDyn:  sectionsDyn,
		readFooter:   readFooter,
		footerDyn:    footerDyn,
		readDisabled: syncDisabled.Get,
		disabledDyn:  true,
		initDisabled: initDisabled,
	}

	mountClickOverlay := func(anchor ui.Element, keepFocus bool) {
		winSize := c.Size()
		anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(anchor), syncDisabled)

		checkAvailable := func() bool {
			ui.Flush()
			if !alive || !host.Valid() || !anchor.Valid() || syncDisabled.Peek() || winHidden.Peek() || (seenInView && !hostInView.Peek()) {
				return false
			}
			if probe.IsDisabledSync() {
				emitOpen(false)
				return false
			}
			return true
		}

		wantWMemo := ui.NewMemo(func() float32 {
			wantW := uimath.FinitePositiveOr(readWidth(), defaultWidth)
			winW := winSize.Get().Width
			if winW > 0 {
				wantW = min(wantW, max(minBubbleWidth, winW-24))
			}
			return wantW
		})
		maxHMemo := ui.NewMemo(func() float32 {
			fallbackMaxH := defaultMaxHeight
			if actionHasLabel(readFooter()) {
				fallbackMaxH = defaultFooterMaxHeight
			}
			return uimath.FinitePositiveOr(readMaxHeight(), fallbackMaxH)
		})
		contentMaxHMemo := ui.NewMemo(func() float32 {
			sz := winSize.Get()
			r := anchorLayout.Bounds().Get()
			if r.W == 0 && r.H == 0 && anchor.Valid() {
				r = anchor.Bounds()
			}
			return popoverContentMaxHeight(sz.Width, sz.Height, r, readPlacement(), wantWMemo.Get(), maxHMemo.Get())
		})

		paintutil.InertOwner().Disabled(readDisabled).Children(func() {
			ui.DynamicOn(func() uint64 {
				return (uint64(math.Float32bits(wantWMemo.Get())) << 32) | uint64(math.Float32bits(maxHMemo.Get()))
			}, func(bits uint64) {
				w := math.Float32frombits(uint32(bits >> 32))
				mh := math.Float32frombits(uint32(bits))
				mountPl := func(pl surface.Placement) {
					popOpts := surface.PopoverOptions{
						Placement: pl,
						Width:     w,
						MaxHeight: mh,
						NoPadding: true,
						Role:      ui.RoleDialog,
						Label: func() string {
							if t := readTitle(); t != "" {
								return t
							}
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "helpTipDialogLabel", nil)
						},
						OnDismiss: func() {
							emitOpen(false)
						},
						Configure: func(panel ui.Element) {
							if keepFocus {
								panel.KeepFocus()
							}
						},
					}
					surface.PopoverWith(anchor, popOpen, popOpts, func() {
						renderCardBody(bodyOpts, beginClose, checkAvailable, contentMaxHMemo, tokens)
					})
				}
				if placementDyn {
					ui.DynamicOn(readPlacement, mountPl)
				} else {
					mountPl(initPlacement)
				}
			})
		})
	}

	mountHoverOverlay := func(anchor ui.Element) {
		theme.WithReducedMotion(reduced, func() {
			ui.DynamicOn(func() uint64 {
				w := uimath.FinitePositiveOr(readWidth(), defaultWidth)
				mh := uimath.FinitePositiveOr(readMaxHeight(), defaultMaxHeight)
				return (uint64(math.Float32bits(w)) << 32) | uint64(math.Float32bits(mh))
			}, func(sizeBits uint64) {
				w := math.Float32frombits(uint32(sizeBits >> 32))
				mh := math.Float32frombits(uint32(sizeBits))
				ui.DynamicOn(func() hovercard.Placement {
					return toHoverCard(readPlacement())
				}, func(pl hovercard.Placement) {
					ui.DynamicOn(readOpenDelay, func(delay time.Duration) {
						hovercard.HoverCard(anchor, hovercard.Options{
							Placement: pl,
							Width:     w,
							MaxHeight: mh,
							Scope:     o.Scope,
							OpenDelay: delay,
							Disabled:  func() bool { return syncDisabled.Get() },
							OnOpenChange: func(next bool) {
								if fn := readOnOpenChange.Peek().fn; fn != nil {
									fn(next)
								}
							},
						}, func() {
							renderCardBody(bodyOpts, nil, nil, nil, tokens)
						})
					})
				})
			})
		}).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	}

	type triggerVariantKey struct {
		keepFocus bool
		mode      TriggerMode
	}

	buildTriggerAndOverlays := func(tv triggerVariantKey) {
		keepFocus := tv.keepFocus
		mode := tv.mode
		// Any dynamic KeepFocus or TriggerMode rebuild invalidates stale press tickets
		// and guarantees TriggerHover's HoverCard never overwrites TriggerClick's
		// ObserveInput / OnKey slots on a shared button node.
		st.sessionGen++
		btn := button.Button("", button.Options{
			Icon:  glyphFn,
			Style: btnStyle,
		})
		if disabledDyn {
			btn.Disabled(readDisabled)
		} else if initDisabled {
			btn.Disabled(true)
		}
		if keepFocus {
			btn.KeepFocus()
		}

		btn.Label(func() string {
			if l := readLabel(); l != "" {
				return l
			}
			loc := i18n.ResolveLocaleIn(c)
			if readVariant() == VariantInfo {
				return i18n.TextFor(loc, "helpTipInfoLabel", nil)
			}
			return i18n.TextFor(loc, "helpTipHelpLabel", nil)
		})

		btn.Tooltip(func() string {
			if readTrigger() != TriggerClick || popOpen.Get() {
				return ""
			}
			return readTooltip()
		})
		btn.HasPopup(ui.PopupDialog).Expanded(func() bool {
			return readTrigger() == TriggerClick && popOpen.Get()
		})

		btn.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hc := tok.HighContrast || c.Preferences().HighContrast
			sz := uimath.FinitePositiveOr(readTriggerSize(), defaultTriggerSize)
			active := readTrigger() == TriggerClick && popOpen.Get()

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
				s.Width(sz),
				s.Height(sz),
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

		// Configure focus ring visibility cleanly across OLED vs non-OLED themes.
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
		readers.WatchSnapshot(tokens.Get, func(next, _ *theme.Tokens) {
			syncFocusRing(next)
		})

		if mode == TriggerHover {
			mountHoverOverlay(btn)
			return
		}

		btnGuard := mount.GuardPress(btn, probe, func() uint64 { return st.sessionGen }, func() bool {
			if probe.Peek() {
				return true
			}
			return ui.Untrack(readDisabled)
		})

		btn.OnClick(func() {
			if !alive || !btnGuard.AllowClick() {
				return
			}
			if ui.Untrack(func() bool { return readTrigger() != TriggerClick }) {
				return
			}
			if !st.inClick || st.activeSig == nil {
				return
			}
			emitOpen(!st.activeSig.Peek())
		})

		mountClickOverlay(btn, keepFocus)
	}

	host.Children(func() {
		if keepFocusDyn || triggerDyn {
			ui.DynamicOn(func() triggerVariantKey {
				return triggerVariantKey{
					keepFocus: readKeepFocus(),
					mode:      readTrigger(),
				}
			}, buildTriggerAndOverlays)
		} else {
			buildTriggerAndOverlays(triggerVariantKey{
				keepFocus: initKeepFocus,
				mode:      initTrigger,
			})
		}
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
