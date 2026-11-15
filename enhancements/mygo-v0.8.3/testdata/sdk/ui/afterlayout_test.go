package ui

import "testing"

func TestAfterLayoutCommittedAndReleased(t *testing.T) {
	var h Handle
	calls := 0
	var committed Rect
	tt := NewTester(func(c *Context) {
		Box(c).Size(123, 45).Bind(&h)
		AfterLayout(c, func() { calls++; committed = h.Bounds(c) })
	}, 300, 200)
	if committed.W != 123 || committed.H != 45 {
		t.Fatalf("uncommitted geometry: %v", committed)
	}
	before := calls
	tt.Frame()
	if calls != before+1 {
		t.Fatalf("callbacks repeated: %d -> %d", before, calls)
	}
	if tt.FramePending() {
		t.Fatal("callback itself requested frames")
	}
}
