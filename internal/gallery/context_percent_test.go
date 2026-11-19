package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
)

func TestContextPercentStandardDiscoveryAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("ContextPercent-01")
	if !ok || entry.Index != 230 || entry.Legacy || navigationGroup(entry) != "AI 组件" || entry.NavigationModule != "上下文" {
		t.Fatal("shared reading standard was not discoverable")
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextPercent-01")
	tt := ui.NewTester(s.View, 1280, 1200)
	if !tt.HasText("67.0%") {
		t.Fatal("missing initial shared reading")
	}
	mustClick(t, tt, percentCopy("zh-Hans", "Elevated"))
	tt.Advance(time.Second)
	if !tt.HasText("82.0%") || s.ContextPercents.Form.Used != 82 || s.ContextPercents.Preview.Used == 82 {
		t.Fatal("state did not update locally or crossed into the directory preview")
	}
	if len(s.ContextPercents.Form.capacity.Snapshot().Categories) != 5 || !strings.Contains(contextPercentSource(&s.ContextPercents.Form, "zh-Hans"), "snapshot.Categories") || !strings.Contains(contextPercentSource(&s.ContextPercents.Form, "zh-Hans"), `Text: "164k"`) {
		t.Fatal("default category composition did not populate popup snapshot and public usage")
	}
	mustClick(t, tt, "上下文容量 82.0%")
	tt.Advance(time.Second)
	if !tt.HasText("164k / 200k") || !tt.HasText("展开明细") || !tt.HasText("查看完整上下文") || !tt.HasText("压缩上下文") {
		t.Fatalf("the original ring did not open its two-stage capacity summary with direct footer icons: %v", tt.Texts())
	}
	// Level 1 direct full-context shortcut works without expanding details first.
	mustClick(t, tt, "查看完整上下文")
	tt.Frame()
	if s.ContextPercents.Form.capacity.Expanded() || !strings.Contains(s.ContextPercents.Form.lastFeedback, percentCopy("zh-Hans", "ReadFull")) {
		t.Fatalf("direct Level-1 read icon failed: expanded=%v feedback=%q", s.ContextPercents.Form.capacity.Expanded(), s.ContextPercents.Form.lastFeedback)
	}
	mustClick(t, tt, "展开明细")
	tt.Advance(time.Second)
	if !tt.HasText(percentCopy("zh-Hans", "System")) || !tt.HasText(windowCopy("zh-Hans", "Reserve")) || !tt.HasText("剩余可用") {
		t.Fatalf("expanded details did not show breakdown and budget rows: %v", tt.Texts())
	}
	// Clicking 压缩上下文 auto-closes immediately, enters waiting motion; reopening mid-compaction shows active state.
	mustClick(t, tt, "压缩上下文")
	tt.Advance(500 * time.Millisecond)
	if s.ContextPercents.Form.capacity.Open() || s.ContextPercents.Form.Compaction.Phase != meter.ContextCompactionRunning || !tt.FramePending() {
		t.Fatalf("quick compact failed to enter waiting animation cleanly: open=%v phase=%v pending=%v", s.ContextPercents.Form.capacity.Open(), s.ContextPercents.Form.Compaction.Phase, tt.FramePending())
	}
	// Reopen mid-compaction -> displays compacting badge + PixelButton busy label.
	mustClick(t, tt, "上下文容量 82.0%")
	tt.Advance(400 * time.Millisecond)
	if !s.ContextPercents.Form.capacity.Open() || !tt.HasText("正在压缩") || !tt.HasText("正在生成摘要") {
		t.Fatalf("reopening popover mid-compaction did not display compacting state: open=%v texts=%v", s.ContextPercents.Form.capacity.Open(), tt.Texts())
	}
	// Close popover and let the 4.5s compaction finish.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(4200 * time.Millisecond)
	if s.ContextPercents.Form.Compaction.Phase != meter.ContextCompactionDone || s.ContextPercents.Form.Used >= 82 || !s.ContextPercents.Form.Compaction.Released.Known {
		t.Fatalf("quick compact did not finish with explicit receipt: phase=%v used=%v released=%+v", s.ContextPercents.Form.Compaction.Phase, s.ContextPercents.Form.Used, s.ContextPercents.Form.Compaction.Released)
	}
	tt.Advance(1800 * time.Millisecond)

	// Toggle categories off -> clears categories cleanly.
	mustClick(t, tt, percentCopy("zh-Hans", "Categories"))
	if len(s.ContextPercents.Form.capacity.Snapshot().Categories) != 0 {
		t.Fatal("category toggle retained stale popup data")
	}
	mustClick(t, tt, percentCopy("zh-Hans", "Overflow"))
	tt.Advance(1800 * time.Millisecond)
	if !tt.HasText("110.0%") {
		t.Fatal("overflow was clipped")
	}
	source := contextPercentSource(&s.ContextPercents.Form, "zh-Hans")
	if !strings.Contains(source, "Amount: 220000") || !strings.Contains(source, "meter.ContextPercent(c, snapshot)") || !strings.Contains(source, `Remaining: meter.ContextAmount{Known: true, Amount: 0, Text: "0"}`) {
		t.Fatalf("usage did not match the current example:\n%s", source)
	}
	if n := testing.AllocsPerRun(20, func() { contextPercentSource(&s.ContextPercents.Form, "zh-Hans") }); n != 0 {
		t.Fatalf("unchanged usage source allocated %g", n)
	}
	mustClick(t, tt, percentCopy("zh-Hans", "Unknown"))
	if !tt.HasText("—") || !strings.Contains(contextPercentSource(&s.ContextPercents.Form, "zh-Hans"), "Known: false") {
		t.Fatal("unknown reading or source became a known zero")
	}
	s.RestoreBrowserLocation("#components/module/reading-standards")
	tt.Frame()
	if s.ContextPercents.Module.capacity == s.ContextPercents.Form.capacity || !tt.HasText("67.0%") {
		t.Fatal("module and retained detail shared a native anchor or demo state")
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	s.RestoreBrowserLocation("#components/ContextPercent-01")
	tt.Frame()
	if !s.ContextPercents.Form.Unknown || !tt.HasText("—") {
		t.Fatal("navigation discarded the original detail state")
	}
	tt.Advance(1800 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("the settled reading standard kept requesting frames")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(1800 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("the hidden reading standard kept requesting frames")
	}
}

func TestVisualStandardsNativeLayouts(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for _, route := range []string{"#components/ContextPercent-01", "#components/module/reading-standards", "#components/module/design-foundations", "#components/DesignFoundation-01"} {
				s := New()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation(route)
				tt := ui.NewTester(s.View, width, 1100)
				tt.Advance(time.Second)
				if width < 900 {
					mustClick(t, tt, "组件目录")
				}
				if !tt.HasText(navigationText("zh-Hans", "视觉标准")) {
					t.Fatal("missing top-level visual standards")
				}
				if width < 900 {
					tt.Key(0, ui.KeyEscape)
					tt.Advance(time.Second)
				}
				name := fmt.Sprintf("standard-%d-dark%t-%s", width, dark, strings.NewReplacer("#components/", "", "/", "-").Replace(route))
				contextWindowEvidence(t, tt, name)
				s.Close()
			}
		}
	}
}
