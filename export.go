package mila

import "github.com/egoist/mygo/ui"

// ExportParameters is a local draft or value snapshot. Destination is 0 for
// this device, 1 for the execution machine; Attachments is none/references/content
// (0/1/2). Scope order is conversation, chapters, side chats, native tasks,
// operations, raw events. Paths are opaque caller strings, never normalized.
type ExportParameters struct {
	Destination, Attachments int
	Scope                    [6]bool
	Filename, Directory      string
}

// Valid checks only local required fields and finite choices. Server path,
// permissions and collision validation belong to the consumer.
func (p ExportParameters) Valid() bool {
	any := false
	for _, v := range p.Scope {
		any = any || v
	}
	return any && p.Destination >= 0 && p.Destination <= 1 && p.Attachments >= 0 && p.Attachments <= 2 && p.Filename != "" && (p.Destination == 0 || p.Directory != "")
}

// ExportSnapshot captures original target/window identity and a local revision.
// It contains values only. Caller request IDs and stale network filtering remain
// with the consumer; use a new Window token each time the surface is reopened.
type ExportSnapshot struct {
	Target, Window string
	Revision       uint64
	Parameters     ExportParameters
}

// ExportResult is evidence supplied by the protocol/operation owner. CompleteEnd
// must mean a verified complete end, not a request ID or a received JSON chunk.
// Status/Detail/Source/Coverage/Missing are exact caller copy; unknown counts
// and bytes stay unknown. WrittenPath is shown only with a confirmed write.
type ExportResult struct {
	Status, Detail, Source, Coverage, Missing string
	Records, Bytes                            ValueOptions
	CompleteEnd, Deliverable                  bool
	Write, Delivery                           SaveState
	WrittenPath, WriteDetail, DeliveryDetail  string
}

// ExportState retains local form/result separation; it performs no I/O. Keep
// one per target/window. Call Sync for external edits before adopting replies.
type ExportState struct {
	observed                  ExportSnapshot
	sent                      ExportSnapshot
	result                    ExportResult
	revision                  uint64
	pending, hasResult, stale bool
}

// Sync invalidates once a draft or identity really changes. Returning to old
// values does not revive a result. Native editing/undo history stays on inputs.
func (s *ExportState) Sync(target, window string, p ExportParameters) {
	if s.observed.Target == target && s.observed.Window == window && s.observed.Parameters == p {
		return
	}
	s.revision++
	s.observed = ExportSnapshot{target, window, s.revision, p}
	s.stale = s.stale || s.pending || s.hasResult
	s.pending = false
}

// Begin returns a fresh immutable intent; false means local validation failed.
func (s *ExportState) Begin() (ExportSnapshot, bool) {
	if !s.observed.Parameters.Valid() || s.pending {
		return ExportSnapshot{}, false
	}
	s.revision++
	s.observed.Revision = s.revision
	s.sent = s.observed
	s.pending, s.hasResult, s.stale = true, false, false
	s.result = ExportResult{}
	return s.sent, true
}

// Accept adopts evidence only for the current sent revision and parameters.
// It may update generation, write and device-handoff evidence independently.
func (s *ExportState) Accept(sent ExportSnapshot, r ExportResult) bool {
	if sent.Revision == 0 || sent != s.sent || sent != s.observed || s.stale {
		return false
	}
	s.result, s.hasResult, s.pending = r, true, false
	return true
}

// CanDownload requires current parameters, a complete end and a real capability.
func (s *ExportState) CanDownload() bool {
	return !s.stale && s.hasResult && s.sent == s.observed && s.sent.Parameters.Destination == 0 && s.result.CompleteEnd && s.result.Deliverable
}

// ExportLabels supplies caller-localized form/action/help copy.
type ExportLabels struct {
	Destination                                                    string
	Destinations                                                   [2]string
	Scope, ScopeHelp, Attachments                                  string
	Scopes                                                         [6]string
	AttachmentModes                                                [3]string
	Filename, Directory, Browse, Generate, Download, Cancel, Check string
	Invalid, Stale, Waiting                                        string
	Generation, Write, Delivery                                    string
}

// ExportOptions supplies original identity, readable source and real actions.
// Browse opens the shared DirectoryPicker in the consumer and adopts only on Use.
// Changed is parameter editing only; Generate and Download are separate intents.
type ExportOptions struct {
	Target, Window, Source    string
	Labels                    ExportLabels
	Narrow                    bool
	Changed                   func(ExportParameters)
	Generate, Download, Check func(ExportSnapshot)
	Browse, Cancel            func()
}

// ExportForm composes native choices and fields with shared rows. Key the parent
// by stable target/window identity. Library actions only emit intent snapshots.
func ExportForm(c *ui.Context, p *ExportParameters, s *ExportState, o ExportOptions) ui.Element {
	s.Sync(o.Target, o.Window, *p)
	changed := func() {
		s.Sync(o.Target, o.Window, *p)
		if o.Changed != nil {
			o.Changed(*p)
		}
	}
	l := o.Labels
	return ui.Column(c).MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Text(c, o.Source).TextColor(c.Theme().TextMuted)
		SettingRow(c, FieldOptions{Label: l.Destination, Stacked: o.Narrow}, func() ui.Element {
			c.Key("export-destination")
			parts := ui.SegmentedBase(c, &p.Destination, 2)
			parts.Track.Wrap().Gap(SpaceInline).MinWidth(0).Children(func() {
				for i, label := range l.Destinations {
					StyleChoice(c, parts.Segment(i), p.Destination == i).Label(label).Children(func() { ui.Text(c, label) })
				}
			})
			return parts.Track.OnChange(changed)
		})
		SettingRow(c, FieldOptions{Label: l.Scope, Help: l.ScopeHelp, Stacked: true}, func() ui.Element {
			return ui.Row(c).Wrap().Gap(SpaceInline).Children(func() {
				for i, label := range l.Scopes {
					c.Key(i)
					ui.Checkbox(c, &p.Scope[i], label).MinWidth(0).MaxWidthPercent(100).OnChange(changed)
				}
			})
		})
		SettingRow(c, FieldOptions{Label: l.Attachments, Stacked: o.Narrow}, func() ui.Element {
			// Native Select uses string labels; write back only on an actual choice.
			selected := l.AttachmentModes[max(0, min(2, p.Attachments))]
			c.Key("export-attachments")
			return StyleInput(c, ui.Select(c, &selected, l.AttachmentModes[:])).OnChange(func() {
				for i, label := range l.AttachmentModes {
					if label == selected {
						p.Attachments = i
						changed()
						break
					}
				}
			})
		})
		if p.Destination == 1 {
			SettingRow(c, FieldOptions{Label: l.Directory, Stacked: o.Narrow}, func() ui.Element {
				return ui.Column(c).Gap(SpaceInline).Children(func() {
					c.Key("export-directory")
					StyleInput(c, ui.TextInput(c, &p.Directory)).Label(l.Directory).OnChange(changed)
					if o.Browse != nil {
						c.Key("export-browse")
						StyleButton(c, ui.Button(c, l.Browse), ButtonStyle{}).OnClick(o.Browse)
					}
				})
			})
		}
		SettingRow(c, FieldOptions{Label: l.Filename, Stacked: o.Narrow}, func() ui.Element {
			c.Key("export-filename")
			return StyleInput(c, ui.TextInput(c, &p.Filename)).Label(l.Filename).OnChange(changed)
		})
		if !p.Valid() {
			ui.Text(c, l.Invalid).Role(ui.RoleStatus).TextColor(c.Theme().Danger)
		}
		if s.stale {
			ui.Text(c, l.Stale).Role(ui.RoleStatus).TextColor(c.Theme().Warning)
		}
		if s.pending {
			ui.Text(c, l.Waiting).Role(ui.RoleStatus).Busy(true)
		}
		ActionGroup(c).Children(func() {
			if o.Cancel != nil {
				c.Key("export-cancel")
				StyleButton(c, ui.Button(c, l.Cancel), ButtonStyle{Variant: Quiet}).OnClick(o.Cancel)
			}
			c.Key("export-generate")
			StyleButton(c, ui.Button(c, l.Generate), ButtonStyle{Variant: Primary, Disabled: !p.Valid() || o.Generate == nil, Busy: s.pending}).OnClick(func() {
				s.Sync(o.Target, o.Window, *p)
				if snap, ok := s.Begin(); ok {
					o.Generate(snap)
				}
			})
		})
	})
}

// ExportOutcome presents retained evidence with shared feedback. Stale outcomes
// stay readable but expose neither download nor opening/writing capabilities.
func ExportOutcome(c *ui.Context, s *ExportState, o ExportOptions) ui.Element {
	return ui.Column(c).Gap(SpaceControl).MinWidth(0).Children(func() {
		if !s.hasResult {
			return
		}
		r := s.result
		InfoCard(c).Children(func() {
			ui.Text(c, o.Labels.Generation+" · "+r.Status).FontWeight(600).Role(ui.RoleStatus)
			for _, text := range []string{r.Detail, r.Source, r.Coverage, r.Missing} {
				if text != "" {
					ui.Text(c, text).Selectable()
				}
			}
			if r.Records.Label != "" {
				StableValue(c, r.Records)
			}
			if r.Bytes.Label != "" {
				StableValue(c, r.Bytes)
			}
			if s.sent.Parameters.Destination == 1 {
				ui.Text(c, o.Labels.Write)
				detail := r.WriteDetail
				if r.Write == Confirmed {
					detail += "\n" + r.WrittenPath
				}
				SaveFeedback(c, r.Write, detail)
			} else {
				ui.Text(c, o.Labels.Delivery)
				SaveFeedback(c, r.Delivery, r.DeliveryDetail)
			}
		})
		ActionGroup(c).Children(func() {
			if s.sent.Parameters.Destination == 0 {
				c.Key("export-download")
				StyleButton(c, ui.Button(c, o.Labels.Download), ButtonStyle{Disabled: !s.CanDownload() || o.Download == nil}).OnClick(func() {
					if s.CanDownload() {
						o.Download(s.sent)
					}
				})
			}
			if o.Check != nil && !s.stale {
				c.Key("export-check")
				StyleButton(c, ui.Button(c, o.Labels.Check), ButtonStyle{}).OnClick(func() { o.Check(s.sent) })
			}
		})
	})
}
