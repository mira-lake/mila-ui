package messagenav_test

import (
	"runtime"
	"strconv"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestRailReleasesBorrowedRowsOnUnmount(t *testing.T) {
	entries := make([]messagenav.Entry, 128)
	for i := range entries {
		id := strconv.Itoa(i)
		entries[i] = messagenav.Entry{ID: id, Label: "Turn " + id}
	}
	source := weak.Make(&entries[0])
	var state messagenav.State
	tt := ui.NewTester(func(c *ui.Context) {
		if entries != nil {
			messagenav.Rail(c, &state, entries, messagenav.Options{})
		}
	}, 400, 360)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Turn 0"); !ok {
		t.Fatal("source row missing before unmount")
	}
	entries = nil
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Turn 0"); ok {
		t.Fatal("source row still present after unmount")
	}
	runtime.GC()
	if source.Value() != nil {
		t.Error("unmounted rail retained the borrowed source slice")
	}
	runtime.KeepAlive(tt)
	runtime.KeepAlive(&state)
}

func TestRailUnmountReleasesCallbackAndPreviewOwner(t *testing.T) {
	type navigation struct {
		lastID string
		count  int
	}
	callback, callbackTarget := func() (func(string), weak.Pointer[navigation]) {
		target := new(navigation)
		return func(id string) {
			target.lastID = id
			target.count++
		}, weak.Make(target)
	}()
	state := new(messagenav.State)
	owner := weak.Make(state)
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			messagenav.Rail(c, state, []messagenav.Entry{
				{ID: "first", Label: "First turn"},
				{ID: "second", Label: "Second turn", Detail: "Preview text"},
			}, messagenav.Options{OnNavigate: callback})
		}
	}, 400, 360)
	if err := tt.Click("First turn"); err != nil {
		t.Fatal(err)
	}
	if target := callbackTarget.Value(); target == nil || target.count != 1 || target.lastID != "first" {
		t.Fatal("rail did not use the navigation callback")
	}
	row, ok := tt.Find("Second turn")
	if !ok {
		t.Fatal("second turn missing")
	}
	tt.Move(row.X+row.W/2, row.Y+row.H/2)
	tt.Advance(220 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not open")
	}
	mounted, callback = false, nil
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview survived rail unmount")
	}
	runtime.GC()
	if callbackTarget.Value() != nil {
		t.Error("unmounted rail retained the navigation callback")
	}
	runtime.KeepAlive(state)
	state = nil
	runtime.GC()
	if owner.Value() != nil {
		t.Error("unmounted rail retained its preview owner")
	}
	runtime.KeepAlive(tt)
}
