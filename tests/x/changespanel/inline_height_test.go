package changespanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestInlineNoteFitsBody(t *testing.T) {
	snapshot := func(body string) *changespanel.Data {
		return &changespanel.Data{
			Files: []changespanel.File{{Path: "a", OldText: "prior\nold line\nfollowing", NewText: "prior\nnew line\nfollowing"}},
			Notes: []changespanel.ReviewNote{{ID: "n", Path: "a", Line: 2, Body: body}},
		}
	}
	long := strings.Repeat("Please check this change before merging.\n", 5) + "Last line."
	src := ui.NewSignal(snapshot(long))
	var state changespanel.State
	state.ExpandAll(src.Peek().Files)
	prefs := &changespanel.Prefs{IndexClosed: true}
	tt := panelTester(t, func() {
		changespanel.Panel(&state, src, changespanel.Options{Prefs: prefs, OnDeleteNote: func(string) {}})
	}, 800, 1000)
	check := func() float32 {
		t.Helper()
		for range 6 {
			tt.Frame()
		}
		body, ok := tt.Find(src.Peek().Notes[0].Body)
		if !ok {
			t.Fatal("missing current note body")
		}
		before := findAccessLineContaining(t, tt, "new line")
		after := findAccessLineContaining(t, tt, "following")
		height := after.Y - before.Y - before.H
		if prefs.SplitMode == changespanel.DiffSplitSideBySide {
			var count int
			for _, line := range tt.AccessAll() {
				if strings.Contains(line.Name, "following") && line.Bounds.H > 0 {
					count++
					if line.Bounds.Y != after.Y {
						t.Fatalf("split lines misaligned: %+v and %+v", after, line.Bounds)
					}
				}
			}
			if count != 2 {
				t.Fatalf("got %d following lines in split view, want 2", count)
			}
		}
		if height < body.H || body.Y < before.Y+before.H || body.Y+body.H+theme.SpaceMicro > after.Y {
			t.Fatalf("note body %+v does not fit in %v DIP before next line %+v", body, height, after)
		}
		return height
	}
	wide := check()
	tt.Resize(260, 1000)
	if narrow := check(); narrow <= wide {
		t.Fatalf("narrow note height = %v, want more than %v", narrow, wide)
	}
	src.Set(snapshot("Short."))
	if short := check(); short >= wide {
		t.Fatalf("short note height = %v, want less than %v", short, wide)
	}
	src.Set(snapshot(long))
	if grown := check(); grown <= wide {
		t.Fatalf("edited note height = %v, want more than %v", grown, wide)
	}
	tt.Resize(800, 1000)
	prefs.SplitMode = changespanel.DiffSplitSideBySide
	state.Refresh()
	check()
	state.SetExpanded("a", false)
	tt.Frame()
	state.SetExpanded("a", true)
	check()
}
