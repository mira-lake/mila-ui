package workbench

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type projectInk struct {
	primary, secondary, muted, warning, danger     s.Attr
	caption, mono, label, labelStyle, captionStyle s.Attr
}

func projectColors() projectInk {
	t := theme.TokensOf()
	return projectInk{
		primary:      s.TextColor(func() s.Color { return t.Get().Text.Primary }),
		secondary:    s.TextColor(func() s.Color { return t.Get().Text.Secondary }),
		muted:        s.TextColor(func() s.Color { return t.Get().Text.Muted }),
		warning:      s.TextColor(func() s.Color { return t.Get().Status.Warning.Text }),
		danger:       s.TextColor(func() s.Color { return t.Get().Status.Danger.Text }),
		caption:      s.FontSize(func() float32 { return t.Get().Typography.Caption }),
		label:        s.FontSize(func() float32 { return t.Get().Typography.Label }),
		mono:         s.Font(func() string { return t.Get().Typography.MonoFont }),
		labelStyle:   s.Dynamic(func() s.Attr { return t.Get().Typography.Style(theme.TextLabel).Attr() }),
		captionStyle: s.Dynamic(func() s.Attr { return t.Get().Typography.Style(theme.TextCaption).Attr() }),
	}
}

// Each opening has its own scroll position, editors and validation. The draft
// remains the data saved by the model, including changes made in other tabs.
type projectForm struct {
	*projectManagerState
	owner                             *ui.ScrollState
	projects                          *[]projectRecord
	nodes                             []nodeHostInfo
	locale                            string
	reduced                           bool
	ink                               projectInk
	name, prefix, tab, message, field *ui.Signal[string]
	scope                             *ui.Signal[projectScope]
}

func newProjectForm(state *projectManagerState, projects *[]projectRecord, nodes []nodeHostInfo, locale string, reduced bool) *projectForm {
	d := &state.Draft
	f := &projectForm{
		projectManagerState: state,
		owner:               state.DialogScroll,
		projects:            projects,
		nodes:               nodes,
		locale:              locale,
		reduced:             reduced,
		ink:                 projectColors(),
		name:                ui.NewSignal(d.Name),
		prefix:              ui.NewSignal(d.Prefix),
		tab:                 ui.NewSignal(d.ConfigTab),
		scope:               ui.NewSignal(d.Scope),
		message:             ui.NewSignal(d.Error),
		field:               ui.NewSignal(d.ErrorField),
	}
	f.followText(f.name, &d.Name, state.syncDraftNameChange)
	f.followText(f.prefix, &d.Prefix, state.syncDraftPrefixChange)
	return f
}

// Follow native undo and redo as well as typing. Model autofill assigns the
// draft first, so it never marks an automatically suggested value as edited.
func (f *projectForm) followText(value *ui.Signal[string], field *string, changed func()) {
	ui.Watch(value.Get, func(v, _ string) {
		if !f.current() || *field == v {
			return
		}
		*field = v
		if changed != nil {
			changed()
			f.refresh()
		}
	})
}

func (f *projectForm) current() bool {
	return f.DialogOpen && f.owner == f.DialogScroll
}

func (f *projectForm) refresh() {
	d := &f.Draft
	f.name.Set(d.Name)
	f.prefix.Set(d.Prefix)
	f.scope.Set(d.Scope)
	f.message.Set(d.Error)
	f.field.Set(d.ErrorField)
	f.tab.Set(d.ConfigTab)
}

func (f *projectForm) invalid(field string) func() bool {
	return func() bool { return f.field.Get() == field }
}

func (f *projectForm) cancel() {
	if f.current() {
		f.closeDialog()
	}
}

func (f *projectForm) actions(label func() string, onSaved func(projectRecord)) {
	projectDialogButtons(f.locale, f.reduced, label, f.cancel, func() {
		if !f.current() {
			return
		}
		saved, ok := f.saveDraft(f.projects, f.nodes, f.locale)
		if !ok {
			f.refresh()
			return
		}
		if onSaved != nil {
			onSaved(saved)
		}
		f.recordsChanged()
	})
}

func projectDialogButtons(locale string, reduced bool, label func() string, cancel, submit func()) {
	cancelButton := button.Button(wbText(locale, "取消", "Cancel"), button.Options{
		Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: reduced},
	})
	onProjectClick(cancelButton, cancel)
	submitButton := button.Button(label, button.Options{
		Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: reduced},
	})
	onProjectClick(submitButton, submit)
}

func (f *projectForm) scopePicker(disableGlobal func() bool) {
	locale := f.locale
	segmented.Segmented(f.scope, func() []segmented.SegmentOption {
		return []segmented.SegmentOption{
			{ID: string(projectScopeGlobal), Label: wbText(locale, "全局节点", "Global"), Icon: icons.Globe(), Disabled: disableGlobal()},
			{ID: string(projectScopeSingleNode), Label: wbText(locale, "单节点", "Single-node"), Icon: icons.Laptop()},
		}
	}, segmented.Options{
		Label: wbText(locale, "节点范围", "Node scope"), Size: button.Small, ReduceMotion: f.reduced,
		OnChange: func(id string) {
			if f.current() {
				f.syncDraftScopeChange(projectScope(id))
				f.refresh()
			}
		},
	})
}

func (f *projectForm) nameFields(config bool) {
	locale := f.locale
	name := wbText(locale, "项目名称", "Project name")
	prefix := wbText(locale, "前缀", "Prefix")
	nameOpts := input.Options{Label: name, Placeholder: wbText(locale, "例如 studio-app", "e.g. studio-app"), InvalidFunc: f.invalid("name")}
	if config {
		nameOpts.Size = button.Small
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceTight), s.NoShrink(true)).Children(func() {
			input.Input(f.name, nameOpts).Style(s.Width(196), s.NoShrink(true))
			input.Input(f.prefix, input.Options{Label: prefix, Placeholder: prefix, Size: button.Small}).Style(f.ink.mono, s.Width(84), s.NoShrink(true))
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(3), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
			lbl := ui.Text(name).Style(f.ink.labelStyle, f.ink.primary)
			input.Input(f.name, nameOpts).LabelledBy(lbl)
		})
		ui.Column().Style(s.Width(projectsPrefixFieldWidth), s.NoShrink(true), s.Gap(theme.SpaceMicro)).Children(func() {
			lbl := ui.Text(prefix).Style(f.ink.labelStyle, f.ink.primary)
			input.Input(f.prefix, input.Options{Label: prefix, Placeholder: wbText(locale, "自动", "Auto")}).LabelledBy(lbl)
		})
	})
}

func renderProjectFormDialog(
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
	onRemoved func(string),
) {
	if state == nil {
		return
	}
	renderProjectAddDialog(state, projects, nodes, locale, reduced, onSaved)
	ui.DynamicOn(state.editOwner, func(owner *ui.ScrollState) {
		if owner != nil {
			renderProjectConfigDialog(state, projects, nodes, locale, reduced, onSaved, onRemoved)
		}
	})
	renderProjectRelinkDialog(state, projects, nodes, locale, reduced, onSaved)
}

func renderProjectRelinkDialog(
	state *projectManagerState,
	projects *[]projectRecord,
	nodes []nodeHostInfo,
	locale string,
	reduced bool,
	onSaved func(projectRecord),
) {
	if state == nil {
		return
	}
	ui.DynamicOn(func() *ui.ScrollState {
		state.observe()
		return state.relinkScroll
	}, func(owner *ui.ScrollState) {
		if owner == nil {
			return
		}
		current := func() bool { return state.relinkOpen && state.relinkScroll == owner }
		cancel := func() {
			if current() {
				state.closeRelink()
			}
		}
		title := wbText(locale, "修改目录路径", "Change directory path")
		if state.relinkAllowNodePick {
			title = wbText(locale, "绑定自定义节点路径", "Bind custom node path")
		}
		message := ui.NewSignal(state.relinkError)
		ink := projectColors()
		surface.Dialog(ui.NewSignal(true), surface.DialogOptions{
			Title: title, Icon: icons.FolderOpen(), Width: projectsRelinkDialogWidth, OnDismiss: cancel,
		}, func() {
			node := ui.NewSignal(state.relinkNodeID)
			fs := state.ensureFS()
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
					picker.Select(node, projectNodeSelectOptions(nodes, locale), picker.SelectOptions{
						Label: wbText(locale, "目标节点", "Target node"), Placeholder: wbText(locale, "选择节点", "Select node"),
						PopupWidth: projectsNodePopupWidth, Disabled: !state.relinkAllowNodePick, ReduceMotion: reduced,
						OnChange: func() {
							if !current() {
								return
							}
							state.switchRelinkNode(node.Peek(), projectList(projects))
							message.Set("")
						},
					}).Style(s.Width(projectsNodeSelectWidth), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.DynamicOn(func() *pathpicker.State {
							state.observe()
							if !current() {
								return nil
							}
							return state.relinkPicker
						}, func(st *pathpicker.State) {
							if st == nil {
								return
							}
							id := state.relinkNodeID
							path := ui.NewSignal(state.relinkPath)
							change := func() {
								if current() && state.relinkPicker == st {
									state.relinkPath = path.Peek()
									state.relinkError = ""
									message.Set("")
								}
							}
							opts := fs.pickerOptions(id, st, locale, reduced, "", func(pathpicker.ConfirmEvent) { change() })
							opts.PlaceholderFunc = func() string {
								state.observeRecords()
								slug := "project"
								if p, ok := findProjectRecord(projectList(projects), state.relinkProjectID); ok {
									slug = p.effectiveSlug()
								}
								return joinNodeStylePath(fs.defaultStartPath(id), slug, fs.styleForNode(id))
							}
							pathpicker.PathInput(path, st, pathpicker.InputOptions{
								Label:       wbText(locale, "节点目录路径", "Node directory path"),
								DialogTitle: wbText(locale, "选择节点目录 · ", "Select node directory · ") + id,
								InvalidFunc: func() bool { return message.Get() != "" },
								OnChange:    func(string) { change() },
								Options:     opts,
							})
						})
					})
				})
				ui.Show(func() bool { return message.Get() != "" }, func() { ui.Text(message).Style(ink.captionStyle, ink.danger) })
			})
		}, func() {
			projectDialogButtons(locale, reduced, func() string { return wbText(locale, "保存路径", "Save path") }, cancel, func() {
				if !current() {
					return
				}
				updated, immediate, ok := state.saveRelink(projects, nodes, locale)
				if !ok {
					message.Set(state.relinkError)
					return
				}
				if immediate {
					if onSaved != nil {
						onSaved(updated)
					}
					state.recordsChanged()
				}
			})
		}, owner)
	})
}

func (s *projectManagerState) switchRelinkNode(id string, projects []projectRecord) {
	s.relinkNodeID = id
	s.relinkError = ""
	s.resetRelinkPickerForNode(id)
	var b projectNodeBinding
	if s.DialogOpen && s.Draft.EditingID == s.relinkProjectID {
		b, _ = s.Draft.pendingBindingForNode(id)
	} else if p, ok := findProjectRecord(projects, s.relinkProjectID); ok {
		b, _ = p.bindingForNode(id)
	}
	s.relinkPath = strings.TrimSpace(b.Path)
	s.dialogChanged()
}
