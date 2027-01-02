package commandpalette

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Scope defines one bottom category filter pill in [Palette].
// An empty ID matches every item ("All"); a nonempty ID matches items whose
// [Item.Scope] equals ID when [Options.HostFiltered] is false. Entries with a
// blank Label and duplicate IDs after the first occurrence are ignored.
type Scope struct {
	// ID identifies the scope value stored in State.Scope; empty matches every item ("All").
	ID string
	// Label is the visible pill text; entries with a blank Label are ignored.
	Label string
	// Disabled renders the scope pill unavailable and skips it in tab navigation.
	Disabled bool
}

type scopeSnapshot struct {
	ids          []string
	byID         map[string]Scope
	firstEnabled string
}

func resolveScopes(raw []Scope) *scopeSnapshot {
	result := &scopeSnapshot{byID: make(map[string]Scope, len(raw))}
	found := false
	for _, sc := range raw {
		sc.Label = strings.TrimSpace(sc.Label)
		if _, seen := result.byID[sc.ID]; sc.Label == "" || seen {
			continue
		}
		result.ids = append(result.ids, sc.ID)
		result.byID[sc.ID] = sc
		if !found && !sc.Disabled {
			result.firstEnabled, found = sc.ID, true
		}
	}
	return result
}

func scopeKey(id string) string {
	return keyutil.HashKey("palette-scope-", id)
}

func (d *paletteDialog) renderFooter(p *State, scopes ui.Reader[*scopeSnapshot], scope ui.Reader[string], o Options, live func() bool) {
	c := ui.Current()
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Wrap(true), s.BorderWidth(1, 0, 0, 0),
		paintutil.BorderBase(d.tok),
		s.Dynamic(func() s.Attr {
			if len(scopes.Get().ids) > 0 {
				return s.Of(s.MinHeight(44), s.Padding(8, 12), s.Gap(8), s.Justify(s.SpaceBetween))
			}
			return s.Of(s.MinHeight(40), s.Padding(8, 14), s.Gap(6))
		})).Children(func() {
		ui.Show(func() bool { return len(scopes.Get().ids) > 0 }, func() {
			ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Wrap(true), s.Align(s.Center)).
				Role(ui.RoleTabList).Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paletteScopesLabel", nil) }).FocusGroup(ui.Horizontal).Children(func() {
				ui.For(func() []string { return scopes.Get().ids }, scopeKey, func(id string) {
					readScope := func() Scope {
						if sc, ok := scopes.Get().byID[id]; ok {
							return sc
						}
						return Scope{Disabled: true}
					}
					peekScope := func() Scope {
						if sc, ok := scopes.Peek().byID[id]; ok {
							return sc
						}
						return Scope{Disabled: true}
					}
					selected := func() bool { return !readScope().Disabled && id == scope.Get() }
					pill := button.Button(func() string { return readScope().Label }, button.Options{Style: button.Style{
						Size: button.Compact, Variant: button.Quiet, Pill: true, Selected: selected}}).Disabled(func() bool { return readScope().Disabled }).Role(ui.RoleTab).Checked(selected).KeepFocus()
					activate := func() {
						if !live() || peekScope().Disabled {
							return
						}
						changed := p.Scope.Peek() != id
						p.Scope.Set(id)
						if changed && o.OnScopeChange != nil {
							o.OnScopeChange(id)
						}
					}
					pill.OnFocus(func(on bool) {
						if on && !selected() {
							activate()
						}
					})
					d.bind(pill, activate, nil)
				})
			})
		})
		hints := []mount.KeyHint{
			{Keys: []string{"↑", "↓"}, CaptionText: i18n.Live(c, "paletteNavigate")},
			{Keys: []string{"↵"}, CaptionText: i18n.Live(c, "paletteSelect")},
		}
		if o.OnSearch != nil {
			hints = append(hints, mount.KeyHint{Keys: []string{"Tab"}, CaptionText: i18n.Live(c, "paletteSearch")})
		}
		mount.MountKeyHints(c, hints)
	})
}
