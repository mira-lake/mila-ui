package markdown_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderTouchWithWideTable(t *testing.T) {
	const table = "| First column | WWWWWW | Third column | Last column |\n|---|---|---|---|\n| alpha | beta | gamma | delta |"
	const prose = "Ordinary words here"
	src := "Before\n\n" + prose + "\n\n" + table + "\n\n" + strings.Repeat("More text below.\n\n", 40)
	for _, tc := range []struct {
		name, start             string
		delay                   time.Duration
		horizontal              bool
		wantWord, wantSelection string
	}{
		{"tableVertical", "First column", 0, false, "", ""},
		{"tableHorizontal", "First column", 0, true, "", ""},
		{"proseVertical", prose, 0, false, "", ""},
		{"tableSlowVertical", "First column", 200 * time.Millisecond, false, "", ""},
		{"tableSlowHorizontal", "First column", 200 * time.Millisecond, true, "", ""},
		{"holdProse", prose, 600 * time.Millisecond, false, "Ordinary", "Ordinary words"},
		{"holdAcrossTable", prose, 600 * time.Millisecond, true, "Ordinary", "Ordinary words here First column WWWWWW"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdownui.State
			h := testkit.New(t, func() {
				markdownui.Reader(&st, src, markdownui.ReaderOptions{Height: 380, HideHeader: true})
			}, testkit.WithSize(220, 420), testkit.WithReduceMotion(true))
			h.SettleFrames(5)
			first := h.MustFind("First column")
			selected := func() string {
				var words []string
				for _, part := range st.View().SelectedTexts() {
					words = append(words, string([]rune(part.Text)[part.Start:part.End]))
				}
				return strings.Join(words, " ")
			}
			from := h.MustFind(tc.start)
			p := from.Center()
			if tc.wantWord != "" {
				p.X = from.X + 22
			} else if tc.horizontal {
				p.X = from.X + 110
			}
			h.FingerDown(p)
			if tc.delay > 0 {
				h.Advance(tc.delay)
			}
			if tc.wantWord != "" {
				if got := selected(); got != tc.wantWord {
					t.Fatalf("long press selected %q", got)
				}
				p.X = from.X + 108
				if tc.horizontal {
					p = ui.Point{X: 260, Y: first.Center().Y}
				}
				h.FingerMove(p)
			} else {
				for range 4 {
					if tc.horizontal {
						p.X -= 17
					} else {
						p.Y -= 14
					}
					h.FingerMove(p)
				}
				if tc.horizontal {
					left := h.MustFind("First column").X
					p.X += 25
					h.FingerMove(p)
					back := h.MustFind("First column").X
					t.Logf("table x %.1f → %.1f → %.1f", first.X, left, back)
					if left >= first.X || back <= left {
						t.Fatal("table did not pan in both directions")
					}
				}
			}
			h.FingerUp(p)
			h.SettleFrames(3)
			dx, dy := h.MustFind("First column").X-first.X, st.Scroll().Y()
			t.Logf("table dx=%.1f article dy=%.1f selection=%q", dx, dy, selected())
			if selected() != tc.wantSelection {
				t.Errorf("want selection %q", tc.wantSelection)
			}
			switch {
			case tc.wantWord != "" && (dx != 0 || dy != 0):
				t.Error("extending a selection scrolled the reader")
			case tc.horizontal && dy != 0:
				t.Error("horizontal pan moved the article")
			case tc.wantWord == "" && !tc.horizontal && (dy <= 0 || dx != 0):
				t.Error("vertical pan should move only the article")
			}
		})
	}
}
