package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestScheduleAction(t *testing.T) {
	for _, tc := range []struct {
		name                                     string
		disableHost, disableAncestor, changeHost bool
		wantAction, wantHost                     int
	}{
		{name: "enabled", wantAction: 1},
		{name: "independent host change", changeHost: true, wantAction: 1, wantHost: 1},
		{name: "late host disable", disableHost: true},
		{name: "late ancestor disable", disableAncestor: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions, changes int
			built := false
			ui.NewTester(func(c *ui.Context) {
				ancestor := ui.Box(c)
				ancestor.Children(func() {
					host := ui.Box(c).OnChange(func() { changes++ })
					host.Children(func() {
						if built {
							return
						}
						ScheduleAction(c, "action", func() {
							if !built {
								t.Error("action ran before the build finished")
							}
							actions++
						})
					})
					if tc.changeHost && !built {
						host.SetChanged()
					}
					host.Disabled(tc.disableHost)
				})
				ancestor.Disabled(tc.disableAncestor)
				built = true
			}, 80, 80)
			if actions != tc.wantAction || changes != tc.wantHost {
				t.Fatalf("action and host calls = (%d, %d), want (%d, %d)", actions, changes, tc.wantAction, tc.wantHost)
			}
		})
	}
}

func TestScheduleNilAction(t *testing.T) {
	ScheduleAction(nil, "action", nil)
}
