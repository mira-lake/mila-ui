package sessioncanvas

import (
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// DefaultMaxWidth is the default maximum width in DIPs of the
	// centered Body and BottomDock column in standard scrollable reading mode.
	DefaultMaxWidth float32 = 780
	// DefaultLeftRailTop is the default top inset in DIPs for the
	// floating top-left LeftRail slot.
	DefaultLeftRailTop float32 = 10
	// DefaultLeftRailLeft is the default left inset in DIPs for
	// the floating top-left LeftRail slot.
	DefaultLeftRailLeft float32 = 8
	// DefaultLeftRailMinWidth is the default minimum effective
	// primary column width in DIPs required to mount the LeftRail slot.
	DefaultLeftRailMinWidth float32 = 440
	// DefaultLeftRailClearance is the default horizontal space in
	// DIPs reserved past LeftRailLeft so centered reading content never
	// collides with the floating rail.
	DefaultLeftRailClearance float32 = 44
)

// State retains per-session scroll position, measured viewport dimensions, and
// companion panel state for one mounted session canvas. Its zero value is ready
// to use; retain one instance per mounted session and window. Call
// DismissTransient when switching sessions or hiding the canvas.
type State struct {
	mountedScroll *ui.ScrollState
	// Scroll binds external tracking at mount. Remount to replace it.
	Scroll    *ui.ScrollState
	track     ui.Element
	list      *sessionList
	lastSize  ui.Size
	follow    followMode
	listAway  bool
	listPlace sessionPlace
	// Companion holds transient overlay, settings popover, and reorder state for the embedded CompanionPane.
	Companion CompanionState
}

type followMode uint8

const (
	followOff followMode = iota
	followAtEnd
	followRequested
)

func (s *State) releaseLatest() {
	if s.follow == followRequested {
		s.follow = followAtEnd
	}
}

// Refresh publishes direct edits to retained canvas fields. Call Refresh on the
// UI thread.
func (s *State) Refresh() {
	if s == nil {
		return
	}
	s.Companion.Refresh()
}

// FollowLatest moves the reading track to its end and keeps new
// content visible until the user scrolls away. Scrolling back to the end
// resumes following. Call on explicit navigation, not on every text update.
func (s *State) FollowLatest() {
	if s == nil {
		return
	}
	s.follow = followRequested
	s.listAway = false
	s.listPlace = sessionPlace{}
	if s.track.Valid() {
		if s.list != nil {
			s.list.follow(true)
			if _, _, pending := s.mountedScroll.Target(); !pending {
				return
			}
		} else {
			s.track.FollowEnd()
		}
	}
	scroll := s.mountedScroll
	if scroll == nil {
		scroll = panelchrome.ScrollState(&s.Scroll)
	}
	scroll.ScrollTo(0, math.MaxFloat32)
}

// DismissTransient closes open companion popovers and cancels any active
// card-reorder gesture without altering persistent preferences or scroll state.
func (s *State) DismissTransient() {
	if s == nil {
		return
	}
	s.Companion.DismissTransient()
}

// Options configures a mechanism-agnostic Canvas.
//
// In standard scrollable reading mode (FullBleed == false), Body is centered
// inside a full-width ui.ScrollView so the vertical scrollbar always pins to the
// far-right edge of the canvas while Body and BottomDock shift left and
// re-center together whenever CompanionPane docks on the right.
//
// In FullBleed mode (FullBleed == true), the outer ui.ScrollView is omitted so
// custom-scrolling or terminal viewports fill the canvas directly while still
// reserving right-side clearance for a docked CompanionPane and supporting the
// companion overlay and LeftRail slot. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// LatestLabel enables a jump button while the reading track is
	// away from its end. Nil or empty hides the button.
	LatestLabel prop.Text
	// Body builds the primary session reading content or full-bleed viewport synchronously during build.
	Body func()
	// BottomDock optionally renders fixed bottom chrome aligned with Body (such as a composer and environment footer).
	BottomDock func()
	// LeftRail optionally renders a top-left floating rail slot that hides automatically when narrower than LeftRailMinWidth.
	LeftRail func()
	// FullBleed omits the outer ScrollView so custom-scrolling or terminal viewports fill the canvas directly.
	FullBleed bool
	// MaxWidth caps the centered Body and BottomDock column width in DIP; <= 0 uses the default reading column width.
	MaxWidth float32
	// ExpandBody allows prose and list rows to fill the available width while
	// keeping the bottom dock centered within MaxWidth. Ignored in FullBleed.
	ExpandBody bool
	// BodyPaddingX sets horizontal padding around the centered reading column in DIP; <= 0 uses the default.
	BodyPaddingX float32
	// BodyPaddingTop sets top padding inside the scrollable reading track in DIP; <= 0 uses the default.
	BodyPaddingTop float32
	// BodyPaddingBottom sets bottom padding inside the scrollable reading track in DIP; <= 0 uses the default.
	BodyPaddingBottom float32
	// LeftRailTop sets the top offset of LeftRail in DIP; <= 0 uses the default.
	LeftRailTop float32
	// LeftRailLeft sets the leading horizontal inset of LeftRail in DIP; <= 0 uses the default.
	LeftRailLeft float32
	// LeftRailMinWidth sets the minimum canvas width in DIP required to display LeftRail; <= 0 uses the default.
	LeftRailMinWidth float32
	// LeftRailClearance sets horizontal space reserved past LeftRailLeft in DIP; <= 0 defaults to DefaultLeftRailClearance.
	LeftRailClearance float32
	// Companion configures the integrated top-right dual-mode CompanionPane.
	Companion CompanionOptions
	// Label sets the accessible label for the session canvas container.
	Label prop.Text
}

// Canvas renders a mechanism-agnostic primary session canvas hosting an
// optional full-width scrollable reading track (or full-bleed custom viewport),
// an aligned BottomDock slot, an auto-hiding top-left LeftRail slot, and a
// true-floating dual-mode CompanionPane on the top-right.
//
// Retain one State per mounted session and window; Canvas panics if state is
// nil. It performs no I/O and starts no goroutines.
func Canvas(state *State, o Options) ui.Element {
	return sessionCanvas(state, o, nil)
}

func sessionCanvas(state *State, o Options, makeList func(sessionColumn) *sessionList) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("sessioncanvas: Canvas requires a non-nil *State")
	}

	label := panelchrome.PropTextOr(o.Label, "Session canvas")
	maxW := o.MaxWidth
	if !threadcore.IsFinitePositive(maxW) {
		maxW = DefaultMaxWidth
	}
	bodyPadX := o.BodyPaddingX
	if !threadcore.IsFinitePositive(bodyPadX) {
		bodyPadX = theme.SpaceSection
	}
	bodyPadTop := o.BodyPaddingTop
	if !threadcore.IsFinitePositive(bodyPadTop) {
		if len(o.Companion.Cards) > 0 {
			bodyPadTop = o.Companion.effectiveStackTop()
		} else {
			bodyPadTop = theme.SpacePanel
		}
	}
	bodyPadBottom := o.BodyPaddingBottom
	if !threadcore.IsFinitePositive(bodyPadBottom) {
		bodyPadBottom = theme.SpaceControl
	}
	leftRailTop := o.LeftRailTop
	if !threadcore.IsFinitePositive(leftRailTop) {
		leftRailTop = DefaultLeftRailTop
	}
	leftRailLeft := o.LeftRailLeft
	if !threadcore.IsFinitePositive(leftRailLeft) {
		leftRailLeft = DefaultLeftRailLeft
	}
	leftRailMinW := o.LeftRailMinWidth
	if !threadcore.IsFinitePositive(leftRailMinW) {
		leftRailMinW = DefaultLeftRailMinWidth
	}
	leftRailClearance := o.LeftRailClearance
	if !threadcore.IsFinitePositive(leftRailClearance) {
		leftRailClearance = DefaultLeftRailClearance
	}

	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		Role(ui.RoleRegion).Label(label)
	size := root.Size()
	mount.Bind(state, func(s *State) {
		if last := ui.Untrack(size.Get); last.Width > 0 && last.Height > 0 {
			s.lastSize = last
		}
		s.DismissTransient()
	})
	viewport := ui.NewMemoFunc(func() *ui.Size {
		v := size.Get()
		// The first layout on return already restores the reading position.
		// Using the whole window here can dock a panel in a narrow column
		// and rewrap the row just above the reader.
		if v.Width <= 0 || v.Height <= 0 {
			v = state.lastSize
		}
		if v.Width <= 0 || v.Height <= 0 {
			v = c.Size().Get()
		}
		if o.Companion.AvailableWidth != nil {
			if w := o.Companion.AvailableWidth(); threadcore.IsFinitePositive(w) {
				v.Width = w
			}
		}
		if o.Companion.AvailableHeight != nil {
			if h := o.Companion.AvailableHeight(); threadcore.IsFinitePositive(h) {
				v.Height = h
			}
		}
		return &v
	}, func(a, b *ui.Size) bool { return *a == *b })
	hasCompanion := len(o.Companion.Cards) > 0
	prefs := o.Companion.Prefs
	if prefs == nil {
		prefs = &state.Companion.fallbackPrefs
	}
	if hasCompanion {
		prefs.Normalize(o.Companion.Cards)
	}
	reserve := func() float32 {
		if !hasCompanion {
			return 0
		}
		state.Companion.updates.Changes()
		state.Companion.content.Changes()
		return ResolveCompanionMetrics(viewport.Get().Width, prefs, o.Companion).ReserveWidth
	}
	showLeftRail := func() bool { return o.LeftRail != nil && viewport.Get().Width-reserve() >= leftRailMinW }
	bodyPadLeft := func() float32 {
		if showLeftRail() {
			return max(bodyPadX, leftRailLeft+leftRailClearance)
		}
		return bodyPadX
	}
	bodyPadRight := func() float32 { return bodyPadX + reserve() }
	return root.Children(func() {
		ui.Column().Key("session-canvas-main").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			if o.FullBleed {
				ui.Box().Key("session-canvas-fullbleed").
					Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.PaddingEnd(reserve)).
					Children(func() {
						if o.Body != nil {
							o.Body()
						}
					})
				if o.BottomDock != nil {
					ui.Box().Key("session-canvas-dock-fullbleed").
						Style(style.Width(style.Fill), style.NoShrink(true), style.MinWidth(0), style.PaddingEnd(reserve)).
						Children(func() {
							o.BottomDock()
						})
				}
			} else {
				host := ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
				host.Children(func() {
					// Both tracks span the canvas. Only the content moves when a
					// companion docks, keeping the scrollbar at the outer edge.
					lane := sessionColumn{width: maxW, top: bodyPadTop, bottom: bodyPadBottom, left: bodyPadLeft, right: bodyPadRight}
					if o.ExpandBody {
						lane.width = 0
					}
					scrollEl, scroll := state.mountTrack(lane, makeList)
					away := func(tolerance float32) bool { return scroll.MaxY()-scroll.Y() > tolerance }
					list := state.list
					if list != nil {
						away = func(tolerance float32) bool { return scroll.MaxY() > tolerance && !list.atEnd() }
					}
					if o.BottomDock != nil {
						showFade := func() bool { return away(2) }
						fade := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Size(style.Fill), style.ZIndex(2)).IgnoreInput(true).AccessHidden(true)
						rtl := mount.WatchRTL(c, fade, func(bool) { fade.Repaint() })
						fadeTokens := paintutil.ObserveTheme(fade)
						fade.Draw(func(pt *ui.Painter, r ui.Rect) {
							if !showFade() || r.W <= 0 || r.H <= 0 {
								return
							}
							fadeH := min(float32(24), r.H*0.20)
							const scrollbarGutter float32 = 12
							x := r.X
							w := r.W - scrollbarGutter
							if rtl.Peek() {
								x = r.X + scrollbarGutter
							}
							if fadeH <= 0 || w <= 0 {
								return
							}
							tok := paintutil.PainterTokens(pt.Theme(), fadeTokens.Peek())
							fadeBg := paintutil.PainterColor(pt, tok, tok.Surface.Canvas)

							pt.FillGradient(ui.Rect{X: x, Y: r.Y + r.H - fadeH, W: w, H: fadeH}, ui.LinearGradient{
								From:  paintutil.TransparentOf(fadeBg),
								To:    fadeBg,
								Angle: 180,
								End:   0.92,
							}, 0)
						})
						paintutil.Bind(func() uint64 { return paintutil.TokenStamp(fadeTokens.Get()) }, fade)
						ui.Watch(showFade, func(bool, bool) { fade.Repaint() })
					}
					var body ui.Element
					if makeList == nil {
						scrollEl.Children(func() {
							body = lane.content(o.Body, style.Padding(bodyPadTop, 0, bodyPadBottom, 0))
						})
					}
					state.bindReadingInput(host, scrollEl, body, scroll)
					if o.LatestLabel != nil {
						handoff := mount.HandoffOnRemoval{PreventScroll: true}
						handoff.Bind(scrollEl.TabStop(false).FocusRing(false))
						ui.Show(func() bool { return away(1) && o.LatestLabel() != "" }, func() {
							ui.Row().Style(
								style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(theme.SpaceGroup),
								style.PaddingStart(bodyPadLeft), style.PaddingEnd(bodyPadRight), style.Justify(style.Center), style.ZIndex(3),
							).PassThrough(true).Children(func() {
								btn := button.Button(o.LatestLabel, button.Options{Icon: icons.ArrowDown, Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Key("session-latest").KeepFocus()
								handoff.Watch(btn)
								button.BindClick(btn, nil, func() { state.FollowLatest() })
							})
						})
					}
				})
				if o.BottomDock != nil {
					ui.Column().Key("session-canvas-dock-wrap").
						Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Align(style.Center), style.Padding(theme.SpaceTight, 0, theme.SpaceGroup, 0), style.PaddingStart(bodyPadLeft), style.PaddingEnd(bodyPadRight)).
						Children(func() {
							ui.Column().Key("session-canvas-dock").
								Style(style.Width(style.Fill), style.MaxWidth(maxW), style.MinWidth(0), style.Gap(theme.SpaceTight)).
								Children(func() {
									o.BottomDock()
								})
						})
				}
			}
		})

		ui.Show(showLeftRail, func() {
			ui.Box().Key("session-canvas-left-rail").
				Style(style.Position(style.Absolute), style.Top(leftRailTop), style.InsetStart(leftRailLeft), style.ZIndex(5)).
				PassThrough(true).
				Children(func() {
					o.LeftRail()
				})
		})

		if hasCompanion {
			compOpts := o.Companion
			compOpts.Prefs = prefs
			compOpts.AvailableWidth = func() float32 { return viewport.Get().Width }
			compOpts.AvailableHeight = func() float32 { return viewport.Get().Height }
			CompanionPane(&state.Companion, compOpts).Key("session-canvas-companion")
		}
	})
}

// ScrollBounds returns the committed reading viewport, empty in FullBleed.
func (s *State) ScrollBounds() ui.Rect {
	if s == nil {
		return ui.Rect{}
	}
	return s.track.Bounds()
}

// AtEnd reports whether the mounted reading track shows its end. For a
// virtual transcript this uses the list's actual placement, even when the
// total height is estimated. It returns false without a reading track.
func (s *State) AtEnd() bool {
	if s == nil || !s.track.Valid() {
		return false
	}
	if s.list != nil {
		return s.list.atEnd()
	}
	return s.mountedScroll != nil && s.mountedScroll.Y() >= s.mountedScroll.MaxY()
}

func (s *State) mountTrack(lane sessionColumn, makeList func(sessionColumn) *sessionList) (ui.Element, *ui.ScrollState) {
	// Dynamic replacement can mount the new track before cleaning up
	// the previous list. Preserve its exact position before losing it.
	if s.list != nil && s.track.Valid() {
		s.listAway = !ui.Untrack(s.list.atEnd)
	}
	scroll := panelchrome.ScrollState(&s.Scroll)
	external := ui.Untrack(func() bool {
		_, target, active := scroll.Target()
		return active && target != math.MaxFloat32
	})
	if external {
		s.releaseLatest()
		s.listPlace = sessionPlace{}
	}
	var scrollEl ui.Element
	s.list = nil
	if makeList != nil {
		s.list = makeList(lane)
		scrollEl = s.list.track
	} else {
		s.listPlace = sessionPlace{}
		scrollEl = ui.ScrollView()
	}
	s.mountedScroll = scroll
	scrollEl.Key("session-canvas-scroll").TrackScroll(scroll).Ref(&s.track).
		Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		ScrollbarInsets(style.Pad(4, 0, 4, 0))
	if s.follow != followOff {
		y := ui.Untrack(scroll.Y)
		latest := !external && (s.follow == followRequested || y >= ui.Untrack(scroll.MaxY) && (s.list == nil || !s.listAway))
		if s.list != nil {
			// TrackScroll restores a list by its top row and offset.
			// Replaying an estimated absolute Y would lose that anchor.
			s.list.follow(latest)
		} else {
			scrollEl.FollowEnd()
			if !latest && !external {
				scroll.ScrollTo(0, y)
			}
		}
		if latest {
			s.follow = followRequested
			scroll.ScrollTo(0, math.MaxFloat32)
		}
	}
	// A retiring track can consume a target without ever displaying it.
	ui.AfterFrame(func() {
		if s.follow == followRequested && s.track == scrollEl && scrollEl.Bounds().H > 0 {
			s.releaseLatest()
		}
	})
	ui.OnCleanup(func() {
		if s.track == scrollEl {
			// The last few DIPs can round to MaxY in an estimated track.
			s.listAway = s.list != nil && !ui.Untrack(s.list.atEnd)
			s.track = ui.Element{}
			s.mountedScroll = nil
			s.list = nil
		}
	})
	return scrollEl, scroll
}

func (s *State) bindReadingInput(host, track, body ui.Element, scroll *ui.ScrollState) {
	c, list := ui.Current(), s.list
	unlock := s.holdSelection(track, body, scroll)
	takeOver := func() {
		unlock()
		s.releaseLatest()
		if list != nil {
			list.cancel()
		}
	}
	host.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 {
			return false
		}
		takeOver()
		// A very tall row can push wheel animation targets past
		// float32's single-DIP precision. Apply just those wheel
		// steps to the row anchor. Keep the list's key handler.
		return list != nil && !ev.Precise && ui.Untrack(scroll.Y) >= 1<<24 && list.scrollBy(ev.DY)
	})
	// Children get first refusal. Native buttons activate on Space
	// after key propagation, so leave that key to the focused child.
	scrollKey := func(k ui.Key) bool {
		switch k {
		case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd, ui.KeySpace:
			return true
		}
		return false
	}
	track.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && scrollKey(ev.Key) && !c.FocusTakesText() && (ev.Key != ui.KeySpace || track.Focused()) {
			takeOver()
		}
		return false
	})
	// With no focused control, scroll keys go to the track under the pointer.
	var over bool
	host.OnHover(func(inside bool) { over = inside })
	ui.Watch(func() bool {
		return slices.ContainsFunc(c.KeysDown(), scrollKey)
	}, func(down, _ bool) {
		if down && over && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
			takeOver()
		}
	})
}

// The native follow policy resumes on every layout that still shows the
// end. Hold before layout until content grows past the reading position,
// the drag ends, or the reader takes over.
func (s *State) holdSelection(track, body ui.Element, scroll *ui.ScrollState) func() {
	drag := mount.SelectionDrag()
	list := s.list
	var hold *ui.FrameLoop
	unlock := func() {
		if hold != nil {
			hold.Stop()
			hold = nil
		}
	}
	ui.Watch(func() bool {
		root := drag.Get()
		return root.Valid() && root.FocusWithin() && track.FocusWithin()
	}, func(active, _ bool) {
		if !active || s.follow == followOff || !s.AtEnd() {
			return
		}
		y := ui.Untrack(scroll.Y)
		hold = ui.OnFrame(func(ui.Frame) bool {
			root := drag.Peek()
			_, target, explicit := scroll.Target()
			if !root.Valid() || !ui.Untrack(root.Selecting) || !s.AtEnd() || explicit && (list != nil || target != y) {
				return false
			}
			if list != nil {
				list.hold()
			} else {
				// Keep upward edge steps and clamped offsets when the
				// next layout would otherwise follow growing content.
				y = min(y, track.LayoutBounds().Y-body.LayoutBounds().Y)
				scroll.ScrollTo(0, y)
			}
			return true
		})
		ui.OnCleanup(unlock)
	})
	return unlock
}
