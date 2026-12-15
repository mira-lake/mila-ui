package meter

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityBarSize selects a compact rail or a full-height capacity track.
type CapacityBarSize uint8

const (
	// CapacityBarDefault uses the regular capacity rail.
	CapacityBarDefault CapacityBarSize = iota
	// CapacityBarCompact is a six-DIP rail with a protruding reference mark.
	CapacityBarCompact
	// CapacityBarRegular is a sixteen-DIP track with a protruding reference mark.
	CapacityBarRegular
)

// CapacityBarOptions describes visual and accessible options for CapacityBar.
// Reference is optional and uses the same units and coordinate as value.
// Unknown and invalid values have no fill; invalid references are omitted.
// Text is the host-formatted accessible reading, including reference meaning.
// Color defaults to the theme accent. No warning threshold is inferred.
// Disable the bar with native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type CapacityBarOptions struct {
	Unknown   prop.Bool
	Reference func() *float64
	Label     prop.Text
	Text      prop.Text
	Color     func() s.Color
	Size      CapacityBarSize
}

var (
	capacityFillAnim = ui.Animation{Duration: 220 * time.Millisecond}
	capacityFadeAnim = ui.Animation{Duration: theme.DurationFast}
)

type resolvedReading struct {
	text    string
	spoken  string
	barText string
}

func resolveReading(value, capacity float64, unknown bool, text, label, barText string) resolvedReading {
	_, known := metercore.CapacityRatio(value, capacity, unknown)
	val, reading := metercore.FormatReadingValue(text, label, known)
	bt := barText
	if bt == "" {
		bt = reading
	}
	return resolvedReading{text: val, spoken: reading, barText: bt}
}

func readColorOrZero(fn func() s.Color) s.Color {
	if fn == nil {
		return s.Color{}
	}
	return fn()
}

// CapacityBar draws a standalone track, regular by default. Regular size uses
// a sixteen-DIP track inside a twenty-eight-DIP marker lane. Compact size has
// a fourteen-DIP lane. Reference marks extend above and below both track sizes.
// Geometry clamps to capacity while the native value and text retain overage.
// Fill changes use finite paint-only translation; no timer or View loop is added.
func CapacityBar[V, C ui.FloatValue](value V, capacity C, o CapacityBarOptions) ui.Element {
	readValue, _ := floatSource(value)
	readCapacity, _ := floatSource(capacity)
	return mountCapacityBar(readValue, readCapacity, o, nil, nil)
}

type capacityBarState struct {
	ratio float64
	known bool
	share float32
	hi    float64
	val   float64
}

type capacityRefState struct {
	share float64
	ok    bool
}

func mountCapacityBar(
	readValue, readCapacity func() float64,
	o CapacityBarOptions,
	extHighlight ui.Reader[bool],
	extAvail *hostAvailability,
) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	geom := capacityGeometry(o.Size)
	root := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(s.Px(geom.Lane)),
	)
	tokens := paintutil.ObserveTheme(root)
	var avail hostAvailability
	if extAvail != nil {
		avail = *extAvail
	} else {
		avail = observeAvailability(root)
	}

	stateMemo := ui.NewMemo(func() capacityBarState {
		v := readValue()
		capVal := readCapacity()
		r, k := metercore.CapacityRatio(v, capVal, prop.ReadBool(o.Unknown))
		sh := float32(0)
		hi := 0.0
		if k {
			sh = float32(metercore.Clamp01(r))
			hi = math.Max(capVal, v)
		}
		return capacityBarState{ratio: r, known: k, share: sh, hi: hi, val: v}
	})

	labelMemo := ui.NewMemo(func() string {
		st := stateMemo.Get()
		return metercore.FormatCapacityBarLabel(prop.ReadText(o.Label), st.ratio, st.known, prop.ReadText(o.Text))
	})
	root.Tooltip(labelMemo.Get)

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	highlightedMemo := ui.NewMemo(func() bool {
		if avail.disabled.Get() {
			return false
		}
		if hoveredSig.Get() {
			return true
		}
		return extHighlight != nil && extHighlight.Get()
	})

	initShare := stateMemo.Peek().share
	shareAnim := ui.NewAnimated(initShare, capacityFillAnim)
	ui.OnCleanup(shareAnim.Stop)

	initFade := float32(1)
	if highlightedMemo.Peek() {
		initFade = 0
	}
	fadeAnim := ui.NewAnimated(initFade, capacityFadeAnim)
	ui.OnCleanup(fadeAnim.Stop)

	var (
		shareInit     bool
		lastShare     float32
		lastKnown     bool
		lastShareInst bool
		shareRev      uint64
	)
	readers.WatchUint64(func() uint64 {
		st := stateMemo.Get()
		inst := avail.instant.Get()
		if !shareInit || st.share != lastShare || st.known != lastKnown || inst != lastShareInst {
			lastShare, lastKnown, lastShareInst = st.share, st.known, inst
			shareRev++
		}
		return shareRev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		instant := lastShareInst || avail.syncDis()
		if !shareInit || instant || !lastKnown {
			shareInit = true
			paintutil.Snap(shareAnim, lastShare)
			return
		}
		if shareAnim.Target() != lastShare || (ui.Untrack(shareAnim.Settled) && shareAnim.Peek() != lastShare) {
			shareAnim.Animate(lastShare, capacityFillAnim)
		}
	})

	var (
		fadeInit     bool
		lastHigh     bool
		lastFadeInst bool
		fadeRev      uint64
	)
	readers.WatchUint64(func() uint64 {
		h := highlightedMemo.Get()
		inst := avail.instant.Get()
		if !fadeInit || h != lastHigh || inst != lastFadeInst {
			lastHigh, lastFadeInst = h, inst
			fadeRev++
		}
		return fadeRev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		target := float32(1)
		if lastHigh {
			target = 0
		}
		instant := lastFadeInst || avail.syncDis()
		if !fadeInit || instant {
			fadeInit = true
			paintutil.Snap(fadeAnim, target)
			return
		}
		if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
			fadeAnim.Animate(target, capacityFadeAnim)
		}
	})

	inkMemo := ui.NewMemo(func() s.Color {
		col := readColorOrZero(o.Color)
		if col.Themed() {
			return col
		}
		if col != s.Transparent && col.IsSet() {
			return col
		}
		return tokens.Get().Accent.Blue.Mark
	})

	var refMemo *ui.Memo[capacityRefState]
	if o.Reference != nil {
		refMemo = ui.NewMemo(func() capacityRefState {
			p := o.Reference()
			if p == nil {
				return capacityRefState{}
			}
			val := *p
			r, ok := metercore.ReferenceRatio(&val, readCapacity())
			return capacityRefState{share: r, ok: ok}
		})
	}

	trackTop := (geom.Lane - geom.Track) / 2

	root.Children(func() {
		paintutil.MeterSemantics(func() paintutil.MeterReading {
			_ = c.Locale()
			st := stateMemo.Get()
			return paintutil.MeterReading{
				Known: st.known,
				Min:   0,
				Max:   st.hi,
				Value: st.val,
				Label: labelMemo.Get(),
			}
		})

		track := capacityTrack(geom.Track, tokens, func() s.Color {
			if !stateMemo.Get().known {
				return s.Transparent
			}
			return meterEmptyTrackColor(*tokens.Get(), false)
		}).Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Width(s.Fill),
			s.Top(s.Px(trackTop)),
		).AccessHidden(true)

		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if stateMemo.Peek().known {
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			dashed := paintutil.PainterColor(p, tok, tok.Border.Control)
			paintUnknownTrack(p, r, dashed, tok.Radius.Control)
		})
		var (
			trackWatchInit bool
			lastTrackKnown bool
			lastTrackStamp uint64
			trackRev       uint64
		)
		readers.WatchUint64(func() uint64 {
			k := stateMemo.Get().known
			stamp := paintutil.TokenStamp(tokens.Get())
			if !trackWatchInit || k != lastTrackKnown || stamp != lastTrackStamp {
				lastTrackKnown, lastTrackStamp = k, stamp
				trackRev++
			}
			return trackRev
		}, func(_, _ uint64) {
			if !trackWatchInit {
				trackWatchInit = true
				return
			}
			if alive && track.Valid() {
				track.Repaint()
			}
		})

		track.Children(func() {
			fill := ui.Box().Style(
				s.Width(s.Fill),
				s.Height(geom.Track),
				ui.LivePose(func() s.Transform {
					return s.Transform{XPercent: (shareAnim.Get() - 1) * 100}
				}),
			).Hidden(func() bool { return !stateMemo.Get().known })

			fill.Draw(func(p *ui.Painter, r ui.Rect) {
				if !stateMemo.Peek().known {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				raw := ui.Untrack(func() s.Color { return readColorOrZero(o.Color) })
				col := paintutil.PainterColor(p, tok, raw)
				if col == s.Transparent || !col.IsSet() {
					col = tok.Accent.Blue.Mark
				}
				rad := metercore.TrackRadius(r.H, tok.Radius.Control)
				p.Fill(r, col, rad)
			})

			var gloss ui.Element
			fill.Children(func() {
				gloss = ui.Box().Style(
					s.Width(s.Fill),
					s.Height(geom.Track),
					ui.LiveOpacity(func() float32 { return 1 - fadeAnim.Get() }),
				).IgnoreInput(true)
				gloss.Draw(func(p *ui.Painter, r ui.Rect) {
					if !stateMemo.Peek().known {
						return
					}
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					raw := ui.Untrack(func() s.Color { return readColorOrZero(o.Color) })
					col := paintutil.PainterColor(p, tok, raw)
					if col == s.Transparent || !col.IsSet() {
						col = tok.Accent.Blue.Mark
					}
					rad := metercore.TrackRadius(r.H, tok.Radius.Control)
					p.Fill(r, col.Mix(tok.Text.Primary, .12), rad)
				})
			})

			var (
				fillWatchInit bool
				lastFillInk   s.Color
				lastFillStamp uint64
				fillRev       uint64
			)
			readers.WatchUint64(func() uint64 {
				ink := inkMemo.Get()
				stamp := paintutil.TokenStamp(tokens.Get())
				if !fillWatchInit || ink != lastFillInk || stamp != lastFillStamp {
					lastFillInk, lastFillStamp = ink, stamp
					fillRev++
				}
				return fillRev
			}, func(_, _ uint64) {
				if !fillWatchInit {
					fillWatchInit = true
					return
				}
				if alive {
					if fill.Valid() {
						fill.Repaint()
					}
					if gloss.Valid() {
						gloss.Repaint()
					}
				}
			})
		})

		if refMemo != nil {
			// Passive reference-mark overlay canvas keeps root.DrawOver free for callers.
			refCanvas := ui.Box().Style(paintutil.OverlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
				Hidden(func() bool { return !refMemo.Get().ok })
			refCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				rf := refMemo.Peek()
				if !rf.ok {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				bg := paintutil.PainterColor(p, tok, tok.Surface.Canvas)
				ink := paintutil.PainterColor(p, tok, tok.Text.Primary)
				capacityReference(p, ui.Rect{X: r.X, Y: r.Y + trackTop, W: r.W, H: geom.Track}, rf.share, geom.Mark, bg, ink)
			})
			var (
				refWatchInit bool
				lastRef      capacityRefState
				lastRefStamp uint64
				refRev       uint64
			)
			readers.WatchUint64(func() uint64 {
				rf := refMemo.Get()
				stamp := paintutil.TokenStamp(tokens.Get())
				if !refWatchInit || rf != lastRef || stamp != lastRefStamp {
					lastRef, lastRefStamp = rf, stamp
					refRev++
				}
				return refRev
			}, func(_, _ uint64) {
				if !refWatchInit {
					refWatchInit = true
					return
				}
				if alive && refCanvas.Valid() {
					refCanvas.Repaint()
				}
			})
		}
	})

	return root
}

// ReadingRowOptions composes a label, CapacityBar and host-formatted trailing text.
// Use identical LabelWidth and ValueWidth for aligned independent rows. Defaults
// are 96 and 104 DIPs (88 for explicit compact size). Text stays on one line,
// ellipsizing within its column; native tooltips preserve full text. The bar
// takes the remaining width. ValueLabel optionally separates a muted qualifier
// from the larger ValueText. Both are host-formatted; together they must
// identify the reading's meaning.
type ReadingRowOptions struct {
	Label      prop.Text
	ValueText  prop.Text
	ValueLabel prop.Text
	Bar        CapacityBarOptions
	LabelWidth float32
	ValueWidth float32
}

// ReadingRow presents one reading without owning data, formatting or updates.
// Unknown or invalid observations replace ValueText with a dash, preserving zero.
func ReadingRow[V, C ui.FloatValue](value V, capacity C, o ReadingRowOptions) ui.Element {
	readValue, _ := floatSource(value)
	readCapacity, _ := floatSource(capacity)
	return mountReadingRow(readValue, readCapacity, o)
}

func mountReadingRow(readValue, readCapacity func() float64, o ReadingRowOptions) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	compact := o.Bar.Size == CapacityBarCompact
	labelW, valueW := metercore.ResolveReadingWidths(o.LabelWidth, o.ValueWidth, compact)

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
		s.PaddingY(theme.SpaceMicro),
	)
	tokens := paintutil.ObserveTheme(root)
	avail := observeAvailability(root)

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	activeHover := ui.NewMemo(func() bool {
		return !avail.disabled.Get() && hoveredSig.Get()
	})

	fadeAnim := ui.NewAnimated(1, capacityFadeAnim)
	ui.OnCleanup(fadeAnim.Stop)

	var (
		fadeInit     bool
		lastHover    bool
		lastFadeInst bool
		fadeRev      uint64
	)
	readers.WatchUint64(func() uint64 {
		hov := activeHover.Get()
		inst := avail.instant.Get()
		if !fadeInit || hov != lastHover || inst != lastFadeInst {
			lastHover, lastFadeInst = hov, inst
			fadeRev++
		}
		return fadeRev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		target := float32(1)
		if lastHover {
			target = 0
		}
		instant := lastFadeInst || avail.syncDis()
		if !fadeInit || instant {
			fadeInit = true
			paintutil.Snap(fadeAnim, target)
			return
		}
		if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
			fadeAnim.Animate(target, capacityFadeAnim)
		}
	})

	fontSizeAttr := paintutil.BodySize(tokens)
	if compact {
		fontSizeAttr = paintutil.CaptionSize(tokens)
	}
	readingMemo := ui.NewMemo(func() resolvedReading {
		return resolveReading(
			readValue(), readCapacity(), prop.ReadBool(o.Bar.Unknown),
			prop.ReadText(o.ValueText), prop.ReadText(o.ValueLabel), prop.ReadText(o.Bar.Text),
		)
	})

	barOpts := o.Bar
	barOpts.Label = o.Label
	barOpts.Text = func() string { return readingMemo.Get().barText }

	mountSingleValue := func() {
		ui.Text(func() string { return readingMemo.Get().text }).Style(
			s.MinWidth(0),
			s.Shrink(1),
			s.SingleLine(true),
			s.TextAlign(s.End),
			s.LineHeight(theme.LineHeightCaption),
			s.FontWeight(s.Medium),
			s.FontFeatures("tnum"),
			s.Width(valueW),
			fontSizeAttr,
		).Tooltip(func() string { return readingMemo.Get().text })
	}

	root.Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.ZIndex(-1),
			paintutil.ControlRadius(tokens),
			s.Background(func() s.Color { return tokens.Get().Surface.Hover }),
			ui.LiveOpacity(func() float32 { return 1 - fadeAnim.Get() }),
		).IgnoreInput(true).AccessHidden(true)

		lbl := mount.Text(o.Label,
			s.MinWidth(0),
			s.Shrink(1),
			s.SingleLine(true),
			s.LineHeight(theme.LineHeightCaption),
			s.Width(labelW),
			fontSizeAttr,
			paintutil.TertiaryText(tokens),
		)
		mount.BindTooltip(lbl, o.Label)

		// Keep the track visible when the text columns need to truncate.
		ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(s.Percent(8))).Children(func() {
			mountCapacityBar(readValue, readCapacity, barOpts, activeHover, &avail)
		})

		if o.ValueLabel == nil {
			mountSingleValue()
			return
		}
		hasValueLabel := ui.NewMemo(func() bool { return o.ValueLabel() != "" })
		ui.Show(hasValueLabel, func() {
			ui.Row().Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.MarginStart(theme.SpaceInline),
				s.Align(s.Baseline),
				s.Gap(theme.SpaceInline),
				s.Width(s.Px(valueW)),
			).Children(func() {
				vl := ui.Text(o.ValueLabel).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.LineHeight(theme.LineHeightCaption),
					s.MaxWidth(valueW/2),
					paintutil.Caption(tokens),
				)
				mount.BindTooltip(vl, o.ValueLabel)
				ui.Text(func() string { return readingMemo.Get().text }).Style(
					s.Grow(1),
					s.Basis(0),
					s.MinWidth(0),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					paintutil.BodySize(tokens),
					s.FixedLineHeight(func() float32 {
						tok := tokens.Get()
						if compact {
							return tok.Typography.Caption * theme.LineHeightCaption
						}
						return tok.Typography.Body * theme.LineHeightCaption
					}),
				).Tooltip(func() string { return readingMemo.Get().spoken })
			})
		}, mountSingleValue)
	})

	return root
}
