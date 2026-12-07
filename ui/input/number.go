package input

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NumberOptions configures NumberInput, an exact-decimal numeric stepper that
// rolls changing digits via motion.NumericText while stepping or scrubbing and
// switches cleanly to a native TextInputBase during direct text editing.
// Min and Max may be empty. Step defaults to "1" and must be a positive decimal;
// non-empty Min and Max must be valid decimals with at most Step's decimal
// places (matching DecimalInput, invalid Step or bounds panic).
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

type numberMount struct {
	owner        *string
	unavailable  bool
	generation   uint64
	seenInView   bool
	lateDisabled bool
}

type numberInputState struct {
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

	editorKeys       *overlay.PreeditTracker
	editorGeneration uint64
	displayEvents    []ui.InputEvent

	rollSeq   float64
	lastRollV *big.Int
	hasRollV  bool

	scrubbing    bool
	scrubMoved   bool
	scrubStartX  float32
	scrubBase    *big.Int
	displaySlotW float32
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
	_, frac, _ := strings.Cut(strings.TrimSpace(step), ".")
	scale := len(frac)
	u, f := parseExactDecimal(step, scale)
	if f != numberFine || u == nil || u.Sign() <= 0 {
		panic("input: NumberInput step " + strconv.Quote(step) + " is not a positive decimal")
	}
	parseBound := func(raw string, fallback float64) (*big.Int, float64, bool) {
		if strings.TrimSpace(raw) == "" {
			return nil, fallback, false
		}
		v, bf := parseExactDecimal(raw, scale)
		if bf != numberFine || v == nil {
			panic("input: NumberInput bound " + strconv.Quote(raw) + " is not a decimal with at most the decimals of its step " + strconv.Quote(step))
		}
		fv, finite := exactDecimalFloat(v, scale)
		return v, fv, finite
	}
	minV, minF, minFinite := parseBound(lo, math.Inf(-1))
	maxV, maxF, maxFinite := parseBound(hi, math.Inf(1))
	if minV != nil && maxV != nil && minV.Cmp(maxV) > 0 {
		minV, maxV = maxV, minV
		minF, maxF = maxF, minF
		minFinite, maxFinite = maxFinite, minFinite
	}
	s.ready, s.lo, s.hi, s.step = true, lo, hi, step
	s.scale, s.unit = scale, u
	s.min, s.minF, s.minFinite = minV, minF, minFinite
	s.max, s.maxF, s.maxFinite = maxV, maxF, maxFinite
	return true
}

func (s *numberInputState) adoptHost(raw string) {
	s.retireSession()
	// Even another invalid value can leave an editor in the same slot.
	// Its pending submit, selection and draft belong to the previous value.
	s.editorGeneration++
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
// An interaction belongs to the value pointer last passed to NumberInput at
// this position and ends when a call supplies a different pointer. Relative
// steps read the bound string when applied. A caller assignment to the string
// supersedes an active draft or scrub.
func NumberInput(c *ui.Context, value *string, o NumberOptions) ui.Element {
	// Validation precedes the control visually. Its accessible error link is
	// set after building the active editor.
	root := ui.Column(c).Reverse().Justify(ui.End).FillWidth().MinWidth(0).Disabled(o.Disabled).DimDisabled(false)
	disabledWatch := paintutil.BindDisabledWatch(c, root)
	mount := ui.Local(root, numberInputKey{}, func() numberMount { return numberMount{} })
	inView := root.InView()
	mount.seenInView = mount.seenInView || inView
	disabled := root.IsDisabled()
	unavailable := disabled || mount.lateDisabled || o.ReadOnly || c.WindowHidden() || (mount.seenInView && !inView)
	if mount.owner != value || mount.unavailable != unavailable {
		// A binding can leave and return across build passes in one frame,
		// before MyGo releases the old control's pointer capture.
		mount.owner, mount.unavailable = value, unavailable
		mount.generation++
	}
	root.Children(func() {
		frame := ui.Row(c.Key("number-frame-" + strconv.FormatUint(mount.generation, 10))).FillWidth().MinWidth(0).
			Height(o.Size.Height()).AlignItems(ui.Center).Gap(0)
		frame.Draw(func(_ *ui.Painter, _ ui.Rect) {
			// Ancestors can set Disabled after building their children.
			disabledWatch.Sample(c, &mount.lateDisabled)
		})
		buildNumberFrame(c, frame, value, o, disabled, unavailable)
	})
	return root
}

func buildNumberFrame(c *ui.Context, frame ui.Element, value *string, o NumberOptions, disabled, unavailable bool) {
	tok := theme.TokensOf(c)
	st := ui.Local(frame, numberInputKey{}, func() numberInputState { return numberInputState{} })
	editorKeys := st.editorKeys
	st.editorKeys = nil
	if value == nil {
		value = new(string)
	}
	b := numberBinding{numberInputState: st, value: value, onChange: o.OnChange}
	if st.syncLimits(o.Min, o.Max, o.Step) || *value != st.shown {
		st.adoptHost(*value)
	}
	invalid := st.fault != numberFine
	showEditor := !disabled && !o.ReadOnly && (st.editing || invalid)

	borderless := o.Appearance == InputBorderless
	tok.ApplyControl(frame).Radius(tok.Radius.Control)

	focusWithin := !disabled && frame.FocusWithin()
	edge := tok.Border.Control
	filledQuiet := false
	switch o.Appearance {
	case InputFilled:
		frame.Background(filledInputSurface(tok))
		edge, filledQuiet = resolveFilledBorder(tok, edge, invalid, focusWithin, false, o.ReadOnly)
	case InputUnderlined:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0)
	case InputBorderless:
		frame.Background(ui.Transparent).Radius(0).BorderWidth(0)
	}
	if o.ReadOnly && !borderless {
		filledQuiet = false
		edge = tok.Disabled.Border
		if o.Appearance != InputUnderlined {
			frame.Background(tok.Disabled.Surface)
		} else {
			frame.Background(ui.Transparent)
		}
	}
	if invalid {
		edge = tok.Status.Danger.Mark
	}
	ink, hint := tok.Text.Primary, tok.Text.Muted
	if disabled {
		ink, hint, edge = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Border
		filledQuiet = false
		if o.Appearance != InputUnderlined && !borderless {
			frame.Background(tok.Disabled.Surface)
		}
	}
	if !borderless {
		frame.BorderColor(edge)
	}
	if filledQuiet && tok.Mode == theme.AppearanceBlack {
		paintFilledBottomRule(frame, tok.Border.Control, tok.Radius.Control)
	}

	innerH := o.Size.Height() - 2
	if borderless {
		innerH = o.Size.Height()
	}
	fontSize := tok.Typography.Body
	if o.Size == button.Compact || o.Size == button.Mini {
		fontSize = tok.Typography.Caption
	}

	var primaryControl ui.Element
	frame.Children(func() {
		if o.Prefix != "" {
			c.Key("prefix")
			ui.Text(c, o.Prefix).FontSize(fontSize).TextColor(hint).SingleLine().Shrink(0).
				PaddingStart(12).PaddingEnd(4).AccessHidden(true)
		}

		if showEditor {
			c.Key("number-editor-" + strconv.FormatUint(st.editorGeneration, 10))
			editW := st.displaySlotW
			if editW <= 0 {
				tw, _ := c.MeasureText(0, ui.Span{Text: st.draft, Font: c.Theme().Font, Size: fontSize, Features: "tnum"})
				editW = max(float32(56), min(float32(120), float32(math.Ceil(float64(tw)))+24))
			}
			ed := ui.TextInputBase(c, &st.draft).
				Width(editW).Grow(1).MinWidth(0).Height(innerH).
				Padding(0, 8, 0, 12).
				FontSize(fontSize).FontFeatures("tnum").TextColor(ink).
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
			changed, focused := ed.Changed(), ed.Focused()
			if !unavailable && !st.editing && (changed || focused) {
				st.editing = true
				st.hasEditOrigin = true
				st.editOrigin = *value
			}
			if changed {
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
			if !unavailable {
				keys := overlay.TrackPreedit(ed)
				ed.OnTextKey(func(k ui.TextKey) bool { return k.Key == ui.KeyEnter && keys.Composing(k) }).
					OnSubmit(func() { b.finishEdit(true, o.ClampOnBlur) })
				if keys.Shortcut(ed, 0, ui.KeyEscape) {
					frame.SetChanged().OnChange(b.cancelEdit)
				}
				if focused {
					st.editorKeys = keys
					editorKeys = keys
				}
				if st.wasEditorFocused && !focused && st.editing {
					ed.SetChanged().OnChange(func() { b.finishEdit(false, o.ClampOnBlur) })
				}
			}
			st.wasEditorFocused = focused
			primaryControl = ed
		} else {
			st.wasEditorFocused = false
			c.Key("display")
			displayText := st.canonical()
			slot := ui.ButtonBase(c).
				Grow(1).MinWidth(0).Height(innerH).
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
			if !unavailable {
				slot.HandleInput(st.collectDisplayInput)
			}
			slot.Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Clip().AccessHidden(true).Children(func() {
					rollVal := st.syncRollSeq()
					motion.NumericText(c, displayText, rollVal, motion.NumericOptions{
						Tempo:        motion.NumericCompact,
						ReduceMotion: o.ReduceMotion || disabled || o.ReadOnly,
					}).FontSize(fontSize).TextColor(ink).SingleLine().AccessHidden(true)
				})
			})
			if slotW := slot.Bounds().W; slotW > 0 {
				st.displaySlotW = slotW
			}
			primaryControl = slot
		}

		if o.Suffix != "" {
			c.Key("suffix")
			ui.Text(c, o.Suffix).FontSize(fontSize).TextColor(hint).SingleLine().Shrink(0).
				PaddingEnd(6).AccessHidden(true)
		}

		c.Key("steppers")
		btnSide := max(float32(22), o.Size.Height()-8)
		stepperPadEnd := float32(3)
		if o.Size.Height() < theme.ControlHeightSmall {
			btnSide = max(float32(16), o.Size.Height()-4)
			stepperPadEnd = 2
		}
		btnRadius := theme.NestedRadius(tok.Radius.Control, 2)
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2).PaddingEnd(stepperPadEnd).Children(func() {
			stepper := func(key, label string, icon *ui.SVG, direction int64) {
				limited := st.atLimit(direction)
				if limited {
					key += "-disabled"
				}
				c.Key(key)
				btn := button.IconButton(c, i18n.Text(c, label, nil), icon, button.Style{
					Variant:      button.Quiet,
					Size:         o.Size,
					Disabled:     disabled || o.ReadOnly || limited,
					ReduceMotion: o.ReduceMotion,
				}).Size(btnSide, btnSide).Radius(btnRadius).Border(0, ui.Transparent)
				if !unavailable {
					btn.OnClick(func() { b.stepButton(direction) })
				}
			}
			stepper("decrease", "numberInputDecrease", icons.Minus(), -1)
			stepper("increase", "numberInputIncrease", icons.Plus(), 1)
		})
	})

	if !disabled && !borderless && frame.FocusWithin() {
		if o.Appearance == InputUnderlined {
			paintUnderlinedFocus(frame.ZIndex(1), tok, invalid)
		} else {
			tok.ApplyFocusRing(frame.ZIndex(1), invalid)
		}
	}

	if msg := st.faultMessage(c); msg != "" {
		c.Key("error")
		errText := ui.Text(c, msg).FontSize(tok.Typography.Caption).LineHeight(1.5).TextColor(tok.Status.Danger.Text)
		if primaryControl.Valid() {
			primaryControl.ErrorMessage(errText)
		}
	}

	// After the editor loses focus, drain only keys it observed. Arrows
	// pressed on the step buttons remain available to the host.
	if !unavailable && editorKeys != nil {
		bindStep := func(mods ui.Modifiers, key ui.Key, steps int64) {
			if (st.wasEditorFocused || editorKeys.PendingShortcut(mods, key)) && editorKeys.Shortcut(frame, mods, key) {
				frame.SetChanged().OnChange(func() { b.stepFromEditor(steps, showEditor) })
			}
		}
		bindStep(0, ui.KeyUp, 1)
		bindStep(0, ui.KeyDown, -1)
		bindStep(ui.Shift, ui.KeyUp, 10)
		bindStep(ui.Shift, ui.KeyDown, -10)
	}
	if events := st.displayEvents; len(events) > 0 {
		st.displayEvents = nil
		frame.SetChanged().OnChange(func() {
			for _, ev := range events {
				b.applyDisplayInput(ev, o.Scrub)
			}
		})
	}
}
