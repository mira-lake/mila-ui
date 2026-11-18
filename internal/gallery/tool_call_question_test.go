package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallQuestionRouting(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		locale string
		width  int
	}{{"zh-Hans", 780}, {"en", 360}} {
		t.Run(tc.locale, func(t *testing.T) {
			var d toolCallDemo
			tt := ui.NewTester(func(c *ui.Context) {
				palette := theme.Theme(tc.width > 360)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column(c).Fill().Background(palette.Background).Children(func() { d.render(c) })
			}, tc.width, 1100)
			tt.SetLocale(tc.locale)
			text := func(k string) string { return galleryText(tc.locale, k) }
			click := func(k string) { t.Helper(); mustClick(t, tt, text(k)) }
			m := inventoryMaterials["callHeadAsk"]
			n := m.Related
			header := func(s string, outcome string) string { return text("callHeadAskName") + " " + s + " " + text(outcome) }
			click("callFamilySemantic")
			mustClick(t, tt, header(m.headerSummary(tc.locale), "callAskNext"))
			if !tt.HasText(galleryText(tc.locale, "callAskTurnReceipt", map[string]any{"asked": 3, "answered": 4})) {
				t.Fatal("missing cross-turn receipt")
			}
			click("callAskReplay")
			checkSend := func(disabled bool) {
				t.Helper()
				b, ok := tt.AccessByRole(ui.RoleButton, text("callAskSend"))
				if !ok || b.Disabled != disabled {
					t.Fatal("unexpected reply availability", b, ok)
				}
			}
			checkSend(true)
			shot(t, tt, "question-quick-replies-"+tc.locale)
			click("callAskFree")
			mustClick(t, tt, text("callAskDraft"))
			tt.Type("  ")
			checkSend(true)
			tt.Type("review before sending")
			checkSend(false)
			r := d.questions[m.Event]
			if r.phase != questionPending || r.submitted != "" {
				t.Fatal("editing submitted an answer")
			}
			click("callAskLater")
			mustClick(t, tt, header(m.Summary, "callAskParked"))
			click("callReferences")
			click("callSessionInventory")
			mustClick(t, tt, header(m.headerSummary(tc.locale), "callAskNext"))
			if d.replay["inventory/callHeadAsk"].blocks["out"].Source() != m.Output || tt.HasText(text("callAskResume")) {
				t.Fatal("replay leaked into historical data")
			}
			click("callFamilies")
			click("callAskResume")
			field, ok := tt.AccessByRole(ui.RoleTextField, text("callAskDraft"))
			if !ok || field.Value != "  review before sending" {
				t.Fatalf("lost parked draft %q", field.Value)
			}
			click("callAskQueue")
			queuedSummary := m.Summary + " · review before sending"
			mustClick(t, tt, header(queuedSummary, "callAskQueued"))
			if !tt.HasText(text("callAskQueuedHint")) || r.phase != questionQueued || r.receipt != "" {
				t.Fatal("queued answer presented as delivered")
			}
			shot(t, tt, "question-queue-"+tc.locale)
			remaining := r.turnEndsAt.Sub(tt.Now())
			tt.Advance(remaining - time.Millisecond)
			if r.phase != questionQueued {
				t.Fatal("answer was delivered before the asking turn ended")
			}
			tt.Advance(time.Millisecond)
			if r.phase != questionDelivered || !r.open || !tt.HasText(header(queuedSummary, "callAskNext")) {
				t.Fatal("queued answer needs another user action, or receipt closed itself")
			}
			for _, idle := range []bool{false, true} {
				click("callAskReplay")
				mustClick(t, tt, m.question.Options[0].Label)
				if idle {
					click("callAskLater")
					mustClick(t, tt, header(m.Summary, "callAskParked"))
					tt.Advance(r.turnEndsAt.Sub(tt.Now()))
					click("callAskResume")
					if !tt.HasText(text("callAskIdleHint")) || tt.HasText(text("callAskQueue")) {
						t.Fatal("end of asking turn lost")
					}
				}
				click("callAskSend")
				status := "callAskCurrent"
				if idle {
					status = "callAskNext"
				}
				mustClick(t, tt, header(m.Summary+" · "+m.question.Options[0].Label, status))
			}
			mustClick(t, tt, header(m.Summary+" · "+m.question.Options[0].Label, "callAskNext"))
			mustClick(t, tt, header(n.headerSummary(tc.locale), "callAskOriginal"))
			if _, interactive := tt.AccessByRole(ui.RoleRadio, n.question.Answer); interactive {
				t.Fatal("recorded answer is interactive")
			}
			if tt.HasText(n.question.Options[0].Description) {
				t.Fatal("history opened as a completed form")
			}
			shot(t, tt, "question-recorded-"+tc.locale)
			optsLabel := galleryText(tc.locale, "callAskOriginalChoices", map[string]any{"count": len(n.question.Options)})
			mustClick(t, tt, optsLabel)
			for _, opt := range n.question.Options {
				if !tt.HasText(opt.Label) || !tt.HasText(opt.Description) {
					t.Fatal("missing original choice", opt.Label)
				}
			}
			mustClick(t, tt, optsLabel)
			click("callAskReplay")
			checkSend(true)
			if tt.HasText(text("callAskQueue")) || tt.HasText(text("callAskFree")) || tt.HasText(text("callAskLater")) {
				t.Fatal("native form exposed message actions")
			}
			mustClick(t, tt, n.question.Options[0].Label)
			tt.Advance(time.Hour)
			if tt.HasText(text("callAskQueue")) || !tt.HasText(header(n.Summary, "callAskWait")) {
				t.Fatal("waiting for native input incorrectly advanced the turn")
			}
			first, ok := tt.AccessByRole(ui.RoleRadio, n.question.Options[0].Label)
			last, found := tt.AccessByRole(ui.RoleRadio, n.question.Options[2].Label)
			send, active := tt.AccessByRole(ui.RoleButton, text("callAskSend"))
			head, _ := tt.AccessByRole(ui.RoleDisclosure, header(n.Summary, "callAskWait"))
			if !ok || !found || !active || (first.Bounds.Y == last.Bounds.Y) != (tc.width == 780) || send.Bounds.X+send.Bounds.W > head.Bounds.X+head.Bounds.W-10 {
				t.Fatalf("unexpected choice or action layout: first %v last %v send %v header %v", first.Bounds, last.Bounds, send.Bounds, head.Bounds)
			}
			shot(t, tt, "question-native-"+tc.locale)
			click("callAskSend")
			mustClick(t, tt, header(n.Summary+" · "+n.question.Options[0].Label, "callAskOriginal"))
			if !tt.HasText(text("callAskNativeReceipt")) || !tt.HasText(header(m.Summary+" · "+m.question.Options[0].Label, "callAskNext")) {
				t.Fatal("answer altered the other question")
			}
			shot(t, tt, "question-answered-"+tc.locale)
		})
	}
}

func TestToolCallQuestionRequiresIndependentTurnForQueuing(t *testing.T) {
	m := inventoryMaterials["callHeadAsk"]
	q := *m.question
	if got := q.independentTurnDuration(); got != 7917*time.Millisecond {
		t.Fatalf("recorded turn ended after %v", got)
	}
	for _, tc := range []struct {
		name   string
		change func(*recordedQuestion)
	}{
		{"explicitly blocked", func(q *recordedQuestion) { q.IsBlocking = true }},
		{"waiting on original request", func(q *recordedQuestion) { q.ResponseCapability = "live" }},
		{"unknown turn end", func(q *recordedQuestion) { q.AskingTurnCompletedAt = time.Time{} }},
		{"answer preceded turn end", func(q *recordedQuestion) { q.AnswerReceivedAt = q.AskedAt }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := m
			source := q
			tc.change(&source)
			record.question = &source
			r := questionReplay{open: true}
			tt := ui.NewTester(func(c *ui.Context) { r.render(c, 80, &record) }, 780, 480)
			tt.SetLocale("en")
			mustClick(t, tt, "Replay question")
			mustClick(t, tt, source.Options[0].Label)
			if source.independentTurnDuration() != 0 || tt.HasText("Send next turn") || tt.HasText("Answer later") {
				t.Fatal("pending question exposed a deferred route")
			}
			r.submit(&source, true, tt.Now())
			tt.Advance(time.Minute)
			if r.phase != questionPending || !r.open || r.submitted != "" {
				t.Fatal("guard accepted a deferred submit or synthesized a turn end")
			}
			mustClick(t, tt, "Reply")
			if r.phase != questionDelivered || r.submitted != source.Options[0].Label {
				t.Fatal("could not answer in place")
			}
		})
	}
}
