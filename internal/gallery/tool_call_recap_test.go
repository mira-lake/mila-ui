package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRecapOpensCompleteNativeReceiptOnce(t *testing.T) {
	m := inventoryMaterials["callHeadRecap"]
	for _, tc := range []struct {
		locale  string
		reduced bool
	}{{"en", false}, {"zh-Hans", true}} {
		t.Run(tc.locale, func(t *testing.T) {
			var r recapReplay
			tt := ui.NewTesterWith(func(c *ui.Context) { r.render(c, 92, m, nil, toolReplayFrame{c.Now(), !c.WindowHidden()}) }, 360, 460,
				ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduced}})
			tt.SetLocale(tc.locale)
			text := func(key string) string { return galleryText(tc.locale, key) }
			label := "/recap " + m.recap.Summary + " " + text("callDone") + " 4.3 s"
			header, ok := tt.AccessByRole(ui.RoleDisclosure, label)
			if !ok || !header.Expanded || !tt.HasText(m.recap.Next) {
				t.Fatal("saved recap should open with the full native result")
			}
			mustClick(t, tt, text("callRecapReplay"))
			if !tt.HasText(text("callRecapGenerating")) || tt.HasText(m.recap.Next) {
				t.Fatal("generating recap displayed stale content")
			}
			tt.Advance(4 * time.Second)
			if r.reading.Expanded || tt.HasText(m.recap.Next) {
				t.Fatal("result appeared before the recorded completion")
			}
			tt.Advance(400 * time.Millisecond)
			if !r.reading.Expanded || !tt.HasText(m.recap.Next) {
				t.Fatal("completion did not disclose the result")
			}
			mustClick(t, tt, label)
			tt.Frame()
			if r.reading.Expanded || tt.HasText(text("callRecapReplay")) || tt.HasText(m.recap.Next) {
				t.Fatal("the recap body should stay folded until the reader reopens it")
			}
			mustClick(t, tt, label)
			if !r.reading.Expanded || !tt.HasText(text("callRecapNext")) || !tt.HasText(m.recap.Next) ||
				!tt.HasText(text("callRecapReplay")) {
				t.Fatal("reopening should show the whole recap in one detail")
			}
			tt.Advance(220 * time.Millisecond)
			shot(t, tt, "recap-receipt-"+tc.locale)
		})
	}
}

func TestRecapRequiresAResultAndTreatsNextAsOptional(t *testing.T) {
	m := inventoryMaterials["callHeadRecap"]
	m.Status = "running"
	var r recapReplay
	tt := ui.NewTester(func(c *ui.Context) { r.render(c, 92, m, nil, toolReplayFrame{c.Now(), !c.WindowHidden()}) }, 320, 320)
	for _, phase := range []string{"starting", "running", "interrupted", "failed", "unknown"} {
		m.Status = phase
		tt.Frame()
		if r.reading.Expanded || tt.HasText(m.recap.Next) {
			t.Fatalf("%s exposed a stale result", phase)
		}
	}
	m.Status, m.recap = "completed", nil
	tt.Frame()
	if r.reading.Expanded {
		t.Fatal("empty completion consumed the disclosure")
	}
	m.recap = &recapResult{Summary: "A full recap\nwith a second paragraph."}
	tt.Frame()
	if !r.reading.Expanded || !tt.HasText(m.recap.Summary) || tt.HasText("Next") {
		t.Fatal("late receipt without Next should show the entire summary alone")
	}
}
