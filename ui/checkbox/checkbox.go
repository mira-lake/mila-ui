package checkbox

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options supplies caller-localized text and an optional selection color.
// A transparent Color uses the window accent. Custom colors become opaque;
// the mark uses whichever of black and white has better contrast.
// Description is associated with the checkbox, below its wrapping label.
// ReduceMotion disables press swell and checkmark stroke animation in addition
// to system reduced-motion preferences.
type Options struct {
	Label           string
	LabelFunc       func() string
	Description     string
	DescriptionFunc func() string
	Color           s.Color
	ColorFunc       func() s.Color
	Disabled        bool
	DisabledFunc    func() bool
	Invalid         bool
	InvalidFunc     func() bool
	// HideLabel keeps Label as the accessible name and renders only the mark.
	// Visible label and description are omitted, for labelled table cells.
	HideLabel        bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// IconCheckboxOptions replaces the square mark with caller-owned read-only SVGs.
// Supply both shapes so selection can differ in shape as well as color. A nil
// icon falls back to the shared square/check glyph. Label names the control and
// its visual tooltip; it remains a checkbox, not a toggle button or an action.
// ReduceMotion disables press swell animation in addition to system preferences.
type IconCheckboxOptions struct {
	Label            string
	LabelFunc        func() string
	Icon             *ui.SVG
	IconFunc         func() *ui.SVG
	CheckedIcon      *ui.SVG
	CheckedIconFunc  func() *ui.SVG
	Color            s.Color
	ColorFunc        func() s.Color
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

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

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (b boolReaderFunc) Get() bool { return b.get() }

// Peek reads the boolean value without subscribing.
func (b boolReaderFunc) Peek() bool { return b.peek() }

type checkStateReaderFunc struct {
	get  func() ui.CheckState
	peek func() ui.CheckState
}

// Get reads the check state and tracks dependencies.
func (r checkStateReaderFunc) Get() ui.CheckState { return r.get() }

// Peek reads the check state without subscribing.
func (r checkStateReaderFunc) Peek() ui.CheckState { return r.peek() }

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

// The public custom-color contract uses absolute light and dark ink endpoints.
func opaqueCheckColors(color s.Color) (s.Color, s.Color) {
	color = theme.WithAlpha8(color, 255)
	return color, theme.ContrastPole(color)
}

func resolveColor(tok *theme.Tokens, color s.Color) s.Color {
	if color.Themed() && tok != nil && tok.Native != nil {
		return tok.Native.Resolve(color)
	}
	return color
}

// StateColors returns an opaque checked fill and the higher-contrast black or
// white foreground for the current theme scope. A fully transparent color
// selects the theme accent.
func StateColors(color s.Color) (s.Color, s.Color) {
	return StateColorsFor(theme.TokensOf().Peek(), color)
}

// StateColorsFor returns an opaque checked fill and the higher-contrast black
// or white foreground for tok. A fully transparent color selects tok's primary
// accent.
func StateColorsFor(tok *theme.Tokens, color s.Color) (s.Color, s.Color) {
	if tok == nil {
		tok = theme.TokensOf().Peek()
	}
	color = resolveColor(tok, color)
	if color.A == 0 {
		color = tok.Action.Primary
	}
	return opaqueCheckColors(color)
}

// Checkbox edits the caller's signal using native checkbox input and semantics.
// Pass a writable *ui.Signal[bool] to allow user edits, or a read-only
// ui.Reader[bool] to render a live-synced disabled, non-tabbable checkbox.
// Click the mark or label, or press Space while focused. Observe OnChange
// rather than toggling the value again. A nil or typed-nil checked reader
// renders a disabled, non-tabbable unchecked control.
func Checkbox(checked ui.Reader[bool], o Options) ui.Element {
	nilBinding := isNilReader(checked)
	_, writable := checked.(*ui.Signal[bool])
	writable = writable && !nilBinding

	var stateReader ui.Reader[ui.CheckState]
	if !nilBinding {
		stateReader = checkStateReaderFunc{
			get: func() ui.CheckState {
				if checked.Get() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
			peek: func() ui.CheckState {
				if checked.Peek() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
		}
	}
	el, _ := buildCheckbox(
		func(unavailable ui.Reader[bool]) ui.Element {
			if nilBinding {
				return choiceinput.Checkbox(nil, unavailable)
			}
			return choiceinput.Checkbox(checked, unavailable)
		},
		stateReader,
		!writable,
		o,
		nil,
	)
	return el
}

// CheckboxState is the same face over native off/on/mixed input. Pass a
// writable *ui.Signal[ui.CheckState] for native toggling, or a read-only
// ui.Reader[ui.CheckState] (such as a derived memo) with an OnClick handler
// to drive group or aggregate selection. A nil or typed-nil state reader
// renders a disabled, non-tabbable unchecked control.
func CheckboxState(state ui.Reader[ui.CheckState], o Options) ui.Element {
	el, _ := buildCheckboxState(state, o)
	return el
}

func buildCheckboxState(state ui.Reader[ui.CheckState], o Options) (ui.Element, func() bool) {
	nilBinding := isNilReader(state)

	var stateReader ui.Reader[ui.CheckState]
	if !nilBinding {
		stateReader = state
	}
	return buildCheckbox(
		func(unavailable ui.Reader[bool]) ui.Element {
			if nilBinding {
				return choiceinput.CheckboxState(nil, unavailable)
			}
			return choiceinput.CheckboxState(state, unavailable)
		},
		stateReader,
		nilBinding,
		o,
		nil,
	)
}

// IconCheckbox uses the same native checkbox behavior in a 36-DIP icon target.
// Pass a writable *ui.Signal[bool] to allow user edits, or a read-only
// ui.Reader[bool] to render a live-synced disabled, non-tabbable control. A nil
// or typed-nil checked reader renders a disabled, non-tabbable unchecked control.
func IconCheckbox(checked ui.Reader[bool], o IconCheckboxOptions) ui.Element {
	nilBinding := isNilReader(checked)
	_, writable := checked.(*ui.Signal[bool])
	writable = writable && !nilBinding

	var stateReader ui.Reader[ui.CheckState]
	if !nilBinding {
		stateReader = checkStateReaderFunc{
			get: func() ui.CheckState {
				if checked.Get() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
			peek: func() ui.CheckState {
				if checked.Peek() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
		}
	}
	el, _ := buildCheckbox(
		func(unavailable ui.Reader[bool]) ui.Element {
			if nilBinding {
				return choiceinput.Checkbox(nil, unavailable)
			}
			return choiceinput.Checkbox(checked, unavailable)
		},
		stateReader,
		!writable,
		Options{
			Label:            o.Label,
			LabelFunc:        o.LabelFunc,
			Color:            o.Color,
			ColorFunc:        o.ColorFunc,
			Disabled:         o.Disabled,
			DisabledFunc:     o.DisabledFunc,
			ReduceMotion:     o.ReduceMotion,
			ReduceMotionFunc: o.ReduceMotionFunc,
		},
		&iconGlyphConfig{
			icon:            o.Icon,
			iconFunc:        o.IconFunc,
			checkedIcon:     o.CheckedIcon,
			checkedIconFunc: o.CheckedIconFunc,
		},
	)
	return el
}

type iconGlyphConfig struct {
	icon            *ui.SVG
	iconFunc        func() *ui.SVG
	checkedIcon     *ui.SVG
	checkedIconFunc func() *ui.SVG
}

func (g *iconGlyphConfig) resolve(on bool) *ui.SVG {
	var glyph *ui.SVG
	if on {
		if g.checkedIconFunc != nil {
			glyph = g.checkedIconFunc()
		} else {
			glyph = g.checkedIcon
		}
		if glyph == nil {
			glyph = icons.SquareCheck()
		}
		return glyph
	}
	if g.iconFunc != nil {
		glyph = g.iconFunc()
	} else {
		glyph = g.icon
	}
	if glyph == nil {
		glyph = icons.Square()
	}
	return glyph
}

func buildCheckbox(
	makeEl func(unavailable ui.Reader[bool]) ui.Element,
	stateReader ui.Reader[ui.CheckState],
	forceDisabled bool,
	o Options,
	iconCfg *iconGlyphConfig,
) (ui.Element, func() bool) {
	c := ui.Current()
	baseTokens := theme.TokensOf()

	alive := true
	ui.OnCleanup(func() { alive = false })

	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})
	ancestorDisabled := ui.NewSignal(false).OwnedWrite()
	hovered := ui.NewSignal(false).OwnedWrite()
	pressed := ui.NewSignal(false).OwnedWrite()

	readOwnDisabled := func() bool {
		if forceDisabled {
			return true
		}
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	peekOwnDisabled := func() bool {
		if forceDisabled {
			return true
		}
		if o.DisabledFunc != nil {
			return ui.Untrack(o.DisabledFunc)
		}
		return o.Disabled
	}

	var (
		pointerPressed bool
		pressedFocused bool
		releaseBlocked bool
		e              ui.Element
	)

	unavailableReader := boolReaderFunc{
		get: func() bool {
			return readOwnDisabled() || ancestorDisabled.Get()
		},
		peek: func() bool {
			if releaseBlocked {
				releaseBlocked = false
				return true
			}
			if peekOwnDisabled() {
				return true
			}
			if ui.Untrack(e.Focused) {
				return false
			}
			return ancestorDisabled.Peek()
		},
	}

	e = makeEl(unavailableReader)

	if forceDisabled {
		e.Disabled(true).TabStop(false)
	} else if o.DisabledFunc != nil {
		e.Disabled(o.DisabledFunc)
	} else if o.Disabled {
		e.Disabled(true)
	}

	e.OnKey(func(ui.KeyEvent) bool {
		releaseBlocked = false
		return false
	})
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				pressedFocused = ui.Untrack(e.Focused)
				releaseBlocked = false
				pressed.Set(true)
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				blocked := pointerPressed && (ancestorDisabled.Peek() || (pressedFocused && !ui.Untrack(e.Focused)))
				pointerPressed = false
				pressedFocused = false
				pressed.Set(false)
				if blocked {
					b := e.Bounds()
					inBounds := b.W <= 0 || b.H <= 0 || (ev.X >= 0 && ev.Y >= 0 && ev.X <= b.W && ev.Y <= b.H)
					if inBounds {
						releaseBlocked = true
						c.Post(func() { releaseBlocked = false })
					}
				}
			}
		case ui.PointerCancel:
			pointerPressed = false
			pressedFocused = false
			releaseBlocked = false
			pressed.Set(false)
		}
	})

	if o.InvalidFunc != nil {
		e.Invalid(o.InvalidFunc)
	} else if o.Invalid {
		e.Invalid(true)
	}
	e.DimDisabled(false)

	readInvalid := func() bool {
		if o.InvalidFunc != nil {
			return o.InvalidFunc()
		}
		return o.Invalid
	}
	readColor := func() s.Color {
		if o.ColorFunc != nil {
			return o.ColorFunc()
		}
		return o.Color
	}
	readLabel := func() string {
		if o.LabelFunc != nil {
			return o.LabelFunc()
		}
		return o.Label
	}
	readDesc := func() string {
		if o.DescriptionFunc != nil {
			return o.DescriptionFunc()
		}
		return o.Description
	}
	readState := func() ui.CheckState {
		if stateReader == nil {
			return ui.CheckOff
		}
		return stateReader.Get()
	}

	if o.LabelFunc != nil {
		e.Label(o.LabelFunc)
	} else {
		e.Label(o.Label)
	}

	ui.Effect(func() {
		tok := tokens.Get()
		inv := readInvalid()
		_ = c.Theme()
		if alive && e.Valid() {
			tok.ConfigureFocusRing(e, inv)
		}
	})

	effDisabled := ui.NewMemo(func() bool {
		return readOwnDisabled() || ancestorDisabled.Get()
	})
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	mountProbeAndHover := func() {
		// Invisible 1x1 probe tracks ancestor Disabled and dynamic raw
		// ui.Themed(signal) updates without clobbering caller Draw/DrawOver.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0),
			s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).Draw(func(p *ui.Painter, _ ui.Rect) {
			if !alive {
				return
			}
			if d := p.Disabled() && !peekOwnDisabled(); d != ancestorDisabled.Peek() {
				c.Post(func() {
					if alive {
						ancestorDisabled.Set(d)
					}
				})
			}
			base := baseTokens.Peek()
			nt := p.Theme()
			if resolvePaintTokens(base, nt) != base && nt != nil {
				if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
					cp := *nt
					c.Post(func() {
						if alive {
							overrideTheme.Set(&cp)
						}
					})
				}
			} else if overrideTheme.Peek() != nil {
				c.Post(func() {
					if alive {
						overrideTheme.Set(nil)
					}
				})
			}
		})
	}

	mountHoverSensor := func() {
		// Full-bounds non-clickable child observes hover without clobbering
		// caller OnHover on the returned element; clicks bubble to e.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
		).AccessHidden(true).OnHover(hovered.Set)
	}

	if iconCfg != nil {
		e.Style(
			s.Direction(s.Horizontal),
			s.Width(36),
			s.Height(36),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				on := readState() == ui.CheckOn
				dis := effDisabled.Get()
				customCol := resolveColor(tok, readColor())

				var bg, edge s.Color
				bg = s.Transparent
				edge = s.Transparent
				var borderW float32
				hoverBg := s.Transparent

				switch {
				case dis:
					if on {
						bg = tok.Disabled.Surface
					}
				case on:
					fill := tok.Selection.Surface
					if tok.Traits.StrokeElevation {
						fill = tok.Surface.Canvas
						edge = tok.Selection.Border
						borderW = theme.BorderWidthBase
					}
					if customCol.A != 0 {
						tone := tok.ToneFromSeed(customCol)
						fill = tone.Surface
						if tok.Traits.StrokeElevation {
							edge = tone.Border
							borderW = theme.BorderWidthBase
						}
					}
					bg = fill
				default:
					hoverBg = tok.Action.GhostHover
				}

				attrs := make([]s.Attr, 0, 7)
				attrs = append(attrs,
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderWidth(borderW),
					s.BorderColor(edge),
				)
				if hoverBg.A != 0 {
					attrs = append(attrs, s.Hover(s.Background(hoverBg)))
				}
				return s.Of(attrs...)
			}),
		)

		e.Children(func() {
			mountProbeAndHover()

			var tokenReader ui.Reader[uint8]
			if stateReader != nil {
				tokenReader = ui.NewMemo(func() uint8 { return uint8(stateReader.Get()) })
			}
			swell := choiceface.PressSwell(e, choiceface.PressSwellOptions{
				PressedReader:      pressed,
				TokenReader:        tokenReader,
				DisabledReader:     effDisabled,
				ReduceMotionReader: reduced,
			})

			var ic ui.Element
			if stateReader != nil || iconCfg.iconFunc != nil || iconCfg.checkedIconFunc != nil {
				ic = ui.Icon(func() *ui.SVG {
					return iconCfg.resolve(readState() == ui.CheckOn)
				})
			} else {
				ic = ui.Icon(iconCfg.resolve(false))
			}
			ic.AccessHidden(true).Style(
				s.Width(theme.IconLarge),
				s.Height(theme.IconLarge),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					on := readState() == ui.CheckOn
					dis := effDisabled.Get()
					customCol := resolveColor(tok, readColor())

					ink := tok.Text.Muted
					switch {
					case dis:
						ink = tok.Disabled.Icon
					case on:
						ink = tok.Action.InlineText
						if tok.Traits.StrokeElevation {
							ink = tok.Text.Primary
						}
						if customCol.A != 0 {
							ink = tok.ToneFromSeed(customCol).Text
						}
					}
					return s.TextColor(ink)
				}),
				ui.LivePose(func() s.Transform {
					sw := swell.Get()
					if sw == 0 {
						return s.Transform{}
					}
					scale := max(float32(0.92), min(float32(1.22), 1+0.16*sw))
					return s.Transform{Scale: scale}
				}),
			)

			mountHoverSensor()
		})

		if o.Label != "" || o.LabelFunc != nil {
			mountIconCheckboxTooltip(c, e, readLabel, o.LabelFunc != nil, tokens, hovered)
		}
		return e, unavailableReader.Peek
	}

	renderSquare := func() {
		choiceface.CheckboxBox(e, choiceface.CheckboxBoxOptions{
			Size:               18,
			RadiusFunc:         func() float32 { return tokens.Get().Radius.Small },
			StateReader:        stateReader,
			PressedReader:      pressed,
			HoveredReader:      hovered,
			DisabledReader:     effDisabled,
			InvalidReader:      boolReaderFunc{get: readInvalid, peek: func() bool { return ui.Untrack(readInvalid) }},
			ReduceMotionReader: reduced,
			Colors: func(dis bool) choiceface.CheckboxColors {
				tok := tokens.Get()
				inv := readInvalid()
				customCol := resolveColor(tok, readColor())

				checkedFill, markInk := tok.CheckFill()
				if customCol.A != 0 {
					checkedFill, markInk = opaqueCheckColors(customCol)
				} else if !tok.Traits.FlatRestingSurfaces && checkedFill.A != 255 {
					checkedFill, markInk = opaqueCheckColors(checkedFill)
				}

				uncheckedFill, uncheckedBorder, hoverBorder := tok.Surface.Inset, tok.Border.Control, tok.Border.Strong
				checkedBorder := s.Transparent
				if inv {
					uncheckedBorder, hoverBorder, checkedBorder = tok.Status.Danger.Mark, tok.Status.Danger.Mark, tok.Status.Danger.Mark
				}
				if dis {
					uncheckedFill, checkedFill = tok.Disabled.Surface, tok.Disabled.Surface
					uncheckedBorder, hoverBorder, checkedBorder = tok.Disabled.Border, tok.Disabled.Border, tok.Disabled.Border
					markInk = tok.Disabled.Icon
				}

				pressGlow, uncheckedPressGlow := s.Transparent, s.Transparent
				if !dis && !tok.Traits.SuppressShadows {
					if inv {
						pressGlow = tok.Status.Danger.Mark
						uncheckedPressGlow = pressGlow
					} else {
						pressGlow = checkedFill
						uncheckedPressGlow = tok.Border.Strong
					}
				}

				return choiceface.CheckboxColors{
					UncheckedFill:      uncheckedFill,
					UncheckedBorder:    uncheckedBorder,
					HoverBorder:        hoverBorder,
					CheckedFill:        checkedFill,
					CheckedBorder:      checkedBorder,
					MarkInk:            markInk,
					PressGlow:          pressGlow,
					UncheckedPressGlow: uncheckedPressGlow,
				}
			},
		}).Style(s.MarginY(9))
	}

	if o.HideLabel {
		e.Style(
			s.Direction(s.Horizontal),
			s.Width(28),
			s.Height(36),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr { return s.Radius(tokens.Get().Radius.Control) }),
		)
		e.Children(func() {
			mountProbeAndHover()
			renderSquare()
			mountHoverSensor()
		})
		return e, unavailableReader.Peek
	}

	if o.DescriptionFunc != nil {
		e.Description(o.DescriptionFunc)
	} else if o.Description != "" {
		e.Description(o.Description)
	}

	e.Style(
		s.Direction(s.Horizontal),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.NoShrink(false),
		s.Shrink(1),
		s.Gap(theme.SpaceControl),
		s.Align(s.Start),
		s.MinHeight(36),
		s.Dynamic(func() s.Attr { return s.Radius(tokens.Get().Radius.Control) }),
	)
	e.Children(func() {
		mountProbeAndHover()
		renderSquare()
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.PaddingY(7),
			s.Gap(theme.SpaceMicro),
		).Children(func() {
			labelStyle := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Body),
					s.TextColor(tok.Text.Primary),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})
			if o.LabelFunc != nil {
				ui.Text(o.LabelFunc).Style(s.LineHeight(1.5), labelStyle).AccessHidden(true)
			} else {
				ui.Text(o.Label).Style(s.LineHeight(1.5), labelStyle).AccessHidden(true)
			}

			descStyle := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tok.Text.Muted),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})
			if o.DescriptionFunc != nil {
				ui.Show(func() bool { return readDesc() != "" }, func() {
					ui.Text(o.DescriptionFunc).Style(s.LineHeight(1.6), descStyle).AccessHidden(true)
				})
			} else if o.Description != "" {
				ui.Text(o.Description).Style(s.LineHeight(1.6), descStyle).AccessHidden(true)
			}
		})
		mountHoverSensor()
	})
	return e, unavailableReader.Peek
}

func mountIconCheckboxTooltip(
	c *ui.Context,
	anchor ui.Element,
	readLabel func() string,
	labelDyn bool,
	tokens ui.Reader[*theme.Tokens],
	hovered ui.Reader[bool],
) {
	// Native Element.Tooltip / TooltipBase also exposes its text as Description.
	// IconCheckbox's tooltip repeats the accessible name, so render it visually
	// in an attached RoleTooltip layer without duplicating Description.
	open := ui.NewSignal(false).OwnedWrite()
	dismissed := ui.NewSignal(false).OwnedWrite()
	dwell := overlay.NewHoverDwell()
	inView := anchor.InView(ui.InViewOptions{})
	hidden := c.WindowHidden()

	type tipEnv struct {
		label    string
		hov      bool
		focusVis bool
		inView   bool
		hidden   bool
		dismiss  bool
	}

	ui.Watch(func() tipEnv {
		return tipEnv{
			label:    readLabel(),
			hov:      hovered.Get(),
			focusVis: anchor.FocusVisible(),
			inView:   inView.Get(),
			hidden:   hidden.Get(),
			dismiss:  dismissed.Get(),
		}
	}, func(next, _ tipEnv) {
		if next.label == "" || next.hidden || !next.inView {
			dwell.Reset()
			open.Set(false)
			if !next.hov && !next.focusVis {
				dismissed.Set(false)
			}
			return
		}
		if !next.hov && !next.focusVis {
			dwell.Reset()
			dismissed.Set(false)
			open.Set(false)
			return
		}
		if next.dismiss {
			dwell.Reset()
			open.Set(false)
			return
		}
		if next.focusVis {
			dwell.Reset()
			open.Set(true)
			return
		}
		if next.hov {
			if open.Peek() {
				return
			}
			delay := overlay.HoverDelay(overlay.HoldConfirmDuration, 0)
			if delay <= 0 {
				open.Set(true)
				return
			}
			dwell.Start(delay, func() {
				if hovered.Peek() && !dismissed.Peek() && !hidden.Peek() && inView.Peek() && ui.Untrack(readLabel) != "" {
					open.Set(true)
				}
			})
		}
	})

	anchor.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			dwell.Reset()
			dismissed.Set(true)
			open.Set(false)
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && open.Peek() {
			dwell.Reset()
			dismissed.Set(true)
			open.Set(false)
			return true
		}
		if (k.Key == ui.KeySpace || k.Key == ui.KeyEnter) && k.Mods == 0 {
			dwell.Reset()
			dismissed.Set(true)
			open.Set(false)
		}
		return false
	})

	ui.Show(open, func() {
		ui.AttachTo(anchor, ui.Placement{
			Side:   ui.SideTop,
			Align:  s.Center,
			Offset: 6,
		}, func(tip ui.Element) {
			tip.Role(ui.RoleTooltip).IgnoreInput(true).Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						paintutil.InverseFloatingStyle(*tok),
						s.MaxWidth(320),
						s.PaddingY(5),
						s.PaddingX(8),
						s.Radius(tok.Radius.Control),
						s.FontSize(tok.Typography.Label),
					)
				}),
			)
			if labelDyn {
				tip.Label(readLabel)
			} else {
				tip.Label(ui.Untrack(readLabel))
			}
			tip.OverlayShortcut(0, ui.KeyEscape, func() {
				dwell.Reset()
				dismissed.Set(true)
				open.Set(false)
			})
			if labelDyn {
				ui.Text(readLabel)
			} else {
				ui.Text(ui.Untrack(readLabel))
			}
		})
	})
}
