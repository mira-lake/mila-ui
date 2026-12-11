package commandpalette

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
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

func resolveScopes(raw []Scope) []Scope {
	seen := make(map[string]bool, len(raw))
	var result []Scope
	for _, sc := range raw {
		sc.Label = strings.TrimSpace(sc.Label)
		if sc.Label == "" || seen[sc.ID] {
			continue
		}
		seen[sc.ID] = true
		result = append(result, sc)
	}
	return result
}

func (d *paletteDialog) renderFooter(p *State, scopes ui.Reader[[]Scope], scope ui.Reader[string], o Options, live func() bool) {
	c := ui.Current()
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Wrap(true), s.BorderWidth(1, 0, 0, 0),
		theme.Style(func(t *theme.Tokens) s.Attr { return s.BorderColor(t.Border.Base) }),
		s.Dynamic(func() s.Attr {
			if len(scopes.Get()) > 0 {
				return s.Of(s.MinHeight(44), s.Padding(8, 12), s.Gap(8), s.Justify(s.SpaceBetween))
			}
			return s.Of(s.MinHeight(40), s.Padding(8, 14), s.Gap(6))
		})).Children(func() {
		ui.Show(func() bool { return len(scopes.Get()) > 0 }, func() {
			ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Wrap(true), s.Align(s.Center)).
				Role(ui.RoleTabList).Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paletteScopesLabel", nil) }).FocusGroup(ui.Horizontal).Children(func() {
				ids := func() []string {
					all := scopes.Get()
					result := make([]string, len(all))
					for i, sc := range all {
						result[i] = sc.ID
					}
					return result
				}
				ui.For(ids, func(id string) string { return id }, func(id string) {
					current := ui.NewMemo(func() Scope {
						for _, sc := range scopes.Get() {
							if sc.ID == id {
								return sc
							}
						}
						return Scope{Disabled: true}
					})
					selected := func() bool { return !current.Get().Disabled && id == scope.Get() }
					pill := button.Button(func() string { return current.Get().Label }, button.Options{Style: button.Style{
						Size: button.Compact, Variant: button.Quiet, Pill: true, SelectedFunc: selected, DisabledFunc: func() bool { return current.Get().Disabled },
					}}).Role(ui.RoleTab).Checked(selected).KeepFocus()
					activate := func() {
						if !live() || current.Peek().Disabled {
							return
						}
						changed := scope.Peek() != id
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
					d.bind(pill, activate)
				})
			})
		})
		hintStyle := s.Of(s.NoShrink(true), s.Gap(6), s.Align(s.Center))
		ui.Row().Style(hintStyle, s.Wrap(true)).Children(func() {
			hint := func(label string, keys ...string) {
				h := ui.Row().Style(hintStyle)
				if label != "paletteSearch" {
					h.Style(s.PaddingEnd(8))
				}
				h.Children(func() {
					for _, k := range keys {
						keycap(k)
					}
					ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), label, nil) }).
						Style(theme.Style(func(t *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted))
						}))
				})
			}
			hint("paletteNavigate", "↑", "↓")
			hint("paletteSelect", "↵")
			if o.OnSearch != nil {
				hint("paletteSearch", "Tab")
			}
		})
	})
}
