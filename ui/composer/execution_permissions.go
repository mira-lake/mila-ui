package composer

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderExecutionPermissions(c *ui.Context, o ExecutionOptions, narrow bool) {
	tok := composerTokens(c, o.Appearance)
	permLabel := i18n.Text(c, "composerPermissionLabel", nil)

	c.Key("exec-perm-section")
	ui.Column(c).FillWidth().MinWidth(0).Gap(7).Children(func() {
		ui.Text(c, permLabel).
			FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()

		// Up to 3 permissions on desktop: sleek single-row segmented bar.
		if len(o.Permissions) <= 3 && !narrow {
			permID := o.PermissionID
			segOpts := make([]segmented.SegmentOption, 0, len(o.Permissions))
			for _, p := range o.Permissions {
				lbl := p.ShortLabel
				if lbl == "" {
					lbl = p.Label
				}
				segOpts = append(segOpts, segmented.SegmentOption{
					ID:          p.ID,
					Label:       lbl,
					Description: p.Description,
					Icon:        p.Icon,
					Disabled:    p.Disabled,
				})
			}
			c.Key("exec-perm-segmented")
			segmented.Segmented(c, &permID, segOpts, segmented.Options{
				Label:        permLabel,
				Size:         button.Small,
				Block:        true,
				Disabled:     o.Disabled,
				ReduceMotion: o.ReduceMotion,
				OnChange: func(id string) {
					if o.OnPermissionChange != nil {
						o.OnPermissionChange(id)
					}
				},
			})
			return
		}

		// 4+ permissions (e.g. Read-only / Ask / Auto Review / Full Access) or narrow width:
		// crisp 2-column radio tile grid so full names never truncate or wrap awkwardly.
		permID := o.PermissionID
		c.Key("exec-perm-grid")
		group := ui.RadioGroup(c, func() {}).Label(permLabel).Column().FillWidth().MinWidth(0).Gap(6).
			Disabled(o.Disabled).DimDisabled(false)
		group.Children(func() {
			for i := 0; i < len(o.Permissions); i += 2 {
				c.Key(fmt.Sprintf("perm-row-%d", i/2))
				ui.Row(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					renderExecutionPermTile(c, &permID, o.Permissions[i], o)
					if i+1 < len(o.Permissions) {
						renderExecutionPermTile(c, &permID, o.Permissions[i+1], o)
					} else {
						ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
					}
				})
			}
		})
	})
}

func renderExecutionPermTile(c *ui.Context, selected *string, p ExecutionPermission, o ExecutionOptions) {
	tok := composerTokens(c, o.Appearance)
	active := *selected == p.ID
	disabled := o.Disabled || p.Disabled

	// Prefer clear full Label in the 2-column grid (falling back to ShortLabel).
	display := p.Label
	if display == "" {
		display = p.ShortLabel
	}

	c.Key(p.ID)
	tile := ui.RadioBase(c, selected, p.ID).
		Row().
		Grow(1).MinWidth(0).
		Height(32).
		Padding(0, 9).
		Gap(6).
		Radius(tok.Radius.Control).
		AlignItems(ui.Center).
		Justify(ui.Start).
		Disabled(disabled).
		Label(display).
		Description(p.Description)

	bg := tok.Surface.Base
	border := tok.Border.Control
	fg := tok.Text.Muted
	iconColor := tok.Text.Muted
	weight := 400

	if active {
		weight = 600
		tone := executionPermissionTone(tok, p.Tone)
		bg, border, fg, iconColor = tone.Surface, tone.Border, tone.Text, tone.Text
	} else if !disabled {
		tile.Cursor(ui.CursorPointer)
		if tile.Pressed() {
			bg = tok.Surface.Pressed
			fg = tok.Text.Primary
		} else if tile.Hovered() || tile.Focused() {
			bg = tok.Surface.Hover
			border = tok.Border.Base
			fg = tok.Text.Primary
			iconColor = tok.Text.Secondary
		}
	}
	if disabled {
		tile.Opacity(0.5)
	}
	tile.Background(bg).Border(1, border)
	oledControl(tok, tile, true, active)

	if !disabled && o.OnPermissionChange != nil {
		pid := p.ID
		tile.OnChange(func() {
			o.OnPermissionChange(pid)
		})
	}

	tile.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(13, 13).TextColor(iconColor).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, display).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).FontWeight(weight).TextColor(fg).SingleLine().Ellipsis("…").AccessHidden(true)
		if active {
			checkColor := iconColor
			if p.Tone == PermissionToneMuted {
				checkColor = tok.Text.Muted
			}
			ui.Icon(c, icons.Check()).Size(12, 12).TextColor(checkColor).Shrink(0).AccessHidden(true)
		}
	})
}

func findExecutionPermission(perms []ExecutionPermission, id string) (ExecutionPermission, bool) {
	for _, p := range perms {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return ExecutionPermission{}, false
}

func executionPermissionTone(tok theme.Tokens, tone ExecutionPermissionTone) theme.Tone {
	switch tone {
	case PermissionToneWarning:
		return tok.Status.Warning
	case PermissionToneDanger:
		return tok.Status.Danger
	case PermissionToneMuted:
		return tok.Status.Neutral
	default:
		return tok.Status.Info
	}
}
