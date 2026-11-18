package gallery

import (
	"testing"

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
			click("callAskAdvance")
			mustClick(t, tt, header(queuedSummary, "callAskNext"))
			for _, idle := range []bool{false, true} {
				click("callAskReplay")
				mustClick(t, tt, m.question.Options[0].Label)
				if idle {
					click("callAskLater")
					mustClick(t, tt, header(m.Summary, "callAskParked"))
					click("callAskEndTurn")
					click("callAskResume")
					if !tt.HasText(text("callAskIdleHint")) {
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
			click("callAskReplay")
			checkSend(true)
			if tt.HasText(text("callAskQueue")) || tt.HasText(text("callAskFree")) || tt.HasText(text("callAskLater")) {
				t.Fatal("native form exposed message actions")
			}
			mustClick(t, tt, n.question.Options[0].Label)
			shot(t, tt, "question-native-"+tc.locale)
			click("callAskSend")
			mustClick(t, tt, header(n.Summary+" · "+n.question.Options[0].Label, "callAskOriginal"))
			if !tt.HasText(text("callAskNativeReceipt")) || !tt.HasText(header(m.Summary+" · "+m.question.Options[0].Label, "callAskNext")) {
				t.Fatal("answer altered the other question")
			}
		})
	}
}
