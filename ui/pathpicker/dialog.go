package pathpicker

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathPickerDialog presents the full directory and file browser inside a
// native modal dialog with focus trapping, Escape and backdrop dismissal, and
// deterministic focus return. Key before calling, even while closed.
//
// Setting *open to true opens the dialog; explicit confirmation calls
// o.OnConfirm and closes *open, while Escape, backdrop clicks, and Cancel
// close *open and call o.OnCancel. Passing a nil open or nil state returns an
// empty element.
func PathPickerDialog(c *ui.Context, open *bool, state *State, o DialogOptions) ui.Element {
	if open == nil || state == nil {
		return ui.Element{}
	}
	owner := ui.Box(c).Absolute().Top(0).Left(0).Size(1, 0).PassThrough().AccessHidden(true).Disabled(o.Disabled)
	owner.Bind(&state.dialogOwner)
	mount.Bind(c, owner, "pathpicker-dialog-owner", state, (*State).dismissTransient)

	if !*open {
		if state.dialogWasOpen {
			state.dismissTransient()
		}
		return ui.Element{}
	}

	if c.WindowHidden() || owner.IsDisabled() || !overlay.WatchAnchorLayout(c, owner, owner, nil) {
		*open = false
		state.dismissTransient()
		return ui.Element{}
	}

	tok := theme.TokensOf(c)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	w, h := c.Size()
	wantW := uimath.FinitePositiveOr(o.Width, defaultDialogWidth)
	wantH := uimath.FinitePositiveOr(o.MaxHeight, defaultDialogHeight)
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

	face := tok.Surface.Overlay

	borderColor := tok.Border.Floating
	if tok.Mode == theme.AppearanceDark && !highContrast {
		borderColor = tok.Border.Base
	}
	if tok.Traits.StrokeElevation {
		borderColor = tok.OLEDFrameBorder(theme.OLEDFrameRest)
	}

	// The native panel lives in the window layer. A route can disable its
	// owner after building the panel but before an input action is delivered.
	available := func() bool {
		if current := c.Resolve(state.dialogOwner); current.Valid() {
			return !current.IsDisabled() && !c.WindowHidden()
		}
		// Navigation keys can request a load between builds.
		return !c.WindowHidden() && state.dialogOwner.Bounds(c).W > 0
	}
	accept := func() bool {
		if *open && available() {
			return true
		}
		*open = false
		state.dismissTransient()
		return false
	}
	dismiss := func() {
		if !accept() {
			return
		}
		*open = false
		state.dismissTransient()
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}

	type dialogOwnerGen struct {
		state *State
		gen   uint64
	}
	dlgOwner := ui.Local(owner, "pathpicker-dlg-owner", func() dialogOwnerGen {
		return dialogOwnerGen{state: state, gen: 1}
	})
	if dlgOwner.state != state {
		dlgOwner.state = state
		dlgOwner.gen++
	}
	panel := ui.DialogBase(c.Key("pathpicker-dlg-"+strconv.FormatUint(dlgOwner.gen, 10)), open, func(back, panel ui.Element) {
		back.AttachTo(owner, ui.AnchorTopLeft, ui.AnchorTopLeft).AttachEdgeMargin(0).
			Size(w, h).Background(tok.Surface.Scrim)
		panel.Modal()
		tok.ApplyFloatingFill(panel, face).
			Column().Width(dialogW).Height(dialogH).MinWidth(0).MinHeight(0).
			Label(title).Radius(tok.Radius.Panel).
			Border(theme.BorderWidthBase, borderColor).Clip()
		radius := tok.Radius.Panel
		if tok.Traits.SuppressShadows {
			panel.NoShadow()
		} else {
			tok.Shadow.Modal.Apply(panel)
			if tok.Mode == theme.AppearanceDark {
				highlight := tok.Border.Hairline
				panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if r.W > radius*2 {
						p.Line(r.X+radius, r.Y+1.5, r.X+r.W-radius, r.Y+1.5, 1, highlight)
					}
				})
			}
		}
	})

	// Detect native DialogBase dismissal (Escape or backdrop press).
	if !*open {
		if state.dialogWasOpen {
			state.dismissTransient()
			if available() && o.OnCancel != nil {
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
	browserOpts.OnConfirm = func(ev ConfirmEvent) {
		if !accept() {
			return
		}
		*open = false
		state.dismissTransient()
		if o.OnConfirm != nil {
			o.OnConfirm(ev)
		}
	}
	if o.OnCreateDirectory != nil {
		browserOpts.OnCreateDirectory = func(req CreateRequest) {
			if accept() {
				o.OnCreateDirectory(req)
			}
		}
	}
	if o.OnToggleFavorite != nil {
		browserOpts.OnToggleFavorite = func(path string, favorite bool) {
			if accept() {
				o.OnToggleFavorite(path, favorite)
			}
		}
	}
	if o.OnLoadDirectory != nil {
		browserOpts.OnLoadDirectory = func(req LoadRequest) {
			if accept() {
				o.OnLoadDirectory(req)
			} else if req.RequestID == state.dir.ActiveLoadReq {
				state.invalidateLoad()
				state.dir.Status = pathcore.LoadIdle
			}
		}
	}

	// Build descendants after DialogBase records the opener for return focus.
	return panel.Children(func() {
		renderBrowserSurface(c, state, browserOpts, true, autoFocus, dismiss)
	})
}
