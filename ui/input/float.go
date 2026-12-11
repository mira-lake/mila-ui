package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FloatStyle selects where a FloatInput label settles when raised.
type FloatStyle uint8

const (
	// FloatNotch rests the raised label inside an opening in the top border
	// while preserving the standard 28 / 36 / 44 DIP input height.
	FloatNotch FloatStyle = iota
	// FloatInside keeps the raised label inside a taller framed lane with zero
	// vertical overhang outside the control bounds.
	FloatInside
)

var floatLabelAnim = ui.Animation{
	Duration: theme.DurationSlow,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
}

var (
	floatRootBase = s.Of(
		s.Direction(s.Vertical),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
	)
	floatLabelOverlayBase = s.Of(
		s.Direction(s.Horizontal),
		s.Position(s.Absolute),
		s.Top(0),
		s.Bottom(0),
		s.Align(s.Center),
	)
	floatLabelTextBase = s.Of(
		s.MaxWidth(s.Percent(100)),
		s.MinWidth(0),
		s.FontWeight(500),
		s.SingleLine(true),
		s.Ellipsis("…"),
	)
)

func floatSizeClass(size theme.ControlSize) inputcore.FloatSizeClass {
	switch size {
	case theme.ControlSmall:
		return inputcore.FloatSizeSmall
	case theme.ControlLarge:
		return inputcore.FloatSizeLarge
	default:
		return inputcore.FloatSizeDefault
	}
}

// FloatOptions configures FloatInput, a single-line native text editor whose
// label rests centered inside an empty unfocused field and smoothly rises at a
// reduced scale when focused, populated, or composing with an input method.
// Placeholders appear only after the label floats clear of the input line.
// Style defaults to FloatNotch (standard 28 / 36 / 44 DIP height with a notched
// top border); FloatInside selects a taller contained field with zero overhang.
// Keep value and Reveal with the original host; never bind temporary copies.
// Optional *Func fields override their static counterparts reactively when non-nil.
type FloatOptions struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	Help            string
	HelpFunc        func() string
	Error           string
	ErrorFunc       func() string
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	EndIcon         *ui.SVG
	EndIconFunc     func() *ui.SVG
	Size            theme.ControlSize
	SizeFunc        func() theme.ControlSize
	Appearance      Appearance
	AppearanceFunc  func() Appearance
	Style           FloatStyle
	StyleFunc       func() FloatStyle
	// BorderColor customizes the enabled resting edge when set (s.Color.IsSet()).
	// Invalid and disabled states take priority.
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
	// It affects presentation only and never alters the bound string.
	Reveal     *ui.Signal[bool]
	RevealFunc func() *ui.Signal[bool]
	// ValueFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	ValueFunc        func() *ui.Signal[string]
	MaxLength        int
	MaxLengthFunc    func() int
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

type floatMotionTarget struct {
	floatVal float32
	focusVal float32
	instant  bool
	owner    *ui.Signal[string]
}

type floatPaintSnap struct {
	tok         *theme.Tokens
	app         Appearance
	notched     bool
	borderless  bool
	radius      float32
	edge        s.Color
	focusWithin bool
	disabled    bool
	invalid     bool
	filledQuiet bool
	raisedStart float32
	raisedEnd   float32
	hasLabel    bool
	rtl         bool
	floatProg   float32
	focusProg   float32
}

// FloatInput builds a framed single-line field with an animated floating label
// around a real native TextInputBase. It returns that editor so OnChange,
// OnSubmit, OnTextKey, and native selection target the actual text control.
// Passing a nil value creates a local fallback draft.
func FloatInput(value *ui.Signal[string], o FloatOptions) *ui.TextInputElement {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	fallback := ui.NewSignal("")
	var readOrigValue func() *ui.Signal[string]
	if o.ValueFunc != nil {
		m := ui.NewMemo(o.ValueFunc)
		readOrigValue = m.Get
	} else {
		readOrigValue = func() *ui.Signal[string] { return value }
	}
	readValue := func() *ui.Signal[string] {
		if sig := readOrigValue(); sig != nil {
			return sig
		}
		return fallback
	}

	var readReveal func() *ui.Signal[bool]
	if o.RevealFunc != nil {
		m := ui.NewMemo(o.RevealFunc)
		readReveal = m.Get
	} else {
		readReveal = func() *ui.Signal[bool] { return o.Reveal }
	}

	readLabel, labelDyn := optString(o.Label, o.LabelFunc)
	readPlaceholder, _ := optString(o.Placeholder, o.PlaceholderFunc)
	readHelp, helpDyn := optString(o.Help, o.HelpFunc)
	readError, errorDyn := optString(o.Error, o.ErrorFunc)
	readIcon, iconDyn := optSVG(o.Icon, o.IconFunc)
	readEndIcon, endIconDyn := optSVG(o.EndIcon, o.EndIconFunc)
	readSize, _ := optSize(o.Size, o.SizeFunc)
	readApp, _ := optAppearance(o.Appearance, o.AppearanceFunc)
	readStyle, styleDyn := optFloatStyle(o.Style, o.StyleFunc)
	readBorderCol, _ := optColor(o.BorderColor, o.BorderColorFunc)
	readOwnDis, ownDisDyn := optBool(o.Disabled, o.DisabledFunc)
	readRO, roDyn := optBool(o.ReadOnly, o.ReadOnlyFunc)
	readInvFlag, _ := optBool(o.Invalid, o.InvalidFunc)
	readPass, passDyn := optBool(o.Password, o.PasswordFunc)
	readMaxLen, maxLenDyn := optInt(o.MaxLength, o.MaxLengthFunc)
	reduceReader := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	revealGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	curRevealOwner := ui.Untrack(readReveal)

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	if o.ValueFunc != nil || o.RevealFunc != nil {
		type revealPair struct {
			gen uint64
			r   *ui.Signal[bool]
		}
		lastGen := uint64(1)
		ui.Watch(func() revealPair {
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

	root := ui.Column().BaseStyle(floatRootBase).DimDisabled(false)
	if ownDisDyn {
		root.Disabled(readOwnDis)
	} else if o.Disabled {
		root.Disabled(true)
	}

	probe := attachDisabledProbe(root, true, readOwnDis, nil)
	tokens := probe.Tokens()
	rtlReader := watchElementRTL(c, root)

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)
	invalidMemo := ui.NewMemo(func() bool {
		return readInvFlag() || readError() != ""
	})
	notchedMemo := ui.NewMemo(func() bool {
		return readStyle() != FloatInside
	})
	hasLabelMemo := ui.NewMemo(func() bool {
		return readLabel() != ""
	})

	activeEdSig := ui.NewSignal[*ui.TextInputElement](nil).OwnedWrite()

	focusedMemo := ui.NewMemo(func() bool {
		if disabledMemo.Get() {
			return false
		}
		ed := activeEdSig.Get()
		return ed != nil && ed.Valid() && ed.Element.Focused()
	})
	composingMemo := ui.NewMemo(func() bool {
		if disabledMemo.Get() || readOnlyMemo.Get() {
			return false
		}
		ed := activeEdSig.Get()
		return ed != nil && ed.Valid() && ed.Composing()
	})
	hasValueMemo := ui.NewMemo(func() bool {
		return readValue().Get() != ""
	})
	floatingMemo := ui.NewMemo(func() bool {
		return hasValueMemo.Get() || focusedMemo.Get() || composingMemo.Get()
	})

	initFloat := float32(0)
	if ui.Untrack(func() bool { return readValue().Peek() != "" }) {
		initFloat = 1
	}
	floatAnim := ui.NewAnimated(initFloat, floatLabelAnim)
	focusAnim := ui.NewAnimated(0, floatLabelAnim)
	ui.OnCleanup(func() {
		floatAnim.Stop()
		focusAnim.Stop()
	})

	floatAboveZeroMemo := ui.NewMemo(func() bool {
		return floatAnim.Get() > 0
	})

	var notchPath ui.Path
	var notchLabelEl ui.Element
	var errTextEl ui.Element
	var helpTextEl ui.Element

	var frame ui.Element
	var firstEditor *ui.TextInputElement

	type layoutMetrics struct {
		frameH        float32
		innerH        float32
		borderV       float32
		borderH       float32
		editorPadTop  float32
		editorPadBot  float32
		insideOffsetY float32
		padStart      float32
		raisedStart   float32
		raisedEnd     float32
		restStart     float32
		restEnd       float32
		hasLeading    bool
		hasReveal     bool
		trail         inputcore.FloatTrailingLayout
	}

	computeMetrics := func() layoutMetrics {
		sz := readSize()
		app := readApp()
		notched := notchedMemo.Get()

		var frameH, editorPadTop, editorPadBot, insideOffsetY float32
		if notched {
			frameH = sz.Height()
		} else {
			m := inputcore.FloatInsideMetrics(floatSizeClass(sz))
			frameH = m.Height
			editorPadTop = m.EditorPadTop
			editorPadBot = m.EditorPadBot
			insideOffsetY = m.LabelOffsetY
		}

		borderV := theme.BorderWidthBase * 2
		borderH := theme.BorderWidthBase
		switch app {
		case Borderless:
			borderV = 0
			borderH = 0
		case Underlined:
			borderV = theme.BorderWidthBase
			borderH = 0
		}

		hasLeading := readIcon() != nil
		hasReveal := readPass() && readReveal() != nil
		trail := inputcore.ComputeFloatTrailingLayout(sz.Height(), sz.IconSize(), theme.SpaceInline, readEndIcon() != nil, hasReveal)

		padStart := inputcore.FloatHorizontalPad
		if hasLeading {
			padStart = 0
		}
		raisedStart := borderH + inputcore.FloatHorizontalPad
		raisedEnd := borderH + inputcore.FloatHorizontalPad
		restStart := raisedStart
		if hasLeading {
			restStart += sz.IconSize() + inputcore.FloatIconGap
		}
		restEnd := borderH + trail.TotalEndInset

		return layoutMetrics{
			frameH:        frameH,
			innerH:        frameH - borderV,
			borderV:       borderV,
			borderH:       borderH,
			editorPadTop:  editorPadTop,
			editorPadBot:  editorPadBot,
			insideOffsetY: insideOffsetY,
			padStart:      padStart,
			raisedStart:   raisedStart,
			raisedEnd:     raisedEnd,
			restStart:     restStart,
			restEnd:       restEnd,
			hasLeading:    hasLeading,
			hasReveal:     hasReveal,
			trail:         trail,
		}
	}

	root.Children(func() {
		frame = ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
		inView := frame.InView(ui.InViewOptions{})
		focusWithinMemo := ui.NewMemo(func() bool {
			return !disabledMemo.Get() && frame.FocusWithin()
		})

		computeFrameColors := func() (tok *theme.Tokens, app Appearance, notched, borderless bool, radius float32, bg, edge s.Color, filledQuiet, dis, ro, inv, foc bool) {
			tok = tokens.Get()
			app = readApp()
			notched = notchedMemo.Get()
			borderless = app == Borderless
			dis = disabledMemo.Get()
			ro = readOnlyMemo.Get()
			inv = invalidMemo.Get()
			foc = focusWithinMemo.Get()

			radius = tok.Radius.Control
			if borderless || app == Underlined {
				radius = 0
			}

			edge = tok.Border.Control
			customBorder := readBorderCol()
			hasCustom := customBorder.IsSet()
			if hasCustom {
				edge = resolveTokensColor(tok, customBorder)
			}

			switch app {
			case Borderless:
				bg = s.Transparent
				edge = s.Transparent
			case Underlined:
				bg = s.Transparent
			case Filled:
				bg = filledInputSurface(*tok)
				edge, filledQuiet = resolveFilledBorder(*tok, edge, inv, foc, hasCustom, ro)
			default:
				if notched {
					bg = s.Transparent
				} else {
					bg = tok.Surface.Inset
				}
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
			return
		}

		// Frame layout & structural chrome (does NOT subscribe to floatAnim or focusAnim).
		frame.Style(s.Dynamic(func() s.Attr {
			m := computeMetrics()
			tok, app, notched, borderless, radius, bg, _, _, _, _, _, foc := computeFrameColors()

			var bwAttr, padAttr s.Attr
			switch {
			case borderless:
				bwAttr = s.BorderWidth(0)
				padAttr = s.Padding(0)
			case app == Underlined:
				bwAttr = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
				padAttr = s.Padding(0)
			case notched:
				bwAttr = s.BorderWidth(0)
				padAttr = s.Padding(theme.BorderWidthBase)
			default:
				bwAttr = s.BorderWidth(theme.BorderWidthBase)
				padAttr = s.Padding(0)
			}

			z := 0
			if foc || (notched && (floatingMemo.Get() || floatAboveZeroMemo.Get())) {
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
				s.Height(m.frameH),
				s.Background(bg),
				bwAttr,
				padAttr,
				s.Radius(radius),
				s.ZIndex(z),
				disAttr,
			)
		}))

		// Paint-only BorderColor layer: handles standard/inside borders and
		// smooth Underlined focus color blend without triggering layout.
		frame.Style(s.Dynamic(func() s.Attr {
			tok, app, notched, borderless, _, _, edge, _, dis, _, inv, _ := computeFrameColors()
			if borderless || (notched && app != Underlined) {
				return s.BorderColor(s.Transparent)
			}
			if app == Underlined && !dis && !inv {
				fp := focusAnim.Get()
				if fp > 0 {
					edge = blendFloatColor(tok, edge, tok.Focus.Ring, fp)
				}
			}
			return s.Of(
				s.BorderColor(edge),
				s.Disabled(s.BorderColor(tok.Disabled.Border)),
			)
		}))

		// Passive paint canvases for notched border / filled bottom rule and focus ring.
		var paintSnap floatPaintSnap
		borderCanvas, _ := tryMountPassiveCanvas(frame, fullCanvasStyle)
		focusCanvas, _ := tryMountPassiveCanvas(frame, fullCanvasStyle)

		if borderCanvas.Valid() {
			borderCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := resolvePaintTokens(paintSnap.tok, p.Theme())
				if !p.Disabled() && !paintSnap.disabled && paintSnap.filledQuiet && tok.Traits.StrokeElevation {
					drawFilledBottomRule(p, r, tok.Border.Control, paintSnap.radius)
					return
				}
				if paintSnap.notched && paintSnap.app != Underlined && !paintSnap.borderless {
					edge := paintSnap.edge
					if p.Disabled() || paintSnap.disabled {
						edge = tok.Disabled.Border
					}
					spec := floatNotchSpec{
						labelEl: notchLabelEl,
						core: inputcore.FloatNotchSpec{
							RaisedStart: paintSnap.raisedStart,
							RaisedEnd:   paintSnap.raisedEnd,
							Radius:      paintSnap.radius,
							Open:        inputcore.FloatNotchOpen(paintSnap.floatProg),
							RTL:         paintSnap.rtl,
						},
					}
					if !paintSnap.hasLabel {
						spec.labelEl = ui.Element{}
					}
					paintFloatNotchedBorder(p, r, edge, spec, &notchPath)
				}
			})
		}

		if focusCanvas.Valid() {
			focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if p.Disabled() || paintSnap.disabled || !paintSnap.focusWithin || paintSnap.app == Borderless {
					return
				}
				tok := resolvePaintTokens(paintSnap.tok, p.Theme())
				if paintSnap.app == Underlined {
					paintUnderlinedFocusBar(p, r, tok, paintSnap.invalid)
					return
				}
				if paintSnap.notched {
					spec := floatNotchSpec{
						labelEl: notchLabelEl,
						core: inputcore.FloatNotchSpec{
							RaisedStart: paintSnap.raisedStart,
							RaisedEnd:   paintSnap.raisedEnd,
							Radius:      paintSnap.radius,
							Open:        inputcore.FloatNotchOpen(paintSnap.floatProg),
							RTL:         paintSnap.rtl,
						},
					}
					if !paintSnap.hasLabel {
						spec.labelEl = ui.Element{}
					}
					paintFloatNotchedFocusRing(p, r, resolveFloatFocusStyle(tok, paintSnap.invalid), spec, &notchPath)
					return
				}
				tok.PaintFocusRing(p, r, paintSnap.radius, paintSnap.invalid)
			})
		}

		// Keep passive border & focus canvases repainted in sync with progress and theme.
		paintInit := false
		ui.Watch(func() floatPaintSnap {
			tok, app, notched, borderless, radius, _, edge, filledQuiet, dis, _, inv, foc := computeFrameColors()
			m := computeMetrics()
			fp := floatAnim.Get()
			fcp := focusAnim.Get()
			return floatPaintSnap{
				tok:         tok,
				app:         app,
				notched:     notched,
				borderless:  borderless,
				radius:      radius,
				edge:        edge,
				focusWithin: foc,
				disabled:    dis,
				invalid:     inv,
				filledQuiet: filledQuiet,
				raisedStart: m.raisedStart,
				raisedEnd:   m.raisedEnd,
				hasLabel:    hasLabelMemo.Get(),
				rtl:         rtlReader.Get(),
				floatProg:   fp,
				focusProg:   fcp,
			}
		}, func(next, _ floatPaintSnap) {
			paintSnap = next
			if paintInit {
				if borderCanvas.Valid() {
					borderCanvas.Repaint()
				}
				if focusCanvas.Valid() {
					focusCanvas.Repaint()
				}
			}
			paintInit = true
		})

		renderLabelColor := func() s.Attr {
			tok := tokens.Get()
			dis := disabledMemo.Get()
			inv := invalidMemo.Get()
			fp := floatAnim.Get()
			fcp := focusAnim.Get()
			restColor := blendFloatColor(tok, tok.Text.Muted, tok.Text.Secondary, fp)
			activeColor := tok.Action.InlineText
			if inv {
				restColor = tok.Status.Danger.Text
				activeColor = tok.Status.Danger.Text
			}
			if dis {
				restColor = tok.Disabled.Text
				activeColor = tok.Disabled.Text
			}
			return s.Of(
				s.TextColor(blendFloatColor(tok, restColor, activeColor, fcp)),
				s.Disabled(s.TextColor(tok.Disabled.Text)),
			)
		}

		renderLeading := func() {
			ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Padding(s.Pad(0, inputcore.FloatIconGap, 0, inputcore.FloatHorizontalPad).Logical()),
			).Children(func() {
				var iconEl ui.Element
				if iconDyn {
					iconEl = ui.Icon(readIcon)
				} else {
					iconEl = ui.Icon(o.Icon)
				}
				iconEl.AccessHidden(true).Style(
					s.Dynamic(func() s.Attr {
						side := readSize().IconSize()
						return s.Of(s.Width(side), s.Height(side))
					}),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						dis := disabledMemo.Get()
						inv := invalidMemo.Get()
						fcp := focusAnim.Get()
						iconRest := tok.Text.Muted
						activeIcon := tok.Action.InlineText
						if inv {
							iconRest = tok.Status.Danger.Text
							activeIcon = tok.Status.Danger.Text
						}
						if dis {
							iconRest = tok.Disabled.Icon
							activeIcon = tok.Disabled.Icon
						}
						return s.Of(
							s.TextColor(blendFloatColor(tok, iconRest, activeIcon, fcp)),
							s.Disabled(s.TextColor(tok.Disabled.Icon)),
						)
					}),
				)
			})
		}

		buildEditor := func() *ui.TextInputElement {
			var ed *ui.TextInputElement
			if o.ValueFunc != nil {
				ownerBox := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
				ownerBox.Children(func() {
					ed = bindSwappableEditor(fallback, readOrigValue, readValue, ownerBox, ownerGenSig, &alive)
				})
			} else {
				ed = ui.TextInputBase(ui.Untrack(readValue))
			}
			if labelDyn {
				ed.Element.Label(readLabel)
			} else if o.Label != "" {
				ed.Element.Label(o.Label)
			}
			ed.Placeholder(func() string {
				ph := readPlaceholder()
				if ph == "" {
					return ""
				}
				show, _ := inputcore.FloatPlaceholderAlpha(floatAnim.Get(), hasLabelMemo.Get())
				if !show {
					return ""
				}
				return ph
			})
			if roDyn {
				ed.ReadOnly(readOnlyMemo)
			} else if o.ReadOnly {
				ed.ReadOnly(true)
			}
			ed.Element.Invalid(invalidMemo)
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

			// Layout & base typography layer (independent of floatAnim/focusAnim).
			ed.Element.FocusRing(false).DimDisabled(false).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					m := computeMetrics()
					notched := notchedMemo.Get()
					hasLabel := hasLabelMemo.Get()
					dis := disabledMemo.Get()
					var padTop, padBot float32
					if !notched && hasLabel {
						padTop, padBot = m.editorPadTop, m.editorPadBot
					}
					ink := tok.Text.Primary
					if dis {
						ink = tok.Disabled.Text
					}
					return s.Of(
						s.Height(m.innerH),
						s.Padding(s.Pad(padTop, m.trail.EditorPadEnd, padBot, m.padStart).Logical()),
						s.FontSize(tok.Typography.Body),
						s.TextColor(ink),
						s.CaretColor(ink),
						s.SelectionColor(tok.Selection.TextSurface),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
				// Paint-only PlaceholderColor fade layer.
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					hint := tok.Text.Muted
					if disabledMemo.Get() {
						hint = tok.Disabled.Text
					}
					hint = resolveTokensColor(tok, hint)
					show, alpha := inputcore.FloatPlaceholderAlpha(floatAnim.Get(), hasLabelMemo.Get())
					col := hint
					if !show {
						col = s.Transparent
					} else if alpha < 1 {
						col = hint.Alpha(alpha)
					}
					return s.Of(
						s.PlaceholderColor(col),
						s.Disabled(s.PlaceholderColor(tok.Disabled.Text)),
					)
				}),
			)

			activeEdSig.Set(ed)
			if errTextEl.Valid() {
				ed.Element.ErrorMessage(errTextEl)
			}
			if helpTextEl.Valid() {
				ed.Element.DescribedBy(helpTextEl)
			}
			return ed
		}

		renderInsideLabel := func() {
			ui.Row().BaseStyle(floatLabelOverlayBase).
				PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
				Style(s.Dynamic(func() s.Attr {
					m := computeMetrics()
					return s.Of(
						s.InsetStart(m.padStart),
						s.InsetEnd(m.trail.EditorPadEnd),
					)
				})).Children(func() {
				var lbl ui.Element
				if labelDyn {
					lbl = ui.Text(readLabel)
				} else {
					lbl = ui.Text(o.Label)
				}
				lbl.BaseStyle(floatLabelTextBase).
					PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
					Style(
						s.Dynamic(func() s.Attr {
							return s.FontSize(tokens.Get().Typography.Body)
						}),
						s.Dynamic(renderLabelColor),
						ui.LivePose(func() s.Transform {
							m := computeMetrics()
							tr := inputcore.ComputeFloatInsideLabelTransform(floatAnim.Get(), m.insideOffsetY, rtlReader.Get())
							return s.Transform{
								X:       tr.TranslateX,
								Y:       tr.OffsetY,
								ScaleX:  tr.Scale,
								ScaleY:  tr.Scale,
								OriginX: s.Frac(tr.OriginX),
								OriginY: s.Frac(0.5),
							}
						}),
					)
			})
		}

		renderNotchLabel := func() {
			ui.Row().BaseStyle(floatLabelOverlayBase).
				PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
				Style(s.Dynamic(func() s.Attr {
					m := computeMetrics()
					// Use discrete floating target for InsetEnd so resting long labels
					// truncate cleanly before trailing icons and raised labels span the
					// full notch lane, while intermediate frames incur zero layout work.
					endInset := m.raisedEnd
					if !floatingMemo.Get() {
						shiftX := m.restStart - m.raisedStart
						endInset = max(float32(0), m.restEnd+shiftX)
					}
					return s.Of(
						s.InsetStart(m.raisedStart),
						s.InsetEnd(endInset),
					)
				})).Children(func() {
				var lbl ui.Element
				if labelDyn {
					lbl = ui.Text(readLabel)
				} else {
					lbl = ui.Text(o.Label)
				}
				notchLabelEl = lbl
				ui.OnCleanup(func() {
					if notchLabelEl == lbl {
						notchLabelEl = ui.Element{}
					}
				})
				lbl.BaseStyle(floatLabelTextBase).
					PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
					Style(
						s.Dynamic(func() s.Attr {
							return s.FontSize(tokens.Get().Typography.Body)
						}),
						s.Dynamic(renderLabelColor),
						ui.LivePose(func() s.Transform {
							sz := readSize()
							app := readApp()
							m := computeMetrics()
							notchY := inputcore.FloatNotchOffsetY(sz.Height(), theme.BorderWidthBase, sz == theme.ControlSmall, app == Underlined)
							tr := inputcore.ComputeFloatNotchLabelTransform(
								floatAnim.Get(),
								notchY,
								m.raisedStart,
								m.raisedEnd,
								m.restStart,
								m.restEnd,
								rtlReader.Get(),
							)
							return s.Transform{
								X:       tr.TranslateX,
								Y:       tr.OffsetY,
								ScaleX:  tr.Scale,
								ScaleY:  tr.Scale,
								OriginX: s.Frac(tr.OriginX),
								OriginY: s.Frac(0.5),
							}
						}),
					)
			})
		}

		renderTrailing := func() {
			ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					m := computeMetrics()
					return s.Of(
						s.Padding(s.Pad(0, m.trail.RowPadEnd, 0, m.trail.RowPadStart).Logical()),
						s.Gap(m.trail.Gap),
					)
				}),
			).Children(func() {
				renderEndIcon := func() {
					var iconEl ui.Element
					if endIconDyn {
						iconEl = ui.Icon(readEndIcon)
					} else {
						iconEl = ui.Icon(o.EndIcon)
					}
					iconEl.AccessHidden(true).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						side := readSize().IconSize()
						endColor := tok.Text.Muted
						if invalidMemo.Get() {
							endColor = tok.Status.Danger.Text
						}
						if disabledMemo.Get() {
							endColor = tok.Disabled.Icon
						}
						return s.Of(
							s.Width(side),
							s.Height(side),
							s.TextColor(endColor),
							s.Disabled(s.TextColor(tok.Disabled.Icon)),
						)
					}))
				}
				if endIconDyn {
					ui.Show(func() bool { return readEndIcon() != nil }, renderEndIcon)
				} else if o.EndIcon != nil {
					renderEndIcon()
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
						m := computeMetrics()
						return s.Of(
							s.Width(m.trail.RevealSide),
							s.Height(m.trail.RevealSide),
							s.Radius(theme.NestedRadius(tok.Radius.Control, 2)),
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

				if passDyn || o.RevealFunc != nil {
					showReveal := ui.NewMemo(func() bool {
						return readPass() && readReveal() != nil
					})
					ui.Show(showReveal, renderReveal)
				} else if o.Password && o.Reveal != nil {
					renderReveal()
				}
			})
		}

		frame.Children(func() {
			if iconDyn {
				ui.Show(func() bool { return readIcon() != nil }, renderLeading)
			} else if o.Icon != nil {
				renderLeading()
			}

			slot := ui.Box().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					return s.Height(computeMetrics().innerH)
				}),
			)
			slot.Children(func() {
				firstEditor = buildEditor()

				if styleDyn || labelDyn {
					showInside := ui.NewMemo(func() bool {
						return !notchedMemo.Get() && hasLabelMemo.Get()
					})
					ui.Show(showInside, renderInsideLabel)
				} else if o.Style == FloatInside && o.Label != "" {
					renderInsideLabel()
				}
			})

			if endIconDyn || passDyn || o.RevealFunc != nil {
				hasTrailing := ui.NewMemo(func() bool {
					return readEndIcon() != nil || (readPass() && readReveal() != nil)
				})
				ui.Show(hasTrailing, renderTrailing)
			} else if o.EndIcon != nil || (o.Password && o.Reveal != nil) {
				renderTrailing()
			}

			if styleDyn || labelDyn {
				showNotch := ui.NewMemo(func() bool {
					return notchedMemo.Get() && hasLabelMemo.Get()
				})
				ui.Show(showNotch, renderNotchLabel)
			} else if o.Style != FloatInside && o.Label != "" {
				renderNotchLabel()
			}
		})

		// Drive floatAnim & focusAnim after the editor is mounted so focusedMemo
		// binds directly to the live editor and owner swaps snap synchronously.
		motionInit := false
		lastFloatTarget := initFloat
		lastFocusTarget := float32(0)
		lastOwner := ui.Untrack(readOrigValue)
		ui.Watch(func() floatMotionTarget {
			tf := float32(0)
			if floatingMemo.Get() {
				tf = 1
			}
			tfoc := float32(0)
			if focusedMemo.Get() {
				tfoc = 1
			}
			orig := readOrigValue()
			inst := reduceReader.Get() || winHidden.Get() || !winActive.Get() ||
				!inView.Get() || disabledMemo.Get()
			return floatMotionTarget{
				floatVal: tf,
				focusVal: tfoc,
				instant:  inst,
				owner:    orig,
			}
		}, func(next, _ floatMotionTarget) {
			if !alive {
				return
			}
			ownerSwapped := next.owner != lastOwner
			lastOwner = next.owner
			inst := next.instant || ownerSwapped

			if !motionInit {
				motionInit = true
				lastFloatTarget = next.floatVal
				lastFocusTarget = next.focusVal
				if floatAnim.Peek() != next.floatVal {
					floatAnim.Jump(next.floatVal)
				}
				if focusAnim.Peek() != next.focusVal {
					focusAnim.Jump(next.focusVal)
				}
				return
			}

			if inst {
				lastFloatTarget = next.floatVal
				lastFocusTarget = next.focusVal
				if floatAnim.Peek() != next.floatVal || !floatAnim.Settled() {
					floatAnim.Jump(next.floatVal)
				}
				if focusAnim.Peek() != next.focusVal || !focusAnim.Settled() {
					focusAnim.Jump(next.focusVal)
				}
				return
			}

			if next.floatVal != lastFloatTarget {
				lastFloatTarget = next.floatVal
				floatAnim.Animate(next.floatVal, floatLabelAnim)
			}
			if next.focusVal != lastFocusTarget {
				lastFocusTarget = next.focusVal
				focusAnim.Animate(next.focusVal, floatLabelAnim)
			}
		})

		renderErr := func() {
			var t ui.Element
			if errorDyn {
				t = ui.Text(readError)
			} else {
				t = ui.Text(o.Error)
			}
			t.Style(
				s.Padding(theme.SpaceMicro, 0, 0, 0),
				s.LineHeight(theme.LineHeightCaption),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Status.Danger.Text),
					)
				}),
			)
			errTextEl = t
			if ed := activeEdSig.Peek(); ed != nil && ed.Valid() {
				ed.Element.ErrorMessage(t)
			}
			ui.OnCleanup(func() {
				if errTextEl == t {
					errTextEl = ui.Element{}
				}
			})
		}
		if errorDyn {
			ui.Show(func() bool { return readError() != "" }, renderErr)
		} else if o.Error != "" {
			renderErr()
		}

		renderHelp := func() {
			var t ui.Element
			if helpDyn {
				t = ui.Text(readHelp)
			} else {
				t = ui.Text(o.Help)
			}
			t.Style(
				s.Padding(theme.SpaceMicro, 0, 0, 0),
				s.LineHeight(theme.LineHeightCaption),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					col := tok.Text.Muted
					if disabledMemo.Get() {
						col = tok.Disabled.Text
					}
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(col),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			)
			helpTextEl = t
			if ed := activeEdSig.Peek(); ed != nil && ed.Valid() {
				ed.Element.DescribedBy(t)
			}
			ui.OnCleanup(func() {
				if helpTextEl == t {
					helpTextEl = ui.Element{}
				}
			})
		}
		if helpDyn {
			ui.Show(func() bool { return readHelp() != "" }, renderHelp)
		} else if o.Help != "" {
			renderHelp()
		}
	})

	return firstEditor
}

func blendFloatColor(tok *theme.Tokens, from, to s.Color, t float32) s.Color {
	rf := resolveTokensColor(tok, from)
	rt := resolveTokensColor(tok, to)
	if t <= 0 || rf == rt {
		return rf
	}
	if t >= 1 {
		return rt
	}
	return rf.Mix(rt, t)
}
