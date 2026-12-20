package workbench

import (
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReportExampleReplay(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		history := sessionTranscriptState{}
		request := sessionExtraMessage{text: wbText(locale, "报告", "Report")}
		if len(history.replyFor(locale, request, 1).text) >= 4096 {
			t.Fatal("regular conversation received the report example")
		}
		history.saved = savedHistory{locale: locale, count: longSessionTurns - 2, report: configurationReport(locale)}
		r := history.replyFor(locale, request, longSessionTurns+1)
		if len(r.text) < 128<<10 || r.text != history.message(history.count()-1).reply.source.Peek() || len(r.ends) < 2 || len(r.ends) > 120 {
			t.Fatalf("%s: %d bytes in %d fragments", locale, len(r.text), len(r.ends))
		}
		prev := 0
		for _, end := range r.ends {
			if end <= prev || !utf8.ValidString(r.text[prev:end]) {
				t.Fatal("bad report fragment", prev, end)
			}
			prev = end
		}
		if prev != len(r.text) {
			t.Fatal("missing end of report")
		}
	}
}

func TestSessionReportReading(t *testing.T) {
	t.Run("live", func(t *testing.T) { testSessionReportReading(t, false) })
	t.Run("background-queue", func(t *testing.T) { testSessionReportReading(t, true) })
}

func visibleReportHeading(t *testing.T, tt *ui.Tester, track ui.Rect) ui.AccessInfo {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleHeading && strings.Contains(n.Name, " · ") && n.Bounds.Y > track.Y+10 && n.Bounds.Y+n.Bounds.H < track.Y+track.H {
			return n
		}
	}
	t.Fatal("no numbered report heading in view")
	return ui.AccessInfo{}
}

// A width change rewraps the first sections even when the reader is
// far down the same reply.
func TestSessionReportReadingAcrossPanelResize(t *testing.T) {
	s := New()
	defer s.Close()
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{Chrome: ChromeWindows})
	}, 960, 1626)
	tt.SetLocale("en")
	s.OpenReportSession()
	v := &s.b1.sessions[reportSessionID].anchor.sessionView
	settle := func() {
		for range 30 {
			tt.Frame()
		}
	}
	settle()
	toggle := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		settle()
	}
	checkReturn := func(heading ui.AccessInfo) {
		t.Helper()
		b, ok := tt.Find(heading.Name)
		if !ok || math.Abs(float64(b.Y-heading.Bounds.Y)) > 1 || !tt.HasText("Jump to latest") {
			t.Fatalf("after restoring the pane, %q moved from %.2f to %+v", heading.Name, heading.Bounds.Y, b)
		}
	}

	// Near a section boundary the text above it can become shorter
	// than the offset at which reading stopped.
	tt.Scroll(v.canvas.ScrollBounds().Center(), 0, -480)
	settle()
	nearEnd := visibleReportHeading(t, tt, v.canvas.ScrollBounds())

	// The list can place a row twice before the first scroll correction
	// becomes visible, for example after resizing in a different session.
	for _, width := range []float32{1480, 960} {
		s.OpenLongSession()
		settle()
		tt.Resize(width, 1626)
		settle()
		s.OpenReportSession()
		settle()
	}
	checkReturn(nearEnd)

	toggle("Collapse tool panel")
	toggle("Expand tool panel")
	checkReturn(nearEnd)

	v.canvas.FollowLatest()
	settle()
	toggle("Collapse tool panel")
	focusSessionInput(t, tt)
	tt.Type("next question")
	for range 3 {
		tt.Scroll(v.canvas.ScrollBounds().Center(), 0, -2270)
		settle()
	}
	heading := visibleReportHeading(t, tt, v.canvas.ScrollBounds())
	for _, label := range []string{"Expand tool panel", "Collapse tool panel"} {
		toggle(label)
		track := v.canvas.ScrollBounds()
		b, ok := tt.Find(heading.Name)
		if !ok || b.Y < track.Y || b.Y+b.H > track.Y+track.H || !tt.HasText("Jump to latest") {
			t.Fatalf("%s lost %q at %+v", label, heading.Name, b)
		}
	}
	checkReturn(heading)
	if v.composer.Text != "next question" {
		t.Fatal("panel resize lost the draft")
	}
}

// A panel transition may paint the same intermediate width more than
// once before posted work runs. Only the settled table fit should
// replace the visible report sections.
func TestSessionReportPanelTableFit(t *testing.T) {
	s := New()
	defer s.Close()
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{Chrome: ChromeWindows})
	}, 1480, 942)
	tt.SetLocale("zh-Hans")
	s.OpenReportSession()
	for range 16 {
		tt.Frame()
	}
	for _, label := range []string{"收起右侧面板", "展开右侧面板"} {
		button, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatal("missing panel toggle", label)
		}
		wasClosed := s.layoutPrefs.ToolClosed
		before := len(tt.Remakes())
		tt.ClickAt(button.Bounds.Center())
		for range 44 {
			tt.Frame()
		}
		if s.layoutPrefs.ToolClosed == wasClosed {
			t.Fatal("panel did not toggle", label)
		}
		if !tt.HasText("检查汇总") {
			t.Fatal("lost the end of the report", label)
		}
		replacements := 0
		for _, r := range tt.Remakes()[before:] {
			// Count large replacements once, excluding newly shown panels.
			if r.Remade() && r.Inside == "" && min(r.Made, r.Retired) > 100 {
				replacements++
			}
		}
		if replacements > 1 {
			t.Fatalf("%s caused %d large replacements", label, replacements)
		}
	}
}

func testSessionReportReading(t *testing.T, background bool) {
	s := New()
	defer s.Close()
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{Chrome: ChromeWindows})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	s.OpenReportSession()
	settle := func() {
		for range 4 {
			tt.Frame()
		}
	}
	settle()
	v := &s.b1.sessions[reportSessionID].anchor.sessionView
	track := v.canvas.ScrollBounds()
	scroll := v.canvas.Scroll
	history := &v.transcript
	summaryVisible := func() bool {
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleHeading && node.Name == "Report summary" && node.Bounds.Y >= track.Y && node.Bounds.Y+node.Bounds.H <= track.Y+track.H {
				return true
			}
		}
		return false
	}
	if history.count() != longSessionTurns-2 || scroll.MaxY()-scroll.Y() > 1 || !summaryVisible() {
		t.Fatalf("missing report at end of %d messages, %.1f / %.1f", history.count(), scroll.Y(), scroll.MaxY())
	}
	// Read a named section, not just the estimated scroll offset.
	for range 32 {
		tt.Scroll(track.Center(), 0, -140)
	}
	settle()
	heading := visibleReportHeading(t, tt, track)
	s.OpenLongSession()
	settle()
	if v.mounted != nil || len(history.anchors) > 0 {
		t.Fatal("report stayed mounted")
	}
	s.OpenReportSession()
	for range 4 {
		tt.Frame()
		b, ok := tt.Find(heading.Name)
		if !ok || math.Abs(float64(b.Y-heading.Bounds.Y)) > 1 {
			t.Fatalf("%q moved from %.1f to %+v on return", heading.Name, heading.Bounds.Y, b)
		}
	}
	focusSessionInput(t, tt)
	tt.Type("report")
	tt.Key(0, ui.KeyEnter)
	r := v.script
	if r == nil || r.text != history.saved.report {
		t.Fatal("report didn't replay through the composer")
	}
	for range 50 {
		tt.Frame()
	}
	if r.delivered == 0 || r.delivered >= len(r.ends) {
		t.Fatal("missing live report")
	}
	if background {
		tt.Type("report")
		tt.Key(0, ui.KeyEnter)
		if v.script != r || v.composer.OrchestrationMessageCount() != 1 {
			t.Fatal("second report did not enter the queue")
		}
	}
	tt.Type("next question")
	for range 7 {
		tt.Scroll(track.Center(), 0, -170)
	}
	settle()
	reading := visibleReportHeading(t, tt, track)
	if background {
		before := len(history.extraMsgs)
		s.OpenLongSession()
		settle()
		if v.mounted != nil || len(history.anchors) > 0 || tt.HasText("next question") {
			t.Fatal("report or draft still visible in another session")
		}
		tt.Advance(time.Duration(2*len(r.ends)+2) * replyInterval)
		if len(history.extraMsgs) != before+1 || v.script != nil || v.composer.OrchestrationMessageCount() != 0 {
			t.Fatal("queued report did not finish once in the background")
		}
		if last := history.message(history.saved.count + before).reply; last == nil || last == r.reply || last.source.Peek() != history.saved.report {
			t.Fatal("missing second report")
		}
		s.OpenReportSession()
	} else {
		for frame := 0; v.script != nil && frame < 800; frame++ {
			tt.Frame()
		}
		if !tt.Focused("Message composer") {
			t.Fatal("stream took focus from the composer")
		}
	}
	settle()
	if v.script != nil || r.reply.source.Peek() != history.saved.report || r.reply.streaming.Peek() || v.composer.Text != "next question" {
		t.Fatal("lost a fragment or the pending draft")
	}
	held := false
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleHeading && node.Name == reading.Name && math.Abs(float64(node.Bounds.Y-reading.Bounds.Y)) <= 1 {
			held = true
		}
	}
	if !held {
		t.Fatalf("new output displaced %q at %.1f", reading.Name, reading.Bounds.Y)
	}
	if err := tt.Click("Jump to latest"); err != nil {
		t.Fatal(err)
	}
	settle()
	last := &history.extraMsgs[len(history.extraMsgs)-1]
	if scroll.MaxY()-scroll.Y() > 1 || !summaryVisible() || !history.anchors[last.anchorID()].Valid() || tt.HasText("Jump to latest") {
		t.Fatal("replayed report ended out of view")
	}
	if background {
		// Evict the final page. The preceding report will measure its
		// sections again when the directory jumps to the next prompt.
		for _, i := range []int{115, 3115, 8115, 4990} {
			if !history.scrollToAnchor(messageAnchor(i), &v.canvas) {
				t.Fatal("could not leave the report")
			}
			settle()
		}
		for i, q := range []string{"#10001", "#10002"} {
			if err := tt.Click("Open turn directory"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type(q)
			tt.Key(0, ui.KeyEnter)
			settle()
			target := history.anchors[history.extraMsgs[i].anchorID()].Bounds()
			if target.Empty() || target.Y < track.Y || target.Y+target.H > track.Y+track.H {
				t.Fatalf("%s landed outside the viewport after reloading: row=%+v track=%+v", q, target, track)
			}
		}
	}
}
