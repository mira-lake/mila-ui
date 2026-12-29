package annotation_test

import (
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestMarkerSecondClickKeepsNotes(t *testing.T) {
	for _, mode := range []string{
		"offscreen", "hidden", "visible", "remount", "remount-reader", "hide", "resize",
		"slow", "triple", "wheel", "move", "keyboard", "remove-source", "elsewhere", "document",
	} {
		t.Run(mode, func(t *testing.T) {
			ps := []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: "example"}}}}
			if mode == "offscreen" {
				for i := range 15 {
					ps = append(ps, annotation.Paragraph{ID: strconv.Itoa(i), Spans: []ui.Span{{Text: "more"}}})
				}
			}
			d, err := annotation.NewDocument("doc", "v1", ps)
			if err != nil {
				t.Fatal(err)
			}
			var st annotation.State
			st.Reset(d)
			for i := range 4 {
				if _, err := st.Add(selected("p", i, i+1), "body"); err != nil {
					t.Fatal(err)
				}
			}

			// Reveal card four with the first remove button under the marker.
			var scroller ui.Element
			generation := ui.NewSignal(0)
			current := ui.NewSignal(d)
			hidden := ui.NewSignal(false)
			width := ui.NewSignal(float32(760))
			var wheels int
			review := func() {
				root := annotation.Review(&st, d, annotation.ReviewOptions{}).Hidden(hidden.Get)
				if mode == "wheel" {
					root.OnScroll(func(ui.ScrollEvent) bool {
						wheels++
						return false
					})
				}
			}
			h := testkit.New(t, func() {
				ui.Row().Style(s.Align(s.Start)).Children(func() {
					scroller = ui.ScrollView().Style(s.Width(width.Get), s.Height(427)).Children(func() {
						ui.Column().Style(s.Width(s.Fill)).Children(func() {
							ui.DynamicOn(generation.Get, func(int) { annotation.Reader(&st, current.Get, annotation.ReaderOptions{}) })
							if mode == "remount" {
								ui.DynamicOn(generation.Get, func(int) { review() })
							} else {
								review()
							}
						})
					})
					if mode == "elsewhere" {
						ui.Button("Outside")
					}
					if mode == "hidden" || mode == "visible" {
						ui.Column().Style(s.Width(520)).Hidden(mode == "hidden").Children(review)
					}
				})
			}, testkit.WithSize(1320, 600))
			h.SetLocale("en")
			h.SettleFrames(2)

			p := h.MustAccessByRole(ui.RoleButton, "Open annotation 4").Bounds.Center()
			h.ClickAt(p)
			h.SettleFrames(2)
			if !h.Focused("Locate source for annotation 4") || len(st.Notes()) != 4 {
				t.Fatal("first click did not reveal note 4")
			}

			want := 3
			switch mode {
			case "document":
				next, err := annotation.NewDocument("doc", "v2", ps)
				if err != nil {
					t.Fatal(err)
				}
				current.Set(next)
				h.Frame()
				current.Set(d)
			case "hide":
				hidden.Set(true)
				h.Frame()
				hidden.Set(false)
				h.SettleFrames(2)
				btn := h.MustAccessByRole(ui.RoleButton, "Remove annotation")
				scroller.ScrollTo(0, btn.Bounds.Center().Y-p.Y)
			case "remount", "remount-reader":
				generation.Set(1)
			case "resize":
				width.Set(761)
			case "slow":
				h.Advance(5 * time.Second)
			case "wheel":
				h.Wheel(p, 0, 1, true, 0)
				h.Wheel(p, 0, -1, true, 0)
				if wheels != 2 {
					t.Fatal("wheel input did not reach host")
				}
			case "move":
				h.MoveTo(ui.Point{X: p.X - 1, Y: p.Y})
			case "elsewhere":
				h.MustClick("Outside")
			case "remove-source":
				if !st.Remove(st.Notes()[3].ID) {
					t.Fatal("host removal failed")
				}
				want--
			}
			h.SettleFrames(2)
			const remove = "Remove annotation"
			if r := h.MustAccessByRole(ui.RoleButton, remove).Bounds; !r.Contains(p) {
				t.Fatalf("point %v outside first remove button %v", p, r)
			}
			switch mode {
			case "keyboard":
				if err := h.Focus(remove); err != nil {
					t.Fatal(err)
				}
				h.Key(0, ui.KeyEnter)
			case "triple":
				h.ClickCount(p, 2)
				if len(st.Notes()) != 4 {
					t.Fatal("second click removed a note")
				}
				h.ClickCount(p, 3)
			case "wheel", "move", "elsewhere", "remove-source", "document":
				h.ClickAt(p)
			default:
				h.ClickAt(p)
				want = 4
			}
			h.Frame()
			if got := st.Notes(); len(got) != want {
				t.Fatalf("want %d notes, got %v", want, got)
			}
		})
	}
}
