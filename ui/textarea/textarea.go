package textarea

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options describes an ordinary multiline editor. MinLines and MaxLines
// bound its height in wrapped visual lines, not the number of newline characters.
// Nonpositive bounds default to 3 and 8; MaxLines is raised to MinLines if needed.
// Equal bounds give a fixed-height editor. Longer content scrolls internally;
// these bounds never truncate the caller's text.
//
// Borderless removes the built-in inset face, border, padding, focus ring and
// scroll spill mask so a host or composite surface can frame the editor directly.
// FillHeight grows the editor to fill remaining height inside a bounded column
// or box and scroll internally, falling back to MinLines/MaxLines when the
// parent height is unbounded.
// Size selects visual density and padding for bordered editors: zero
// (theme.ControlMedium) keeps the standard padding and line height, while
// theme.ControlSmall uses tighter padding, a 1.4 line height, and a 28-DIP
// minimum height unless Borderless or FillHeight is set.
//
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	Size            theme.ControlSize
	SizeFunc        func() theme.ControlSize
	MinLines        int
	MinLinesFunc    func() int
	MaxLines        int
	MaxLinesFunc    func() int
	MaxLength       int
	MaxLengthFunc   func() int
	Disabled        bool
	DisabledFunc    func() bool
	ReadOnly        bool
	ReadOnlyFunc    func() bool
	Invalid         bool
	InvalidFunc     func() bool
	Borderless      bool
	BorderlessFunc  func() bool
	FillHeight      bool
	FillHeightFunc  func() bool
	// ValueFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	ValueFunc func() *ui.Signal[string]
}

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	borderedCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(-theme.BorderWidthBase),
	)
	borderlessCanvasStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
)

type textareaChromeSnap struct {
	tok           *theme.Tokens
	borderless    bool
	focused       bool
	disabled      bool
	readOnly      bool
	invalid       bool
	gutter        float32
	inlinePadding float32
}

// TextArea edits caller-owned text with native wrapping, selection, undo and
// scrolling. Enter inserts a newline; this control adds no sending action.
// It returns a stable *ui.TextAreaElement (including across ValueFunc owner swaps)
// so caller labels, handles, Disabled, OnChange, OnTextKey, OnPaste, TextRanges,
// and TrackLines target the actual editor directly. Passing a nil value creates
// a local fallback draft.
func TextArea(value *ui.Signal[string], o Options) *ui.TextAreaElement {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readLabel, labelDyn := optString(o.Label, o.LabelFunc)
	readPlaceholder, placeholderDyn := optString(o.Placeholder, o.PlaceholderFunc)
	readSize, _ := optSize(o.Size, o.SizeFunc)
	readMinLines, minLinesDyn := optInt(o.MinLines, o.MinLinesFunc)
	readMaxLines, maxLinesDyn := optInt(o.MaxLines, o.MaxLinesFunc)
	readMaxLen, maxLenDyn := optInt(o.MaxLength, o.MaxLengthFunc)
	readOwnDis, ownDisDyn := optBool(o.Disabled, o.DisabledFunc)
	readRO, roDyn := optBool(o.ReadOnly, o.ReadOnlyFunc)
	readInv, invDyn := optBool(o.Invalid, o.InvalidFunc)
	readBorderless, borderlessDyn := optBool(o.Borderless, o.BorderlessFunc)
	readFillHeight, fillHeightDyn := optBool(o.FillHeight, o.FillHeightFunc)

	fallback := ui.NewSignal("")
	var ta *ui.TextAreaElement
	mountEditor := func() {
		if o.ValueFunc != nil {
			origMemo := ui.NewMemo(o.ValueFunc)
			readOrigValue := origMemo.Get
			ta = bindSwappableTextArea(fallback, readOrigValue, &alive)
		} else {
			sig := value
			if sig == nil {
				sig = fallback
			}
			ta = ui.TextAreaBase(sig)
		}
	}
	if ownDisDyn || o.Disabled {
		// Keep component-managed Disabled on an enclosing layout-transparent
		// wrapper so its flag never overwrites caller-chained ta.Disabled(true).
		host := ui.Column().DimDisabled(false).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				if readFillHeight() {
					return s.Of(s.Grow(1), s.MinHeight(0))
				}
				return s.Attr{}
			}),
		)
		if ownDisDyn {
			host.Disabled(readOwnDis)
		} else {
			host.Disabled(true)
		}
		host.Children(mountEditor)
	} else {
		mountEditor()
	}

	if !o.Borderless || borderlessDyn {
		ta = input.StyleFace(ta)
	}

	probe := attachDisabledProbe(c, ta.Element, readOwnDis)
	tokens := probe.Tokens()

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)
	invalidMemo := ui.NewMemo(readInv)
	focusedMemo := ui.NewMemo(func() bool {
		return !disabledMemo.Get() && ta.Element.Focused()
	})

	ta.Element.FocusRing(false).DimDisabled(false)

	if labelDyn {
		ta.Element.Label(readLabel)
	} else if o.Label != "" {
		ta.Element.Label(o.Label)
	}
	if placeholderDyn {
		ta.Placeholder(readPlaceholder)
	} else if o.Placeholder != "" {
		ta.Placeholder(o.Placeholder)
	}
	if roDyn {
		ta.ReadOnly(readOnlyMemo)
	} else if o.ReadOnly {
		ta.ReadOnly(true)
	}
	if invDyn {
		ta.Element.Invalid(invalidMemo)
	} else if o.Invalid {
		ta.Element.Invalid(true)
	}
	if maxLenDyn {
		ui.Watch(readMaxLen, func(n, _ int) {
			if alive && ta.Valid() {
				ta.MaxLength(n)
			}
		})
	} else if o.MaxLength > 0 {
		ta.MaxLength(o.MaxLength)
	}

	if minLinesDyn || maxLinesDyn {
		ui.Watch(func() [2]int {
			lo, hi := normalizeLineBounds(readMinLines(), readMaxLines())
			return [2]int{lo, hi}
		}, func(bounds, _ [2]int) {
			if alive && ta.Valid() {
				ta.Lines(bounds[0], bounds[1])
			}
		})
	} else {
		lo, hi := normalizeLineBounds(o.MinLines, o.MaxLines)
		ta.Lines(lo, hi)
	}

	ta.Element.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		borderless := readBorderless()
		sz := readSize()
		fillHeight := readFillHeight()
		dis := disabledMemo.Get()
		ro := readOnlyMemo.Get()
		inv := invalidMemo.Get()
		foc := focusedMemo.Get()

		var growAttr s.Attr
		if fillHeightDyn {
			if fillHeight {
				growAttr = s.Grow(1)
			} else {
				growAttr = s.Grow(0)
			}
		} else if o.FillHeight {
			growAttr = s.Grow(1)
		}

		if borderless {
			return s.Of(
				s.MinWidth(0),
				s.Width(s.Fill),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(0),
				s.Padding(0),
				s.MinHeight(0),
				s.FontSize(tok.Typography.Body),
				s.LineHeight(1.5),
				s.TextColor(tok.Text.Primary),
				s.PlaceholderColor(tok.Text.Muted),
				s.CaretColor(tok.Text.Primary),
				s.SelectionColor(tok.Selection.TextSurface),
				s.ZIndex(0),
				growAttr,
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Disabled.Text),
					s.PlaceholderColor(tok.Disabled.Text),
				),
			)
		}

		gutter, inlinePadding, lineHeight, minH := borderedMetrics(sz, fillHeight)
		bg, edge := tok.Surface.Inset, tok.Border.Control
		if ro && !dis {
			bg, edge = tok.Disabled.Surface, tok.Disabled.Border
		}
		if inv && !dis {
			edge = tok.Status.Danger.Mark
		}
		if dis {
			bg, edge = tok.Disabled.Surface, tok.Disabled.Border
		}
		z := 0
		if foc && !dis {
			z = 1
		}
		return s.Of(
			s.MinWidth(0),
			s.Width(s.Fill),
			s.Padding(gutter, inlinePadding),
			s.MinHeight(minH),
			s.FontSize(tok.Typography.Body),
			s.LineHeight(lineHeight),
			s.Radius(tok.Radius.Control),
			s.BorderWidth(theme.BorderWidthBase),
			s.Background(bg),
			s.BorderColor(edge),
			s.TextColor(tok.Text.Primary),
			s.PlaceholderColor(tok.Text.Muted),
			s.CaretColor(tok.Text.Primary),
			s.SelectionColor(tok.Selection.TextSurface),
			s.ZIndex(z),
			growAttr,
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
				s.PlaceholderColor(tok.Disabled.Text),
			),
		)
	}))

	if !o.Borderless || borderlessDyn {
		var overlayCanvas ui.Element
		ta.Element.Children(func() {
			overlayCanvas = ui.Box().
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
			if borderlessDyn {
				overlayCanvas.Style(s.Dynamic(func() s.Attr {
					if readBorderless() {
						return borderlessCanvasStyle
					}
					return borderedCanvasStyle
				}))
			} else {
				overlayCanvas.Style(borderedCanvasStyle)
			}
		})
		readChrome := paintutil.Bind(func() textareaChromeSnap {
			tok := tokens.Get()
			borderless := readBorderless()
			sz := readSize()
			fillHeight := readFillHeight()
			gutter, inlinePadding, _, _ := borderedMetrics(sz, fillHeight)
			return textareaChromeSnap{
				tok:           tok,
				borderless:    borderless,
				focused:       focusedMemo.Get(),
				disabled:      disabledMemo.Get(),
				readOnly:      readOnlyMemo.Get(),
				invalid:       invalidMemo.Get(),
				gutter:        gutter,
				inlinePadding: inlinePadding,
			}
		}, overlayCanvas)
		if overlayCanvas.Valid() {
			overlayCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				snap := readChrome()
				if snap.borderless || r.W <= 0 || r.H <= 0 {
					return
				}
				tok := resolvePaintTokens(snap.tok, p.Theme())
				disabledNow := p.Disabled() || snap.disabled
				mask := tok.Surface.Inset
				if disabledNow || snap.readOnly {
					mask = tok.Disabled.Surface
				}
				mask = resolveColor(p.Theme(), mask)
				// MyGo paints scrolled text through vertical padding up to the border.
				// Cover that spill while keeping the editor, border, and scrollbar intact.
				width := r.W - 2*snap.inlinePadding
				height := min(snap.gutter, (r.H-2)/2)
				if width > 0 && height > 0 {
					p.Fill(ui.Rect{X: r.X + snap.inlinePadding, Y: r.Y + 1, W: width, H: height}, mask, 0)
					p.Fill(ui.Rect{X: r.X + snap.inlinePadding, Y: r.Y + r.H - 1 - height, W: width, H: height}, mask, 0)
				}
				if snap.focused && !disabledNow {
					tok.PaintFocusRing(p, r, tok.Radius.Control, snap.invalid)
				}
			})
		}
	}

	return ta
}

func normalizeLineBounds(minLines, maxLines int) (int, int) {
	if minLines <= 0 {
		minLines = 3
	}
	if maxLines <= 0 {
		maxLines = 8
	}
	return minLines, max(minLines, maxLines)
}

func borderedMetrics(sz theme.ControlSize, fillHeight bool) (gutter, inlinePadding, lineHeight, minH float32) {
	gutter, inlinePadding, lineHeight, minH = 8, 12, 1.5, 0
	if sz == theme.ControlSmall {
		gutter, inlinePadding, lineHeight = 4, 10, 1.4
		if !fillHeight {
			minH = theme.ControlHeightSmall
		}
	}
	return gutter, inlinePadding, lineHeight, minH
}

// bindSwappableTextArea mounts one stable *ui.TextAreaElement backed by a
// ui.TextBuffer synchronized to readOrigValue. Caller-attached Disabled,
// OnChange, OnSubmit, OnTextKey, OnPaste, TextRanges, TrackLines, and LabelledBy
// remain attached across ValueFunc swaps. Switching owners blurs the focused
// editor without touching caller-owned Disabled and resets the buffer
// unconditionally so undo/redo history and active IME composition retire cleanly.
func bindSwappableTextArea(
	fallback *ui.Signal[string],
	readOrigValue func() *ui.Signal[string],
	alive *bool,
) *ui.TextAreaElement {
	curOwner := ui.Untrack(readOrigValue)
	curSig := fallback
	if curOwner != nil {
		curSig = curOwner
	}
	buf := ui.NewTextBuffer(curSig.Peek())
	lastBufVer := buf.Version()
	ta := ui.TextAreaBufferBase(buf)

	writeBack := func(ver uint64) {
		if !*alive {
			return
		}
		// Reject stale edits from the previous document if ValueFunc already
		// switched owners inside the same ui.Batch before valSync installed
		// the new document into buf.
		liveOrig := ui.Untrack(readOrigValue)
		if liveOrig != curOwner {
			return
		}
		lastBufVer = ver
		sig := curSig
		if sig == nil {
			return
		}
		txt := buf.String()
		if sig.Peek() != txt {
			sig.Set(txt)
		}
	}

	// Register sync OnChange first so user edits (typing, paste, cut, undo,
	// redo, ReplaceText) update the active signal before caller callbacks run.
	ta.OnChange(func() {
		writeBack(buf.Version())
	})

	// Mirror TextKey.SetText writes (which mutate buf without OnChange).
	ui.Watch(buf.Edits, func(ver, _ uint64) {
		if ver == lastBufVer {
			return
		}
		writeBack(ver)
	})

	type valSyncSnap struct {
		orig *ui.Signal[string]
		val  string
	}
	syncInit := false
	ui.Watch(func() valSyncSnap {
		orig := readOrigValue()
		sig := fallback
		if orig != nil {
			sig = orig
		}
		return valSyncSnap{orig: orig, val: sig.Get()}
	}, func(next, _ valSyncSnap) {
		if !*alive {
			return
		}
		if !syncInit {
			syncInit = true
			return
		}
		if next.orig != curOwner {
			curOwner = next.orig
			if next.orig == nil {
				curSig = fallback
				fallback.Set("")
				next.val = ""
			} else {
				curSig = next.orig
			}
			// Blur focused editor without modifying caller-owned Disabled.
			// Focused() can only be true while IgnoreInput is false.
			if ta.Valid() && ui.Untrack(ta.Element.Focused) {
				ta.Element.IgnoreInput(true)
				ta.Element.IgnoreInput(false)
			}
			// Always replace buffer content so buf.version advances and native
			// textEdit clears undo/redo history and active IME composition even
			// when the new owner holds identical text.
			buf.Set(next.val)
			lastBufVer = buf.Version()
			// Explicitly collapse any prior non-empty selection on owner swaps
			// so re-focusing and typing never replaces a stale range in the new doc.
			if ta.Valid() {
				ta.SetTextSelection(0, 0)
			}
			return
		}
		if buf.String() != next.val {
			buf.Set(next.val)
			lastBufVer = buf.Version()
		}
	})

	return ta
}

type disabledProbe struct {
	disabled      bool
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	alive         bool

	pending      bool
	postGen      uint64
	pendingDis   bool
	pendingTheme *ui.Theme
	postFn       func(func())
}

func (p *disabledProbe) sample(nt *ui.Theme, paintDisabled bool, ownDisabled func() bool) {
	if p == nil || !p.alive {
		return
	}
	baseTok := p.baseTokens.Peek()
	var desiredTheme *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
		cp := *nt
		desiredTheme = &cp
	}
	themeChanged := !sameThemePtr(desiredTheme, p.overrideTheme.Peek())

	d := paintDisabled && (ownDisabled == nil || !ui.Untrack(ownDisabled))
	disChanged := d != p.disSig.Peek()
	p.disabled = d

	if !themeChanged && !disChanged {
		// Latest sample matches already-committed state; invalidate any
		// stale in-flight Post from an intermediate flip (A -> B -> A).
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending && p.pendingDis == d && sameThemePtr(p.pendingTheme, desiredTheme) {
		return
	}
	p.postGen++
	gen := p.postGen
	p.pending = true
	p.pendingDis = d
	p.pendingTheme = desiredTheme
	post := p.postFn
	if post == nil {
		return
	}
	post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if p.disSig.Peek() != d {
			p.disSig.Set(d)
		}
		if !sameThemePtr(p.overrideTheme.Peek(), desiredTheme) {
			p.overrideTheme.Set(desiredTheme)
		}
	})
}

func attachDisabledProbe(c *ui.Context, host ui.Element, ownDisabled func() bool) *disabledProbe {
	p := &disabledProbe{
		disSig:        ui.NewSignal(false).OwnedWrite(),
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
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !probeBox.Valid() {
		return p
	}
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		p.sample(painter.Theme(), painter.Disabled(), ownDisabled)
	})
	return p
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

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.overrideTheme}
}

// Get reads the disabled state and tracks dependencies.
func (p *disabledProbe) Get() bool {
	if p == nil || p.disSig == nil {
		return false
	}
	return p.disSig.Get()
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

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	if tok == nil {
		return theme.TokensPtrFor(nil)
	}
	return tok
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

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

func optSize(static theme.ControlSize, fn func() theme.ControlSize) (read func() theme.ControlSize, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() theme.ControlSize { return static }, false
}
