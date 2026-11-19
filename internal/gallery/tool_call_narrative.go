package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The narrative is a reading contract preserved below the interactive turn.
var toolCallNarrative = [...]struct{ title, body string }{
	{"callStoryOpening", "callStoryOpeningBody"},
	{"callStoryActivity", "callStoryActivityBody"},
	{"callStoryDecision", "callStoryDecisionBody"},
	{"callStoryClose", "callStoryCloseBody"},
}

type toolCallStoryDemo struct {
	initialized bool

	planOpen bool

	investigateGroup card.ToolGroupState
	investigateRows  [5]sessionRowState

	compactionOpen    bool
	compactionStart   time.Time
	compactionRestart bool

	questionOpen    bool
	questionPending bool
	questionChoice  string

	approvalOpen     bool
	approvalDecision string // "approved" | "pending" | "denied"
	approvalReader   sessionRowState

	verifyGroup card.ToolGroupState
	verifyRows  [3]sessionRowState

	recapState       card.RecapState
	recapRestart     bool
	recapReplayUntil time.Time
}

func (d *toolCallStoryDemo) ensureInit() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.questionChoice = "keep_input"
	d.approvalDecision = "approved"
}

const (
	storyOrderTestSnippet = `package export_test

import (
	"testing"

	"example.com/app/export"
)

func TestExportOrder(t *testing.T) {
	items := []export.Item{
		{ID: "B", Name: "Alpha"},
		{ID: "A", Name: "Alpha"},
	}
	export.SortExportItems(items)
	if items[0].ID != "B" || items[1].ID != "A" {
		t.Fatalf("want: [B A]\n got: [%s %s]", items[0].ID, items[1].ID)
	}
}`

	storyOrderGoSnippet = `package export

import "sort"

type Item struct {
	ID   string
	Name string
}

func SortExportItems(items []Item) {
	if len(items) < 2 {
		return
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
}`

	storyFailLog = `=== RUN   TestExportOrder
    order_test.go:16: want: [B A]
         got: [A B]
--- FAIL: TestExportOrder (0.01s)
FAIL
FAIL	tests/export	1.812s
exit status 1`

	storyOrderDiff = `--- a/export/order.go
+++ b/export/order.go
@@ -11,7 +11,7 @@ func SortExportItems(items []Item) {
 	if len(items) < 2 {
 		return
 	}
-	sort.Slice(items, func(i, j int) bool {
+	sort.SliceStable(items, func(i, j int) bool {
 		return items[i].Name < items[j].Name
 	})
 }`

	storyPassLog = `=== RUN   TestExportOrder
--- PASS: TestExportOrder (0.01s)
PASS
ok  	tests/export	2.084s`
)

func storyToolNameWidth(c *ui.Context) float32 {
	var width float32
	for _, key := range []string{
		"callPlanName",
		"callHeadApproachName",
		"callTraceSearch",
		"callTraceRead",
		"callCommand",
		"callHeadCompactName",
		"callHeadAskName",
		"callHeadPermissionName",
		"callHeadEditName",
		"callHeadRecapName",
		"callGroupName",
	} {
		w, _ := c.MeasureText(0, ui.Span{Text: galleryText(c.Locale(), key), Font: c.Theme().Font, Size: 13, Weight: 600})
		width = max(width, float32(math.Ceil(float64(w))))
	}
	return width + 2
}

func storyPlanSteps(locale string, done int) toolPlanSteps {
	keys := [...]string{"callStoryStep1", "callStoryStep2", "callStoryStep3", "callStoryStep4"}
	steps := make(toolPlanSteps, len(keys))
	for i, key := range keys {
		state := "pending"
		if i < done {
			state = "completed"
		} else if i == done {
			state = "in_progress"
		}
		steps[i] = toolPlanStep{Text: galleryText(locale, key), Status: state}
	}
	return steps
}

func storyCodeBlock(c *ui.Context, row *sessionRowState, key, title, language, value string, wrap bool) {
	if row.blocks == nil {
		row.blocks = make(map[string]*sessionBlock)
	}
	multiline := strings.Contains(strings.TrimSuffix(value, "\n"), "\n")
	state := row.blocks[key]
	if state == nil {
		state = &sessionBlock{}
		state.Wrap, state.LineNumbers = wrap, multiline
		row.blocks[key] = state
	}
	codeblock.CodeBlock(c.Key(key), &state.CodeBlockState, value, codeblock.CodeBlockOptions{
		Title:     title,
		Language:  language,
		Compact:   true,
		Embedded:  true,
		Controls:  true,
		Copy:      true,
		MaxHeight: 280,
	})
}

func renderToolCallStory(c *ui.Context, story *toolCallStoryDemo, prefs *toolCallIconSettings) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	root := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(14)
	if story == nil {
		story = ui.Local(root, "story-state", func() toolCallStoryDemo { return toolCallStoryDemo{} })
	}
	story.ensureInit()

	if prefs == nil {
		prefs = ui.Local(root, "story-prefs", func() toolCallIconSettings { return toolCallIconSettings{} })
	}
	prefs.ensureInit()

	nameWidth := storyToolNameWidth(c)
	cardStyle := prefs.selectedCardStyle()
	groupStyle := prefs.selectedGroupStyle()

	initialPlan := storyPlanSteps(locale, 1)
	completedPlan := storyPlanSteps(locale, 4)

	root.Children(func() {
		// Compact live comparison bar synchronized with ToolCall-06 & localStorage.
		ui.Row(c.Key("controls")).FillWidth().MinWidth(0).Wrap().Gap(8).Padding(8, 10).Radius(10).
			Background(t.Surface.Alpha(.30)).Border(1, t.Border.Alpha(.52)).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("styles")).MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				segmented.Segmented(c.Key("card-style"), &prefs.cardStyle, []segmented.SegmentOption{
					{ID: "quiet", Label: text("callStyleQuiet")},
					{ID: "soft", Label: text("callStyleSoft")},
					{ID: "outlined", Label: text("callStyleOutlined")},
				}, segmented.SegmentedOptions{
					Size:     button.Small,
					Label:    text("callStyleCardSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
				segmented.Segmented(c.Key("group-style"), &prefs.groupStyle, []segmented.SegmentOption{
					{ID: "contained", Label: text("callStyleContained")},
					{ID: "separated", Label: text("callStyleSeparated")},
				}, segmented.SegmentedOptions{
					Size:     button.Small,
					Label:    text("callStyleGroupSection"),
					OnChange: func(string) { prefs.savePersisted() },
				})
			})
			button.Button(c.Key("reset-story"), text("callStoryReset"), button.ButtonOptions{
				Icon:  icons.RotateCcw(),
				Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				*story = toolCallStoryDemo{}
				story.ensureInit()
			})
		})

		// 1. User message bubble.
		c.Key("user-turn")
		speechbubble.Bubble(c, speechbubble.Options{
			Text:         text("callStoryUserPrompt"),
			Metadata:     text("callStoryUserMeta"),
			Alignment:    speechbubble.End,
			MaxWidth:     640,
			PreviewLines: -1,
		})

		// 2. Assistant opening prose + initial plan card.
		ui.Column(c.Key("opening")).FillWidth().MinWidth(0).Gap(5).Children(func() {
			ui.Text(c, text("callStoryTurnOpening")).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
			card.ToolCall(c.Key("plan-initial"), &story.planOpen, card.ToolCallOptions{
				Style:      cardStyle,
				NameWidth:  nameWidth,
				Name:       text("callPlanName"),
				Icon:       icons.ListTodo(),
				IconColor:  prefs.colorForCategory(t, "plan"),
				Summary:    initialPlan.summary(locale, nil),
				Status:     text("callPlanRecorded"),
				Succeeded:  true,
				ResultMark: toolCallPlanMark(c, initialPlan.completed(), len(initialPlan)),
				Detail:     func() { initialPlan.render(c) },
			})
		})

		// 3. Execution Group #1: investigation & failure reproduction (folded by default via FollowingText).
		invReading := false
		for i := range story.investigateRows {
			if story.investigateRows[i].open {
				invReading = true
				break
			}
		}
		invCount := galleryText(locale, "callGroupCount", map[string]any{"count": 4})
		invFailures := galleryText(locale, "callGroupFailures", map[string]any{"count": 1})
		invFilters := []card.ToolGroupFilter{
			{ID: "thought", Label: text("callGroupFilter_thought"), Count: 1},
			{ID: "search", Label: text("callGroupFilter_search"), Count: 1},
			{ID: "read", Label: text("callGroupFilter_read"), Count: 2},
			{ID: "command", Label: text("callGroupFilter_command"), Count: 1},
		}
		card.ToolGroup(c.Key("investigate-group"), &story.investigateGroup, card.ToolGroupOptions{
			Style: groupStyle,
			Header: card.ToolCallOptions{
				Name:            text("callGroupName"),
				Icon:            icons.Layers(),
				IconColor:       prefs.colorForCategory(t, "system"),
				Summary:         invCount,
				ExpandedSummary: invCount,
				Status:          text("callDone"),
				Succeeded:       true,
				HideStatusText:  true,
			},
			FailureText:   invFailures,
			FollowingText: true,
			Reading:       invReading,
			Filters:       invFilters,
			FilterLabel:   text("callGroupCategories"),
			MoreLabel:     text("callGroupMore"),
			Rows: func() {
				if story.investigateGroup.Includes("inv-think", "thought") {
					card.ToolCall(c.Key("inv-think"), &story.investigateRows[0].open, card.ToolCallOptions{
						Style:          cardStyle,
						NameWidth:      nameWidth,
						Name:           text("callHeadApproachName"),
						Icon:           icons.Sparkles(),
						IconColor:      prefs.colorForCategory(t, "think"),
						Summary:        text("callStoryThinkSummary"),
						Status:         text("callHeadApproachStatus"),
						HideStatusText: true,
						Elapsed:        "0.6 s",
						Succeeded:      true,
						Detail:         func() { story.investigateRows[0].reasoning(c, text("callStoryThinkDetail"), false) },
					})
				}
				if story.investigateGroup.Includes("inv-search", "search") {
					card.ToolCall(c.Key("inv-search"), &story.investigateRows[1].open, card.ToolCallOptions{
						Style:     cardStyle,
						NameWidth: nameWidth,
						Name:      text("callTraceSearch"),
						Icon:      icons.Search(),
						IconColor: prefs.colorForCategory(t, "search"),
						Summary:   "TestExportOrder",
						Status:    text("callDone"),
						Elapsed:   "0.2 s",
						Succeeded: true,
						Detail: func() {
							storyCodeBlock(c, &story.investigateRows[1], "cmd", text("callInputBlock"), "sh", "rg -n \"TestExportOrder\" tests/export", true)
							storyCodeBlock(c, &story.investigateRows[1], "out", text("callFeedbackBlock"), "", "tests/export/order_test.go:9:func TestExportOrder(t *testing.T) {", false)
						},
					})
				}
				if story.investigateGroup.Includes("inv-read-test", "read") {
					card.ToolCall(c.Key("inv-read-test"), &story.investigateRows[2].open, card.ToolCallOptions{
						Style:     cardStyle,
						NameWidth: nameWidth,
						Name:      text("callTraceRead"),
						Icon:      icons.FileText(),
						IconColor: prefs.colorForCategory(t, "read"),
						Summary:   "tests/export/order_test.go",
						Status:    text("callDone"),
						Elapsed:   "0.1 s",
						Succeeded: true,
						Detail: func() {
							storyCodeBlock(c, &story.investigateRows[2], "out", "tests/export/order_test.go", "go", storyOrderTestSnippet, false)
						},
					})
				}
				if story.investigateGroup.Includes("inv-read-code", "read") {
					card.ToolCall(c.Key("inv-read-code"), &story.investigateRows[3].open, card.ToolCallOptions{
						Style:     cardStyle,
						NameWidth: nameWidth,
						Name:      text("callTraceRead"),
						Icon:      icons.FileText(),
						IconColor: prefs.colorForCategory(t, "read"),
						Summary:   "export/order.go",
						Status:    text("callDone"),
						Elapsed:   "0.1 s",
						Succeeded: true,
						Detail: func() {
							storyCodeBlock(c, &story.investigateRows[3], "out", "export/order.go", "go", storyOrderGoSnippet, false)
						},
					})
				}
				if story.investigateGroup.Includes("inv-test-fail", "command") {
					card.ToolCall(c.Key("inv-test-fail"), &story.investigateRows[4].open, card.ToolCallOptions{
						Style:     cardStyle,
						NameWidth: nameWidth,
						Name:      text("callCommand"),
						Icon:      icons.Terminal(),
						IconColor: prefs.colorForCategory(t, "command"),
						Summary:   "go test -race ./tests/export",
						Status:    galleryText(locale, "callSessionExit", map[string]any{"code": 1}),
						Elapsed:   "1.8 s",
						Failed:    true,
						Detail: func() {
							storyCodeBlock(c, &story.investigateRows[4], "cmd", text("callInputBlock"), "sh", "go test -race ./tests/export", true)
							storyCodeBlock(c, &story.investigateRows[4], "out", text("callFeedbackBlock"), "", storyFailLog, false)
							toolCallExit(c, 1)
						},
					})
				}
			},
		})

		// 4. Assistant diagnosis prose.
		ui.Text(c.Key("diagnosis-prose"), text("callStoryDiagnosisProse")).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)

		// 5. Context compaction bar (164k -> 48k, 8x replayable).
		story.renderCompaction(c, nameWidth, cardStyle, prefs)

		// 6. Decision point: answered/replayable question + interactive approval request.
		ui.Column(c.Key("decisions")).FillWidth().MinWidth(0).Gap(5).Children(func() {
			story.renderQuestion(c, nameWidth, cardStyle, prefs)
			story.renderApproval(c, nameWidth, cardStyle, prefs)
		})

		// 7. Post-decision branch: Execution Group #2 + final prose + /recap.
		switch story.approvalDecision {
		case "approved":
			verifyCount := galleryText(locale, "callGroupCount", map[string]any{"count": 3})
			verifyFilters := []card.ToolGroupFilter{
				{ID: "edit", Label: text("callGroupFilter_edit"), Count: 1},
				{ID: "command", Label: text("callGroupFilter_command"), Count: 1},
				{ID: "plan", Label: text("callGroupFilter_plan"), Count: 1},
			}
			verifyReading := story.verifyRows[0].open || story.verifyRows[1].open || story.verifyRows[2].open
			card.ToolGroup(c.Key("verify-group"), &story.verifyGroup, card.ToolGroupOptions{
				Style: groupStyle,
				Header: card.ToolCallOptions{
					Name:            text("callGroupName"),
					Icon:            icons.Layers(),
					IconColor:       prefs.colorForCategory(t, "system"),
					Summary:         verifyCount,
					ExpandedSummary: verifyCount,
					Status:          text("callDone"),
					Succeeded:       true,
					HideStatusText:  true,
				},
				FollowingText: false, // Initially expanded so both folded and expanded groups are immediately visible.
				Reading:       verifyReading,
				Filters:       verifyFilters,
				FilterLabel:   text("callGroupCategories"),
				MoreLabel:     text("callGroupMore"),
				Rows: func() {
					if story.verifyGroup.Includes("fix-edit", "edit") {
						card.ToolCall(c.Key("fix-edit"), &story.verifyRows[0].open, card.ToolCallOptions{
							Style:     cardStyle,
							NameWidth: nameWidth,
							Name:      text("callHeadEditName"),
							Icon:      icons.FilePenLine(),
							IconColor: prefs.colorForCategory(t, "edit"),
							Summary:   "export/order.go  +1 \u22121",
							Status:    text("callDone"),
							Elapsed:   "0.2 s",
							Succeeded: true,
							Detail: func() {
								storyCodeBlock(c, &story.verifyRows[0], "diff", "export/order.go", "diff", storyOrderDiff, false)
							},
						})
					}
					if story.verifyGroup.Includes("fix-test", "command") {
						card.ToolCall(c.Key("fix-test"), &story.verifyRows[1].open, card.ToolCallOptions{
							Style:     cardStyle,
							NameWidth: nameWidth,
							Name:      text("callCommand"),
							Icon:      icons.Terminal(),
							IconColor: prefs.colorForCategory(t, "command"),
							Summary:   "go test -race ./tests/export",
							Status:    text("callDone"),
							Elapsed:   "2.1 s",
							Succeeded: true,
							Detail: func() {
								storyCodeBlock(c, &story.verifyRows[1], "cmd", text("callInputBlock"), "sh", "go test -race ./tests/export", true)
								storyCodeBlock(c, &story.verifyRows[1], "out", text("callFeedbackBlock"), "", storyPassLog, false)
								toolCallExit(c, 0)
							},
						})
					}
					if story.verifyGroup.Includes("fix-plan", "plan") {
						card.ToolCall(c.Key("fix-plan"), &story.verifyRows[2].open, card.ToolCallOptions{
							Style:      cardStyle,
							NameWidth:  nameWidth,
							Name:       text("callPlanName"),
							Icon:       icons.ListTodo(),
							IconColor:  prefs.colorForCategory(t, "plan"),
							Summary:    completedPlan.summary(locale, initialPlan),
							Status:     text("callPlanRecorded"),
							Succeeded:  true,
							ResultMark: toolCallPlanMark(c, completedPlan.completed(), len(completedPlan)),
							Detail:     func() { completedPlan.render(c) },
						})
					}
				},
			})

			ui.Text(c.Key("close-approved"), text("callStoryCloseApproved")).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
			story.renderRecap(c, nameWidth, cardStyle, prefs, text("callStoryRecapApproved"), text("callStoryRecapApprovedNext"))

		case "denied":
			ui.Text(c.Key("close-denied"), text("callStoryCloseDenied")).FillWidth().MinWidth(0).FontSize(15).LineHeight(1.55)
			story.renderRecap(c, nameWidth, cardStyle, prefs, text("callStoryRecapDenied"), text("callStoryRecapDeniedNext"))
		}

		// 8. Narrative design contract preserved below the conversation.
		ui.Divider(c.Key("contract-divider"))
		ui.Column(c.Key("contract")).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Text(c, text("callStoryContractHeading")).FontSize(12).FontWeight(600).TextColor(t.TextMuted)
			ui.Text(c, text("callStoryScenario")).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.55).TextColor(t.TextMuted)
			for _, part := range toolCallNarrative {
				ui.Column(c.Key(part.title)).FillWidth().MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, text(part.title)).FontSize(13).FontWeight(600).TextColor(t.Text.Mix(t.TextMuted, .28))
					ui.Text(c, text(part.body)).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.5).TextColor(t.TextMuted)
				})
			}
		})
	})
}

func (d *toolCallStoryDemo) renderCompaction(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings) {
	const (
		speed    = 8
		before   = 164210
		after    = 48120
		duration = 14200 * time.Millisecond
	)
	now := c.Now()
	if d.compactionRestart {
		d.compactionStart, d.compactionRestart = now, false
	}
	elapsed := duration
	if !d.compactionStart.IsZero() {
		elapsed = min(duration, now.Sub(d.compactionStart)*speed)
		if elapsed >= duration {
			d.compactionStart = time.Time{}
		} else if !c.WindowHidden() {
			c.After(min(time.Second-elapsed%time.Second, duration-elapsed) / speed)
		}
	}
	running := !d.compactionStart.IsZero()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		Style:           cardStyle,
		NameWidth:       nameWidth,
		Name:            text("callHeadCompactName"),
		Icon:            icons.Layers(),
		IconColor:       prefs.colorForCategory(c.Theme(), "system"),
		CompactionField: true,
		Summary:         compactionShort(before) + " \u2192 " + compactionShort(after),
		Status:          text("callDone"),
		Succeeded:       !running,
		Elapsed:         toolCallElapsed(elapsed),
		Busy:            running,
		HideStatusText:  true,
	}
	if running {
		o.Summary, o.Status = text("callCompactActive"), text("callBusy")
	} else {
		o.Elapsed = fmt.Sprintf("%.3f s", duration.Seconds())
	}
	o.Detail = func() {
		t := c.Theme()
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, compactionTokens(before)).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(t.TextMuted)
			ui.Icon(c, icons.ArrowRight()).Size(14, 14).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
			value, ink := compactionTokens(after), t.Focus.Mix(t.Text, .55)
			if running {
				value, ink = "\u2026", t.TextMuted
			}
			ui.Text(c, value).FontFeatures("tnum").FontSize(19).FontWeight(600).TextColor(ink)
			ui.Text(c, "tokens").FontSize(11).TextColor(t.TextMuted)
			if !running {
				ui.Box(c).Grow(1).AccessHidden(true)
				button.IconButton(c.Key("replay"), text("callCompactReplay"), icons.RotateCcw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					Size(26, 26).Tooltip(text("callCompactReplay")).OnClick(func() { d.compactionRestart = true })
			}
		})
		if !running {
			ui.Row(c).FillWidth().Height(5).Radius(2.5).Clip().Background(t.Text.Alpha(.09)).AccessHidden(true).Children(func() {
				ui.Box(c).WidthPercent(min(100, 100*float32(after)/float32(before))).Height(5).Radius(2.5).Background(t.Focus.Mix(t.TextMuted, .22))
			})
		}
	}
	card.ToolCall(c.Key("compaction"), &d.compactionOpen, o)
}

func (d *toolCallStoryDemo) renderQuestion(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings) {
	t := c.Theme()
	text := func(key string) string { return galleryText(c.Locale(), key) }

	choiceLabel := text("callStoryQuestionOptInput")
	if d.questionChoice == "sort_id" {
		choiceLabel = text("callStoryQuestionOptID")
	}

	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadAskName"),
		Icon:      icons.MessageCircle(),
		IconColor: prefs.colorForCategory(t, "interaction"),
		Summary:   text("callStoryQuestionTitle"),
		Status:    text("callHeadAskStatus"),
	}
	if d.questionPending {
		o.Attention = true
		o.Status = text("callNeedsAnswer")
	} else {
		o.Summary += " \u00b7 " + choiceLabel
	}
	o.Detail = func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(3, 4, 2).Gap(10).Children(func() {
			ui.Text(c, text("callStoryQuestionPrompt")).FillWidth().MinWidth(0).FontSize(14).FontWeight(550).LineHeight(1.5)
			locked := !d.questionPending
			snapshot := d.questionChoice
			binding := &d.questionChoice
			if locked {
				binding = &snapshot
			}
			options := []struct{ id, label string }{
				{"keep_input", text("callStoryQuestionOptInput")},
				{"sort_id", text("callStoryQuestionOptID")},
			}
			ui.RadioGroup(c.Key("q-options"), func() {
				for _, opt := range options {
					chip := ui.RadioBase(c.Key(opt.id), binding, opt.id).Label(opt.label).Disabled(locked).DimDisabled(false).
						MinWidth(0).MaxWidthPercent(100).MinHeight(34).Gap(6).Padding(6, 12).Radius(17).AlignItems(ui.Center)
					if !locked {
						chip.Cursor(ui.CursorPointer)
					}
					chosen := *binding == opt.id
					fill, edge, ink := t.Surface, t.Border, t.Text
					if chosen {
						fill, edge, ink = t.Focus.Alpha(.105), t.Focus.Mix(t.Border, .25), t.Focus
						if locked {
							fill, edge, ink = t.TextMuted.Alpha(.08), t.TextMuted, t.Text
						}
					} else if !locked && chip.Hovered() {
						fill = t.SurfaceHover
					}
					chip.Background(fill).Border(1, edge).TextColor(ink).Children(func() {
						glyph := icons.CornerDownRight()
						if chosen {
							glyph = icons.Check()
						}
						ui.Icon(c, glyph).Size(14, 14).Shrink(0).AccessHidden(true)
						ui.Text(c, opt.label).MinWidth(0).FontSize(theme.FontBody).LineHeight(1.4).AccessHidden(true)
					})
				}
			}).Label(text("callAskChoices")).Disabled(locked).DimDisabled(false).Row().Wrap().FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6)

			ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.52)).AccessHidden(true)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				if d.questionPending {
					ui.Text(c, text("callAskReplyHere")).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
					send := button.Button(c.Key("send"), text("callAskSend"), button.ButtonOptions{
						Icon:  icons.ArrowUp(),
						Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
					})
					fill := t.Text
					if send.Hovered() || send.Pressed() {
						fill = fill.Mix(t.Background, .14)
					}
					send.FontSize(13).Radius(14).Padding(0, 13).Background(fill).Border(1, fill).TextColor(t.Background).OnClick(func() {
						d.questionPending = false
						d.questionOpen = false
					})
					return
				}
				ui.Text(c, text("callAskNativeReceipt")).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
				button.Button(c.Key("replay"), text("callAskReplay"), button.ButtonOptions{
					Icon:  icons.RotateCcw(),
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.questionPending = true
					d.questionOpen = true
				})
			})
		})
	}
	card.ToolCall(c.Key("story-question"), &d.questionOpen, o)
}

func (d *toolCallStoryDemo) renderApproval(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings) {
	t := c.Theme()
	text := func(key string) string { return galleryText(c.Locale(), key) }

	statusKey := "callApprovalAllowedOnce"
	switch d.approvalDecision {
	case "pending":
		statusKey = "callWaiting"
	case "denied":
		statusKey = "callDenied"
	}

	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadPermissionName"),
		Icon:      icons.Shield(),
		IconColor: prefs.colorForCategory(t, "interaction"),
		Summary:   "export/order.go",
		Status:    text(statusKey),
		Detail: func() {
			ui.Text(c, text("callStoryApprovalDesc")).FontSize(13).LineHeight(1.45).FillWidth().MinWidth(0)
			ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, text("callApprovalFile")).FontSize(11).FontWeight(500).TextColor(t.TextMuted).Shrink(0)
				ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Text.Alpha(.055)).Border(1, t.Border.Alpha(.45)).MinWidth(0).Children(func() {
					ui.Text(c, "export/order.go").Font("monospace").FontSize(11.5).MinWidth(0).SingleLine().Ellipsis("\u2026")
				})
			})
			storyCodeBlock(c, &d.approvalReader, "proposal", text("callStoryApprovalDiffBlock"), "diff", storyOrderDiff, false)
		},
	}
	applyToolCallOutcome(c, &o, d.approvalDecision)
	if d.approvalDecision == "pending" || d.approvalOpen {
		o.Actions = func() {
			if d.approvalDecision == "pending" {
				permissionDecisions(c, func(allow bool) {
					if d.approvalDecision != "pending" {
						return
					}
					d.approvalOpen = false
					if allow {
						d.approvalDecision = "approved"
					} else {
						d.approvalDecision = "denied"
					}
					d.recapState = card.RecapState{}
					d.recapRestart = false
					d.recapReplayUntil = time.Time{}
				})
				return
			}
			toolCallFooter(c, func() {
				button.Button(c.Key("replay"), text("callApprovalReplay"), button.ButtonOptions{
					Icon:  icons.RotateCcw(),
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					d.approvalDecision = "pending"
					d.approvalOpen = true
				})
			})
		}
	}
	card.ToolCall(c.Key("story-permission"), &d.approvalOpen, o)
}

func (d *toolCallStoryDemo) renderRecap(c *ui.Context, nameWidth float32, cardStyle card.ToolCallStyle, prefs *toolCallIconSettings, summary, nextAction string) {
	const duration = 2400 * time.Millisecond
	now := c.Now()
	if d.recapRestart {
		d.recapState, d.recapRestart = card.RecapState{}, false
		d.recapReplayUntil = now.Add(duration)
	}
	running := now.Before(d.recapReplayUntil)
	if running && !c.WindowHidden() {
		c.After(d.recapReplayUntil.Sub(now))
	}
	text := func(key string) string { return galleryText(c.Locale(), key) }
	o := card.ToolCallOptions{
		Style:     cardStyle,
		NameWidth: nameWidth,
		Name:      text("callHeadRecapName"),
		Icon:      icons.BookOpenText(),
		IconColor: prefs.colorForCategory(c.Theme(), "system"),
	}
	if running {
		o.Busy, o.HideStatusText = true, true
		o.Summary = text("callRecapGenerating")
		o.Status = text("callBusy")
	} else {
		o.Succeeded = true
		o.Summary = summary
		o.ExpandedSummary = "export-order-fix"
		o.Status = text("callDone")
		o.Elapsed = toolCallElapsed(duration)
		o.Detail = func() {
			t := c.Theme()
			ui.Text(c, summary).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.5).Selectable().PreserveSpaces()
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Padding(6, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.34)).Children(func() {
				ui.Row(c).Padding(1.5, 6).Radius(4).Background(t.Focus.Alpha(.13)).Border(1, t.Focus.Alpha(.24)).Shrink(0).Children(func() {
					ui.Text(c, "Next").FontSize(11).FontWeight(600).TextColor(t.Focus.Mix(t.Text, .32))
				})
				ui.Text(c, nextAction).MinWidth(0).Grow(1).FontSize(13).Selectable().PreserveSpaces()
				label := text("callRecapReplay")
				button.IconButton(c.Key("replay"), label, icons.RotateCcw(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
					Shrink(0).Size(26, 26).Tooltip(label).OnClick(func() { d.recapRestart = true })
			})
		}
	}
	card.Recap(c.Key("story-recap"), &d.recapState, o)
}
