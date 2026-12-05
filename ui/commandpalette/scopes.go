package commandpalette

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Scope defines one bottom category filter pill in [Palette].
// An empty ID matches every item ("All"); a nonempty ID matches items whose
// [Item.Scope] equals ID when [Options.HostFiltered] is false. Entries with a
// blank Label and duplicate IDs after the first occurrence are ignored.
type Scope struct {
	ID       string
	Label    string
	Disabled bool
}

// resolveScopes deduplicates non-empty-label scopes by ID and selects the
// effective active scope ID. When selected does not match any enabled scope,
// activeID falls back to the first enabled scope (or "" if none are enabled)
// without mutating caller state.
func resolveScopes(raw []Scope, selected string) (scopes []Scope, activeID string) {
	if len(raw) == 0 {
		return nil, ""
	}
	scopes = make([]Scope, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	hasSelected := false
	firstEnabled := ""
	hasEnabled := false
	for _, sc := range raw {
		label := strings.TrimSpace(sc.Label)
		if label == "" {
			continue
		}
		if _, dup := seen[sc.ID]; dup {
			continue
		}
		seen[sc.ID] = struct{}{}
		sc.Label = label
		scopes = append(scopes, sc)
		if !sc.Disabled {
			if !hasEnabled {
				firstEnabled = sc.ID
				hasEnabled = true
			}
			if sc.ID == selected {
				hasSelected = true
			}
		}
	}
	if len(scopes) == 0 {
		return nil, ""
	}
	if hasSelected {
		return scopes, selected
	}
	if hasEnabled {
		return scopes, firstEnabled
	}
	return scopes, ""
}

func renderScopeBar(c *ui.Context, s *State, scopes []Scope, activeID string, tok theme.Tokens, onChange func(string)) {
	if len(scopes) == 0 {
		return
	}
	black := tok.Mode == theme.AppearanceBlack
	selectScope := func(id string) {
		if id == activeID {
			if s.Scope != id {
				s.Scope = id
			}
			return
		}
		s.Scope = id
		if onChange != nil {
			onChange(id)
		}
	}

	bar := ui.Row(c.Key("scopes")).Shrink(1).MinWidth(0).Gap(theme.SpaceMicro).Wrap().AlignItems(ui.Center).
		Role(ui.RoleTabList).Label(i18n.Text(c, "paletteScopesLabel", nil)).FocusGroup(ui.Horizontal)

	bar.Children(func() {
		for _, sc := range scopes {
			sc := sc
			selected := !sc.Disabled && sc.ID == activeID
			c.Key("scope:" + sc.ID)
			pill := ui.ButtonBase(c).Height(26).Padding(0, 10).Shrink(0).
				Radius(tok.Radius.Control).AlignItems(ui.Center).Justify(ui.Center).
				Role(ui.RoleTab).Label(sc.Label).Selected(selected).Checked(selected).
				Disabled(sc.Disabled).DimDisabled(false).
				KeepFocus().Border(1, ui.Transparent)
			if !sc.Disabled {
				pill.Focusable().Cursor(ui.CursorPointer)
			}
			tok.ConfigureFocusRing(pill, false)

			// Automatic activation when FocusGroup moves keyboard focus across tabs.
			if !sc.Disabled && pill.Focused() && sc.ID != activeID {
				selectScope(sc.ID)
				selected = true
			}

			hovered := !sc.Disabled && pill.Hovered()
			pressed := !sc.Disabled && pill.Pressed()
			ink := tok.Text.Secondary
			weight := 500
			switch {
			case sc.Disabled:
				ink = tok.Disabled.Text
			case selected && pressed:
				pill.Background(tok.Selection.SurfacePressed)
				ink = tok.Selection.Text
				weight = 600
			case selected && hovered:
				pill.Background(tok.Selection.SurfaceHover)
				ink = tok.Selection.Text
				weight = 600
			case selected:
				pill.Background(tok.Selection.Surface)
				ink = tok.Selection.Text
				weight = 600
			case pressed:
				pill.Background(tok.Surface.Pressed)
				ink = tok.Text.Primary
			case hovered:
				pill.Background(tok.Surface.Hover)
				ink = tok.Text.Primary
			}
			if selected && (black || tok.HighContrast) {
				pill.BorderColor(tok.Selection.Border)
			}

			pill.OnClick(func() {
				if sc.Disabled {
					return
				}
				selectScope(sc.ID)
			}).Children(func() {
				ui.Text(c, sc.Label).FontSize(tok.Typography.Caption).FontWeight(weight).
					TextColor(ink).SingleLine().AccessHidden(true)
			})
		}
	})
}
