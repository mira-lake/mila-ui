package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestSplitEventsAndIdentity(t *testing.T) {
	for _, dark := range []bool{true, false} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			s := New()
			s.Page = 12
			s.Dark = dark
			var anchor, caret int
			tt := ui.NewTester(func(c *ui.Context) { s.View(c); anchor, caret = c.Resolve(s.Split.Docs[1].Editor).TextAnchorCaret() }, 1280, 900)
			// This regression names the SDK's stock splitter in English;
			// gallery catalogs now also register native Chinese translations.
			tt.SetLocale("en")
			check := func() {
				t.Helper()
				tt.Frame()
				if s.Split.Width <= 0 {
					t.Fatal("lost user width")
				}
			}
			r, ok := tt.Find("Divider")
			if !ok {
				t.Fatal("no native divider")
			}
			old := s.Split.Width
			tt.Press(r.X, r.Y+150)
			tt.Move(r.X-60, r.Y+150)
			tt.Release(r.X-60, r.Y+150)
			if s.Split.Width != old+60 {
				t.Fatalf("drag %v -> %v", old, s.Split.Width)
			}
			shot(t, tt, fmt.Sprintf("split-%v-wide-drag", dark))
			// Leave pointer focus first, then reach the actual divider with Tab.
			tt.Key(0, ui.KeyTab)
			for i := 0; i < len(pageNames)+20 && !tt.Focused("Divider"); i++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("Divider") {
				t.Fatal("divider not keyboard reachable")
			}
			before := s.Split.Width
			tt.Key(0, ui.KeyLeft)
			if s.Split.Width != before+10 {
				t.Fatalf("left arrow right pane: %v -> %v", before, s.Split.Width)
			}
			shot(t, tt, fmt.Sprintf("split-%v-wide-keyboard", dark))
			r, _ = tt.Find("Divider")
			tt.Advance(time.Second)
			tt.ClickAt(r.X, r.Y+150)
			tt.ClickAt(r.X, r.Y+150)
			if s.Split.Width != 360 {
				t.Fatalf("double click reset = %v", s.Split.Width)
			}
			r, _ = tt.Find("Divider")
			tt.Advance(time.Second)
			tt.Press(r.X, r.Y+150)
			tt.Move(r.X-50, r.Y+150)
			tt.Release(r.X-50, r.Y+150)
			saved := s.Split.Width
			tt.SetSize(720, 900)
			check()
			if s.Split.Width != saved {
				t.Fatal("compression changed user width")
			}
			tt.SetSize(1280, 900)
			check()
			// Native inputs accept events through the empty native rail panes.
			for _, label := range []string{"主栏本地稿", "说明面板本地稿"} {
				mustClick(t, tt, label)
				tt.Type("abcdef")
				tt.Key(0, ui.KeyLeft)
				tt.Key(0, ui.KeyLeft)
			}
			// Move to nonzero positions with real wheel input, independently on both sides.
			a, _ := tt.Find("主栏本地稿")
			b, _ := tt.Find("说明面板本地稿")
			tt.Scroll(a.X+10, a.Y+120, 0, 180)
			tt.Scroll(b.X+10, b.Y+120, 0, 240)
			check()
			positions := [2]float32{s.Split.Docs[0].Scroll.Y, s.Split.Docs[1].Scroll.Y}
			if positions[0] <= 0 || positions[1] <= 0 {
				t.Fatalf("real scroll failed: %v", positions)
			}
			mustClick(t, tt, "放大面板")
			check()
			shot(t, tt, fmt.Sprintf("split-%v-wide-expanded", dark))
			mustClick(t, tt, "恢复面板")
			check()
			mustClick(t, tt, "关闭面板")
			if !tt.Focused("说明面板") {
				t.Fatal("close did not return focus")
			}
			check()
			mustClick(t, tt, "说明面板")
			check()
			mustClick(t, tt, "记录面板")
			mustClick(t, tt, "记录面板本地稿")
			tt.Type("second")
			mustClick(t, tt, "说明面板")
			tt.SetSize(390, 844)
			check()
			shot(t, tt, fmt.Sprintf("split-%v-narrow-side", dark))
			mustClick(t, tt, "查看主栏")
			check()
			shot(t, tt, fmt.Sprintf("split-%v-narrow-main", dark))
			mustClick(t, tt, "说明面板")
			check()
			tt.SetSize(1280, 900)
			check()
			if s.Split.Width != saved {
				t.Fatalf("width lost %v -> %v", saved, s.Split.Width)
			}
			if s.Split.Docs[0].Scroll.Y != positions[0] || s.Split.Docs[1].Scroll.Y != positions[1] {
				t.Fatalf("scroll lost: %v / %v %v", positions, s.Split.Docs[0].Scroll.Y, s.Split.Docs[1].Scroll.Y)
			}

			// Assert actual visible editor geometry after restoring the saved width.
			rr, ok := tt.Find("说明面板本地稿")
			if !ok || rr.X != 1280-32-saved+18.5 || rr.W != saved-30.5 {
				t.Fatalf("restored editor geometry: %+v", rr)
			}

			shot(t, tt, fmt.Sprintf("split-%v-wide-restored", dark))
			if anchor != 4 || caret != 4 {
				t.Fatalf("retained selection = %d,%d", anchor, caret)
			}
			// Clicking a field would reposition its caret. Tab to it instead and insert
			// at the old caret (after d), proving editor identity rather than string copy.
			for i := 0; i < len(pageNames)+20 && !tt.Focused("说明面板本地稿"); i++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("说明面板本地稿") {
				t.Fatal("editor not reachable")
			}
			tt.Key(0, ui.KeyRight) // native Tab selects all; collapse before typing
			tt.Type("X")
			if s.Split.Docs[1].Draft != "abcdefX" {
				t.Fatalf("caret lost: %q", s.Split.Docs[1].Draft)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if s.Split.Docs[1].Draft != "abcdef" {
				t.Fatalf("undo lost %q", s.Split.Docs[1].Draft)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if s.Split.Docs[1].Draft != "" {
				t.Fatalf("pre-transition undo lost %q", s.Split.Docs[1].Draft)
			}
			if s.Split.Docs[0].Draft != "abcdef" || s.Split.Docs[2].Draft != "second" {
				t.Fatal("document ownership lost")
			}
			// Extreme user drags retain recovery actions outside clipped pane headers.
			r, _ = tt.Find("Divider")
			tt.Press(r.X, r.Y+150)
			tt.Move(1250, r.Y+150)
			tt.Release(1250, r.Y+150)
			if s.Split.Width != 40 {
				t.Fatalf("native lower edge %v", s.Split.Width)
			}
			mustClick(t, tt, "说明面板")
			mustClick(t, tt, "放大面板")
			mustClick(t, tt, "恢复面板")
		})
	}
}
