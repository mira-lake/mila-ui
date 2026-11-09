package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsG10CompleteConsumers(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{1280, 390} {
			for name, d := range map[string]interface{ View(*ui.Context) }{"general": newSettingsGeneralDemo(), "appearance": newSettingsAppearanceDemo(), "chat": newSettingsChatDemo(), "shortcuts": newSettingsShortcutsDemo(), "notifications": newSettingsNotificationsDemo(), "sessions-files-git": newSettingsSessionsFilesGitDemo()} {
				t.Run(fmt.Sprintf("%s-%d-%v", name, w, dark), func(t *testing.T) {
					h := 900
					if w == 390 {
						h = 844
					}
					tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); ui.Column(c).Fill().Children(func() { d.View(c) }) }, w, h)
					tt.Frame()
					if dir := os.Getenv("G10_SHOTS"); dir != "" {
						f, e := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-%v.png", name, w, dark)))
						if e != nil {
							t.Fatal(e)
						}
						defer f.Close()
						if e = png.Encode(f, tt.Image()); e != nil {
							t.Fatal(e)
						}
					}
				})
			}
		}
	}
}
func TestSettingsG10CatalogAndStats(t *testing.T) {
	d := newSettingsShortcutsDemo()
	if len(d.Model.Actions) != 18 {
		t.Fatal("missing shortcut actions")
	}
	n := newSettingsNotificationsDemo()
	if len(n.Model.Routes) != 8 {
		t.Fatal("missing notification sources")
	}
	for i, r := range n.Model.Routes {
		if len(r.Outlets) != 5 || r.Normal != (i < 2) {
			t.Fatal("wrong matrix/normal policy")
		}
	}
	c := newSettingsChatDemo()
	for i, p := range c.Model.Statistics {
		location := []string{"working", "round", "session"}[i]
		want := 13
		if i == 2 {
			want = 10
		}
		if len(p.Snapshot().Items) != want || len(mila.StatisticsCatalog(location)) != want {
			t.Fatal("statistics replaced")
		}
	}
}
