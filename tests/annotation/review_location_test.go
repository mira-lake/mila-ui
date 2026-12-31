package annotation_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestReviewMarkerRepeat(t *testing.T) {
	for _, method := range []string{"repeat", "move", "keyboard", "touch", "scroll", "focus", "manual", "drag", "parent", "keyboard-marker", "reset", "key", "nearby"} {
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
			var scroller ui.Element
			var moves int
			tt := testkit.New(t, func() {
				scroller = ui.ScrollView().Style(s.Width(760), s.Height(height.Get)).Children(func() {
					ui.Column().OnPointerMove(func(x, y float32) { moves++ }).Style(s.Width(s.Fill)).Children(func() {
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
			if method == "parent" {
				tt.MoveTo(remove)
				if moves == 0 {
					t.Fatal("review intercepted parent movement")
				}
				return
			}
			targetHeight := card.Bounds.Y + card.Bounds.H - (remove.Y - marker.Y)
			if method != "manual" {
				height.Set(targetHeight)
			}
			tt.Frame()
			if method == "keyboard-marker" {
				if err := tt.Focus("Open annotation 4"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.ClickAt(marker)
			}
			tt.Frame()
			tt.Frame()
			if method == "manual" {
				if !bounds("Open annotation 4").Contains(marker) {
					t.Fatal("unexpected auto-scroll")
				}
				height.Set(targetHeight)
				tt.Frame()
				scroller.ScrollTo(0, remove.Y-marker.Y)
				tt.Frame()
			}
			if !bounds("Remove annotation").Contains(marker) {
				t.Fatalf("expected overlap at %v, remove %v", marker, bounds("Remove annotation"))
			}
			switch method {
			case "repeat", "manual", "focus", "move", "nearby":
				switch method {
				case "focus":
					if err := tt.Focus("Locate source for annotation 2"); err != nil {
						t.Fatal(err)
					}
				case "move":
					tt.MoveTo(ui.Point{X: 100, Y: marker.Y})
				case "nearby":
					tt.MoveTo(ui.Point{X: marker.X - 6, Y: marker.Y})
				}
				tt.ClickAt(marker)
				tt.Frame()
				checkNoteIDs(t, &st, 1, 2, 3, 4)
				tt.ClickAt(marker)
			case "keyboard-marker":
				tt.ClickAt(marker)
			case "key":
				tt.Key(0, ui.KeyLeft)
				tt.ClickAt(marker)
			case "reset":
				st.Reset(d)
				for i := range 4 {
					if _, err := st.Add(selected("p", i, i+1), "body"); err != nil {
						t.Fatal(err)
					}
				}
				tt.Frame()
				tt.ClickAt(bounds("Remove annotation").Center())
			case "drag":
				tt.Press(marker, 0)
				outside := ui.Point{X: 775, Y: 660}
				tt.MoveTo(outside)
				tt.Release(outside)
				tt.Frame()
				tt.ClickAt(marker)
			case "scroll":
				tt.Wheel(marker, 0, 2, true, 0)
				tt.Frame()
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
			if method == "reset" {
				checkNoteIDs(t, &st, 6, 7, 8)
			} else {
				checkNoteIDs(t, &st, 2, 3, 4)
			}
		})
	}
}

func TestLocateTallComment(t *testing.T) {
	text := strings.Repeat("example ", 120)
	d, err := annotation.NewDocument("doc", "r", []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: text}}}})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("p", 0, len(text)-1), strings.Repeat("body\n", 25)); err != nil {
		t.Fatal(err)
	}
	var scroll ui.Element
	height := ui.NewSignal(float32(1500))
	tt := testkit.New(t, func() {
		scroll = ui.ScrollView().Style(s.Width(480), s.Height(height.Get)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
				annotation.Review(&st, d, annotation.ReviewOptions{})
			})
		})
	}, testkit.WithSize(500, 1600))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("Show full quote"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	height.Set(120)
	tt.Frame()
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if err := tt.Click("Open annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	body, ok := tt.AccessByRole(ui.RoleButton, "Annotation 1")
	view := scroll.Bounds()
	visible := min(body.Bounds.Y+body.Bounds.H, view.Y+view.H) - max(body.Bounds.Y, view.Y)
	if !ok || body.Offscreen || visible < 60 {
		t.Fatalf("tall comment clipped: %v in %v", body.Bounds, view)
	}
}

func TestKeyboardRevealKeepsFocusVisible(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), strings.Repeat("comment\n", 22)); err != nil {
		t.Fatal(err)
	}
	located := 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Width(380)).Children(func() {
				annotation.Reader(&st, d, annotation.ReaderOptions{})
			})
			ui.ScrollView().Style(s.Size(460, 160)).Children(func() {
				annotation.Review(&st, d, annotation.ReviewOptions{
					OnLocate: func(annotation.Note) { located++ },
				})
			})
		})
	}, testkit.WithSize(900, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	h.MustFocus("Open annotation 1")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	q := h.MustAccessByRole(ui.RoleButton, "Locate source for annotation 1")
	h.Key(0, ui.KeyEnter)
	if !q.Focused || q.Offscreen || located != 1 {
		t.Fatalf("focused=%v offscreen=%v OnLocate=%d", q.Focused, q.Offscreen, located)
	}
}

func TestLocateSourceShowsHeadingAboveMarker(t *testing.T) {
	d, err := annotation.NewDocument("doc", "r", []annotation.Paragraph{
		{ID: "title", Heading: 1, Spans: []ui.Span{{Text: "Article title"}}},
		{ID: "body", Spans: []ui.Span{{Text: strings.Repeat("body ", 400)}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("title", 0, 5), "comment")
	if err != nil {
		t.Fatal(err)
	}
	var scroll ui.Element
	h := testkit.New(t, func() {
		scroll = ui.ScrollView().Style(s.Size(460, 160)).Children(func() {
			annotation.Reader(&st, d, annotation.ReaderOptions{})
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	scroll.ScrollTo(0, 500)
	h.SettleFrames(2)
	st.LocateSource(note.ID)
	h.SettleFrames(4)
	title := h.MustFind("Article title")
	marker := h.MustAccessByRole(ui.RoleButton, "Open annotation 1")
	if title.Y < scroll.Bounds().Y || marker.Offscreen || !marker.Focused {
		t.Fatalf("title %v, marker %v, focused %v in %v", title, marker.Bounds, marker.Focused, scroll.Bounds())
	}
}

func TestReviewExpandShowsDone(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("first", 0, 4), "comment")
	if err != nil {
		t.Fatal(err)
	}
	var scroll ui.Element
	h := testkit.New(t, func() {
		scroll = ui.ScrollView().Style(s.Size(460, 260)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Height(400))
				annotation.Review(&st, d, annotation.ReviewOptions{})
			})
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	st.LocateNote(note.ID)
	h.SettleFrames(3)
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Annotation 1").Bounds.Center())
	h.SettleFrames(4)
	done := h.MustAccessByRole(ui.RoleButton, "Done")
	if done.Bounds.Y+done.Bounds.H > scroll.Bounds().Y+scroll.Bounds().H {
		t.Fatalf("done %v outside %v", done.Bounds, scroll.Bounds())
	}
}

func TestReviewEditShowsDoneBelowExpandedQuote(t *testing.T) {
	text := strings.Repeat("sample ", 100)
	d, err := annotation.NewDocument("doc", "r", []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: text}}}})
	if err != nil {
		t.Fatal(err)
	}
	var st annotation.State
	st.Reset(d)
	note, err := st.Add(selected("p", 0, len(text)-1), "comment")
	if err != nil {
		t.Fatal(err)
	}
	var scroll ui.Element
	h := testkit.New(t, func() {
		scroll = ui.ScrollView().Style(s.Size(420, 220)).Children(func() {
			annotation.Review(&st, d, annotation.ReviewOptions{})
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	if err := h.Click("Show full quote"); err != nil {
		t.Fatal(err)
	}
	h.SettleFrames(3)
	st.LocateNote(note.ID)
	h.SettleFrames(3)
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Annotation 1").Bounds.Center())
	h.SettleFrames(4)
	done := h.MustAccessByRole(ui.RoleButton, "Done")
	if done.Offscreen || done.Bounds.Y+done.Bounds.H > scroll.Bounds().Y+scroll.Bounds().H {
		t.Fatalf("done %v outside %v", done.Bounds, scroll.Bounds())
	}
}

func TestReviewDoneClickSeries(t *testing.T) {
	for _, body := range []string{"short", strings.Repeat("comment ", 50)} {
		d, err := annotation.NewDocument("doc", "r", []annotation.Paragraph{{ID: "p", Spans: []ui.Span{{Text: "sample"}}}})
		if err != nil {
			t.Fatal(err)
		}
		var st annotation.State
		st.Reset(d)
		for i := range 2 {
			if _, err := st.Add(selected("p", i, i+1), body); err != nil {
				t.Fatal(err)
			}
		}
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(420, 550)).Children(func() {
				annotation.Review(&st, d, annotation.ReviewOptions{
					OnLocate: func(annotation.Note) { t.Error("repeat located the next note") },
				})
			})
		}, testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(3)
		h.MustClick("Annotation 1")
		h.SettleFrames(3)
		done := h.MustFind("Done")
		p := done.Center()
		p.X -= done.W / 4
		h.ClickAt(p)
		h.ClickCount(p, 2)
		if h.HasText("Done") || len(st.Notes()) != 2 {
			t.Fatal("second click changed the review after Done")
		}
	}
}
