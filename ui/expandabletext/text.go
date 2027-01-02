package expandabletext

import (
	"cmp"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a plain-text preview. Lines defaults to three. FontSize
// defaults to the current theme; LineHeight is a multiplier, defaulting to 1.6.
// Font defaults to the theme family. Nil or empty MoreLabel and LessLabel use
// the current locale. Reduced motion follows scoped theme.WithReducedMotion,
// window motion policy, and system preferences. Disable the control by chaining
// Element.Disabled on the returned element or an ancestor.
// Lines is a maximum line-box budget; trailing empty preview lines are omitted.
// The component has no content slot: links are literal, never hidden controls.
type Options struct {
	// Lines sets the maximum folded preview line budget; nonpositive values default to 3.
	Lines int
	// FontSize overrides the text font size in DIPs when positive; zero uses the theme body size.
	FontSize float32
	// LineHeight sets the line-height multiplier when positive; nonpositive values default to 1.6.
	LineHeight float32
	// Font overrides the text font family; empty uses the theme UI font.
	Font string
	// MoreLabel overrides the collapsed disclosure trigger label; nil or empty uses the localized default.
	MoreLabel prop.Text
	// LessLabel overrides the expanded disclosure trigger label; nil or empty uses the localized default.
	LessLabel prop.Text
	// FadeBackground supplies an opaque host surface color for a painted fade
	// edge instead of masking the entire text viewport. Nil, translucent, or
	// unset colors keep the alpha mask.
	FadeBackground func() s.Color
	// Duration sets the height transition time; nonpositive values use 240 ms.
	Duration time.Duration
	// Ease uses native easing; nil uses ui.EaseOut. Use a monotone 0..1 curve.
	Ease ui.Easing
}

type fadePaintState struct {
	bg         s.Color
	fade       float32
	fadeHeight float32
}

type fadeWatchState struct {
	maskOn    bool
	maskFade  float32
	maskStart float32
	maskColor s.Color
	paint     fadePaintState
}

// Text displays value without modifying it. Pass a caller-owned *ui.Signal[bool]
// for expanded; a nil expanded keeps the complete text open with no disclosure.
// Replacing or appending value never resets host state. Native selection is
// available only when fully open (and for short text); while folding it is
// disabled to prevent invisible selection/focus. Full-text copy belongs to the
// host and always uses value. The full plain text remains accessible while
// visually clamped.
func Text[S ui.StringValue](expanded *ui.Signal[bool], value S, o Options) ui.Element {
	readValue, dynamic, initial := readers.String(value)
	return mountText(expanded, readValue, dynamic, initial, o)
}

func mountText(expanded *ui.Signal[bool], readValue func() string, dynamicValue bool, staticValue string, o Options) ui.Element {
	c := ui.Current()
	lineHeight := positive(o.LineHeight, 1.6)
	hasStaticSize := o.FontSize > 0 && !math.IsNaN(float64(o.FontSize)) && !math.IsInf(float64(o.FontSize), 0)

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
	tokens := paintutil.ObserveTheme(root)

	readFont := func(tok *theme.Tokens) string {
		return cmp.Or(o.Font, tok.Typography.UIFont, c.Theme().Font, "system-ui")
	}
	fontAttr := s.Font(o.Font)
	if o.Font == "" {
		fontAttr = s.Font(func() string { return readFont(tokens.Get()) })
	}
	sizeAttr := paintutil.BodySize(tokens)
	if hasStaticSize {
		sizeAttr = s.FontSize(o.FontSize)
	}
	bodyTextStyle := s.Of(
		s.NoWrap(false),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		fontAttr,
		sizeAttr,
		s.FontWeight(s.Regular),
		s.LineHeight(lineHeight),
	)
	buildBody := func() ui.Element {
		var body ui.Element
		if dynamicValue {
			body = ui.Text(readValue)
		} else {
			body = ui.Text(staticValue)
		}
		return body.PreserveSpaces().Style(bodyTextStyle)
	}

	if expanded == nil {
		root.Children(func() {
			buildBody().Selectable()
		})
		return root
	}

	reduced := motion.Reduced()
	lines := o.Lines
	if lines <= 0 {
		lines = 3
	}
	readFontSize := func(tok *theme.Tokens) float32 {
		if hasStaticSize {
			return o.FontSize
		}
		return tok.Typography.Body
	}
	readOpen := expanded.Get

	anim := ui.Animation{Duration: o.Duration, Ease: o.Ease}
	if anim.Duration <= 0 {
		anim.Duration = 240 * time.Millisecond
	}

	gate := overlay.TrackAvailability(root, nil, nil)
	disabled := paintutil.EffectiveDisabled(root)

	root.Children(func() {
		// Probe inherited LetterSpacing out of flow using the same font and size
		// as the body text so ShapeText matches native line wrapping.
		const spacingProbeText = "MMMMMMMMMM"
		probe := ui.Text(spacingProbeText).
			Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.InsetStart(0),
				s.NoWrap(true),
				s.Invisible(true),
				fontAttr,
				sizeAttr,
				s.FontWeight(s.Regular),
				s.LineHeight(lineHeight),
				s.Italic(false),
			).
			AccessHidden(true).
			IgnoreInput(true).
			Unselectable()
		probeSize := probe.Size()

		clip := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Overflow(s.ClipY),
		)
		clipSize := clip.Size()

		// Track width independently of clip height animations. Deduplication on
		// real line-box geometry happens in measureMemo so even sub-0.5 DIP
		// width changes across a wrap threshold update disclosure immediately.
		widthMemo := ui.NewMemoFunc(func() float32 {
			return clipSize.Get().Width
		}, func(a, b float32) bool {
			return a == b
		})

		measureMemo := ui.NewMemoFunc(func() *measurement {
			w := widthMemo.Get()
			tok := tokens.Get()
			_ = c.Locale()
			_ = c.Zoom()
			pw := probeSize.Get().Width
			val := readValue()
			size := readFontSize(tok)
			family := readFont(tok)
			if w <= 0 {
				return &measurement{}
			}
			var letterSpacing float32
			if pw > 0 {
				baseW := c.ShapeText(spacingProbeText, textShapeAttr(family, size, lineHeight, 0), 0).Width
				if math.Abs(float64(pw-baseW)) > 1e-3 {
					unitW := c.ShapeText(spacingProbeText, textShapeAttr(family, size, lineHeight, 1), 0).Width
					if denom := unitW - baseW; denom != 0 {
						letterSpacing = (pw - baseW) / denom
					}
				}
			}
			attr := textShapeAttr(family, size, lineHeight, letterSpacing)
			m := measureText(c, val, attr, w, lines)
			return &m
		}, func(a, b *measurement) bool { return *a == *b })

		heightAnim := ui.NewAnimated(0, anim)
		settledSig := ui.NewSignal(true).OwnedWrite()

		ui.Watch(heightAnim.Settled, func(settled, _ bool) {
			settledSig.Set(settled)
		})

		type animSnap struct {
			m      measurement
			snap   bool
			target float32
		}
		var (
			animNext animSnap
			animPrev animSnap
			hasPrev  bool
		)
		readers.Watch(func() bool {
			m := *measureMemo.Get()
			open := readOpen()
			a := gate.Get()
			snap := reduced.Get() || disabled.Get() || a.Hidden || a.Inactive || !a.InView
			target := m.full
			if m.overflow && !open {
				target = m.preview
			}
			animNext = animSnap{m: m, snap: snap, target: normFloat32(target)}
			return hasPrev && animNext == animPrev
		}, func() {
			next := animNext
			prev := animPrev
			prevSet := hasPrev
			animPrev = next
			hasPrev = true
			switch {
			case !next.m.primed || !prevSet || next.m != prev.m:
				heightAnim.Jump(next.target)
			case next.snap:
				if !heightAnim.Settled() || heightAnim.Peek() != next.target {
					heightAnim.Jump(next.target)
				}
			case next.target != prev.target:
				heightAnim.Animate(next.target, anim)
			}
		})

		unclamped := func(m measurement) bool {
			return !m.overflow || readOpen() && settledSig.Get()
		}
		readSelectable := func() bool {
			m := *measureMemo.Get()
			if !m.primed {
				return false
			}
			return unclamped(m)
		}

		// Clamp clip height: bound the first folded paint via MaxHeight before
		// measurement, animate/clamp via Height while folded or transitioning,
		// and leave Height auto when resting open so native text geometry (e.g.
		// inherited letter spacing) determines the final height.
		clip.Style(s.Dynamic(func() s.Attr {
			m := *measureMemo.Get()
			if !m.primed {
				if !readOpen() {
					tok := tokens.Get()
					limit := float32(lines) * readFontSize(tok) * lineHeight
					return s.MaxHeight(limit)
				}
				return s.Attr{}
			}
			if unclamped(m) {
				return s.Attr{}
			}
			h := heightAnim.Get()
			if h < m.full {
				return s.Height(h)
			}
			return s.Attr{}
		}))

		clip.Children(func() {
			ui.DynamicOn(readSelectable, func(sel bool) {
				body := buildBody()
				if sel {
					body.Selectable()
				} else {
					body.Unselectable()
				}
			})
		})

		readFadeBG := func() s.Color { return s.Color{} }
		if o.FadeBackground != nil {
			fadeBGMemo := ui.NewMemo(func() s.Color {
				tok := tokens.Get()
				return paintutil.Color(tok.Native, o.FadeBackground())
			})
			readFadeBG = fadeBGMemo.Get
		}

		var (
			paintState fadePaintState
			prevMaskOn bool
			fadeNext   fadeWatchState
			fadePrev   fadeWatchState
			fadeInit   bool
		)
		readers.Watch(func() bool {
			m := *measureMemo.Get()
			var st fadeWatchState
			if !unclamped(m) {
				if h := heightAnim.Get(); h < m.full {
					fade := normFloat32(min(float32(1), (m.full-h)/max(1, m.fadeHeight)))
					bg := readFadeBG()
					if bg.IsSet() && bg.A == 255 {
						st.paint = fadePaintState{bg: bg, fade: fade, fadeHeight: m.fadeHeight}
					} else {
						// Alpha-only mask using opaque control border coverage even when the
						// host overrides its canvas with a translucent color.
						tok := tokens.Get()
						start := normFloat32(max(float32(0), 1-m.fadeHeight/max(1, h)))
						st = fadeWatchState{
							maskOn:    true,
							maskFade:  fade,
							maskStart: start,
							maskColor: paintutil.Color(tok.Native, tok.Border.Control),
						}
					}
				}
			}
			fadeNext = st
			return fadeInit && fadeNext == fadePrev
		}, func() {
			fadePrev = fadeNext
			fadeInit = true
			if !clip.Valid() {
				return
			}
			next := fadeNext
			if next.maskOn {
				clip.Mask(ui.Mask{
					Image: ui.LinearGradient{
						Angle: 180,
						Stops: []ui.GradientStop{
							{Color: next.maskColor, At: 0},
							{Color: next.maskColor, At: next.maskStart},
							{Color: next.maskColor.Alpha(1 - next.maskFade), At: 1},
						},
					},
				})
			} else if prevMaskOn {
				clip.Mask()
			}
			prevMaskOn = next.maskOn
			if paintState != next.paint {
				paintState = next.paint
				clip.Repaint()
			}
		})

		clip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			st := paintState
			if st.fade <= 0 || !st.bg.IsSet() {
				return
			}
			bg := paintutil.Color(p.Theme(), st.bg)
			if bg.A != 255 {
				return
			}
			h := min(st.fadeHeight, r.H)
			if h <= 0 {
				return
			}
			r.Y, r.H = r.Y+r.H-h, h
			p.FillGradient(r, ui.LinearGradient{From: s.Transparent, To: bg.Alpha(st.fade), Angle: 180}, 0)
		})

		anchor := mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0))).AccessHidden(true)
		handoff := mount.HandoffOnRemoval{PreventScroll: true}
		handoff.Bind(anchor)

		ui.Show(func() bool { return measureMemo.Get().overflow }, func() {
			label := func(override prop.Text, key string) *ui.Memo[string] {
				return ui.NewMemo(func() string {
					if text := prop.ReadText(override); text != "" {
						return text
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				})
			}
			moreMemo := label(o.MoreLabel, "expandableTextMore")
			lessMemo := label(o.LessLabel, "expandableTextLess")
			labelMemo := ui.NewMemo(func() string {
				if readOpen() {
					return lessMemo.Get()
				}
				return moreMemo.Get()
			})

			// Keep the label and chevron in step with the clip on reversals.
			progressFn := func() float32 {
				m := *measureMemo.Get()
				denom := m.full - m.preview
				if !m.primed || denom <= 0 {
					if readOpen() {
						return 1
					}
					return 0
				}
				if readOpen() && settledSig.Get() {
					return 1
				}
				return max(float32(0), min(1, (heightAnim.Get()-m.preview)/denom))
			}

			toggleLabelAttr := func(tok *theme.Tokens) s.Attr {
				ts := tok.Typography.Style(theme.TextLabel)
				// ShapeText falls back to the window font. Keep the label from
				// inheriting a different reading font from its parent.
				ts.Font = cmp.Or(ts.Font, c.Theme().Font, "system-ui")
				ts.LineHeight = theme.LineHeightCompact
				return s.Of(ts.Attr(), s.LetterSpacing(0), s.SingleLine(true))
			}

			labelMetricsMemo := ui.NewMemo(func() ui.Size {
				_ = c.Locale()
				_ = c.Zoom()
				attr := toggleLabelAttr(tokens.Get())
				ml := c.ShapeText(moreMemo.Get(), attr, 0)
				ll := c.ShapeText(lessMemo.Get(), attr, 0)
				return ui.Size{
					Width:  float32(math.Ceil(float64(max(ml.Width, ll.Width)))),
					Height: max(ml.Height, ll.Height),
				}
			})

			singleLineLabelStyle := s.Of(
				s.Dynamic(func() s.Attr { return toggleLabelAttr(tokens.Get()) }),
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.Ellipsis("…"),
			)
			// Fade the active leaf so the label slot needs no opacity layer.
			labelOpacity := func(open bool) s.Attr {
				return ui.LiveOpacity(func() float32 {
					if readOpen() != open {
						return 0
					}
					p := progressFn()
					return 1 - .4*p*(1-p)
				})
			}

			b := button.Button(labelMemo.Get, button.Options{
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				},
				Content: func() {
					ui.Box().Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.Align(s.Start),
						s.Justify(s.Center),
						s.Dynamic(func() s.Attr {
							lm := labelMetricsMemo.Get()
							return s.Of(s.Width(lm.Width), s.Height(lm.Height))
						}),
					).Children(func() {
						// Keep both labels laid out, but paint only the current action.
						ui.Text(moreMemo.Get).Style(
							singleLineLabelStyle,
							s.Invisible(readOpen),
							labelOpacity(false),
						).AccessHidden(true)
						ui.Text(lessMemo.Get).Style(
							s.Attach(s.AnchorStart, s.AnchorStart),
							singleLineLabelStyle,
							s.Invisible(func() bool { return !readOpen() }),
							labelOpacity(true),
						).AccessHidden(true)
					})
					ui.Icon(icons.ChevronDown()).Style(
						s.Size(12, 12),
						s.NoShrink(true),
						ui.LivePose(func() s.Transform {
							return s.Transform{Rotate: 180 * progressFn()}
						}),
					)
				},
			})
			b.Style(
				s.AlignSelf(s.Start),
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.Padding(2, 4),
				s.MarginStart(-4),
				s.Gap(5),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(
						s.BorderWidth(themerecipe.GroupEdge(tok).Width),
						tok.Recipes.MutedAction,
						s.Pressed(s.TextColor(tok.Action.OnGhost)),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			).Expanded(readOpen)

			handoff.Watch(b)
			mount.BindGuardedToggle(b, expanded.Peek, func() {
				if !disabled.Peek() {
					expanded.Set(!expanded.Peek())
				}
			})
		})
	})

	return root
}

func textShapeAttr(family string, size, leading, letterSpacing float32) s.Attr {
	var attrs [5]s.Attr
	n := 0
	if family != "" {
		attrs[n] = s.Font(family)
		n++
	}
	attrs[n] = s.FontSize(size)
	n++
	attrs[n] = s.FontWeight(s.Regular)
	n++
	attrs[n] = s.LineHeight(leading)
	n++
	if letterSpacing != 0 {
		attrs[n] = s.LetterSpacing(letterSpacing)
		n++
	}
	return s.Of(attrs[:n]...)
}

func positive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}

func normFloat32(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return 0
	}
	return v
}
