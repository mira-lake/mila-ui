package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingDefinitionNavigationAndNativeEvidence(t *testing.T) {
	entry, ok := LookupCatalogCode("Working-01")
	if !ok || entry.NavigationGroup != "AI 对话与执行" || entry.NavigationModule != "工作状态" || entry.Topic != "working-state" {
		t.Fatal("state reference lost its permanent standard destination")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/Working-01")
			tt := newGalleryTester(t, s.View, float32(width), 1000)
			if !tt.HasText(stateCopy("zh-Hans", "WaitingMeaning")) || !tt.HasText(stateCopy("zh-Hans", "DisconnectedMeaning")) {
				t.Fatal("reference omitted task or connection definitions")
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("definitions-%d-dark-%v", width, dark))
			tt.Scroll(ui.Point{X: float32(width) / 2, Y: 800}, 0, 2400)
			tt.Frame()
			saveWorkingEvidence(t, tt, fmt.Sprintf("definitions-end-%d-dark-%v", width, dark))
			mustClick(t, tt, stateCopy("zh-Hans", "OpenExample"))
			if s.BrowserLocation() != "#components/Working-02" {
				t.Fatal("definition link did not reach its live example")
			}
			for _, key := range []string{"Waiting", "Completed", "Disconnected", "Running"} {
				mustClick(t, tt, workCopy("zh-Hans", key))
				tt.Advance(400 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("state-%s-%d-dark-%v", key, width, dark))
			}
			s.RestoreBrowserLocation("#components/module/working-state")
			tt.Frame()
			if s.Mode != "module" || !tt.HasText(stateCopy("zh-Hans", "WaitingMeaning")) {
				t.Fatal("standard type menu did not present the definition")
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("definition-module-%d-dark-%v", width, dark))
			tt.Close()
			s.Close()
		}
	}
}

func TestWorkingDemoKeepsResultsAcrossDisconnectAndStartsANewRound(t *testing.T) {
	d := workingBarDemo{}
	d.setMode(3)
	completed := d.options(5, "zh-Hans")
	d.Disconnected = true
	disconnected := d.options(5, "zh-Hans")
	if !disconnected.Disconnected || disconnected.Execution != working.ExecutionCompleted || !disconnected.Snapshot.Terminal || disconnected.Snapshot.Ref != completed.Snapshot.Ref || disconnected.Snapshot.Outcome != completed.Snapshot.Outcome {
		t.Fatal("connection event rewrote the observed execution result")
	}
	d.Disconnected = false
	d.beginRound()
	next := d.options(5, "zh-Hans")
	if next.Snapshot.Terminal || next.Snapshot.Ref.Round != "5" || next.Snapshot.Ref.Round == completed.Snapshot.Ref.Round || d.Tick != 0 {
		t.Fatal("new execution reused the previous round")
	}
	d.setMode(2)
	waiting := d.options(5, "zh-Hans")
	if waiting.Execution != working.ExecutionWaiting || waiting.Snapshot.Terminal || !waiting.AnimateActivity {
		t.Fatal("reply wait became a terminal fact or a decoration permission")
	}
}

func TestWorkingLifecycleWaitingAfterEndingUsesNewRound(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	d := &s.WorkingBars.Forms[5]
	tt.Advance(time.Second)
	mustClick(t, tt, workCopy("zh-Hans", "Completed"))
	ended := d.options(5, "zh-Hans").Snapshot
	mustClick(t, tt, workCopy("zh-Hans", "Completed"))
	if d.options(5, "zh-Hans").Snapshot.Ref != ended.Ref || d.Tick != 1 {
		t.Fatal("reselecting the same ending discarded the observed round")
	}

	mustClick(t, tt, workCopy("zh-Hans", "Waiting"))
	waiting := d.options(5, "zh-Hans")
	if waiting.Execution != working.ExecutionWaiting || waiting.Snapshot.Terminal || waiting.Snapshot.Ref == ended.Ref || d.Tick != 0 {
		t.Fatalf("waiting reused the ended round: ref=%+v terminal=%v tick=%d", waiting.Snapshot.Ref, waiting.Snapshot.Terminal, d.Tick)
	}
	tt.Advance(3 * time.Second)
	if d.Tick != 0 {
		t.Fatal("reply wait advanced the observation clock")
	}
	mustClick(t, tt, workCopy("zh-Hans", "Running"))
	tt.Advance(time.Second)
	if d.Tick != 1 || d.options(5, "zh-Hans").Snapshot.Ref != waiting.Snapshot.Ref {
		t.Fatal("reply did not resume the same round from its retained readings")
	}

	mustClick(t, tt, workCopy("zh-Hans", "Stopped"))
	stopped := d.options(5, "zh-Hans").Snapshot
	if stopped.Ref != waiting.Snapshot.Ref || !stopped.Terminal || d.Tick != 1 {
		t.Fatal("ending discarded the running round's observed readings")
	}
	mustClick(t, tt, workCopy("zh-Hans", "Failed"))
	failed := d.options(5, "zh-Hans").Snapshot
	if failed.Ref == stopped.Ref || !failed.Terminal || failed.Outcome == stopped.Outcome || d.Tick != 0 {
		t.Fatal("selecting a different ending rewrote the confirmed round")
	}

	mustClick(t, tt, workCopy("zh-Hans", "Empty"))
	if _, ok := tt.AccessByRole(ui.RoleButton, "详情"); ok {
		t.Fatal("unobserved slot exposed the previous round's detail")
	}
	mustClick(t, tt, workCopy("zh-Hans", "Waiting"))
	remounted := d.options(5, "zh-Hans")
	if !remounted.Visible || remounted.Snapshot.Ref == failed.Ref || remounted.Snapshot.Terminal {
		t.Fatal("the first reply-wait observation did not mount a fresh round")
	}
}

func TestWorkingDefinitionsResizeInPlace(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-01")
	tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	for _, width := range []float32{1440, 480, 1440} {
		tt.Resize(width, 1000)
		tt.Frame()
		bar, ok := tt.AccessByRole(ui.RoleStatus, "Thinking")
		if !ok {
			t.Fatal("missing working status")
		}
		code, ok := tt.Find("ExecutionThinking")
		if !ok {
			t.Fatal("missing working definition")
		}
		if width < 680 {
			if code.Y < bar.Bounds.Y+bar.Bounds.H || code.X >= width/2 {
				t.Errorf("at width %.0f expected stacked definition, bar=%v code=%v", width, bar.Bounds, code)
			}
		} else if code.X <= bar.Bounds.X+bar.Bounds.W || code.Y > bar.Bounds.Y+bar.Bounds.H {
			t.Errorf("at width %.0f expected side by side, bar=%v code=%v", width, bar.Bounds, code)
		}
	}
	if detail := s.workingStateSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Working-01") {
		t.Fatalf("Working-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}
