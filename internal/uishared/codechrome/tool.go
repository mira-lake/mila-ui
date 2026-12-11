package codechrome

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var quietIconStyle = button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true}

// QuietTool builds a compact icon button that retains the current editor focus.
// Checked state, active styling and activation belong to the caller.
func QuietTool[S ui.StringValue](label S, glyph *ui.SVG) ui.Element {
	b := quietIconBase()
	renderQuietIcon(b, label, glyph)
	return b
}

func quietIconBase() ui.Element {
	return button.StyleButton(ui.ButtonBase(), quietIconStyle).KeepFocus()
}

func renderQuietIcon[S ui.StringValue](b ui.Element, label S, glyph *ui.SVG) {
	readLabel, dyn, initLabel := stringSource(label)
	if dyn {
		b.Label(readLabel).Tooltip(readLabel)
		button.RenderContent(b, readLabel, button.Options{Style: quietIconStyle, Icon: glyph})
		return
	}
	b.Label(initLabel).Tooltip(initLabel)
	button.RenderContent(b, initLabel, button.Options{Style: quietIconStyle, Icon: glyph})
}

// StyleActiveTool marks a checked code tool in its local appearance.
func StyleActiveTool(b ui.Element, alpha float32) ui.Element {
	return StyleActiveToolWhen(b, true, alpha)
}

// StyleActiveToolWhen reactively marks a code tool as active while active holds.
// It uses symbolic theme palette tokens so it safely styles both container
// controls (buttons) and leaf elements (Text, text Link) without inserting
// child probe elements.
func StyleActiveToolWhen[V ui.BoolValue](b ui.Element, active V, alpha float32) ui.Element {
	if !b.Valid() {
		return b
	}
	readActive, activeDyn, initActive := boolSource(active)
	if !activeDyn && !initActive {
		return b
	}
	c := ui.Current()
	mountTheme := ui.Untrack(c.Theme)
	baseTokens := theme.TokensOf()
	b.Style(s.Dynamic(func() s.Attr {
		on := initActive
		if activeDyn {
			on = readActive()
		}
		if !on {
			return s.Attr{}
		}
		tok := baseTokens.Get()
		if mountTheme != nil && (tok == nil || tok.Native == nil || *mountTheme != *tok.Native) {
			tok = theme.TokensPtrFor(mountTheme)
		}
		if tok == nil {
			tok = theme.TokensPtrFor(nil)
		}
		if tok.Traits.StrokeElevation {
			return s.Of(
				s.Background(s.Palette.Background),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(s.Palette.Focus),
				s.TextColor(s.Palette.Focus),
			)
		}
		return s.Of(
			s.Background(s.Palette.Accent.Alpha(alpha)),
			s.TextColor(s.Palette.Accent),
		)
	}))
	return b
}

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		if x == "" {
			return constEmptyString, false, ""
		}
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).String()
		if val == "" {
			return constEmptyString, false, ""
		}
		return func() string { return val }, false, val
	}
}

func boolSource[V ui.BoolValue](v V) (read func() bool, dynamic bool, initial bool) {
	switch x := any(v).(type) {
	case bool:
		if x {
			return constTrue, false, true
		}
		return constFalse, false, false
	case func() bool:
		if x == nil {
			return constFalse, false, false
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	case *ui.Async[bool]:
		if x == nil {
			return constFalse, false, false
		}
		return x.Get, true, x.Peek()
	default:
		if reflect.ValueOf(v).Bool() {
			return constTrue, false, true
		}
		return constFalse, false, false
	}
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

var (
	themeProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	disabledSentinelStyle = s.Of(
		s.Position(s.Absolute),
		s.Left(0),
		s.Top(0),
		s.Width(0),
		s.Height(0),
		s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
)

func mountDisabledSentinel(host ui.Element) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var sentinel ui.Element
	func() {
		defer func() { _ = recover() }()
		host.Children(func() {
			sentinel = ui.Box().
				Style(disabledSentinelStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
		})
	}()
	return sentinel
}

// sentinelDisabledNow reports whether host or any ancestor currently has native
// Disabled applied synchronously (before the next paint), without moving focus.
func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

func sameThemePtr(a, b *ui.Theme) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type themeProbe struct {
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool

	pending      bool
	postGen      uint64
	pendingTheme *ui.Theme
	postFn       func(func())
}

func (p *themeProbe) sample(nt *ui.Theme) {
	if p == nil || !p.alive {
		return
	}
	baseTok := p.baseTokens.Peek()
	var desired *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
		cp := *nt
		desired = &cp
	}
	if sameThemePtr(desired, p.overrideTheme.Peek()) {
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending && sameThemePtr(desired, p.pendingTheme) {
		return
	}
	p.postGen++
	gen := p.postGen
	p.pending = true
	p.pendingTheme = desired
	post := p.postFn
	if post == nil {
		return
	}
	post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		p.overrideTheme.Set(desired)
	})
}

func attachThemeProbe(c *ui.Context, host ui.Element) *themeProbe {
	p := &themeProbe{
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignalFunc[*ui.Theme](nil, sameThemePtr).OwnedWrite(),
		alive:         true,
		postFn:        c.Post,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.pending = false
		p.postGen++
	})
	var probeBox ui.Element
	host.Children(func() {
		probeBox = ui.Box().
			Style(themeProbeStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !probeBox.Valid() {
		return p
	}
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		p.sample(painter.Theme())
	})
	return p
}

func (p *themeProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}
