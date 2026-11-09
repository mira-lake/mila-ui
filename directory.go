package mila

import "github.com/egoist/mygo/ui"

// DirectoryEntry is caller data from the target server. ID is stable and unique
// within a listing; Path is the original server string, never a client OS path.
// BlockedReason disables entry navigation and remains visible.
type DirectoryEntry struct {
	ID, Name, Path, BlockedReason string
}

// DirectoryPickerState retains native list and body scroll identity per window
// and target. Reset it when opening a new target/window epoch, not each frame.
type DirectoryPickerState struct {
	List     ui.ListState
	Selected int
	Scroll   ui.ScrollState
}

// DirectoryLabels supplies all visible business copy. Position, Adopted and
// Listing label distinct values; Status describes loading/unknown/empty/error
// truthfully, including retained rows. No label is inferred from server paths.
type DirectoryLabels struct {
	Title, Server, Purpose, Path, Go, Parent, Close, Cancel, Use string
	Position, Adopted, Listing, Status                           string
}

// DirectoryOptions describes the last accepted listing independently of the
// editable path. Confirmed means that listing's location and permissions were
// verified by the caller. Parent is an explicitly reachable parent, or empty.
// Loading/Error block adoption but retain rows under ListingPath. CanUse and
// DeniedReason describe the displayed directory, not the typed draft.
// Navigate and Use emit path snapshots only. The caller owns validation, target
// and request identity, stale replies, adoption and persistence receipts.
type DirectoryOptions struct {
	Labels                                            DirectoryLabels
	Server, Purpose, AdoptedPath, ListingPath, Parent string
	Entries                                           []DirectoryEntry
	Confirmed, CanUse, Loading                        bool
	Error, DeniedReason                               string
	Navigate, Use                                     func(path string)
	Cancel                                            func()
	// Details builds optional caller feedback/actions in the scroll body.
	Details func()
}

// DirectoryPicker composes a local modal using Surface, native TextInput and
// List. Key it by stable target and window epoch before calling. The path field
// never submits on Enter (including IME confirmation); activate Go explicitly.
// List Enter only browses.
// Escape, outside dismissal, Close and Cancel never invoke Use. Call Cancel to
// invalidate caller requests; no filesystem access or normalization occurs.
func DirectoryPicker(c *ui.Context, open *bool, draft *string, s *DirectoryPickerState, o DirectoryOptions) ui.Element {
	l := o.Labels
	cancel := func() {
		*open = false
		if o.Cancel != nil {
			o.Cancel()
		}
	}
	navigate := func(path string) {
		if o.Navigate != nil {
			o.Navigate(path)
		}
	}
	result := Surface(c, open, SurfaceOptions{Label: l.Title}, func() {
		ui.Row(c).Padding(12, 20).Gap(SpaceControl).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l.Title).Grow(1).MinWidth(0).FontSize(FontSection).FontWeight(600)
			c.Key("directory-close")
			StyleButton(c, ui.Button(c, l.Close), ButtonStyle{Variant: Quiet}).OnClick(cancel)
		})
	}, func() {
		ui.Text(c, l.Server+" · "+o.Server).FontWeight(600)
		ui.Text(c, l.Purpose+" · "+o.Purpose).TextColor(c.Theme().TextMuted)
		ui.Text(c, l.Adopted+" · "+o.AdoptedPath).Selectable()
		SettingRow(c, FieldOptions{Label: l.Path, Stacked: true}, func() ui.Element {
			c.Key("directory-path")
			return StyleInput(c, ui.TextInput(c, draft)).Label(l.Path)
		})
		ActionGroup(c).Children(func() {
			c.Key("directory-go")
			StyleButton(c, ui.Button(c, l.Go), ButtonStyle{Disabled: o.Navigate == nil}).OnClick(func() { navigate(*draft) })
			c.Key("directory-parent")
			StyleButton(c, ui.Button(c, l.Parent), ButtonStyle{Disabled: o.Parent == "" || o.Navigate == nil}).OnClick(func() { navigate(o.Parent) })
		})
		ui.Text(c, l.Listing+" · "+o.ListingPath).Selectable()
		if l.Status != "" {
			ui.Text(c, l.Status).Role(ui.RoleStatus).Busy(o.Loading).TextColor(c.Theme().TextMuted)
		}
		if o.Error != "" {
			ui.Text(c, o.Error).Role(ui.RoleStatus).TextColor(c.Theme().Danger)
		}
		if o.DeniedReason != "" {
			ui.Text(c, o.DeniedReason).TextColor(c.Theme().Warning)
		}
		if o.Details != nil {
			o.Details()
		}
		s.List.Selected = &s.Selected
		s.List.Key = func(i int) any { return o.Entries[i].ID }
		s.List.Label = func(i int) string { return o.Entries[i].Name }
		c.Key("directory-list")
		ui.List(c, &s.List, len(o.Entries)).Height(180).MinHeight(100).Label(l.Listing).ItemKey(func(i int) any { return o.Entries[i].ID }).Rows(func(row ui.ListRow) {
			e := o.Entries[row.Index]
			ui.Row(c).Padding(8, 12).Gap(SpaceControl).FillWidth().Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, e.Name)
					if e.BlockedReason != "" {
						ui.Text(c, e.BlockedReason).FontSize(FontCaption)
					}
				})
				c.Key("browse-" + e.ID)
				StyleButton(c, ui.Button(c, l.Go), ButtonStyle{Size: Small, Disabled: e.BlockedReason != "" || o.Navigate == nil}).OnClick(func() { navigate(e.Path) })
			})
		}).OnSubmit(func() {
			if s.Selected >= 0 && s.Selected < len(o.Entries) {
				e := o.Entries[s.Selected]
				if e.BlockedReason == "" {
					navigate(e.Path)
				}
			}
		})
		if s.Selected >= 0 && s.Selected < len(o.Entries) {
			ui.Text(c, o.Entries[s.Selected].Path).Selectable()
		}

	}, func() {
		ui.Text(c, l.Position+" · "+o.ListingPath).Selectable().FontSize(FontCaption)
		ActionGroup(c).Justify(ui.End).Children(func() {
			c.Key("directory-cancel")
			StyleButton(c, ui.Button(c, l.Cancel), ButtonStyle{Variant: Quiet}).OnClick(cancel)
			c.Key("directory-use")
			StyleButton(c, ui.Button(c, l.Use), ButtonStyle{Variant: Primary, Disabled: !o.Confirmed || !o.CanUse || o.Loading || o.Error != "" || o.Use == nil}).OnClick(func() { o.Use(o.ListingPath) })
		})
	}, &s.Scroll)
	if result.Dismissed() && o.Cancel != nil {
		o.Cancel()
	}
	return result
}
