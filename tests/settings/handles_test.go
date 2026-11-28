package settings_test

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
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
				registered = windowHandleCount(t, c)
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

// The SDK retains native handle registrations in the window's refs slice.
func windowHandleCount(t *testing.T, c *ui.Context) int {
	t.Helper()
	rt := reflect.ValueOf(c).Elem().FieldByName("rt")
	if rt.Kind() != reflect.Pointer || rt.IsNil() || rt.Elem().Kind() != reflect.Struct {
		t.Fatal("cannot inspect handle registrations through the SDK context runtime")
	}
	refs := rt.Elem().FieldByName("refs")
	if refs.Kind() != reflect.Slice {
		t.Fatal("cannot find the SDK window's handle registrations")
	}
	return refs.Len()
}
