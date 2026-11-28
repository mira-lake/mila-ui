package testkit

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// NewTesterAt starts a Tester at the Unix millisecond of at. It replaces the
// global JS clock during construction, so callers must not use t.Parallel.
func NewTesterAt(t testing.TB, at time.Time, view func(*ui.Context), width, height int) *ui.Tester {
	t.Helper()
	ms := at.UnixMilli()
	date := js.Global().Get("Date")
	prototype := date.Get("prototype")
	getTime := prototype.Get("getTime")
	defer prototype.Set("getTime", getTime)
	prototype.Set("getTime", getTime.Call("bind", date.New(ms)))

	tt := ui.NewTester(view, width, height)
	if tt.Now().UnixMilli() != ms {
		t.Fatalf("tester clock = %v, want Unix millisecond %d", tt.Now(), ms)
	}
	return tt
}
