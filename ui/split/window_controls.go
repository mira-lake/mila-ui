package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultWindowCaptionWidth    float32 = 46
	defaultWindowCaptionIconSize float32 = 13
)

// WindowControlsOptions configures standard desktop window caption controls
// (Minimize, Maximize/Restore, Close) for frameless ShellLayout headers.
// Leaving a callback nil disables its corresponding button cleanly.
type WindowControlsOptions struct {
	// ButtonWidth overrides each caption button width in DIPs. Zero uses 46 DIP.
	ButtonWidth float32
	// Maximized switches the middle button between Maximize and Restore.
	Maximized bool
	// MinimizeLabel, MaximizeLabel, RestoreLabel, and CloseLabel optionally
	// override the localized default accessible names and tooltips.
	MinimizeLabel string
	MaximizeLabel string
	RestoreLabel  string
	CloseLabel    string
	// OnMinimize, OnToggleMaximize, and OnClose run when their caption buttons
	// are activated.
	OnMinimize       func()
	OnToggleMaximize func()
	OnClose          func()
}

// WindowControls renders desktop Minimize, Maximize/Restore, and Close caption
// buttons stretched to fill the enclosing shell titlebar height.
func WindowControls(c *ui.Context, o WindowControlsOptions) ui.Element {
	btnW := o.ButtonWidth
	if btnW <= 0 {
		btnW = defaultWindowCaptionWidth
	}
	minLabel := o.MinimizeLabel
	if minLabel == "" {
		minLabel = i18n.Text(c, "windowControlMinimize", nil)
	}
	maxIcon := icons.Square()
	maxLabel := o.MaximizeLabel
	if o.Maximized {
		maxIcon = icons.Copy()
		maxLabel = o.RestoreLabel
		if maxLabel == "" {
			maxLabel = i18n.Text(c, "windowControlRestore", nil)
		}
	} else if maxLabel == "" {
		maxLabel = i18n.Text(c, "windowControlMaximize", nil)
	}
	closeLabel := o.CloseLabel
	if closeLabel == "" {
		closeLabel = i18n.Text(c, "windowControlClose", nil)
	}

	return ui.Row(c).Shrink(0).FillHeight().AlignItems(ui.Stretch).Children(func() {
		renderWindowCaptionButton(c, "win-min", btnW, minLabel, icons.Minus(), false, o.OnMinimize)
		renderWindowCaptionButton(c, "win-max", btnW, maxLabel, maxIcon, false, o.OnToggleMaximize)
		renderWindowCaptionButton(c, "win-close", btnW, closeLabel, icons.X(), true, o.OnClose)
	})
}

func renderWindowCaptionButton(c *ui.Context, key string, width float32, label string, icon *ui.SVG, danger bool, onClick func()) {
	tok := theme.TokensOf(c)
	c.Key(key)
	disabled := onClick == nil
	btn := ui.ButtonBase(c).Width(width).FillHeight().Shrink(0).
		Center().Label(label).Tooltip(label).
		Disabled(disabled).DimDisabled(false)
	unavailable := disabled || btn.IsDisabled()
	tok.ConfigureFocusRing(btn, false)

	iconCol := tok.Text.Secondary
	if unavailable {
		iconCol = tok.Disabled.Icon
	} else {
		btn.Cursor(ui.CursorPointer)
		hovered := btn.Hovered()
		pressed := btn.Pressed()
		switch {
		case danger && pressed:
			btn.Background(tok.Status.Danger.FillPressed)
			iconCol = tok.Status.Danger.OnFill
		case danger && hovered:
			btn.Background(tok.Status.Danger.Fill)
			iconCol = tok.Status.Danger.OnFill
		case pressed:
			btn.Background(tok.Action.GhostPressed)
			iconCol = tok.Text.Primary
		case hovered:
			btn.Background(tok.Action.GhostHover)
			iconCol = tok.Text.Primary
		}
		btn.OnClick(onClick)
	}

	btn.Children(func() {
		ui.Icon(c, icon).Size(defaultWindowCaptionIconSize, defaultWindowCaptionIconSize).
			TextColor(iconCol).AccessHidden(true)
	})
}
