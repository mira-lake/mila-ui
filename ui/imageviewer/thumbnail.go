package imageviewer

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Thumbnail renders an accessible single-image trigger card that binds a live
// ui.Handle for continuous open/close flight and opens state on activation.
// Key before calling when rendering multiple independent triggers. A nil state
// renders the trigger card without opening a viewer on activation.
func Thumbnail(c *ui.Context, state *State, item Item, o ThumbnailOptions) ui.Element {
	styleTokens := theme.TokensOf(c)
	w, h := o.Width, o.Height
	if !uimath.FinitePositive(w) {
		w = 240
	}
	if !uimath.FinitePositive(h) {
		h = 156
	}
	radius := o.Radius
	if !uimath.FinitePositive(radius) {
		radius = styleTokens.Radius.Panel
	}
	label := o.Label
	if label == "" {
		if item.Title != "" {
			label = i18n.Text(c, "imageViewerOpenNamed", map[string]any{"title": item.Title})
		} else {
			label = i18n.Text(c, "imageViewerOpen", nil)
		}
	}

	tok := theme.TokensOf(c)
	btn := ui.ButtonBase(c).
		Size(w, h).
		Padding(0).
		Radius(radius).
		Clip().
		Center().
		Label(label)
	if item.Caption != "" {
		btn.Description(item.Caption)
	} else if item.Metadata != "" {
		btn.Description(item.Metadata)
	}

	trigger := item.Trigger
	if trigger == nil {
		trigger = handlepool.Local(c, btn, "viewer-trigger")
	}
	btn.Bind(trigger)

	disabled := o.Disabled || state == nil || item.Image == nil
	if disabled {
		btn.Disabled(true)
	} else {
		btn.Cursor(ui.CursorZoomIn)
	}

	border := tok.Border.Control
	bg := tok.Surface.Base
	hovered := !disabled && btn.Hovered()
	pressed := !disabled && btn.Pressed()
	if pressed {
		border = tok.Selection.Border
		bg = tok.Action.SecondaryPressed
	} else if hovered {
		border = tok.Border.Strong
		bg = tok.Action.SecondaryHover
	}
	tok.ConfigureFocusRing(btn.Background(bg).Border(1, border), false)
	if !motion.Reduced(c, o.ReduceMotion) {
		btn.Transition(ui.ElementTransition{Colors: true, Duration: 140 * time.Millisecond})
	}

	isLifted := state != nil && state.open && state.paintedOpen && state.item.Image != nil &&
		(state.item.Trigger == trigger || (item.Origin != (Origin{}) && state.item.Origin == item.Origin))

	btn.Children(func() {
		if item.Image != nil {
			img := ui.Image(c, item.Image).Fill().Fit(o.Fit)
			if isLifted {
				img.Opacity(0)
			}
		} else {
			ui.Text(c, i18n.Text(c, "imageViewerUnavailable", nil)).
				FontSize(styleTokens.Typography.Caption).
				TextColor(tok.Text.Muted)
		}
		if !disabled && !isLifted {
			media := mediaTokens(&tok)
			badgeBg := media.Surface.Raised
			if hovered || pressed {
				badgeBg = media.Action.SecondaryPressed
			}
			ui.Box(c).
				Absolute().End(8).Bottom(8).
				Size(26, 26).Radius(styleTokens.Radius.Control).Center().
				Background(badgeBg).
				Border(1, media.Border.Control).
				IgnoreInput(true).
				AccessHidden(true).
				Children(func() {
					ui.Icon(c, icons.ZoomIn()).Size(14, 14).TextColor(media.Text.Primary)
				})
		}
	})

	if !disabled {
		openItem := item
		openItem.Trigger = trigger
		btn.OnClick(func() {
			req := state.Open(openItem)
			if o.OnOpen != nil {
				o.OnOpen(req)
			}
		})
	}
	return btn
}
