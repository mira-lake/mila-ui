package annotation_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func checkNoteIDs(t *testing.T, st *annotation.State, want ...uint64) {
	t.Helper()
	var ids []uint64
	for _, n := range st.Notes() {
		ids = append(ids, n.ID)
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("remaining note IDs = %v, want %v", ids, want)
	}
}

func TestMarkerSecondClickKeepsNotes(t *testing.T) {
	for _, mode := range []string{
		"offscreen", "hidden", "visible", "previously-visible", "remount", "remount-reader", "hide", "resize",
		"overlay", "locate", "slow", "triple", "drift", "wheel", "reader-wheel", "gap-wheel", "move", "press",
		"keyboard", "space", "remove-source", "remove-other", "elsewhere", "document", "static-document", "review-document",
		"other-window", "other-window-press",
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
			generation := ui.NewSignal(0)
			current, reviewed := ui.NewSignal(d), ui.NewSignal(d)
			hidden, covered, siblingHidden := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			width, height := ui.NewSignal(float32(760)), ui.NewSignal(float32(427))
			var options annotation.ReaderOptions
			switch mode {
			case "locate":
				height.Set(580)
				options.OnLocate = func(annotation.Note) { height.Set(427) }
			case "reader-wheel", "gap-wheel":
				height.Set(580)
			}
			var wheels int
			review := func() {
				root := annotation.Review(&st, reviewed.Get, annotation.ReviewOptions{}).Hidden(hidden.Get)
				if mode == "wheel" {
					root.OnScroll(func(ui.ScrollEvent) bool {
						wheels++
						return false
					})
				}
			}
			h := testkit.New(t, func() {
				ui.Row().Style(s.Align(s.Start)).Children(func() {
					if mode == "previously-visible" {
						ui.ScrollView().Style(s.Size(520, 160)).Hidden(siblingHidden.Get).Children(review)
					}
					ui.ScrollView().Style(s.Width(width.Get), s.Height(height.Get)).Children(func() {
						ui.Column().Style(s.Width(s.Fill)).Children(func() {
							if mode == "static-document" {
								ui.DynamicOn(current.Get, func(doc *annotation.Document) { annotation.Reader(&st, doc, options) })
							} else {
								ui.DynamicOn(generation.Get, func(int) { annotation.Reader(&st, current.Get, options) })
							}
							if mode == "remount" {
								ui.DynamicOn(generation.Get, func(int) { review() })
							} else {
								review()
							}
							if mode == "hide" {
								// Keep the scroll offset stable while the review is hidden.
								ui.Text("More").Style(s.Height(600))
							}
						})
					})
					if mode == "elsewhere" {
						ui.Button("Outside")
					}
					if mode == "hidden" || mode == "visible" {
						ui.Column().Style(s.Width(520)).Hidden(mode == "hidden").Children(review)
					}
					ui.Show(covered.Get, func() {
						ui.Button("Cover").Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(10))
					})
				})
			}, testkit.WithSize(1320, 600))
			h.SetLocale("en")
			h.SettleFrames(2)
			if mode == "previously-visible" {
				siblingHidden.Set(true)
				h.SettleFrames(2)
			}

			const remove = "Remove annotation"
			p := h.MustAccessByRole(ui.RoleButton, "Open annotation 4").Bounds.Center()
			if mode == "reader-wheel" || mode == "gap-wheel" {
				last := h.MustAccessByRole(ui.RoleGroup, "Annotation card 4").Bounds
				delta := float32(5)
				if mode == "gap-wheel" {
					first := h.MustAccessByRole(ui.RoleGroup, "Annotation card 1").Bounds
					delta = first.Y - p.Y - 6
				}
				height.Set(last.Y + last.H - delta)
				h.SettleFrames(2)
			}
			if mode == "press" || mode == "drift" {
				h.Press(p, 0)
				q := ui.Point{X: p.X - 1, Y: p.Y}
				h.MoveTo(q)
				h.Release(q)
				if mode == "drift" {
					p = q
				}
			} else {
				h.ClickAt(p)
			}
			h.SettleFrames(2)
			if !h.Focused("Locate source for annotation 4") {
				t.Fatal("first click did not reveal note 4")
			}
			checkNoteIDs(t, &st, 1, 2, 3, 4)
			want := []uint64{2, 3, 4}
			switch mode {
			case "document", "static-document", "review-document":
				next, err := annotation.NewDocument("doc", "v2", ps)
				if err != nil {
					t.Fatal(err)
				}
				doc := current
				if mode == "review-document" {
					doc = reviewed
				} else if mode == "document" {
					generation.Set(1)
					h.SettleFrames(2)
				}
				doc.Set(next)
				h.SettleFrames(2)
				doc.Set(d)
			case "hide", "overlay":
				flag := hidden
				if mode == "overlay" {
					flag = covered
				}
				flag.Set(true)
				h.SettleFrames(2)
				if mode == "overlay" && !h.MustAccessByRole(ui.RoleButton, "Cover").Bounds.Contains(p) {
					t.Fatal("cover missed pointer")
				}
				flag.Set(false)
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
			case "reader-wheel", "gap-wheel":
				if mode == "reader-wheel" && !h.MustAccessByRole(ui.RoleButton, "Open annotation 4").Bounds.Contains(p) {
					t.Fatal("wheel missed the reader")
				}
				card := h.MustAccessByRole(ui.RoleGroup, "Annotation card 1").Bounds
				if p.Y >= card.Y || (mode == "gap-wheel" && card.Y-p.Y > 12) {
					t.Fatalf("unexpected wheel point %v for card %v", p, card)
				}
				h.Wheel(p, 0, h.MustAccessByRole(ui.RoleButton, remove).Bounds.Center().Y-p.Y, true, 0)
			case "move":
				p.X--
			case "elsewhere":
				h.MustClick("Outside")
			case "remove-source", "remove-other":
				id := uint64(4)
				want = []uint64{2, 3}
				if mode == "remove-other" {
					id = 3
					want = []uint64{2, 4}
				}
				if !st.Remove(id) {
					t.Fatal("host removal failed")
				}
			case "other-window", "other-window-press":
				var scroller ui.Element
				other := testkit.New(t, func() {
					scroller = ui.ScrollView().Style(s.Size(760, 427)).Children(review)
				}, testkit.WithSize(780, 500))
				other.SetLocale("en")
				other.SettleFrames(2)
				if mode == "other-window" {
					scroller.ScrollTo(0, other.MustAccessByRole(ui.RoleButton, remove).Bounds.Center().Y-p.Y)
					h = other
				} else {
					other.RightClickAt(other.MustAccessByRole(ui.RoleButton, remove).Bounds.Center())
				}
			}
			h.SettleFrames(2)
			if r := h.MustAccessByRole(ui.RoleButton, remove).Bounds; !r.Contains(p) {
				t.Fatalf("point %v outside first remove button %v", p, r)
			}
			switch mode {
			case "keyboard", "space":
				if err := h.Focus(remove); err != nil {
					t.Fatal(err)
				}
				if mode == "space" {
					h.Key(0, ui.KeySpace)
				} else {
					h.Key(0, ui.KeyEnter)
				}
			case "wheel", "reader-wheel", "gap-wheel", "move", "elsewhere", "remove-source", "remove-other", "document", "static-document", "review-document", "other-window":
				h.ClickAt(p)
			default:
				if mode == "triple" || mode == "drift" {
					h.ClickCount(p, 2)
				} else {
					h.ClickAt(p)
				}
				checkNoteIDs(t, &st, 1, 2, 3, 4)
				h.ClickCount(p, 3)
			}
			h.Frame()
			checkNoteIDs(t, &st, want...)
		})
	}
}

func TestRemoveSuccessiveNotes(t *testing.T) {
	for _, mode := range []string{"direct", "after marker"} {
		t.Run(mode, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			st.Reset(d)
			for i := range 3 {
				if _, err := st.Add(selected("first", i, i+1), "body"); err != nil {
					t.Fatal(err)
				}
			}
			h := testkit.New(t, func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
				annotation.Review(&st, d, annotation.ReviewOptions{})
			}, testkit.WithSize(760, 980), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			if mode == "after marker" {
				h.MustClick("Open annotation 3")
			}
			for i := 1; i <= 2; i++ {
				h.ClickCount(h.MustAccessByRole(ui.RoleButton, "Remove annotation").Bounds.Center(), i)
				h.Frame()
			}
			checkNoteIDs(t, &st, 3)
		})
	}
}
