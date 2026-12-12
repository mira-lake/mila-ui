package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Appearance changes the resting face, preserving focus and error feedback.
type Appearance uint8

const (
	Outlined Appearance = iota
	Filled
	Underlined
	// Borderless removes the outer frame border, background, and frame
	// focus ring for search or edit fields embedded inside a framed header.
	Borderless
)

// Options describes one native editor and its decorative content.
// Prefix, Suffix and glyphs are not part of the bound editable string.
// Keep value and Reveal with the original host; never bind temporary copies.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	Prefix          string
	PrefixFunc      func() string
	Suffix          string
	SuffixFunc      func() string
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	EndIcon         *ui.SVG
	EndIconFunc     func() *ui.SVG
	Size            theme.ControlSize
	SizeFunc        func() theme.ControlSize
	Appearance      Appearance
	AppearanceFunc  func() Appearance
	// BorderColor customizes the enabled edge when set (s.Color.IsSet()). Invalid state takes priority.
	BorderColor     s.Color
	BorderColorFunc func() s.Color
	Disabled        bool
	DisabledFunc    func() bool
	ReadOnly        bool
	ReadOnlyFunc    func() bool
	Invalid         bool
	InvalidFunc     func() bool
	Password        bool
	PasswordFunc    func() bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal     *ui.Signal[bool]
	RevealFunc func() *ui.Signal[bool]
	// ValueFunc selects the text signal while mounted. Returning nil uses
	// a local draft. A source notification in the same batch as a
	// TextKey.SetText rewrite discards that rewrite, even if the signal
	// is unchanged. An upstream memo can suppress equal notifications.
	ValueFunc     func() *ui.Signal[string]
	MaxLength     int
	MaxLengthFunc func() int
}

// Input builds an inset frame around a real native TextInputBase. It returns
// that editor, so labels, OnChange/OnSubmit, OnTextKey and selection target the
// actual input, not the surrounding layout. The host owns current text and all
// application effects. Passing a nil value creates a local fallback draft.
func Input(value *ui.Signal[string], o Options) *ui.TextInputElement {
	_, editor := inputControl(value, o, inputControlCfg{})
	return editor
}

// stopCaretOnCleanup cancels the native editor's pending blink when its
// owner goes away. A live editor keeps its ReadOnly bindings across blur
// and changes of value source.
func stopCaretOnCleanup(ed *ui.TextInputElement) {
	c := ui.Current()
	ui.OnCleanup(func() {
		// A row can retire its nodes before cleanup. An editor removed
		// earlier can also have its slot reused by the focused input.
		if !ed.Valid() && c.FocusTakesText() {
			return
		}
		ed.ReadOnly(true)
	})
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal
// or o.RevealFunc. Reveal affects presentation only. Do not supply an existing
// saved credential.
func PasswordInput(value *ui.Signal[string], o Options) *ui.TextInputElement {
	o.Password = true
	o.PasswordFunc = nil
	return Input(value, o)
}

func filledInputSurface(tok theme.Tokens) s.Color {
	switch {
	case tok.Traits.FlatRestingSurfaces:
		return tok.Surface.Canvas.Mix(tok.Text.Primary, .085)
	case tok.Mode == theme.AppearanceDark:
		return tok.Surface.Raised.Mix(tok.Text.Primary, .045)
	default:
		return tok.Surface.Base.Mix(tok.Text.Primary, .06)
	}
}

func resolveFilledBorder(tok theme.Tokens, edge s.Color, invalid, focusWithin, hasCustomBorder, readOnly bool) (s.Color, bool) {
	if !invalid && !focusWithin && !tok.HighContrast && !hasCustomBorder && !readOnly {
		return s.Transparent, true
	}
	if !invalid && !hasCustomBorder && (focusWithin || tok.HighContrast) {
		return tok.Border.Strong, false
	}
	return edge, false
}

func drawFilledBottomRule(p *ui.Painter, r ui.Rect, color s.Color, radius float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	col := paintutil.Color(p.Theme(), color)
	if col.A == 0 {
		return
	}
	inset := min(radius*0.5, r.W*0.25)
	y := r.Y + r.H - theme.BorderWidthBase*0.5
	p.Line(r.X+inset, y, r.X+r.W-inset, y, theme.BorderWidthBase, col)
}

func paintUnderlinedFocusBar(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool) {
	if r.W <= 0 || r.H <= 0 || tok == nil {
		return
	}
	ring := tok.Focus.Ring
	if invalid {
		ring = tok.Focus.InvalidRing
	}
	ring = paintutil.Color(p.Theme(), ring)
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	bar := ui.Rect{X: r.X, Y: r.Y + r.H - width, W: r.W, H: width}
	p.Fill(bar, ring, 0)
}

func effectiveControlRadius(tok *theme.Tokens, sz theme.ControlSize, app Appearance, pill bool) float32 {
	if app == Underlined || app == Borderless {
		return 0
	}
	if pill {
		return tok.Radius.Pill
	}
	if sz == button.Compact || sz == button.Mini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

type inputSlotCtx struct {
	c           *ui.Context
	frame       ui.Element
	tokens      ui.Reader[*theme.Tokens]
	rtl         ui.Reader[bool]
	probe       *disabledProbe
	ownDisabled func() bool
	disabled    *ui.Memo[bool]
	readOnly    *ui.Memo[bool]
	size        func() theme.ControlSize
	appearance  func() Appearance
	readValue   func() *ui.Signal[string]
	ownerGen    *ui.Signal[uint64]
	editorRef   func() *ui.TextInputElement
}

type inputControlCfg struct {
	pill         func() bool
	groupCorners func() (first, last, trail bool)
	hub          *overlay.InputHub
	before       func(*inputSlotCtx)
	after        func(*inputSlotCtx)
	onEditor     func(ed *ui.TextInputElement)
}

type inputChromeSnap struct {
	tok         *theme.Tokens
	app         Appearance
	radius      float32
	focusWithin bool
	disabled    bool
	invalid     bool
	filledQuiet bool
}

var inputFrameBase = s.Of(
	s.Direction(s.Horizontal),
	s.Width(s.Fill),
	s.MinWidth(0),
	s.Align(s.Center),
	s.Gap(0),
)

func inputControl(value *ui.Signal[string], o Options, cfg inputControlCfg) (ui.Element, *ui.TextInputElement) {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readValue, source := editorValueReaders(value, o.ValueFunc)

	var readReveal func() *ui.Signal[bool]
	if o.RevealFunc != nil {
		m := ui.NewMemo(o.RevealFunc)
		readReveal = m.Get
	} else {
		readReveal = func() *ui.Signal[bool] { return o.Reveal }
	}

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readPlaceholder, placeholderDyn := readers.Option(o.Placeholder, o.PlaceholderFunc)
	readPrefix, prefixDyn := readers.Option(o.Prefix, o.PrefixFunc)
	readSuffix, suffixDyn := readers.Option(o.Suffix, o.SuffixFunc)
	readIcon, iconDyn := readers.Option(o.Icon, o.IconFunc)
	readEndIcon, endIconDyn := readers.Option(o.EndIcon, o.EndIconFunc)
	readSize, _ := readers.Option(o.Size, o.SizeFunc)
	readApp, _ := readers.Option(o.Appearance, o.AppearanceFunc)
	readBorderCol, _ := readers.Option(o.BorderColor, o.BorderColorFunc)
	readOwnDis, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readRO, roDyn := readers.Option(o.ReadOnly, o.ReadOnlyFunc)
	readInv, invDyn := readers.Option(o.Invalid, o.InvalidFunc)
	readPass, passDyn := readers.Option(o.Password, o.PasswordFunc)
	readMaxLen, maxLenDyn := readers.Option(o.MaxLength, o.MaxLengthFunc)

	var readPill func() bool
	if cfg.pill != nil {
		m := ui.NewMemo(cfg.pill)
		readPill = m.Get
	} else {
		readPill = readers.False
	}

	// Track owner & reveal generations across ValueFunc / RevealFunc swaps.
	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	revealGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	curRevealOwner := ui.Untrack(readReveal)

	if o.ValueFunc != nil || o.RevealFunc != nil {
		type revealPair struct {
			gen uint64
			r   *ui.Signal[bool]
		}
		lastGen := uint64(1)
		readers.WatchSnapshot(func() revealPair {
			return revealPair{gen: ownerGenSig.Get(), r: readReveal()}
		}, func(next, _ revealPair) {
			if !alive {
				return
			}
			if next.gen != lastGen || next.r != curRevealOwner {
				lastGen = next.gen
				curRevealOwner = next.r
				revealGenSig.Set(revealGenSig.Peek() + 1)
			}
		})
	}

	frame := ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
	if ownDisDyn {
		frame.Disabled(readOwnDis)
	} else if o.Disabled {
		frame.Disabled(true)
	}

	probe := attachDisabledProbe(frame, true, readOwnDis, nil)
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, frame)

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)
	invalidMemo := ui.NewMemo(readInv)

	focusWithinMemo := ui.NewMemo(func() bool {
		return !disabledMemo.Get() && frame.FocusWithin()
	})

	computeFrameState := func() (tok *theme.Tokens, sz theme.ControlSize, app Appearance, radius float32, bg, edge s.Color, filledQuiet, borderless, dis, ro, inv, foc bool) {
		tok = tokens.Get()
		sz = readSize()
		app = readApp()
		dis = disabledMemo.Get()
		ro = readOnlyMemo.Get()
		inv = invalidMemo.Get()
		foc = focusWithinMemo.Get()
		borderless = app == Borderless
		radius = effectiveControlRadius(tok, sz, app, readPill())

		bg = tok.Surface.Inset
		edge = tok.Border.Control
		customBorder := readBorderCol()
		hasCustomBorder := customBorder.IsSet()
		if hasCustomBorder {
			edge = resolveTokensColor(tok, customBorder)
		}
		switch app {
		case Filled:
			bg = filledInputSurface(*tok)
			edge, filledQuiet = resolveFilledBorder(*tok, edge, inv, foc, hasCustomBorder, ro)
		case Underlined:
			bg = s.Transparent
			radius = 0
		case Borderless:
			bg = s.Transparent
			edge = s.Transparent
			radius = 0
		}
		if ro && !borderless {
			filledQuiet = false
			edge = tok.Disabled.Border
			if app != Underlined {
				bg = tok.Disabled.Surface
			} else {
				bg = s.Transparent
			}
		}
		if inv && !borderless {
			edge = tok.Status.Danger.Mark
		}
		if dis {
			filledQuiet = false
			if !borderless {
				edge = tok.Disabled.Border
				if app != Underlined {
					bg = tok.Disabled.Surface
				}
			}
		}
		if foc && !dis && !borderless && app == Underlined {
			if inv {
				edge = tok.Focus.InvalidRing
			} else {
				edge = tok.Focus.Ring
			}
		}
		return
	}

	frame.Style(s.Dynamic(func() s.Attr {
		tok, sz, app, radius, bg, edge, _, borderless, dis, _, _, foc := computeFrameState()
		var bwAttr s.Attr
		switch app {
		case Underlined:
			bwAttr = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
		case Borderless:
			bwAttr = s.BorderWidth(0)
		default:
			bwAttr = s.BorderWidth(theme.BorderWidthBase)
		}

		radAttr := s.Radius(radius)
		if cfg.groupCorners != nil && !borderless && app != Underlined {
			first, last, trail := cfg.groupCorners()
			if rtlReader.Get() {
				first, last = last, first
			}
			r := tok.Radius.Control
			var a, b, d, e float32
			if first {
				a, e = r, r
			}
			if last {
				b, d = r, r
			}
			radAttr = s.Radius(a, b, d, e)
			if trail {
				bw := theme.BorderWidthBase
				bwAttr = s.BorderWidth(s.Pad(bw, bw, bw, 0).Logical())
			}
		}

		z := 0
		if foc && !dis && !borderless {
			z = 1
		}

		var disAttr s.Attr
		if !borderless {
			disBg := tok.Disabled.Surface
			if app == Underlined {
				disBg = s.Transparent
			}
			disAttr = s.Disabled(
				s.Background(disBg),
				s.BorderColor(tok.Disabled.Border),
			)
		}

		return s.Of(
			s.Height(sz.Height()),
			s.Background(bg),
			bwAttr,
			s.BorderColor(edge),
			radAttr,
			s.ZIndex(z),
			disAttr,
		)
	}))

	// Mount passive chrome canvases for filled bottom rule and outer/underlined focus rings
	// so caller Draw/DrawOver on returned elements are never clobbered.
	bgCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	focusCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
	readChrome := paintutil.Bind(func() inputChromeSnap {
		tok, _, app, radius, _, _, filledQuiet, _, dis, _, inv, foc := computeFrameState()
		return inputChromeSnap{
			tok:         tok,
			app:         app,
			radius:      radius,
			focusWithin: foc,
			disabled:    dis,
			invalid:     inv,
			filledQuiet: filledQuiet,
		}
	}, bgCanvas, focusCanvas)
	if bgCanvas.Valid() {
		bgCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			chromeSnap := readChrome()
			if p.Disabled() || chromeSnap.disabled || !chromeSnap.filledQuiet {
				return
			}
			tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
			if tok.Traits.StrokeElevation {
				drawFilledBottomRule(p, r, tok.Border.Control, chromeSnap.radius)
			}
		})
	}
	if focusCanvas.Valid() {
		focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
			chromeSnap := readChrome()
			if p.Disabled() || chromeSnap.disabled || !chromeSnap.focusWithin || chromeSnap.app == Borderless {
				return
			}
			tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
			if chromeSnap.app == Underlined {
				paintUnderlinedFocusBar(p, r, tok, chromeSnap.invalid)
				return
			}
			if !frame.Valid() || !focusCanvas.Valid() {
				return
			}
			// The canvas sits inside the border. Measure the ring from the
			// frame's outer edge, including when grouped edges differ.
			outer, inner := frame.LayoutBounds(), focusCanvas.LayoutBounds()
			r.X += outer.X - inner.X
			r.Y += outer.Y - inner.Y
			r.W, r.H = outer.W, outer.H
			tok.PaintFocusRing(p, r, chromeSnap.radius, chromeSnap.invalid)
		})
	}

	hasLeadingStatic := o.Icon != nil || o.Prefix != ""
	leadingDyn := iconDyn || prefixDyn
	hasLeadingMemo := ui.NewMemo(func() bool {
		return readIcon() != nil || readPrefix() != ""
	})

	hasTrailingStatic := o.Suffix != "" || o.EndIcon != nil
	trailingDyn := suffixDyn || endIconDyn
	hasTrailingMemo := ui.NewMemo(func() bool {
		return readSuffix() != "" || readEndIcon() != nil
	})

	var activeEditor *ui.TextInputElement
	slotCtx := &inputSlotCtx{
		c:           c,
		frame:       frame,
		tokens:      tokens,
		rtl:         rtlReader,
		probe:       probe,
		ownDisabled: readOwnDis,
		disabled:    disabledMemo,
		readOnly:    readOnlyMemo,
		size:        readSize,
		appearance:  readApp,
		readValue:   readValue,
		ownerGen:    ownerGenSig,
		editorRef:   func() *ui.TextInputElement { return activeEditor },
	}

	buildEditor := func() *ui.TextInputElement {
		var ed *ui.TextInputElement
		mountIn := func() {
			if source != nil {
				ownerBox := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center)).DimDisabled(false)
				ownerBox.Children(func() {
					ed = bindSwappableEditor(source, ownerBox, ownerGenSig, &alive)
				})
			} else {
				ed = ui.TextInputBase(ui.Untrack(readValue))
			}
			stopCaretOnCleanup(ed)
			if labelDyn {
				ed.Element.Label(readLabel)
			} else if o.Label != "" {
				ed.Element.Label(o.Label)
			}
			if placeholderDyn {
				ed.Placeholder(readPlaceholder)
			} else if o.Placeholder != "" {
				ed.Placeholder(o.Placeholder)
			}
			if roDyn {
				ed.ReadOnly(readOnlyMemo)
			} else if o.ReadOnly {
				ed.ReadOnly(true)
			}
			if invDyn {
				ed.Element.Invalid(invalidMemo)
			} else if o.Invalid {
				ed.Element.Invalid(true)
			}
			if passDyn || o.Reveal != nil || o.RevealFunc != nil {
				ed.Password(func() bool {
					if !readPass() {
						return false
					}
					rev := readReveal()
					return rev == nil || !rev.Get()
				})
			} else if o.Password {
				ed.Password(true)
			}
			if maxLenDyn {
				winHidden := c.WindowHidden()
				ui.Watch(func() int {
					_ = winHidden.Get()
					return readMaxLen()
				}, func(n, _ int) {
					if ed.Valid() {
						ed.MaxLength(n)
					}
				})
			} else if o.MaxLength > 0 {
				ed.MaxLength(o.MaxLength)
			}

			ed.Element.FocusRing(false).DimDisabled(false).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					sz := readSize()
					app := readApp()
					dis := disabledMemo.Get()
					compact := sz == button.Compact || sz == button.Mini
					borderless := app == Borderless
					fontSize := tok.Typography.Body
					padX := float32(12)
					if compact {
						fontSize = tok.Typography.Caption
						padX = 8
					}
					editorH := sz.Height() - 2
					if borderless {
						editorH = sz.Height()
					}
					startPad, endPad := padX, padX
					if borderless {
						startPad, endPad = 0, 0
					}
					if hasLeadingMemo.Get() {
						startPad = 0
					}
					if hasTrailingMemo.Get() {
						endPad = 0
					}
					ink, hint := tok.Text.Primary, tok.Text.Muted
					if dis {
						ink, hint = tok.Disabled.Text, tok.Disabled.Text
					}
					return s.Of(
						s.Height(editorH),
						s.Padding(s.Pad(0, endPad, 0, startPad).Logical()),
						s.FontSize(fontSize),
						s.TextColor(ink),
						s.PlaceholderColor(hint),
						s.CaretColor(ink),
						s.SelectionColor(tok.Selection.TextSurface),
						s.Disabled(
							s.TextColor(tok.Disabled.Text),
							s.PlaceholderColor(tok.Disabled.Text),
						),
					)
				}),
			)
			if cfg.onEditor != nil {
				cfg.onEditor(ed)
			}
		}
		if cfg.hub != nil {
			wrap := cfg.hub.Wrap(mountIn)
			wrap.Style(s.Grow(1), s.MinWidth(0))
		} else {
			mountIn()
		}
		activeEditor = ed
		return ed
	}

	renderLeading := func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				sz := readSize()
				app := readApp()
				compact := sz == button.Compact || sz == button.Mini
				padX, gap, inner := float32(12), float32(8), float32(8)
				if compact {
					padX, gap, inner = 8, 6, 6
				}
				leadStart := padX
				if app == Borderless {
					leadStart = 0
				}
				return s.Of(
					s.Gap(gap),
					s.Padding(s.Pad(0, inner, 0, leadStart).Logical()),
				)
			}),
		).Children(func() {
			if iconDyn {
				ui.Show(func() bool { return readIcon() != nil }, func() {
					ui.Icon(readIcon).AccessHidden(true).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						hint := tok.Text.Muted
						if disabledMemo.Get() {
							hint = tok.Disabled.Text
						}
						side := sz.IconSize()
						return s.Of(s.Width(side), s.Height(side), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}))
				})
			} else if o.Icon != nil {
				ui.Icon(o.Icon).AccessHidden(true).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					sz := readSize()
					hint := tok.Text.Muted
					if disabledMemo.Get() {
						hint = tok.Disabled.Text
					}
					side := sz.IconSize()
					return s.Of(s.Width(side), s.Height(side), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
				}))
			}
			if prefixDyn {
				ui.Show(func() bool { return readPrefix() != "" }, func() {
					ui.Text(readPrefix).AccessHidden(true).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						fontSize := tok.Typography.Body
						if sz == button.Compact || sz == button.Mini {
							fontSize = tok.Typography.Caption
						}
						hint := tok.Text.Muted
						if disabledMemo.Get() {
							hint = tok.Disabled.Text
						}
						return s.Of(s.FontSize(fontSize), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}))
				})
			} else if o.Prefix != "" {
				ui.Text(o.Prefix).AccessHidden(true).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					sz := readSize()
					fontSize := tok.Typography.Body
					if sz == button.Compact || sz == button.Mini {
						fontSize = tok.Typography.Caption
					}
					hint := tok.Text.Muted
					if disabledMemo.Get() {
						hint = tok.Disabled.Text
					}
					return s.Of(s.FontSize(fontSize), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
				}))
			}
		})
	}

	renderTrailing := func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				sz := readSize()
				app := readApp()
				compact := sz == button.Compact || sz == button.Mini
				padX, gap, inner := float32(12), float32(8), float32(8)
				if compact {
					padX, gap, inner = 8, 6, 6
				}
				trailEnd := padX
				if app == Borderless {
					trailEnd = 0
				}
				return s.Of(
					s.Gap(gap),
					s.Padding(s.Pad(0, trailEnd, 0, inner).Logical()),
				)
			}),
		).Children(func() {
			if suffixDyn {
				ui.Show(func() bool { return readSuffix() != "" }, func() {
					ui.Text(readSuffix).AccessHidden(true).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						fontSize := tok.Typography.Body
						if sz == button.Compact || sz == button.Mini {
							fontSize = tok.Typography.Caption
						}
						hint := tok.Text.Muted
						if disabledMemo.Get() {
							hint = tok.Disabled.Text
						}
						return s.Of(s.FontSize(fontSize), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}))
				})
			} else if o.Suffix != "" {
				ui.Text(o.Suffix).AccessHidden(true).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					sz := readSize()
					fontSize := tok.Typography.Body
					if sz == button.Compact || sz == button.Mini {
						fontSize = tok.Typography.Caption
					}
					hint := tok.Text.Muted
					if disabledMemo.Get() {
						hint = tok.Disabled.Text
					}
					return s.Of(s.FontSize(fontSize), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
				}))
			}
			if endIconDyn {
				ui.Show(func() bool { return readEndIcon() != nil }, func() {
					ui.Icon(readEndIcon).AccessHidden(true).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						hint := tok.Text.Muted
						if disabledMemo.Get() {
							hint = tok.Disabled.Text
						}
						side := sz.IconSize()
						return s.Of(s.Width(side), s.Height(side), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}))
				})
			} else if o.EndIcon != nil {
				ui.Icon(o.EndIcon).AccessHidden(true).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					sz := readSize()
					hint := tok.Text.Muted
					if disabledMemo.Get() {
						hint = tok.Disabled.Text
					}
					side := sz.IconSize()
					return s.Of(s.Width(side), s.Height(side), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
				}))
			}
		})
	}

	renderReveal := func() {
		labelFn := func() string {
			loc := i18n.ResolveLocaleIn(c)
			rev := readReveal()
			if rev != nil && rev.Get() {
				return i18n.TextFor(loc, "passwordHide", nil)
			}
			return i18n.TextFor(loc, "passwordShow", nil)
		}
		iconFn := func() *ui.SVG {
			rev := readReveal()
			if rev != nil && rev.Get() {
				return icons.EyeOff()
			}
			return icons.Eye()
		}
		btn := button.Button(labelFn, button.Options{
			IconFunc: iconFn,
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         ui.Untrack(readSize),
				IconOnly:     true,
				DisabledFunc: readOwnDis,
				ReduceMotion: true,
			},
		}).DimDisabled(false).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sz := readSize()
			app := readApp()
			radius := effectiveControlRadius(tok, sz, app, readPill())
			revealSize := max(float32(16), sz.Height()-8)
			revealMargin := float32(3)
			if sz.Height() < theme.ControlHeightSmall {
				revealSize = max(float32(16), sz.Height()-4)
				revealMargin = 1
			}
			return s.Of(
				s.Width(revealSize),
				s.Height(revealSize),
				s.Margin(revealMargin),
				s.Radius(theme.NestedRadius(radius, 2)),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
			)
		}))
		guard := attachPressReleaseGuard(btn, revealGenSig.Peek, probe, func() bool {
			return ui.Untrack(readOwnDis) || probe.Peek() || ui.Untrack(readReveal) == nil
		})
		ui.Watch(revealGenSig.Get, func(_, _ uint64) {
			guard.Invalidate()
		})
		btn.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			rev := ui.Untrack(readReveal)
			if rev == nil {
				return
			}
			rev.Set(!rev.Peek())
		})
	}

	var editor *ui.TextInputElement
	frame.Children(func() {
		if cfg.before != nil {
			cfg.before(slotCtx)
		}
		if leadingDyn {
			ui.Show(hasLeadingMemo, renderLeading)
		} else if hasLeadingStatic {
			renderLeading()
		}
		editor = buildEditor()
		if trailingDyn {
			ui.Show(hasTrailingMemo, renderTrailing)
		} else if hasTrailingStatic {
			renderTrailing()
		}
		if passDyn || o.RevealFunc != nil {
			showRevealMemo := ui.NewMemo(func() bool {
				return readPass() && readReveal() != nil
			})
			ui.Show(showRevealMemo, renderReveal)
		} else if o.Password && o.Reveal != nil {
			renderReveal()
		}
		if cfg.after != nil {
			cfg.after(slotCtx)
		}
	})

	return frame, editor
}
