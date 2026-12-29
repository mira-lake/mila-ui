package annotation_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestReviewMarkerRepeat(t *testing.T) {
	for _, method := range []string{"repeat", "move", "keyboard", "touch", "scroll", "focus"} {
		t.Run(method, func(t *testing.T) {
			d, err := annotation.NewDocument("doc", "r", []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: "example"}}}})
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
			height := ui.NewSignal(float32(640))
			tt := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(760), s.Height(height.Get)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						annotation.Reader(&st, d, annotation.ReaderOptions{}).Style(s.Width(s.Fill))
						annotation.Review(&st, d, annotation.ReviewOptions{})
					})
				})
			}, testkit.WithSize(780, 700))
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			bounds := func(name string) ui.Rect {
				a, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok {
					t.Fatalf("missing %s", name)
				}
				return a.Bounds
			}
			marker := bounds("Open annotation 4").Center()
			remove := bounds("Remove annotation").Center()
			// Put the first remove button beneath the marker after the reveal.
			card, ok := tt.AccessByRole(ui.RoleGroup, "Annotation card 4")
			if !ok {
				t.Fatal("missing card")
			}
			height.Set(card.Bounds.Y + card.Bounds.H - (remove.Y - marker.Y))
			tt.Frame()
			tt.ClickAt(marker)
			tt.Frame()
			tt.Frame()
			if !bounds("Remove annotation").Contains(marker) {
				t.Fatalf("expected overlap at %v, remove %v", marker, bounds("Remove annotation"))
			}
			switch method {
			case "repeat":
				tt.ClickAt(marker)
				tt.Frame()
				if len(st.Notes()) != 4 {
					t.Fatal("repeating the marker click removed a comment")
				}
				return
			case "move":
				tt.MoveTo(ui.Point{X: 100, Y: marker.Y})
				tt.ClickAt(marker)
			case "scroll":
				tt.Wheel(marker, 0, 2, true, 0)
				tt.Frame()
				tt.ClickAt(marker)
			case "focus":
				if err := tt.Focus("Locate source for annotation 2"); err != nil {
					t.Fatal(err)
				}
				tt.ClickAt(marker)
			case "keyboard":
				if err := tt.Focus("Remove annotation"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
			case "touch":
				tt.UsePointer(ui.PointerTouch, 1)
				tt.ClickAt(marker)
			}
			tt.Frame()
			if len(st.Notes()) != 3 {
				t.Fatal("deliberate removal was blocked")
			}
		})
	}
}
