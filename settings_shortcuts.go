package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
)

// SettingsBinding is also what the host uses to register the actual action.
// Label formatting belongs to the host, using these same Key/Mods values.
type SettingsBinding struct {
	Mods ui.Modifiers
	Key  ui.Key
}

// SettingsShortcut preserves unbound actions and the original action version.
type SettingsShortcut struct {
	ID, Label, Group string
	Current, Default SettingsBinding
	Version          uint64
}

// SettingsShortcutChange is one atomic write, including both sides of an exchange.
type SettingsShortcutChange struct {
	Ref           PreferenceRef
	Request       uint64
	Before, After []SettingsShortcut
}

// ShortcutsSettingsState has no global key router. The host suppresses ordinary
// shortcuts while Recording is nonempty, including ancestor window shortcuts.
type ShortcutsSettingsState struct {
	Ref                                PreferenceRef
	Actions                            []SettingsShortcut
	Query, Recording, Conflict, Detail string
	Candidate                          SettingsBinding
	State                              SaveState
	Known, ReadOnly                    bool
	composing                          bool
	recorder                           ui.Handle
	request                            uint64
	pending                            SettingsShortcutChange
}

// Propose records a conflict against the original action, never overwriting it.
func (s *ShortcutsSettingsState) Propose(id string, b SettingsBinding) bool {
	if !s.Known || s.ReadOnly {
		return false
	}
	s.Recording = id
	s.Candidate = b
	s.Conflict = ""
	for _, a := range s.Actions {
		if a.ID != id && b.Key != ui.KeyUnknown && a.Current == b {
			s.Conflict = a.ID
			return false
		}
	}
	return true
}

// Assign returns an atomic intent with both original versions. It does not
// replace active bindings; only a matching successful host receipt can do that.
func (s *ShortcutsSettingsState) Assign(exchange bool) (SettingsShortcutChange, bool) {
	i := slices.IndexFunc(s.Actions, func(a SettingsShortcut) bool { return a.ID == s.Recording })
	if i < 0 || !s.Known || s.ReadOnly || s.State == Saving || s.State == SaveUnknown {
		return SettingsShortcutChange{}, false
	}
	after := slices.Clone(s.Actions)
	if s.Conflict != "" {
		if !exchange {
			return SettingsShortcutChange{}, false
		}
		j := slices.IndexFunc(after, func(a SettingsShortcut) bool { return a.ID == s.Conflict })
		if j < 0 {
			return SettingsShortcutChange{}, false
		}
		after[j].Current = after[i].Current
		after[j].Version++
	}
	after[i].Current = s.Candidate
	after[i].Version++
	return s.begin(after), true
}
func (s *ShortcutsSettingsState) begin(after []SettingsShortcut) SettingsShortcutChange {
	s.request++
	x := SettingsShortcutChange{s.Ref, s.request, slices.Clone(s.Actions), after}
	s.pending = x
	s.State = Saving
	return x
}

// Restore emits a host-catalog default write only for the named action; empty id
// explicitly restores all. Construction never resets custom bindings.
func (s *ShortcutsSettingsState) Restore(id string) (SettingsShortcutChange, bool) {
	if !s.Known || s.ReadOnly || s.State == Saving || s.State == SaveUnknown {
		return SettingsShortcutChange{}, false
	}
	after := slices.Clone(s.Actions)
	for i := range after {
		if id == "" || after[i].ID == id {
			after[i].Current = after[i].Default
			after[i].Version++
		}
	}
	// A single default can conflict with another custom binding. Preserve it.
	for i, a := range after {
		for j, b := range after {
			if i < j && a.Current.Key != ui.KeyUnknown && a.Current == b.Current {
				s.Detail = "恢复会与 " + b.Label + " 冲突"
				return SettingsShortcutChange{}, false
			}
		}
	}
	return s.begin(after), true
}

// Receive rejects switched owners, newer registries and stale request numbers.
func (s *ShortcutsSettingsState) Receive(x SettingsShortcutChange, state SaveState, detail string) bool {
	if x.Ref != s.Ref || x.Request == 0 || x.Request != s.pending.Request || !slices.Equal(x.Before, s.Actions) || !slices.Equal(x.After, s.pending.After) {
		return false
	}
	s.State = state
	s.Detail = detail
	if state == Confirmed {
		s.Actions = slices.Clone(x.After)
		s.Recording = ""
		s.Conflict = ""
	}
	if state == Confirmed || state == SaveFailed {
		s.pending = SettingsShortcutChange{}
	}
	return true
}

// ShortcutsSettingsOptions shares current native bindings with the real host.
type ShortcutsSettingsOptions struct {
	Width  float32
	Format func(SettingsBinding) string
	Change func(SettingsShortcutChange)
	Check  func(SettingsShortcutChange)
}

// ShortcutsSettings renders the complete host action catalog, including unbound
// rows. Recorder handles native input locally; IME text never becomes a binding.
func ShortcutsSettings(c *ui.Context, s *ShortcutsSettingsState, o ShortcutsSettingsOptions) {
	format := func(b SettingsBinding) string {
		if b.Key == ui.KeyUnknown {
			return "未绑定"
		}
		if o.Format == nil {
			return "已绑定 · 宿主未提供按键名称"
		}
		return o.Format(b)
	}
	ui.SearchField(c, &s.Query).Label("查找动作或按键")
	send := func(x SettingsShortcutChange, ok bool) {
		if ok && o.Change != nil {
			o.Change(x)
		}
	}
	settingsCoreAction(c, "恢复全部默认", func() { x, ok := s.Restore(""); send(x, ok) })
	if !s.Known {
		ui.Text(c, "快捷键尚未读取；未使用新默认覆盖自定义。")
	}
	group := ""
	for _, a := range s.Actions {
		if s.Query != "" && !strings.Contains(strings.ToLower(a.Label+format(a.Current)), strings.ToLower(s.Query)) {
			continue
		}
		if a.Group != group {
			group = a.Group
			ui.Text(c, group).FontSize(FontSection).FontWeight(600)
		}
		c.Key(a.ID)
		ui.Column(c).Gap(SpaceInline).Children(func() {
			SettingRow(c, FieldOptions{Label: a.Label, Stacked: o.Width < 640}, func() ui.Element {
				return StyleButton(c, ui.Button(c, format(a.Current)), ButtonStyle{Variant: Quiet, Disabled: !s.Known || s.ReadOnly || s.State == Saving || s.State == SaveUnknown}).OnClick(func() {
					s.Recording = a.ID
					s.Candidate = a.Current
					s.Conflict = ""
					s.composing = false
					s.recorder.Focus(c)
				})
			})
			if a.Current != a.Default {
				settingsCoreAction(c, "恢复 · "+a.Label, func() { x, ok := s.Restore(a.ID); send(x, ok) })
			}
		})
	}
	c.Key("shortcut-recorder")
	ui.Column(c).Hidden(s.Recording == "").Gap(SpaceControl).Children(func() {
		ui.Text(c, "录入："+s.Recording+" · Esc取消；组词不会保存")
		StyleInput(c, ui.Box(c)).Focusable().Bind(&s.recorder).Role(ui.RoleTextField).Label("快捷键录入").TextCaret(ui.Rect{X: 8, Y: 8, W: 1, H: 20}).HandleInput(func(e ui.InputEvent) bool {
			switch e.Kind {
			case ui.InputCompose:
				s.composing = e.Text != ""
				return true
			case ui.InputText:
				s.composing = false
				return true
			case ui.InputKeyDown:
				if s.composing || e.Repeat {
					return true
				}
				if e.Key == ui.KeyEscape {
					s.Recording = ""
					s.Conflict = ""
					return true
				}
				if e.Key == ui.KeyUnknown {
					return true
				}
				if e.Mods == 0 && e.Key != ui.KeyEnter && e.Key != ui.KeyTab {
					s.Detail = "此动作需要修饰键"
					return true
				}
				if s.Propose(s.Recording, SettingsBinding{e.Mods, e.Key}) {
					x, ok := s.Assign(false)
					send(x, ok)
				}
				return true
			}
			return false
		}).Children(func() { ui.Text(c, format(s.Candidate)) })
		if s.Conflict != "" {
			for _, a := range s.Actions {
				if a.ID == s.Conflict {
					ui.Text(c, "冲突："+a.Label+"（"+a.ID+"）")
				}
			}
			settingsCoreAction(c, "交换双方快捷键", func() { x, ok := s.Assign(true); send(x, ok) })
		}
		settingsCoreAction(c, "取消录入", func() { s.Recording = ""; s.Conflict = "" })
	})
	SaveFeedback(c, s.State, s.Detail)
	if s.State == SaveUnknown {
		settingsCoreAction(c, "核对原快捷键请求", func() {
			if o.Check != nil {
				o.Check(s.pending)
			}
		})
	}
}
