package mila

import "github.com/egoist/mygo/ui"

// NativeQueueRef is a native source identity, never a Mila group identity.
type NativeQueueRef struct{ Program, Session, Window, Source, Version string }

// NativeQueueAction is an actual caller-supported native operation. No Mila
// withdrawal, regrouping or draft-replacement semantics are implied by its ID.
type NativeQueueAction struct{ ID, Label, Unavailable string }

// NativeQueueEntry preserves an original native entry, range and status.
type NativeQueueEntry struct {
	ID, Raw, Range, Status string
	Actions                []NativeQueueAction
}

// NativeQueueIntent captures the original native entry/version and operation.
type NativeQueueIntent struct {
	Ref           NativeQueueRef
	Entry, Action string
}

// NativePreference supplies a truthful desired value independently of adoption.
// Unknown values are disabled rather than fabricated as off. Adoption describes
// actual native adoption; saving never claims terminal/process release.
type NativePreference struct {
	ID, Label, Status, Adoption string
	Value, Known, CanChange     bool
}

// NativePreferenceIntent requests a preference change, not a receipt.
type NativePreferenceIntent struct {
	Ref   NativeQueueRef
	ID    string
	Value bool
}

// NativeQueueState retains native list scroll and per-entry original readers.
type NativeQueueState struct {
	Scroll  ui.ScrollState
	readers map[string]*ui.ScrollState
}

// NativeQueueOptions keeps native queue availability and preferences separate.
// ReclaimSettings opens the host's separately owned full idle-reclaim settings.
type NativeQueueOptions struct {
	Ref                 NativeQueueRef
	Status, Unavailable string
	Entries             []NativeQueueEntry
	Preferences         []NativePreference
	Intent              func(NativeQueueIntent)
	Preference          func(NativePreferenceIntent)
	ReclaimSettings     func(NativeQueueRef)
}

// NativeQueue uses the shared surface/fields/reader/actions with native semantics.
func NativeQueue(c *ui.Context, s *NativeQueueState, o NativeQueueOptions) ui.Element {
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		ui.Text(c, "原生队列与会话偏好").FontSize(FontSection).FontWeight(600)
		ui.Text(c, o.Status).Selectable()
		if o.Unavailable != "" {
			ui.Text(c, o.Unavailable).Role(ui.RoleStatus)
		}
		for _, p := range o.Preferences {
			c.Key(p.ID)
			value := p.Value
			SettingRow(c, FieldOptions{Label: p.Label, Help: p.Status, Stacked: true}, func() ui.Element {
				b := ui.Switch(c, &value).Disabled(!p.Known || !p.CanChange || o.Preference == nil)
				b.OnClick(func() {
					if p.Known && p.CanChange && o.Preference != nil {
						o.Preference(NativePreferenceIntent{o.Ref, p.ID, value})
					}
				})
				return b
			})
			if !p.Known {
				ui.Text(c, "当前值未知").FontSize(FontCaption)
			}
			if p.Adoption != "" {
				ui.Text(c, p.Adoption).FontSize(FontCaption).Selectable()
			}
		}
		if o.ReclaimSettings != nil {
			StyleButton(c, ui.Button(c, "终端闲置回收设置"), ButtonStyle{Variant: Quiet}).OnClick(func() { o.ReclaimSettings(o.Ref) })
		}
		ui.Scroll(c).TrackScroll(&s.Scroll).FillWidth().MaxHeight(320).Children(func() {
			ui.Column(c).FillWidth().Gap(SpaceControl).Children(func() {
				if len(o.Entries) == 0 && o.Unavailable == "" {
					ui.Text(c, "原生队列为空")
				}
				for _, e := range o.Entries {
					c.Key(e.ID)
					ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
						ui.Text(c, e.Range).FontSize(FontCaption).Selectable()
						ui.Text(c, e.Status).FontSize(FontCaption).Selectable()
						if s.readers == nil {
							s.readers = map[string]*ui.ScrollState{}
						}
						if s.readers[e.ID] == nil {
							s.readers[e.ID] = &ui.ScrollState{}
						}
						RawBlock(c, e.Raw, s.readers[e.ID], activityRawHeight(e.Raw))
						ActionGroup(c).Gap(SpaceInline).Children(func() {
							for _, a := range e.Actions {
								c.Key(a.ID)
								StyleButton(c, ui.Button(c, a.Label), ButtonStyle{Variant: Quiet, Size: Small, Disabled: a.Unavailable != "" || o.Intent == nil}).OnClick(func() {
									if a.Unavailable == "" && o.Intent != nil {
										o.Intent(NativeQueueIntent{o.Ref, e.ID, a.ID})
									}
								})
								if a.Unavailable != "" {
									ui.Text(c, a.Unavailable).FontSize(FontCaption)
								}
							}
						})
					})
				}
			})
		})
	})
}

// ForgetEntries releases local readers after authoritative permanent removal.
func (s *NativeQueueState) ForgetEntries(ids ...string) {
	for _, id := range ids {
		delete(s.readers, id)
	}
}
