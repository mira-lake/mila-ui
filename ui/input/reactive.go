package input

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (r boolReaderFunc) Get() bool { return r.get() }

// Peek reads the boolean value without subscribing.
func (r boolReaderFunc) Peek() bool { return r.peek() }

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
	case boolReaderFunc:
		return x.get == nil || x.peek == nil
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

func listSource[T any, V ui.ListValue[T]](v V) (read func() []T, dynamic bool, initial []T) {
	switch x := any(v).(type) {
	case []T:
		cp := slices.Clone(x)
		return func() []T { return cp }, false, cp
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	default:
		return func() []T { return nil }, false, nil
	}
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(local)
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func resolveTokensColor(tok *theme.Tokens, c s.Color) s.Color {
	if tok != nil && tok.Native != nil && c.Themed() {
		return tok.Native.Resolve(c)
	}
	return c
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	if tok == nil {
		return theme.TokensPtrFor(nil)
	}
	return tok
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Get()
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if nt := r.override.Peek(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
	}
	return r.base.Peek()
}

// tryMountPassiveCanvas mounts an internal passive child canvas inside target.
// When target is a leaf element (such as ui.Text) that cannot host children,
// it recovers safely and returns (ui.Element{}, false).
func tryMountPassiveCanvas(target ui.Element, canvasStyle s.Attr) (canvas ui.Element, ok bool) {
	if !target.Valid() {
		return ui.Element{}, false
	}
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	target.Children(func() {
		canvas = ui.Box().
			Style(canvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

func readElementDirection(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementRTL(c *ui.Context, el ui.Element, onChange ...func(bool)) ui.Reader[bool] {
	initRTL := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) }) == ui.RightToLeft
	rtlSig := ui.NewSignal(initRTL).OwnedWrite()
	initialized := false
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		rtl := next == ui.RightToLeft
		rtlSig.Set(rtl)
		if initialized {
			for _, fn := range onChange {
				if fn != nil {
					fn(rtl)
				}
			}
		}
		initialized = true
	})
	return rtlSig
}

func nativeThemeSpace(tok *theme.Tokens, n float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(n)
	}
	return n * 4
}

func resolveFontFamily(tok *theme.Tokens, mono bool) string {
	if mono {
		if tok != nil {
			return tok.Typography.MonoFont
		}
		return ""
	}
	if tok != nil && tok.Native != nil {
		return tok.Native.Font
	}
	return ""
}

func optString(static string, fn func() string) (read func() string, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	if static == "" {
		return constEmptyString, false
	}
	return func() string { return static }, false
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	if static {
		return constTrue, false
	}
	return constFalse, false
}

func optInt(static int, fn func() int) (read func() int, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() int { return static }, false
}

func optSVG(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.SVG { return static }, false
}

func optColor(static s.Color, fn func() s.Color) (read func() s.Color, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() s.Color { return static }, false
}

func optSize(static theme.ControlSize, fn func() theme.ControlSize) (read func() theme.ControlSize, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() theme.ControlSize { return static }, false
}

func optAppearance(static Appearance, fn func() Appearance) (read func() Appearance, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Appearance { return static }, false
}

func optFloatStyle(static FloatStyle, fn func() FloatStyle) (read func() FloatStyle, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() FloatStyle { return static }, false
}
