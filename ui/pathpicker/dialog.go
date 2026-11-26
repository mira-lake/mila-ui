package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathPickerDialog presents the full directory and file browser inside a
// native modal dialog with focus trapping, Escape and backdrop dismissal, and
// deterministic focus return. Key before calling, even while closed.
//
// Setting *open to true opens the dialog; explicit confirmation calls
// o.OnConfirm and closes *open, while Escape, backdrop clicks, and Cancel
// close *open and call o.OnCancel.
func PathPickerDialog(c *ui.Context, open *bool, state *State, o DialogOptions) ui.Element {
	if open == nil || state == nil {
		return ui.Element{}
	}
	owner := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 0).PassThrough().AccessHidden(true)
	mount.Bind(c, owner, "pathpicker-dialog-owner", state, (*State).dismissTransient)

	if !*open || c.WindowHidden() || owner.IsDisabled() || o.Disabled {
		if state.dialogWasOpen {
			state.dialogWasOpen = false
			state.creatingOpen = false
			state.createPending = false
		}
		if c.WindowHidden() || owner.IsDisabled() {
			*open = false
		}
		return ui.Element{}
	}

	if !overlay.WatchAnchorLayout(c, owner, owner, nil) {
		return ui.Element{}
	}

	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	w, h := c.Size()
	wantW := finitePositive(o.Width, defaultDialogWidth)
	wantH := finitePositive(o.MaxHeight, defaultDialogHeight)
	dialogW := min(wantW, max(0, w-24))
	dialogH := min(wantH, max(0, h-24))

	title := o.Title
	if title == "" {
		if o.Mode == ModeFile {
			title = i18n.Text(c, "pathPickerTitleFile", nil)
		} else {
			title = i18n.Text(c, "pathPickerTitleDir", nil)
		}
	}

	var appearances []*theme.Appearance
	if o.Appearance != nil {
		appearances = []*theme.Appearance{o.Appearance}
	}

	borderColor := tok.Border.Floating
	if highContrast || tok.Mode == theme.AppearanceDark {
		borderColor = tok.Border.Base
	}
	var oledSpec theme.CornerBracketSpec
	if tok.Mode == theme.AppearanceBlack {
		oledSpec = tok.OLEDCornerSpec(true, theme.CornerBracketRest)
		borderColor = oledSpec.MidBorder
	}

	dismiss := func() {
		if !*open {
			return
		}
		*open = false
		state.dialogWasOpen = false
		state.creatingOpen = false
		state.createPending = false
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}

	panel := ui.DialogBase(c.Key(state), open, func(back, panel ui.Element) {
		back.AttachTo(owner, ui.AnchorTopLeft, ui.AnchorTopLeft).AttachEdgeMargin(0).
			Size(w, h).Background(tok.Surface.Scrim)
		panel.Modal()
		tok.ApplyFloatingFill(panel, theme.OverlayColor(tok.Surface.Overlay, appearances)).
			Column().Width(dialogW).Height(dialogH).MinWidth(0).MinHeight(0).
			Label(title).Radius(theme.RadiusPanel).
			Border(theme.BorderWidthBase, borderColor).Clip()
		if tok.Mode == theme.AppearanceBlack {
			panel.NoShadow().DrawOver(func(p *ui.Painter, r ui.Rect) {
				theme.PaintCornerBrackets(p, r, theme.RadiusPanel, oledSpec)
			})
		} else {
			tok.Shadow.Modal.Apply(panel)
			if tok.Mode == theme.AppearanceDark {
				highlight := tok.Border.Hairline
				panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if r.W > theme.RadiusPanel*2 {
						p.Line(r.X+theme.RadiusPanel, r.Y+1.5, r.X+r.W-theme.RadiusPanel, r.Y+1.5, 1, highlight)
					}
				})
			}
		}
	})

	// Detect native DialogBase dismissal (Escape or backdrop press).
	if !*open {
		if state.dialogWasOpen {
			state.dialogWasOpen = false
			state.creatingOpen = false
			state.createPending = false
			if o.OnCancel != nil {
				o.OnCancel()
			}
		}
		return panel
	}

	autoFocus := !state.dialogWasOpen || state.dialogAutoFocus
	state.dialogWasOpen = true
	state.dialogAutoFocus = false

	browserOpts := o.Options
	browserOpts.Width = dialogW
	browserOpts.Height = dialogH
	browserOpts.HideFooter = false
	origConfirm := o.OnConfirm
	browserOpts.OnConfirm = func(ev ConfirmEvent) {
		*open = false
		state.dialogWasOpen = false
		if origConfirm != nil {
			origConfirm(ev)
		}
	}

	// Build descendants after DialogBase records the opener for return focus.
	return panel.Children(func() {
		renderBrowserSurface(c, state, browserOpts, true, autoFocus, dismiss)
	})
}
