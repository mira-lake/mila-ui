package gallery

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestParallelCommandRowsKeepTheirRunningAppearance(t *testing.T) {
	d := executionGroupDemo{source: "parallel"}
	tt := ui.NewTester(d.render, 620, 540)
	tt.SetLocale("en")
	tt.Advance(3 * time.Second)
	first := tt.Image()
	before := bytes.Clone(first.Pix)
	tt.Advance(900 * time.Millisecond)
	after := tt.Image()
	changed := func(left, top, right, bottom int) bool {
		for y := top; y < bottom; y++ {
			begin, end := after.PixOffset(left, y), after.PixOffset(right, y)
			if !bytes.Equal(before[begin:end], after.Pix[begin:end]) {
				return true
			}
		}
		return false
	}
	for _, entry := range parallelCommands {
		entry = entry.runningCommand()
		o := entry.header("en")
		row, ok := tt.Find(strings.Join([]string{o.Name, o.Summary, o.Status}, " "))
		if !ok {
			t.Fatalf("missing running command %q", o.Summary)
		}
		// Sample the upper edge away from text, the spinner and the corners.
		right, top := int(row.X+row.W), int(row.Y)
		if !changed(int(row.X)+12, top-1, right-12, top+2) {
			t.Fatalf("running command %q lost its animated outline", o.Summary)
		}
		middle := int(row.Y + row.H/2)
		if !changed(right-48, middle-7, right-22, middle+7) {
			t.Fatalf("running command %q lost its spinner", o.Summary)
		}
	}
}

func TestExecutionGroupTracksEachParallelReceipt(t *testing.T) {
	var d executionGroupDemo
	tt := ui.NewTesterWith(d.render, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "Parallel commands · 8×")
	for _, sample := range []struct {
		ms, shown, active int
	}{{0, 1, 1}, {2200, 3, 3}, {8500, 3, 2}, {10000, 3, 1}, {13000, 3, 0}} {
		tt.Advance(d.start.Add(time.Duration(sample.ms) * time.Millisecond).Sub(tt.Now()))
		want := fmt.Sprintf("Execution Calls · %d Done", sample.shown)
		if sample.active > 0 {
			want = fmt.Sprintf("Execution %d running · Calls · %d Running", sample.active, sample.shown)
		}
		if group, ok := tt.AccessByRole(ui.RoleDisclosure, want); !ok || !group.Expanded {
			t.Fatalf("at %dms expected open %q", sample.ms, want)
		}
		for i, entry := range parallelCommands[:sample.shown] {
			if i >= sample.shown-sample.active {
				entry = entry.runningCommand()
			}
			o := entry.header("en")
			label := strings.TrimSpace(strings.Join([]string{o.Name, o.Summary, o.Status, o.Elapsed}, " "))
			if _, ok := tt.AccessByRole(ui.RoleDisclosure, label); !ok {
				t.Fatalf("at %dms missing command %d with status %s", sample.ms, i, o.Status)
			}
		}
	}
	mustClick(t, tt, "Replay this stage")
	if d.source != "parallel" || len(d.rows) != 1 {
		t.Fatal("replay did not restart the parallel recording")
	}
}

func TestExecutionGroupShowsChronologicalChildrenAndPreservesReading(t *testing.T) {
	if len(groupRecording) != 7 || groupRecording[5].Item.Type != "Reasoning" {
		t.Fatal("the stage needs four consecutive calls, their public summary and both messages")
	}
	for _, keep := range []bool{false, true} {
		var d executionGroupDemo
		tt := ui.NewTesterWith(d.render, 420, 1300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution Calls · 1 Recorded"); !ok {
			t.Fatal("waiting for the next recorded arrival must leave the group idle")
		}
		for i, line := range []int{1483, 1486, 1490, 1513} {
			if i > 0 {
				tt.Advance(1600 * time.Millisecond)
			}
			if len(d.rows) != i+1 || groupRecording[i+1].Line != line {
				t.Fatal("wrong receipt order", line, len(d.rows))
			}
			if keep && i == 1 {
				live := groupRecording[2].runningCommand()
				o := live.header("en")
				mustClick(t, tt, o.Name+" "+o.Summary+" "+o.Status)
				if tt.HasText("exit 1") || !tt.HasText("Waiting for output") {
					t.Fatal("running test leaked its final receipt")
				}
			}
		}
		tt.Advance(1600 * time.Millisecond)
		if !tt.HasText("Waiting for gallery tests") || len(d.rows) != 5 {
			t.Fatal("public summary became a prose boundary")
		}
		tt.Advance(1600 * time.Millisecond)
		const head = "Execution Calls · 4 · 1 failed Done"
		mark, ok := tt.AccessByRole(ui.RoleDisclosure, head)
		if !ok || mark.Expanded != keep {
			t.Fatalf("following prose: group found=%v expanded=%v want %v", ok, mark.Expanded, keep)
		}
		if !keep {
			tt.ClickAt(mark.Bounds.X+18, mark.Bounds.Y+mark.Bounds.H/2)
		}
		if !tt.HasText("Waiting for gallery tests") {
			t.Fatal("lost captured children")
		}
		mustClick(t, tt, "Replay this stage")
		if len(d.rows) != 1 || tt.HasText("Waiting for gallery tests") {
			t.Fatal("replay did not reset")
		}
	}
}

func TestToolCallDirectoryRoutesAndExecutionEffects(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	for i, slug := range []string{"tool-call-states", "tool-call", "tool-call-groups", "tool-call-story", "tool-call-effects"} {
		e, ok := LookupCatalogID(slug)
		if !ok || e.Code != "ToolCall-0"+string(rune('1'+i)) {
			t.Fatal("wrong catalog position", slug, e.Code)
		}
		byPage, ok := LookupCatalogPage(e.Index)
		if !ok || byPage.ID != slug {
			t.Fatal("numeric alias lost", slug)
		}
		s.RestoreBrowserLocation("#components/" + slug)
		if s.BrowserLocation() != "#components/"+e.Code {
			t.Fatal("slug no longer resolves", slug, s.BrowserLocation())
		}
	}
	var d executionEffectsDemo
	tt := ui.NewTester(d.render, 400, 300)
	tt.SetLocale("en")
	mustClick(t, tt, "Play /recap effect")
	if d.active != "callHeadRecapName" || d.until.IsZero() {
		t.Fatal("missing selected recap beam")
	}
	tt.Advance(7 * time.Second)
	if tt.FramePending() {
		t.Fatal("effects index continued animating after playback")
	}
}

func TestExecutionGroupFiltersNavigationReview(t *testing.T) {
	var d executionGroupDemo
	tt := ui.NewTesterWith(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { d.render(c) }) }, 385, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, "Navigation review")
	const head = "Execution Calls · 13 Done"
	mark, ok := tt.AccessByRole(ui.RoleDisclosure, head)
	if !ok || mark.Expanded {
		t.Fatal("expected the completed navigation review")
	}
	toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Thinking 11")
	if !ok {
		bar, _ := tt.Access("Filter by activity type")
		t.Fatalf("first category missing, bar=%+v head=%+v texts=%q", bar.Bounds, mark.Bounds, tt.Texts())
	}
	tt.ClickAt(toggle.Bounds.X+toggle.Bounds.W/2, toggle.Bounds.Y+toggle.Bounds.H/2)
	if d.group.Filter() != "thought" || len(d.rows) != 11 {
		t.Fatalf("clicking the tag should show eleven public summaries, filter=%q rows=%d", d.group.Filter(), len(d.rows))
	}
	mustClick(t, tt, "More activity types")
	mustClick(t, tt, "MCP 1")
	chosen, ok := tt.AccessByRole(ui.RoleToggleButton, "MCP 1")
	if !ok || !chosen.Checked || d.group.Filter() != "mcp" {
		t.Fatalf("selection from overflow should return inline: %+v, filter=%q", chosen, d.group.Filter())
	}
	if !tt.HasText("demo.thread_read") || tt.HasText("Checking row-mask rendering") {
		t.Fatal("MCP filter leaked or lost rows")
	}
	mustClick(t, tt, "MCP 1")
	if d.group.Filter() != "" || len(d.rows) != len(navigationReview) || !tt.HasText("Checking row-mask rendering") {
		t.Fatal("second activation should restore chronological history")
	}
	mark, _ = tt.AccessByRole(ui.RoleDisclosure, head)
	tt.ClickAt(mark.Bounds.X+mark.Bounds.W-10, mark.Bounds.Y+mark.Bounds.H/2)
	if mark, _ = tt.AccessByRole(ui.RoleDisclosure, head); mark.Expanded {
		t.Fatalf("arrow did not fold group: %+v", mark)
	}
	tt.ClickAt(mark.Bounds.X+18, mark.Bounds.Y+mark.Bounds.H/2)
	if mark, _ = tt.AccessByRole(ui.RoleDisclosure, head); !mark.Expanded {
		t.Fatal("title did not reopen group")
	}
}
