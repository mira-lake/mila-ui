package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/settings"
)

func TestSubNavRemountReusesWindowHandles(t *testing.T) {
	for _, tc := range []struct {
		name   string
		height float32
		scroll *ui.ScrollState
	}{
		{name: "unbounded"},
		{name: "bounded", height: 180},
		{name: "caller scroll", height: 180, scroll: new(ui.ScrollState)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var registered int
			mounted := true
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					settings.SubNavLayout(c.Key("topics"), nil, []settings.SubNavItem{{ID: "general", Label: "General"}},
						settings.SubNavOptions{ViewportHeight: tc.height, Scroll: tc.scroll}, nil)
				} else if tc.scroll != nil {
					ui.Scroll(c.Key("other viewport")).Height(100).TrackScroll(tc.scroll)
				}
				registered = testkit.RegisteredRefs(t, c)
			}, 420, 240)
			want := registered
			var callerHandle ui.Handle
			if tc.scroll != nil {
				callerHandle = tc.scroll.Handle
			}
			for i := range 12 {
				mounted = false
				tt.Frame()
				if tt.HasText("General") {
					t.Fatal("navigation stayed mounted")
				}
				mounted = true
				tt.Frame()
				if !tt.HasText("General") || registered != want {
					t.Fatalf("remount %d: present=%t handles=%d, want %d", i+1, tt.HasText("General"), registered, want)
				}
				if tc.scroll != nil && tc.scroll.Handle != callerHandle {
					t.Fatal("remount replaced the caller's scroll handle")
				}
			}
		})
	}
}
