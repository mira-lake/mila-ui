package mila

import "github.com/egoist/mygo/ui"

// SettingsTarget identifies a page, optionally a group or field within it.
// IDs belong to the caller and must not depend on display text or ordering.
type SettingsTarget struct{ Page, Group, Field string }

// SettingsEntry is a caller-provided directory item or search hit.
// ID is unique within its list, even when multiple hits address the same page.
type SettingsEntry struct {
	ID, Label, Detail string
	Target            SettingsTarget
}

// SettingsSection is a flat directory category, not another navigation level.
type SettingsSection struct {
	ID, Label string
	Entries   []SettingsEntry
}

// SettingsLayoutState keeps only local directory presentation and scrolling.
// Keep one per layout and window. Selection and query remain caller-owned.
type SettingsLayoutState struct {
	DirectoryOpen                 bool
	DirectoryScroll               ui.ScrollState
	directoryButton, search, root ui.Handle
}

// SettingsLayoutOptions supplies actual container width (excluding outer padding),
// caller-owned selection, query and search results. OnSelect only expresses an
// intent; it must not save or execute business actions. A nonempty query displays
// Results verbatim. The library builds no search index or routing service.
// All labels, including recovery and empty-state text, are caller supplied.
type SettingsLayoutOptions struct {
	Width float32
	// SuspendEscape lets an active child recorder consume Escape itself.
	// The host sets it only while that visible child owns keyboard input.
	SuspendEscape                                        bool
	Current                                              string
	Query                                                *string
	Sections                                             []SettingsSection
	Results                                              []SettingsEntry
	SearchLabel, EmptyLabel, DirectoryLabel, ReturnLabel string
	OnSelect                                             func(SettingsTarget)
	OnReturn                                             func()
}

// SettingsLayout builds independent directory/content regions. Set its height
// or Grow. Body runs every build, even behind the narrow directory; keep keyed
// pages with SettingsPage inside it. Its argument is the actual body width.
// With focus inside this layout, native popovers/menus consume Escape first. In narrow mode Escape
// closes the directory and restores its trigger; otherwise it invokes OnReturn.
func SettingsLayout(c *ui.Context, s *SettingsLayoutState, o SettingsLayoutOptions, body func(float32)) ui.Element {
	narrow := o.Width < 720
	return ui.Column(c).Width(o.Width).MinWidth(0).Bind(&s.root).Children(func() {
		ui.Row(c).Gap(SpaceInline).Shrink(0).Padding(8).Children(func() {
			c.Key("directory-toggle")
			StyleButton(c, ui.Button(c, o.DirectoryLabel), ButtonStyle{Variant: Quiet}).Bind(&s.directoryButton).Hidden(!narrow).OnClick(func() {
				s.DirectoryOpen = !s.DirectoryOpen
				if s.DirectoryOpen {
					s.search.Focus(c)
				}
			})
			if o.OnReturn != nil {
				c.Key("return")
				StyleButton(c, ui.Button(c, o.ReturnLabel), ButtonStyle{Variant: Quiet}).OnClick(o.OnReturn)
			}
		})
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			c.Key("directory")
			nav := ui.Column(c).MinWidth(0).Hidden(narrow && !s.DirectoryOpen).Role(ui.RoleNavigation).Label(o.DirectoryLabel)
			if narrow {
				nav.Grow(1)
			} else {
				nav.Width(220).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(c.Theme().Border)
			}
			nav.Padding(12).Gap(SpaceControl).Children(func() {
				c.Key("search")
				ui.SearchField(c, o.Query).Label(o.SearchLabel).Placeholder(o.SearchLabel).Bind(&s.search).FillWidth()
				c.Key("directory-scroll")
				ui.Scroll(c).TrackScroll(&s.DirectoryScroll).Grow(1).MinHeight(0).Gap(8).Children(func() {
					entry := func(e SettingsEntry) {
						c.Key(e.ID)
						variant := Quiet
						if e.Target.Page == o.Current {
							variant = Neutral
						}
						b := styleButtonFace(c, ui.ButtonBase(c), ButtonStyle{Variant: variant}).MinHeight(44).Padding(8, 12).FillWidth().OnClick(func() {
							s.DirectoryOpen = false
							if o.OnSelect != nil {
								o.OnSelect(e.Target)
							}
						})
						if e.Target.Page == o.Current {
							b.Current(ui.CurrentPage)
						}
						if e.Detail != "" {
							b.MinHeight(92)
						}
						b.Children(func() {
							ui.Column(c).MinWidth(0).Gap(SpaceMicro).Children(func() {
								ui.Text(c, e.Label).LineHeight(1.5)
								if e.Detail != "" {
									ui.Text(c, e.Detail).FontSize(FontCaption).TextColor(c.Theme().TextMuted).LineHeight(1.5)
								}
							})
						})
					}
					if *o.Query != "" {
						if len(o.Results) == 0 {
							ui.Text(c, o.EmptyLabel).LineHeight(1.55).TextColor(c.Theme().TextMuted)
						}
						for _, e := range o.Results {
							entry(e)
						}
					} else {
						for _, group := range o.Sections {
							c.Key(group.ID)
							ui.Column(c).Gap(SpaceInline).Children(func() {
								ui.Text(c, group.Label).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Padding(12, 0, 4, 0)
								for _, e := range group.Entries {
									entry(e)
								}
							})
						}
					}
				})
			})
			c.Key("content")
			ui.Column(c).Grow(1).MinWidth(0).Hidden(narrow && s.DirectoryOpen).Children(func() {
				w := o.Width
				if !narrow {
					w -= 220
				}
				body(max(0, w))
			})
		})
		if !o.SuspendEscape && s.root.FocusWithin(c) {
			c.OnWindowShortcut(0, ui.KeyEscape, func() {
				if narrow && s.DirectoryOpen {
					s.DirectoryOpen = false
					s.directoryButton.Focus(c)
				} else if o.OnReturn != nil {
					o.OnReturn()
				}
			})
		}
	})
}

// SettingsPage retains an original keyed editor subtree and its scroll while
// inactive. Key with its stable page ID before calling, and build every page
// every pass in the same parent. Hidden callbacks must not fetch or save.
func SettingsPage(c *ui.Context, active bool, scroll *ui.ScrollState, body func()) ui.Element {
	return ui.Scroll(c).Hidden(!active).TrackScroll(scroll).Grow(1).MinHeight(0).MinWidth(0).Padding(20).Gap(SpaceSection).Children(body)
}

// SettingsLocation is a one-shot caller-controlled location request. The zero
// value is idle. Begin replaces an old request; Cancel stops waiting. The caller
// explicitly reveals/loads the target and calls Arrive only on a visible, enabled
// element in the selected page. No polling or queued hidden focus is installed.
type SettingsLocation struct {
	Target  SettingsTarget
	Pending bool
}

// Begin starts waiting for a specific stable target, including a repeated target.
func (l *SettingsLocation) Begin(target SettingsTarget) { l.Target = target; l.Pending = true }

// Cancel stops the current request without changing page, draft or focus.
func (l *SettingsLocation) Cancel() { l.Pending = false }

// Arrive consumes a matching request and reveals the current-build element once.
// Focus is optional for headings; use true for a focusable field. Returns whether
// the request was consumed. Ordinary later builds cannot pull the scroll back.
func (l *SettingsLocation) Arrive(target SettingsTarget, element ui.Element, focus bool) bool {
	if !l.Pending || l.Target != target {
		return false
	}
	l.Pending = false
	element.ScrollIntoView()
	if focus {
		element.Focus()
	}
	return true
}

// ConditionalOptions describes a caller-evaluated parent/dependency. Known and
// Enabled are distinct: unknown is never presented as off. ReadOnly and Available
// govern descendant editing, not stored values. Supply a meaningful Reason for
// unknown, read-only or unavailable data. Visible controls presentation only.
type ConditionalOptions struct {
	Known, Enabled, Available, ReadOnly, Visible bool
	Reason                                       string
}

// ConditionalSettings indents related fields without adding another card. It
// retains children while hidden and disables all input and Tab access when the
// parent is off/unknown, read-only or unavailable. It never clears child values.
func ConditionalSettings(c *ui.Context, o ConditionalOptions, body func()) ui.Element {
	return ui.Column(c).Hidden(!o.Visible).Gap(SpaceControl).Padding(0, 0, 0, 16).BorderWidth(0, 0, 0, 1).BorderColor(c.Theme().Border).Children(func() {
		if o.Reason != "" {
			ui.Text(c, o.Reason).FontSize(FontCaption).LineHeight(1.55).TextColor(c.Theme().TextMuted)
		}
		c.Key("dependent-fields")
		ui.Column(c).Gap(SpaceSection).Disabled(!o.Known || !o.Enabled || !o.Available || o.ReadOnly).Children(body)
	})
}

// AdvancedSettings uses the native disclosure trigger with a retained hidden
// subtree instead of Collapsible.Panel (which unmounts closed editors). Opening
// is immediate; hidden fields cannot focus or receive shortcuts. The caller owns
// open. Key this group before calling; never move its fields to another parent.
func AdvancedSettings(c *ui.Context, label string, open *bool, body func()) ui.Element {
	return ui.Column(c).Gap(SpaceControl).Children(func() {
		p := ui.CollapsibleBase(c, open)
		p.Trigger.Padding(8, 0).Children(func() {
			arrow := "›"
			if *open {
				arrow = "⌄"
			}
			ui.Text(c, arrow).Width(20)
			ui.Text(c, label).FontWeight(500)
		})
		c.Key("advanced-fields")
		ui.Column(c).Hidden(!*open).Gap(SpaceSection).Padding(0, 0, 0, 16).BorderWidth(0, 0, 0, 1).BorderColor(c.Theme().Border).Children(body)
	})
}

// SettingFeedbackSlot reserves a fixed local feedback area at every save state.
// Height is caller chosen for its longest receipt at the actual available width;
// overflow scrolls inside the slot rather than shifting neighbouring controls.
func SettingFeedbackSlot(c *ui.Context, height float32, state SaveState, detail string) ui.Element {
	return ui.Scroll(c).Height(height).Shrink(0).Children(func() { SaveFeedback(c, state, detail) })
}
