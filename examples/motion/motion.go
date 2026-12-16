// Package motionexamples contains canonical, compilable Mila UI motion usage examples.
package motionexamples

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

// PageTransitionModel holds host-owned state for PageTransition01.
type PageTransitionModel struct {
	Page *ui.Signal[string]
}

// PanelRevealModel holds host-owned state for PanelReveal01.
type PanelRevealModel struct {
	Open *ui.Signal[bool]
}

// TextMotionModel holds host-owned state for TextMotion01.
type TextMotionModel struct {
	ReplayCount *ui.Signal[int]
	Busy        *ui.Signal[bool]
	StatusLabel *ui.Signal[string]
	Count       *ui.Signal[int]
}

// MorphIcon01 demonstrates standalone two-state morphing icons and host button composition.
//
//mila:example MorphIcon-01
func MorphIcon01(open, playing *ui.Signal[bool]) {
	// open and playing are *ui.Signal[bool] values retained by the host.
	icons.Morph(icons.MorphMenu, open, icons.MorphOptions{
		Size: 24,
	})

	// Composed inside a host button that owns focus, actions, and accessible labels.
	button.Button("Toggle playback", button.Options{
		Style: button.Style{Variant: button.Primary, Size: button.Medium},
		Content: func() {
			icons.Morph(icons.MorphPlay, playing, icons.MorphOptions{
				Size:  theme.IconDefault,
				Color: theme.Color(func(tok *theme.Tokens) style.Color { return tok.Action.OnPrimary }),
			})
			ui.Text(func() string {
				if playing.Get() {
					return "Stop"
				}
				return "Play"
			}).Style(theme.TextRoleStyle(theme.TextBody), style.FontWeight(500))
		},
	}).Role(ui.RoleToggleButton).Checked(playing).OnClick(func() {
		playing.Set(!playing.Peek())
	})
}

// PageTransition01 demonstrates animated page transitions across keyed routes.
//
//mila:example PageTransition-01
func PageTransition01(model *PageTransitionModel, conversationPage, changesPage func()) {
	// Store the current page in model.Page, a *ui.Signal[string].
	pagetransition.Region(model.Page.Get, pagetransition.Options{
		Effect:    pagetransition.Slide,
		Direction: func() pagetransition.Direction { return pagetransition.Forward },
	}, func(page string) {
		switch page {
		case "conversation":
			conversationPage()
		case "changes":
			changesPage()
		}
	}).Style(style.Grow(1), style.MinHeight(0))
}

// PanelReveal01 demonstrates a push-mode side inspector panel retained while closed.
//
//mila:example PanelReveal-01
func PanelReveal01(model *PanelRevealModel, mainWorkspace, inspectorPanel func()) {
	// Store model.Open as a *ui.Signal[bool] to keep the inspector mounted while closed.
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch)).Direction(ui.LeftToRight).Children(func() {
		ui.Box().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			mainWorkspace()
		})
		motion.PanelReveal(model.Open, motion.PanelRevealOptions{
			Mode: motion.PanelRevealPush,
			Edge: motion.PanelEdgeRight,
			Size: 248,
		}, func() {
			inspectorPanel()
		})
	})
}

// ReversibleAction01 demonstrates a reversible archive row that collapses after commit settles.
//
//mila:example ReversibleAction-01
func ReversibleAction01(undo *undobutton.State, requestArchive func(uint64)) {
	// Retain undo (*undobutton.State) with the original item/window and call Reset on teardown.
	// Submit work only from OnCommit; on its UI-thread receipt call undo.Complete(ticket, err).
	tokens := theme.TokensOf()
	reduced := motion.Reduced()
	hidden := ui.Current().WindowHidden()
	amount := ui.NewAnimated(1, ui.Animation{Duration: 200 * time.Millisecond})

	row := ui.Row().Style(
		style.Width(style.Fill),
		style.MaxWidth(480),
		style.Align(style.Center),
		style.Padding(0, 8, 0, 14),
		style.Gap(12),
		style.Dynamic(func() style.Attr {
			tok := tokens.Get()
			bg, border := tok.Surface.Raised, tok.Border.Subtle
			switch tok.Mode {
			case theme.AppearanceDark:
				bg = tok.Surface.Subtle
			case theme.AppearanceBlack:
				bg, border = tok.Surface.Canvas, tok.Border.Base
			}
			if tok.HighContrast {
				border = tok.Border.Base
			}
			return style.Of(
				style.Background(bg),
				style.BorderWidth(theme.BorderWidthBase),
				style.BorderColor(border),
				style.Radius(tok.Radius.Card),
			)
		}),
		style.Dynamic(func() style.Attr {
			v := amount.Get()
			if v < 1 {
				return style.Of(style.Height(44*v), style.Overflow(style.ClipY), style.Opacity(v))
			}
			return style.Height(44)
		}),
	).Hidden(func() bool { return amount.Get() == 0 })

	row.Children(func() {
		ui.Text("Architecture and feature research").Style(
			style.Grow(1),
			style.MinWidth(0),
			style.SingleLine(true),
			style.Ellipsis("…"),
		)
		undobutton.Button(undo, "Archive", undobutton.Options{
			Style:        button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: true},
			Icon:         icons.Archive,
			Duration:     2500 * time.Millisecond,
			UndoLabel:    prop.Str("Undo archive"),
			BusyLabel:    prop.Str("Archiving"),
			SuccessLabel: prop.Str("Archived"),
			FailureLabel: prop.Str("Archive failed, retry"),
			OnCommit:     requestArchive,
		}).Style(style.AlignSelf(style.Center))
	})

	ui.Watch(func() [2]bool {
		return [2]bool{undo.Settled(), reduced.Get() || hidden.Get()}
	}, func(next, _ [2]bool) {
		target := float32(1)
		if next[0] {
			target = 0
		}
		if next[1] {
			amount.Jump(target)
		} else {
			amount.Set(target)
		}
	})
}

// TextMotion01 demonstrates BlurOutUp, TextShimmer, TextSwap, and NumericText primitives.
//
//mila:example TextMotion-01
func TextMotion01(model *TextMotionModel) {
	// Pass the replay counter signal getter as the key.
	motion.BlurOutUp("Calm motion, anchored in clarity", motion.BlurOutUpOptions{
		Key:  func() any { return model.ReplayCount.Get() },
		Mode: motion.BlurOutUpStaggered,
	}).Style(style.FontSize(22), style.FontWeight(600), style.TextColor(style.Palette.Text))

	// Busy status shimmer across English and short CJK phrases.
	motion.TextShimmer("Thinking…", motion.TextShimmerOptions{
		Active:         model.Busy.Get,
		Period:         motion.ShimmerPeriodDefault,
		BaseColor:      theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Muted }),
		HighlightColor: theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Primary }),
		FontSize:       14,
		SingleLine:     true,
	}).Role(ui.RoleStatus).Busy(model.Busy)

	// Bind model.StatusLabel to the current status signal.
	motion.TextSwap(model.StatusLabel, motion.TextSwapOptions{
		Direction: motion.TextSwapUp,
		Color:     func() style.Color { return style.Palette.Text },
	}).Style(style.FontSize(13))

	// Use model.Count.Set(next) to roll from the displayed value in either direction.
	motion.NumericText(
		func() string { return strconv.Itoa(model.Count.Get()) },
		func() float64 { return float64(model.Count.Get()) },
		motion.NumericOptions{Tempo: motion.NumericMetric},
	).Style(style.FontSize(24), style.FontWeight(600))
}
