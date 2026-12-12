package gallery

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallQuestionSeries(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		locale string
		width  int
	}{{"en", 360}, {"zh-Hans", 780}} {
		t.Run(tc.locale, func(t *testing.T) {
			var d toolCallDemo
			var attempts int
			var received map[string]questionAnswer
			d.questionSeries.send = func(answers map[string]questionAnswer, queue bool) error {
				if queue {
					t.Fatal("blocking request used cross-turn delivery")
				}
				attempts++
				if attempts == 1 {
					return errors.New("request rejected")
				}
				received = answers
				return nil
			}
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				palette := theme.Theme(tc.width > 360)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background)).Children(func() { d.render() })
			}, float32(tc.width), 1550)
			tt.SetLocale(tc.locale)
			text := func(key string) string { return galleryText(tc.locale, key) }
			m := releaseQuestionMaterial(tc.locale)
			name := m.Summary
			progress := func(answered int) string {
				return galleryText(tc.locale, "callAskProgress", map[string]any{"answered": answered, "total": 3})
			}
			step := func(number int) string {
				return galleryText(tc.locale, "callAskStep", map[string]any{"step": number, "total": 3})
			}
			click := func(key string) { t.Helper(); mustClick(t, tt, text(key)) }
			check := func(role ui.AccessRole, key string, checked, disabled bool) {
				t.Helper()
				el, ok := tt.AccessByRole(role, text(key))
				if !ok || el.Checked != checked || el.Disabled != disabled {
					t.Fatalf("%s: checked=%v disabled=%v found=%v", key, el.Checked, el.Disabled, ok)
				}
			}
			checkStep := func(number, answered int) {
				t.Helper()
				el, ok := tt.AccessByRole(ui.RoleDisclosure, name+" "+step(number)+" · "+progress(answered)+" "+text("callAskWait"))
				if !ok || !el.Expanded || !tt.HasText(m.question.prompts[number-1].text) {
					t.Fatalf("step %d and progress %d missing from the expanded card", number, answered)
				}
				for i, question := range m.question.prompts {
					if i != number-1 && tt.HasText(question.text) {
						t.Fatalf("another prompt appeared while answering step %d", number)
					}
				}
			}
			click("callFamilySemantic")
			mustClick(t, tt, name+" "+step(1)+" · "+progress(0)+" "+text("callAskWait"))
			checkStep(1, 0)
			check(ui.RoleButton, "callAskNextStep", false, true)
			click("callAskSeriesCustomers")
			checkStep(1, 1)
			click("callAskNextStep")

			checkStep(2, 1)
			check(ui.RoleButton, "callAskNextStep", false, true)
			click("callAskSeriesFeatures")
			click("callAskSeriesFixes")
			click("callAskSeriesFixes")
			click("callAskSeriesUpgrade")
			check(ui.RoleCheckBox, "callAskSeriesFeatures", true, false)
			check(ui.RoleCheckBox, "callAskSeriesFixes", false, false)
			check(ui.RoleCheckBox, "callAskSeriesUpgrade", true, false)
			checkStep(2, 2)
			tt.Advance(220 * time.Millisecond)
			shot(t, tt, "questions-multiselect-"+tc.locale)

			click("callAskPrevious")
			checkStep(1, 2)
			check(ui.RoleRadio, "callAskSeriesCustomers", true, false)
			click("callAskNextStep")
			check(ui.RoleCheckBox, "callAskSeriesFeatures", true, false)
			check(ui.RoleCheckBox, "callAskSeriesUpgrade", true, false)
			click("callAskNextStep")
			checkStep(3, 2)
			check(ui.RoleButton, "callAskSubmit", false, true)
			click("callAskDraft")
			tt.Type("  ")
			check(ui.RoleButton, "callAskSubmit", false, true)
			const written = "  Keep the old settings.\nCheck the migration notes."
			tt.Type("Keep the old settings.\nCheck the migration notes.")
			checkStep(3, 3)
			click("callAskPrevious")
			click("callAskNextStep")
			field, ok := tt.AccessByRole(ui.RoleTextField, text("callAskDraft"))
			if !ok || field.Value != written || field.ReadOnly || attempts != 0 {
				t.Fatalf("free text did not survive navigation: value=%q attempts=%d", field.Value, attempts)
			}
			click("callAskSubmit")
			if attempts != 1 || !d.questionSeries.open.Peek() || d.questionSeries.submitted != nil ||
				!tt.HasText(text("callAskSendFailedHint")) {
				t.Fatal("rejection did not retain open drafts and retry")
			}
			field, ok = tt.AccessByRole(ui.RoleTextField, text("callAskDraft"))
			if !ok || field.Value != written || field.ReadOnly {
				t.Fatal("rejection lost the editable draft")
			}
			click("callAskRetry")
			header := name + " " + progress(3)
			el, ok := tt.AccessByRole(ui.RoleDisclosure, header)
			if !ok || el.Expanded || attempts != 2 || tt.HasText(m.question.prompts[0].text) {
				t.Fatal("accepted request did not fold immediately into its progress summary")
			}
			want := map[string]questionAnswer{
				"audience": {options: []string{"customers"}},
				"sections": {options: []string{"features", "upgrade"}},
				"note":     {writeIn: written},
			}
			if !reflect.DeepEqual(received, want) || !reflect.DeepEqual(d.questionSeries.submitted, want) {
				t.Fatalf("submission lost per-prompt answers: %#v", received)
			}
			received["sections"].options[0] = "modified-by-host"
			tt.Advance(220 * time.Millisecond)
			shot(t, tt, "questions-submitted-"+tc.locale)
			mustClick(t, tt, header)
			var y float32
			for _, p := range m.question.prompts {
				bounds, ok := tt.Find(p.text)
				if !ok || bounds.Y <= y {
					t.Fatalf("submitted prompt missing or out of order: %q", p.text)
				}
				y = bounds.Y
			}
			check(ui.RoleRadio, "callAskSeriesCustomers", true, true)
			for _, key := range []string{"callAskSeriesFeatures", "callAskSeriesUpgrade", "callAskSeriesFeaturesDetail", "callAskSeriesUpgradeDetail"} {
				if !tt.HasText(text(key)) {
					t.Fatalf("submitted option or explanation %s was lost", key)
				}
			}
			field, ok = tt.AccessByRole(ui.RoleTextField, text("callAnswerLabel"))
			if !ok || field.Value != written || !field.ReadOnly || tt.HasText(text("callAskSeriesFixes")) ||
				tt.HasText(text("callAskNextStep")) || tt.HasText(text("callAskSubmit")) {
				t.Fatal("review is missing exact read-only answers or offers editing")
			}
			tt.Advance(220 * time.Millisecond)
			shot(t, tt, "questions-review-"+tc.locale)
			tt.Frame()
			if !d.questionSeries.open.Peek() || attempts != 2 {
				t.Fatal("a rebuild changed the review or submitted it again")
			}
			click("callFamilyNative")
			if _, ok := tt.AccessByRole(ui.RoleDisclosure, header); ok {
				t.Fatal("switching categories left the question mounted")
			}
			click("callFamilySemantic")
			el, ok = tt.AccessByRole(ui.RoleDisclosure, header)
			if !ok || !el.Expanded || attempts != 2 || !reflect.DeepEqual(d.questionSeries.submitted, want) {
				t.Fatal("returning to the question changed its receipt or submitted it again")
			}
			check(ui.RoleRadio, "callAskSeriesCustomers", true, true)
			field, ok = tt.AccessByRole(ui.RoleTextField, text("callAnswerLabel"))
			if !ok || !field.ReadOnly || field.Value != written || !tt.HasText(text("callAskSeriesFeatures")) ||
				!tt.HasText(text("callAskSeriesUpgrade")) || tt.HasText(text("callAskSeriesFixes")) || tt.HasText(text("callAskSubmit")) {
				t.Fatal("remounted review lost selected options or the exact read-only text")
			}
		})
	}
}

func TestToolCallSingleMultiSelect(t *testing.T) {
	for _, writeIn := range []bool{false, true} {
		m := inventoryMaterial{
			Event: "single-multiple", Summary: "Review scope",
			question: &recordedQuestion{
				QuestionID: "scope", Question: "Which checks?", ResponseCapability: "live",
				MultiSelect: true, AllowCustomAnswer: &writeIn,
				Options: []questionOption{
					{ID: "rendering", Label: "Rendering"},
					{ID: "keyboard", Label: "Keyboard"},
					{ID: "clipboard", Label: "Clipboard"},
				},
			},
		}
		r := questionReplay{open: ui.NewSignal(true), phase: questionPending}
		tt := newGalleryTester(t, func() { r.render(84, &m, nil, new(toolReplayClock).toolFrame(true)) }, 450, 580)
		tt.SetLocale("en")
		mustClick(t, tt, "Rendering")
		mustClick(t, tt, "Keyboard")
		mustClick(t, tt, "Keyboard")
		mustClick(t, tt, "Clipboard")
		exact := ""
		if writeIn {
			exact = "  Check reduced motion"
			mustClick(t, tt, "Write your answer")
			tt.Type(exact)
		}
		mustClick(t, tt, "Reply")
		want := questionAnswer{options: []string{"rendering", "clipboard"}, writeIn: exact}
		if r.open.Peek() || !reflect.DeepEqual(r.submitted["scope"], want) {
			t.Fatalf("single multi-select lost distinct answers: %+v", r.submitted)
		}
	}
}

func TestToolCallQueuedQuestionWaitsForHostReceipt(t *testing.T) {
	m := inventoryMaterials["callHeadAsk"]
	p := m.question.steps()[0]
	var now time.Time
	var sent []bool
	r := questionReplay{open: ui.NewSignal(true), phase: questionPending, send: func(_ map[string]questionAnswer, queue bool) error {
		sent = append(sent, queue)
		return nil
	}}
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		now = c.Now()
		r.render(84, &m, nil, new(toolReplayClock).toolFrame(true))
	}, 500, 420)
	tt.SetLocale("en")
	r.turnEndsAt = now.Add(8 * time.Second)
	r.publish()
	tt.Frame()
	mustClick(t, tt, galleryText("en", "callAskFree"))
	mustClick(t, tt, galleryText("en", "callAskDraft"))
	const discarded = "An alternative draft"
	tt.Type(discarded)
	mustClick(t, tt, m.question.Options[0].Label)
	mustClick(t, tt, "Send next turn")
	tt.Advance(time.Minute)
	if r.phase != questionQueued || r.open.Peek() || r.receipt != "" {
		t.Fatal("a host-backed queue was marked delivered by the gallery clock")
	}
	r.receiveQueued(errors.New("delivery rejected"))
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleRadio, m.question.Options[0].Label)
	if r.phase != questionPending || !r.open.Peek() || !ok || !row.Checked || row.Disabled || r.submitted != nil {
		t.Fatal("delivery failure did not reopen the editable draft")
	}
	if draft := r.drafts[p.id]; draft == nil || draft.text.Peek() != discarded {
		t.Fatal("delivery failure lost the alternative draft")
	}
	mustClick(t, tt, "Retry reply")
	if !reflect.DeepEqual(sent, []bool{true, false}) || r.phase != questionDelivered ||
		r.open.Peek() || !reflect.DeepEqual(r.submitted[p.id].options, []string{p.optionID(0)}) {
		t.Fatal("retry did not submit the preserved draft in the current host state")
	}
	if r.drafts != nil || r.submitted[p.id].writeIn != "" {
		t.Fatal("accepted reply retained the abandoned write-in")
	}
}

func TestToolCallQueuedQuestionMarkerUntilDelivery(t *testing.T) {
	m := inventoryMaterials["callHeadAsk"]
	r := questionReplay{open: ui.NewSignal(true), phase: questionPending, send: func(_ map[string]questionAnswer, queue bool) error {
		if !queue {
			t.Fatal("expected a queued reply")
		}
		return nil
	}}
	var now time.Time
	tt := newGalleryTester(t, func() {
		now = ui.Current().Now()
		r.render(84, &m, nil, new(toolReplayClock).toolFrame(true))
	}, 640, 480)
	tt.SetLocale("en")
	r.turnEndsAt = now.Add(8 * time.Second)
	r.publish()
	tt.Frame()
	answer := m.question.Options[0].Label
	mustClick(t, tt, answer)
	mustClick(t, tt, "Send next turn")
	tt.Advance(time.Second)
	marker := func(status string) []byte {
		t.Helper()
		header := galleryText("en", "callHeadAskName") + " " + answer + " · " + m.Summary + " " + galleryText("en", status)
		node, ok := tt.AccessByRole(ui.RoleDisclosure, header)
		if !ok || node.Expanded {
			t.Fatalf("missing folded header %q", header)
		}
		// Sample only the activity slot, before the disclosure chevron.
		x := int(node.Bounds.X+node.Bounds.W) - 8 - 13 - 6 - 16
		y := int(node.Bounds.Y + (node.Bounds.H-16)/2)
		pixels := galleryRegionPixels(tt, x, y, x+16, y+16)
		if len(pixels) != 16*16*4 {
			t.Fatal("activity slot was clipped")
		}
		return pixels
	}
	before := marker("callAskQueued")
	tt.Advance(120 * time.Millisecond)
	if r.phase != questionQueued || !r.deliveryAt.IsZero() || bytes.Equal(before, marker("callAskQueued")) {
		t.Fatal("the pending host reply did not animate the activity marker")
	}
	r.receiveQueued(nil)
	tt.Advance(time.Second)
	after := marker("callAskNext")
	tt.Advance(120 * time.Millisecond)
	if r.phase != questionDelivered || !bytes.Equal(after, marker("callAskNext")) || tt.Timers() != 0 {
		t.Fatal("delivered reply did not settle")
	}
	if r.drafts != nil || len(r.submitted) != 1 {
		t.Fatal("host delivery should retain only the submitted answer")
	}
}

func TestToolCallReplyDoesNotOverwriteReplacement(t *testing.T) {
	m := inventoryMaterials["callHeadAsk"]
	var clock toolReplayClock
	r := questionReplay{open: ui.NewSignal(true), phase: questionPending}
	r.send = func(_ map[string]questionAnswer, _ bool) error {
		// The host settles the prompt synchronously while handling the reply.
		r.reset(questionSkipped)
		return nil
	}
	tt := newGalleryTester(t, func() { r.render(84, &m, nil, clock.toolFrame(true)) }, 520, 540)
	tt.SetLocale("en")
	mustClick(t, tt, m.question.Options[0].Label)
	mustClick(t, tt, "Reply")
	if !r.open.Peek() || r.phase != questionSkipped || r.submitted != nil || !tt.HasText(galleryText("en", "callAskSkippedHint")) {
		t.Fatal("a retired reply replaced the host receipt")
	}
}
