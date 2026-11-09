package mila

import "github.com/egoist/mygo/ui"

// PreparationChoiceOptions describes a local controlled choice. Current is
// supplied independently of Candidates, even when missing or unavailable. Direct
// contains caller-ordered common/favorite shortcuts, never inferred defaults.
// Search owns availability and optional current detail; IDs remain data unless
// the caller explicitly supplies them as visible detail. Single omits the picker.
// FavoriteLabel is current-specific copy (e.g. Add favorite / Remove favorite).
// Every callback is only an intent; no preference, login or execution is changed.
type PreparationChoiceOptions struct {
	Field                                    FieldOptions
	Current                                  SearchOption
	Status                                   string
	Program                                  *ProgramIdentity
	Candidates, Direct                       []SearchOption
	Search                                   SearchOptions
	Single                                   bool
	FavoriteLabel, ManageLabel, RefreshLabel string
	Select                                   func(string)
	Favorite                                 func(string)
	Manage, Refresh                          func()
}

// PreparationChoice composes a shared field, retained current identity, direct
// choices, SearchSelect and independent actions. Key by target/window before
// calling; query belongs to that same target. Supply an already initialized
// current value; this function never applies defaults or mutates catalogs.
// It returns the local layout, not an editor binding or a business result.
func PreparationChoice(c *ui.Context, query *string, o PreparationChoiceOptions) ui.Element {
	return SettingRow(c, o.Field, func() ui.Element {
		group := ui.Column(c).Gap(SpaceInline).MinWidth(0).Role(ui.RoleGroup)
		group.Children(func() {
			if o.Program != nil && o.Program.Icon != nil {
				ProgramMark(c, *o.Program, ProgramIcon)
			}
			ui.Text(c, o.Current.Label).FontWeight(500).Selectable()
			if detail := o.Search.Detail[o.Current.ID]; detail != "" {
				ui.Text(c, detail).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
			}
			if o.Status != "" {
				ui.Text(c, o.Status).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			}
			if !o.Single {
				search := o.Search
				search.Disabled = search.Disabled || o.Select == nil
				canSelect := !search.Disabled && (!search.Loading && search.Error == "" || search.RetainOptions)
				ActionGroup(c).Children(func() {
					for _, option := range o.Direct {
						c.Key("direct:" + option.ID)
						StyleButton(c, ui.Button(c, option.Label), ButtonStyle{Size: Small, Disabled: !canSelect || search.BlockedReason[option.ID] != ""}).Selected(option.ID == o.Current.ID).OnClick(func() {
							if o.Select != nil {
								o.Select(option.ID)
							}
						})
					}
				})
				c.Key("search")
				if search.Label == "" {
					search.Label = o.Field.Label
				}
				_, id, chosen := SearchSelect(c, query, o.Current.ID, o.Candidates, search)
				if chosen && o.Select != nil {
					o.Select(id)
				}
			}
			ActionGroup(c).Children(func() {
				if o.Favorite != nil && o.FavoriteLabel != "" {
					c.Key("favorite")
					StyleButton(c, ui.Button(c, o.FavoriteLabel), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(func() { o.Favorite(o.Current.ID) })
				}
				if o.Manage != nil && o.ManageLabel != "" {
					c.Key("manage")
					StyleButton(c, ui.Button(c, o.ManageLabel), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(o.Manage)
				}
				if o.Refresh != nil && o.RefreshLabel != "" {
					c.Key("refresh")
					StyleButton(c, ui.Button(c, o.RefreshLabel), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(o.Refresh)
				}
			})
		})
		return group
	})
}
