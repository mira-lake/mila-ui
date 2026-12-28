package gallery

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextPercentStandardDiscoveryAndIsolation(t *testing.T) {
	entry, ok := LookupCatalogCode("ContextMeter-01")
	if !ok || entry.Index != 230 || entry.Legacy || navigationGroup(entry) != "AI 观测与装配" || entry.NavigationModule != "上下文" {
		t.Fatal("shared reading standard was not discoverable")
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ContextMeter-01")
	tt := newGalleryTester(t, s.View, 1280, 1200)
	if !tt.HasExactText(percentCopy("zh-Hans", "ReadoutLabel")) || !tt.HasExactText(percentCopy("zh-Hans", "EntryLabel")) {
		t.Fatal("reading and breakdown must be identified")
	}
	if !tt.HasText("67.0%") {
		t.Fatal("missing initial shared reading")
	}
	mustClick(t, tt, percentCopy("zh-Hans", "Unknown"))
	if !tt.HasExactText(percentCopy("zh-Hans", "CapacityLabel")) || tt.HasExactText(percentCopy("zh-Hans", "EntryLabel")) {
		t.Fatal("unknown context advertised a breakdown")
	}
	mustClick(t, tt, percentCopy("zh-Hans", "Elevated"))
	tt.Advance(time.Second)
	if !tt.HasText("82.0%") || s.ContextPercents.Form.Used.Peek() != 82 || (s.ContextPercents.Preview.Used != nil && s.ContextPercents.Preview.Used.Peek() == 82) {
		t.Fatal("state did not update locally or crossed into the directory preview")
	}
	wantCode := compiledExample("ContextMeter-01")
	if detail := s.contextPercentSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("ContextMeter-01 expected static compiled example: dynamic=%v", detail.BuildCode != nil)
	}
	if len(s.ContextPercents.Form.capacity.Snapshot().Categories) != 5 || !strings.Contains(wantCode, "snapshot.Categories") || !strings.Contains(wantCode, `Text: "134k"`) {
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
	if s.ContextPercents.Form.capacity.Expanded() || !strings.Contains(s.ContextPercents.Form.lastFeedback.Peek(), percentCopy("zh-Hans", "ReadFull")) {
		t.Fatalf("direct Level-1 read icon failed: expanded=%v feedback=%q", s.ContextPercents.Form.capacity.Expanded(), s.ContextPercents.Form.lastFeedback.Peek())
	}
	mustClick(t, tt, "展开明细")
	tt.Advance(time.Second)
	if !tt.HasText(percentCopy("zh-Hans", "System")) || !tt.HasText(windowCopy("zh-Hans", "Reserve")) || !tt.HasText("剩余可用") {
		t.Fatalf("expanded details did not show breakdown and budget rows: %v", tt.Texts())
	}
	// Clicking 压缩上下文 auto-closes immediately, enters waiting motion; reopening mid-compaction shows active state.
	mustClick(t, tt, "压缩上下文")
	tt.Advance(500 * time.Millisecond)
	if s.ContextPercents.Form.capacity.Open() || s.ContextPercents.Form.Compaction.Peek().Phase != contextmeter.ContextCompactionRunning || !galleryPending(tt) {
		t.Fatalf("quick compact failed to enter waiting animation cleanly: open=%v phase=%v pending=%v", s.ContextPercents.Form.capacity.Open(), s.ContextPercents.Form.Compaction.Peek().Phase, galleryPending(tt))
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	ring, ok := tt.AccessByRole(ui.RoleButton, "上下文容量 82.0%")
	if !ok || ring.Bounds.Empty() {
		t.Fatal("missing ring during compaction")
	}
	r := ring.Bounds
	sample := func() []byte { return galleryRegionPixels(tt, int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)) }
	checkMotion := func(moving bool) {
		t.Helper()
		start := sample()
		tt.Advance(300 * time.Millisecond)
		if slices.Equal(start, sample()) == moving || s.ContextPercents.Form.Compaction.Peek().Phase != contextmeter.ContextCompactionRunning {
			t.Fatalf("expected ring motion=%t while compaction is pending", moving)
		}
	}
	checkMotion(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(200 * time.Millisecond)
	checkMotion(false)
	tt.SetPreferences(ui.Preferences{})
	// Reopen mid-compaction -> displays compacting badge + PixelButton busy label.
	mustClick(t, tt, "上下文容量 82.0%")
	tt.Advance(400 * time.Millisecond)
	if !s.ContextPercents.Form.capacity.Open() || !tt.HasText("正在压缩") || !tt.HasText("正在生成摘要") {
		t.Fatalf("reopening popover mid-compaction did not display compacting state: open=%v texts=%v", s.ContextPercents.Form.capacity.Open(), tt.Texts())
	}
	// Close popover and let the 4.5s compaction finish.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(4200 * time.Millisecond)
	if s.ContextPercents.Form.Compaction.Peek().Phase != contextmeter.ContextCompactionDone || s.ContextPercents.Form.Used.Peek() >= 82 || !s.ContextPercents.Form.Compaction.Peek().Released.Known {
		t.Fatalf("quick compact did not finish with explicit receipt: phase=%v used=%v released=%+v", s.ContextPercents.Form.Compaction.Peek().Phase, s.ContextPercents.Form.Used.Peek(), s.ContextPercents.Form.Compaction.Peek().Released)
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
	if detail := s.contextPercentSections(); detail.BuildCode != nil || detail.resolveCode() != wantCode {
		t.Fatalf("ContextMeter-01 compiled snippet drifted after live updates:\n%s", detail.resolveCode())
	}
	mustClick(t, tt, percentCopy("zh-Hans", "Unknown"))
	if !tt.HasText("—") || s.ContextPercents.Form.capacity.Snapshot().Used.Known {
		t.Fatal("unknown reading became a known zero")
	}
	s.locale = "en"
	if got := s.contextPercentSections().resolveCode(); got != wantCode {
		t.Fatalf("ContextMeter-01 snippet changed under English locale")
	}
	s.locale = "zh-Hans"
	s.RestoreBrowserLocation("#components/module/context")
	tt.Frame()
	if s.ContextPercents.Module.capacity == s.ContextPercents.Form.capacity || !tt.HasText("67.0%") {
		t.Fatal("module and retained detail shared a native anchor or demo state")
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	s.RestoreBrowserLocation("#components/ContextMeter-01")
	tt.Frame()
	if !s.ContextPercents.Form.Unknown.Peek() || !tt.HasText("—") {
		t.Fatal("navigation discarded the original detail state")
	}
	tt.Advance(1800 * time.Millisecond)
	if galleryPending(tt) {
		t.Fatal("the settled reading standard kept requesting frames")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(1800 * time.Millisecond)
	if galleryPending(tt) {
		t.Fatal("the hidden reading standard kept requesting frames")
	}
}

func TestContextPercentCopiedReadingTracksCapacity(t *testing.T) {
	setup, view, ok := strings.Cut(compiledExample("ContextMeter-01"), "// In View,")
	if !ok {
		t.Fatal("copyable reading has no view")
	}
	src := `package input_test
import (
	"testing"
	"time"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)
func TestCopiedContextPercent(t *testing.T) {
` + setup + `
	handleRead := func(contextmeter.ContextRead) {}
	handleCompact := func() {}
	tt := ui.NewTester(func() {
		// In View,` + view + `
	}, 480, 420)
	defer tt.Close()
	tt.SetLocale("en")
	check := func(want string) {
		t.Helper()
		if _, ok := tt.AccessNamed(want); !ok {
			t.Fatalf("missing standalone reading %s: %v", want, tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Context capacity "+want); !ok {
			t.Fatalf("missing ring reading %s: %v", want, tt.Texts())
		}
	}
	check("67.0%")
	snapshot.Used = contextmeter.ContextAmount{Known: true, Amount: 164000, Text: "164k"}
	if !capacity.Update(snapshot.Ref, snapshot) {
		t.Fatal("update rejected")
	}
	tt.Advance(time.Second)
	check("82.0%")
	if err := tt.Click("Context capacity 82.0%"); err != nil {
		t.Fatal(err)
	}
	if b, ok := tt.AccessByRole(ui.RoleButton, "Compact context"); !ok || b.Disabled {
		t.Fatal("known capacity did not allow compaction")
	}
	snapshot.Used = contextmeter.ContextAmount{}
	if !capacity.Update(snapshot.Ref, snapshot) {
		t.Fatal("unknown rejected")
	}
	tt.Advance(time.Second)
	if b, ok := tt.AccessByRole(ui.RoleButton, "Compact context"); !ok || !b.Disabled {
		t.Fatal("unknown capacity did not disable compaction")
	}
	tt.Key(0, ui.KeyEscape)
	check("—")
}
`
	testCopiedUsage(t, src, "TestCopiedContextPercent")
}

func TestVisualStandardsNativeLayouts(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for _, route := range []string{"#components/ContextMeter-01", "#components/module/context", "#components/module/design-foundations", "#components/DesignFoundation-01"} {
				s := New()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation(route)
				tt := newGalleryTester(t, s.View, float32(width), 1100)
				tt.Advance(time.Second)
				if width < 900 {
					mustClick(t, tt, "组件目录")
				}
				if !tt.HasText(navigationText("zh-Hans", "视觉与动效")) {
					t.Fatal("missing top-level visual standards")
				}
				if width < 900 {
					tt.Key(0, ui.KeyEscape)
					tt.Advance(time.Second)
				}
				name := fmt.Sprintf("standard-%d-dark%t-%s", width, dark, strings.NewReplacer("#components/", "", "/", "-").Replace(route))
				contextWindowEvidence(t, tt, name)
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestContextPercentRetainsCurrentRequestAcrossUnmount(t *testing.T) {
	var d contextPercentDemo
	shown := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(shown, func() { renderContextPercent(&d, "demo") })
	}, 700, 680, ui.TesterOptions{ReduceMotion: true})
	d.Used.Set(82)
	tt.Frame()
	mustClick(t, tt, "上下文容量 82.0%")
	tt.Frame()
	mustClick(t, tt, "压缩上下文")
	if !d.running() {
		t.Fatal("request did not start")
	}
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("hidden request left %d timers", tt.Timers())
	}
	tt.Advance(contextPercentCompactDelay)
	if !d.running() || d.Used.Peek() != 82 {
		t.Fatal("hidden request published a receipt")
	}
	shown.Set(true)
	tt.Frame()
	if d.running() || !d.Compaction.Peek().Released.Known || d.Used.Peek() >= 82 || d.capacity.Snapshot().Used.Amount >= 164000 {
		t.Fatal("returning to the request lost its receipt")
	}
	d.Used.Set(0)
	tt.Frame()
	if !tt.HasText("0.0%") || !d.capacity.Snapshot().Used.Known {
		t.Fatalf("missing measured zero: %v", tt.Texts())
	}
	d.Unknown.Set(true)
	tt.Frame()
	if d.capacity.Snapshot().Used.Known || !tt.HasText("—") {
		t.Fatal("unavailable snapshot retained old reading")
	}
}
