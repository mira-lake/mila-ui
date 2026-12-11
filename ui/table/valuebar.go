package table

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ValueBarTone selects the low-contrast semantic surface tone of a ValueBarCell bar.
type ValueBarTone uint8

const (
	// ValueBarNeutral uses a quiet neutral tonal fill behind the numeric readout.
	ValueBarNeutral ValueBarTone = iota
	// ValueBarAccent uses the subtle theme accent tint behind the readout.
	ValueBarAccent
	// ValueBarBrand uses the restrained Mila clay tint behind the readout.
	ValueBarBrand
	// ValueBarSuccess uses the subtle semantic success tint behind the readout.
	ValueBarSuccess
	// ValueBarWarning uses the subtle semantic warning tint behind the readout.
	ValueBarWarning
	// ValueBarDanger uses the subtle semantic danger tint behind the readout.
	ValueBarDanger
)

// ValueBarAnchor selects which horizontal edge a value bar grows from.
// Both values follow the active layout direction (LTR or RTL).
type ValueBarAnchor uint8

const (
	// ValueBarEnd anchors the bar to the trailing edge behind right-aligned
	// readouts and grows toward the leading edge.
	ValueBarEnd ValueBarAnchor = iota
	// ValueBarStart anchors the bar to the leading edge and grows toward the
	// trailing readout.
	ValueBarStart
)

// ValueBarOptions configures one numeric bar cell inside a Table.
// Callers supply the numeric Value, the column's shared Scale (maximum positive
// value across the column), and the formatted readout Text.
//
// Known zero values render Text cleanly without a bar or baseline hairline.
// Unknown values (Unknown == true, nonfinite, or negative Value) render
// UnknownText (default "—") in muted ink without a bar.
type ValueBarOptions struct {
	// Value is the row's measured nonnegative numeric value for this column.
	// Nonfinite or negative values are treated as unknown.
	Value float64
	// Scale is the shared positive maximum for all rows in this metric column.
	// When Scale is nonfinite or <= 0, positive values draw no bar width while
	// still rendering their formatted text. Values above Scale use the maximum
	// bar width and retain their original readout.
	Scale float64
	// Text is the caller-formatted exact readout, rendered with tabular
	// numerals aligned to the column's trailing edge. Assistive technology
	// always receives Text (plus Unit) from the first frame even while visual
	// count-up animation is in progress.
	Text string
	// FormatValue optionally formats an intermediate nonnegative value during
	// the entrance count-up (for example func(v float64) string { return fmt.Sprintf("%.1f%%", v*100) }).
	// When nil, ValueBarCell animates Text only when Text contains a single
	// unambiguous decimal span whose magnitude matches Value; otherwise Text
	// is displayed verbatim throughout the entrance.
	FormatValue func(value float64) string
	// Unit is an optional muted unit suffix placed beside Text (for example
	// "h" or "M"). Omit Unit when the unit is already included in Text.
	Unit string
	// Unknown marks an unavailable observation explicitly so it stays distinct
	// from a measured zero value.
	Unknown bool
	// UnknownText replaces the default em-dash ("—") shown for unknown values.
	UnknownText string
	// Tone chooses the low-contrast bar fill family. Zero is ValueBarNeutral.
	Tone ValueBarTone
	// Anchor chooses whether the bar grows from the trailing edge (ValueBarEnd,
	// default) or leading edge (ValueBarStart).
	Anchor ValueBarAnchor
	// RowIndex optionally staggers the one-shot entrance delay (capped at 8
	// rows) so opening a table reveals column bars smoothly from top to bottom.
	// Negative values disable stagger delay.
	RowIndex int
	// EntranceKey optionally identifies an entrance generation. Changing it
	// on a cell with motion enabled replays the bar sweep and count-up (for
	// example after a dataset swap) without moving rows or alignment.
	EntranceKey string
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
	// ReduceMotion skips bar entrance and value transitions, snapping directly
	// to the target length and exact readout. System Preferences.ReduceMotion,
	// Context.Instant(), hidden or inactive windows, offscreen hosts, and
	// disabled cells also snap. Set this field independently of Table's row
	// motion option.
	ReduceMotion bool
}

// ValueBarOptionsValue is what ValueBarCell accepts: a static ValueBarOptions
// value, or a function, signal, memo, or async value yielding ValueBarOptions.
type ValueBarOptionsValue interface {
	ValueBarOptions |
		func() ValueBarOptions |
		*ui.Signal[ValueBarOptions] |
		*ui.Memo[ValueBarOptions] |
		*ui.Async[ValueBarOptions]
}

func valueBarOptionsSource[V ValueBarOptionsValue](v V) (read func() ValueBarOptions, dynamic bool, initial ValueBarOptions) {
	switch x := any(v).(type) {
	case ValueBarOptions:
		return func() ValueBarOptions { return x }, false, x
	case func() ValueBarOptions:
		if x == nil {
			return func() ValueBarOptions { return ValueBarOptions{} }, false, ValueBarOptions{}
		}
		m := ui.NewMemoFunc(x, nil)
		return m.Get, true, m.Peek()
	case *ui.Signal[ValueBarOptions]:
		if x == nil {
			return func() ValueBarOptions { return ValueBarOptions{} }, false, ValueBarOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[ValueBarOptions]:
		if x == nil {
			return func() ValueBarOptions { return ValueBarOptions{} }, false, ValueBarOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[ValueBarOptions]:
		if x == nil {
			return func() ValueBarOptions { return ValueBarOptions{} }, false, ValueBarOptions{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() ValueBarOptions { return ValueBarOptions{} }, false, ValueBarOptions{}
	}
}

const valueBarUpdateDuration = 260 * time.Millisecond

var (
	valueBarUpdateAnim = ui.Animation{Duration: valueBarUpdateDuration, Ease: tablecore.ValueBarEase}
	valueBarCanvasBase = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(-1),
	)
	valueBarTextOverlayBase = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
)

// ValueBarScale returns the largest finite nonnegative value across n rows for
// a shared metric column scale, skipping unknown, nonfinite, or negative
// observations. It returns 0 when no positive observation exists.
func ValueBarScale(n int, at func(i int) (value float64, known bool)) float64 {
	return tablecore.ValueBarScale(n, at)
}

// ValueBarCell renders a right-aligned tabular numeric readout integrated with
// a low-contrast horizontal value bar inside a Table cell.
//
// On initial appearance (or when EntranceKey changes), rows keep fixed geometry
// while a pure-paint entrance sweeps each horizontal bar from its anchor edge
// and counts up compatible tabular numeric readouts in lockstep with zero node
// churn or remeasurement; once settled it requests no further frames. Inside a
// Table, cells share one table-scoped clock so virtualized scrolling and keyed
// row reorders preserve the settled generation without replaying entrance
// motion; outside a Table, the clock belongs to the cell host. Assistive
// technology receives exact Text and Unit from the first frame, and readout ink
// keeps full semantic token contrast throughout. Caller Draw and DrawOver slots
// on the returned root element are never overwritten.
func ValueBarCell[V ValueBarOptionsValue](o V) ui.Element {
	c := ui.Current()
	readOpts, optsDyn, initOpts := valueBarOptionsSource(o)

	clock, shared := activeTableEntranceClock(c)
	if clock == nil {
		clock = &tableEntranceClock{}
	}
	cellState := &tablecore.EntranceCellState{}
	ratioState := &tablecore.ValueBarRatioState{}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	sysReduced := motion.Reduced(false)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(0, 6),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Gap(4),
	)

	rtlReader := watchElementRTL(c, root)
	paintutil.RepaintOnWindowState(root)

	resolvePlan := func(opts ValueBarOptions, rtl bool) tablecore.ValueBarPlan {
		return tablecore.ResolveValueBar(tablecore.ValueBarInput{
			Value:       opts.Value,
			Scale:       opts.Scale,
			Unknown:     opts.Unknown,
			UnknownText: opts.UnknownText,
			AnchorEnd:   opts.Anchor == ValueBarEnd,
			MinHeight:   opts.MinHeight,
			RTL:         rtl,
		})
	}

	textAnimatesFor := func(opts ValueBarOptions, plan tablecore.ValueBarPlan, entP float32) (string, bool) {
		if plan.IsUnknown || plan.IsZero || entP >= 1 {
			return opts.Text, false
		}
		return tablecore.FormatValueBarEntranceText(opts.Text, opts.Value, entP, opts.FormatValue)
	}

	curOpts := initOpts
	curRTL := rtlReader.Peek()
	curPlan := resolvePlan(initOpts, curRTL)
	curWinInst := sysReduced.Peek() || winHidden.Peek() || !winActive.Peek() || c.Instant()
	curCellInst := initOpts.ReduceMotion
	curInView := false
	seenInView := false

	// Defer stamping a fresh entrance origin until the first painted frame so
	// Frame 0 renders at progress 0 even when mount ran before the frame tick,
	// while still advancing elapsed time if the cell or its enclosing Table sat
	// hidden for >20ms before first paint.
	pendingOrigin := c.Now()
	if shared && !clock.started && !clock.createdAt.IsZero() {
		pendingOrigin = clock.createdAt
	}
	needOriginStamp := true
	initEntP := float32(0)
	if curWinInst || curCellInst || (shared && clock.started && clock.key == initOpts.EntranceKey) {
		initEntP, _ = clock.sample(shared, cellState, c.Now(), normalizeEntranceInput(
			ValueBarEntranceOptions{
				RowIndex:     initOpts.RowIndex,
				EntranceKey:  initOpts.EntranceKey,
				Duration:     initOpts.EntranceDuration,
				Stagger:      initOpts.EntranceStagger,
				ReduceMotion: curCellInst,
			}, curCellInst, curWinInst,
		))
		needOriginStamp = false
	} else if shared && !clock.started && !clock.createdAt.IsZero() && c.Now().Sub(clock.createdAt) > firstFrameOriginSlack {
		// The table mounted while hidden (for example inside Hidden(true)) and
		// virtualized rows materialized only after the entrance window elapsed.
		_, _ = clock.sample(shared, cellState, clock.createdAt, normalizeEntranceInput(
			ValueBarEntranceOptions{
				RowIndex:     initOpts.RowIndex,
				EntranceKey:  initOpts.EntranceKey,
				Duration:     initOpts.EntranceDuration,
				Stagger:      initOpts.EntranceStagger,
				ReduceMotion: false,
			}, false, false,
		))
		initEntP, _ = clock.sample(shared, cellState, c.Now(), normalizeEntranceInput(
			ValueBarEntranceOptions{
				RowIndex:     initOpts.RowIndex,
				EntranceKey:  initOpts.EntranceKey,
				Duration:     initOpts.EntranceDuration,
				Stagger:      initOpts.EntranceStagger,
				ReduceMotion: curCellInst,
			}, curCellInst, curWinInst,
		))
		needOriginStamp = false
	}

	_, initTarget := ratioState.Step(
		curPlan.HasPositiveBar, curPlan.TargetRatio, initEntP,
		initOpts.EntranceKey, curWinInst || curCellInst, false,
	)
	ratioAnim := ui.NewAnimated(initTarget, valueBarUpdateAnim)

	_, initTextAnim := textAnimatesFor(initOpts, curPlan, initEntP)
	initNativeOp := float32(1)
	if initTextAnim && !curWinInst && !curCellInst {
		initNativeOp = 0
	}
	nativeTextOpacity := ui.NewAnimated(initNativeOp, ui.Animation{Duration: time.Nanosecond, NonMotion: true})

	// Static cells that cannot animate on mount skip InView subscription so
	// Frame 1 finishes completely idle with zero follow-up frames.
	staticIdle := !optsDyn && (curWinInst || curCellInst || curPlan.IsUnknown || curPlan.IsZero || initEntP >= 1 || (!curPlan.HasPositiveBar && !initTextAnim))

	var inView ui.Reader[bool]
	if !staticIdle {
		inView = root.InView(ui.InViewOptions{})
	}

	var barCanvas ui.Element
	var textSlot ui.Element
	var textOverlay ui.Element
	var cancelStagger func()
	var cancelPace func()
	var ratioAnimMoving bool
	var ratioStopPosted bool
	alive := true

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
	})

	setNativeOpacity := func(op float32) {
		if nativeTextOpacity.Peek() == op {
			return
		}
		nativeTextOpacity.Jump(op)
	}

	var probe *disabledProbe
	sampleLiveEntrance := func(now time.Time, paintDisabled, fromDraw bool) (float32, time.Duration) {
		winInst := sysReduced.Peek() || winHidden.Peek() || !winActive.Peek() || c.Instant()
		offAfterSeen := !fromDraw && seenInView && !curInView
		cellInst := curOpts.ReduceMotion || paintDisabled || probe.DisabledNow() || offAfterSeen
		if needOriginStamp && !winInst && !cellInst {
			needOriginStamp = false
			if now.Sub(pendingOrigin) > firstFrameOriginSlack {
				_, _ = clock.sample(shared, cellState, pendingOrigin, normalizeEntranceInput(
					ValueBarEntranceOptions{
						RowIndex:     curOpts.RowIndex,
						EntranceKey:  curOpts.EntranceKey,
						Duration:     curOpts.EntranceDuration,
						Stagger:      curOpts.EntranceStagger,
						ReduceMotion: false,
					}, false, false,
				))
			}
		} else if winInst || cellInst {
			needOriginStamp = false
		}
		return clock.sample(shared, cellState, now, normalizeEntranceInput(
			ValueBarEntranceOptions{
				RowIndex:     curOpts.RowIndex,
				EntranceKey:  curOpts.EntranceKey,
				Duration:     curOpts.EntranceDuration,
				Stagger:      curOpts.EntranceStagger,
				ReduceMotion: cellInst,
			}, cellInst, winInst,
		))
	}

	probe = attachDisabledProbe(root, false, nil, nil)
	tokens := probe.Tokens()

	ui.Watch(ratioAnim.Settled, func(settled, _ bool) {
		if settled {
			ratioAnimMoving = false
		}
	})

	root.Style(s.MinHeight(func() float32 {
		opts := initOpts
		if optsDyn {
			opts = readOpts()
		}
		return resolvePlan(opts, rtlReader.Get()).MinHeight
	}))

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
			if alive {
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
		interval := max(time.Duration(float32(time.Second)/fps), time.Millisecond)
		cancelPace = c.After(interval, func() {
			cancelPace = nil
			if alive {
				repaintVisuals()
			}
		})
	}

	root.Children(func() {
		// Passive background bar canvas (never clobbers root.Draw / root.DrawOver).
		barCanvas = ui.Box().
			Style(valueBarCanvasBase).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)

		barCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			if !alive {
				return
			}
			active := paintutil.PaintActive(c, r, p.Visible())
			paintDis := p.Disabled()
			if !active {
				stopTimers()
				return
			}
			drawnRatio := ratioAnim.Peek()
			disNow := paintDis || probe.DisabledNow()
			if disNow {
				stopTimers()
				drawnRatio = curPlan.TargetRatio
				if ratioAnimMoving && !ratioStopPosted {
					ratioStopPosted = true
					c.Post(func() {
						ratioStopPosted = false
						if alive && probe.DisabledNow() && ratioAnimMoving {
							ratioAnim.Stop()
							ratioAnimMoving = false
						}
					})
				}
			}
			entP, delay := sampleLiveEntrance(p.Now(), paintDis, true)
			tok := resolvePaintTokens(tokens.Peek(), p.Theme())
			fill := resolveColor(p.Theme(), valueBarColors(*tok, curOpts.Tone))

			if bar, ok := tablecore.ResolveValueBarRect(
				tablecore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H},
				curPlan, drawnRatio, entP, tok.Radius.Control,
			); ok {
				p.Fill(ui.Rect{X: bar.Rect.X, Y: bar.Rect.Y, W: bar.Rect.W, H: bar.Rect.H}, fill, bar.Radius)
			}

			winInst := sysReduced.Peek() || winHidden.Peek() || !winActive.Peek() || c.Instant()
			cellInst := curOpts.ReduceMotion || disNow
			if entP < 1 && curPlan.HasPositiveBar && !winInst && !cellInst {
				if delay > 0 {
					scheduleStagger(delay)
				} else {
					requestPacedFrame(p)
				}
			}
		})

		// Text slot + optional pure-paint count-up overlay.
		unknownMemo := ui.NewMemo(func() bool {
			opts := initOpts
			if optsDyn {
				opts = readOpts()
			}
			return resolvePlan(opts, rtlReader.Get()).IsUnknown
		})
		ui.Show(unknownMemo, func() {
			ui.Text(func() string {
				opts := initOpts
				if optsDyn {
					opts = readOpts()
				}
				return resolvePlan(opts, rtlReader.Get()).UnknownText
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Body),
					s.FontWeight(s.Regular),
					s.FontFeatures("tnum"),
					s.TextColor(tok.Text.Muted),
					s.SingleLine(true),
				)
			}))
		})

		knownMemo := ui.NewMemo(func() bool { return !unknownMemo.Get() })
		ui.Show(knownMemo, func() {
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
					opts := initOpts
					if optsDyn {
						opts = readOpts()
					}
					return opts.Text
				}).Style(
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						opts := initOpts
						if optsDyn {
							opts = readOpts()
						}
						plan := resolvePlan(opts, rtlReader.Get())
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
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					}),
					ui.LiveOpacity(nativeTextOpacity),
				)

				// Pure-paint intermediate count-up text overlay (Made==0, Measured==0).
				textOverlay = ui.Box().
					Style(valueBarTextOverlayBase).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false)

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
					displayText, animates := textAnimatesFor(curOpts, curPlan, entP)
					if !animates {
						if nativeTextOpacity.Peek() != 1 {
							if paintDis || probe.DisabledNow() {
								// While disabled, paint the settled readout
								// directly without posting a follow-up frame.
								displayText = curOpts.Text
							} else {
								c.Post(func() {
									if alive {
										setNativeOpacity(1)
									}
								})
								return
							}
						} else {
							return
						}
					} else if nativeTextOpacity.Peek() != 0 {
						c.Post(func() {
							if alive {
								setNativeOpacity(0)
							}
						})
					}

					tok := resolvePaintTokens(tokens.Peek(), p.Theme())
					valCol := resolveColor(p.Theme(), tok.Text.Primary)
					weight := s.Medium
					if curPlan.IsZero {
						valCol = resolveColor(p.Theme(), tok.Text.Secondary)
						weight = s.Regular
					}
					attrs := s.Of(
						s.FontSize(tok.Typography.Body),
						s.FontWeight(weight),
						s.FontFeatures("tnum"),
						s.TextColor(valCol),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					if tok.Native != nil && tok.Native.Font != "" {
						attrs = s.Of(s.Font(tok.Native.Font), attrs)
					}
					lay := c.ShapeText(displayText, attrs, max(r.W, 0))
					if curRTL {
						lay = ui.ShapeRichTextWith([]ui.Span{{Text: displayText}}, attrs, ui.TextShape{Width: max(r.W, 0), RTL: true})
					}
					tx := r.X + r.W - lay.Width
					if curRTL {
						tx = r.X
					}
					ty := r.Y + (r.H-lay.Height)/2
					p.Text(lay, tx, ty, valCol)

					winInst := sysReduced.Peek() || winHidden.Peek() || !winActive.Peek() || c.Instant()
					cellInst := curOpts.ReduceMotion || paintDis || probe.DisabledNow()
					if entP < 1 && !winInst && !cellInst {
						if delay > 0 {
							scheduleStagger(delay)
						} else {
							requestPacedFrame(p)
						}
					}
				})
			})

			hasUnit := ui.NewMemo(func() bool {
				opts := initOpts
				if optsDyn {
					opts = readOpts()
				}
				return opts.Unit != ""
			})
			ui.Show(hasUnit, func() {
				ui.Text(func() string {
					opts := initOpts
					if optsDyn {
						opts = readOpts()
					}
					return opts.Unit
				}).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					opts := initOpts
					if optsDyn {
						opts = readOpts()
					}
					plan := resolvePlan(opts, rtlReader.Get())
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
						s.NoShrink(true),
					)
				}))
			})
		})
	})

	// Repaint barCanvas on pure-paint ratioAnim frames (Made==0, Measured==0),
	// and stop immediately outside Draw if an ancestor disabled root before paint.
	ui.Watch(ratioAnim.Get, func(_, _ float32) {
		if probe.DisabledNow() {
			stopTimers()
			if ratioAnimMoving {
				ratioAnim.Stop()
				ratioAnimMoving = false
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
		opts      ValueBarOptions
		tok       *theme.Tokens
		rtl       bool
		sysRed    bool
		winHidden bool
		winActive bool
		inView    bool
	}

	prevKey := initOpts.EntranceKey
	firstWatch := true
	ui.WatchFunc(func() cellSnap {
		opts := initOpts
		if optsDyn {
			opts = readOpts()
		}
		iv := false
		if inView != nil {
			iv = inView.Get()
		}
		return cellSnap{
			opts:      opts,
			tok:       tokens.Get(),
			rtl:       rtlReader.Get(),
			sysRed:    sysReduced.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
			inView:    iv,
		}
	}, func(next, prev cellSnap) {
		curOpts = next.opts
		curRTL = next.rtl
		curPlan = resolvePlan(next.opts, next.rtl)
		curInView = next.inView
		if next.inView {
			seenInView = true
		}
		disNow := probe.DisabledNow()
		curWinInst = next.sysRed || next.winHidden || !next.winActive || c.Instant()
		offAfterSeen := seenInView && !next.inView
		curCellInst = next.opts.ReduceMotion || disNow || offAfterSeen

		if firstWatch {
			firstWatch = false
			return
		}

		instant := curWinInst || curCellInst
		keyChanged := next.opts.EntranceKey != prevKey
		prevKey = next.opts.EntranceKey

		// When a new EntranceKey arrives while motion is enabled, defer the
		// clock origin stamp to the upcoming frame's Draw so Frame 0 starts
		// cleanly at 0 without jumping ahead by a refresh tick.
		if keyChanged && !curWinInst && !next.opts.ReduceMotion && !disNow {
			needOriginStamp = true
			pendingOrigin = c.Now()
			stopTimers()
			_, target := ratioState.Step(
				curPlan.HasPositiveBar, curPlan.TargetRatio, 0,
				next.opts.EntranceKey, false, next.inView,
			)
			ratioAnim.Stop()
			ratioAnim.Jump(target)
			ratioAnimMoving = false
			_, textAnim := textAnimatesFor(next.opts, curPlan, 0)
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
		if !next.inView && inView != nil {
			stopTimers()
			ratioAnim.Stop()
			ratioAnim.Jump(curPlan.TargetRatio)
			ratioAnimMoving = false
			if offAfterSeen || instant {
				_, _ = sampleLiveEntrance(c.Now(), disNow, false)
				setNativeOpacity(1)
			}
			return
		}

		entP, delay := sampleLiveEntrance(c.Now(), disNow, false)

		op, target := ratioState.Step(
			curPlan.HasPositiveBar, curPlan.TargetRatio, entP,
			next.opts.EntranceKey, instant, next.inView || staticIdle,
		)
		if op == tablecore.ValueBarRatioAnimate && (next.inView || staticIdle) && !instant {
			ratioAnimMoving = true
			ratioAnim.Set(target)
		} else {
			ratioAnim.Stop()
			ratioAnim.Jump(target)
			ratioAnimMoving = false
		}

		_, textAnim := textAnimatesFor(next.opts, curPlan, entP)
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
			next.tok == prev.tok &&
			next.rtl == prev.rtl &&
			next.sysRed == prev.sysRed &&
			next.winHidden == prev.winHidden &&
			next.winActive == prev.winActive &&
			!keyChanged &&
			next.opts.Value == prev.opts.Value &&
			next.opts.Scale == prev.opts.Scale &&
			next.opts.Text == prev.opts.Text &&
			next.opts.Unknown == prev.opts.Unknown &&
			next.opts.Tone == prev.opts.Tone &&
			next.opts.Anchor == prev.opts.Anchor &&
			next.opts.ReduceMotion == prev.opts.ReduceMotion
		if onlyInitialInView && (entP >= 1 || instant || (!curPlan.HasPositiveBar && !textAnim)) {
			return
		}
		repaintVisuals()
	}, nil)

	return root
}

func valueBarColors(tok theme.Tokens, tone ValueBarTone) s.Color {
	if tone == ValueBarNeutral {
		if tok.Traits.FlatRestingSurfaces {
			return tok.Status.Neutral.SurfaceHover
		}
		return tok.Surface.Hover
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

	if tok.Traits.FlatRestingSurfaces {
		return t.SurfacePressed
	}
	return t.SurfaceHover
}
