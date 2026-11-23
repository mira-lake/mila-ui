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

func TestAfterLayoutOnlyFinalPassRuns(t *testing.T) {
	clicked := false
	var measured []bool
	tt := NewTester(func(c *Context) {
		inPass := clicked
		Button(c, "Change").OnClick(func() { clicked = true })
		AfterLayout(c, func() { measured = append(measured, inPass) })
	}, 300, 200)
	bounds, ok := tt.Find("Change")
	if !ok {
		t.Fatal("missing button")
	}
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	tt.Press(x, y)
	measured = nil
	tt.Release(x, y)
	if !clicked || len(measured) == 0 || tt.rt.afterLayout != nil {
		t.Fatal("layout observers were lost or retained")
	}
	for _, committed := range measured {
		if !committed {
			t.Fatal("a superseded pass ran its layout observer")
		}
	}
}
