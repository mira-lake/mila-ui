package gallery

import "github.com/egoist/mygo/ui"

// The narrative is a reading contract. The overview owns the current
// recordings and exercises; this page only describes a future streamed turn.
var toolCallNarrative = [...]struct{ title, body string }{
	{"callStoryOpening", "callStoryOpeningBody"},
	{"callStoryActivity", "callStoryActivityBody"},
	{"callStoryDecision", "callStoryDecisionBody"},
	{"callStoryClose", "callStoryCloseBody"},
}

func renderToolCallStory(c *ui.Context) {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(660).Gap(18).Children(func() {
		ui.Text(c, text("callStoryScenario")).FontSize(15).LineHeight(1.6)
		for _, part := range toolCallNarrative {
			ui.Column(c.Key(part.title)).FillWidth().MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, text(part.title)).FontSize(14).FontWeight(600)
				ui.Text(c, text(part.body)).FontSize(14).LineHeight(1.55).TextColor(c.Theme().TextMuted)
			})
		}
	})
}
