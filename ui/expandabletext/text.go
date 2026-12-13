package expandabletext

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a plain-text preview. Lines defaults to three. FontSize
// defaults to the current theme; LineHeight is a multiplier, defaulting to 1.6.
// Font defaults to the theme family. Empty MoreLabel and LessLabel use the
// current locale. ReduceMotion also honors the system. Optional *Func fields
// override their static counterparts reactively when non-nil.
// Lines is a maximum line-box budget; trailing empty preview lines are omitted.
// The component has no content slot: links are literal, never hidden controls.
type Options struct {
	Lines            int
	LinesFunc        func() int
	FontSize         float32
	FontSizeFunc     func() float32
	LineHeight       float32
	LineHeightFunc   func() float32
	Font             string
	FontFunc         func() string
	MoreLabel        string
	MoreLabelFunc    func() string
	LessLabel        string
	LessLabelFunc    func() string
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// FadeBackground uses a painted edge over this opaque host surface instead
	// of masking the entire text viewport. Translucent or unset values keep the
	// alpha mask.
	FadeBackground     s.Color
	FadeBackgroundFunc func() s.Color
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

type fadeWatchSnap struct {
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
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)
	readLines := func() int {
		if lines := readers.Resolve(o.Lines, o.LinesFunc); lines > 0 {
			return lines
		}
		return 3
	}
	readFontSize := func(tok *theme.Tokens) float32 {
		return positive(readers.Resolve(o.FontSize, o.FontSizeFunc), tok.Typography.Body)
	}
	readLineHeight := func() float32 {
		return positive(readers.Resolve(o.LineHeight, o.LineHeightFunc), 1.6)
	}
	readFont := func(tok *theme.Tokens) string {
		if font := readers.Resolve(o.Font, o.FontFunc); font != "" {
			return font
		}
		return tok.Typography.UIFont
	}
	readOpen := func() bool { return expanded == nil || expanded.Get() }

	anim := ui.Animation{Duration: o.Duration, Ease: o.Ease}
	if anim.Duration <= 0 {
		anim.Duration = 240 * time.Millisecond
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
	inView := root.InView(ui.InViewOptions{})
	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root.Children(func() {
		clip := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Overflow(s.ClipY),
		)
		clipSize := clip.Size()

		// Suppress sub-0.5 DIP width jitter so small layout noise never triggers
		// redundant text re-shaping or layout churn.
		widthMemo := ui.NewMemoFunc(func() float32 {
			return clipSize.Get().Width
		}, func(a, b float32) bool {
			return a > 0 && b > 0 && math.Abs(float64(a-b)) <= 0.5
		})

		measureMemo := ui.NewMemoFunc(func() *measurement {
			w := widthMemo.Get()
			tok := tokens.Get()
			_ = c.Locale()
			_ = c.Zoom()
			val := readValue()
			lines := readLines()
			size := readFontSize(tok)
			leading := readLineHeight()
			family := readFont(tok)
			if w <= 0 {
				return &measurement{}
			}
			attr := textShapeAttr(family, size, leading)
			m := measureText(c, val, attr, w, lines)
			m.overflow = m.overflow && expanded != nil
			return &m
		}, func(a, b *measurement) bool { return *a == *b })

		heightAnim := ui.NewAnimated(0, anim)
		settledSig := ui.NewSignal(true).OwnedWrite()

		ui.Watch(heightAnim.Settled, func(settled, _ bool) {
			settledSig.Set(settled)
		})

		type animSnap struct {
			m      measurement
			open   bool
			snap   bool
			target float32
		}
		readers.WatchSnapshot(func() animSnap {
			m := *measureMemo.Get()
			open := readOpen()
			snap := reduced.Get() || probe.Get() || winHidden.Get() || !winActive.Get() || !inView.Get()
			target := m.full
			if m.overflow && !open {
				target = m.preview
			}
			return animSnap{m: m, open: open, snap: snap, target: target}
		}, func(next, prev animSnap) {
			switch {
			case !next.m.primed || next.m != prev.m:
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
				return expanded == nil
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
					limit := float32(readLines()) * readFontSize(tok) * readLineHeight()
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

		bodyTextStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Font(readFont(tok)),
				s.FontSize(readFontSize(tok)),
				s.FontWeight(s.Regular),
				s.LineHeight(readLineHeight()),
			)
		})

		clip.Children(func() {
			ui.DynamicOn(readSelectable, func(sel bool) {
				var body ui.Element
				if dynamicValue {
					body = ui.Text(readValue)
				} else {
					body = ui.Text(staticValue)
				}
				body.PreserveSpaces().Style(bodyTextStyle)
				if sel {
					body.Selectable()
				} else {
					body.Unselectable()
				}
			})
		})

		var paintState fadePaintState
		readers.WatchSnapshot(func() fadeWatchSnap {
			m := *measureMemo.Get()
			tok := tokens.Get()
			bg := paintutil.Color(tok.Native, readers.Resolve(o.FadeBackground, o.FadeBackgroundFunc))
			if unclamped(m) {
				return fadeWatchSnap{}
			}
			h := heightAnim.Get()
			if h >= m.full {
				return fadeWatchSnap{}
			}
			fade := min(float32(1), (m.full-h)/max(1, m.fadeHeight))
			if bg.IsSet() && bg.A == 255 {
				return fadeWatchSnap{
					paint: fadePaintState{bg: bg, fade: fade, fadeHeight: m.fadeHeight},
				}
			}
			// Alpha-only mask using opaque control border coverage even when the
			// host overrides its canvas with a translucent color.
			start := max(float32(0), 1-m.fadeHeight/max(1, h))
			return fadeWatchSnap{
				maskOn:    true,
				maskFade:  fade,
				maskStart: start,
				maskColor: paintutil.Color(tok.Native, tok.Border.Control),
			}
		}, func(next, prev fadeWatchSnap) {
			if !clip.Valid() {
				return
			}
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
			} else if prev.maskOn {
				clip.Mask()
			}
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

		ui.Show(func() bool { return measureMemo.Get().overflow }, func() {
			label := func(value string, override func() string, key string) *ui.Memo[string] {
				return ui.NewMemo(func() string {
					if text := readers.Resolve(value, override); text != "" {
						return text
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				})
			}
			moreMemo := label(o.MoreLabel, o.MoreLabelFunc, "expandableTextMore")
			lessMemo := label(o.LessLabel, o.LessLabelFunc, "expandableTextLess")
			labelMemo := ui.NewMemo(func() string {
				if readOpen() {
					return lessMemo.Get()
				}
				return moreMemo.Get()
			})

			// One geometric progress keeps the label crossfade and chevron rotation
			// synchronized with the clip height, including mid-flight reversals and
			// reduced motion.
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

			labelWidthMemo := ui.NewMemo(func() float32 {
				tok := tokens.Get()
				_ = c.Locale()
				_ = c.Zoom()
				more, less := moreMemo.Get(), lessMemo.Get()
				attr := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Label))
				mw := c.ShapeText(more, attr, 0).Width
				lw := c.ShapeText(less, attr, 0).Width
				return max(mw, lw)
			})

			b := button.Button(labelMemo.Get, button.Options{
				Style: button.Style{
					Variant:          button.Quiet,
					Size:             button.Small,
					ReduceMotion:     o.ReduceMotion,
					ReduceMotionFunc: o.ReduceMotionFunc,
				},
				Content: func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Width(labelWidthMemo.Get())
					})).Children(func() {
						labelStyle := paintutil.LabelSize(tokens)
						// Reserve the wider label; only the button exposes a name.
						ui.Text(moreMemo.Get).Style(
							labelStyle,
							ui.LiveOpacity(func() float32 { return 1 - progressFn() }),
						).AccessHidden(true)
						ui.Text(lessMemo.Get).Style(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.Top(0),
							labelStyle,
							ui.LiveOpacity(progressFn),
						).AccessHidden(true)
					})
					ui.Icon(icons.ChevronDown()).Style(
						s.Size(12, 12),
						ui.LivePose(func() s.Transform {
							return s.Transform{Rotate: 180 * progressFn()}
						}),
					)
				},
			})
			b.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				borderW := float32(0)
				if tok.Traits.StrongBorders {
					borderW = theme.BorderWidthBase
				}
				return s.Of(
					s.AlignSelf(s.Start),
					s.Padding(2, 4),
					s.MarginStart(-4),
					s.Gap(5),
					s.BorderWidth(borderW),
					s.TextColor(tok.Text.Muted),
					s.Hover(s.TextColor(tok.Action.OnGhost)),
					s.Pressed(s.TextColor(tok.Action.OnGhost)),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})).Expanded(readOpen)

			guard := mount.GuardPress(b, probe, nil, nil)
			b.OnClick(func() {
				if expanded == nil || !guard.AllowClick() {
					return
				}
				expanded.Set(!expanded.Peek())
			})
		})
	})

	return root
}

func textShapeAttr(family string, size, leading float32) s.Attr {
	if family != "" {
		return s.Of(s.Font(family), s.FontSize(size), s.FontWeight(s.Regular), s.LineHeight(leading))
	}
	return s.Of(s.FontSize(size), s.FontWeight(s.Regular), s.LineHeight(leading))
}

func positive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}
