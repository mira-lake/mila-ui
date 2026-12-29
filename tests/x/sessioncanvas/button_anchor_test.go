package sessioncanvas_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestButtonActivationKeepsReadingAnchor(t *testing.T) {
	var st sessioncanvas.State
	h := ui.NewSignal(float32(1200))
	calls := 0
	tt := panelTester(t, func() {
		opts := sessioncanvas.Options{BodyPaddingTop: 56}
		opts.Companion.Cards = []sessioncanvas.CompanionCard{
			{
				ID: "info", Title: "Info",
				Render: func() { ui.Text("Info") },
			},
		}
		sessioncanvas.ListCanvas(
			&st,
			[]int{0, 1, 2, 3, 4, 5, 6},
			func(n int) int { return n },
			func(n int) {
				switch n {
				case 1:
					ui.Text("Previous").Style(s.Height(h.Get))
				case 2:
					ui.Button("Expand").OnClick(func() {
						calls++
						h.Set(2000)
					})
				default:
					ui.Textf("Row %d", n).Style(s.Height(200))
				}
			},
			opts,
		)
	}, 1000, 640)
	tt.Frame()
	if !st.ScrollToRow(2) {
		t.Fatal("jump failed")
	}
	for range 4 {
		tt.Frame()
	}
	if err := tt.Focus("Expand"); err != nil {
		t.Fatal(err)
	}
	before, ok := tt.Find("Expand")
	if !ok || before.Y != 56 {
		t.Fatal("initial placement", before)
	}
	tt.Key(0, ui.KeySpace)
	for range 4 {
		tt.Frame()
	}
	after, ok := tt.Find("Expand")
	if calls != 1 || !ok || after.Y != before.Y {
		t.Fatalf("calls=%d found=%t y=%v -> %v focused=%t",
			calls, ok, before.Y, after.Y, tt.Focused("Expand"))
	}
}

func TestRowButtonPageCancelsPendingJump(t *testing.T) {
	for _, mode := range []string{"row", "latest"} {
		t.Run(mode, func(t *testing.T) {
			var st sessioncanvas.State
			items := make([]int, 100)
			for i := range items {
				items[i] = i
			}
			tt := panelTester(t, func() {
				sessioncanvas.ListCanvas(&st, items, func(n int) int { return n }, func(n int) {
					if n == 1 {
						ui.Button("Expand")
					} else {
						ui.Textf("Row %d", n).Style(s.Height(200))
					}
				}, sessioncanvas.Options{})
			}, 800, 600)
			tt.Frame()
			if err := tt.Focus("Expand"); err != nil {
				t.Fatal(err)
			}
			if mode == "latest" {
				st.FollowLatest()
			} else if !st.ScrollToRow(75) {
				t.Fatal("jump failed")
			}
			tt.Key(0, ui.KeyPageDown)
			for range 4 {
				tt.Frame()
			}
			if y := st.Scroll.Y(); y <= 0 || y > 1000 {
				t.Errorf("page lost to jump: %v", y)
			}
		})
	}
}
