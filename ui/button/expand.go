package button

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type expandWidths struct {
	textW, extra float32
}

func sameExpandWidths(a, b *expandWidths) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ExpandingIconButton is a native action which reveals its visible label on
// hover, focus, or when Style.Selected is true (smoothly collapsing back to
// icon-only when deselected). It executes on the first activation, including
// touch, and keeps a meaningful accessible name while collapsed.
// Text is capped at 200 DIPs; the tooltip retains the complete label.
func ExpandingIconButton[S ui.StringValue](label S, icon *ui.SVG, style Style) ui.Element {
	return mountExpandingIconButton(buttonface.Label(label), icon, style)
}

func mountExpandingIconButton(label buttonface.TextLabel, icon *ui.SVG, style Style) ui.Element {
	c := ui.Current()
	readLabel := label.Read
	style.IconOnly = true
	fs := faceStyle(style)
	reduced := motion.Reduced()

	b := ui.ButtonBase()
	tokens := paintutil.ObserveTheme(b)
	effDis := buttonface.ObserveDisabled(b)
	buttonface.StyleButton(b, fs, buttonface.StyleOpts{
		Tokens:    tokens,
		Reduced:   reduced,
		ApplySize: true,
		TabStop:   prop.True,
	})
	b.Style(s.AlignSelf(s.Start))
	buttonface.BindTextLabel(b, label)

	labelWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		return buttonface.MeasureLabelWidth(c, tok, readLabel(), buttonface.FontSize(tok, fs))
	})
	unavailable := func() bool {
		return prop.ReadBool(style.Busy) || effDis.Get()
	}

	_ = mountExpandingButton(b, tokens, reduced, style, readLabel, labelWidthMemo.Get, labelWidthMemo.Get, unavailable, nil, func() {
		if icon != nil {
			sz := style.Size.IconSize()
			ui.Icon(icon).Style(s.Width(sz), s.Height(sz)).AccessHidden(true)
		}
	})
	return b
}

func mountExpandingButton(
	b ui.Element,
	tokens ui.Reader[*theme.Tokens],
	reduced ui.Reader[bool],
	style Style,
	readShown func() string,
	readShownWidth func() float32,
	readReserveWidth func() float32,
	readUnavailable func() bool,
	forceExpand func() bool,
	icon func(),
) ui.Reader[bool] {
	gate := overlay.TrackAvailability(b, nil, nil)
	hovered := ui.NewSignal(false).OwnedWrite()
	paintutil.HoverLayer(b, 0, hovered.Set, nil)

	h := style.Size.Height()
	extraMemo := readers.MemoFunc(func() *expandWidths {
		tok := tokens.Get()
		textW := min(readReserveWidth(), 200)
		extra := textW + paintutil.NativeSpace(tok, 3)
		return &expandWidths{textW: textW, extra: extra}
	}, sameExpandWidths)

	scope := buttonface.CurrentExpansion()
	floating := func() bool { return style.Selected == nil && scope.Floating() }
	over, retain, preferStart := scope.HoldHover(hovered.Get)
	wanted := ui.NewMemo(func() bool {
		if floating() || readUnavailable() {
			return false
		}
		if forceExpand != nil && forceExpand() {
			return true
		}
		return prop.ReadBool(style.Selected) || over() || b.Focused()
	})

	fits := scope.Budget(h, func() float32 { return extraMemo.Get().extra }, wanted.Get)
	expandedMemo := wanted
	if scope != nil {
		expandedMemo = ui.NewMemo(func() bool { return wanted.Get() && fits() })
	}

	if retain != nil {
		// A disabled or space-constrained icon has displaced no neighbor.
		readers.WatchBool(func() bool { return hovered.Get() && expandedMemo.Get() }, func(open, _ bool) {
			if open {
				retain()
			}
		})
	}

	// Suppress the duplicate tooltip while the label is visibly expanded; keep
	// it when collapsed, disabled, or truncated beyond the 200-DIP cap.
	var hasCaption ui.Reader[bool]
	if scope != nil && style.Selected == nil {
		hasCaption = floatingCaption(b, tokens, style, readShown, readShownWidth, func() bool {
			if !floating() || readUnavailable() || !gate.Get().CanAct() {
				return false
			}
			return hovered.Get() || b.FocusVisible() || forceExpand != nil && forceExpand() && !scope.Hovered()
		}, preferStart, reduced)
	}
	tooltipShown := ui.NewMemo(func() bool {
		if floating() {
			return !hasCaption.Get()
		}
		return !expandedMemo.Get() || readShownWidth() > 200
	})
	b.Tooltip(func() string {
		if tooltipShown.Get() {
			return readShown()
		}
		return ""
	})

	initAmount := float32(0)
	if expandedMemo.Peek() {
		initAmount = 1
	}
	amount := ui.NewAnimated(initAmount, ui.Animation{Duration: theme.DurationNormal})
	buttonface.RegisterExpansion(func() bool { return expandedMemo.Get() || amount.Get() > 0 })

	readers.WatchInt(func() int {
		state := 0
		if expandedMemo.Get() {
			state |= 1
		}
		if !fits() || reduced.Get() || !gate.Get().CanAnimate() {
			state |= 2
		}
		return state
	}, func(next, _ int) {
		target := float32(0)
		if next&1 != 0 {
			target = 1
		}
		if next&2 != 0 {
			amount.Jump(target)
		} else {
			amount.Set(target)
		}
	})

	// Reverse in logical coordinates so an end-aligned row reveals the label
	// before the glyph in either writing direction.
	if scope.TowardStart() {
		b.Style(s.Reverse(true))
	}
	b.Style(s.Dynamic(func() s.Attr {
		extra := extraMemo.Get().extra
		return s.Of(
			s.Width(h+extra*amount.Get()),
			s.Padding(0),
			s.Gap(0),
		)
	}))

	b.Children(func() {
		ui.Box().Style(
			s.Width(h),
			s.Height(h),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).AccessHidden(true).Children(icon)

		caption := ui.Row().Style(
			s.Dynamic(func() s.Attr {
				extra := extraMemo.Get().extra
				return s.Width(extra * amount.Get())
			}),
			s.NoShrink(true),
			s.Overflow(s.ClipX),
			s.Align(s.Center),
			ui.LiveOpacity(amount),
		).AccessHidden(true).Hidden(floating)
		if scope.TowardStart() {
			caption.Style(s.Justify(s.End))
		}
		caption.Children(func() {
			text := ui.Text(readShown).Style(
				s.Dynamic(func() s.Attr {
					return s.Width(extraMemo.Get().textW)
				}),
				s.NoShrink(true),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			if scope.TowardStart() {
				text.Style(s.TextAlign(s.End))
			}
		})
	})
	return tooltipShown
}

var captionReveal = &ui.Transition{ClipInset: true, Animation: ui.Animation{Duration: theme.DurationNormal}}

// A caption continues the button face across the row without enlarging its
// native target. The anchor keeps its original icon, focus and click handlers.
func floatingCaption(b ui.Element, tokens ui.Reader[*theme.Tokens], style Style, label func() string, width func() float32, wanted, towardStart func() bool, reduced ui.Reader[bool]) ui.Reader[bool] {
	c := ui.Current()
	bounds := overlay.WatchAnchorLayout(b).Bounds()
	span := ui.NewMemo(func() float32 { return float32(math.Ceil(float64(width()))) + 2*theme.SpaceInline })
	side := ui.NewMemo(func() ui.Side {
		if !wanted() {
			return 0
		}
		r := bounds.Get()
		if r.Empty() {
			return 0
		}
		left, right := r.X, c.Size().Get().Width-r.X-r.W
		w := span.Get()
		if max(left, right) < w {
			return 0
		}
		rtl := mount.Direction(c, b) == ui.RightToLeft
		if left >= w && (right < w || towardStart() != rtl) {
			return ui.SideLeft
		}
		return ui.SideRight
	})
	fs := faceStyle(style)
	b.Style(s.Dynamic(func() s.Attr {
		dir := side.Get()
		if dir == 0 {
			return s.Attr{}
		}
		if b.FocusVisible() {
			return s.ZIndex(1)
		}
		r := buttonface.Radius(tokens.Get(), fs)
		if dir == ui.SideLeft {
			return s.Radius(0, r, r, 0)
		}
		return s.Radius(r, 0, 0, r)
	}))
	ui.DynamicOn(side.Get, func(dir ui.Side) {
		if dir == 0 {
			return
		}
		// AttachTo reserves its panel for input even when its content is
		// inert. A paint-only overlay lets adjacent buttons keep every hit.
		overlay.Owner(overlay.AnchorKey(b.ID()), func(layer ui.Element) {
			layer.IgnoreInput(true).AccessHidden(true)
			inset := s.Inset{Right: 100, Percent: true}
			if dir == ui.SideLeft {
				inset = s.Inset{Left: 100, Percent: true}
			}
			ui.Row().Style(
				s.Position(s.Absolute), s.Height(style.Size.Height()), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					if reduced.Get() {
						return ui.Animate(nil)
					}
					return s.Of(ui.Animate(captionReveal), s.Enter(s.ClipInset(inset)))
				}),
				s.Dynamic(func() s.Attr {
					r := bounds.Get()
					tok := tokens.Get()
					radius := buttonface.Radius(tok, fs)
					corners := s.Radius(0, radius, radius, 0)
					gap := float32(0)
					if b.FocusVisible() {
						gap = tok.Focus.Width + tok.Focus.Offset
					}
					w := span.Get() - gap
					x := r.X + r.W + gap
					if dir == ui.SideLeft {
						x = r.X - span.Get()
						corners = s.Radius(radius, 0, 0, radius)
					}
					if mount.Direction(c, b) == ui.RightToLeft {
						x = c.Size().Get().Width - x - w
					}
					face := buttonface.ResolveActionFace(tok, fs.Variant, true, false, false, true, false)
					return s.Of(s.Width(w), s.InsetStart(x), s.Top(r.Y), corners,
						s.Background(face.Background), s.TextColor(face.Ink),
						s.FontWeight(s.Medium), s.FontSize(buttonface.FontSize(tok, fs)))
				})).Children(func() {
				ui.Text(label).Style(s.SingleLine(true), s.NoShrink(true))
			})
		})
	})
	return ui.NewMemo(func() bool { return side.Get() != 0 })
}
