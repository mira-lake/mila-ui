package input

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NumberOptions configures NumberInput, an exact-decimal numeric stepper that
// rolls changing digits via motion.NumericText while stepping or scrubbing and
// switches cleanly to a native TextInputBase during direct text editing.
// Min and Max may be empty. Step defaults to "1" and must be a positive decimal.
// Omitted fields keep horizontal scrubbing and blur clamping disabled.
// Scrubbing commits steps live; a canceled pointer release ends the scrub
// without entering text editing.
type NumberOptions struct {
	Label, Min, Max, Step string
	Prefix, Suffix        string
	Size                  button.Size
	Appearance            InputAppearance
	Scrub                 bool
	ClampOnBlur           bool
	Disabled, ReadOnly    bool
	ReduceMotion          bool
	OnChange              func(string)
}

type numberFault uint8

const (
	numberFine numberFault = iota
	numberInvalid
	numberTooExact
	numberBelow
	numberAbove
)

type numberInputKey struct{}

type numberSlotKey struct{}

type numberInputState struct {
	owner               *string
	shown               string
	draft               string
	v                   *big.Int
	fault               numberFault
	lo, hi, step        string
	min, max, unit      *big.Int
	scale               int
	minF, maxF, nowF    float64
	minFinite           bool
	maxFinite           bool
	nowFinite           bool
	ready               bool
	editing             bool
	hasEditOrigin       bool
	editOrigin          string
	wasEditorFocused    bool
	pendingFocusEditor  bool
	pendingFocusDisplay bool

	seenInView      bool
	lateUnavailable bool
	slotKey         *numberSlotKey

	rollSeq   float64
	lastRollV *big.Int
	hasRollV  bool

	scrubbing   bool
	scrubMoved  bool
	scrubStartX float32
	scrubBase   *big.Int
}

func (s *numberInputState) resetScrub() {
	s.scrubbing = false
	s.scrubMoved = false
	s.scrubStartX = 0
	s.scrubBase = nil
}

func (s *numberInputState) retireSession() {
	s.editing = false
	s.hasEditOrigin = false
	s.editOrigin = ""
	s.wasEditorFocused = false
	s.pendingFocusEditor = false
	s.pendingFocusDisplay = false
	s.resetScrub()
}

func (s *numberInputState) syncLimits(lo, hi, step string) bool {
	if step == "" {
		step = "1"
	}
	if s.ready && lo == s.lo && hi == s.hi && step == s.step {
		return false
	}
	s.ready, s.lo, s.hi, s.step = true, lo, hi, step
	_, frac, _ := strings.Cut(strings.TrimSpace(step), ".")
	s.scale = len(frac)
	u, f := parseExactDecimal(step, s.scale)
	if f != numberFine || u == nil || u.Sign() <= 0 {
		s.scale = 0
		u = big.NewInt(1)
	}
	s.unit = u
	parseBound := func(raw string, fallback float64) (*big.Int, float64, bool) {
		if strings.TrimSpace(raw) == "" {
			return nil, fallback, false
		}
		v, bf := parseExactDecimal(raw, s.scale)
		if bf != numberFine || v == nil {
			return nil, fallback, false
		}
		fv, finite := exactDecimalFloat(v, s.scale)
		return v, fv, finite
	}
	s.min, s.minF, s.minFinite = parseBound(lo, math.Inf(-1))
	s.max, s.maxF, s.maxFinite = parseBound(hi, math.Inf(1))
	if s.min != nil && s.max != nil && s.min.Cmp(s.max) > 0 {
		s.min, s.max = s.max, s.min
		s.minF, s.maxF = s.maxF, s.minF
		s.minFinite, s.maxFinite = s.maxFinite, s.minFinite
	}
	return true
}

func (s *numberInputState) adoptHost(raw string) {
	s.shown = raw
	s.draft = raw
	s.v = nil
	s.fault = numberFine
	s.nowF = 0
	s.nowFinite = false
	if strings.TrimSpace(raw) == "" {
		return
	}
	v, f := parseExactDecimal(raw, s.scale)
	if f != numberFine {
		s.fault = f
		return
	}
	s.v = v
	s.draft = formatExactDecimal(v, s.scale)
	s.fault = s.rangeFault(v)
	s.nowF, s.nowFinite = exactDecimalFloat(v, s.scale)
}

func (s *numberInputState) syncRollSeq() float64 {
	if s.v == nil {
		s.hasRollV = false
		s.lastRollV = nil
		return math.NaN()
	}
	if !s.hasRollV || s.lastRollV == nil {
		s.lastRollV = new(big.Int).Set(s.v)
		s.hasRollV = true
		return s.rollSeq
	}
	switch s.v.Cmp(s.lastRollV) {
	case 1:
		s.rollSeq++
		s.lastRollV.Set(s.v)
	case -1:
		s.rollSeq--
		s.lastRollV.Set(s.v)
	}
	return s.rollSeq
}

func (s *numberInputState) rangeFault(v *big.Int) numberFault {
	if s.min != nil && v.Cmp(s.min) < 0 {
		return numberBelow
	}
	if s.max != nil && v.Cmp(s.max) > 0 {
		return numberAbove
	}
	return numberFine
}

func (s *numberInputState) canonical() string {
	if s.v != nil {
		return formatExactDecimal(s.v, s.scale)
	}
	return s.shown
}

func (s *numberInputState) clamp(v *big.Int) *big.Int {
	out := new(big.Int).Set(v)
	if s.min != nil && out.Cmp(s.min) < 0 {
		out.Set(s.min)
	}
	if s.max != nil && out.Cmp(s.max) > 0 {
		out.Set(s.max)
	}
	return out
}

func (s *numberInputState) faultMessage(c *ui.Context) string {
	switch s.fault {
	case numberTooExact:
		if s.scale == 0 {
			return i18n.Text(c, "numberInputWhole", nil)
		}
		return i18n.Text(c, "numberInputPlaces", map[string]any{"places": s.scale})
	case numberBelow:
		return i18n.Text(c, "numberInputBelow", map[string]any{"min": formatExactDecimal(s.min, s.scale)})
	case numberAbove:
		return i18n.Text(c, "numberInputAbove", map[string]any{"max": formatExactDecimal(s.max, s.scale)})
	case numberInvalid:
		return i18n.Text(c, "numberInputInvalid", nil)
	default:
		return ""
	}
}

func parseExactDecimal(raw string, scale int) (*big.Int, numberFault) {
	s := strings.TrimSpace(raw)
	neg := strings.HasPrefix(s, "-")
	if neg || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" && frac == "" {
		return nil, numberInvalid
	}
	if strings.Contains(whole, ",") {
		for i, g := range strings.Split(whole, ",") {
			if g == "" || len(g) > 3 || (i > 0 && len(g) != 3) {
				return nil, numberInvalid
			}
		}
		whole = strings.ReplaceAll(whole, ",", "")
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return nil, numberInvalid
		}
	}
	if len(frac) > scale {
		if strings.TrimRight(frac[scale:], "0") != "" {
			return nil, numberTooExact
		}
		frac = frac[:scale]
	}
	v, ok := new(big.Int).SetString("0"+whole+frac+strings.Repeat("0", scale-len(frac)), 10)
	if !ok {
		return nil, numberInvalid
	}
	if neg {
		v.Neg(v)
	}
	return v, numberFine
}

func formatExactDecimal(v *big.Int, scale int) string {
	s := v.Text(10)
	sign := ""
	if v.Sign() < 0 {
		sign, s = "-", s[1:]
	}
	if scale == 0 {
		return sign + s
	}
	if len(s) <= scale {
		s = strings.Repeat("0", scale-len(s)+1) + s
	}
	return sign + s[:len(s)-scale] + "." + s[len(s)-scale:]
}

func exactDecimalFloat(v *big.Int, scale int) (float64, bool) {
	f, err := strconv.ParseFloat(formatExactDecimal(v, scale), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return math.NaN(), false
	}
	return f, true
}

// NumberInput builds an exact-decimal numeric input whose digits roll per
// position via motion.NumericText when stepping or horizontally scrubbing, and
// switches cleanly to a native TextInputBase when the user clicks or presses
// Enter to type directly. Invalid drafts remain editable with localized
// feedback until corrected, cancelled with Escape, or replaced by stepping.
func NumberInput(c *ui.Context, value *string, o NumberOptions) ui.Element {
	if value == nil {
		var empty string
		value = &empty
	}
	t := c.Theme()
	tok := theme.TokensFor(t)

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Disabled(o.Disabled).DimDisabled(false)
	rootHandle := handlepool.Local(c, root, "number-root")
	root.Bind(rootHandle)
	st := ui.Local(root, numberInputKey{}, func() numberInputState { return numberInputState{slotKey: new(numberSlotKey)} })
	if st.slotKey == nil {
		st.slotKey = new(numberSlotKey)
	}
	editorHandle := handlepool.Local(c, root, "number-editor")
	displayHandle := handlepool.Local(c, root, "number-display")

	ownerChanged := st.owner != value
	if ownerChanged {
		st.owner = value
		st.retireSession()
		st.hasRollV = false
		st.lastRollV = nil
		st.slotKey = new(numberSlotKey)
		st.syncLimits(o.Min, o.Max, o.Step)
		st.adoptHost(*value)
	} else if st.syncLimits(o.Min, o.Max, o.Step) || *value != st.shown {
		st.adoptHost(*value)
		st.retireSession()
	}

	if root.InView() {
		st.seenInView = true
	}
	disabled := o.Disabled || root.IsDisabled()
	unavailable := disabled || o.ReadOnly || c.WindowHidden()
	if unavailable {
		if st.editing || st.scrubbing {
			st.slotKey = new(numberSlotKey)
			st.retireSession()
			st.adoptHost(*value)
		}
	} else {
		st.lateUnavailable = false
	}
	if !unavailable && (st.scrubbing || st.editing) {
		// An overlay probe still paints when an enclosing route sets Hidden(true)
		// or a parent sets Disabled(true) after Children returns.
		probe := overlay.Owner(c, overlay.AnchorKey(root.ID())).AccessHidden(true)
		services := c.Services()
		probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			target := c.Resolve(*rootHandle)
			if !target.Valid() {
				return
			}
			inView := target.InView()
			if inView {
				st.seenInView = true
			}
			if target.IsDisabled() || (st.seenInView && !inView) || c.WindowHidden() {
				st.lateUnavailable = true
				st.slotKey = new(numberSlotKey)
				st.retireSession()
				services.Invalidate()
			}
		})
	}

	commit := func(v *big.Int, keepEditing bool) {
		clamped := st.clamp(v)
		formatted := formatExactDecimal(clamped, st.scale)
		changed := formatted != *value
		*value = formatted
		st.shown = formatted
		st.v = clamped
		st.fault = numberFine
		st.nowF, st.nowFinite = exactDecimalFloat(clamped, st.scale)
		st.draft = formatted
		if !keepEditing {
			st.editing = false
			st.hasEditOrigin = false
			st.editOrigin = ""
		}
		if changed && o.OnChange != nil {
			o.OnChange(formatted)
		}
	}

	isLiveAvailable := func() bool {
		return !unavailable && !st.lateUnavailable && !c.WindowHidden()
	}

	stepBy := func(mult int64, keepEditing bool) {
		if !isLiveAvailable() {
			return
		}
		base := new(big.Int)
		if st.v != nil {
			base.Set(st.v)
		}
		delta := new(big.Int).Mul(st.unit, big.NewInt(mult))
		base.Add(base, delta)
		commit(base, keepEditing)
	}

	jumpBound := func(bound *big.Int) {
		if !isLiveAvailable() || bound == nil {
			return
		}
		commit(bound, false)
	}

	enterEdit := func() {
		if !isLiveAvailable() {
			return
		}
		st.resetScrub()
		st.editing = true
		st.hasEditOrigin = true
		st.editOrigin = *value
		st.draft = st.canonical()
		st.pendingFocusEditor = true
		c.Invalidate()
	}

	cancelEdit := func(restoreDisplayFocus bool) {
		origin := st.canonical()
		if st.hasEditOrigin {
			origin = st.editOrigin
		}
		changed := *value != origin
		*value = origin
		st.adoptHost(origin)
		st.editing = false
		st.hasEditOrigin = false
		st.editOrigin = ""
		st.pendingFocusDisplay = restoreDisplayFocus && isLiveAvailable()
		if changed && o.OnChange != nil {
			o.OnChange(origin)
		}
	}

	finishEdit := func(restoreDisplayFocus bool) {
		if !isLiveAvailable() {
			st.retireSession()
			st.adoptHost(*value)
			return
		}
		trimmed := strings.TrimSpace(st.draft)
		if trimmed == "" {
			st.draft = st.canonical()
			st.fault = numberFine
			st.editing = false
			st.hasEditOrigin = false
			st.editOrigin = ""
			st.pendingFocusDisplay = restoreDisplayFocus
			return
		}
		v, f := parseExactDecimal(trimmed, st.scale)
		if f == numberFine {
			f = st.rangeFault(v)
			if (f == numberBelow || f == numberAbove) && o.ClampOnBlur {
				commit(v, false)
				st.pendingFocusDisplay = restoreDisplayFocus
				return
			}
		}
		if f != numberFine {
			st.fault = f
			return
		}
		commit(v, false)
		st.pendingFocusDisplay = restoreDisplayFocus
	}

	invalid := st.fault != numberFine
	showEditor := !disabled && !o.ReadOnly && (st.editing || invalid)

	frame := ui.Row(c).FillWidth().MinWidth(0).Height(o.Size.Height()).AlignItems(ui.Center).Gap(0).
		Disabled(o.Disabled).DimDisabled(false)
	tok.ApplyControl(frame).Radius(t.Radius)

	edge := tok.Border.Control
	switch o.Appearance {
	case InputFilled:
		frame.Background(tok.Surface.Base)
	case InputUnderlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	}
	if o.ReadOnly {
		frame.Background(ui.Transparent)
	}
	if invalid {
		edge = tok.Status.Danger.Mark
	}
	ink, hint := tok.Text.Primary, tok.Text.Muted
	if disabled {
		ink, hint, edge = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Border
		if !o.ReadOnly && o.Appearance != InputUnderlined {
			frame.Background(tok.Disabled.Surface)
		}
	}
	frame.BorderColor(edge)

	atMin := st.v != nil && st.min != nil && st.v.Cmp(st.min) <= 0
	atMax := st.v != nil && st.max != nil && st.v.Cmp(st.max) >= 0

	var primaryControl ui.Element
	root.Children(func() {
		frame.Children(func() {
			if o.Prefix != "" {
				c.Key("prefix")
				ui.Text(c, o.Prefix).FontSize(theme.FontBody).TextColor(hint).SingleLine().Shrink(0).
					PaddingStart(12).PaddingEnd(4).AccessHidden(true)
			}

			if showEditor {
				c.Key("editor")
				ed := ui.TextInputBase(c, &st.draft).Bind(editorHandle).
					Grow(1).MinWidth(0).Height(o.Size.Height()-2).
					Padding(0, 8, 0, 12).
					FontSize(theme.FontBody).FontFeatures("tnum").TextColor(ink).
					Label(o.Label).ReadOnly(o.ReadOnly).Invalid(invalid).FocusRing(false)
				if o.Prefix != "" {
					ed.PaddingStart(0)
				}
				if o.Suffix != "" {
					ed.PaddingEnd(4)
				}
				if st.pendingFocusEditor && !disabled && !o.ReadOnly {
					ed.Focus()
					st.pendingFocusEditor = false
				}
				if ed.Changed() {
					trimmed := strings.TrimSpace(st.draft)
					if trimmed == "" {
						st.fault = numberFine
					} else {
						v, f := parseExactDecimal(trimmed, st.scale)
						if f == numberFine {
							f = st.rangeFault(v)
						}
						st.fault = f
					}
				}
				ed.OnSubmit(func() { finishEdit(true) })
				ed.OnShortcut(0, ui.KeyEscape, func() { cancelEdit(true) })
				stepFromEdit := func(mult int64) {
					if !isLiveAvailable() {
						return
					}
					if trimmed := strings.TrimSpace(st.draft); trimmed != "" {
						if v, f := parseExactDecimal(trimmed, st.scale); f == numberFine && st.rangeFault(v) == numberFine {
							commit(v, true)
						}
					}
					stepBy(mult, true)
				}
				ed.OnShortcut(0, ui.KeyUp, func() { stepFromEdit(1) })
				ed.OnShortcut(0, ui.KeyDown, func() { stepFromEdit(-1) })
				ed.OnShortcut(ui.Shift, ui.KeyUp, func() { stepFromEdit(10) })
				ed.OnShortcut(ui.Shift, ui.KeyDown, func() { stepFromEdit(-10) })
				focused := ed.Focused()
				if st.wasEditorFocused && !focused && st.editing {
					finishEdit(false)
				}
				st.wasEditorFocused = focused
				primaryControl = ed
			} else {
				st.wasEditorFocused = false
				c.Key(st.slotKey)
				displayText := st.canonical()
				slot := ui.ButtonBase(c).Bind(displayHandle).
					Grow(1).MinWidth(0).Height(o.Size.Height()-2).
					Padding(0, 8, 0, 12).
					AlignItems(ui.Center).Justify(ui.Start).
					FocusRing(false).Disabled(disabled).DimDisabled(false).
					Role(ui.RoleTextField).ReadOnly(o.ReadOnly).Label(o.Label).Value(displayText)
				canExposeRange := st.nowFinite &&
					(st.min == nil || st.minFinite) &&
					(st.max == nil || st.maxFinite) &&
					(st.min != nil || st.max != nil)
				if canExposeRange {
					slot.Range(st.minF, st.maxF, st.nowF)
				}
				if o.Prefix != "" {
					slot.PaddingStart(0)
				}
				if o.Suffix != "" {
					slot.PaddingEnd(4)
				}
				if !disabled && !o.ReadOnly {
					if o.Scrub {
						slot.Cursor(ui.CursorResizeEW)
					} else {
						slot.Cursor(ui.CursorText)
					}
				}
				if st.pendingFocusDisplay && !disabled {
					slot.Focus()
					st.pendingFocusDisplay = false
				}
				slot.HandleInput(func(ev ui.InputEvent) bool {
					if !isLiveAvailable() {
						st.resetScrub()
						return false
					}
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button != 0 {
							return false
						}
						st.scrubbing = true
						st.scrubMoved = false
						st.scrubStartX = ev.X
						st.scrubBase = new(big.Int)
						if st.v != nil {
							st.scrubBase.Set(st.v)
						}
						return true
					case ui.InputPointerMove:
						if !st.scrubbing || !o.Scrub {
							return st.scrubbing
						}
						dx := ev.X - st.scrubStartX
						if !st.scrubMoved && math.Abs(float64(dx)) >= 4 {
							st.scrubMoved = true
						}
						if st.scrubMoved && st.scrubBase != nil {
							rawSteps := math.Round(float64(dx) / 8.0)
							if math.IsNaN(rawSteps) || math.IsInf(rawSteps, 0) {
								return true
							}
							if rawSteps > 1e9 {
								rawSteps = 1e9
							} else if rawSteps < -1e9 {
								rawSteps = -1e9
							}
							steps := int64(rawSteps)
							if ev.Mods&ui.Shift != 0 {
								steps *= 10
							}
							delta := new(big.Int).Mul(st.unit, big.NewInt(steps))
							next := new(big.Int).Add(st.scrubBase, delta)
							commit(next, false)
						}
						return true
					case ui.InputPointerUp:
						if !st.scrubbing {
							return false
						}
						moved := st.scrubMoved
						canceled := ev.Canceled
						st.resetScrub()
						if !moved && !canceled {
							enterEdit()
						}
						return true
					case ui.InputKeyDown:
						switch ev.Key {
						case ui.KeyUp:
							if ev.Mods&ui.Shift != 0 {
								stepBy(10, false)
							} else {
								stepBy(1, false)
							}
							return true
						case ui.KeyDown:
							if ev.Mods&ui.Shift != 0 {
								stepBy(-10, false)
							} else {
								stepBy(-1, false)
							}
							return true
						case ui.KeyPageUp:
							stepBy(10, false)
							return true
						case ui.KeyPageDown:
							stepBy(-10, false)
							return true
						case ui.KeyHome:
							if st.min != nil {
								jumpBound(st.min)
								return true
							}
						case ui.KeyEnd:
							if st.max != nil {
								jumpBound(st.max)
								return true
							}
						case ui.KeyEnter, ui.KeySpace:
							enterEdit()
							return true
						}
					}
					return false
				})
				slot.Children(func() {
					ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Clip().AccessHidden(true).Children(func() {
						rollVal := st.syncRollSeq()
						motion.NumericText(c, displayText, rollVal, motion.NumericOptions{
							Tempo:        motion.NumericCompact,
							ReduceMotion: o.ReduceMotion || disabled || o.ReadOnly,
						}).FontSize(theme.FontBody).TextColor(ink).SingleLine().AccessHidden(true)
					})
				})
				primaryControl = slot
			}

			if o.Suffix != "" {
				c.Key("suffix")
				ui.Text(c, o.Suffix).FontSize(theme.FontBody).TextColor(hint).SingleLine().Shrink(0).
					PaddingEnd(6).AccessHidden(true)
			}

			c.Key("steppers")
			btnSide := max(float32(22), o.Size.Height()-8)
			btnRadius := max(float32(0), t.Radius-2)
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).PaddingEnd(3).Children(func() {
				c.Key("decrease")
				button.IconButton(c, i18n.Text(c, "numberInputDecrease", nil), icons.Minus(), button.Style{
					Variant:      button.Quiet,
					Size:         o.Size,
					Disabled:     disabled || o.ReadOnly || atMin,
					ReduceMotion: o.ReduceMotion,
				}).Size(btnSide, btnSide).Radius(btnRadius).Border(0, ui.Transparent).
					OnClick(func() { stepBy(-1, false) })

				c.Key("increase")
				button.IconButton(c, i18n.Text(c, "numberInputIncrease", nil), icons.Plus(), button.Style{
					Variant:      button.Quiet,
					Size:         o.Size,
					Disabled:     disabled || o.ReadOnly || atMax,
					ReduceMotion: o.ReduceMotion,
				}).Size(btnSide, btnSide).Radius(btnRadius).Border(0, ui.Transparent).
					OnClick(func() { stepBy(1, false) })
			})
		})

		if !disabled && frame.FocusWithin() {
			tok.ApplyFocusRing(frame.ZIndex(1), invalid)
		}

		if msg := st.faultMessage(c); msg != "" {
			c.Key("error")
			errText := ui.Text(c, msg).FontSize(theme.FontCaption).LineHeight(1.5).TextColor(tok.Status.Danger.Text)
			if primaryControl.Valid() {
				primaryControl.ErrorMessage(errText)
			}
		}
	})
	return root
}
