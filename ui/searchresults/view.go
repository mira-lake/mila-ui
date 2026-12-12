package searchresults

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options composes a persistent search workspace. Width is the available
// parent content width in DIPs. Below 700 DIPs, selection enters the reader
// and Back returns to the list. Height defaults to 460. Each non-nil Func
// overrides the corresponding fixed value while mounted.
//
// OnSearch runs on submission after Begin. OnOpen is an explicit intent
// for the original versioned hit. A nil callback disables its action.
// Preview mounts once per visited document in the batch. Return the native
// reader for focus, bind its height and use Preview.OnReveal for selection.
type Options struct {
	Width, Height         float32
	WidthFunc, HeightFunc func() float32
	ReduceMotion          bool
	ReduceMotionFunc      func() bool
	// IconTint scales file icon color from neutral to vivid. The zero
	// value uses theme.DefaultTintPercent.
	IconTint           theme.Tint
	IconTintFunc       func() theme.Tint
	OnSearch           func(Request)
	SearchDisabledFunc func() bool
	OnOpen             func(Result)
	Preview            func(Preview) ui.Element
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

func (o Options) geometry() geometry {
	width, height := readers.Resolve(o.Width, o.WidthFunc), readers.Resolve(o.Height, o.HeightFunc)
	if !(width > 0 && width <= math.MaxFloat32) {
		width = 0
	}
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 460
	}
	g := geometry{width: width, height: height, footer: 32, narrow: width < 700}
	if width < 400 {
		g.footer = 52
	}
	g.content = height - 2*panelBorder - searchBarHeight - readerToolsHeight - 2*readerPadding - g.footer
	if g.narrow {
		g.content -= statusBarHeight
	}
	g.content = max(40, g.content)
	return g
}

type panelView struct {
	state                             *State
	options                           Options
	geo                               ui.Reader[geometry]
	tokens                            ui.Reader[*theme.Tokens]
	batch                             ui.Reader[uint64]
	selected                          ui.Reader[selectionKey]
	preview                           *ui.Signal[bool]
	hidden, visible                   ui.Reader[bool]
	text                              func(string) string
	list, right, backButton, sentinel ui.Element
	readers                           map[*Document]ui.Element
	displayed                         uint64
}

func (v *panelView) label(key string) func() string {
	return func() string { return v.text(key) }
}

func (v *panelView) narrow() bool  { return v.geo.Get().narrow }
func (v *panelView) reading() bool { return v.narrow() && v.preview.Get() }
func (v *panelView) hasHit() bool  { return v.selected.Get().hit.document != nil }
func (v *panelView) reduce() bool {
	return readers.Resolve(v.options.ReduceMotion, v.options.ReduceMotionFunc)
}

func (v *panelView) listBackground() s.Color {
	t := v.tokens.Get()
	if t.Mode == theme.AppearanceDark {
		return t.Surface.Inset
	}
	return t.Surface.Canvas
}

func (v *panelView) divider() s.Color {
	t := v.tokens.Get()
	if t.Traits.StrongBorders {
		return t.Border.Base
	}
	return t.Border.Hairline
}

func (v *panelView) muted() s.Color { return v.tokens.Get().Text.Muted }

// A raw Themed scope may change without changing the adopted tokens.
// Publish the latest sample only, even if the scope changes back before Post.
func (v *panelView) followTheme() func(ui.Element, *ui.Painter) {
	c := ui.Current()
	base := v.tokens
	override := ui.NewSignal[*ui.Theme](nil)
	var latest *ui.Theme
	var pending bool
	v.tokens = ui.NewMemo(func() *theme.Tokens {
		if raw := override.Get(); raw != nil {
			return theme.TokensPtrFor(raw)
		}
		return base.Get()
	})
	return func(body ui.Element, p *ui.Painter) {
		latest = p.Theme()
		if parent := base.Peek().Native; latest != nil && parent != nil && *latest == *parent {
			latest = nil
		}
		old := override.Peek()
		if pending || old == latest || old != nil && latest != nil && *old == *latest {
			return
		}
		pending = true
		c.Post(func() {
			pending = false
			if body.Valid() {
				override.Set(latest)
			}
		})
	}
}

func (v *panelView) style(fn func(*theme.Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(v.tokens.Get()) })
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
	v := &panelView{state: st, options: o, geo: ui.NewMemo(o.geometry), tokens: theme.TokensOf(),
		preview: ui.NewSignal(false), hidden: c.WindowHidden(), readers: make(map[*Document]ui.Element),
		text: func(key string) string { return i18n.TextFor(locale.Get(), "searchResults"+key, nil) },
	}
	sampleTheme := v.followTheme()
	v.batch = ui.NewMemo(func() uint64 { st.track(); return st.batch })
	v.selected = ui.NewMemo(func() selectionKey { st.track(); st.query.Get(); return st.selection() })
	root := ui.Column().Style(s.MaxWidth(s.Fill), s.MinWidth(0), s.BorderWidth(panelBorder), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
		g, t := v.geo.Get(), v.tokens.Get()
		border := t.Border.Subtle
		if t.Traits.StrongBorders {
			border = t.Border.Base
		}
		return s.Of(s.Width(g.width), s.Height(g.height), s.Background(t.Surface.Overlay), s.BorderColor(border), s.Radius(t.Radius.Panel))
	}))
	v.visible = root.InView(ui.InViewOptions{})
	root.Children(func() {
		// A singular disabled transform lets WindowToLocal reject input
		// from a disabled ancestor, including a chained Panel.Disabled.
		v.sentinel = ui.Box().Style(
			s.Position(s.Absolute), s.Size(0),
			s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		v.searchBar()
		v.watchNavigation()
		ui.Show(v.narrow, v.statusBar)
		body := ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		// A receipt can land in the capture phase of a key aimed at
		// the previous frame. Bind actions to what was actually painted.
		readers.WatchSnapshot(v.selected.Get, func(_, _ selectionKey) { body.Repaint() })
		body.Draw(func(p *ui.Painter, _ ui.Rect) {
			v.displayed = v.selected.Peek().serial
			sampleTheme(body, p)
		})
		body.Children(func() {
			left := ui.Column().Style(s.MinWidth(0), s.Height(s.Fill), s.Background(v.listBackground), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
				g := v.geo.Get()
				if g.narrow {
					return s.Grow(1)
				}
				edge := s.BorderWidth(0, 1, 0, 0)
				if c.Direction() == ui.RightToLeft {
					edge = s.BorderWidth(0, 0, 0, 1)
				}
				return s.Of(s.Width(g.width*.40), s.NoShrink(true), edge, s.BorderColor(v.divider()))
			})).Hidden(v.reading)
			FadePreview(left, func() uint64 {
				batch := v.batch.Get()
				if v.reading() || st.searchID == nil || !v.visible.Get() || v.hidden.Get() {
					return 0
				}
				return batch
			}, v.reduce)
			left.Children(func() {
				ui.Show(func() bool { return !v.narrow() }, v.statusBar)
				ui.Show(v.empty, v.emptyState)
				v.matches()
			})
			v.reader()
		})
		v.hints()
	})
	return root
}

func (v *panelView) status() string {
	st := v.state
	st.track()
	switch {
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
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(v.divider),
	)
}

func (v *panelView) statusBar() {
	status := ui.NewMemo(v.status)
	ui.Row().Style(v.barStyle(statusBarHeight, 0, 6), s.Background(v.listBackground)).Children(func() {
		ui.Show(v.state.Loading, func() {
			spinner.Spinner(spinner.Options{Size: spinner.XSmall, ReduceMotionFunc: v.reduce}).AccessHidden(true)
		})
		ui.Text(status).Style(
			s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
			s.FontSize(func() float32 { return v.tokens.Get().Typography.Caption }), s.TextColor(v.muted),
		).Tooltip(status).Role(ui.RoleStatus)
	})
}

func (v *panelView) hints() {
	ui.Row().Style(
		s.Height(func() float32 { return v.geo.Get().footer }), s.NoShrink(true), s.Width(s.Fill),
		s.Padding(0, 12), s.GapX(14), s.GapY(4), s.Align(s.Center), s.AlignContent(s.Center), s.Wrap(true),
		s.Background(v.listBackground), s.BorderWidth(1, 0, 0, 0), s.BorderColor(v.divider), s.Overflow(s.Clip),
	).Children(func() {
		ui.Show(func() bool { return !v.hasHit() && !v.searchDisabled() }, func() { v.hint("Search", "Enter") })
		ui.Show(v.hasHit, func() {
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
			shortcut.Kbd(k, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
		}
		ui.Text(v.label(key)).Style(s.MinWidth(0), s.FontSize(func() float32 { return v.tokens.Get().Typography.Micro }), s.TextColor(v.muted), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
	})
}

// FadePreview binds a finite paint-only fade to changes of a reveal serial.
// Zero stops a running fade. Reduced motion consumes new reveals immediately.
func FadePreview[V ui.BoolValue](e ui.Element, reveal func() uint64, reduceMotion V) {
	reduced := motion.Reduced(reduceMotion)
	opacity := ui.NewAnimated(1, ui.Animation{Duration: 100 * time.Millisecond})
	e.Style(ui.LiveOpacity(opacity))
	type target struct {
		serial  uint64
		reduced bool
	}
	var consumed uint64
	readers.WatchSnapshot(func() target { return target{reveal(), reduced.Get()} }, func(now, _ target) {
		if now.serial == 0 {
			opacity.Jump(1)
			return
		}
		fresh := consumed != now.serial
		consumed = now.serial
		if now.reduced {
			opacity.Jump(1)
		} else if fresh {
			opacity.Jump(.82)
			opacity.Set(1)
		}
	})
}
