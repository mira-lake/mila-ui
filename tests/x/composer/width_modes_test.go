package composer_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerMultiWidthLayoutAndCompletionCap(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	if _, ok := files.AddPNGBytes("spec.png", tinyTestPNG(t)); !ok {
		t.Fatal("failed to attach test file")
	}
	for i := 0; i < 4; i++ {
		state.EnqueueBlock("queued item for width check", nil, nil)
	}

	maxWidth := ui.NewSignal(float32(680))
	placement := composer.OrchestrationInsideCardTop
	var cardBounds ui.Rect
	items := []composer.CompletionItem{
		{ID: "a", Trigger: composer.TriggerMention, Category: "file", Label: "ui/composer/composer.go", ShortToken: "ui/composer/composer.go"},
		{ID: "b", Trigger: composer.TriggerMention, Category: "file", Label: "ui/composer/completion.go", ShortToken: "ui/composer/completion.go"},
	}

	view := func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			root := composer.Composer(state, composer.Options{
				Status: statusVal(composer.StatusStreaming),
				Attachments: composer.AttachmentOptions{
					Enabled: prop.True,
					Files:   files,
				},
				Orchestration: composer.OrchestrationOptions{
					Enabled:   true,
					Placement: placement,
				},
				Completion: composer.CompletionOptions{
					Items: itemsVal(items),
				},
			}).Style(s.Dynamic(func() s.Attr {
				if w := maxWidth.Get(); w > 0 {
					return s.MaxWidth(w)
				}
				return s.MaxWidth(s.Percent(100))
			}))
			ui.Watch(root.Size().Get, func(_, _ ui.Size) { cardBounds = root.Bounds() })
		})
	}

	// 1. Narrow container: controls and editor must fit without clipping.
	narrow := testkit.NewDeferred(t, view, 360, 520)
	narrow.SetLocale("en")
	narrow.Frame()
	if ed, ok := narrow.AccessNamed("Message composer"); !ok || ed.Bounds.W <= 0 || ed.Bounds.X+ed.Bounds.W > 360 {
		t.Fatalf("narrow editor clipped: ok=%v bounds=%+v", ok, ed.Bounds)
	}
	if send, ok := narrow.AccessByRole(ui.RoleButton, "Queue message"); !ok || send.Bounds.X+send.Bounds.W > 360 {
		t.Fatalf("narrow primary button clipped: ok=%v bounds=%+v", ok, send.Bounds)
	}
	if cardBounds.W <= 0 || cardBounds.X+cardBounds.W > 360 {
		t.Fatalf("narrow card clipped: bounds=%+v", cardBounds)
	}

	// 2. Wide window switching Regular (680) -> Expanded (960) -> Ultrawide (0) -> Regular (680).
	tt := testkit.NewDeferred(t, view, 1600, 720)
	tt.SetLocale("en")
	tt.Frame()

	// Seed draft and open completion popup in Regular (680 DIP).
	click(t, tt, "Message composer")
	tt.Type("Keep draft @comp")
	tt.Frame()

	regularCard := cardBounds
	if math.Abs(float64(regularCard.W-680)) > 2 {
		t.Fatalf("regular composer width = %.1f, want ~680", regularCard.W)
	}
	popup, ok := tt.AccessNamed("Completion suggestions")
	if !ok {
		t.Fatal("completion popup did not open in regular width")
	}
	if math.Abs(float64(popup.Bounds.W-regularCard.W)) > 2 {
		t.Fatalf("regular completion popup width = %.1f, want flush with card %.1f", popup.Bounds.W, regularCard.W)
	}

	// Switch to Expanded (960 DIP): draft, focus, files, and queue remain intact; popup stays flush.
	maxWidth.Set(960)
	tt.Frame()
	tt.Frame()
	expandedCard := cardBounds
	if math.Abs(float64(expandedCard.W-960)) > 2 {
		t.Fatalf("expanded composer width = %.1f, want ~960", expandedCard.W)
	}
	if state.Text != "Keep draft @comp" || !tt.Focused("Message composer") || files.Len() != 1 || state.OrchestrationTurnCount() != 4 {
		t.Fatalf("state lost across regular->expanded switch: text=%q focused=%v files=%d turns=%d",
			state.Text, tt.Focused("Message composer"), files.Len(), state.OrchestrationTurnCount())
	}
	popup, ok = tt.AccessNamed("Completion suggestions")
	if !ok {
		t.Fatal("completion popup closed across regular->expanded switch")
	}
	if math.Abs(float64(popup.Bounds.W-expandedCard.W)) > 2 {
		t.Fatalf("expanded completion popup width = %.1f, want flush with card %.1f", popup.Bounds.W, expandedCard.W)
	}

	// Ultrawide unconstrained host (MaxWidth=0 at 1600 DIP): completion popup caps at 960 DIP.
	maxWidth.Set(0)
	tt.Frame()
	tt.Frame()
	ultrawideCard := cardBounds
	if ultrawideCard.W < 1400 {
		t.Fatalf("ultrawide card width = %.1f, want >1400", ultrawideCard.W)
	}
	popup, ok = tt.AccessNamed("Completion suggestions")
	if !ok {
		t.Fatal("completion popup missing in ultrawide container")
	}
	if popup.Bounds.W > 962 || popup.Bounds.W < 950 {
		t.Fatalf("ultrawide completion popup width = %.1f, want capped at ~960", popup.Bounds.W)
	}
	if math.Abs(float64(popup.Bounds.X-ultrawideCard.X)) > 2 {
		t.Fatalf("ultrawide completion popup X = %.1f, want aligned with card X = %.1f", popup.Bounds.X, ultrawideCard.X)
	}

	// Switch back to Regular (680 DIP): shrinks cleanly while keeping all draft state.
	maxWidth.Set(680)
	tt.Frame()
	tt.Frame()
	backCard := cardBounds
	if math.Abs(float64(backCard.W-680)) > 2 {
		t.Fatalf("returned regular composer width = %.1f, want ~680", backCard.W)
	}
	if state.Text != "Keep draft @comp" || files.Len() != 1 || state.OrchestrationTurnCount() != 4 {
		t.Fatalf("state lost returning to regular width: text=%q files=%d turns=%d",
			state.Text, files.Len(), state.OrchestrationTurnCount())
	}
}
