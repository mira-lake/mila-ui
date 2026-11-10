package gallery

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestCommandOutputDemoScenesAndWindowUpdate(t *testing.T) {
	var callbacks []func()
	d := NewCommandOutputDemo(func(fn func()) { callbacks = append(callbacks, fn) })
	tt := ui.NewTester(d.View, 390, 844)
	for _, scene := range []string{"长输出", "运行", "未知", "真空", "失败", "截断"} {
		d.setScene(scene)
		tt.Frame()
	}
	d.setScene("完整")
	q := d.Output.BeginRead()
	d.Pending = q
	// Model the asynchronous original Window.Update boundary, not immediate render I/O.
	data := d.Output.Data
	data.Text += "\nFULL-END"
	d.Update(func() { d.Output.Apply(q, data, "") })
	if strings.Contains(d.Output.Data.Text, "FULL-END") {
		t.Fatal("applied before original update")
	}
	callbacks[0]()
	if !strings.HasSuffix(d.Output.Data.Text, "FULL-END") {
		t.Fatal("original update lost")
	}
	q = d.Output.BeginRead()
	d.Close()
	if d.Output.Apply(q, data, "") {
		t.Fatal("closed consumer revived")
	}
}
