package markdown

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRootRemovingAcceptedTailClearsAnimation(t *testing.T) {
	source := "old"
	event := AcceptedTail{Event: "history", Historical: true}
	options := Options{Tail: &event}
	tt := ui.NewTester(func(c *ui.Context) { View(c, source, &options) }, 700, 400)
	source += " new tail"
	event = AcceptedTail{Event: "append", Append: true}
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("tail was not active")
	}
	options.Tail = nil
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("removed tail retained a permanent redraw loop")
	}
	source += " while disabled"
	tt.Frame()
	options.Tail = &event
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("removed event replayed on re-attachment")
	}
	source += " next"
	event = AcceptedTail{Event: "next-append", Append: true}
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("new accepted append did not animate")
	}
}
