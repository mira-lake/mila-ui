package compare

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	viewportLayerStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(0),
		s.MinHeight(0),
	)
	cornerPillBaseStyle = s.Of(
		s.Position(s.Absolute),
		s.Padding(4, 10),
		s.BorderWidth(theme.BorderWidthBase),
	)
)

// renderDualViewport mounts both full-size aligned viewports inside root.
// Both callbacks mount once so host subtrees retain scroll and local state
// across transitions; a fully occluded layer becomes Invisible (zero paint,
// pointer, focus, and assistive exposure) while preserving its layout room.
// Complementary s.ClipInset percentages resolve against the current frame's
// laid-out width purely at paint and hit-test time (Made == 0, Measured == 0).
func renderDualViewport(
	readShown func() float32,
	rtl ui.Reader[bool],
	readIgnoreInput func() bool,
	staticIgnore bool,
	before, after func(),
) {
	layoutMemo := ui.NewMemoFunc(func() *comparecore.DualViewportLayout {
		layout := comparecore.ComputeDualViewport(readShown(), rtl.Get())
		return &layout
	}, func(a, b *comparecore.DualViewportLayout) bool { return *a == *b })
	renderViewportLayer("after", func() comparecore.ViewportLayer { return layoutMemo.Get().After }, readIgnoreInput, staticIgnore, after)
	renderViewportLayer("before", func() comparecore.ViewportLayer { return layoutMemo.Get().Before }, readIgnoreInput, staticIgnore, before)
}

func renderViewportLayer(
	key string,
	readLayer func() comparecore.ViewportLayer,
	readIgnoreInput func() bool,
	staticIgnore bool,
	body func(),
) {
	box := ui.Box().Key(key).Style(
		viewportLayerStyle,
		s.Invisible(func() bool {
			return readLayer().Invisible
		}),
		s.ClipInset(func() s.Inset {
			layer := readLayer()
			if layer.Invisible || !layer.Clipped {
				return s.Inset{}
			}
			in := layer.Insets
			return s.Inset{
				Top:     in.Top,
				Right:   in.Right,
				Bottom:  in.Bottom,
				Left:    in.Left,
				Percent: true,
			}
		}),
	)
	if readIgnoreInput != nil {
		box.IgnoreInput(func() bool {
			layer := readLayer()
			if layer.Invisible {
				return false
			}
			return readIgnoreInput()
		})
	} else if staticIgnore {
		box.IgnoreInput(true)
	}
	box.Children(func() {
		if body != nil {
			body()
		}
	})
}

func renderCornerLabels(
	rootSize ui.Reader[ui.Size],
	readShown func() float32,
	readRadius func() float32,
	rtl ui.Reader[bool],
	readBefore func() string,
	beforeDyn bool,
	readAfter func() string,
	afterDyn bool,
	tokReader ui.Reader[*theme.Tokens],
) {
	if !beforeDyn && !afterDyn && readBefore() == "" && readAfter() == "" {
		return
	}
	ui.Box().Key("labels").
		Style(paintutil.OverlayStyle).
		IgnoreInput(true).
		AccessHidden(true).
		Children(func() {
			if beforeDyn {
				ui.Show(func() bool { return readBefore() != "" }, func() {
					mountCornerLabelPill("before-label", true, rootSize, readShown, readRadius, rtl, readBefore, true, tokReader)
				})
			} else if label := readBefore(); label != "" {
				mountCornerLabelPill("before-label", true, rootSize, readShown, readRadius, rtl, func() string { return label }, false, tokReader)
			}
			if afterDyn {
				ui.Show(func() bool { return readAfter() != "" }, func() {
					mountCornerLabelPill("after-label", false, rootSize, readShown, readRadius, rtl, readAfter, true, tokReader)
				})
			} else if label := readAfter(); label != "" {
				mountCornerLabelPill("after-label", false, rootSize, readShown, readRadius, rtl, func() string { return label }, false, tokReader)
			}
		})
}

func mountCornerLabelPill(
	key string,
	leading bool,
	rootSize ui.Reader[ui.Size],
	readShown func() float32,
	readRadius func() float32,
	rtl ui.Reader[bool],
	readText func() string,
	textDyn bool,
	tokReader ui.Reader[*theme.Tokens],
) {
	anchorAttr := s.Of(s.Top(comparecore.LabelInsetDIP), s.InsetEnd(comparecore.LabelInsetDIP))
	if leading {
		anchorAttr = s.Of(s.Top(comparecore.LabelInsetDIP), s.InsetStart(comparecore.LabelInsetDIP))
	}

	pill := ui.Box().Key(key).Style(
		cornerPillBaseStyle,
		anchorAttr,
		s.Dynamic(func() s.Attr {
			tok := tokReader.Get()
			if tok == nil {
				tok = theme.TokensPtrFor(nil)
			}
			radius := comparecore.SanitizeRadius(readRadius())
			pillRadius := tok.Radius.Control
			if radius > 0 {
				pillRadius = max(tok.Radius.Small, theme.NestedRadius(radius, comparecore.LabelInsetDIP))
			}
			border := tok.Border.Floating
			if tok.HighContrast {
				border = tok.Border.Strong
			}
			return s.Of(
				s.Radius(pillRadius),
				s.Background(tok.Surface.Overlay),
				s.BorderColor(border),
			)
		}),
	)

	pillSize := pill.Size()
	pill.Style(ui.LiveOpacity(func() float32 {
		return comparecore.LabelVisibility(readShown(), rootSize.Get().Width, pillSize.Get().Width, leading, rtl.Get())
	}))

	pill.Children(func() {
		textStyle := s.Of(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokReader.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tok.Text.Primary),
				)
			}),
		)
		if textDyn {
			ui.Text(readText).Style(textStyle)
		} else {
			ui.Text(readText()).Style(textStyle)
		}
	})
}
