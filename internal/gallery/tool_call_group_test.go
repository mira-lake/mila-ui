package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestExecutionGroupShowsChronologicalChildrenAndPreservesReading(t *testing.T) {
	if len(groupRecording) != 7 || groupRecording[5].Item.Type != "Reasoning" {
		t.Fatal("the stage needs four consecutive calls, their public summary and both messages")
	}
	for _, keep := range []bool{false, true} {
		var d executionGroupDemo
		tt := ui.NewTesterWith(d.render, 420, 1300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		for i, line := range []int{1483, 1486, 1490, 1513} {
			if i > 0 {
				tt.Advance(1600 * time.Millisecond)
			}
			if len(d.rows) != i+1 || groupRecording[i+1].Line != line {
				t.Fatal("wrong receipt order", line, len(d.rows))
			}
			if keep && i == 1 {
				o := groupRecording[2].header("en")
				mustClick(t, tt, o.Name+" "+o.Summary+" "+o.Status+" "+o.Elapsed)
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
			mustClick(t, tt, head)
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
