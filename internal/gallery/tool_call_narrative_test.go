package gallery

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newStoryTester(t *testing.T, story *toolCallStoryDemo, prefs *toolCallIconSettings, locale string, width, height int, dark, reduceMotion bool) *ui.Tester {
	t.Helper()
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		palette := theme.Theme(dark)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() {
			renderToolCallStory(c, story, prefs)
		})
	}, width, height, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: reduceMotion},
	})
	tt.SetLocale(locale)
	return tt
}

func TestToolCallStoryLiveStreamingLifecycle(t *testing.T) {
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
			tt := newStoryTester(t, &story, &prefs, tc.locale, 780, 2200, tc.dark, tc.reduceMotion)
			text := func(k string) string { return galleryText(tc.locale, k) }
			preTL := buildStoryPreTimeline(tc.locale)
			appTL := buildStoryApprovedTimeline(tc.locale)

			// Verify pre-decision arrival stays within the 9-11s pacing window.
			if preTL.questionAt < 8500*time.Millisecond || preTL.questionAt > 11500*time.Millisecond {
				t.Fatalf("%s questionAt=%v outside expected 9-11s pacing", tc.locale, preTL.questionAt)
			}

			// 1. User bubble immediate; opening prose starts typing rune-by-rune.
			if !tt.HasText(text("callStoryUserPrompt")) {
				t.Fatal("missing initial user message bubble")
			}
			fullOpen := text("callStoryTurnOpening")
			if tt.HasText(fullOpen) {
				t.Fatal("opening prose appeared all at once instead of streaming")
			}
			if tt.HasText(text("callPlanName")) {
				t.Fatal("plan card appeared before opening prose finished")
			}

			// Advance mid-opening and verify valid UTF-8 growth.
			tt.Advance(240 * time.Millisecond)
			openMid, ok := tt.AccessByRole(ui.RoleText, "")
			_ = openMid
			var firstStream string
			for _, s := range tt.Texts() {
				trimmed := strings.TrimSuffix(s, "|")
				if trimmed != "" && strings.HasPrefix(fullOpen, trimmed) && len([]rune(trimmed)) < len([]rune(fullOpen)) {
					firstStream = trimmed
					break
				}
			}
			if firstStream == "" || !utf8.ValidString(firstStream) {
				t.Fatalf("expected valid partial UTF-8 opening stream, texts=%v", tt.Texts())
			}

			tt.Advance(240 * time.Millisecond)
			var secondStream string
			for _, s := range tt.Texts() {
				trimmed := strings.TrimSuffix(s, "|")
				if trimmed != "" && strings.HasPrefix(fullOpen, trimmed) {
					secondStream = trimmed
					break
				}
			}
			if len([]rune(secondStream)) <= len([]rune(firstStream)) {
				t.Fatalf("opening prose did not grow across time: %q -> %q", firstStream, secondStream)
			}

			// 2. Finish opening + plan card + reach Execution Group #1 running go test.
			inv4Mid := preTL.invRows[4].start + 600*time.Millisecond
			tt.Advance(inv4Mid - story.phaseElapsed)
			if !tt.HasText(fullOpen) || !tt.HasText("1/4") {
				t.Fatal("opening prose or initial plan 1/4 missing")
			}
			if story.investigateGroup.Filter() != "" && !tt.HasText("go test -race ./tests/export") {
				t.Fatal("missing running command in Group #1")
			}
			if tt.HasText("exit 1") {
				t.Fatal("command leaked exit 1 before finishing")
			}
			// Expand go test while running and verify progressive log without exit code.
			testRowHeader := text("callCommand") + " go test -race ./tests/export " + toolCallElapsed(story.phaseElapsed-preTL.invRows[4].start)
			if r, ok := tt.Find("go test -race ./tests/export"); ok {
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			} else {
				t.Fatalf("missing running command row %q", testRowHeader)
			}
			outBlock := story.investigateRows[4].blocks["out"]
			if !story.investigateRows[4].open || outBlock == nil || !strings.Contains(outBlock.Source(), "=== RUN   TestExportOrder") || tt.HasText("exit 1") {
				t.Fatalf("running command detail unexpected: open=%v block=%v texts=%v", story.investigateRows[4].open, outBlock, tt.Texts())
			}
			firstLogLen := len(outBlock.Source())
			tt.Advance(450 * time.Millisecond)
			if len(outBlock.Source()) <= firstLogLen {
				t.Fatalf("running command log did not stream progressively: %q -> %q", outBlock.Source()[:firstLogLen], outBlock.Source())
			}
			// Fold child row back so Reading=false allows auto-fold on diagnosis prose.
			if r, ok := tt.Find("go test -race ./tests/export"); ok {
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			}

			// 3. Settle command failure -> exit 1 appears.
			tt.Advance(preTL.invRows[4].end() + 50*time.Millisecond - story.phaseElapsed)
			if !tt.HasText("exit 1") {
				t.Fatal("failed command did not settle with exit 1")
			}

			// 4. Diagnosis prose starts -> Group #1 auto-folds & exposes failure badge.
			tt.Advance(preTL.diagStart + 320*time.Millisecond - story.phaseElapsed)
			invHead := text("callGroupName") + " " +
				galleryText(tc.locale, "callGroupCount", map[string]any{"count": 4}) + " \u00b7 " +
				galleryText(tc.locale, "callGroupFailures", map[string]any{"count": 1}) + " " +
				text("callDone")
			invGroup, ok := tt.AccessByRole(ui.RoleDisclosure, invHead)
			if !ok || invGroup.Expanded {
				t.Fatalf("expected auto-folded Group #1 %q with failure badge, ok=%v expanded=%v", invHead, ok, invGroup.Expanded)
			}

			// 5. Compaction starts Busy, then settles at 164k -> 48k.
			tt.Advance(preTL.compactStart + 400*time.Millisecond - story.phaseElapsed)
			if !tt.HasText(text("callCompactActive")) {
				t.Fatal("compaction bar did not enter active particle state")
			}
			tt.Advance(preTL.compactEnd + 50*time.Millisecond - story.phaseElapsed)
			if !tt.HasText("164k \u2192 48k") || tt.HasText(text("callCompactActive")) {
				t.Fatal("compaction bar did not settle to 164k -> 48k")
			}

			// 6. Pause at Question card and verify zero FramePending idle spin.
			tt.Advance(preTL.questionAt + 300*time.Millisecond - story.phaseElapsed)
			if story.phase != storyPhaseWaitQuestion || !story.questionPending || !story.questionOpen {
				t.Fatalf("expected pause at pending question, phase=%v pending=%v open=%v", story.phase, story.questionPending, story.questionOpen)
			}
			if tt.FramePending() {
				t.Fatal("pending question decision must not keep FramePending spinning")
			}

			// 7. Click Reply -> Approval card arrives expanded in pending state, zero FramePending after fold animation.
			mustClick(t, tt, text("callAskSend"))
			if story.phase != storyPhaseWaitApproval || story.questionPending || story.questionOpen {
				t.Fatalf("reply did not advance to pending approval, phase=%v", story.phase)
			}
			if story.approvalDecision != "pending" || !story.approvalOpen || !tt.HasText(text("callApprovalOnce")) {
				t.Fatal("approval card did not open in pending state")
			}
			if !tc.reduceMotion {
				tt.Advance(250 * time.Millisecond)
			}
			if tt.FramePending() {
				t.Fatal("pending approval decision must not keep FramePending spinning")
			}

			// 8. Click Allow once -> Group #2 runs Edit + Command + Plan -> folds on closing prose -> /recap expands.
			mustClick(t, tt, text("callApprovalOnce"))
			if story.phase != storyPhaseApprovedStream || story.approvalDecision != "approved" || story.approvalOpen {
				t.Fatalf("allow once did not start approved stream, phase=%v decision=%s", story.phase, story.approvalDecision)
			}
			tt.Advance(appTL.verifyRows[1].start + 500*time.Millisecond)
			if !tt.HasText("export/order.go  +1 \u22121") || !tt.HasText("go test -race ./tests/export") {
				t.Fatal("Execution Group #2 did not stream Edit and Command")
			}
			if tt.HasText("4/4") {
				t.Fatal("Plan 4/4 arrived too early")
			}

			// Advance to closing prose -> Group #2 auto-folds, then /recap enters Busy.
			tt.Advance(appTL.recapStart + 300*time.Millisecond - story.phaseElapsed)
			verifyHead := text("callGroupName") + " " +
				galleryText(tc.locale, "callGroupCount", map[string]any{"count": 3}) + " " +
				text("callDone")
			verifyGroup, ok := tt.AccessByRole(ui.RoleDisclosure, verifyHead)
			if !ok || verifyGroup.Expanded {
				t.Fatalf("expected auto-folded Group #2 %q on closing prose, ok=%v expanded=%v", verifyHead, ok, verifyGroup.Expanded)
			}
			if !tt.HasText(text("callRecapGenerating")) {
				t.Fatal("/recap did not enter Busy generating state")
			}

			// Finish /recap + settle chevron animation -> FramePending must be false.
			tt.Advance(appTL.recapEnd - story.phaseElapsed + 300*time.Millisecond)
			if story.phase != storyPhaseDone || !tt.HasText(text("callStoryRecapApproved")) || !tt.HasText(text("callStoryRecapApprovedNext")) {
				t.Fatalf("approved stream did not complete with expanded /recap, phase=%v", story.phase)
			}
			if tt.FramePending() {
				t.Fatal("completed story must not keep FramePending spinning")
			}
		})
	}
}

func TestToolCallStoryReadingProtectsAutoFold(t *testing.T) {
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "en", 780, 2200, true, true)
	preTL := buildStoryPreTimeline("en")

	// Advance into running go test and open it so Reading=true.
	tt.Advance(preTL.invRows[4].start + 400*time.Millisecond)
	r, ok := tt.Find("go test -race ./tests/export")
	if !ok {
		t.Fatal("missing go test row")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !story.investigateRows[4].open {
		t.Fatal("could not open running command row")
	}

	// Cross diagnosis prose boundary: group must remain expanded due to Reading=true.
	tt.Advance(preTL.diagStart + 400*time.Millisecond - story.phaseElapsed)
	invHead := galleryText("en", "callGroupName") + " Calls \u00b7 4 \u00b7 1 failed " + galleryText("en", "callDone")
	invGroup, ok := tt.AccessByRole(ui.RoleDisclosure, invHead)
	if !ok || !invGroup.Expanded {
		t.Fatalf("Reading=true should keep Group #1 expanded across prose boundary, ok=%v expanded=%v", ok, invGroup.Expanded)
	}
}

func TestToolCallStoryDeniedBranchAndApprovalReplay(t *testing.T) {
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "en", 780, 2400, true, true)
	text := func(k string) string { return galleryText("en", k) }
	preTL := buildStoryPreTimeline("en")
	denTL := buildStoryDeniedTimeline("en")
	appTL := buildStoryApprovedTimeline("en")

	// Reach question, switch selection, reply, then deny.
	tt.Advance(preTL.questionAt + 100*time.Millisecond)
	mustClick(t, tt, text("callStoryQuestionOptID"))
	mustClick(t, tt, text("callAskSend"))
	if story.questionChoice != "sort_id" || !tt.HasText(text("callStoryQuestionTitle")+" \u00b7 "+text("callStoryQuestionOptID")) {
		t.Fatal("question reply did not update summary with selected option")
	}
	mustClick(t, tt, text("callDeny"))
	if story.phase != storyPhaseDeniedStream || story.approvalDecision != "denied" || story.approvalOpen {
		t.Fatal("deny did not settle approval card and start denied stream")
	}

	tt.Advance(denTL.recapEnd + 200*time.Millisecond)
	if story.phase != storyPhaseDone || !tt.HasText(text("callStoryCloseDenied")) || !tt.HasText(text("callStoryRecapDenied")) {
		t.Fatalf("denied branch did not complete with diagnosis-only recap, phase=%v", story.phase)
	}
	if tt.HasText("export/order.go  +1 \u22121") {
		t.Fatal("denied branch should not render Execution Group #2")
	}
	if tt.FramePending() {
		t.Fatal("completed denied story left FramePending true")
	}

	// Replay approval and switch to Allow once.
	deniedHeader := text("callHeadPermissionName") + " export/order.go " + text("callDenied")
	mustClick(t, tt, deniedHeader)
	mustClick(t, tt, text("callApprovalReplay"))
	if story.phase != storyPhaseWaitApproval || story.approvalDecision != "pending" || !story.approvalOpen {
		t.Fatal("replay approval did not re-enter pending approval")
	}
	mustClick(t, tt, text("callApprovalOnce"))
	tt.Advance(appTL.recapEnd + 200*time.Millisecond)
	if story.phase != storyPhaseDone || !tt.HasText(text("callStoryCloseApproved")) || !tt.HasText(text("callStoryRecapApproved")) {
		t.Fatal("replayed approval did not stream approved branch to completion")
	}
	if tt.FramePending() {
		t.Fatal("completed replayed approved story left FramePending true")
	}
}

func TestToolCallStoryPlaybackControlsAndHiddenPause(t *testing.T) {
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := newStoryTester(t, &story, &prefs, "zh-Hans", 780, 2200, true, true)
	text := func(k string) string { return galleryText("zh-Hans", k) }

	tt.Advance(300 * time.Millisecond)
	elapsedBeforeHide := story.phaseElapsed

	// Window hidden must freeze progression and schedule nothing.
	tt.SetWindowHidden(true)
	tt.Advance(4 * time.Second)
	if story.phaseElapsed != elapsedBeforeHide || tt.FramePending() {
		t.Fatalf("hidden window should pause scheduling: before=%v after=%v pending=%v", elapsedBeforeHide, story.phaseElapsed, tt.FramePending())
	}
	tt.SetWindowHidden(false)
	tt.Advance(300 * time.Millisecond)
	if story.phaseElapsed <= elapsedBeforeHide {
		t.Fatal("unhidden window did not resume playback")
	}

	// Pause / Resume buttons.
	mustClick(t, tt, text("callStoryPause"))
	pausedAt := story.phaseElapsed
	tt.Advance(5 * time.Second)
	if story.phaseElapsed != pausedAt || tt.FramePending() {
		t.Fatalf("paused stream should not advance or keep FramePending: before=%v after=%v pending=%v", pausedAt, story.phaseElapsed, tt.FramePending())
	}
	mustClick(t, tt, text("callStoryResume"))
	tt.Advance(400 * time.Millisecond)
	if story.phaseElapsed <= pausedAt {
		t.Fatal("resume did not continue playback")
	}

	// Skip to end jumps cleanly to settled approved state.
	mustClick(t, tt, text("callStorySkipToEnd"))
	if story.phase != storyPhaseDone || story.approvalDecision != "approved" || tt.FramePending() {
		t.Fatalf("skip to end failed: phase=%v decision=%s pending=%v", story.phase, story.approvalDecision, tt.FramePending())
	}
	if !tt.HasText(text("callStoryCloseApproved")) || !tt.HasText(text("callStoryRecapApproved")) || !tt.HasText(text("callStoryReplayLive")) {
		t.Fatal("skip to end missing final recap or Replay live button")
	}

	// Replay live restarts from t=0.
	mustClick(t, tt, text("callStoryReplayLive"))
	if story.phase != storyPhasePreDecision || !story.playing || story.phaseElapsed != 0 {
		t.Fatalf("replay live did not restart from phase 0: phase=%v playing=%v elapsed=%v", story.phase, story.playing, story.phaseElapsed)
	}
	if tt.HasText(text("callStoryCloseApproved")) {
		t.Fatal("replay live left final prose visible")
	}
}

func TestToolCallStoryDefaultNarrativeAndViewports(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		width  int
		height int
		dark   bool
	}{
		{"zh-wide-dark", "zh-Hans", 780, 1950, true},
		{"en-wide-light", "en", 780, 1950, false},
		{"zh-narrow-light", "zh-Hans", 380, 2300, false},
		{"en-narrow-dark", "en", 380, 2300, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, tc.locale, tc.width, tc.height, tc.dark, true)
			text := func(k string) string { return galleryText(tc.locale, k) }

			mustClick(t, tt, text("callStorySkipToEnd"))

			for _, want := range []string{
				text("callStoryUserPrompt"),
				text("callStoryTurnOpening"),
				text("callStoryDiagnosisProse"),
				"164k \u2192 48k",
				text("callStoryCloseApproved"),
				text("callStoryRecapApproved"),
				text("callStoryRecapApprovedNext"),
			} {
				if !tt.HasText(want) {
					t.Fatalf("%s missing expected text %q", tc.name, want)
				}
			}

			// Both Execution Group #1 and #2 fold at their respective prose boundaries in settled terminal state.
			invHead := text("callGroupName") + " " +
				galleryText(tc.locale, "callGroupCount", map[string]any{"count": 4}) + " \u00b7 " +
				galleryText(tc.locale, "callGroupFailures", map[string]any{"count": 1}) + " " +
				text("callDone")
			invGroup, ok := tt.AccessByRole(ui.RoleDisclosure, invHead)
			if !ok || invGroup.Expanded {
				t.Fatalf("%s expected folded investigation group %q, got ok=%v expanded=%v", tc.name, invHead, ok, invGroup.Expanded)
			}

			verifyHead := text("callGroupName") + " " +
				galleryText(tc.locale, "callGroupCount", map[string]any{"count": 3}) + " " +
				text("callDone")
			verifyGroup, ok := tt.AccessByRole(ui.RoleDisclosure, verifyHead)
			if !ok || verifyGroup.Expanded {
				t.Fatalf("%s expected folded verification group %q, got ok=%v expanded=%v", tc.name, verifyHead, ok, verifyGroup.Expanded)
			}

			// Verify narrow layouts stay inside horizontal bounds.
			for _, part := range toolCallNarrative {
				r, found := tt.Find(text(part.body))
				if !found || r.X < 0 || r.X+r.W > float32(tc.width)+1 {
					t.Fatalf("%s contract %s out of bounds: found=%v rect=%v", tc.name, part.title, found, r)
				}
			}

			shot(t, tt, "toolcall04-"+tc.name)
		})
	}
}

func TestToolCallStoryLiveStyleSwitchingSyncsPrefs(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	s := New()
	t.Cleanup(s.Close)

	var story toolCallStoryDemo
	tt := newStoryTester(t, &story, &s.toolCall.iconSettings, "en", 780, 1950, true, true)
	mustClick(t, tt, galleryText("en", "callStorySkipToEnd"))

	if s.toolCall.iconSettings.selectedCardStyle() != card.ToolCallQuiet ||
		s.toolCall.iconSettings.selectedGroupStyle() != card.ToolGroupContained {
		t.Fatal("unexpected initial ToolCall-06 preferences")
	}
	beforePix := bytes.Clone(tt.Image().Pix)

	outlined, ok := tt.AccessByRole(ui.RoleRadio, galleryText("en", "callStyleOutlined"))
	if !ok {
		t.Fatal("missing Outlined segment in ToolCall-04 control bar")
	}
	tt.ClickAt(outlined.Bounds.X+outlined.Bounds.W/2, outlined.Bounds.Y+outlined.Bounds.H/2)
	if s.toolCall.iconSettings.selectedCardStyle() != card.ToolCallOutlined {
		t.Fatalf("cardStyle did not sync to Outlined, got %q", s.toolCall.iconSettings.cardStyle)
	}
	afterOutlinedPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(beforePix, afterOutlinedPix) {
		t.Fatal("switching card style to Outlined produced no visual pixel change")
	}

	separated, ok := tt.AccessByRole(ui.RoleRadio, galleryText("en", "callStyleSeparated"))
	if !ok {
		t.Fatal("missing Separated segment in ToolCall-04 control bar")
	}
	tt.ClickAt(separated.Bounds.X+separated.Bounds.W/2, separated.Bounds.Y+separated.Bounds.H/2)
	if s.toolCall.iconSettings.selectedGroupStyle() != card.ToolGroupSeparated {
		t.Fatalf("groupStyle did not sync to Separated, got %q", s.toolCall.iconSettings.groupStyle)
	}
	afterSeparatedPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(afterOutlinedPix, afterSeparatedPix) {
		t.Fatal("switching group style to Separated produced no visual pixel change")
	}
	shot(t, tt, "toolcall04-outlined-separated-dark")

	// Nil story and prefs receivers fall back safely without panicking.
	nilTester := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			renderToolCallStory(c, nil, nil)
		})
	}, 640, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	nilTester.SetLocale("zh-Hans")
	if !nilTester.HasText(galleryText("zh-Hans", "callStoryUserPrompt")) {
		t.Fatal("nil fallback did not render story")
	}
}

func TestToolCallStoryVisualMoments(t *testing.T) {
	for _, dark := range []bool{true, false} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			tt := newStoryTester(t, &story, &prefs, "zh-Hans", 780, 1950, dark, false)
			preTL := buildStoryPreTimeline("zh-Hans")
			appTL := buildStoryApprovedTimeline("zh-Hans")

			// Moment 0: Opening prose streaming rune-by-rune with cursor.
			tt.Advance(280 * time.Millisecond)
			shot(t, tt, fmt.Sprintf("toolcall04-m0-typing-%s", mode))

			// Moment 1: Group #1 running go test (running glow + spinner + tree rail).
			tt.Advance(preTL.invRows[4].start + 650*time.Millisecond - story.phaseElapsed)
			shot(t, tt, fmt.Sprintf("toolcall04-m1-running-%s", mode))

			// Moment 2: Group #1 auto-folded (red 1 次失败) + settled compaction + amber pending approval.
			tt.Advance(preTL.questionAt + 350*time.Millisecond - story.phaseElapsed)
			mustClick(t, tt, galleryText("zh-Hans", "callAskSend"))
			shot(t, tt, fmt.Sprintf("toolcall04-m2-approval-%s", mode))

			// Moment 3: Approved branch complete with /recap expanded.
			mustClick(t, tt, galleryText("zh-Hans", "callApprovalOnce"))
			tt.Advance(appTL.recapEnd + 350*time.Millisecond)
			shot(t, tt, fmt.Sprintf("toolcall04-m3-done-%s", mode))

			// Moment 4: Outlined + Separated visual comparison in settled state.
			outlined, _ := tt.AccessByRole(ui.RoleRadio, galleryText("zh-Hans", "callStyleOutlined"))
			tt.ClickAt(outlined.Bounds.X+outlined.Bounds.W/2, outlined.Bounds.Y+outlined.Bounds.H/2)
			separated, _ := tt.AccessByRole(ui.RoleRadio, galleryText("zh-Hans", "callStyleSeparated"))
			tt.ClickAt(separated.Bounds.X+separated.Bounds.W/2, separated.Bounds.Y+separated.Bounds.H/2)
			shot(t, tt, fmt.Sprintf("toolcall04-m4-outlined-separated-%s", mode))
		})
	}
}

func TestToolCallStoryCatalogPreviewSyncsPrefs(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	s := New()
	t.Cleanup(s.Close)
	entry, ok := LookupCatalogCode("ToolCall-04")
	if !ok {
		t.Fatal("missing ToolCall-04 catalog entry")
	}
	renderPreview := func() []byte {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			palette := theme.Theme(true)
			palette.Font = galleryfont.Family
			c.SetTheme(palette)
			ui.Column(c).Fill().Background(palette.Background).Padding(12).Children(func() {
				s.browserPreview(c, entry)
			})
		}, 360, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		if !tt.HasText(galleryText("zh-Hans", "callStoryPreviewPrompt")) || !tt.HasText("export/order.go  +1 \u22121") {
			t.Fatalf("ToolCall-04 catalog preview missing narrative elements: %v", tt.Texts())
		}
		return bytes.Clone(tt.Image().Pix)
	}
	quietPix := renderPreview()
	s.toolCall.iconSettings.ensureInit()
	s.toolCall.iconSettings.cardStyle = "outlined"
	if bytes.Equal(quietPix, renderPreview()) {
		t.Fatal("ToolCall-04 catalog preview did not reflect ToolCall-06 cardStyle change")
	}
}
