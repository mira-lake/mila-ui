package gallery

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallStoryDefaultNarrativeAndViewports(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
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
			tt := ui.NewTesterWith(func(c *ui.Context) {
				palette := theme.Theme(tc.dark)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() {
					renderToolCallStory(c, &story, &prefs)
				})
			}, tc.width, tc.height, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale(tc.locale)
			text := func(k string) string { return galleryText(tc.locale, k) }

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

			// Execution group #1 starts folded with FailureText visible in its header.
			invHead := text("callGroupName") + " " +
				galleryText(tc.locale, "callGroupCount", map[string]any{"count": 4}) + " \u00b7 " +
				galleryText(tc.locale, "callGroupFailures", map[string]any{"count": 1}) + " " +
				text("callDone")
			invGroup, ok := tt.AccessByRole(ui.RoleDisclosure, invHead)
			if !ok || invGroup.Expanded {
				t.Fatalf("%s expected folded investigation group %q, got ok=%v expanded=%v", tc.name, invHead, ok, invGroup.Expanded)
			}

			// Execution group #2 starts expanded showing Edit, Command and completed Plan.
			verifyHead := text("callGroupName") + " " +
				galleryText(tc.locale, "callGroupCount", map[string]any{"count": 3}) + " " +
				text("callDone")
			verifyGroup, ok := tt.AccessByRole(ui.RoleDisclosure, verifyHead)
			if !ok || !verifyGroup.Expanded {
				t.Fatalf("%s expected expanded verification group %q, got ok=%v expanded=%v", tc.name, verifyHead, ok, verifyGroup.Expanded)
			}
			if !tt.HasText("export/order.go  +1 \u22121") || !tt.HasText("4/4") {
				t.Fatalf("%s missing expanded verification group children", tc.name)
			}

			// Verify narrow layouts stay inside the horizontal bounds.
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

func TestToolCallStoryApprovalBranchesAndReplay(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	var story toolCallStoryDemo
	var prefs toolCallIconSettings
	tt := ui.NewTesterWith(func(c *ui.Context) {
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() {
			renderToolCallStory(c, &story, &prefs)
		})
	}, 780, 2400, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	text := func(k string) string { return galleryText("en", k) }

	// Expand investigation group #1 and verify failed command detail opens.
	invHead := text("callGroupName") + " Calls \u00b7 4 \u00b7 1 failed " + text("callDone")
	invGroup, ok := tt.AccessByRole(ui.RoleDisclosure, invHead)
	if !ok {
		t.Fatal("missing investigation group")
	}
	tt.ClickAt(invGroup.Bounds.X+18, invGroup.Bounds.Y+invGroup.Bounds.H/2)
	if !story.investigateGroup.Includes("inv-test-fail", "command") || !tt.HasText("TestExportOrder") {
		t.Fatal("investigation group did not expand to show child rows")
	}
	failLabel := text("callCommand") + " go test -race ./tests/export " + galleryText("en", "callSessionExit", map[string]any{"code": 1}) + " 1.8 s"
	mustClick(t, tt, failLabel)
	if !story.investigateRows[4].open || story.investigateRows[4].blocks["out"].Source() != storyFailLog || !tt.HasText("exit 1") {
		t.Fatal("failed test row did not open failure log")
	}
	mustClick(t, tt, failLabel)
	tt.ClickAt(invGroup.Bounds.X+18, invGroup.Bounds.Y+invGroup.Bounds.H/2)

	// Open permission card, replay into pending, then deny.
	approvedHeader := text("callHeadPermissionName") + " export/order.go " + text("callApprovalAllowedOnce")
	mustClick(t, tt, approvedHeader)
	if !tt.HasText(text("callStoryApprovalDesc")) || story.approvalReader.blocks["proposal"].Source() != storyOrderDiff {
		t.Fatal("permission card did not open diff proposal")
	}
	mustClick(t, tt, text("callApprovalReplay"))
	if story.approvalDecision != "pending" || !story.approvalOpen {
		t.Fatal("replay did not enter pending approval state")
	}
	if !tt.HasText(text("callApprovalOnce")) || tt.HasText(text("callStoryCloseApproved")) || tt.HasText("export/order.go  +1 \u22121") {
		t.Fatal("pending state should hide post-approval execution and closing prose")
	}
	shot(t, tt, "toolcall04-pending-en")

	mustClick(t, tt, text("callDeny"))
	if story.approvalDecision != "denied" || story.approvalOpen {
		t.Fatal("denial did not settle the approval card")
	}
	if !tt.HasText(text("callStoryCloseDenied")) || !tt.HasText(text("callStoryRecapDenied")) || tt.HasText("export/order.go  +1 \u22121") {
		t.Fatal("denied branch did not switch to diagnosis-only closing prose and recap")
	}
	shot(t, tt, "toolcall04-denied-en")

	// Replay again and allow once to restore Execution Group #2.
	deniedHeader := text("callHeadPermissionName") + " export/order.go " + text("callDenied")
	mustClick(t, tt, deniedHeader)
	mustClick(t, tt, text("callApprovalReplay"))
	mustClick(t, tt, text("callApprovalOnce"))
	if story.approvalDecision != "approved" || story.approvalOpen {
		t.Fatal("allow once did not approve and fold permission card")
	}
	if !tt.HasText("export/order.go  +1 \u22121") || !tt.HasText(text("callStoryCloseApproved")) || !tt.HasText(text("callStoryRecapApproved")) {
		t.Fatal("approved branch did not restore Execution Group #2 and final outcome")
	}

	// Question replay: change answer and submit.
	askLabel := text("callHeadAskName") + " " + text("callStoryQuestionTitle") + " \u00b7 " + text("callStoryQuestionOptInput") + " " + text("callHeadAskStatus")
	mustClick(t, tt, askLabel)
	mustClick(t, tt, text("callAskReplay"))
	mustClick(t, tt, text("callStoryQuestionOptID"))
	mustClick(t, tt, text("callAskSend"))
	if story.questionPending || story.questionChoice != "sort_id" {
		t.Fatal("question reply did not commit new selection")
	}
	if !tt.HasText(text("callStoryQuestionTitle") + " \u00b7 " + text("callStoryQuestionOptID")) {
		t.Fatal("question header did not update with committed answer")
	}

	// Compaction replay runs at 8x speed and settles cleanly.
	compactHeader := text("callHeadCompactName") + " 164k \u2192 48k " + text("callDone") + " 14.200 s"
	mustClick(t, tt, compactHeader)
	if !tt.HasText("164,210") || !tt.HasText("48,120") {
		t.Fatal("compaction detail missing token counts")
	}
	mustClick(t, tt, text("callCompactReplay"))
	if !tt.HasText(text("callCompactActive")) || tt.HasText("48,120") {
		t.Fatal("compaction replay did not enter active state")
	}
	tt.Advance(3 * time.Second)
	if tt.HasText(text("callCompactActive")) || !tt.HasText("48,120") {
		t.Fatal("compaction replay did not settle")
	}

	// Top reset button restores initial story state.
	mustClick(t, tt, text("callStoryReset"))
	if story.questionChoice != "keep_input" || story.compactionOpen || story.approvalDecision != "approved" {
		t.Fatal("reset button did not restore initial story state")
	}
}

func TestToolCallStoryLiveStyleSwitchingSyncsPrefs(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	s := New()
	t.Cleanup(s.Close)

	var story toolCallStoryDemo
	tt := ui.NewTesterWith(func(c *ui.Context) {
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() {
			renderToolCallStory(c, &story, &s.toolCall.iconSettings)
		})
	}, 780, 1950, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")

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

func TestToolCallStoryVisualSweep(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		cardStyle  string
		groupStyle string
		dark       bool
		width      int
	}{
		{"quiet-contained-dark-780", "quiet", "contained", true, 780},
		{"outlined-separated-dark-780", "outlined", "separated", true, 780},
		{"soft-contained-light-780", "soft", "contained", false, 780},
		{"outlined-separated-light-380", "outlined", "separated", false, 380},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var story toolCallStoryDemo
			var prefs toolCallIconSettings
			prefs.ensureInit()
			prefs.cardStyle = tc.cardStyle
			prefs.groupStyle = tc.groupStyle
			tt := ui.NewTesterWith(func(c *ui.Context) {
				palette := theme.Theme(tc.dark)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() {
					renderToolCallStory(c, &story, &prefs)
				})
			}, tc.width, 2100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("zh-Hans")
			shot(t, tt, fmt.Sprintf("toolcall04-%s", tc.name))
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
