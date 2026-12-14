package composer

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderExecutionPermissions(o ExecutionOptions, useSegments bool) {
	permLabel := i18n.Text("composerPermissionLabel", nil)
	permID := ui.NewSignal(o.PermissionID)
	// A native change is a request. Only the host can publish a new permission.
	request := func(id string) {
		permID.Set(o.PermissionID)
		if o.OnPermissionChange != nil {
			o.OnPermissionChange(id)
		}
	}

	ui.Column().Key("exec-perm-section").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7)).Children(func() {
		ui.Text(permLabel).
			Style(theme.Style(captionMuted), s.FontWeight(500), s.SingleLine(true))

		// Up to 3 permissions on desktop: sleek single-row segmented bar.
		if useSegments {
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

			c := ui.Current()
			buildSeg := func() {
				segmented.Segmented(permID, segOpts, segmented.Options{
					Label:    i18n.Live(c, "composerPermissionLabel"),
					Size:     button.Small,
					Block:    true,
					OnChange: request,
				}).Disabled(o.Disabled)
			}
			if o.ReduceMotion {
				theme.WithReducedMotion(readers.FlagOf(prop.True), buildSeg).Style(s.Width(s.Fill), s.MinWidth(0))
			} else {
				buildSeg()
			}
			return
		}

		// 4+ permissions (e.g. Read-only / Ask / Auto Review / Full Access) or narrow width:
		// crisp 2-column radio tile grid so full names never truncate or wrap awkwardly.
		ui.RadioGroup(func() {
			for i := 0; i < len(o.Permissions); i += 2 {
				ui.Row().Key(fmt.Sprintf("perm-row-%d", i/2)).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
					renderExecutionPermTile(permID, o.Permissions[i], o.Disabled, request)
					if i+1 < len(o.Permissions) {
						renderExecutionPermTile(permID, o.Permissions[i+1], o.Disabled, request)
					} else {
						ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
					}
				})
			}
		}).Label(permLabel).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).
			Disabled(o.Disabled).DimDisabled(false)
	})
}

func renderExecutionPermTile(selected *ui.Signal[string], p ExecutionPermission, groupDisabled bool, request func(string)) {
	tokens := theme.TokensOf()
	active := selected.Peek() == p.ID
	disabled := groupDisabled || p.Disabled

	// Prefer clear full Label in the 2-column grid (falling back to ShortLabel).
	display := p.Label
	if display == "" {
		display = p.ShortLabel
	}

	tile := ui.RadioBase(selected, p.ID).
		Style(s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0), s.Height(32), s.Padding(0, 9), s.Gap(6), s.Align(s.Center), s.Justify(s.Start)).
		Disabled(disabled).
		Label(display).
		Description(p.Description)

	if disabled {
		tile.Style(ui.LiveOpacity(0.5))
	} else if !active {
		tile.Style(s.Cursor(s.CursorPointer))
	}
	tile.Style(s.BorderWidth(1), s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		bg, border, fg := tok.Surface.Base, tok.Border.Control, tok.Text.Muted
		var hover s.Attr
		if active {
			tone := executionPermissionTone(*tok, p.Tone)
			bg, border, fg = tone.Surface, tone.Border, tone.Text
		} else if !disabled {
			hover = s.Of(s.Hover(s.Background(tok.RestingSurface(tok.Surface.Hover)), s.BorderColor(tok.Border.Base)), s.Pressed(s.Background(tok.RestingSurface(tok.Surface.Pressed))))
		}
		return s.Of(s.Radius(tok.Radius.Control), s.Background(bg), s.BorderColor(border), s.TextColor(fg), s.FontSize(tok.Typography.Caption), hover)
	}))
	bindOLEDControl(tokens, tile, true, active)

	if !disabled {
		tile.OnChange(func() { request(p.ID) })
	}

	tile.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true)
		}
		weight := 400
		if active {
			weight = 600
		}
		ui.Text(display).Style(s.Grow(1), s.MinWidth(0), s.FontWeight(s.Weight(weight)), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
		if active {
			check := ui.Icon(icons.Check()).Style(s.Width(12), s.Height(12), s.NoShrink(true)).AccessHidden(true)
			if p.Tone == PermissionToneMuted {
				check.Style(paintutil.MutedText(tokens))
			}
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
