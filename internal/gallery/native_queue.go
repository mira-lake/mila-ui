package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type nativeQueueDemo struct {
	State   mila.NativeQueueState
	Options mila.NativeQueueOptions
	Last    string
}

func newNativeQueueDemo() nativeQueueDemo {
	return nativeQueueDemo{Options: mila.NativeQueueOptions{
		Ref: mila.NativeQueueRef{Program: "synthetic-native", Session: "session-A", Window: "window-1", Source: "native-queue", Version: "1"}, Status: "原生来源 · 合成条目，不进入Mila组", Entries: []mila.NativeQueueEntry{{ID: "native-original-1", Raw: "原生队列原文\n/native original entry", Range: "原生线程范围 · 无轮次", Status: "等待原生采用", Actions: []mila.NativeQueueAction{{ID: "inspect", Label: "核对原生条目"}}}},
		Preferences: []mila.NativePreference{{ID: "passthrough", Label: "原生直通", Known: true, CanChange: true, Status: "当前偏好：关闭", Adoption: "原生采用：未提供"}, {ID: "session-preferences", Label: "会话原生偏好", Status: "当前能力未提供"}},
	}}
}
func (d *nativeQueueDemo) View(c *ui.Context) {
	o := d.Options
	o.Intent = func(i mila.NativeQueueIntent) {
		d.Last = fmt.Sprintf("原生意图：%s / %s（未执行）", i.Entry, i.Action)
	}
	o.Preference = func(i mila.NativePreferenceIntent) {
		d.Last = fmt.Sprintf("偏好意图：%s=%v（未保存、未采用）", i.ID, i.Value)
	}
	o.ReclaimSettings = func(mila.NativeQueueRef) { d.Last = "闲置回收设置由完整设置页负责" }
	mila.NativeQueue(c, &d.State, o)
	ui.Text(c, d.Last).Selectable()
}
