package meter

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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
// Unknown or invalid observations have no observed fill. An independent
// projection remains visible. Invalid references are omitted.
// Text is the host-formatted accessible reading, including reference meaning.
// Color defaults to the theme accent. No warning threshold is inferred.
// Disable the bar with native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type CapacityBarOptions struct {
	// Unknown marks a missing observation. It does not hide a valid projection.
	Unknown prop.Bool
	// Reference optionally returns a reference value in the same unit as value; nil or invalid values omit the mark.
	Reference func() *float64
	// Projection returns a forecast total in the same unit as value. The
	// default rail tints the projected range. When the observation exceeds the
	// forecast, a tick marks the forecast endpoint within the track bounds.
	// Nil, negative and non-finite forecasts are omitted. Include
	// both readings in Text so their meaning does not depend on color.
	Projection func() *float64
	// Label is the accessible name for the meter element.
	Label prop.Text
	// Text is the host-formatted accessible reading text, including any reference meaning.
	Text prop.Text
	// TextIncludesValue omits the automatic percentage when Text already
	// describes the observation. Empty Text still falls back to a percentage.
	// Comparison bars always use the supplied units.
	TextIncludesValue bool
	// Color overrides both the observed and projected inks. Nil or transparent
	// uses the theme accent mark, paired with its text tone in comparison mode.
	Color func() s.Color
	// Size selects the regular or compact track height; zero defaults to CapacityBarRegular.
	Size CapacityBarSize
	// Comparison uses capacity as a shared scale across rows. It draws five
	// equal intervals on an open background and hatches only the projected
	// increase. Supply Label and Text in the original units for the image
	// description and tooltip. Without Text the label uses the raw observation.
	Comparison bool
}

var (
	capacityFillAnim = ui.Animation{Duration: 220 * time.Millisecond}
	capacityFadeAnim = ui.Animation{Duration: theme.DurationFast}
)

type resolvedReading struct {
	text   string
	spoken string
}

func resolveReading(value, capacity float64, unknown bool, text, label string, unknownText prop.Text) resolvedReading {
	_, known := metercore.CapacityRatio(value, capacity, unknown)
	if !known && unknownText != nil {
		text = unknownText()
		known = text != ""
	}
	val, reading := metercore.FormatReadingValue(text, label, known)
	return resolvedReading{text: val, spoken: reading}
}

func readingText(value, capacity func() float64, unknown prop.Bool, text, label, unknownText prop.Text) func() resolvedReading {
	var reading resolvedReading
	version := readers.VersionMemo(func() bool {
		return updateReading(&reading, resolveReading(value(), capacity(), prop.ReadBool(unknown), prop.ReadText(text), prop.ReadText(label), unknownText))
	})
	return func() resolvedReading { version.Get(); return reading }
}

func readingBarOptions(bar CapacityBarOptions, label prop.Text, readReading func() resolvedReading) CapacityBarOptions {
	bar.Label = label
	if !bar.TextIncludesValue || bar.Comparison {
		text := bar.Text
		bar.Text = func() string {
			if t := prop.ReadText(text); t != "" {
				return t
			}
			return readReading().spoken
		}
	}
	return bar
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
// The standard rail animates fill changes. Comparison draws a static reading
// on an open scale, twelve DIPs high in a 24-DIP lane or six in compact size.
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

type projectionState struct {
	share    float64
	ok       bool
	exceeded bool
}

// Keep the version memo shared across reading types.
func updateReading[T comparable](current *T, next T) bool {
	if *current == next {
		return false
	}
	*current = next
	return true
}

func capacityHover(root ui.Element, alive *bool, avail metertrack.HostAvailability, extHighlight ui.Reader[bool]) ui.Reader[bool] {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if *alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	return ui.NewMemo(func() bool {
		if avail.Disabled.Get() {
			return false
		}
		if hoveredSig.Get() {
			return true
		}
		return extHighlight != nil && extHighlight.Get()
	})
}

func capacityFade(alive *bool, avail metertrack.HostAvailability, highlightedMemo ui.Reader[bool]) *ui.Animated {
	initFade := float32(1)
	if highlightedMemo.Peek() {
		initFade = 0
	}
	fadeAnim := ui.NewAnimated(initFade, capacityFadeAnim)
	ui.OnCleanup(fadeAnim.Stop)

	fadeInit := false
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if highlightedMemo.Get() {
			bits |= 1 << 0
		}
		if avail.Instant.Get() {
			bits |= 1 << 1
		}
		return bits
	}, func(bits, _ uint64) {
		if !*alive {
			return
		}
		target := float32(1)
		if bits&(1<<0) != 0 {
			target = 0
		}
		instant := bits&(1<<1) != 0 || avail.DisabledNow()
		if !fadeInit || instant {
			fadeInit = true
			paintutil.Snap(fadeAnim, target)
			return
		}
		if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
			fadeAnim.Animate(target, capacityFadeAnim)
		}
	})

	return fadeAnim
}

func mountCapacityBar(
	readValue, readCapacity func() float64,
	o CapacityBarOptions,
	extHighlight ui.Reader[bool],
	extAvail *metertrack.HostAvailability,
) ui.Element {
	if o.Comparison {
		return comparisonBar(readValue, readCapacity, o)
	}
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
	rtl := mount.WatchRTL(c, root)
	var avail metertrack.HostAvailability
	if extAvail != nil {
		avail = *extAvail
	} else {
		avail = metertrack.ObserveAvailability(root)
	}

	var curState capacityBarState
	stateVer := readers.VersionMemo(func() bool {
		v := readValue()
		capVal := readCapacity()
		r, k := metercore.CapacityRatio(v, capVal, prop.ReadBool(o.Unknown))
		sh := float32(0)
		hi := 0.0
		if k {
			sh = float32(metercore.Clamp01(r))
			hi = math.Max(capVal, v)
		}
		return updateReading(&curState, capacityBarState{ratio: r, known: k, share: sh, hi: hi, val: v})
	})
	readState := func() capacityBarState { stateVer.Get(); return curState }
	peekState := func() capacityBarState { stateVer.Peek(); return curState }

	labelMemo := ui.NewMemo(func() string {
		st := readState()
		return metercore.FormatCapacityBarLabel(prop.ReadText(o.Label), st.ratio, st.known, prop.ReadText(o.Text), o.TextIncludesValue)
	})
	root.Tooltip(labelMemo.Get)

	highlighted := capacityHover(root, &alive, avail, extHighlight)
	fadeAnim := capacityFade(&alive, avail, highlighted)
	initShare := peekState().share
	shareAnim := ui.NewAnimated(initShare, capacityFillAnim)
	ui.OnCleanup(shareAnim.Stop)

	const (
		knownBit   uint64 = 1 << 32
		instantBit uint64 = 1 << 33
	)
	shareInit := false
	readers.WatchUint64(func() uint64 {
		st := readState()
		bits := uint64(metertrack.NormFloat32(st.share))
		if st.known {
			bits |= knownBit
		}
		if avail.Instant.Get() {
			bits |= instantBit
		}
		return bits
	}, func(bits, _ uint64) {
		if !alive {
			return
		}
		share := math.Float32frombits(uint32(bits))
		instant := bits&instantBit != 0 || avail.DisabledNow()
		if !shareInit || instant || bits&knownBit == 0 {
			shareInit = true
			paintutil.Snap(shareAnim, share)
			return
		}
		if shareAnim.Target() != share || (ui.Untrack(shareAnim.Settled) && shareAnim.Peek() != share) {
			shareAnim.Animate(share, capacityFillAnim)
		}
	})

	var ink s.Color
	inkVersion := readers.VersionMemo(func() bool { return updateReading(&ink, readColorOrZero(o.Color)) })
	readInk := func() s.Color { inkVersion.Get(); return ink }
	peekInk := func() s.Color { inkVersion.Peek(); return ink }

	var (
		readRef func() capacityRefState
		peekRef func() capacityRefState
	)
	if o.Reference != nil {
		var curRef capacityRefState
		refVer := readers.VersionMemo(func() bool {
			var next capacityRefState
			if p := o.Reference(); p != nil {
				val := *p
				r, ok := metercore.ReferenceRatio(&val, readCapacity())
				next = capacityRefState{share: r, ok: ok}
			}
			return updateReading(&curRef, next)
		})
		readRef = func() capacityRefState { refVer.Get(); return curRef }
		peekRef = func() capacityRefState { refVer.Peek(); return curRef }
	}

	var (
		readForecast func() projectionState
		peekForecast func() projectionState
	)
	if o.Projection != nil {
		var curProj projectionState
		projVer := readers.VersionMemo(func() bool {
			st := readState()
			next := resolveProjection(o.Projection(), readCapacity(), st.val, st.known)
			return updateReading(&curProj, next)
		})
		readForecast = func() projectionState { projVer.Get(); return curProj }
		peekForecast = func() projectionState { projVer.Peek(); return curProj }
	}

	trackTop := (geom.Lane - geom.Track) / 2

	root.Children(func() {
		paintutil.MeterSemantics(func() paintutil.MeterReading {
			_ = c.Locale()
			st := readState()
			return paintutil.MeterReading{
				Known: st.known,
				Min:   0,
				Max:   st.hi,
				Value: st.val,
				Label: labelMemo.Get(),
			}
		})

		track := metertrack.CapacityTrack(geom.Track, tokens, func() s.Color {
			if !readState().known {
				return s.Transparent
			}
			tok := tokens.Get()
			rail := metertrack.EmptyColor(*tok, false)
			if extHighlight != nil && extHighlight.Get() {
				return theme.ContrastInk(tok.Surface.Hover, rail, tok.Border.Subtle)
			}
			return rail
		}).Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Width(s.Fill),
			s.Top(s.Px(trackTop)),
		).AccessHidden(true)

		if readForecast != nil {
			bindProjection(track, readForecast, peekForecast, readInk, tokens, rtl)
		}
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			known := peekState().known
			if known && readForecast == nil {
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			if readForecast != nil {
				paintProjection(p, r, peekForecast(), known, peekInk(), tok, rtl.Peek())
			}
			if known {
				return
			}
			dashed := paintutil.PainterColor(p, tok, tok.Border.Control)
			paintUnknownTrack(p, r, dashed, tok.Radius.Control)
		})
		type trackSnap struct {
			known bool
			stamp uint64
		}
		paintutil.RepaintOn(func() any {
			return trackSnap{
				known: readState().known,
				stamp: paintutil.TokenStamp(tokens.Get()),
			}
		}, track)

		track.Children(func() {
			fill := ui.Box().Style(
				s.Width(s.Fill),
				s.Height(geom.Track),
				ui.LivePose(func() s.Transform {
					x := (shareAnim.Get() - 1) * 100
					if rtl.Get() {
						x = -x
					}
					return s.Transform{XPercent: x}
				}),
			).Hidden(func() bool { return !readState().known })

			fill.Draw(func(p *ui.Painter, r ui.Rect) {
				if !peekState().known {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				col := metertrack.Ink(p, tok, peekInk(), tok.Accent.Blue.Mark)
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
					if !peekState().known {
						return
					}
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					rad := metercore.TrackRadius(r.H, tok.Radius.Control)
					p.Fill(r, themerecipe.CapacityGlossFill(tok, p.Theme(), peekInk()), rad)
				})
			})

			type fillSnap struct {
				ink   s.Color
				stamp uint64
			}
			paintutil.RepaintOn(func() any {
				return fillSnap{
					ink:   readInk(),
					stamp: paintutil.TokenStamp(tokens.Get()),
				}
			}, fill, gloss)
		})

		if readRef != nil {
			// Passive reference-mark overlay canvas keeps root.DrawOver free for callers.
			refCanvas := ui.Box().Style(paintutil.OverlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
				Hidden(func() bool { return !readRef().ok })
			refCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				rf := peekRef()
				if !rf.ok {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				bg := paintutil.PainterColor(p, tok, tok.Surface.Canvas)
				ink := paintutil.PainterColor(p, tok, tok.Text.Primary)
				metertrack.CapacityReference(p, ui.Rect{X: r.X, Y: r.Y + trackTop, W: r.W, H: geom.Track}, physicalShare(rf.share, rtl.Peek()), geom.Mark, bg, ink)
			})
			type refSnap struct {
				shareBits uint64
				ok        bool
				stamp     uint64
			}
			paintutil.RepaintOn(func() any {
				rf := readRef()
				return refSnap{
					shareBits: metertrack.NormFloat64(physicalShare(rf.share, rtl.Get())),
					ok:        rf.ok,
					stamp:     paintutil.TokenStamp(tokens.Get()),
				}
			}, refCanvas)
		}
	})

	return root
}

// ReadingRowOptions composes a label, CapacityBar and host-formatted trailing text.
// For single-line rows, share LabelWidth and ValueWidth across the group.
// Stacked rows give the bar the full row width and align Label, Status, a quiet
// reading value, and monospace Meta on one header line above it. Long text keeps
// its full content in tooltips. ValueLabel optionally places a muted qualifier
// beside ValueText. Supply both in the host language so they identify the
// reading together.
type ReadingRowOptions struct {
	// Label is the leading row heading.
	Label prop.Text
	// ValueText is the host-formatted primary value shown trailing in the row or header.
	ValueText prop.Text
	// ValueLabel is an optional muted qualifier displayed alongside ValueText.
	ValueLabel prop.Text
	// Bar configures the embedded CapacityBar track and reference marker.
	Bar CapacityBarOptions
	// LabelWidth sets a fixed leading label column width in DIP for single-line rows; zero or negative uses the default (96, including in compact size).
	LabelWidth float32
	// ValueWidth sets the trailing column width in DIPs for single-line rows.
	// Defaults to 104, or 88 for compact single-line rows. Ignored when Stacked is true.
	ValueWidth float32
	// Meta reserves an independently aligned trailing text column, for
	// example a reset time. Its reader and any clock belong to the host.
	Meta prop.Text
	// MetaWidth sets the trailing column width in DIP. Defaults to ValueWidth
	// in single-line rows, or sizes to content in Stacked rows when zero.
	MetaWidth float32
	// Stacked gives the bar the full row width and places Label, optional Status,
	// a quiet reading value, and optional monospace Meta on one single-line header
	// above it. Ignores LabelWidth and ValueWidth. ValueText defaults to tertiary
	// regular ink and lifts to medium weight when ValueColor supplies a non-quiet
	// semantic color.
	Stacked bool
	// Status optionally mounts a short annotation after Label in Stacked rows.
	Status func()
	// MetaTooltip provides expanded text for Meta, which otherwise describes itself.
	MetaTooltip prop.Text
	// ValueColor sets the value ink independently of the bar and qualifier.
	// Unset or transparent colors fall back to primary text in single-line rows,
	// or tertiary text in Stacked rows.
	ValueColor func() s.Color
	// UnknownText replaces the default dash for a missing observation.
	// This does not supply a numeric value to the bar.
	UnknownText prop.Text
}

// ReadingRow presents one reading without owning data, formatting or updates.
// Unknown or invalid observations replace ValueText with UnknownText or a dash.
// Zero is a valid observation.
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
	avail := metertrack.ObserveAvailability(root)

	activeHover := capacityHover(root, &alive, avail, nil)
	fadeAnim := capacityFade(&alive, avail, activeHover)
	fontSizeAttr := paintutil.BodySize(tokens)
	if compact {
		fontSizeAttr = paintutil.CaptionSize(tokens)
	}
	readReading := readingText(readValue, readCapacity, o.Bar.Unknown, o.ValueText, o.ValueLabel, o.UnknownText)
	barOpts := readingBarOptions(o.Bar, o.Label, readReading)

	metaTip := o.MetaTooltip
	if metaTip == nil {
		metaTip = o.Meta
	}
	mountBar := func() {
		mountCapacityBar(readValue, readCapacity, barOpts, activeHover, &avail)
	}
	mountSingleValue := func() {
		inlineReadingValue(readReading, o.ValueColor, tokens, compact, false).Style(
			s.Shrink(1),
			s.LineHeight(theme.LineHeightCaption),
			s.Width(valueW),
			fontSizeAttr,
		).Tooltip(func() string { return readReading().text })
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

		if o.Stacked {
			stackedReading(o, tokens, compact, readReading, metaTip, mountBar)
			return
		}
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
			mountBar()
		})

		if o.ValueLabel == nil {
			mountSingleValue()
		} else {
			ui.Show(func() bool { return o.ValueLabel() != "" }, func() {
				ui.Row().Style(
					s.MinWidth(0),
					s.Shrink(1),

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
					inlineReadingValue(readReading, o.ValueColor, tokens, compact, true).Style(
						s.Grow(1),
						s.Basis(0),
						paintutil.BodySize(tokens),
						s.FixedLineHeight(func() float32 {
							tok := tokens.Get()
							if compact {
								return tok.Typography.Caption * theme.LineHeightCaption
							}
							return tok.Typography.Body * theme.LineHeightCaption
						}),
					).Tooltip(func() string { return readReading().spoken })
				})
			}, mountSingleValue)
		}
		if o.Meta != nil {
			width := o.MetaWidth
			if !metercore.FinitePositive32(width) {
				width = valueW
			}
			meta := mount.Text(o.Meta, s.Width(width), s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.TextAlign(s.End), s.FontFeatures("tnum"), paintutil.Caption(tokens))
			mount.BindTooltip(meta, metaTip)
		}
	})

	return root
}

func inlineReadingValue(readReading func() resolvedReading, color func() s.Color, tokens ui.Reader[*theme.Tokens], compact, labeled bool) ui.Element {
	var text string
	value := ui.Text(func() string {
		text = readReading().text
		return text
	})
	typeStyle := s.Of(s.SingleLine(true), s.TextAlign(s.End), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
	value.Style(typeStyle, s.MinWidth(0))
	if color == nil {
		return value
	}
	var raw s.Color
	value.Style(s.TextColor(func() s.Color {
		raw = color()
		if !raw.IsSet() {
			return s.Transparent
		}
		return raw
	}))
	// Native text resolves the symbolic ink in the current subtree. Supply
	// glyphs only when that branch would leave the reading invisible.
	rtl := mount.WatchRTL(ui.Current(), value)
	type layoutKey struct {
		text, font           string
		width, size, caption float32
	}
	var cached layoutKey
	var layout *ui.TextLayout
	return value.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		if r.W <= 0 || metertrack.Ink(p, tok, raw, s.Color{}).IsSet() {
			return
		}
		key := layoutKey{text, p.Theme().Font, r.W, tok.Typography.Body, tok.Typography.Caption}
		if cached != key {
			size := key.size
			if compact {
				size = key.caption
			}
			height := s.LineHeight(theme.LineHeightCaption)
			if labeled {
				height = s.FixedLineHeight(size * theme.LineHeightCaption)
				size = key.size
			}
			layout = p.ShapeText(text, s.Of(typeStyle, s.FontSize(size), height), r.W)
			cached = key
		}
		if layout != nil {
			x := r.X
			if !rtl.Peek() {
				x += max(0, r.W-layout.Width)
			}
			p.Text(layout, x, r.Y, tok.Text.Primary)
		}
	})
}
