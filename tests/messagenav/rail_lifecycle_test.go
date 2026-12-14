package messagenav_test

import (
	"runtime"
	"strconv"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestRailReleasesBorrowedRowsOnUnmount(t *testing.T) {
	entries := make([]messagenav.Entry, 128)
	for i := range entries {
		id := strconv.Itoa(i)
		entries[i] = messagenav.Entry{ID: id, Label: "Turn " + id}
	}
	source := weak.Make(&entries[0])
	entriesSig := ui.NewSignalFunc(entries, nil)
	mounted := ui.NewSignal(true)
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			messagenav.Rail(&state, entriesSig, messagenav.Options{})
		})
	}, testkit.WithSize(400, 360))
	if _, ok := h.AccessByRole(ui.RoleButton, "Turn 0"); !ok {
		t.Fatal("source row missing before unmount")
	}
	mounted.Set(false)
	entries = nil
	entriesSig.Set(nil)
	h.Frame()
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleButton, "Turn 0"); ok {
		t.Fatal("source row still present after unmount")
	}
	runtime.GC()
	if source.Value() != nil {
		t.Error("unmounted rail retained the borrowed source slice")
	}
	runtime.KeepAlive(h)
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
	cbSig := ui.NewSignalFunc(callback, nil)
	state := new(messagenav.State)
	owner := weak.Make(state)
	stateSig := ui.NewSignal(state)
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			ui.DynamicOn(stateSig.Get, func(cur *messagenav.State) {
				messagenav.Rail(cur, []messagenav.Entry{
					{ID: "first", Label: "First turn"},
					{ID: "second", Label: "Second turn", Detail: "Preview text"},
				}, messagenav.Options{
					OnNavigate: cbSig.Peek(),
				})
			})
		})
	}, testkit.WithSize(400, 360))
	if err := h.Click("First turn"); err != nil {
		t.Fatal(err)
	}
	if target := callbackTarget.Value(); target == nil || target.count != 1 || target.lastID != "first" {
		t.Fatal("rail did not use the navigation callback")
	}
	row, ok := h.Find("Second turn")
	if !ok {
		t.Fatal("second turn missing")
	}
	h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	h.Advance(220 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not open")
	}
	mounted.Set(false)
	callback = nil
	cbSig.Set(nil)
	stateSig.Set(nil)
	h.Frame()
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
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
	runtime.KeepAlive(h)
}
