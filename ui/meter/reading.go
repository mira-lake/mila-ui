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

// CapacityBarOptions describes one observed value against a positive capacity.
// Reference is optional and uses the same units and coordinate as Value.
// Unknown and invalid values have no fill; invalid references are omitted.
// Text is the host-formatted accessible reading, including reference meaning.
// Color defaults to the theme accent. No warning threshold is inferred.
// ReduceMotion skips fill and hover transitions for this bar even when OS
// preferences allow motion. Reactive *Func overrides take precedence over
// their static counterparts and never fall back to static values when returning
// nil.
type CapacityBarOptions struct {
	Value            float64
	ValueFunc        func() float64
	Capacity         float64
	CapacityFunc     func() float64
	Unknown          bool
	UnknownFunc      func() bool
	Reference        *float64
	ReferenceFunc    func() *float64
	Label            string
	LabelFunc        func() string
	Text             string
	TextFunc         func() string
	Color            s.Color
	ColorFunc        func() s.Color
	Size             CapacityBarSize
	SizeFunc         func() CapacityBarSize
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

var (
	capacityFillAnim = ui.Animation{Duration: 220 * time.Millisecond}
	capacityFadeAnim = ui.Animation{Duration: theme.DurationFast}
)

// CapacityBar draws a standalone track, regular by default. Regular size uses
// a sixteen-DIP track inside a twenty-eight-DIP marker lane. Compact size has
// a fourteen-DIP lane. Reference marks extend above and below both track sizes.
// Geometry clamps to capacity while the native value and text retain overage.
// Fill changes use finite paint-only translation; no timer or View loop is added.
func CapacityBar(o CapacityBarOptions) ui.Element {
	return buildCapacityBar(o, nil, nil)
}

func buildCapacityBar(o CapacityBarOptions, extHighlight ui.Reader[bool], extDisabled ui.Reader[bool]) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readValue, _ := readers.Option(o.Value, o.ValueFunc)
	readCapacity, _ := readers.Option(o.Capacity, o.CapacityFunc)
	readUnknown, _ := readers.Option(o.Unknown, o.UnknownFunc)
	readReference, _ := readers.Optional(o.Reference, o.ReferenceFunc)
	readLabel, _ := readers.Option(o.Label, o.LabelFunc)
	readText, _ := readers.Option(o.Text, o.TextFunc)
	readColor, _ := readers.Option(o.Color, o.ColorFunc)
	readSize, _ := readers.Option(o.Size, o.SizeFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	probe := attachHostProbe(root, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})

	effectiveDisabled := func() bool {
		if readOwnDisabled() || probe.Disabled().Get() {
			return true
		}
		return extDisabled != nil && extDisabled.Get()
	}
	instantFn := func() bool {
		return reduced.Get() || effectiveDisabled() || winHidden.Get() || !winActive.Get() || !inView.Get()
	}

	geomMemo := ui.NewMemo(func() metercore.CapacityBarGeometry {
		return capacityGeometry(readSize())
	})
	root.Style(s.Height(func() s.Length { return s.Px(geomMemo.Get().Lane) }))

	type barState struct {
		ratio float64
		known bool
		share float32
		hi    float64
		val   float64
	}
	stateMemo := ui.NewMemo(func() barState {
		v := readValue()
		capVal := readCapacity()
		r, k := metercore.CapacityRatio(v, capVal, readUnknown())
		sh := float32(0)
		hi := 0.0
		if k {
			sh = float32(metercore.Clamp01(r))
			hi = math.Max(capVal, v)
		}
		return barState{ratio: r, known: k, share: sh, hi: hi, val: v}
	})

	labelMemo := ui.NewMemo(func() string {
		st := stateMemo.Get()
		return metercore.FormatCapacityBarLabel(readLabel(), st.ratio, st.known, readText())
	})
	root.Tooltip(labelMemo.Get)

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	highlightedMemo := ui.NewMemo(func() bool {
		if effectiveDisabled() {
			return false
		}
		if hoveredSig.Get() {
			return true
		}
		return extHighlight != nil && extHighlight.Get()
	})

	initShare := ui.Untrack(func() float32 { return stateMemo.Get().share })
	shareAnim := ui.NewAnimated(initShare, capacityFillAnim)
	ui.OnCleanup(shareAnim.Stop)

	initFade := float32(1)
	if ui.Untrack(highlightedMemo.Get) {
		initFade = 0
	}
	fadeAnim := ui.NewAnimated(initFade, capacityFadeAnim)
	ui.OnCleanup(fadeAnim.Stop)

	curShareTarget := initShare
	curFadeTarget := initFade
	disWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
		return !ui.Untrack(shareAnim.Settled) || !ui.Untrack(fadeAnim.Settled)
	}, func() {
		paintutil.Snap(shareAnim, curShareTarget)
		paintutil.Snap(fadeAnim, 1)
	})

	type shareIn struct {
		share   float32
		known   bool
		instant bool
	}
	shareInit := false
	readers.WatchSnapshot(func() shareIn {
		st := stateMemo.Get()
		return shareIn{share: st.share, known: st.known, instant: instantFn()}
	}, func(in, _ shareIn) {
		if !alive {
			return
		}
		curShareTarget = in.share
		instant := in.instant || probe.SyncDisabled()
		if !shareInit || instant || !in.known {
			shareInit = true
			paintutil.Snap(shareAnim, in.share)
			return
		}
		if shareAnim.Target() != in.share || (ui.Untrack(shareAnim.Settled) && shareAnim.Peek() != in.share) {
			shareAnim.Animate(in.share, capacityFillAnim)
			disWatcher.Start()
		}
	})

	type fadeIn struct {
		highlighted bool
		instant     bool
	}
	fadeInit := false
	readers.WatchSnapshot(func() fadeIn {
		return fadeIn{highlighted: highlightedMemo.Get(), instant: instantFn()}
	}, func(in, _ fadeIn) {
		if !alive {
			return
		}
		target := float32(1)
		if in.highlighted {
			target = 0
		}
		curFadeTarget = target
		instant := in.instant || probe.SyncDisabled()
		if !fadeInit || instant {
			fadeInit = true
			paintutil.Snap(fadeAnim, target)
			return
		}
		if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
			fadeAnim.Animate(target, capacityFadeAnim)
			disWatcher.Start()
		}
	})
	_ = curFadeTarget

	inkMemo := ui.NewMemo(func() s.Color {
		col := readColor()
		if col.Themed() {
			return col
		}
		if col != s.Transparent && col.IsSet() {
			return col
		}
		return tokens.Get().Accent.Blue.Mark
	})

	refMemo := ui.NewMemo(func() struct {
		share float64
		ok    bool
	} {
		val, has := readReference()
		if !has {
			return struct {
				share float64
				ok    bool
			}{}
		}
		r, ok := metercore.ReferenceRatio(&val, readCapacity())
		return struct {
			share float64
			ok    bool
		}{share: r, ok: ok}
	})

	type roleKey struct {
		known bool
		hi    float64
	}
	readRoleKey := func() roleKey {
		st := stateMemo.Get()
		return roleKey{known: st.known, hi: st.hi}
	}

	root.Children(func() {
		inner := ui.Box().Style(paintutil.CanvasStyle)
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if o.Disabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			// Dynamic semantic overlay switches between RoleMeter+Range and RoleGroup
			// cleanly when known or max range changes while keeping visual track stable.
			mount.Keyed(readRoleKey, func(rk roleKey) {
				sem := ui.Box().Style(paintutil.CanvasStyle).
					PassThrough(true).IgnoreInput(true).Label(labelMemo.Get)
				if rk.known {
					sem.Role(ui.RoleMeter).Range(0, rk.hi, func() float64 { return stateMemo.Get().val })
				} else {
					sem.Role(ui.RoleGroup)
				}
			})

			track := capacityTrack(func() float32 { return geomMemo.Get().Track }, tokens).Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Width(s.Fill),
				s.Top(func() s.Length {
					g := geomMemo.Get()
					return s.Px((g.Lane - g.Track) / 2)
				}),
				s.Background(func() s.Color {
					if !stateMemo.Get().known {
						return s.Transparent
					}
					return meterEmptyTrackColor(*tokens.Get(), false)
				}),
			).AccessHidden(true)

			track.Draw(func(p *ui.Painter, r ui.Rect) {
				if stateMemo.Peek().known {
					return
				}
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				dashed := paintutil.PainterColor(p, tok, tok.Border.Control)
				paintUnknownTrack(p, r, dashed, tok.Radius.Control)
			})
			ui.Watch(func() [2]any { return [2]any{stateMemo.Get().known, tokens.Get()} }, func(_, _ [2]any) {
				if alive && track.Valid() {
					track.Repaint()
				}
			})

			track.Children(func() {
				fill := ui.Box().Style(
					s.Width(s.Fill),
					s.Dynamic(func() s.Attr {
						g := geomMemo.Get()
						return s.Height(g.Track)
					}),
					ui.LivePose(func() s.Transform {
						return s.Transform{XPercent: (shareAnim.Get() - 1) * 100}
					}),
				).Hidden(func() bool { return !stateMemo.Get().known })

				fill.Draw(func(p *ui.Painter, r ui.Rect) {
					if !stateMemo.Peek().known {
						return
					}
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					raw := ui.Untrack(readColor)
					col := paintutil.PainterColor(p, tok, raw)
					if col == s.Transparent || !col.IsSet() {
						col = tok.Accent.Blue.Mark
					}
					rad := metercore.TrackRadius(r.H, tok.Radius.Control)
					p.Fill(r, col, rad)
				})
				initFillWatch := false
				ui.Watch(func() [3]any { return [3]any{inkMemo.Get(), geomMemo.Get(), tokens.Get()} }, func(_, _ [3]any) {
					if initFillWatch && alive && fill.Valid() {
						fill.Repaint()
					}
					initFillWatch = true
				})

				fill.Children(func() {
					gloss := ui.Box().Style(
						s.Width(s.Fill),
						s.Dynamic(func() s.Attr {
							return s.Height(geomMemo.Get().Track)
						}),
						ui.LiveOpacity(func() float32 { return 1 - fadeAnim.Get() }),
					).IgnoreInput(true)
					gloss.Draw(func(p *ui.Painter, r ui.Rect) {
						if !stateMemo.Peek().known {
							return
						}
						tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
						raw := ui.Untrack(readColor)
						col := paintutil.PainterColor(p, tok, raw)
						if col == s.Transparent || !col.IsSet() {
							col = tok.Accent.Blue.Mark
						}
						rad := metercore.TrackRadius(r.H, tok.Radius.Control)
						p.Fill(r, col.Mix(tok.Text.Primary, .12), rad)
					})
					initGlossWatch := false
					ui.Watch(func() [3]any { return [3]any{inkMemo.Get(), geomMemo.Get(), tokens.Get()} }, func(_, _ [3]any) {
						if initGlossWatch && alive && gloss.Valid() {
							gloss.Repaint()
						}
						initGlossWatch = true
					})
				})
			})

			// Passive reference-mark overlay canvas keeps root.DrawOver free for callers.
			refCanvas := ui.Box().Style(paintutil.OverlayStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
				Hidden(func() bool { return !refMemo.Get().ok })
			refCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				rf := refMemo.Peek()
				if !rf.ok {
					return
				}
				g := geomMemo.Peek()
				trackTop := (g.Lane - g.Track) / 2
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				bg := paintutil.PainterColor(p, tok, tok.Surface.Canvas)
				ink := paintutil.PainterColor(p, tok, tok.Text.Primary)
				capacityReference(p, ui.Rect{X: r.X, Y: r.Y + trackTop, W: r.W, H: g.Track}, rf.share, g.Mark, bg, ink)
			})
			ui.Watch(func() [3]any { return [3]any{refMemo.Get(), geomMemo.Get(), tokens.Get()} }, func(_, _ [3]any) {
				if alive && refCanvas.Valid() {
					refCanvas.Repaint()
				}
			})
		})
	})

	return root
}

// ReadingRowOptions composes a label, CapacityBar and host-formatted trailing text.
// Use identical LabelWidth and ValueWidth for aligned independent rows. Defaults
// are 96 and 104 DIPs (88 for explicit compact size). Text stays on one line,
// ellipsizing within its column; native tooltips preserve full text. The bar
// takes the remaining width. ValueLabel optionally separates a muted qualifier
// from the larger ValueText. Both are host-formatted; together they must
// identify the reading's meaning. Reactive *Func overrides take precedence over
// their static counterparts.
type ReadingRowOptions struct {
	Label          string
	LabelFunc      func() string
	ValueText      string
	ValueTextFunc  func() string
	ValueLabel     string
	ValueLabelFunc func() string
	Bar            CapacityBarOptions
	LabelWidth     float32
	LabelWidthFunc func() float32
	ValueWidth     float32
	ValueWidthFunc func() float32
	Disabled       bool
	DisabledFunc   func() bool
}

// ReadingRow presents one reading without owning data, formatting or updates.
// Unknown or invalid observations replace ValueText with a dash, preserving zero.
func ReadingRow(o ReadingRowOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readLabel, _ := readers.Option(o.Label, o.LabelFunc)
	readValueText, _ := readers.Option(o.ValueText, o.ValueTextFunc)
	readValueLabel, _ := readers.Option(o.ValueLabel, o.ValueLabelFunc)
	readLabelW, _ := readers.Option(o.LabelWidth, o.LabelWidthFunc)
	readValueW, _ := readers.Option(o.ValueWidth, o.ValueWidthFunc)
	readRowDis, rowDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readBarDis, barDisDyn := readers.Option(o.Bar.Disabled, o.Bar.DisabledFunc)
	readBarSize, _ := readers.Option(o.Bar.Size, o.Bar.SizeFunc)
	readBarVal, _ := readers.Option(o.Bar.Value, o.Bar.ValueFunc)
	readBarCap, _ := readers.Option(o.Bar.Capacity, o.Bar.CapacityFunc)
	readBarUnk, _ := readers.Option(o.Bar.Unknown, o.Bar.UnknownFunc)
	readBarText, _ := readers.Option(o.Bar.Text, o.Bar.TextFunc)
	reduced := mount.Reduced(o.Bar.ReduceMotion, o.Bar.ReduceMotionFunc)

	disOptDyn := rowDisDyn || barDisDyn
	staticDisabled := o.Disabled || o.Bar.Disabled
	readOwnDisabled := func() bool { return readRowDis() || readBarDis() }

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
		s.PaddingY(theme.SpaceMicro),
	)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if staticDisabled {
		root.AccessDisabled(true)
	}

	probe := attachHostProbe(root, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})
	effectiveDisabled := readers.Pair[bool]{
		Read:   func() bool { return readOwnDisabled() || probe.Disabled().Get() },
		Sample: func() bool { return ui.Untrack(readOwnDisabled) || probe.SyncDisabled() },
	}
	instantFn := func() bool {
		return reduced.Get() || effectiveDisabled.Get() || winHidden.Get() || !winActive.Get() || !inView.Get()
	}

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	activeHover := ui.NewMemo(func() bool {
		return !effectiveDisabled.Get() && hoveredSig.Get()
	})

	fadeAnim := ui.NewAnimated(1, capacityFadeAnim)
	ui.OnCleanup(fadeAnim.Stop)

	disWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
		return !ui.Untrack(fadeAnim.Settled)
	}, func() {
		paintutil.Snap(fadeAnim, 1)
	})

	type rowFadeIn struct {
		hovered bool
		instant bool
	}
	fadeInit := false
	readers.WatchSnapshot(func() rowFadeIn {
		return rowFadeIn{hovered: activeHover.Get(), instant: instantFn()}
	}, func(in, _ rowFadeIn) {
		if !alive {
			return
		}
		target := float32(1)
		if in.hovered {
			target = 0
		}
		instant := in.instant || probe.SyncDisabled()
		if !fadeInit || instant {
			fadeInit = true
			paintutil.Snap(fadeAnim, target)
			return
		}
		if fadeAnim.Target() != target || (ui.Untrack(fadeAnim.Settled) && fadeAnim.Peek() != target) {
			fadeAnim.Animate(target, capacityFadeAnim)
			disWatcher.Start()
		}
	})

	widthsMemo := ui.NewMemo(func() [2]float32 {
		lw, vw := metercore.ResolveReadingWidths(readLabelW(), readValueW(), readBarSize() == CapacityBarCompact)
		return [2]float32{lw, vw}
	})
	fontSizeMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		if readBarSize() == CapacityBarCompact {
			return tok.Typography.Caption
		}
		return tok.Typography.Body
	})
	formattedMemo := ui.NewMemo(func() [2]string {
		_, known := metercore.CapacityRatio(readBarVal(), readBarCap(), readBarUnk())
		text, reading := metercore.FormatReadingValue(readValueText(), readValueLabel(), known)
		return [2]string{text, reading}
	})

	barOpts := o.Bar
	barOpts.LabelFunc = readLabel
	barOpts.TextFunc = func() string {
		if t := readBarText(); t != "" {
			return t
		}
		return formattedMemo.Get()[1]
	}
	barOpts.ReduceMotionFunc = func() bool { return reduced.Get() || effectiveDisabled.Get() }
	barOpts.Disabled = false
	barOpts.DisabledFunc = nil

	root.Children(func() {
		inner := ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(theme.SpaceInline),
		)
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if staticDisabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Insets(0),
				s.ZIndex(-1),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.Surface.Hover))
				}),
				ui.LiveOpacity(func() float32 { return 1 - fadeAnim.Get() }),
			).IgnoreInput(true).AccessHidden(true)

			ui.Text(readLabel).Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.SingleLine(true),
				s.LineHeight(theme.LineHeightCaption),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Width(widthsMemo.Get()[0]),
						s.FontSize(fontSizeMemo.Get()),
						s.TextColor(tok.Text.Tertiary),
					)
				}),
			).Tooltip(readLabel)

			// Keep the track visible when the text columns need to truncate.
			ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(s.Percent(8))).Children(func() {
				buildCapacityBar(barOpts, activeHover, effectiveDisabled)
			})

			hasValueLabel := ui.NewMemo(func() bool { return readValueLabel() != "" })
			ui.Show(hasValueLabel.Get, func() {
				ui.Row().Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.MarginStart(theme.SpaceInline),
					s.Align(s.Baseline),
					s.Gap(theme.SpaceInline),
					s.Width(func() s.Length { return s.Px(widthsMemo.Get()[1]) }),
				).Children(func() {
					ui.Text(readValueLabel).Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.SingleLine(true),
						s.LineHeight(theme.LineHeightCaption),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(
								s.MaxWidth(widthsMemo.Get()[1]/2),
								s.FontSize(tok.Typography.Caption),
								s.TextColor(tok.Text.Tertiary),
							)
						}),
					).Tooltip(readValueLabel)
					ui.Text(func() string { return formattedMemo.Get()[0] }).Style(
						s.Grow(1),
						s.Basis(0),
						s.MinWidth(0),
						s.SingleLine(true),
						s.TextAlign(s.End),
						s.FontWeight(s.Medium),
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(
								s.FontSize(tok.Typography.Body),
								s.FixedLineHeight(fontSizeMemo.Get()*theme.LineHeightCaption),
							)
						}),
					).Tooltip(func() string { return formattedMemo.Get()[1] })
				})
			}, func() {
				ui.Text(func() string { return formattedMemo.Get()[0] }).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.LineHeight(theme.LineHeightCaption),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					s.Dynamic(func() s.Attr {
						return s.Of(
							s.Width(widthsMemo.Get()[1]),
							s.FontSize(fontSizeMemo.Get()),
						)
					}),
				).Tooltip(func() string { return formattedMemo.Get()[0] })
			})
		})
	})

	return root
}
