package gallery

import (
	"bytes"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func newStoryTester(t *testing.T, story *toolCallStoryDemo, prefs *toolCallIconSettings, locale string, width, height int, dark, reduceMotion bool) *ui.Tester {
	t.Helper()
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		palette := theme.Theme(dark)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background), style.Padding(16)).Children(func() {
			renderToolCallStory(story, prefs, true)
		})
	}, float32(width), float32(height), ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: reduceMotion},
	})
	tt.SetLocale(locale)
	return tt
}

// advanceStory moves the compressed timeline to the requested offset. The
// engine keeps a dense frame heartbeat, so each pass lands on the next frame
// boundary and repeated passes converge; a target inside a dense typing
// chain may rest just below it, which the callers tolerate.
func advanceStory(t *testing.T, tt *ui.Tester, story *toolCallStoryDemo, at int64) {
	t.Helper()
	if story.elapsed > at {
		t.Fatalf("cannot rewind timeline: %v > %v", story.elapsed, at)
	}
	speed := time.Duration(narrativeSpeedValue(story.speed))
	for guard := 0; guard < 256 && story.playing; guard++ {
		if story.elapsed >= at {
			return
		}
		wall := max(time.Millisecond, time.Duration(at-story.elapsed)*time.Millisecond/speed)
		tt.Advance(wall)
	}
}

// advanceToEnd runs the clock to the recording's completion boundary.
func advanceToEnd(t *testing.T, tt *ui.Tester, story *toolCallStoryDemo) {
	t.Helper()
	script := narrativePlayback()
	speed := time.Duration(narrativeSpeedValue(story.speed))
	for guard := 0; guard < 64 && story.playing; guard++ {
		wall := max(time.Millisecond, time.Duration(script.endAt-story.elapsed)*time.Millisecond/speed)
		tt.Advance(wall)
	}
	if story.playing {
		t.Fatalf("playback did not complete: elapsed=%v", story.elapsed)
	}
}

const narrativeFrameToleranceMs = 260

func TestNarrativePathsAndPlaybackCoverage(t *testing.T) {
	credentials := regexp.MustCompile(`(?i)\b(?:Bearer\s+[A-Za-z0-9._~+/-]{16,}|(?:sk-|gh[pousr]_|github_pat_)[A-Za-z0-9_-]{16,})`)
	if credentials.Match(narrativeSessionJSON) {
		t.Fatal("narrative contains a credential-shaped value")
	}
	checkPath := func(path string) {
		t.Helper()
		if path != "" && (!fs.ValidPath(path) || strings.ContainsAny(path, `:\`)) {
			t.Errorf("expected a relative source path, got %q", path)
		}
	}
	script := narrativePlayback()
	users, prose := 0, 0
	cats := make(map[string]int)
	failures := 0
	for i := range script.events {
		e := &script.events[i]
		if e.Item != nil {
			checkPath(e.Item.Cwd)
			checkPath(e.Item.Path)
			for _, cmd := range e.Item.Parsed {
				checkPath(cmd.Path)
			}
			for path, change := range e.Item.Changes {
				checkPath(path)
				checkPath(change.MovePath)
			}
		}
		for path := range e.Edit {
			checkPath(path)
		}
		switch e.Kind {
		case "user":
			users++
		case "prose":
			prose++
		}
		switch e.Kind {
		case "tool", "plan", "question", "approval", "compaction", "recap":
			cats[e.category()]++
		}
		if e.Item != nil && (e.Item.Status == "failed" || e.Item.Exit != nil && *e.Item.Exit != 0) {
			failures++
		}
		if (e.Kind == "tool" || e.Kind == "plan") && e.Line <= 0 {
			t.Fatalf("tool event %s lost its source line", e.Kind)
		}
		if i > 0 && e.At <= script.events[i-1].At {
			t.Fatalf("timeline is not strictly increasing at %d", i)
		}
	}
	if users < 2 {
		t.Fatalf("need at least two user turns, have %d", users)
	}
	if prose < 10 {
		t.Fatalf("too few assistant prose beats: %d", prose)
	}
	for _, want := range []string{"read", "search", "command", "edit", "thought", "web", "plan", "approval"} {
		if cats[want] == 0 {
			t.Fatalf("recording lacks %s rows: %v", want, cats)
		}
	}
	if failures < 2 {
		t.Fatalf("expected recorded failures, have %d", failures)
	}
	if script.question < 0 || script.approval < 0 || script.compaction < 0 || script.recap < 0 {
		t.Fatalf("missing gates: q=%d a=%d c=%d r=%d", script.question, script.approval, script.compaction, script.recap)
	}
	comp := &script.events[script.compaction]
	if comp.Before <= comp.After || comp.After <= 0 {
		t.Fatalf("compaction must shrink context: %d -> %d", comp.Before, comp.After)
	}
	q := &script.events[script.question]
	if len(q.Options) < 2 || strings.TrimSpace(q.Answer) == "" {
		t.Fatalf("question lost its options or recorded answer")
	}
	// The two inventory supplements keep their material keys.
	var sawExec, sawRecap bool
	for _, e := range script.events {
		sawExec = sawExec || e.SupplementExec == "callHeadPermission"
		sawRecap = sawRecap || e.Supplement == "callHeadRecap"
	}
	if !sawExec || !sawRecap {
		t.Fatal("supplement material keys missing")
	}
	var longCheck *narrativeEvent
	for i := range script.events {
		e := &script.events[i]
		if e.Item != nil && e.Item.ID == "t2-full-check" {
			longCheck = e
		}
	}
	if longCheck == nil || longCheck.Item.Duration == nil || longCheck.Item.Duration.Secs < 60 {
		t.Fatal("the full-check row lost its multi-minute duration")
	}
}

func TestToolCallStoryLiveStreamingLifecycle(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		locale       string
		dark         bool
		reduceMotion bool
	}{
		{"zh-Hans", true, false},
		{"en", false, true},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, tc.locale, 780, 3400, tc.dark, tc.reduceMotion)
			text := func(k string) string { return galleryText(tc.locale, k) }
			script := narrativePlayback()

			// 1. The user bubble is immediate; the opening prose streams.
			if !tt.HasText(script.userText(0, tc.locale)) {
				t.Fatal("missing the first recorded user message")
			}
			fullOpen := script.prose(1, "", tc.locale).full
			if tt.HasText(fullOpen) {
				t.Fatal("opening prose appeared all at once instead of streaming")
			}
			advanceStory(t, tt, &story, script.events[1].At+300)
			var firstStream string
			for _, s := range tt.Texts() {
				trimmed := strings.TrimSuffix(s, "|")
				if trimmed != "" && strings.HasPrefix(fullOpen, trimmed) && len([]rune(trimmed)) < len([]rune(fullOpen)) {
					firstStream = trimmed
					break
				}
			}
			if firstStream == "" || !utf8.ValidString(firstStream) {
				t.Fatalf("expected a valid partial UTF-8 stream, texts=%v", tt.Texts())
			}

			// 2. The proposal turn reaches its search, read and web rows.
			advanceStory(t, tt, &story, script.events[5].At)
			if !tt.HasText("(chart|heatmap|gauge|spark|treemap)") || !tt.HasText(text("callHeadFetchName")) {
				t.Fatal("turn 1 lost its recorded search or web lookup")
			}
			// 3. The group auto-folds when the findings prose begins.
			advanceStory(t, tt, &story, script.events[6].At+320)
			g1Head := text("callGroupName") + " " + galleryText(tc.locale, "callGroupCount", map[string]any{"count": 3}) + " " + text("callDone")
			g1, ok := tt.AccessByRole(ui.RoleDisclosure, g1Head)
			if !ok || g1.Expanded {
				t.Fatalf("expected the auto-folded proposal group %q, ok=%v expanded=%v", g1Head, ok, g1.Expanded)
			}

			// 3b. An expanded command streams its output while running.
			advanceStory(t, tt, &story, script.events[27].At)
			if r, ok := tt.Find("go test -v ./tests/chart"); !ok {
				t.Fatal("missing the full-check command row")
			} else {
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			advanceStory(t, tt, &story, script.events[27].At+2400)
			checkOut := story.rows["t2-full-check"].blocks["out"]
			if checkOut == nil || !strings.Contains(checkOut.Source(), "=== RUN   TestLineReadout") ||
				strings.Contains(checkOut.Source(), "12.138s") {
				t.Fatal("the running check did not stream its output line by line")
			}
			advanceStory(t, tt, &story, script.events[28].At)
			if !strings.Contains(checkOut.Source(), "12.138s") || !tt.HasText("11m 21s") {
				t.Fatal("the completed check lost its recorded output or duration label")
			}

			// 4. The compaction settles to its recorded counts.
			advanceStory(t, tt, &story, script.events[script.compaction].At)
			if !tt.HasText(text("callCompactActive")) {
				t.Fatal("compaction did not enter its active particle state")
			}
			advanceStory(t, tt, &story, script.events[script.compaction].At+narrativeCompaction.Milliseconds()+narrativeFrameToleranceMs)
			compactHeader := text("callHeadCompactName") + " 449k → 34k " + text("callDone") + " 1m 57s"
			compaction, ok := tt.AccessByRole(ui.RoleDisclosure, compactHeader)
			if !ok || compaction.Expanded || tt.HasText("33,792") {
				t.Fatal("compaction did not expose one completed, folded header")
			}
			// The old caption may still be painting its finite exit.
			tt.Advance(400 * time.Millisecond)
			if tt.HasText(text("callCompactActive")) {
				t.Fatal("the active compaction caption did not leave")
			}

			// 5. The question gate pauses as a standalone top-level card (never wrapped in a toolcall.Group).
			advanceStory(t, tt, &story, script.events[script.question].At)
			tt.Advance(350 * time.Millisecond) // let the reveal animation settle
			if story.playing || !story.question.open.Peek() || story.answered {
				t.Fatalf("expected a paused pending question: playing=%v open=%v answered=%v", story.playing, story.question.open.Peek(), story.answered)
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("a pending question must not keep scheduling frames")
			}
			qGroupHead := text("callGroupName") + " " + galleryText(tc.locale, "callGroupRequests", map[string]any{"count": 1}) + " " + text("callWaiting")
			if _, wrapped := tt.AccessByRole(ui.RoleDisclosure, qGroupHead); wrapped {
				t.Fatal("top-level question must not be wrapped inside an execution group")
			}
			qPendingHead := text("callHeadAskName") + " " + text("callStoryQuestionTopic") + " " + text("callAskWait")
			qCard, ok := tt.AccessByRole(ui.RoleDisclosure, qPendingHead)
			if !ok || !qCard.Expanded {
				t.Fatalf("missing expanded standalone question card %q: ok=%v expanded=%v", qPendingHead, ok, qCard.Expanded)
			}
			if qCard.Bounds.X != compaction.Bounds.X {
				t.Fatalf("standalone question must align with top-level compaction card: question=%+v compaction=%+v", qCard.Bounds, compaction.Bounds)
			}
			qMat := script.questionMaterial(tc.locale)
			if !tt.HasText(qMat.question.Question) || !tt.HasText(text("callAskWait")) {
				t.Fatal("pending question card missing its recorded question")
			}
			mustClick(t, tt, compactHeader)
			if !tt.HasText("448,948") || !tt.HasText("33,792") || !tt.HasText("−92%") {
				t.Fatal("opening the completed card should show the exact readings")
			}
			mustClick(t, tt, qMat.question.Options[0].Label)
			if !story.question.open.Peek() || story.answered {
				t.Fatal("selecting an option should keep the question open and pending")
			}
			mustClick(t, tt, text("callAskSend"))
			if !story.answered || !story.playing || story.question.open.Peek() {
				t.Fatalf("the reply did not settle, collapse, and resume: answered=%v playing=%v open=%v", story.answered, story.playing, story.question.open.Peek())
			}
			if !tt.HasText(qMat.question.Options[0].Label) {
				t.Fatal("the submitted option left the settled card")
			}
			// The standalone settled question remains directly visible across following prose.
			advanceStory(t, tt, &story, script.events[script.question].At+1400)
			compaction, ok = tt.AccessByRole(ui.RoleDisclosure, compactHeader)
			if !ok || !compaction.Expanded || !tt.HasText("448,948") || !tt.HasText("33,792") || !tt.HasText("−92%") {
				t.Fatal("following prose closed the compaction card")
			}
			choice := qMat.question.Options[0].Label
			questionHeader := text("callHeadAskName") + " " + choice + " · " + text("callStoryQuestionTopic") + " " + text("callAskOriginal")
			qSettled, ok := tt.AccessByRole(ui.RoleDisclosure, questionHeader)
			if !ok || qSettled.Expanded {
				t.Fatalf("standalone settled question should remain folded and directly visible: ok=%v expanded=%v", ok, qSettled.Expanded)
			}
			mustClick(t, tt, questionHeader)
			selected, ok := tt.AccessByRole(ui.RoleRadio, choice)
			if !ok || !selected.Disabled || !selected.Checked || !story.question.open.Peek() {
				t.Fatal("the answered narrative question did not reopen in place")
			}
			mustClick(t, tt, questionHeader)

			// 6. The approval gate settles in place and continues the group.
			advanceStory(t, tt, &story, script.events[script.approval].At)
			tt.Advance(350 * time.Millisecond) // let the reveal animation settle
			if story.playing || story.decision != "" {
				t.Fatalf("expected a paused pending approval: playing=%v decision=%q", story.playing, story.decision)
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("a pending approval must not keep scheduling frames")
			}
			aGroupHead := text("callGroupName") + " " + galleryText(tc.locale, "callGroupRequests", map[string]any{"count": 1}) + " " + text("callWaiting")
			aGroup, ok := tt.AccessByRole(ui.RoleDisclosure, aGroupHead)
			if !ok || !aGroup.Expanded {
				t.Fatalf("the approval must hold its group open: ok=%v expanded=%v", ok, aGroup.Expanded)
			}
			m := inventoryMaterials[script.events[script.approval].Supplement]
			if !tt.HasText(text("callApprovalOnce")) || !tt.HasText(text("callApprovalDescription")) || story.approval.request.blocks["proposal"].Source() != m.approval.Prompt {
				t.Fatal("pending approval lost its explanation, command or decision controls")
			}
			mustClick(t, tt, text("callApprovalOnce"))
			if story.decision != "approved" || !story.playing {
				t.Fatalf("allow once did not resume: decision=%q playing=%v", story.decision, story.playing)
			}
			// The approved execution and the turn's real chart source listing
			// land in the same execution group.
			advanceStory(t, tt, &story, script.events[38].At)
			if !tt.HasText(text("callCommand") + " " + m.headerSummary(tc.locale)) {
				t.Fatal("the approval's recorded execution receipt did not follow in place")
			}
			advanceStory(t, tt, &story, script.events[39].At)
			if r, ok := tt.Find("ls ui/chart/pie*.go"); !ok {
				t.Fatal("missing the turn's chart source listing row")
			} else {
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			advanceStory(t, tt, &story, script.events[40].At)
			if !tt.HasText("0.7s") {
				t.Fatal("the approval's execution lost its recorded duration label")
			}
			worktreeOut := story.rows["workspace-worktree"].blocks["out"]
			if worktreeOut == nil ||
				!strings.Contains(worktreeOut.Source(), "ui/chart/pie_motion.go") ||
				!strings.Contains(worktreeOut.Source(), "ui/chart/pie_state.go") {
				t.Fatal("the listing receipt lost its recorded output")
			}

			// 7. A failing recorded command settles with its exit code.
			advanceStory(t, tt, &story, script.events[43].At+200)
			if !tt.HasText("exit 2") {
				t.Fatal("the recorded missing-file failure lost its exit code")
			}
			if r, ok := tt.Find("rg -n \"Slice\" ui/chart/segments.go"); !ok {
				t.Fatal("missing the failing lookup row")
			} else {
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			painterOut := story.rows["workspace-painter-search"].blocks["out"]
			if painterOut == nil || !strings.Contains(painterOut.Source(), "rg: ui/chart/segments.go: No such file or directory") {
				t.Fatal("the recorded missing-file failure lost its output")
			}

			// 8. The closing reply streams and /recap generates, then settles.
			advanceStory(t, tt, &story, script.events[script.recap].At)
			if !tt.HasText(script.prose(script.final, "approved", tc.locale).full) || !tt.HasText(text("callRecapGenerating")) {
				t.Fatalf("playback did not reach the generating recap")
			}
			advanceToEnd(t, tt, &story)
			if tt.HasExactText(text("callStoryRecordedPath")) {
				t.Fatal("live playback showed preset answers")
			}
			recapSummary, recapNext := text("callStoryRecapSummary"), text("callStoryRecapNext")
			if tt.HasText(text("callRecapGenerating")) || !tt.HasText(recapSummary) || !tt.HasText(recapNext) {
				t.Fatal("the recorded /recap receipt did not settle")
			}
			tt.Resize(780, 4000)
			recapHeader := "/recap " + recapSummary + " " + text("callDone") + " 4.3s"
			recap, ok := tt.AccessByRole(ui.RoleDisclosure, recapHeader)
			if !ok || !recap.Expanded || !tt.HasText(text("callRecapReplay")) {
				t.Fatal("the full recap card did not settle open")
			}
			mustClick(t, tt, recapHeader)
			if tt.HasText(text("callRecapReplay")) || tt.HasText(recapNext) {
				t.Fatal("manual disclosure did not fold the whole recap")
			}
			// Let the closing reveal and hover animations run out; nothing may
			// schedule afterwards.
			for i := 0; i < 8 && (tt.FrameRequested() || tt.Timers() > 0); i++ {
				tt.Advance(200 * time.Millisecond)
			}
			if story.playing || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("completed playback must stop scheduling frames: playing=%v req=%v timers=%d", story.playing, tt.FrameRequested(), tt.Timers())
			}
		})
	}
}

func TestToolCallStoryApprovalReceiptsStayUnderFilters(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "en", 780, 3400, true, true)
	text := func(k string) string { return galleryText("en", k) }
	script := narrativePlayback()

	// The question gate precedes the approval; answer it first.
	advanceStory(t, tt, &story, script.events[script.question].At)
	mustClick(t, tt, script.events[script.question].Options[0])
	mustClick(t, tt, text("callAskSend"))

	advanceStory(t, tt, &story, script.events[script.approval].At)
	mustClick(t, tt, text("callApprovalOnce"))
	// Enough of the turn's rows exist to exercise the category toolbar.
	advanceStory(t, tt, &story, script.events[42].At)

	m := inventoryMaterials["callHeadPermission"]
	request := text("callHeadPermissionName") + " " + m.headerSummary("en") + " " + text("callApprovalAllowedOnce")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, request); !ok {
		t.Fatal("the settled approval receipt is not visible in the timeline")
	}
	// The command category folds into the strip's overflow menu; choosing it
	// must hide the settled request without losing the approved execution.
	mustClick(t, tt, text("callGroupMore"))
	mustClick(t, tt, text("callGroupFilter_command")+" 2")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, request); ok {
		t.Fatal("the settled receipt followed an unrelated category filter")
	}
	execution := text("callCommand") + " " + m.headerSummary("en") + " " + text("callDone") + " 0.7s"
	mustClick(t, tt, execution)
	input, ok := tt.AccessByRole(ui.RoleTextField, text("callInputBlock"))
	if !ok || !input.ReadOnly || input.Value != m.approval.Prompt || !tt.HasText("exit 0") {
		t.Fatalf("filtered execution must retain the full approved batch and exit status, got %q", input.Value)
	}
	mustClick(t, tt, text("callGroupFilter_command")+" 2")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, request); !ok {
		t.Fatal("the settled receipt was lost by the filter detour")
	}
	if !tt.HasText("ls ui/chart/pie*.go") {
		t.Fatal("returning to the timeline lost the recorded rows")
	}
}

func TestToolCallStoryDeniedBranchSkipsDependentRows(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "en", 780, 3400, true, true)
	text := func(k string) string { return galleryText("en", k) }
	script := narrativePlayback()

	advanceStory(t, tt, &story, script.events[script.question].At)
	mustClick(t, tt, script.events[script.question].Options[0])
	mustClick(t, tt, text("callAskSend"))
	advanceStory(t, tt, &story, script.events[script.approval].At)
	mustClick(t, tt, text("callDeny"))
	if story.decision != "denied" || !story.playing {
		t.Fatalf("deny did not settle in place and continue: decision=%q playing=%v", story.decision, story.playing)
	}
	advanceToEnd(t, tt, &story)
	if !tt.HasText(text("callStoryDeniedClose")) {
		t.Fatal("the denial branch lost its closing note")
	}
	if !tt.HasExactText(text("callDenied")) {
		t.Error("folded group must show the denied outcome")
	}
	mustClick(t, tt, text("callGroupName")+" "+galleryText("en", "callGroupRequests", map[string]any{"count": 1})+" "+text("callDenied"))
	m := inventoryMaterials["callHeadPermission"]
	mustClick(t, tt, text("callHeadPermissionName")+" "+m.headerSummary("en")+" "+text("callDenied"))
	if tt.HasText(text("callApprovalOnce")) || story.approval.request.blocks["proposal"].Source() != m.approval.Prompt {
		t.Fatal("denied request did not reopen for read-only review")
	}
	for _, missing := range []string{
		text("callCommand") + " " + m.headerSummary("en"),
		"ui/chart/pie_motion.go",
		"ls ui/chart/pie*.go",
		"go test ./tests/chart -run TestPie",
	} {
		if tt.HasText(missing) {
			t.Fatalf("denied branch rendered dependent row %q", missing)
		}
	}
	if !tt.HasText("The chart displays a shared readout") {
		t.Fatal("the denied branch lost the closing /recap receipt")
	}
	for i := 0; i < 8 && tt.FrameRequested(); i++ {
		tt.Advance(200 * time.Millisecond)
	}
	if story.playing || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("completed denial left the clock running")
	}

	// Replaying live re-arms both gates for another decision.
	mustClick(t, tt, text("callStoryReplayLive"))
	if story.answered || story.decision != "" || story.elapsed != 0 || !story.playing {
		t.Fatalf("replay live did not rewind: answered=%v decision=%q elapsed=%v", story.answered, story.decision, story.elapsed)
	}
	advanceStory(t, tt, &story, script.events[script.question].At)
	mustClick(t, tt, script.events[script.question].Options[1])
	mustClick(t, tt, text("callAskSend"))
	advanceStory(t, tt, &story, script.events[script.approval].At)
	mustClick(t, tt, text("callApprovalOnce"))
	advanceToEnd(t, tt, &story)
	if !tt.HasText("The donut chart shows the total request count") || story.decision != "approved" {
		t.Fatal("the second pass did not complete the approved branch")
	}
}

func TestToolCallStorySpeedProgressionKeepsProgress(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	// The same wall time at higher speeds reaches strictly later events.
	reached := func(speed string, wall time.Duration) *toolCallStoryDemo {
		story := &toolCallStoryDemo{speed: speed}
		tt := newStoryTester(t, story, &toolCallIconSettings{}, "zh-Hans", 780, 2200, true, true)
		story.ensureInit()
		tt.Advance(wall)
		return story
	}
	slow := reached(narrativeSpeed1x, 5*time.Second)
	if slow.elapsed < 5000-narrativeFrameToleranceMs || slow.elapsed > 5300 {
		t.Fatalf("1x clock advanced %v", slow.elapsed)
	}
	fast := reached(narrativeSpeed4x, 5*time.Second)
	if fast.elapsed < 20000-narrativeFrameToleranceMs || fast.elapsed > 20300 {
		t.Fatalf("4x clock advanced %v", fast.elapsed)
	}
	if fast.elapsed <= slow.elapsed+1000 {
		t.Fatal("higher speed did not advance strictly further")
	}

	// Switching speed mid-play rescales only the future.
	story := &toolCallStoryDemo{}
	tt := newStoryTester(t, story, &toolCallIconSettings{}, "zh-Hans", 780, 2200, true, true)
	story.ensureInit()
	tt.Advance(8 * time.Second)
	preSwitch := 8 * time.Second.Milliseconds() * 2
	if story.elapsed < preSwitch-narrativeFrameToleranceMs || story.elapsed > preSwitch+300 {
		t.Fatalf("pre-switch progress wrong: %v", story.elapsed)
	}
	original := narrativePlayback().userText(0, "zh-Hans")
	if !tt.HasText(original) {
		t.Fatal("opening message missing before speed change")
	}
	segment, ok := tt.AccessByRole(ui.RoleRadio, "8×")
	if !ok {
		t.Fatal("missing the 8x speed segment")
	}
	tt.ClickAt(ui.Point{X: segment.Bounds.X + segment.Bounds.W/2, Y: segment.Bounds.Y + segment.Bounds.H/2})
	if story.speed != narrativeSpeed8x || story.elapsed < preSwitch-narrativeFrameToleranceMs {
		t.Fatalf("switching speed reset progress: speed=%q elapsed=%v", story.speed, story.elapsed)
	}
	// One further wall-second at the new pace adds its scaled span.
	postTarget := story.elapsed + 1*time.Second.Milliseconds()*8
	tt.Advance(time.Second)
	if story.elapsed < postTarget-narrativeFrameToleranceMs || story.elapsed > postTarget+300 {
		t.Fatalf("post-switch advance wrong: %v want %v", story.elapsed, postTarget)
	}
	if !tt.HasText(original) {
		t.Fatal("switching speed changed already-settled content")
	}
}

func TestToolCallStoryPlaybackControlsAndHiddenPause(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "zh-Hans", 780, 2600, true, true)
	text := func(k string) string { return galleryText("zh-Hans", k) }

	tt.Advance(300 * time.Millisecond)
	elapsedBeforeHide := story.elapsed

	// A hidden window freezes progression and schedules nothing.
	tt.SetWindowHidden(true)
	tt.Advance(4 * time.Second)
	if story.elapsed != elapsedBeforeHide || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("hidden window should pause scheduling: before=%v after=%v pending=%v", elapsedBeforeHide, story.elapsed, tt.FrameRequested())
	}
	tt.SetWindowHidden(false)
	tt.Advance(300 * time.Millisecond)
	if story.elapsed <= elapsedBeforeHide {
		t.Fatal("unhidden window did not resume playback")
	}

	// Pause / resume keep the compressed clock still between them.
	mustClick(t, tt, text("callStoryPause"))
	pausedAt := story.elapsed
	tt.Advance(5 * time.Second)
	if story.elapsed != pausedAt || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("paused stream advanced or kept scheduling: %v -> %v", pausedAt, story.elapsed)
	}
	mustClick(t, tt, text("callStoryResume"))
	tt.Advance(400 * time.Millisecond)
	if story.elapsed <= pausedAt {
		t.Fatal("resume did not continue playback")
	}

	// Skip to end settles the recorded decisions without idle frames.
	mustClick(t, tt, text("callStorySkipToEnd"))
	tt.Frame() // apply the new groups’ initial disclosure measurements
	if tt.FrameRequested() {
		tt.Frame() // settle filter toolbar availability after its first paint
	}
	script := narrativePlayback()
	if story.playing || story.elapsed < script.endAt-1 || story.decision != "approved" || !story.answered || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("skip to end failed: playing=%v elapsed=%v decision=%q answered=%v", story.playing, story.elapsed, story.decision, story.answered)
	}
	for _, want := range []string{
		script.userText(0, "zh-Hans"),
		"449k → 34k",
		"1m 57s",
		text("callStoryRecapSummary"),
		text("callStoryReplayLive"),
		text("callStoryRecordedPath"),
	} {
		if !tt.HasText(want) {
			t.Fatalf("skip to end missing %q", want)
		}
	}
	// The settled standalone question keeps its recorded answer directly on the timeline.
	qAnswer := script.questionMaterial("zh-Hans").question.Answer
	qHead := text("callHeadAskName") + " " + text("callStoryQuestionTopic") + " · " + qAnswer + " " + text("callAskOriginal")
	if q, ok := tt.AccessByRole(ui.RoleDisclosure, qHead); !ok || q.Expanded {
		t.Fatalf("skip to end lost the standalone settled question %q: ok=%v expanded=%v", qHead, ok, q.Expanded)
	}
	if !tt.HasText(qAnswer) {
		t.Fatal("skip to end lost the question's recorded answer")
	}

	// Replay live restarts from the first turn.
	mustClick(t, tt, text("callStoryReplayLive"))
	if story.elapsed != 0 || !story.playing || story.answered || tt.HasExactText(text("callStoryRecordedPath")) {
		t.Fatalf("replay live did not rewind: elapsed=%v playing=%v answered=%v", story.elapsed, story.playing, story.answered)
	}
}

func TestToolCallStoryDefaultNarrativeAndViewports(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		name   string
		locale string
		width  int
		height int
		dark   bool
	}{
		{"zh-wide-dark", "zh-Hans", 780, 2600, true},
		{"en-wide-light", "en", 780, 2600, false},
		{"zh-narrow-light", "zh-Hans", 380, 3000, false},
		{"en-narrow-dark", "en", 380, 3000, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, tc.locale, tc.width, tc.height, tc.dark, true)
			text := func(k string) string { return galleryText(tc.locale, k) }
			script := narrativePlayback()

			mustClick(t, tt, text("callStorySkipToEnd"))

			for _, want := range []string{
				script.userText(0, tc.locale),                          // turn 1 user bubble
				script.prose(8, "", tc.locale).full,                    // the proposal excerpt
				script.prose(30, "", tc.locale).full,                   // the line delivery
				script.prose(script.final, "approved", tc.locale).full, // the pie delivery
				"449k → 34k",           // real compaction counts
				"1m 57s",               // the recorded compaction span
				text("callStorySpeed"), // the speed control
			} {
				if !tt.HasText(want) {
					t.Fatalf("%s missing expected text %q", tc.name, want)
				}
			}

			// Pure-thinking stages report thinking count instead of "0 calls".
			zeroCalls := galleryText(tc.locale, "callGroupCount", map[string]any{"count": 0})
			if tt.HasText(zeroCalls) {
				t.Fatalf("%s showed %q for a pure-thinking group", tc.name, zeroCalls)
			}
			wantThoughts := galleryText(tc.locale, "callGroupThoughts", map[string]any{"count": 1})
			if !tt.HasText(wantThoughts) {
				t.Fatalf("%s missing pure-thinking group label %q", tc.name, wantThoughts)
			}
			// Closing /recap shares the compact elapsed clock format.
			if tt.HasText("4.352s") || !tt.HasText("4.3s") {
				t.Fatalf("%s closing /recap should format elapsed as 4.3s", tc.name)
			}

			// Settled groups fold at their prose boundaries.
			g1Head := text("callGroupName") + " " + galleryText(tc.locale, "callGroupCount", map[string]any{"count": 3}) + " " + text("callDone")
			g1, ok := tt.AccessByRole(ui.RoleDisclosure, g1Head)
			if !ok || g1.Expanded {
				t.Fatalf("%s expected the folded proposal group, ok=%v expanded=%v", tc.name, ok, g1.Expanded)
			}
			g8 := text("callGroupName") + " " + galleryText(tc.locale, "callGroupCount", map[string]any{"count": 12}) +
				" · " + galleryText(tc.locale, "callGroupFailures", map[string]any{"count": 2}) + " " + text("callStoryEndedWithFailures")
			g8Group, ok := tt.AccessByRole(ui.RoleDisclosure, g8)
			if !ok || g8Group.Expanded {
				t.Fatalf("%s expected the folded pie group with its failure badge, ok=%v expanded=%v", tc.name, ok, g8Group.Expanded)
			}

			// Narrow layouts keep the conversation and closing reply inside the page.
			for _, snippet := range []string{script.userText(0, tc.locale), script.prose(script.final, "approved", tc.locale).full} {
				r, found := tt.Find(snippet)
				if !found || r.X < 0 || r.X+r.W > float32(tc.width)+1 {
					t.Fatalf("%s content %q out of bounds: found=%v rect=%v", tc.name, snippet, found, r)
				}
			}
			shot(t, tt, "toolcall04-"+tc.name)
		})
	}
}

func TestToolCallStoryLiveStyleSwitchingSyncsPrefs(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	s := New()
	t.Cleanup(s.Close)

	var story toolCallStoryDemo
	tt := newStoryTester(t, &story, &s.toolCall.iconSettings, "en", 780, 2600, true, true)
	mustClick(t, tt, galleryText("en", "callStorySkipToEnd"))

	if s.toolCall.iconSettings.selectedCardStyle() != toolcall.Outlined ||
		s.toolCall.iconSettings.selectedGroupStyle() != toolcall.GroupContained {
		t.Fatal("unexpected initial ToolCall-07 preferences")
	}
	beforePix := bytes.Clone(tt.Image().Pix)

	outlined, ok := tt.AccessByRole(ui.RoleRadio, galleryText("en", "callStyleOutlined"))
	quiet, quietOK := tt.AccessByRole(ui.RoleRadio, galleryText("en", "callStyleQuiet"))
	if !ok || !quietOK || !outlined.Checked || outlined.Bounds.X >= quiet.Bounds.X {
		t.Fatalf("Outlined should be selected before Quiet: outlined=%+v quiet=%+v", outlined, quiet)
	}
	tt.ClickAt(ui.Point{X: quiet.Bounds.X + quiet.Bounds.W/2, Y: quiet.Bounds.Y + quiet.Bounds.H/2})
	if s.toolCall.iconSettings.selectedCardStyle() != toolcall.Quiet {
		t.Fatalf("cardStyle did not sync to Quiet, got %q", s.toolCall.iconSettings.cardStyle.Peek())
	}
	afterQuietPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(beforePix, afterQuietPix) {
		t.Fatal("switching card style to Quiet produced no visual pixel change")
	}

	contained, ok := tt.AccessByRole(ui.RoleRadio, galleryText("en", "callStyleContained"))
	separated, separatedOK := tt.AccessByRole(ui.RoleRadio, galleryText("en", "callStyleSeparated"))
	if !ok || !separatedOK || !contained.Checked || contained.Bounds.X >= separated.Bounds.X {
		t.Fatalf("Contained should be selected before Separated: contained=%+v separated=%+v", contained, separated)
	}
	tt.ClickAt(ui.Point{X: separated.Bounds.X + separated.Bounds.W/2, Y: separated.Bounds.Y + separated.Bounds.H/2})
	if s.toolCall.iconSettings.selectedGroupStyle() != toolcall.GroupSeparated {
		t.Fatalf("groupStyle did not sync to Separated, got %q", s.toolCall.iconSettings.groupStyle.Peek())
	}
	afterSeparatedPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(afterQuietPix, afterSeparatedPix) {
		t.Fatal("switching group style to Separated produced no visual pixel change")
	}
	shot(t, tt, "toolcall04-quiet-separated-dark")

	// Nil story and prefs receivers fall back safely without panicking.
	nilTester := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			renderToolCallStory(nil, nil, true)
		})
	}, 640, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	nilTester.SetLocale("zh-Hans")
	if !nilTester.HasText(narrativePlayback().userText(0, "zh-Hans")) {
		t.Fatal("nil fallback did not render story")
	}
}

func TestToolCallStoryVisualMoments(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, dark := range []bool{true, false} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, "zh-Hans", 780, 3400, dark, false)
			script := narrativePlayback()

			// Moment 0: the opening prose types with its cursor.
			advanceStory(t, tt, &story, script.events[1].At+300)
			shot(t, tt, fmt.Sprintf("toolcall04-m0-typing-%s", mode))

			// Moment 1: turn 2 streams its chart source listing and edits.
			advanceStory(t, tt, &story, script.events[14].At+1600)
			shot(t, tt, fmt.Sprintf("toolcall04-m1-running-%s", mode))

			// Moment 2: the question gate holds its group open.
			advanceStory(t, tt, &story, script.events[script.question].At)
			shot(t, tt, fmt.Sprintf("toolcall04-m2-question-%s", mode))
			mustClick(t, tt, script.questionMaterial("zh-Hans").question.Options[0].Label)
			mustClick(t, tt, galleryText("zh-Hans", "callAskSend"))

			// Moment 3: the approval gate with amber attention.
			advanceStory(t, tt, &story, script.events[script.approval].At)
			shot(t, tt, fmt.Sprintf("toolcall04-m3-approval-%s", mode))
			mustClick(t, tt, galleryText("zh-Hans", "callApprovalOnce"))

			// Moment 4: the approved branch completes with /recap settled.
			advanceToEnd(t, tt, &story)
			shot(t, tt, fmt.Sprintf("toolcall04-m4-done-%s", mode))

			// Moment 5: Quiet + Separated in the settled state.
			quiet, _ := tt.AccessByRole(ui.RoleRadio, galleryText("zh-Hans", "callStyleQuiet"))
			tt.ClickAt(ui.Point{X: quiet.Bounds.X + quiet.Bounds.W/2, Y: quiet.Bounds.Y + quiet.Bounds.H/2})
			separated, _ := tt.AccessByRole(ui.RoleRadio, galleryText("zh-Hans", "callStyleSeparated"))
			tt.ClickAt(ui.Point{X: separated.Bounds.X + separated.Bounds.W/2, Y: separated.Bounds.Y + separated.Bounds.H/2})
			shot(t, tt, fmt.Sprintf("toolcall04-m5-quiet-separated-%s", mode))
		})
	}
}

func TestToolCallStoryCatalogPreviewSyncsPrefs(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	s := New()
	t.Cleanup(s.Close)
	entry, ok := LookupCatalogCode("ToolCall-04")
	if !ok {
		t.Fatal("missing ToolCall-04 catalog entry")
	}
	renderPreview := func() []byte {
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			palette := theme.Theme(true)
			palette.Font = galleryfont.Family
			c.SetTheme(palette)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background), style.Padding(12)).Children(func() {
				s.browserPreview(entry)
			})
		}, 360, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		if !tt.HasText(galleryText("zh-Hans", "callStoryPreviewPrompt")) || !tt.HasText("pie_chart.go  +6 −8") {
			t.Fatalf("ToolCall-04 catalog preview missing narrative elements: %v", tt.Texts())
		}
		return bytes.Clone(tt.Image().Pix)
	}
	defaultPix := renderPreview()
	s.toolCall.iconSettings.ensureInit()
	s.toolCall.iconSettings.cardStyle.Set("quiet")
	if bytes.Equal(defaultPix, renderPreview()) {
		t.Fatal("ToolCall-04 catalog preview did not reflect ToolCall-07 cardStyle change")
	}
}

func TestToolCallStoryCatalogPreviewBubbleMatchesThemeRadii(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	s := New()
	t.Cleanup(s.Close)
	entry, ok := LookupCatalogCode("ToolCall-04")
	if !ok {
		t.Fatal("missing ToolCall-04 catalog entry")
	}
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(palette.Background), style.Padding(12)).Children(func() {
			s.browserPreview(entry)
		})
	}, 360, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")

	promptRect, ok := tt.Find(galleryText("zh-Hans", "callStoryPreviewPrompt"))
	if !ok {
		t.Fatal("missing ToolCall-04 preview prompt")
	}
	img := tt.Image()
	bgPx := img.RGBAAt(0, 0)
	midX := int(promptRect.X + promptRect.W/2)
	midY := int(promptRect.Y + promptRect.H/2)
	top, bot := midY, midY
	for top > 0 && img.RGBAAt(midX, top-1) != bgPx {
		top--
	}
	for bot+1 < img.Bounds().Dy() && img.RGBAAt(midX, bot+1) != bgPx {
		bot++
	}
	left, right := midX, midX
	for left > 0 && img.RGBAAt(left-1, midY) != bgPx {
		left--
	}
	for right+1 < img.Bounds().Dx() && img.RGBAAt(right+1, midY) != bgPx {
		right++
	}
	// Radius.Panel rounds the outer corners symmetrically. In the default
	// theme, a two-pixel inset lies inside the six-pixel radius.
	if img.RGBAAt(left, top) != bgPx || img.RGBAAt(right, top) != bgPx || img.RGBAAt(left, bot) != bgPx {
		t.Fatalf("outer bubble corners are not rounded to RadiusPanel: tl=%v tr=%v bl=%v bg=%v",
			img.RGBAAt(left, top), img.RGBAAt(right, top), img.RGBAAt(left, bot), bgPx)
	}
	if img.RGBAAt(right-2, top+2) == bgPx || img.RGBAAt(left+2, bot-2) == bgPx {
		t.Fatalf("outer bubble inset is background; radius exceeds RadiusPanel: tr=%v bl=%v bg=%v",
			img.RGBAAt(right-2, top+2), img.RGBAAt(left+2, bot-2), bgPx)
	}
	if img.RGBAAt(left+1, bot-1) != img.RGBAAt(left+1, top+1) {
		t.Fatalf("bottom-left and top-left RadiusPanel corners disagree: bl=%v tl=%v",
			img.RGBAAt(left+1, bot-1), img.RGBAAt(left+1, top+1))
	}
	// The tail uses Radius.Micro, matching the tighter bottom-right
	// corner of a speech bubble.
	if img.RGBAAt(right, bot) == bgPx || img.RGBAAt(right-1, bot) == bgPx {
		t.Fatalf("bottom-right tail corner is too round for RadiusMicro: corner=%v edge=%v bg=%v",
			img.RGBAAt(right, bot), img.RGBAAt(right-1, bot), bgPx)
	}
}

func TestToolCallStoryBlockingQuestionClampsStreamAndDeduplicatesHint(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	script := narrativePlayback()
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			story := toolCallStoryDemo{speed: narrativeSpeed8x}
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, locale, 780, 3400, true, true)
			text := func(k string) string { return galleryText(locale, k) }

			// Step right past the blocking question gate at 8x speed (overshoot into nar[35] if unclamped).
			advanceStory(t, tt, &story, script.events[script.question].At-100)
			tt.Advance(250 * time.Millisecond) // 2000ms at 8x — would jump past nar[35] without clamping.

			if story.playing || story.elapsed != script.events[script.question].At {
				t.Fatalf("blocking question did not clamp elapsed: playing=%v elapsed=%d want=%d",
					story.playing, story.elapsed, script.events[script.question].At)
			}
			postQuestionProse := script.prose(script.question+1, "", locale).full
			if tt.HasText(postQuestionProse) {
				t.Fatal("post-question prose leaked below unanswered blocking question")
			}
			for _, s := range tt.Texts() {
				if strings.HasSuffix(s, "|") {
					t.Fatalf("typing caret stayed active while blocked on question: %q", s)
				}
			}
			if tt.HasText(text("callAskNativeHint")) {
				t.Fatal("blocking question card repeated redundant waiting hint in footer")
			}
		})
	}
}

func TestToolCallStoryRunningCommandDoesNotPrematurelyPromoteToFailed(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	script := narrativePlayback()
	story := toolCallStoryDemo{speed: narrativeSpeed1x}
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "en", 390, 3400, true, true)
	text := func(k string) string { return galleryText("en", k) }

	// Answer the blocking question and approve the command to enter the final group.
	advanceStory(t, tt, &story, script.events[script.question].At)
	mustClick(t, tt, script.events[script.question].Options[0])
	mustClick(t, tt, text("callAskSend"))
	advanceStory(t, tt, &story, script.events[script.approval].At)
	mustClick(t, tt, text("callApprovalOnce"))

	// Event 43 has a 170ms busy span and exits with code 2.
	// Step into its running window with fine 20ms ticks so we observe the
	// in-flight frame strictly before completion.
	advanceStory(t, tt, &story, script.events[42].At)
	for guard := 0; guard < 120 && story.elapsed < script.events[43].At; guard++ {
		tt.Advance(20 * time.Millisecond)
	}
	if !story.busy(script, 43) {
		t.Fatalf("expected event 43 to be running at elapsed=%d (at=%d, busyDur=%d)",
			story.elapsed, script.events[43].At, script.busyDur[43])
	}
	runningHead := text("callGroupName") + " " +
		galleryText("en", "callGroupRunning", map[string]any{"count": 1}) + " · " +
		galleryText("en", "callGroupCount", map[string]any{"count": 6}) + " " +
		text("callBusy")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, runningHead); !ok {
		t.Fatalf("running command group header %q missing (may have prematurely surfaced failure): texts=%v", runningHead, tt.Texts())
	}
	if tt.HasText("exit 2") {
		t.Fatalf("running command prematurely surfaced exit 2 before completion: texts=%v", tt.Texts())
	}

	// Once event 43 completes, the failure count and exit code must appear on this group.
	advanceStory(t, tt, &story, script.events[43].At+script.busyDur[43]+30)
	if story.busy(script, 43) {
		t.Fatalf("expected event 43 to have finished at elapsed=%d", story.elapsed)
	}
	failedHead := text("callGroupName") + " " +
		galleryText("en", "callGroupCount", map[string]any{"count": 6}) + " · " +
		galleryText("en", "callGroupFailures", map[string]any{"count": 1}) + " " +
		text("callInventoryRecorded")
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, failedHead); !ok || !tt.HasText("exit 2") {
		t.Fatalf("completed failing command did not surface group header %q and exit 2: texts=%v", failedHead, tt.Texts())
	}
}

func TestToolCallStoryLocaleMappingCompleteness(t *testing.T) {
	script := narrativePlayback()
	seenUser := map[string]bool{}
	seenProse := map[string]bool{}
	seenThink := map[string]bool{}
	seenStep := map[string]bool{}
	seenNote := map[string]bool{}
	seenQuestion := map[string]bool{}
	seenOption := map[string]bool{}

	checkMapped := func(kind, raw string, table map[string]string, seen map[string]bool) {
		t.Helper()
		key, ok := table[raw]
		if !ok {
			t.Errorf("unmapped %s text: %q", kind, raw)
			return
		}
		seen[raw] = true
		if gotEN := galleryText("en", key); gotEN != raw {
			t.Errorf("%s key %q English = %q, want %q", kind, key, gotEN, raw)
		}
		if gotZH := galleryText("zh-Hans", key); strings.TrimSpace(gotZH) == "" || gotZH == raw {
			t.Errorf("%s key %q zh-Hans = %q, want distinct Chinese translation", kind, key, gotZH)
		}
	}

	for i := range script.events {
		e := &script.events[i]
		switch e.Kind {
		case "user":
			checkMapped("user", e.Text, narrativeUserLocaleKeys, seenUser)
		case "prose":
			checkMapped("prose", e.Text, narrativeProseLocaleKeys, seenProse)
		case "tool":
			for _, th := range e.Think {
				checkMapped("think", th, narrativeThinkLocaleKeys, seenThink)
			}
		case "plan":
			for _, st := range e.Steps {
				checkMapped("plan step", st.Text, narrativePlanStepLocaleKeys, seenStep)
			}
			if e.Note != "" {
				checkMapped("plan note", e.Note, narrativePlanNoteLocaleKeys, seenNote)
			}
		case "question":
			checkMapped("question", e.Question, narrativeQuestionLocaleKeys, seenQuestion)
			for _, opt := range e.Options {
				checkMapped("question option", opt, narrativeQuestionOptionLocaleKeys, seenOption)
			}
			checkMapped("question answer", e.Answer, narrativeQuestionOptionLocaleKeys, seenOption)
		}
	}

	for name, tc := range map[string]struct {
		table map[string]string
		seen  map[string]bool
	}{
		"user":            {narrativeUserLocaleKeys, seenUser},
		"prose":           {narrativeProseLocaleKeys, seenProse},
		"think":           {narrativeThinkLocaleKeys, seenThink},
		"plan step":       {narrativePlanStepLocaleKeys, seenStep},
		"plan note":       {narrativePlanNoteLocaleKeys, seenNote},
		"question":        {narrativeQuestionLocaleKeys, seenQuestion},
		"question option": {narrativeQuestionOptionLocaleKeys, seenOption},
	} {
		for raw := range tc.table {
			if !tc.seen[raw] {
				t.Errorf("stale %s mapping entry not present in recording: %q", name, raw)
			}
		}
	}
}

func TestToolCallStoryReleasesTimerWhenUnmounted(t *testing.T) {
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(visible, func() { renderToolCallStory(&story, &prefs, true) })
	}, 780, 1680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(300 * time.Millisecond)
	if story.elapsed == 0 || tt.Timers() == 0 {
		t.Fatal("story did not start")
	}
	visible.Set(false)
	tt.Frame()
	frozen := story.elapsed
	if tt.Timers() != 0 {
		t.Fatalf("unmounted story retained %d timers", tt.Timers())
	}
	tt.Advance(time.Minute)
	if story.elapsed != frozen || tt.FrameRequested() {
		t.Fatal("offstage story advanced")
	}
	visible.Set(true)
	tt.Frame()
	if story.elapsed != frozen || tt.Timers() == 0 {
		t.Fatalf("return changed the playback position or lost its deadline, %d to %d", frozen, story.elapsed)
	}
	tt.Advance(400 * time.Millisecond)
	if story.elapsed <= frozen {
		t.Fatal("story did not resume after remount")
	}
}

func TestToolCallStoryHostCloseStopsPlayback(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ToolCall-04")
	tt := newGalleryTester(t, s.View, 1260, 940, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(320 * time.Millisecond)
	story := &s.toolCall.story
	before := story.elapsed
	if before <= 0 || tt.Timers() == 0 {
		t.Fatal("expected active playback")
	}
	s.Close()
	tt.Frame()
	tt.Advance(time.Second)
	if story.elapsed != before || tt.Timers() != 0 {
		t.Fatalf("closed story advanced from %d to %d with %d timers", before, story.elapsed, tt.Timers())
	}
}

func TestToolCallStoryRecapWaitsForBoundary(t *testing.T) {
	script := narrativePlayback()
	for i := len(script.events) - 1; i >= 0; i-- {
		event := script.events[i]
		if event.Kind != "recap" {
			continue
		}
		story := toolCallStoryDemo{elapsed: event.At, speed: narrativeSpeed1x}
		if !story.busy(script, i) || story.nextBeat(script) != narrativeHeartbeat {
			t.Fatalf("recap at %d has tick %v", event.At, story.nextBeat(script))
		}
		story.elapsed += script.busyDur[i] - 17
		if got := story.nextBeat(script); got != 17*time.Millisecond {
			t.Fatalf("recap completion scheduled for %v", got)
		}
		return
	}
	t.Fatal("fixture lacks recap")
}

func TestToolCallStoryStyleSwitchOpensExampleGroupFromSettledView(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, locale, 780, 2600, true, true)
			text := func(k string) string { return galleryText(locale, k) }

			mustClick(t, tt, text("callStorySkipToEnd"))
			tt.Frame()

			g1Head := text("callGroupName") + " " + galleryText(locale, "callGroupCount", map[string]any{"count": 3}) + " " + text("callDone")
			g8Head := text("callGroupName") + " " + galleryText(locale, "callGroupCount", map[string]any{"count": 12}) +
				" · " + galleryText(locale, "callGroupFailures", map[string]any{"count": 2}) + " " + text("callStoryEndedWithFailures")
			if g1, ok := tt.AccessByRole(ui.RoleDisclosure, g1Head); !ok || g1.Expanded {
				t.Fatalf("expected settled example group %q to start folded: ok=%v expanded=%v", g1Head, ok, g1.Expanded)
			}

			// Switching card style expands one first-screen example group for comparison.
			quiet, ok := tt.AccessByRole(ui.RoleRadio, text("callStyleQuiet"))
			if !ok {
				t.Fatal("missing Quiet card style radio")
			}
			tt.ClickAt(quiet.Bounds.Center())
			g1, ok := tt.AccessByRole(ui.RoleDisclosure, g1Head)
			if !ok || !g1.Expanded {
				t.Fatalf("switching to Quiet did not expand an example group: ok=%v expanded=%v", ok, g1.Expanded)
			}
			if rowRect, found := tt.Find("(chart|heatmap|gauge|spark|treemap)"); !found || rowRect.Y+rowRect.H > 900 {
				t.Fatalf("expanded comparison row missing or off first screen: found=%v rect=%+v", found, rowRect)
			}
			if g8, ok := tt.AccessByRole(ui.RoleDisclosure, g8Head); !ok || g8.Expanded {
				t.Fatalf("other settled groups should stay folded: ok=%v expanded=%v", ok, g8.Expanded)
			}

			// Switching group style keeps that comparison group open.
			separated, ok := tt.AccessByRole(ui.RoleRadio, text("callStyleSeparated"))
			if !ok {
				t.Fatal("missing Separated group style radio")
			}
			tt.ClickAt(separated.Bounds.Center())
			if g1, ok = tt.AccessByRole(ui.RoleDisclosure, g1Head); !ok || !g1.Expanded {
				t.Fatalf("switching to Separated collapsed the comparison group: ok=%v expanded=%v", ok, g1.Expanded)
			}

			// Manually closing g1 and opening g8 preserves the reader's chosen group across style changes.
			tt.ClickAt(ui.Point{X: g1.Bounds.X + 18, Y: g1.Bounds.Y + g1.Bounds.H/2})
			if g1, _ = tt.AccessByRole(ui.RoleDisclosure, g1Head); g1.Expanded {
				t.Fatal("manual click did not fold the example group")
			}
			g8, _ := tt.AccessByRole(ui.RoleDisclosure, g8Head)
			tt.ClickAt(ui.Point{X: g8.Bounds.X + 18, Y: g8.Bounds.Y + g8.Bounds.H/2})
			soft, _ := tt.AccessByRole(ui.RoleRadio, text("callStyleSoft"))
			tt.ClickAt(soft.Bounds.Center())
			if g1, _ = tt.AccessByRole(ui.RoleDisclosure, g1Head); g1.Expanded {
				t.Fatal("style switch forced g1 open while reader already had g8 expanded")
			}
			if g8, _ = tt.AccessByRole(ui.RoleDisclosure, g8Head); !g8.Expanded {
				t.Fatal("style switch closed the reader's already-expanded group")
			}
		})
	}
}
