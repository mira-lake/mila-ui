package table

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ValueBarTone selects the low-contrast semantic surface tone of a ValueBarCell bar.
type ValueBarTone uint8

const (
	// ValueBarNeutral uses a quiet neutral tonal fill in the bar lane beside the readout.
	ValueBarNeutral ValueBarTone = iota
	// ValueBarAccent uses the subtle theme accent tint in the bar lane beside the readout.
	ValueBarAccent
	// ValueBarBrand uses the restrained Mila clay tint in the bar lane beside the readout.
	ValueBarBrand
	// ValueBarSuccess uses the subtle semantic success tint in the bar lane beside the readout.
	ValueBarSuccess
	// ValueBarWarning uses the subtle semantic warning tint in the bar lane beside the readout.
	ValueBarWarning
	// ValueBarDanger uses the subtle semantic danger tint in the bar lane beside the readout.
	ValueBarDanger
)

// ValueBarAnchor selects which horizontal edge of the bar lane a value bar grows from.
// Both values follow the active layout direction (LTR or RTL).
type ValueBarAnchor uint8

const (
	// ValueBarEnd anchors the bar to the trailing edge of the bar lane next to
	// the right-aligned readout column and grows toward the leading edge.
	ValueBarEnd ValueBarAnchor = iota
	// ValueBarStart anchors the bar to the leading edge of the bar lane and
	// grows toward the trailing readout column.
	ValueBarStart
)

// ValueBarOptions configures one numeric bar cell inside a Table.
// Callers pass the numeric value positionally to ValueBarCell, along with the
// column's shared Scale (maximum positive value across the column) and the
// formatted readout Text.
//
// Known zero values render Text cleanly without a bar or baseline hairline.
// Unknown values (Unknown == true, nonfinite, or negative value) render
// UnknownText (default "—") in muted ink without a bar. Reduced motion is
// inherited from theme.WithReducedMotion, motion.Adopt, and system preferences.
type ValueBarOptions struct {
	// Scale reads the shared positive maximum for all rows in this metric column.
	// When Scale is nil, nonfinite, or <= 0, positive values draw no bar width
	// while still rendering their formatted text. Values above Scale use the
	// maximum bar width and retain their original readout.
	Scale prop.Float64
	// Text reads the caller-formatted exact readout, rendered with tabular
	// numerals aligned to the column's trailing edge. Assistive technology
	// always receives Text (plus Unit) from the first frame even while visual
	// count-up animation is in progress.
	Text prop.Text
	// FormatValue optionally formats an intermediate nonnegative value during
	// the entrance count-up (for example func(v float64) string { return fmt.Sprintf("%.1f%%", v*100) }).
	// When nil, ValueBarCell animates Text only when Text contains a single
	// unambiguous decimal span whose magnitude matches value; otherwise Text
	// is displayed verbatim throughout the entrance.
	FormatValue func(value float64) string
	// Unit optionally reads a muted unit suffix placed beside Text (for example
	// "h" or "M"). Omit Unit when the unit is already included in Text.
	Unit prop.Text
	// Unknown marks an unavailable observation explicitly so it stays distinct
	// from a measured zero value.
	Unknown prop.Bool
	// UnknownText replaces the default em-dash ("—") shown for unknown values.
	UnknownText prop.Text
	// Tone chooses the low-contrast bar fill family. Zero is ValueBarNeutral.
	Tone ValueBarTone
	// Anchor chooses whether the bar grows from the trailing edge of the bar lane
	// beside the readout (ValueBarEnd, default) or from the leading edge (ValueBarStart).
	Anchor ValueBarAnchor
	// RowIndex optionally staggers the one-shot entrance delay (capped at 8
	// rows) so opening a table reveals column bars smoothly from top to bottom.
	// Negative values disable stagger delay.
	RowIndex int
	// EntranceKey optionally identifies an entrance generation. Changing it
	// on a cell with motion enabled replays the bar sweep and count-up (for
	// example after a dataset swap) without moving rows or alignment.
	EntranceKey prop.Text
	// EntranceDuration optionally overrides the one-shot entrance duration.
	// Nonpositive values use the default (2100ms).
	EntranceDuration time.Duration
	// EntranceStagger optionally overrides the per-row entrance stagger delay
	// (capped at 8 rows). Zero uses the default (200ms); negative values disable
	// stagger so all rows animate together.
	EntranceStagger time.Duration
	// MinHeight sets the minimum cell content height in DIPs. Nonpositive or
	// nonfinite values default to 26 DIPs.
	MinHeight float32
}

const valueBarUpdateDuration = 260 * time.Millisecond

var (
	valueBarUpdateAnim = ui.Animation{Duration: valueBarUpdateDuration, Ease: tablecore.ValueBarEase}
)

// ValueBarScale returns the largest finite nonnegative value across n rows for
// a shared metric column scale, skipping unknown, nonfinite, or negative
// observations. It returns 0 when no positive observation exists.
func ValueBarScale(n int, at func(i int) (value float64, known bool)) float64 {
	return tablecore.ValueBarScale(n, at)
}

// ValueBarCell renders a dedicated leading horizontal value bar paired with a
// trailing right-aligned tabular numeric readout column inside a Table cell.
//
// Inside a Table, cells in the same column share a stable readout column width
// sized to the column's widest reading so bars align on one baseline without
// row-to-row jitter. As a column narrows, the bar lane shrinks first and
// collapses cleanly to zero before the readout truncates. On initial appearance
// (or when EntranceKey changes), rows keep fixed geometry while a pure-paint
// entrance sweeps each horizontal bar from its anchor edge and counts up
// compatible tabular numeric readouts in lockstep with zero node churn or
// remeasurement; once settled it requests no further frames. Inside a Table,
// cells share one table-scoped clock so virtualized scrolling and keyed row
// reorders preserve the settled generation without replaying entrance motion;
// outside a Table, the clock belongs to the cell host. Assistive technology
// receives exact Text and Unit from the first frame, and readout ink keeps full
// semantic token contrast throughout. Caller Draw and DrawOver slots on the
// returned root element are never overwritten.
func ValueBarCell[V ui.FloatValue](value V, o ValueBarOptions) ui.Element {
	readVal, valDyn, initVal := floatSource(value)
	return mountValueBarCell(readVal, valDyn, initVal, o)
}

func mountValueBarCell(readVal func() float64, valDyn bool, initVal float64, o ValueBarOptions) ui.Element {
	c := ui.Current()

	clock, colTrack, shared := activeTableScope(c)
	if clock == nil {
		clock = &tableEntranceClock{}
	}
	cellState := &tablecore.EntranceCellState{}
	ratioState := &tablecore.ValueBarRatioState{}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	cellReduced := motion.Reduced()
	readWinRed, readCellRed, peekWinRed, peekCellRed := resolveEntranceReduced(clock, shared, cellReduced)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Stretch),
	)

	rtlReader := mount.WatchRTL(c, root)
	paintutil.RepaintOnWindowState(root)
	tokens := paintutil.ObserveTheme(root)
	disProbe := paintutil.DisabledProbe(root)
	disNow := func() bool {
		return disProbe.Valid() && paintutil.DisabledNow(root, disProbe)
	}

	resolvePlan := func(val, scale float64, unknown bool, unkText string, rtl bool) tablecore.ValueBarPlan {
		return tablecore.ResolveValueBar(tablecore.ValueBarInput{
			Value:       val,
			Scale:       scale,
			Unknown:     unknown,
			UnknownText: unkText,
			AnchorEnd:   o.Anchor == ValueBarEnd,
			MinHeight:   o.MinHeight,
			RTL:         rtl,
		})
	}

	var (
		cachedTplValid bool
		cachedTplText  string
		cachedTplBits  uint64
		cachedTpl      tablecore.NumberTemplate
		cachedTplOK    bool
	)
	ensureTemplate := func(val float64, text string) bool {
		bits := canonicalFloat64Bits(val)
		if !cachedTplValid || cachedTplText != text || cachedTplBits != bits {
			cachedTpl, cachedTplOK = tablecore.ParseValueBarNumberTemplate(text, val)
			cachedTplText = text
			cachedTplBits = bits
			cachedTplValid = true
		}
		return cachedTplOK
	}
	canAnimateTextFor := func(val float64, text string, plan tablecore.ValueBarPlan, entP float32) bool {
		if plan.IsUnknown || plan.IsZero || entP >= 1 {
			return false
		}
		if o.FormatValue != nil {
			return true
		}
		return ensureTemplate(val, text)
	}
	formatEntranceTextFor := func(val float64, text string, plan tablecore.ValueBarPlan, entP float32) (string, bool) {
		if !canAnimateTextFor(val, text, plan, entP) {
			return text, false
		}
		if o.FormatValue != nil {
			return tablecore.FormatValueBarEntranceText(text, val, entP, o.FormatValue)
		}
		return cachedTpl.Format(text, val, entP), true
	}

	curVal := initVal
	curScale := peekFloat64(o.Scale)
	curText := readers.PeekText(o.Text)
	curUnit := readers.PeekText(o.Unit)
	curUnknown := readers.PeekBool(o.Unknown)
	curUnkText := readers.PeekText(o.UnknownText)
	curKey := readers.PeekText(o.EntranceKey)
	curRTL := rtlReader.Peek()
	curPlan := resolvePlan(curVal, curScale, curUnknown, curUnkText, curRTL)
	curWinInst := peekWinRed() || winHidden.Peek() || !winActive.Peek() || c.Instant()
	curCellInst := (!curWinInst && peekCellRed())

	makeMeasureKey := func(env valueBarMeasureEnv, plan tablecore.ValueBarPlan, val, scale float64, text, unit string) readoutMeasureKey {
		if plan.IsUnknown {
			return readoutMeasureKey{
				env:       env,
				isUnknown: true,
				unkText:   plan.UnknownText,
			}
		}
		var projScaleBits uint64
		if scale > val {
			projScaleBits = canonicalFloat64Bits(scale)
		}
		return readoutMeasureKey{
			env:       env,
			isZero:    plan.IsZero,
			text:      text,
			unit:      unit,
			valBits:   canonicalFloat64Bits(val),
			scaleBits: projScaleBits,
		}
	}

	initTok := tokens.Peek()
	fontGen := ui.NewSignal(valueBarTextGeneration(c)).OwnedWrite()
	initEnv := sampleValueBarMeasureEnv(initTok, ui.Untrack(c.Locale), ui.Untrack(c.Zoom), fontGen.Peek())
	lastMeasureKey := makeMeasureKey(initEnv, curPlan, curVal, curScale, curText, curUnit)
	curReadoutW := measureValueBarReadoutWidth(c, initEnv, curPlan, curVal, curScale, curText, curUnit)

	var widthSlot valueBarWidthSlot
	var localReadoutW *ui.Signal[float32]
	var readReadoutW func() float32
	var peekReadoutW func() float32
	if colTrack != nil {
		colTrack.update(&widthSlot, curReadoutW, curScale, curPlan.IsUnknown, initEnv)
		readReadoutW = colTrack.sig.Get
		peekReadoutW = colTrack.sig.Peek
	} else {
		localReadoutW = ui.NewSignal(curReadoutW).OwnedWrite()
		readReadoutW = localReadoutW.Get
		peekReadoutW = localReadoutW.Peek
	}

	var origin entranceOrigin
	initEntP := origin.init(
		c, clock, shared, cellState,
		o.RowIndex, curKey, o.EntranceDuration, o.EntranceStagger,
		curCellInst, curWinInst,
	)

	_, initTarget := ratioState.Step(
		curPlan.HasPositiveBar, curPlan.TargetRatio, initEntP,
		curKey, curWinInst || curCellInst, false,
	)
	ratioAnim := ui.NewAnimated(initTarget, valueBarUpdateAnim)

	initTextAnim := canAnimateTextFor(curVal, curText, curPlan, initEntP)
	initNativeOp := float32(1)
	if initTextAnim && !curWinInst && !curCellInst {
		initNativeOp = 0
	}
	nativeTextOpacity := ui.NewAnimated(initNativeOp, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
	var opacityGen uint64

	// Cells that can never animate a bar or entrance skip InView subscription so
	// Frame 1 finishes completely idle with zero follow-up frames.
	canRatioChange := valDyn || (o.Scale != nil && !curPlan.IsUnknown && !curPlan.IsZero)
	canTextChange := o.Text != nil && !curPlan.IsUnknown && !curPlan.IsZero
	staticIdle := !valDyn && o.EntranceKey == nil && o.Unknown == nil &&
		(curPlan.IsUnknown || curPlan.IsZero ||
			(!canRatioChange && (curWinInst || curCellInst || initEntP >= 1 || (!curPlan.HasPositiveBar && !initTextAnim && !canTextChange))))

	alive := true
	var gate *overlay.AvailabilityGate
	if !staticIdle {
		gate = overlay.TrackAvailability(root, nil, nil)
	}
	peekAvailability := func() overlay.Availability {
		if gate != nil {
			return gate.Peek()
		}
		return overlay.Availability{Hidden: winHidden.Peek(), Inactive: !winActive.Peek()}
	}
	canRepaint := func() bool {
		if !alive {
			return false
		}
		a := peekAvailability()
		return a.InView && !a.Hidden && !a.Inactive && !a.Disabled && !disNow()
	}

	var barCanvas ui.Element
	var textSlot ui.Element
	var textOverlay ui.Element
	var cancelStagger func()
	var cancelPace func()
	var ratioStopPosted bool

	stopTimers := func() {
		if cancelStagger != nil {
			cancelStagger()
			cancelStagger = nil
		}
		if cancelPace != nil {
			cancelPace()
			cancelPace = nil
		}
	}

	ui.OnCleanup(func() {
		alive = false
		stopTimers()
		if colTrack != nil {
			colTrack.remove(c, &widthSlot)
		}
	})

	setNativeOpacity := func(op float32) {
		opacityGen++
		if nativeTextOpacity.Peek() == op {
			return
		}
		nativeTextOpacity.Jump(op)
		if textOverlay.Valid() {
			textOverlay.Repaint()
		}
	}

	sampleLiveEntrance := func(now time.Time, disabled, fromDraw bool) (float32, time.Duration) {
		a := peekAvailability()
		winInst := peekWinRed() || a.Hidden || a.Inactive || c.Instant()
		// An initially hidden cell can still enter on its first paint.
		offscreen := !fromDraw && gate != nil && !a.Unpainted && !a.InView
		cellInst := (!winInst && peekCellRed()) || disabled || offscreen
		return origin.sample(
			clock, shared, cellState, now,
			o.RowIndex, curKey, o.EntranceDuration, o.EntranceStagger,
			cellInst, winInst,
		)
	}

	root.Style(s.MinHeight(curPlan.MinHeight))

	repaintVisuals := func() {
		if barCanvas.Valid() {
			barCanvas.Repaint()
		}
		if textOverlay.Valid() {
			textOverlay.Repaint()
		}
	}

	scheduleStagger := func(delay time.Duration) {
		if !alive || delay <= 0 {
			return
		}
		stopTimers()
		cancelStagger = c.After(delay, func() {
			cancelStagger = nil
			if canRepaint() {
				repaintVisuals()
			}
		})
	}

	requestPacedFrame := func(p *ui.Painter) {
		if !alive || p == nil {
			return
		}
		fps := interactivePace.Peek().EffectiveFPS(p.Accelerated())
		if fps <= 0 {
			p.AnimationFrame()
			return
		}
		if cancelPace != nil {
			return
		}
		interval := motion.FrameTimerDelay(fps)
		cancelPace = c.After(interval, func() {
			cancelPace = nil
			if canRepaint() {
				repaintVisuals()
			}
		})
	}

	root.Children(func() {
		// Keep a single full-bleed flow container anchored at (0, 0) inside root
		// so realizing an offscreen cell during InView observation never moves a
		// direct child of root and never marks an enclosing ScrollView to repaint.
		content := ui.Row().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Align(s.Center),
		)
		watchValueBarFont(c, content, fontGen)
		content.Children(func() {
			// Dedicated leading bar lane occupying all remaining width beside the
			// trailing readout column (never clobbers root.Draw / root.DrawOver).
			barCanvas = ui.Box().
				Style(
					s.Grow(1),
					s.Shrink(1),
					s.Basis(0),
					s.MinWidth(0),
					s.AlignSelf(s.Stretch),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)

			barCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if !alive {
					return
				}
				// When a narrow column collapses the bar lane to zero width, skip
				// bar painting without canceling the readout's own entrance timers.
				if r.W <= 0 || r.H <= 0 {
					return
				}
				active := paintutil.PaintActive(c, r, p.Visible())
				paintDis := p.Disabled()
				if !active {
					stopTimers()
					return
				}
				drawnRatio := ratioAnim.Peek()
				dis := paintDis
				if dis {
					stopTimers()
					drawnRatio = curPlan.TargetRatio
					if !ui.Untrack(ratioAnim.Settled) && !ratioStopPosted {
						ratioStopPosted = true
						c.Post(func() {
							ratioStopPosted = false
							if alive && disNow() && !ui.Untrack(ratioAnim.Settled) {
								paintutil.Snap(ratioAnim, curPlan.TargetRatio)
							}
						})
					}
				}
				entP, delay := sampleLiveEntrance(p.Now(), paintDis, true)
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				fill := paintutil.Color(p.Theme(), valueBarColors(*tok, o.Tone))

				gap := float32(0)
				if peekReadoutW() > 0 {
					gap = theme.SpaceTight
				}
				if track, trackOK := tablecore.ResolveValueBarTrack(
					tablecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H},
					gap, curRTL,
				); trackOK {
					if bar, ok := tablecore.ResolveValueBarRect(
						track, curPlan, drawnRatio, entP, tok.Radius.Control,
					); ok {
						p.Fill(ui.Rect{X: bar.Rect.X, Y: bar.Rect.Y, W: bar.Rect.W, H: bar.Rect.H}, fill, bar.Radius)
					}
				}

				if entP < 1 && curPlan.HasPositiveBar {
					if delay > 0 {
						scheduleStagger(delay)
					} else {
						requestPacedFrame(p)
					}
				}
			})

			// Dedicated trailing readout column sized to the column's widest reading.
			// Shrinks only after barCanvas collapses to zero width.
			readoutCol := ui.Row().Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Overflow(s.Clip),
				s.Grow(0),
				s.Shrink(1),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Gap(theme.SpaceMicro),
				s.Basis(func() s.Length {
					w := readReadoutW()
					if !(w > 0) {
						return s.Auto
					}
					return s.Px(w)
				}),
			)

			readoutCol.Children(func() {
				// Text slot + optional pure-paint count-up overlay.
				ui.Show(func() bool {
					return resolvePlan(readVal(), readFloat64(o.Scale), prop.ReadBool(o.Unknown), prop.ReadText(o.UnknownText), rtlReader.Get()).IsUnknown
				}, func() {
					ui.Text(func() string {
						return resolvePlan(readVal(), readFloat64(o.Scale), prop.ReadBool(o.Unknown), prop.ReadText(o.UnknownText), rtlReader.Get()).UnknownText
					}).Style(
						paintutil.MutedBody(tokens),
						s.FontWeight(s.Regular),
						s.FontFeatures("tnum"),
						s.TextAlign(s.End),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.MinWidth(0),
					)
				}, func() {
					textSlot = ui.Box().Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.Align(s.Center),
						s.Justify(s.End),
					)
					textSlot.Children(func() {
						// Native settled text always remains in layout & accessibility
						// so exact Text is read from frame 0 and Unit never shifts.
						ui.Text(func() string {
							return prop.ReadText(o.Text)
						}).Style(
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								plan := resolvePlan(readVal(), readFloat64(o.Scale), prop.ReadBool(o.Unknown), prop.ReadText(o.UnknownText), rtlReader.Get())
								col := tok.Text.Primary
								weight := s.Medium
								if plan.IsZero {
									col = tok.Text.Secondary
									weight = s.Regular
								}
								return s.Of(
									s.FontSize(tok.Typography.Body),
									s.FontWeight(weight),
									s.FontFeatures("tnum"),
									s.TextColor(col),
									s.TextAlign(s.End),
									s.SingleLine(true),
									s.Ellipsis("…"),
								)
							}),
							ui.LiveOpacity(nativeTextOpacity),
						)

						// Pure-paint intermediate count-up text overlay (Made==0, Measured==0).
						textOverlay = ui.Box().
							Style(paintutil.CanvasStyle).
							PassThrough(true).
							IgnoreInput(true).
							AccessHidden(true).
							DimDisabled(false)

						type rtlShapeKey struct {
							font    string
							size    float32
							weight  s.Weight
							textGen uint64
						}
						type textShapeKey struct {
							text    string
							font    string
							size    float32
							weight  s.Weight
							width   float32
							color   s.Color
							rtl     bool
							hasSys  bool
							textGen uint64
						}
						var (
							cachedRTLKey  rtlShapeKey
							cachedRTLLay  *ui.TextLayout
							cachedTextKey textShapeKey
							cachedTextLay *ui.TextLayout
						)
						ui.OnCleanup(func() {
							cachedRTLLay = nil
							cachedTextLay = nil
						})

						textOverlay.Draw(func(p *ui.Painter, r ui.Rect) {
							if !alive {
								return
							}
							active := paintutil.PaintActive(c, r, p.Visible())
							paintDis := p.Disabled()
							if !active {
								return
							}
							entP, delay := sampleLiveEntrance(p.Now(), paintDis, true)
							displayText, animates := formatEntranceTextFor(curVal, curText, curPlan, entP)
							if !animates {
								if nativeTextOpacity.Peek() != 1 {
									// Paint curText on this handoff frame so native
									// opacity=0 never flashes blank while Post restores it.
									displayText = curText
									if !paintDis {
										gen := opacityGen
										c.Post(func() {
											if alive && opacityGen == gen {
												setNativeOpacity(1)
											}
										})
									}
								} else {
									return
								}
							} else if nativeTextOpacity.Peek() != 0 {
								gen := opacityGen
								c.Post(func() {
									if alive && opacityGen == gen {
										setNativeOpacity(0)
									}
								})
							}

							tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
							valCol := paintutil.Color(p.Theme(), tok.Text.Primary)
							weight := s.Medium
							if curPlan.IsZero {
								valCol = paintutil.Color(p.Theme(), tok.Text.Secondary)
								weight = s.Regular
							}
							font := ""
							if tok.Native != nil && tok.Native.Font != "" {
								font = tok.Native.Font
							} else if th := p.Theme(); th != nil && th.Font != "" {
								font = th.Font
							}
							maxW := max(r.W, 0)
							sys := c.TextSystem()
							var textGen uint64
							if sys != nil {
								textGen = sys.Generation() + sys.FontGeneration()
							}
							shapeKey := textShapeKey{
								text:    displayText,
								font:    font,
								size:    tok.Typography.Body,
								weight:  weight,
								width:   maxW,
								color:   valCol,
								rtl:     curRTL,
								hasSys:  sys != nil,
								textGen: textGen,
							}
							if cachedTextLay == nil || cachedTextKey != shapeKey {
								buildAttrs := func() s.Attr {
									a := s.Of(
										s.FontSize(tok.Typography.Body),
										s.FontWeight(weight),
										s.FontFeatures("tnum"),
										s.TextColor(valCol),
										s.SingleLine(true),
										s.Ellipsis("…"),
									)
									if font != "" {
										a = s.Of(s.Font(font), a)
									}
									return a
								}
								if curRTL {
									if sys != nil {
										key := rtlShapeKey{font: font, size: tok.Typography.Body, weight: weight, textGen: textGen}
										if cachedRTLLay == nil || cachedRTLKey != key {
											// Cache a template Params carrying Style, RTL: true, and Align: text.Left
											// per (font, size, weight) so every frame shapes once in the window's
											// TextSystem with single-line RTL ellipsis matching native ui.Text.
											cachedRTLLay = ui.ShapeRichTextWith(nil, buildAttrs(), ui.TextShape{Align: s.End, RTL: true})
											cachedRTLKey = key
										}
										params := cachedRTLLay.Params
										params.Text = displayText
										params.Width = max(maxW, 0.01)
										params.MaxLines = 1
										params.Ellipsis = "…"
										params.KeepSpaces = false
										cachedTextLay = sys.Layout(params)
									} else {
										cachedTextLay = ui.ShapeRichTextWith([]ui.Span{{Text: displayText}}, buildAttrs(), ui.TextShape{Width: 0, Align: s.End, RTL: true})
									}
								} else {
									cachedTextLay = c.ShapeText(displayText, buildAttrs(), maxW)
								}
								cachedTextKey = shapeKey
							}
							lay := cachedTextLay
							tx := r.X
							if !curRTL {
								tx = r.X + r.W - lay.Width
							}
							ty := r.Y + (r.H-lay.Height)/2
							p.Clip(r, 0, func() {
								p.Text(lay, tx, ty, valCol)
							})

							if entP < 1 {
								if delay > 0 {
									scheduleStagger(delay)
								} else {
									requestPacedFrame(p)
								}
							}
						})
					})

					if o.Unit != nil {
						ui.Show(func() bool {
							_ = winHidden.Get()
							return o.Unit() != ""
						}, func() {
							ui.Text(o.Unit).Style(s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								plan := resolvePlan(readVal(), readFloat64(o.Scale), prop.ReadBool(o.Unknown), prop.ReadText(o.UnknownText), rtlReader.Get())
								col := tok.Text.Tertiary
								if plan.IsZero {
									col = tok.Text.Muted
								}
								return s.Of(
									s.FontSize(tok.Typography.Body),
									s.FontWeight(s.Regular),
									s.FontFeatures("tnum"),
									s.TextColor(col),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.MinWidth(0),
									s.Shrink(1000),
								)
							}))
						})
					}
				})
			})
		})
	})

	// Repaint barCanvas on pure-paint ratioAnim frames (Made==0, Measured==0),
	// and stop immediately outside Draw if an ancestor disabled root before paint.
	ui.Watch(ratioAnim.Get, func(_, _ float32) {
		if disNow() {
			stopTimers()
			if !ui.Untrack(ratioAnim.Settled) {
				paintutil.Snap(ratioAnim, curPlan.TargetRatio)
			}
			_, _ = sampleLiveEntrance(c.Now(), true, false)
			if barCanvas.Valid() {
				barCanvas.Repaint()
			}
			return
		}
		if barCanvas.Valid() {
			barCanvas.Repaint()
		}
	})

	type cellSnap struct {
		valBits   uint64
		scaleBits uint64
		text      string
		unit      string
		unknown   bool
		unkText   string
		key       string
		tokStamp  uint64
		env       valueBarMeasureEnv
		rtl       bool
		winRed    bool
		cellRed   bool
		winHidden bool
		winActive bool
		inView    bool
		offscreen bool
	}

	prevKey := curKey
	mounting := true
	readers.WatchAny(func() any {
		val := readVal()
		scale := readFloat64(o.Scale)
		var a overlay.Availability
		if gate != nil {
			a = gate.Get()
		} else {
			a.Hidden, a.Inactive = winHidden.Get(), !winActive.Get()
		}
		tok := tokens.Get()
		return cellSnap{
			valBits:   canonicalFloat64Bits(val),
			scaleBits: canonicalFloat64Bits(scale),
			text:      prop.ReadText(o.Text),
			unit:      prop.ReadText(o.Unit),
			unknown:   prop.ReadBool(o.Unknown),
			unkText:   prop.ReadText(o.UnknownText),
			key:       prop.ReadText(o.EntranceKey),
			tokStamp:  paintutil.TokenStamp(tok),
			env:       sampleValueBarMeasureEnv(tok, c.Locale(), c.Zoom(), fontGen.Get()),
			rtl:       rtlReader.Get(),
			winRed:    readWinRed(),
			cellRed:   readCellRed(),
			winHidden: a.Hidden,
			winActive: !a.Inactive,
			inView:    a.InView,
			offscreen: !a.InView && !a.Unpainted && gate != nil,
		}
	}, func(rawNext, rawPrev any) {
		next := rawNext.(cellSnap)
		var prev cellSnap
		if rawPrev != nil {
			prev = rawPrev.(cellSnap)
		}
		curVal = math.Float64frombits(next.valBits)
		curScale = math.Float64frombits(next.scaleBits)
		curText = next.text
		curUnit = next.unit
		curUnknown = next.unknown
		curUnkText = next.unkText
		curKey = next.key
		curRTL = next.rtl
		curPlan = resolvePlan(curVal, curScale, curUnknown, curUnkText, curRTL)

		mKey := makeMeasureKey(next.env, curPlan, curVal, curScale, curText, curUnit)
		if mKey != lastMeasureKey {
			lastMeasureKey = mKey
			curReadoutW = measureValueBarReadoutWidth(c, next.env, curPlan, curVal, curScale, curText, curUnit)
			if colTrack != nil {
				colTrack.update(&widthSlot, curReadoutW, curScale, curPlan.IsUnknown, next.env)
			} else if localReadoutW != nil && localReadoutW.Peek() != curReadoutW {
				localReadoutW.Set(curReadoutW)
			}
		} else if colTrack != nil && (next.scaleBits != prev.scaleBits || next.env != prev.env) {
			colTrack.update(&widthSlot, curReadoutW, curScale, curPlan.IsUnknown, next.env)
		}
		dis := disNow()
		curWinInst = next.winRed || next.winHidden || !next.winActive || c.Instant()
		curCellInst = (!curWinInst && next.cellRed) || dis || next.offscreen

		if mounting {
			return
		}

		instant := curWinInst || curCellInst
		keyChanged := next.key != prevKey
		prevKey = next.key
		if keyChanged {
			clock.skipInitial = false
		}

		// When a new EntranceKey arrives while motion is enabled, defer the
		// clock origin stamp to the upcoming frame's Draw so Frame 0 starts
		// cleanly at 0 without jumping ahead by a refresh tick.
		if keyChanged && !curWinInst && !next.cellRed && !dis {
			origin.reset(c.Now())
			stopTimers()
			_, target := ratioState.Step(
				curPlan.HasPositiveBar, curPlan.TargetRatio, 0,
				next.key, false, next.inView,
			)
			ratioAnim.Stop()
			ratioAnim.Jump(target)
			textAnim := canAnimateTextFor(curVal, curText, curPlan, 0)
			if textAnim {
				setNativeOpacity(0)
			} else {
				setNativeOpacity(1)
			}
			repaintVisuals()
			return
		}

		// When a cell leaves view (scrolled out or collapsed), snap state and
		// stop all animations/timers without requesting an offscreen repaint.
		if !next.inView && gate != nil {
			stopTimers()
			ratioAnim.Stop()
			ratioAnim.Jump(curPlan.TargetRatio)
			if instant {
				_, _ = sampleLiveEntrance(c.Now(), dis, false)
				setNativeOpacity(1)
			}
			return
		}

		entP, delay := sampleLiveEntrance(c.Now(), dis, false)

		op, target := ratioState.Step(
			curPlan.HasPositiveBar, curPlan.TargetRatio, entP,
			next.key, instant, next.inView,
		)
		if op == tablecore.ValueBarRatioAnimate && next.inView && !instant {
			if ratioAnim.Target() != target {
				ratioAnim.Set(target)
			}
		} else {
			ratioAnim.Stop()
			ratioAnim.Jump(target)
		}

		textAnim := canAnimateTextFor(curVal, curText, curPlan, entP)
		if textAnim && !instant {
			setNativeOpacity(0)
		} else {
			setNativeOpacity(1)
		}

		if instant || entP >= 1 || (!curPlan.HasPositiveBar && !textAnim) {
			stopTimers()
		} else if delay > 0 {
			scheduleStagger(delay)
		} else {
			stopTimers()
		}

		// Skip redundant post-Frame-1 repaint when only InView flipped from
		// false to true for a cell that already settled or draws no bar/count-up.
		onlyInitialInView := !prev.inView && next.inView &&
			next.tokStamp == prev.tokStamp &&
			next.rtl == prev.rtl &&
			next.winRed == prev.winRed &&
			next.cellRed == prev.cellRed &&
			next.winHidden == prev.winHidden &&
			next.winActive == prev.winActive &&
			!keyChanged &&
			next.valBits == prev.valBits &&
			next.scaleBits == prev.scaleBits &&
			next.text == prev.text &&
			next.unit == prev.unit &&
			next.env == prev.env &&
			next.unknown == prev.unknown &&
			next.unkText == prev.unkText
		if onlyInitialInView && (entP >= 1 || instant || (!curPlan.HasPositiveBar && !textAnim)) {
			return
		}
		repaintVisuals()
	})
	mounting = false

	return root
}

func valueBarColors(tok theme.Tokens, tone ValueBarTone) s.Color {
	if tone == ValueBarNeutral {
		return themerecipe.TableValueBarFill(&tok, true, theme.Tone{})
	}

	var t theme.Tone
	switch tone {
	case ValueBarBrand:
		t = tok.Accent.Brand
	case ValueBarSuccess:
		t = tok.Status.Success
	case ValueBarWarning:
		t = tok.Status.Warning
	case ValueBarDanger:
		t = tok.Status.Danger
	default:
		fallthrough
	case ValueBarAccent:
		t = tok.ToneFromSeed(tok.Action.Primary)
	}

	return themerecipe.TableValueBarFill(&tok, false, t)
}
