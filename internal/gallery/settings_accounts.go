package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type SettingsAccountsDemo struct {
	Host  ProgramNativeHost
	Model mila.AccountsState
}

func NewSettingsAccountsDemo() *SettingsAccountsDemo {
	d := &SettingsAccountsDemo{}
	d.Model.CurrentIdentity = "合成账号 A（未连接真实执行器）"
	for _, id := range []string{"account-A", "account-B"} {
		op := d.Host.operation(id)
		r := &mila.NativeAccountRow{Ref: op.Ref, Version: 1, Operation: op, Identity: id + "@example.invalid", Plan: "公开示例套餐", Sampled: "合成采样", Home: "/synthetic/account/" + id, Stored: "合成已存观察", Actual: "未观测实际采用", LoginStage: "未开始", CanSwitch: true, CanImport: true, CanLogin: true}
		programNativeField(&d.Host, &r.Alias, id+"-alias", id)
		d.Model.Rows = append(d.Model.Rows, r)
	}
	d.Model.Selected = "account-A"
	return d
}
func (d *SettingsAccountsDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *SettingsAccountsDemo) content(c *ui.Context) {
	o := d.Host.options(c, func(x mila.ProgramIntent, state mila.SaveState) {
		for _, r := range d.Model.Rows {
			if r.Ref != x.Request.Ref {
				continue
			}
			if !r.Operation.Receive(x.Request, state, r.Operation.Version+1, "合成账号原号回执") {
				continue
			}
			switch state {
			case mila.SaveUnknown:
				r.LoginStage = "合成结果未知；保留原请求与已存身份事实"
			case mila.SaveFailed:
				r.LoginStage = "合成失败；原执行身份保留"
			case mila.Confirmed:
				r.Version = r.Operation.Version
				r.LoginStage = "合成确认 · 非真实登录"
				if x.Request.Operation == "switch-account" {
					d.Model.CurrentIdentity = r.Identity + "（仅合成采用）"
				}
			}
		}
	})
	original := o.Intent
	o.Intent = func(x mila.ProgramIntent) {
		original(x)
		for _, r := range d.Model.Rows {
			if r.Ref == x.Request.Ref && (x.Request.Operation == "login-new" || x.Request.Operation == "import-existing") {
				r.LoginStage = "合成登录中：等待身份验证与保存回执"
			}
		}
	}
	cancel := o.Cancel
	o.Cancel = func(request mila.ManagedRequest) {
		if cancel != nil {
			cancel(request)
		}
		for _, r := range d.Model.Rows {
			if r.Ref == request.Ref {
				r.LoginStage = "合成取消意图已发；原结果尚待核对"
			}
		}
	}

	mila.AccountsSettings(c, &d.Model, mila.AccountsOptions{Preferences: d.Host.prefs(c), ProgramsOptions: o})
	d.Host.controls(c)
}

func (*SettingsAccountsDemo) Title() string { return "原生账号与登录阶段" }
