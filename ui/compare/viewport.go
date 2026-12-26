package compare

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		s.MaxWidth(comparecore.CornerLabelMaxWidthDIP),
	)
)

func resolveTokens(tokReader ui.Reader[*theme.Tokens]) *theme.Tokens {
	if tok := tokReader.Get(); tok != nil {
		return tok
	}
	return theme.TokensPtrFor(nil)
}

type dualViewportConfig struct {
	readShown       func() float32
	rtl             ui.Reader[bool]
	staticIgnore    bool
	onFocusTransfer func()
}

// renderDualViewport mounts both full-size aligned viewports inside root.
// Both callbacks mount once so host subtrees retain scroll and local state
// across transitions; a fully occluded layer becomes Invisible (zero paint,
// pointer, focus, and assistive exposure) while preserving its layout room.
// Complementary s.ClipInset percentages resolve against the current frame's
// laid-out width purely at paint and hit-test time (Made == 0, Measured == 0).
func renderDualViewport(cfg dualViewportConfig, before, after func()) {
	layoutMemo := ui.NewMemo(func() comparecore.DualViewportLayout {
		return comparecore.ComputeDualViewport(cfg.readShown(), cfg.rtl.Get())
	})
	renderViewportLayer("after", cfg, func() comparecore.ViewportLayer { return layoutMemo.Get().After }, after)
	renderViewportLayer("before", cfg, func() comparecore.ViewportLayer { return layoutMemo.Get().Before }, before)
}

func renderViewportLayer(
	key string,
	cfg dualViewportConfig,
	readLayer func() comparecore.ViewportLayer,
	body func(),
) {
	box := ui.Box().Key(key).Style(viewportLayerStyle)
	// InView observes poses and ancestor overflow, but not ClipInset.
	// Shift a passive sibling so its intersection with the root matches
	// this pane. It stays measurable when the pane is invisible.
	probe := ui.Box().IgnoreInput(true).AccessHidden(true).Style(viewportLayerStyle, ui.LivePose(func() s.Transform {
		in := readLayer().Insets
		return s.Transform{XPercent: in.Left - in.Right}
	}))
	visible := probe.InView(ui.InViewOptions{})
	size := probe.Size()
	hidden := ui.NewMemo(func() bool {
		// Both observations start at zero until the first layout.
		return readLayer().Invisible || !visible.Get() && size.Get().Width > 0
	})
	if cfg.staticIgnore {
		box.IgnoreInput(true)
		// Clear programmatic focus if a caller manually focuses inside a SurfaceDrag layer.
		readers.WatchBool(box.FocusWithin, func(focused, _ bool) {
			if focused && box.Valid() {
				mount.Blur(box)
				box.IgnoreInput(true)
				if cfg.onFocusTransfer != nil {
					cfg.onFocusTransfer()
				}
			}
		})
	} else {
		// Watch before binding s.Invisible so FocusWithin is sampled before
		// MyGo drops focus on the invisible transition.
		readers.WatchBool(hidden.Get, func(ignore, _ bool) {
			if !box.Valid() {
				return
			}
			wasFocused := ignore && ui.Untrack(box.FocusWithin)
			box.IgnoreInput(ignore)
			if wasFocused && cfg.onFocusTransfer != nil {
				cfg.onFocusTransfer()
			}
		})
	}

	box.AccessHidden(hidden).Style(
		s.Invisible(hidden),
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

	if body != nil {
		box.Children(body)
	}
}

func renderCornerLabels(
	rootSize ui.Reader[ui.Size],
	readShown func() float32,
	radius float32,
	rtl ui.Reader[bool],
	beforeLabel prop.Text,
	afterLabel prop.Text,
	tokReader ui.Reader[*theme.Tokens],
) {
	if beforeLabel == nil && afterLabel == nil {
		return
	}
	ui.Box().Key("labels").
		Style(paintutil.OverlayStyle).
		IgnoreInput(true).
		AccessHidden(true).
		Children(func() {
			if beforeLabel != nil {
				ui.Show(func() bool { return beforeLabel() != "" }, func() {
					mountCornerLabelPill("before-label", true, rootSize, readShown, radius, rtl, beforeLabel, tokReader)
				})
			}
			if afterLabel != nil {
				ui.Show(func() bool { return afterLabel() != "" }, func() {
					mountCornerLabelPill("after-label", false, rootSize, readShown, radius, rtl, afterLabel, tokReader)
				})
			}
		})
}

func mountCornerLabelPill(
	key string,
	leading bool,
	rootSize ui.Reader[ui.Size],
	readShown func() float32,
	radius float32,
	rtl ui.Reader[bool],
	readText func() string,
	tokReader ui.Reader[*theme.Tokens],
) {
	anchorAttr := s.Of(s.Top(comparecore.LabelInsetDIP), s.InsetEnd(comparecore.LabelInsetDIP))
	if leading {
		anchorAttr = s.Of(s.Top(comparecore.LabelInsetDIP), s.InsetStart(comparecore.LabelInsetDIP))
	}

	boundedText := ui.NewMemo(func() string {
		return comparecore.TruncateCornerLabel(readText())
	})

	pill := ui.Box().Key(key).Style(
		cornerPillBaseStyle,
		anchorAttr,
		s.Radius(func() float32 {
			tok := resolveTokens(tokReader)
			if radius > 0 {
				return max(tok.Radius.Small, theme.NestedRadius(radius, comparecore.LabelInsetDIP))
			}
			return tok.Radius.Control
		}),
		s.Background(func() s.Color {
			return resolveTokens(tokReader).Surface.Overlay
		}),
		s.BorderColor(func() s.Color {
			return resolveTokens(tokReader).Border.Floating
		}),
	)

	pillSize := pill.Size()
	pill.Style(ui.LiveOpacity(func() float32 {
		return comparecore.LabelVisibility(readShown(), rootSize.Get().Width, pillSize.Get().Width, leading, rtl.Get())
	}))

	pill.Children(func() {
		ui.Text(boundedText).Style(
			s.MinWidth(0),
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontSize(func() float32 { return resolveTokens(tokReader).Typography.Caption }),
			s.TextColor(func() s.Color { return resolveTokens(tokReader).Text.Primary }),
		)
	})
}
