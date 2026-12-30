package searchresults

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options composes a persistent search workspace. Width is an optional fixed
// content width in DIPs; zero fills the available parent width and observes
// layout size. Below 700 DIPs, selection enters the reader and Back returns to
// the list. Height defaults to 460 when zero.
//
// OnSearch runs on submission after Begin. OnOpen is an explicit intent
// for the original versioned hit. A nil callback disables its action.
// Preview mounts once per visited document in the batch. Return the native
// reader for focus, bind its height and use Preview.OnReveal for selection.
type Options struct {
	// Width optionally fixes the panel width in DIPs; zero fills the available parent width.
	Width float32
	// Height fixes the panel height in DIPs; zero defaults to 460.
	Height float32
	// IconTint scales file icon color from neutral to vivid. The zero
	// value uses theme.DefaultTintPercent.
	IconTint theme.Tint
	// OnSearch runs after Begin when the user submits or retries a query.
	// Pass this request directly to Apply without calling Begin again.
	OnSearch func(Request)
	// SearchDisabled disables submitting or retrying searches while keeping results readable.
	SearchDisabled prop.Bool
	// OnOpen reports an explicit user request to open the selected versioned hit.
	OnOpen func(Result)
	// Preview mounts a retained document reader once per visited Document and returns its focusable element.
	Preview func(Preview) ui.Element
}

const (
	panelBorder       = 1
	searchBarHeight   = 48
	statusBarHeight   = 34
	readerToolsHeight = 40
	readerPadding     = 8
)

type geometry struct {
	width, height, footer, content float32
	narrow                         bool
}

type panelView struct {
	escape                        mount.EscapePress
	rtl                           ui.Reader[bool]
	state                         *State
	options                       Options
	readGeo                       func() geometry
	tokens                        ui.Reader[*theme.Tokens]
	batch                         ui.Reader[uint64]
	selSerial                     ui.Reader[uint64]
	selDoc                        ui.Reader[*Document]
	preview                       *ui.Signal[bool]
	gate                          *overlay.AvailabilityGate
	effDis                        ui.Reader[bool]
	disProbe                      ui.Element
	availabilityRev               uint64
	text                          func(string) string
	list, right, backButton, root ui.Element
	readers                       map[*Document]ui.Element
	displayed                     uint64
}

func (v *panelView) label(key string) func() string {
	return func() string { return v.text(key) }
}

func (v *panelView) narrow() bool  { return v.readGeo().narrow }
func (v *panelView) reading() bool { return v.narrow() && v.preview.Get() }
func (v *panelView) hasHit() bool  { return v.selDoc.Get() != nil }

func (v *panelView) listBackground() s.Color {
	return themerecipe.ListInsetSurface(v.tokens.Get())
}

func (v *panelView) divider() s.Color {
	return v.tokens.Get().Border.Separator
}

// Panel mounts a query editor, native virtual list and retained preview.
// List arrows and Home/End select without opening. Enter enters preview,
// Alt+Enter opens the source. Escape backs out one focused region at a time.
func Panel(st *State, o Options) ui.Element {
	if st == nil {
		panic("searchresults: Panel requires a non-nil *State")
	}
	st.init()
	c := ui.Current()
	locale := ui.NewMemo(c.Locale)
	staticW := o.Width
	if !(staticW > 0 && staticW <= math.MaxFloat32) {
		staticW = 0
	}
	staticH := o.Height
	if !(staticH > 0 && staticH <= math.MaxFloat32) {
		staticH = 460
	}

	root := ui.Column()
	rootSize := root.Size()
	readGeo := func() geometry {
		sz := rootSize.Get()
		w := sz.Width
		if !(w > 0 && w <= math.MaxFloat32) {
			if staticW > 0 {
				w = staticW
			} else if cw := c.Size().Get().Width; cw > 0 {
				w = cw
			}
		}
		h := sz.Height
		if !(h > 0 && h <= math.MaxFloat32) {
			h = staticH
		}
		g := geometry{width: w, height: h, footer: 32, narrow: w < 700}
		if w < 400 {
			g.footer = 52
		}
		g.content = h - 2*panelBorder - searchBarHeight - readerToolsHeight - 2*readerPadding - g.footer
		if g.narrow {
			g.content -= statusBarHeight
		}
		g.content = max(40, g.content)
		return g
	}

	v := &panelView{
		state:    st,
		options:  o,
		readGeo:  readGeo,
		preview:  ui.NewSignal(false),
		readers:  make(map[*Document]ui.Element),
		text:     func(key string) string { return i18n.TextFor(locale.Get(), "searchResults"+key, nil) },
		root:     root,
		rtl:      mount.WatchRTL(c, root),
		tokens:   paintutil.ObserveTheme(root),
		effDis:   paintutil.EffectiveDisabled(root),
		disProbe: paintutil.DisabledProbe(root),
	}

	v.batch = ui.NewMemo(func() uint64 { st.track(); return st.batch })
	v.selSerial = ui.NewMemo(func() uint64 { st.track(); st.query.Get(); return st.selection().serial })
	v.selDoc = ui.NewMemo(func() *Document { st.track(); st.query.Get(); return st.selection().hit.document })

	ui.OnCleanup(func() {
		if st.panel == v {
			st.panel = nil
		}
		v.list = ui.Element{}
		v.right = ui.Element{}
		v.backButton = ui.Element{}
		v.root = ui.Element{}
		v.disProbe = ui.Element{}
		clear(v.readers)
	})

	widthAttr := s.Width(s.Fill)
	if staticW > 0 {
		widthAttr = s.Width(staticW)
	}
	root.Style(
		widthAttr,
		s.Height(staticH),
		s.MaxWidth(s.Fill),
		s.MinWidth(0),
		s.BorderWidth(panelBorder),
		s.Overflow(s.Clip),
		s.Background(func() s.Color { return v.tokens.Get().Surface.Overlay }),
		s.BorderColor(func() s.Color { return v.tokens.Get().Border.Quiet }),
		paintutil.PanelRadius(v.tokens),
	)
	v.gate = overlay.TrackAvailability(root, v.effDis, nil)
	readers.WatchBool(func() bool { return v.gate.Get().CanAct() }, func(_, _ bool) { v.availabilityRev++ })
	root.Children(func() {
		v.searchBar()
		v.watchNavigation()
		ui.Show(func() bool { return v.narrow() }, func() { v.statusBar() })
		body := ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		// A receipt can land in the capture phase of a key aimed at
		// the previous frame. Bind actions to what was actually painted.
		readers.WatchUint64(v.selSerial.Get, func(_, _ uint64) { body.Repaint() })
		body.Draw(func(*ui.Painter, ui.Rect) {
			v.displayed = v.selSerial.Peek()
		})
		body.Children(func() {
			left := ui.Column().Style(
				s.MinWidth(0),
				s.Height(s.Fill),
				s.Background(func() s.Color { return v.listBackground() }),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					g := v.readGeo()
					if g.narrow {
						return s.Grow(1)
					}
					edge := s.BorderWidth(0, 1, 0, 0)
					if v.rtl.Get() {
						edge = s.BorderWidth(0, 0, 0, 1)
					}
					return s.Of(s.Width(g.width*.40), s.NoShrink(true), edge, s.BorderColor(v.divider()))
				}),
			).Hidden(func() bool { return v.reading() })
			FadePreview(left, func() uint64 {
				batch := v.batch.Get()
				if v.reading() || st.searchID == nil || !v.gate.Get().CanAnimate() {
					return 0
				}
				return batch
			})
			left.Children(func() {
				ui.Show(func() bool { return !v.narrow() }, func() { v.statusBar() })
				ui.Show(func() bool { return v.empty() }, func() { v.emptyState() })
				v.matches()
			})
			v.reader()
		})
		v.hints()
	})
	st.panel = v
	if st.pendingFocus != focusNone {
		// Let work posted during mount replace or cancel the pending request.
		ui.OnCleanup(c.After(0, func() {
			if st.panel != v || !v.root.Valid() || st.pendingFocus == focusNone {
				return
			}
			target := st.pendingFocus
			st.pendingFocus = focusNone
			st.focus(target)
		}))
	}
	return root
}

func (v *panelView) status() string {
	st := v.state
	st.track()
	switch {
	case st.searchID == nil:
		return v.text("Ready")
	case st.Query() != st.ran:
		return fmt.Sprintf(v.text("Edited"), st.ran)
	case st.failure != "":
		return st.failure
	case st.loading && len(st.results) == 0:
		return fmt.Sprintf(v.text("Searching"), st.ran)
	case st.loading:
		return fmt.Sprintf(v.text("Loading"), len(st.results), st.ran)
	case st.ran == "":
		return v.text("Ready")
	case !st.complete:
		return fmt.Sprintf(v.text("Partial"), len(st.results), st.ran)
	default:
		return fmt.Sprintf(v.text("Count"), len(st.results), st.ran)
	}
}

func (v *panelView) barStyle(height, padY, gap float32) s.Attr {
	return s.Of(
		s.Width(s.Fill), s.Height(height), s.NoShrink(true),
		s.Padding(padY, 12), s.Gap(gap), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(func() s.Color { return v.divider() }),
	)
}

func (v *panelView) statusBar() {
	status := ui.NewMemo(func() string { return v.status() })
	ui.Row().Style(v.barStyle(statusBarHeight, 0, 6), s.Background(func() s.Color { return v.listBackground() })).Children(func() {
		ui.Show(func() bool { return v.state.Loading() }, func() {
			spinner.Spinner(spinner.Options{Size: spinner.XSmall}).Style(s.NoShrink(true)).AccessHidden(true)
		})
		ui.Text(status).Style(
			s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
			paintutil.CaptionSize(v.tokens), paintutil.MutedText(v.tokens),
		).Tooltip(status).Role(ui.RoleStatus)
	})
}

func (v *panelView) hints() {
	ui.Row().Style(
		s.Height(func() float32 { return v.readGeo().footer }), s.NoShrink(true), s.Width(s.Fill),
		s.Padding(0, 12), s.GapX(14), s.GapY(4), s.Align(s.Center), s.AlignContent(s.Center), s.Wrap(true),
		s.Background(func() s.Color { return v.listBackground() }), s.BorderWidth(1, 0, 0, 0), s.BorderColor(func() s.Color { return v.divider() }), s.Overflow(s.Clip),
	).Children(func() {
		query := v.state.input.Focused
		ui.Show(func() bool { return (query() || !v.hasHit()) && !v.searchDisabled() }, func() { v.hint("Search", "Enter") })
		ui.Show(func() bool { return query() && v.hasHit() }, func() { v.hint("HintResults", "↓") })
		ui.Show(func() bool { return !query() && v.hasHit() }, func() {
			reader := func() bool { return v.reading() || v.right.FocusWithin() }
			ui.Show(reader, func() { v.hint("HintBack", "Esc") })
			ui.Show(func() bool { return !reader() }, func() {
				v.hint("HintResults", "↓")
				v.hint("HintBrowse", "↑", "↓")
				v.hint("HintPreview", "Enter")
			})
			if v.options.OnOpen != nil {
				v.hint("HintOpen", "Alt+Enter")
			}
		})
	})
}

func (v *panelView) hint(key string, keys ...string) {
	label := func() string { return strings.Join(keys, " ") + " " + v.text(key) }
	ui.Row().Style(s.MaxWidth(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(5), s.Align(s.Center)).Role(ui.RoleGroup).Label(label).Children(func() {
		for _, k := range keys {
			shortcut.Kbd(k, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: prop.True}).AccessHidden(true)
		}
		ui.Text(v.label(key)).Style(s.MinWidth(0), paintutil.MicroSize(v.tokens), paintutil.MutedText(v.tokens), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
	})
}

// FadePreview binds a finite paint-only fade to changes of a reveal serial.
// Zero stops a running fade. Reduced motion, hidden/inactive windows, and
// offscreen elements consume new reveals immediately without scheduling frames.
func FadePreview(e ui.Element, reveal func() uint64) {
	opacity := ui.NewAnimated(1, ui.Animation{Duration: 100 * time.Millisecond})
	mountFadePreview(e, opacity, reveal)
}

func mountFadePreview(e ui.Element, opacity *ui.Animated, reveal func() uint64) {
	reduced := motion.Reduced()
	gate := overlay.TrackAvailability(e, readers.FlagOf(nil), nil)
	e.Style(ui.LiveOpacity(opacity))
	type fadeSnap struct {
		serial uint64
		stop   bool
	}
	var consumed uint64
	readers.WatchAny(func() any {
		var serial uint64
		if reveal != nil {
			serial = reveal()
		}
		return fadeSnap{
			serial: serial,
			stop:   reduced.Get() || !gate.Get().CanAnimate(),
		}
	}, func(nextRaw, _ any) {
		next := nextRaw.(fadeSnap)
		if next.serial == 0 {
			opacity.Jump(1)
			return
		}
		fresh := consumed != next.serial
		consumed = next.serial
		if next.stop {
			opacity.Jump(1)
		} else if fresh {
			opacity.Jump(.82)
			opacity.Set(1)
		}
	})
}
