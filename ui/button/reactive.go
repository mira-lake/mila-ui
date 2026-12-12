package button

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

type stringReaderFunc struct {
	get  func() string
	peek func() string
}

// Get reads the current string and tracks dependencies.
func (r stringReaderFunc) Get() string { return r.get() }

// Peek reads the current string without subscribing.
func (r stringReaderFunc) Peek() string { return r.peek() }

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
	case stringReaderFunc:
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
		return x, true, ui.Untrack(x)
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

func boolSource[B ui.BoolValue](v B) (read func() bool, dynamic bool, initial bool) {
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
		return x, true, ui.Untrack(x)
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
		val := reflect.ValueOf(v).Bool()
		if val {
			return constTrue, false, true
		}
		return constFalse, false, false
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
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func mixResolved(t *ui.Theme, a, b s.Color, f float32) s.Color {
	return resolveColor(t, a).Mix(resolveColor(t, b), f)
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
		// This leaf has no input handlers or focus target. Setting input
		// flags here would synchronously recompute hover while its host
		// is still being built, potentially opening another row's tooltip.
		canvas = ui.Box().
			Style(canvasStyle).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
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

func measureButtonLabelWidth(c *ui.Context, tok *theme.Tokens, label string, fontSize float32) float32 {
	if label == "" || c == nil {
		return 0
	}
	var font string
	if tok != nil && tok.Native != nil {
		font = tok.Native.Font
	}
	if font != "" {
		return c.ShapeText(label, s.Of(s.Font(font), s.FontSize(fontSize), s.FontWeight(s.Medium)), 0).Width
	}
	return c.ShapeText(label, s.Of(s.FontSize(fontSize), s.FontWeight(s.Medium)), 0).Width
}

func bindTextLabel(el ui.Element, read func() string, dynamic bool, initial string) {
	if dynamic {
		el.Label(read)
	} else {
		el.Label(initial)
	}
}

func bindTextTooltip(el ui.Element, read func() string, dynamic bool, initial string) {
	if dynamic {
		el.Tooltip(read)
	} else {
		el.Tooltip(initial)
	}
}
