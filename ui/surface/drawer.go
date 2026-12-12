package surface

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DrawerSide selects the window edge from which a Drawer enters.
type DrawerSide uint8

const (
	// DrawerRight is the default trailing-edge panel.
	DrawerRight DrawerSide = iota
	// DrawerLeft opens from the leading edge.
	DrawerLeft
)

// DrawerScrim selects the backdrop tint behind an open Drawer.
type DrawerScrim uint8

const (
	// DrawerScrimDefault dims the underlying page with the theme's modal scrim.
	DrawerScrimDefault DrawerScrim = iota
	// DrawerScrimSubtle uses a lighter scrim that preserves underlying color
	// fidelity while signaling modal focus.
	DrawerScrimSubtle
	// DrawerScrimTransparent leaves the underlying page untinted while still
	// intercepting outside clicks to dismiss the drawer.
	DrawerScrimTransparent
)

// DrawerOptions configures a window-edge modal. Width defaults to 460 DIP and
// clamps to the viewport. Below 720 DIP the panel fills the window. Title and
// Description name the native dialog. Zero Scrim preserves the default modal
// scrim. ReduceMotion makes enter and exit transitions immediate in addition
// to system reduced-motion preferences.
// Optional *Func fields override their static counterparts reactively when non-nil.
type DrawerOptions struct {
	Title            string
	TitleFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Side             DrawerSide
	SideFunc         func() DrawerSide
	Scrim            DrawerScrim
	ScrimFunc        func() DrawerScrim
	Width            float32
	WidthFunc        func() float32
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OpenFunc         func() *ui.Signal[bool]
	Configure        func(panel ui.Element)
	OnDismiss        func()
}

var drawerSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond}}

// Drawer builds a full-height panel with a title and close control, a scrolling
// body, and optional wrapping actions. Oversized headers and action rows scroll
// independently. Closing only changes open.
//
// Native DialogBase owns modal focus and focus return. The panel remains modal
// and hit-testable until its exit finishes, then returns focus. Reopening during
// exit retargets the native spring from its current position. ReduceMotion makes
// changes immediate with zero pending frames. Passing a nil open signal renders
// nothing safely.
func Drawer(open *ui.Signal[bool], o DrawerOptions, body, actions func(), scroll *ui.ScrollState) {
	owner := modalOwner()
	if open == nil && o.OpenFunc == nil {
		return
	}

	c := ui.Current()
	winSize := c.Size()
	winHidden := c.WindowHidden()
	probe := attachHostProbe(owner, true)
	tokens := probe.Tokens()
	dirReader := mount.WatchDirection(c, owner)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	readTitle, titleDyn, initTitle := readers.InitialString(o.Title, o.TitleFunc)
	readDesc, descDyn, initDesc := readers.InitialString(o.Description, o.DescriptionFunc)
	readWidth, _, _ := readers.Initial(o.Width, o.WidthFunc)
	readDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)
	disReader := combinedDisabledReader{readSync: readDisabled, probe: probe}

	readSide := func() DrawerSide { return o.Side }
	if o.SideFunc != nil {
		m := ui.NewMemo(o.SideFunc)
		readSide = m.Get
	}
	readScrim := func() DrawerScrim { return o.Scrim }
	if o.ScrimFunc != nil {
		m := ui.NewMemo(o.ScrimFunc)
		readScrim = m.Get
	}

	readOpenSig := func() *ui.Signal[bool] { return open }
	if o.OpenFunc != nil {
		m := ui.NewMemo(o.OpenFunc)
		readOpenSig = m.Get
	}

	initSig := ui.Untrack(readOpenSig)
	initOpen := initSig != nil && initSig.Peek() && !disReader.Peek()
	initImmediate := reduced.Peek() || winHidden.Peek() || disReader.Peek()
	initProgress := float32(0)
	if initOpen && initImmediate {
		initProgress = 1
	}

	anim := ui.NewAnimated(initProgress, drawerSpring)
	present := ui.NewSignal(initOpen)
	if initOpen && !initImmediate {
		anim.Animate(1, drawerSpring)
	}

	alive := true
	ui.OnCleanup(func() {
		alive = false
		anim.Stop()
	})

	desiredPresent := initOpen
	setPresent := func(on bool) {
		desiredPresent = on
		if present.Peek() == on {
			return
		}
		present.Set(on)
	}

	lastSig := initSig

	type drawerEnv struct {
		sig       *ui.Signal[bool]
		open      bool
		reduced   bool
		hidden    bool
		ownerDis  bool
		immediate bool
	}

	initialized := false
	readers.WatchSnapshot(func() drawerEnv {
		sig := readOpenSig()
		op := sig != nil && sig.Get()
		red := reduced.Get()
		hid := winHidden.Get()
		dis := disReader.Get()
		return drawerEnv{
			sig:       sig,
			open:      op,
			reduced:   red,
			hidden:    hid,
			ownerDis:  dis,
			immediate: red || hid || dis,
		}
	}, func(next, _ drawerEnv) {
		if !alive {
			return
		}
		if !initialized {
			initialized = true
			return
		}
		// Swapping the open signal model resets presentation immediately without
		// animating the old model's exit or mutating either host signal.
		if next.sig != lastSig {
			lastSig = next.sig
			if next.sig == nil || !next.open || next.ownerDis {
				paintutil.Snap(anim, 0)
				setPresent(false)
				return
			}
			setPresent(true)
			if next.immediate {
				paintutil.Snap(anim, 1)
			} else {
				paintutil.Snap(anim, 0)
				anim.Animate(1, drawerSpring)
			}
			return
		}

		if next.sig == nil {
			paintutil.Snap(anim, 0)
			setPresent(false)
			return
		}
		if next.ownerDis {
			paintutil.Snap(anim, 0)
			setPresent(false)
			return
		}
		if next.open {
			setPresent(true)
			if next.immediate {
				paintutil.Snap(anim, 1)
			} else if anim.Target() != 1 || (ui.Untrack(anim.Settled) && anim.Peek() != 1) {
				anim.Animate(1, drawerSpring)
			}
			return
		}
		// Closing.
		if !present.Peek() {
			paintutil.Snap(anim, 0)
			return
		}
		if next.immediate || (anim.Peek() == 0 && anim.Velocity() == 0) {
			paintutil.Snap(anim, 0)
			setPresent(false)
			return
		}
		if anim.Target() != 0 || (ui.Untrack(anim.Settled) && anim.Peek() != 0) {
			anim.Animate(0, drawerSpring)
		}
	})

	// Unmount the modal layer once the closing spring settles at 0.
	ui.Watch(anim.Settled, func(settled, _ bool) {
		if !alive || !settled {
			return
		}
		sig := ui.Untrack(readOpenSig)
		wantOpen := sig != nil && sig.Peek() && !disReader.Peek()
		if !wantOpen && anim.Peek() == 0 && present.Peek() {
			setPresent(false)
		}
	})

	requestDismiss := func() {
		if !alive {
			return
		}
		ownerDis := disReader.Peek()
		if ownerDis {
			// Temporary hide when host is disabled: preserve host open and fire 0 OnDismiss.
			paintutil.Snap(anim, 0)
			setPresent(false)
			return
		}
		sig := ui.Untrack(readOpenSig)
		wasOpen := sig != nil && sig.Peek()
		if wasOpen {
			desiredPresent = false
			sig.Set(false)
			if o.OnDismiss != nil {
				o.OnDismiss()
			}
		}
		// Re-read current open signal (which OnDismiss may have reopened or
		// swapped via OpenFunc), availability, and motion state before deciding
		// whether to stay open or animate out.
		curSig := ui.Untrack(readOpenSig)
		curDis := disReader.Peek()
		curImm := reduced.Peek() || winHidden.Peek() || curDis
		wantOpen := curSig != nil && curSig.Peek() && !curDis

		if curSig != lastSig {
			lastSig = curSig
		}
		if curDis {
			paintutil.Snap(anim, 0)
			setPresent(false)
			return
		}
		if wantOpen {
			setPresent(true)
			if curImm {
				paintutil.Snap(anim, 1)
			} else if anim.Target() != 1 || (ui.Untrack(anim.Settled) && anim.Peek() != 1) {
				anim.Animate(1, drawerSpring)
			}
			return
		}
		if curImm {
			paintutil.Snap(anim, 0)
			setPresent(false)
			return
		}
		if wasOpen || anim.Peek() > 0 || !ui.Untrack(anim.Settled) {
			if anim.Target() != 0 {
				anim.Animate(0, drawerSpring)
			}
			// Refuse immediate disposal while exit animates; keep backdrop modal.
			setPresent(true)
		} else {
			setPresent(false)
		}
	}

	// Intercept native DialogBase dismissal (Escape or backdrop press). While
	// an animated exit runs, refuse immediate layer disposal so the drawer stays
	// modal and hit-testable until its slide-out completes (or retargets).
	ui.Watch(present.Get, func(cur, prev bool) {
		if !alive || cur == desiredPresent {
			return
		}
		if prev && !cur && desiredPresent {
			requestDismiss()
		}
	})

	ui.DialogBase(present, func(back, panel ui.Element) {
		back.Direction(dirReader.Peek())
		ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
			if back.Valid() {
				back.Direction(next)
			}
		})

		back.Style(s.Dynamic(func() s.Attr {
			align := s.End
			if readSide() == DrawerLeft {
				align = s.Start
			}
			return s.Of(s.Justify(s.Start), s.Align(align))
		}))

		// Paint the backdrop scrim on a passive underlay child driven by
		// LiveOpacity so fade frames keep Made == 0, Measured == 0.
		back.Children(func() {
			ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.ZIndex(-1),
					s.Dynamic(func() s.Attr {
						return s.Background(drawerScrimBaseColor(*tokens.Get(), readScrim()))
					}),
					ui.LiveOpacity(anim),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true)
		})

		if titleDyn {
			panel.Label(readTitle)
		} else {
			panel.Label(initTitle)
		}
		if descDyn {
			panel.Description(readDesc)
		} else if initDesc != "" {
			panel.Description(initDesc)
		}

		panel.MaterialFunc(func() ui.Material {
			tok := tokens.Get()
			return tok.FloatingMaterialFor(tok.Surface.Overlay)
		})

		geom := ui.NewMemo(func() drawerGeom {
			sz := winSize.Get()
			w, h := sz.Width, sz.Height
			width := readWidth()
			if !(width > 0) {
				width = 460
			}
			width = min(width, w)
			if w < 720 {
				width = w
			}
			closeHeight := button.Small.Height()
			closeWidth := min(width, closeHeight)
			room := (width - closeWidth) / 4
			gutter := min(20, room)
			headerHeight, footerHeight, bodyRoom := modalHeightBudget(h, closeHeight+1, body != nil, actions != nil)
			return drawerGeom{
				windowW:      w,
				windowH:      h,
				width:        width,
				closeWidth:   closeWidth,
				closeHeight:  closeHeight,
				room:         room,
				gutter:       gutter,
				headerHeight: headerHeight,
				footerHeight: footerHeight,
				bodyRoom:     bodyRoom,
			}
		})

		panel.Style(
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				g := geom.Get()
				side := readSide()
				rtl := dirReader.Get() == ui.RightToLeft
				return s.Of(
					s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
					s.Direction(s.Vertical),
					s.Width(g.width),
					s.Height(g.windowH),
					s.MinWidth(0),
					drawerEdgeStyle(*tok, side, g.width < g.windowW, rtl),
				)
			}),
			ui.LivePose(func() s.Transform {
				sign := float32(1)
				if readSide() == DrawerLeft {
					sign = -1
				}
				if dirReader.Get() == ui.RightToLeft {
					sign = -sign
				}
				return s.Transform{XPercent: sign * (1 - anim.Get()) * 100}
			}),
		)

		if o.Configure != nil {
			o.Configure(panel)
		}

		ui.ScrollView().Style(s.Dynamic(func() s.Attr {
			g := geom.Get()
			return s.Of(
				s.NoShrink(true),
				s.MaxHeight(g.headerHeight),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tokens.Get().Border.Base),
			)
		})).Children(func() {
			ui.Row().Style(s.Dynamic(func() s.Attr {
				g := geom.Get()
				headerPad := max(0, (g.headerHeight-g.closeHeight-1)/2)
				return s.Of(
					s.Padding(min(18, headerPad), g.gutter, min(14, headerPad), g.gutter),
					s.Gap(min(12, g.room)),
					s.Align(s.Start),
				)
			})).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					titleStyle := s.Dynamic(func() s.Attr {
						return s.Of(s.FontSize(tokens.Get().Typography.Section), s.FontWeight(s.Semibold))
					})
					if titleDyn {
						ui.Text(readTitle).Style(titleStyle)
					} else {
						ui.Text(initTitle).Style(titleStyle)
					}
					descStyle := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
					})
					if descDyn {
						hasDesc := ui.NewMemo(func() bool { return readDesc() != "" })
						ui.Show(hasDesc, func() {
							ui.Text(readDesc).Style(descStyle)
						})
					} else if initDesc != "" {
						ui.Text(initDesc).Style(descStyle)
					}
				})

				closeLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "drawerClose", nil)
				}
				closeBtn := button.IconButton(closeLabel, icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).
					Style(s.Dynamic(func() s.Attr {
						return s.Width(geom.Get().closeWidth)
					}))
				closeGuard := attachReleaseGuard(closeBtn, nil)
				closeBtn.OnClick(func() {
					if closeGuard.consumeBlocked() {
						return
					}
					requestDismiss()
				})
			})
		})

		bodyScroll := ui.ScrollView().Style(s.Dynamic(func() s.Attr {
			g := geom.Get()
			return s.Of(
				s.Grow(1),
				s.MinHeight(0),
				s.Padding(min(8, g.bodyRoom/4), g.gutter, min(20, g.bodyRoom*.75), g.gutter),
				s.Gap(16),
			)
		}))
		if scroll != nil {
			bodyScroll.TrackScroll(scroll)
		}
		if body != nil {
			bodyScroll.Children(body)
		}

		if actions != nil {
			ui.ScrollView().Style(s.Dynamic(func() s.Attr {
				g := geom.Get()
				return s.Of(
					s.NoShrink(true),
					s.MaxHeight(g.footerHeight),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(tokens.Get().Border.Base),
				)
			})).Children(func() {
				ui.Row().Style(s.Dynamic(func() s.Attr {
					g := geom.Get()
					footerPad := max(0, (g.footerHeight-33)/2)
					return s.Of(
						s.Wrap(true),
						s.Justify(s.End),
						s.Gap(8),
						s.Padding(min(12, footerPad), g.gutter, min(16, footerPad), g.gutter),
					)
				})).Children(actions)
			})
		}
	})
}

type drawerGeom struct {
	windowW      float32
	windowH      float32
	width        float32
	closeWidth   float32
	closeHeight  float32
	room         float32
	gutter       float32
	headerHeight float32
	footerHeight float32
	bodyRoom     float32
}

func drawerScrimBaseColor(tok theme.Tokens, scrim DrawerScrim) s.Color {
	switch scrim {
	case DrawerScrimSubtle:
		return tok.Surface.ScrimSubtle
	case DrawerScrimTransparent:
		return s.Transparent
	default:
		return tok.Surface.Scrim
	}
}

// A drawer needs a seam (and floating lift on non-OLED modes) only where the
// underlying page remains visible.
func drawerEdgeStyle(tok theme.Tokens, side DrawerSide, partial, rtl bool) s.Attr {
	if !partial {
		return s.Of(s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
	}
	edge := tok.Border.Subtle
	switch {
	case tok.Traits.StrokeElevation:
		edge = tok.Border.Base
	case tok.Mode == theme.AppearanceDark:
		edge = tok.Border.Floating
	}
	var shadowAttr s.Attr
	if tok.Traits.SuppressShadows {
		shadowAttr = s.Shadow(s.BoxShadow{})
	} else {
		shadowAttr = tok.Shadow.Floating.Attr()
	}
	// Exposed seam faces the underlying canvas: trailing side for DrawerLeft,
	// leading side for DrawerRight, flipped under RTL.
	seamOnRight := (side == DrawerLeft) != rtl
	var borderW s.Attr
	if seamOnRight {
		borderW = s.BorderWidth(0, 1, 0, 0)
	} else {
		borderW = s.BorderWidth(0, 0, 0, 1)
	}
	return s.Of(borderW, s.BorderColor(edge), shadowAttr)
}
