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
		history := sessionTranscriptState{extraMsgs: []sessionExtraMessage{{round: longSessionTurns}}}
		request := sessionExtraMessage{text: wbText(locale, "报告", "Report")}
		if len(history.replyFor(locale, request, 1).text) >= 4096 {
			t.Fatal("regular conversation received the report example")
		}
		history.seedReport(locale)
		r := history.replyFor(locale, request, longSessionTurns+1)
		if len(r.text) < 128<<10 || r.text != history.extraMsgs[0].reply.source.Peek() || len(r.ends) < 2 || len(r.ends) > 120 {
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
	if len(history.extraMsgs) != longSessionTurns-2 || scroll.MaxY()-scroll.Y() > 1 || !summaryVisible() {
		t.Fatalf("missing report at end of %d messages, %.1f / %.1f", len(history.extraMsgs), scroll.Y(), scroll.MaxY())
	}
	// Read a named section, not just the estimated scroll offset.
	for range 32 {
		tt.Scroll(track.Center(), 0, -140)
	}
	settle()
	var name string
	var y float32
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleHeading && strings.Contains(node.Name, " · ") && node.Bounds.Y > track.Y+20 && node.Bounds.Y+node.Bounds.H < track.Y+track.H {
			name, y = node.Name, node.Bounds.Y
			break
		}
	}
	if name == "" {
		t.Fatal("no numbered section after scrolling")
	}
	s.OpenLongSession()
	settle()
	if v.mounted != nil || len(history.anchors) > 0 {
		t.Fatal("report stayed mounted")
	}
	s.OpenReportSession()
	for range 4 {
		tt.Frame()
		b, ok := tt.Find(name)
		if !ok || math.Abs(float64(b.Y-y)) > 1 {
			t.Fatalf("%q moved from %.1f to %+v on return", name, y, b)
		}
	}
	focusSessionInput(t, tt)
	tt.Type("report")
	tt.Key(0, ui.KeyEnter)
	r := v.script
	if r == nil || r.text != history.report {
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
	var reading ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleHeading && strings.Contains(node.Name, " · ") && node.Bounds.Y > track.Y+10 && node.Bounds.Y+node.Bounds.H < track.Y+track.H {
			reading = node
			break
		}
	}
	if reading.Name == "" {
		t.Fatal("no section in the live reply")
	}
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
		if last := history.extraMsgs[before].reply; last == nil || last == r.reply || last.source.Peek() != history.report {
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
	if v.script != nil || r.reply.source.Peek() != history.report || r.reply.streaming.Peek() || v.composer.Text != "next question" {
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
}
