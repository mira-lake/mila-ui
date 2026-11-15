package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingDefinitionNavigationAndNativeEvidence(t *testing.T) {
	entry, ok := LookupCatalogCode("WorkingState-01")
	if !ok || entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "工作状态" || entry.Doc != "docs/components/working-state.md" {
		t.Fatal("state reference lost its permanent standard destination")
	}
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/WorkingState-01")
			tt := ui.NewTester(s.View, width, 1000)
			if !tt.HasText(stateCopy("zh-Hans", "WaitingMeaning")) || !tt.HasText(stateCopy("zh-Hans", "DisconnectedMeaning")) {
				t.Fatal("reference omitted task or connection definitions")
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("definitions-%d-dark-%v", width, dark))
			tt.Scroll(float32(width)/2, 800, 0, 2400)
			tt.Frame()
			saveWorkingEvidence(t, tt, fmt.Sprintf("definitions-end-%d-dark-%v", width, dark))
			mustClick(t, tt, stateCopy("zh-Hans", "OpenExample"))
			if s.BrowserLocation() != "#components/Working-01" {
				t.Fatal("definition link did not reach its live example")
			}
			for _, key := range []string{"Waiting", "Completed", "Disconnected", "Running"} {
				mustClick(t, tt, workCopy("zh-Hans", key))
				tt.Advance(400 * time.Millisecond)
				saveWorkingEvidence(t, tt, fmt.Sprintf("state-%s-%d-dark-%v", key, width, dark))
			}
			s.RestoreBrowserLocation("#components/module/state-definitions")
			tt.Frame()
			if s.Mode != "module" || !tt.HasText(stateCopy("zh-Hans", "WaitingMeaning")) {
				t.Fatal("standard type menu did not present the definition")
			}
			saveWorkingEvidence(t, tt, fmt.Sprintf("definition-module-%d-dark-%v", width, dark))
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
	if next.Snapshot.Terminal || next.Snapshot.Ref.Round == completed.Snapshot.Ref.Round || d.Tick != 0 || !strings.Contains(d.source(5, "zh-Hans"), `Round: "5"`) {
		t.Fatal("new execution reused the previous round or stale usage")
	}
	d.setMode(2)
	waiting := d.options(5, "zh-Hans")
	if waiting.Execution != working.ExecutionWaiting || waiting.Snapshot.Terminal || !waiting.AnimateActivity {
		t.Fatal("reply wait became a terminal fact or a decoration permission")
	}
}
