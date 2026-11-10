package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestG13SettingsNativeConfigNativeBuild(t *testing.T) {
	for _, w := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			d := NewSettingsNativeConfigDemo()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); ui.Column(c).Fill().Children(func() { d.View(c) }) }, w, 844)
			tt.Frame()
			tt.Frame()
			if len(d.Host.Pending) != 0 {
				t.Fatal("render submitted work")
			}
		}
	}
}

func TestG13SyntheticConfigParseIsAtomic(t *testing.T) {
	d := NewSettingsNativeConfigDemo()
	old := d.Model.Fields["model"].Text.Value
	if d.adoptRaw(`{"model":"new","memory":"invalid boolean"}`, true) {
		t.Fatal("invalid parsed snapshot accepted")
	}
	if d.Model.Fields["model"].Text.Value != old {
		t.Fatal("partial parse overwrote authoritative field")
	}
	if !d.adoptRaw(`{"model":"new","memory":false}`, false) || d.Model.Fields["model"].Text.Value != old {
		t.Fatal("preview adopted")
	}
	if !d.adoptRaw(`{"model":"new","memory":false}`, true) || d.Model.Fields["model"].Text.Value != "new" {
		t.Fatal("authoritative synthetic parse not adopted")
	}
}
