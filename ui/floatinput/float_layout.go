package floatinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatSizeClass(size theme.ControlSize) inputcore.FloatSizeClass {
	switch size {
	case theme.ControlSmall:
		return inputcore.FloatSizeSmall
	case theme.ControlLarge:
		return inputcore.FloatSizeLarge
	default:
		return inputcore.FloatSizeDefault
	}
}

// floatMetrics holds only the geometry shared by the frame, editor and
// decorations. The notch itself follows the laid-out text at paint time.
type floatMetrics struct {
	frameH       float32
	innerH       float32
	editorPadTop float32
	editorPadBot float32
	labelY       float32
	raisedInset  float32
	insets       func() *floatInsets
	revealSide   float32
}

type floatInsets struct {
	padStart  float32
	restStart float32
	restEnd   float32
	trail     inputcore.FloatTrailingLayout
}

func floatMeasure(size theme.ControlSize, app inputframe.Appearance, notched bool, leading, end func() *ui.SVG, reveal bool) *floatMetrics {
	m := &floatMetrics{frameH: size.Height()}
	if notched {
		m.labelY = inputcore.FloatNotchOffsetY(size.Height(), theme.BorderWidthBase, size == theme.ControlSmall, app == inputframe.Underlined)
	} else {
		inside := inputcore.FloatInsideMetrics(floatSizeClass(size))
		m.frameH = inside.Height
		m.editorPadTop, m.editorPadBot = inside.EditorPadTop, inside.EditorPadBot
		m.labelY = inside.LabelOffsetY
	}

	m.innerH = m.frameH
	var side float32
	switch app {
	case inputframe.Borderless:
	case inputframe.Underlined:
		m.innerH -= theme.BorderWidthBase
	default:
		m.innerH -= theme.BorderWidthBase * 2
		side = theme.BorderWidthBase
	}
	m.raisedInset = side + inputcore.FloatHorizontalPad
	trailing := func(hasIcon bool) inputcore.FloatTrailingLayout {
		return inputcore.ComputeFloatTrailingLayout(size.Height(), size.IconSize(), theme.SpaceInline, hasIcon, reveal)
	}
	base := floatInsets{padStart: inputcore.FloatHorizontalPad, restStart: m.raisedInset, trail: trailing(false)}
	base.restEnd = side + base.trail.TotalEndInset
	m.revealSide = base.trail.RevealSide
	if leading == nil && end == nil {
		m.insets = func() *floatInsets { return &base }
	} else {
		m.insets = ui.NewMemoFunc(func() *floatInsets {
			in := base
			if leading != nil && leading() != nil {
				in.padStart = 0
				in.restStart += size.IconSize() + inputcore.FloatIconGap
			}
			if end != nil && end() != nil {
				in.trail = trailing(true)
				in.restEnd = side + in.trail.TotalEndInset
			}
			return &in
		}, func(a, b *floatInsets) bool { return *a == *b }).Get
	}
	return m
}

type floatLabel struct {
	text    prop.Text
	metrics *floatMetrics
	rtl     ui.Reader[bool]
	state   inputframe.FieldState
	motion  floatMotion
}

func (l floatLabel) inside() {
	l.overlay(func() s.Attr {
		in := l.metrics.insets()
		return s.Of(s.InsetStart(in.padStart), s.InsetEnd(in.trail.EditorPadEnd))
	}, func() inputcore.FloatLabelTransform {
		return inputcore.ComputeFloatInsideLabelTransform(l.motion.lift.Get(), l.metrics.labelY, l.rtl.Get())
	})
}

func (l floatLabel) notch(current *ui.Element) {
	// Keep the narrower text lane in both directions until the label has
	// cleared the icons. Only crossing the endpoint changes layout.
	raised := ui.NewMemo(func() bool { return l.motion.lift.Get() >= 1 })
	label := l.overlay(func() s.Attr {
		end := l.metrics.raisedInset
		if !raised.Get() {
			in := l.metrics.insets()
			shift := in.restStart - l.metrics.raisedInset
			end = max(float32(0), in.restEnd+shift)
		}
		return s.Of(s.InsetStart(l.metrics.raisedInset), s.InsetEnd(end))
	}, func() inputcore.FloatLabelTransform {
		in := l.metrics.insets()
		return inputcore.ComputeFloatNotchLabelTransform(
			l.motion.lift.Get(), l.metrics.labelY, l.metrics.raisedInset, l.metrics.raisedInset, in.restStart, in.restEnd, l.rtl.Get(),
		)
	})
	*current = label
	ui.OnCleanup(func() {
		if *current == label {
			*current = ui.Element{}
		}
	})
}

func (l floatLabel) overlay(insets func() s.Attr, pose func() inputcore.FloatLabelTransform) ui.Element {
	var label ui.Element
	ui.Row().BaseStyle(floatLabelOverlayBase).
		PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
		Style(s.Dynamic(insets)).Children(func() {
		label = ui.Text(l.text)
		label.BaseStyle(floatLabelTextBase).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).
			Style(
				paintutil.BodySize(l.state.Tokens),
				s.Dynamic(func() s.Attr { return l.color() }),
				ui.LivePose(func() s.Transform {
					tr := pose()
					return s.Transform{
						X: tr.TranslateX, Y: tr.OffsetY,
						ScaleX: tr.Scale, ScaleY: tr.Scale,
						OriginX: s.Frac(tr.OriginX), OriginY: s.Frac(0.5),
					}
				}),
			)
	})
	return label
}

func (l floatLabel) color() s.Attr {
	tok := l.state.Tokens.Get()
	rest := blendFloatColor(tok, tok.Text.Muted, tok.Text.Secondary, l.motion.lift.Get())
	return floatAccent(l.state, tok, rest, tok.Disabled.Text, l.motion.focus.Get())
}

// floatAccent is shared by the label and leading icon. The trailing icon
// keeps its resting tint on focus.
func floatAccent(state inputframe.FieldState, tok *theme.Tokens, rest, disabled s.Color, focus float32) s.Attr {
	active := tok.Action.InlineText
	if state.Invalid.Get() {
		rest, active = tok.Status.Danger.Text, tok.Status.Danger.Text
	}
	if state.Disabled.Get() {
		rest, active = disabled, disabled
	}
	return s.Of(
		s.TextColor(blendFloatColor(tok, rest, active, focus)),
		s.Disabled(s.TextColor(disabled)),
	)
}
