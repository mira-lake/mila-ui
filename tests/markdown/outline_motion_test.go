package markdown_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestHeadingScrollMotion(t *testing.T) {
	for _, mode := range []string{"smooth", "reduced", "reader reduced", "instant", "reduce during glide", "instant during glide"} {
		t.Run(mode, func(t *testing.T) {
			var state markdown.State
			var dest markdown.Heading
			source := "# Start\n\n" + strings.Repeat("Body.\n\n", 35) +
				"## Destination\n\n" + strings.Repeat("Tail.\n\n", 12)
			const offset = 12
			instant := mode == "instant"
			startSmooth := !instant && mode != "reduced" && mode != "reader reduced"
			tt := ui.NewTesterWith(func(c *ui.Context) {
				if instant {
					c.DisableAnimations()
				}
				ui.Button(c, "Jump").OnClick(func() {
					scroll := &state.Scroll
					// A measured horizontal range must also survive a vertical jump.
					scroll.MaxX = 24
					handle, maxX, maxY := scroll.Handle, scroll.MaxX, scroll.MaxY
					// Replace an earlier request before TrackScroll sees the new target.
					scroll.ScrollTo(0, 1, ui.Smooth)
					if !state.ScrollToHeading(c, dest.ID, offset) {
						t.Fatal("measured heading was rejected")
					}
					if scroll.Scrolling() != startSmooth || scroll.Handle != handle || scroll.MaxX != maxX || scroll.MaxY != maxY {
						t.Fatalf("jump: scrolling=%v range=(%g,%g), want (%g,%g)", scroll.Scrolling(), scroll.MaxX, scroll.MaxY, maxX, maxY)
					}
					if !startSmooth && (scroll.Y != dest.Position-offset || state.NavigationHeading() != dest.ID) {
						t.Fatalf("immediate jump: y=%g target=%g heading=%q", scroll.Y, dest.Position-offset, state.NavigationHeading())
					}
				})
				markdown.MarkdownReader(c, &state, source, markdown.MarkdownReaderOptions{Height: 180, TrackHeadings: true, ReduceMotion: mode == "reader reduced"})
				if headings := state.Headings(c); len(headings) == 2 {
					dest = headings[1]
				}
			}, 440, 290, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode == "reduced"}})
			tt.Frame()
			if dest.ID == "" || dest.Position <= offset || dest.Position >= state.Scroll.MaxY {
				t.Fatalf("unreachable target: %+v maxY=%g", dest, state.Scroll.MaxY)
			}
			if err := tt.Click("Jump"); err != nil {
				t.Fatal(err)
			}
			want := dest.Position - offset
			if startSmooth {
				tt.Advance(50 * time.Millisecond)
				if !state.Scroll.Scrolling() || state.Scroll.Y <= 0 || state.Scroll.Y >= want {
					t.Fatalf("expected intermediate scroll: y=%g target=%g", state.Scroll.Y, want)
				}
			}
			handle, maxX, maxY := state.Scroll.Handle, state.Scroll.MaxX, state.Scroll.MaxY
			switch mode {
			case "reduce during glide":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "instant during glide":
				instant = true
				tt.Frame()
			}
			if state.Scroll.Handle != handle || state.Scroll.MaxX != maxX || state.Scroll.MaxY != maxY {
				t.Fatal("motion change replaced the viewport or its range")
			}
			if mode != "smooth" && (state.Scroll.Scrolling() || state.Scroll.Y != want) {
				t.Fatalf("motion change kept a glide: y=%g target=%g", state.Scroll.Y, want)
			}
			tt.Advance(2 * time.Second)
			if state.Scroll.Y != want || state.NavigationHeading() != dest.ID || state.Scroll.Scrolling() || tt.FramePending() {
				t.Fatalf("settled jump: y=%g target=%g active=%q", state.Scroll.Y, want, state.NavigationHeading())
			}
		})
	}
}
