package surface

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// scrim.
type DrawerOptions struct {
	// Title sets the drawer header title and accessible dialog name.
	Title prop.Text
	// Description optionally renders supporting text beneath Title.
	Description prop.Text
	// Side selects which horizontal window edge anchors the drawer; zero defaults to DrawerRight.
	Side DrawerSide
	// Scrim selects the modal backdrop dimming treatment; zero defaults to DrawerScrimDefault.
	Scrim DrawerScrim
	// Width sets the drawer width in DIP when positive; zero defaults to 460 DIP (fills viewport below 720 DIP).
	Width float32
	// Configure optionally customizes the mounted drawer dialog element at each opening.
	Configure func(panel ui.Element)
	// OnDismiss runs after user-initiated dismissal (close button, Escape, or backdrop press) sets open to false.
	OnDismiss func()
}

var drawerSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond}}

// Drawer builds a full-height panel with a title and close control, a scrolling
// body, and optional wrapping actions. Oversized headers and action rows scroll
// independently. Closing only changes open.
//
// Native DialogBase owns modal focus and focus return. The panel remains modal
// and hit-testable until its exit finishes, then returns focus. Reopening during
// exit retargets the native spring from its current position. Scoped or window
// reduced motion makes changes immediate with zero pending frames. Passing a
// nil open signal renders nothing safely.
func Drawer(open *ui.Signal[bool], o DrawerOptions, body, actions func(), scroll *ui.ScrollState) {
	owner := paintutil.InertOwner()
	if open == nil {
		return
	}

	c := ui.Current()
	winSize := c.Size()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	tokens, ownerDis := observeOwner(owner)
	dirReader := mount.WatchDirection(c, owner)
	reduced := motion.Reduced()

	alive := mount.Alive()
	disabledAtInput := ui.NewSignal(false).OwnedWrite()
	available := func() bool {
		dis := ownerDis.Get()
		return !dis && !disabledAtInput.Get()
	}
	availablePeek := func() bool {
		return !disabledAtInput.Peek() && !ownerDis.Peek()
	}
	immediatePeek := func() bool {
		return reduced.Peek() || winHidden.Peek() || !winActive.Peek() || !availablePeek()
	}

	initOpen := open.Peek() && availablePeek()
	initImmediate := immediatePeek()
	initProgress := float32(0)
	if initOpen && initImmediate {
		initProgress = 1
	}

	anim := ui.NewAnimated(initProgress, drawerSpring)
	ui.OnCleanup(func() { anim.Stop() })

	var presence *overlay.Presence
	onDismiss := func() {
		if o.OnDismiss != nil {
			o.OnDismiss()
		}
		if !*alive || !availablePeek() {
			paintutil.Snap(anim, 0)
			presence.Hold(false)
			return
		}
		if open.Peek() {
			if immediatePeek() {
				paintutil.Snap(anim, 1)
				presence.Hold(false)
			} else {
				presence.Hold(true)
				if anim.Target() != 1 || (ui.Untrack(anim.Settled) && anim.Peek() != 1) {
					anim.Animate(1, drawerSpring)
				}
			}
			return
		}
		if immediatePeek() {
			paintutil.Snap(anim, 0)
			presence.Hold(false)
			return
		}
		if anim.Peek() > 0 || !ui.Untrack(anim.Settled) {
			if anim.Target() != 0 {
				anim.Animate(0, drawerSpring)
			}
			presence.Hold(true)
		} else {
			presence.Hold(false)
		}
	}

	presence = overlay.NewPresence(open, available, onDismiss)
	if initOpen && !initImmediate {
		presence.Hold(true)
		anim.Animate(1, drawerSpring)
	}

	initialized := false
	readers.WatchInt(func() int {
		bits := 0
		if open.Get() {
			bits |= 1
		}
		if reduced.Get() {
			bits |= 2
		}
		if winHidden.Get() {
			bits |= 4
		}
		if !winActive.Get() {
			bits |= 8
		}
		if ownerDis.Get() {
			bits |= 16
		}
		return bits
	}, func(next, _ int) {
		if !*alive {
			return
		}
		if !initialized {
			initialized = true
			return
		}
		wantOpen := next&1 != 0
		ownerDisabled := next&16 != 0
		immediate := next&(2|4|8|16) != 0

		if ownerDisabled {
			paintutil.Snap(anim, 0)
			presence.Hold(false)
			return
		}
		if wantOpen {
			if immediate {
				paintutil.Snap(anim, 1)
				presence.Hold(false)
			} else {
				presence.Hold(true)
				if anim.Target() != 1 || (ui.Untrack(anim.Settled) && anim.Peek() != 1) {
					anim.Animate(1, drawerSpring)
				}
			}
			return
		}
		// Closing.
		if !presence.Signal().Peek() {
			paintutil.Snap(anim, 0)
			presence.Hold(false)
			return
		}
		if immediate || (anim.Peek() == 0 && anim.Velocity() == 0) {
			paintutil.Snap(anim, 0)
			presence.Hold(false)
			return
		}
		if anim.Target() != 0 || (ui.Untrack(anim.Settled) && anim.Peek() != 0) {
			anim.Animate(0, drawerSpring)
		}
	})

	// Unmount the modal layer once the closing spring settles at 0.
	ui.Watch(anim.Settled, func(settled, _ bool) {
		if !*alive || !settled {
			return
		}
		wantOpen := open.Peek() && availablePeek()
		if !wantOpen && anim.Peek() == 0 && presence.Signal().Peek() {
			presence.Hold(false)
		}
	})

	requestDismiss := func() {
		presence.RequestDismiss()
	}

	backAlign := s.End
	if o.Side == DrawerLeft {
		backAlign = s.Start
	}

	ui.DialogBase(presence.Signal(), func(back, panel ui.Element) {
		disabledAtInput.Set(false)
		mount.ObserveInput(back, func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown, ui.InputPointerUp:
				if ownerDis.Peek() {
					disabledAtInput.Set(true)
					c.Post(func() {
						if !*alive {
							return
						}
						disabledAtInput.Set(false)
						if open.Peek() && !ownerDis.Peek() {
							presence.Set(true)
						}
					})
				}
			}
		})
		mount.MirrorDirection(back, dirReader)
		back.Style(s.Justify(s.Start), s.Align(backAlign))

		// Paint the backdrop scrim on a passive underlay child driven by
		// LiveOpacity so fade frames keep Made == 0, Measured == 0.
		back.Children(func() {
			ui.Box().
				Style(
					paintutil.UnderlayStyle,
					s.Background(func() s.Color {
						return drawerScrimBaseColor(*tokens.Get(), o.Scrim)
					}),
					ui.LiveOpacity(anim),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true)
		})

		namePanel(panel, o.Title, o.Description)

		panel.MaterialFunc(func() ui.Material {
			tok := tokens.Get()
			return tok.FloatingMaterialFor(tok.Surface.Overlay)
		})

		geom := ui.NewMemoFunc(func() *drawerGeom {
			sz := winSize.Get()
			w, h := sz.Width, sz.Height
			width := o.Width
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
			return &drawerGeom{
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
		}, func(a, b *drawerGeom) bool {
			return a != nil && b != nil && *a == *b
		})

		panel.Style(
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				g := geom.Get()
				rtl := dirReader.Get() == ui.RightToLeft
				return s.Of(
					s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
					s.Direction(s.Vertical),
					s.Width(g.width),
					s.Height(g.windowH),
					s.MinWidth(0),
					drawerEdgeStyle(*tok, o.Side, g.width < g.windowW, rtl),
				)
			}),
			ui.LivePose(func() s.Transform {
				sign := float32(1)
				if o.Side == DrawerLeft {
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

		ui.ScrollView().Style(
			s.NoShrink(true),
			s.BorderWidth(0, 0, 1, 0),
			paintutil.BorderBase(tokens),
			s.MaxHeight(func() float32 { return geom.Get().headerHeight }),
		).Children(func() {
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
					mount.Text(o.Title,
						s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
						s.FontWeight(s.Semibold),
					)
					mount.OptionalText(o.Description, paintutil.MutedBody(tokens))
				})

				overlaychrome.CloseButton(c, "drawerClose", requestDismiss).Style(
					s.Width(func() float32 { return geom.Get().closeWidth }),
				)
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
			ui.ScrollView().Style(
				s.NoShrink(true),
				s.BorderWidth(1, 0, 0, 0),
				paintutil.BorderBase(tokens),
				s.MaxHeight(func() float32 { return geom.Get().footerHeight }),
			).Children(func() {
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
	edge := tok.Border.Floating
	shadowAttr := tok.Shadow.Floating.Attr()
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
