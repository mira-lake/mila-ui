package gallery

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestExactUnitDraft(t *testing.T) {
	for _, value := range []string{"1.25", "0.000000000000001", "12345678901234567890.123456789", "0", "-1.25"} {
		ms, err := decimalShift(value, 3)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decimalShift(ms, -3)
		if err != nil || got != value {
			t.Errorf("round trip %s -> %s -> %s: %v", value, ms, got, err)
		}
	}
	for _, value := range []string{"", "-", "1.", "no", "NaN"} {
		if _, err := decimalShift(value, 3); err == nil {
			t.Errorf("accepted incomplete %q", value)
		}
	}
}
func TestFieldEditAndComposition(t *testing.T) {
	s := New()
	s.Page = 2
	tt := ui.NewTester(s.View, 1280, 900)
	if err := tt.Click("示例名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("")
	tt.Compose("中文", 2)
	tt.Key(0, ui.KeyEnter)
	if s.Fields.NameSave == mila.Saving {
		t.Fatal("composition Enter submitted")
	}
	tt.Compose("", 0)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("待保存中文")
	tt.Key(0, ui.KeyEnter)
	if s.Fields.Name != "待保存中文" || s.Fields.NameSave != mila.Saving {
		t.Fatalf("edit/submit lost: %q, %v", s.Fields.Name, s.Fields.NameSave)
	}
	if err := tt.Click("模拟失败"); err != nil {
		t.Fatal(err)
	}
	if s.Fields.Name != "待保存中文" || s.Fields.NameSave != mila.SaveFailed {
		t.Fatal("failure lost draft")
	}
	tt.Click("示例名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEnter)
	if s.Fields.NameError == "" || s.Fields.Name != "" {
		t.Fatal("empty invalid draft not retained")
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, "示例名称")
	if !ok || !info.Invalid {
		t.Fatalf("label/error inaccessible: %+v", info)
	}
}
func TestGalleryFieldsSizesAndStates(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{1280, 390} {
			for page := 2; page <= 4; page++ {
				t.Run(fmt.Sprintf("page%d-dark%v-%d", page, dark, w), func(t *testing.T) {
					s := New()
					s.Dark = dark
					s.Page = page
					h := 900
					if w == 390 {
						h = 844
					}
					tt := ui.NewTester(s.View, w, h)
					shot(t, tt, fmt.Sprintf("fields-page%d-dark%v-%d", page, dark, w))
					if page == 2 {
						s.Fields.NameError = "示例校验错误，保留很长的中文输入以供继续修改。"
						s.Fields.NameSave = mila.SaveUnknown
						s.Fields.Name = "保留的编辑稿"
					}
					if page == 3 {
						s.Fields.Number = "非法稿"
						s.Fields.NumberError = "范围错误，原输入保留。"
						s.Fields.SecretSave = mila.SaveFailed
					}
					if page == 4 {
						s.Fields.Known = false
						s.Fields.SwitchSave = mila.SaveUnknown
					}
					tt.Frame()
					shot(t, tt, fmt.Sprintf("fields-page%d-dark%v-%d-state", page, dark, w))
					if page == 2 {
						for _, state := range []mila.SaveState{mila.Saving, mila.Confirmed} {
							s.Fields.NameError = ""
							s.Fields.NameSave = state
							tt.Frame()
							shot(t, tt, fmt.Sprintf("fields-save%d-dark%v-%d", state, dark, w))
						}
					}
					tt.Scroll(float32(w-40), float32(h-60), 0, 620)
					shot(t, tt, fmt.Sprintf("fields-page%d-dark%v-%d-lower", page, dark, w))
					tt.Scroll(float32(w-40), float32(h-60), 0, 1800)
					shot(t, tt, fmt.Sprintf("fields-page%d-dark%v-%d-bottom", page, dark, w))
				})
			}
		}
	}
}
func TestChoicesKeyboardAndCancel(t *testing.T) {
	var selected = "outside"
	var radio = "one"
	var checks = [2]bool{true, false}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("select")
			ui.Select(c, &selected, []string{"one", "two"}).Label("choice")
			c.Key("radio")
			ui.RadioGroup(c, func() { ui.Radio(c, &radio, "one", "one"); ui.Radio(c, &radio, "two", "two") }).Label("group")
			ui.CheckboxGroup(c, "all", func() { ui.Checkbox(c, &checks[0], "first"); ui.Checkbox(c, &checks[1], "second") })
		})
	}, 390, 844)
	tt.Click("choice")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if selected != "outside" {
		t.Fatal("cancel changed value")
	}
	tt.Click("choice")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "two" {
		t.Fatalf("keyboard select: %q", selected)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if radio != "two" {
		t.Fatalf("radio arrows: %q", radio)
	}
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "all")
	if !ok || !info.Mixed {
		t.Fatalf("partial group not mixed: %+v", info)
	}
}

func TestSecretAndBodyReceiptsPreserveDrafts(t *testing.T) {
	s := New()
	s.Page = 3
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Column(c).Padding(20).Children(func() { s.fields(c, true) })
	}, 700, 1800)
	if s.Fields.Secret.Intent() != mila.KeepSecret {
		t.Fatal("blank secret must preserve saved value")
	}
	tt.Click("新密钥")
	tt.Type("fictional-test-only")
	tt.Click("应用密钥修改")
	if s.Fields.SecretSave != mila.Saving {
		t.Fatal("no request")
	}
	tt.Click("模拟未知")
	if s.Fields.Secret.NewValue == "" || s.Fields.Secret.Intent() != mila.ReplaceSecret {
		t.Fatal("unknown result discarded secret draft")
	}
	tt.Click("明确移除已设置的密钥")
	if s.Fields.Secret.Intent() != mila.RemoveSecret {
		t.Fatal("explicit removal missing")
	}
	tt.Click("应用密钥修改")
	tt.Click("模拟确认")
	if s.Fields.SecretSet || s.Fields.Secret.NewValue != "" || s.Fields.SecretSession != 1 {
		t.Fatal("confirmed removal failed")
	}
	// New key gives a fresh editor: undo cannot restore the previous new input.
	tt.Click("新密钥")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Fields.Secret.NewValue != "" {
		t.Fatal("old secret restored by undo")
	}
	s.Page = 2
	tt = ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(true))
		ui.Column(c).Padding(20).Children(func() { s.fields(c, true) })
	}, 700, 2000)
	tt.Click("正文")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("未保存正文")
	tt.Key(0, ui.KeyEnter)
	tt.Type("第二行")
	if s.Fields.BodySave != mila.Unsaved {
		t.Fatal("newline submitted body")
	}
	tt.Click("保存正文")
	// Receipts share labels; access the body receipt through a focused component view below.
	s.Fields.BodySave = mila.SaveFailed
	tt.Frame()
	if s.Fields.Body == s.Fields.SavedBody {
		t.Fatal("failure discarded body")
	}
	tt.Click("取消修改")
	if s.Fields.Body != s.Fields.SavedBody {
		t.Fatal("cancel did not restore confirmed body")
	}
}
func TestSwitchIntentAndUnknown(t *testing.T) {
	s := New()
	s.Page = 4
	tt := ui.NewTester(s.View, 1280, 900)
	tt.Click("本地即时设置")
	if !s.Fields.Enabled || s.Fields.ConfirmedEnabled || s.Fields.SwitchSave != mila.Saving {
		t.Fatal("intent treated as confirmed")
	}
	tt.Click("模拟失败")
	if s.Fields.ConfirmedEnabled || !s.Fields.Enabled {
		t.Fatal("failure lost intent or changed adoption")
	}
	tt.Click("模拟读取未知")
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "本地即时设置"); ok {
		t.Fatal("unknown drawn as binary switch")
	}
}

func TestNumericNativeBinding(t *testing.T) {
	s := New()
	s.Page = 3
	tt := ui.NewTester(s.View, 1280, 900)
	if err := tt.Click("精确时长"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("1.250000000000001")
	if err := tt.Click("秒"); err != nil {
		t.Fatal(err)
	}
	if s.Fields.Duration != "1250.000000000001" || s.Fields.Unit != "毫秒" {
		t.Fatal("unit switch lost precision")
	}
	tt.Click("毫秒")
	if s.Fields.Duration != "1.250000000000001" {
		t.Fatal("unit return lost precision")
	}
	tt.Click("动效时长 · ms")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if s.Fields.Number != "" || s.Fields.NumberError != "" {
		t.Fatal("empty number coerced or rejected")
	}
	tt.Type("invalid")
	if s.Fields.Number != "invalid" || s.Fields.NumberError == "" {
		t.Fatal("invalid number lost")
	}
}
