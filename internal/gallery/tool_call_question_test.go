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
			}, tc.width, 2300)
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
			if r.phase != questionPending || r.submitted != nil {
				t.Fatal("editing submitted an answer")
			}
			click("callAskLater")
			mustClick(t, tt, header(m.Summary, "callAskParked"))
			click("callCardIndex")
			mustClick(t, tt, header(m.headerSummary(tc.locale), "callAskNext"))
			if d.replay["inventory/callHeadAsk"].blocks["out"].Source() != m.Output || tt.HasText(text("callAskResume")) {
				t.Fatal("replay leaked into historical data")
			}
			click("callFamilySemantic")
			click("callAskResume")
			field, ok := tt.AccessByRole(ui.RoleTextField, text("callAskDraft"))
			if !ok || field.Value != "  review before sending" {
				t.Fatalf("lost parked draft %q", field.Value)
			}
			click("callAskQueue")
			queuedSummary := "review before sending · " + m.Summary
			queuedHeader := header(queuedSummary, "callAskQueued")
			if r.open || !tt.HasText(queuedHeader) || r.phase != questionQueued || r.receipt != "" {
				t.Fatal("accepted queue did not collapse to a pending-delivery summary")
			}
			if !tt.FramePending() {
				t.Fatal("queued question card did not keep the default arc spinner running while awaiting next turn")
			}
			shot(t, tt, "question-queue-"+tc.locale)
			mustClick(t, tt, queuedHeader)
			frozen, ok := tt.AccessByRole(ui.RoleTextField, text("callAnswerLabel"))
			if !ok || !frozen.ReadOnly || frozen.Value != "  review before sending" || !tt.HasText(text("callAskQueuedHint")) {
				t.Fatal("queued write-in lost its exact value or delivery hint", frozen)
			}
			if tc.locale == "en" {
				mustClick(t, tt, queuedHeader)
			}
			tt.Advance(r.turnEndsAt.Sub(tt.Now()))
			if r.phase != questionQueued {
				t.Fatal("the turn boundary alone marked the answer as delivered")
			}
			tt.Advance(r.deliveryAt.Sub(tt.Now()) - time.Millisecond)
			if r.phase != questionQueued {
				t.Fatal("answer was delivered before its recorded receipt")
			}
			tt.Advance(time.Millisecond)
			deliveredHeader := header(queuedSummary, "callAskNext")
			if r.phase != questionDelivered || r.open != (tc.locale == "zh-Hans") || !tt.HasText(deliveredHeader) {
				t.Fatal("delivery did not update the same summary and preserve disclosure")
			}
			if !r.open {
				mustClick(t, tt, deliveredHeader)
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
				replied := header(m.question.Options[0].Label+" · "+m.Summary, status)
				_, replyVisible := tt.AccessByRole(ui.RoleButton, text("callAskSend"))
				if !tt.HasText(replied) || r.open || replyVisible {
					t.Fatal("accepted reply did not collapse into its answer summary")
				}
				if !idle {
					mustClick(t, tt, replied)
				}
			}
			mustClick(t, tt, header(n.headerSummary(tc.locale), "callAskOriginal"))
			checkLocked := func(chosen string) {
				t.Helper()
				for _, opt := range n.question.Options {
					row, ok := tt.AccessByRole(ui.RoleRadio, opt.Label)
					if !ok || !row.Disabled || row.Checked != (opt.Label == chosen) || !tt.HasText(opt.Description) {
						t.Fatalf("locked choice %q lost its state or description: %+v", opt.Label, row)
					}
				}
			}
			checkLocked(n.question.Answer)
			shot(t, tt, "question-recorded-"+tc.locale)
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
			mustClick(t, tt, header(n.question.Options[0].Label+" · "+n.Summary, "callAskOriginal"))
			checkLocked(n.question.Options[0].Label)
			lockedRow, _ := tt.AccessByRole(ui.RoleRadio, n.question.Options[2].Label)
			tt.ClickAt(lockedRow.Bounds.X+8, lockedRow.Bounds.Y+8)
			checkLocked(n.question.Options[0].Label)
			if _, offered := tt.AccessByRole(ui.RoleButton, text("callAskSend")); offered {
				t.Fatal("a second submit was offered")
			}
			if !tt.HasText(text("callAskNativeReceipt")) || !tt.HasText(header(m.question.Options[0].Label+" · "+m.Summary, "callAskNext")) {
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
			tt := ui.NewTester(func(c *ui.Context) { r.render(c, 80, &record, nil, toolReplayFrame{c.Now(), !c.WindowHidden()}) }, 780, 480)
			tt.SetLocale("en")
			mustClick(t, tt, "Replay question")
			mustClick(t, tt, source.Options[0].Label)
			if source.independentTurnDuration() != 0 || tt.HasText("Send next turn") || tt.HasText("Answer later") {
				t.Fatal("pending question exposed a deferred route")
			}
			r.submit(&source, true, tt.Now())
			tt.Advance(time.Minute)
			if r.phase != questionPending || !r.open || r.submitted != nil {
				t.Fatal("guard accepted a deferred submit or synthesized a turn end")
			}
			mustClick(t, tt, "Reply")
			if r.phase != questionDelivered || r.submitted[source.steps()[0].id].summary(source.steps()[0]) != source.Options[0].Label {
				t.Fatal("could not answer in place")
			}
		})
	}
}

func TestToolCallQuestionWriteInCapability(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		name  string
		allow *bool
		want  bool
	}{{"unspecified", nil, true}, {"allowed", &yes, true}, {"fixed choices", &no, false}} {
		t.Run(tc.name, func(t *testing.T) {
			record := *inventoryMaterials["callHeadAsk"].Related
			q := *record.question
			q.AllowCustomAnswer = tc.allow
			record.question = &q
			r := questionReplay{phase: questionPending, open: true}
			tt := ui.NewTester(func(c *ui.Context) { r.render(c, 80, &record, nil, toolReplayFrame{c.Now(), !c.WindowHidden()}) }, 640, 600)
			tt.SetLocale("en")
			if tt.HasText("Write my own answer") != tc.want {
				t.Fatal("unexpected write-in availability")
			}
			if !tc.want {
				draft := r.draft(q.steps()[0])
				draft.choice, draft.text = writeInChoice, "unsupported"
				r.submit(&q, false, tt.Now())
				if r.phase != questionPending {
					t.Fatal("fixed-choice request accepted free text")
				}
				return
			}
			mustClick(t, tt, "Write my own answer")
			mustClick(t, tt, galleryText("en", "callAskDraft"))
			tt.Type(q.Options[0].Label)
			mustClick(t, tt, "Reply")
			mustClick(t, tt, "Ask question "+q.Options[0].Label+" · "+record.Summary+" Replied to tool")
			free, ok := tt.AccessByRole(ui.RoleRadio, "Write my own answer")
			field, found := tt.AccessByRole(ui.RoleTextField, galleryText("en", "callAnswerLabel"))
			if !ok || !free.Disabled || !free.Checked || !found || !field.ReadOnly || field.Value != q.Options[0].Label {
				t.Fatal("a written answer matching a suggestion lost its provenance", free, field)
			}
		})
	}
}

func TestToolCallQuestionDecline(t *testing.T) {
	m := inventoryMaterials["callHeadAsk"]
	if m.question.canDecline {
		t.Fatal("message advertised an elicitation response")
	}
	material := m.Related
	q := material.question
	for _, draft := range []string{"", "1"} {
		r := questionReplay{phase: questionPending, open: true}
		if draft != "" {
			r.draft(q.steps()[0]).choice = optionChoice(draft)
		}
		tt := ui.NewTester(func(c *ui.Context) { r.render(c, 80, material, nil, toolReplayFrame{c.Now(), !c.WindowHidden()}) }, 360, 720)
		tt.SetLocale("en")
		mustClick(t, tt, "Skip question")
		if !r.open || r.phase != questionSkipped || r.submitted != nil || !tt.HasText(galleryText("en", "callAskSkippedHint")) {
			t.Fatal("decline did not settle without an answer", r)
		}
		for _, o := range q.Options {
			item, ok := tt.AccessByRole(ui.RoleRadio, o.Label)
			if !ok || !item.Disabled || item.Checked {
				t.Fatalf("choice survived decline: %+v", item)
			}
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Reply"); ok {
			t.Fatal("declined request still accepts replies")
		}
		mustClick(t, tt, "Replay question")
		if r.phase != questionPending || r.draft(q.steps()[0]).choice != "" || q.Answer != "Expanded" {
			t.Fatal("decline affected the original record or next attempt")
		}
	}
}
