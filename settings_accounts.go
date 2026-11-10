package mila

import "github.com/egoist/mygo/ui"

// NativeAccountRow has separate identity, alias and actual execution facts.
type NativeAccountRow struct {
	Ref                                                       ManagedRef
	Version                                                   uint64
	Operation                                                 *ManagedOperation
	Identity, Plan, Sampled, Home, Stored, Actual, LoginStage string
	Alias                                                     PreferenceField[string]
	CanSwitch, CanImport, CanLogin                            bool
}
type AccountsState struct {
	Rows                             []*NativeAccountRow
	Selected, Query, CurrentIdentity string
}
type AccountsOptions struct {
	ProgramsOptions
	Preferences PreferencePageOptions
}

func AccountsSettings(c *ui.Context, s *AccountsState, o AccountsOptions) {
	ui.Text(c, "实际当前："+s.CurrentIdentity).FontWeight(600).Selectable()
	QueryBar(c, func() {
		StyleInput(c, ui.TextInput(c, &s.Query)).Placeholder("搜索账号")
		settingsCoreAction(c, "刷新身份资料", o.Refresh)
	})
	shown := 0
	for _, r := range s.Rows {
		if !containsFold(r.Identity+" "+r.Alias.Value, s.Query) {
			continue
		}
		shown++
		c.Key(r.Ref)
		SettingsGroup(c, r.Identity, r.Plan, func() {
			ui.Text(c, r.Alias.Value+" · "+r.Sampled).Selectable()
			settingsCoreAction(c, "查看账号详情", func() { s.Selected = r.Ref.ID })
			c.Key("detail")
			ui.Column(c).Hidden(s.Selected != r.Ref.ID).Children(func() {
				ui.Text(c, "登录home："+r.Home+"\n已存："+r.Stored+"\n实际采用："+r.Actual+"\n登录阶段："+r.LoginStage).Selectable()
				settingsCoreText(c, "显示别名", &r.Alias, programPreferenceOptions(o.Preferences, &r.Alias), nil, false)
				ActionGroup(c).Children(func() {
					settingsCoreAction(c, "取消原登录尝试", programCancel(o.ProgramsOptions, r.Operation))
					settingsCoreAction(c, "刷新原账号", programRead(o.ProgramsOptions, r.Ref, r.Version, "refresh-account"))
					for _, a := range []struct {
						k, l string
						ok   bool
					}{{"import-existing", "导入既有登录", r.CanImport}, {"login-new", "登录新账号", r.CanLogin}, {"switch-account", "确认切换到此账号", r.CanSwitch}} {
						a := a
						managedButton(c, a.k, a.l, func() { programSend(r.Operation, r.Ref, r.Version, a.k, "", o.Intent) }, o.Intent == nil || !a.ok || !programWritable(r.Operation, r.Ref, r.Version))
					}
				})
				programFeedback(c, r.Operation, programCheck(o.ProgramsOptions, r.Operation))
			})
		})
	}
	if shown == 0 {
		ui.Text(c, "没有匹配的账号；实际登录状态以上方原生观察为准。")
	}
}

// Busy preference requests retain their original number even while text changes.
func programPreferenceOptions[T comparable](o PreferencePageOptions, f *PreferenceField[T]) PreferencePageOptions {
	if f.pending.Request != 0 || f.State == SaveUnknown {
		o.Change = nil
	}
	return o
}
