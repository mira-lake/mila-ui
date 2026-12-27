package annotation_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasColorInRect(im interface {
	Bounds() image.Rectangle
	RGBAAt(x, y int) color.RGBA
}, region image.Rectangle, want color.RGBA) bool {
	clipped := region.Intersect(im.Bounds())
	for y := clipped.Min.Y; y < clipped.Max.Y; y++ {
		for x := clipped.Min.X; x < clipped.Max.X; x++ {
			if im.RGBAAt(x, y) == want {
				return true
			}
		}
	}
	return false
}

func TestFloatingPopoverFocusRingVisibleOnAllFourSides(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}

	for _, mode := range modes {
		for _, embedded := range []bool{false, true} {
			variant := "floating"
			if embedded {
				variant = "embedded"
			}
			t.Run(fmt.Sprintf("%s/%s", mode, variant), func(t *testing.T) {
				doc, err := annotation.NewDocument("focus-ring-doc", "v1", []annotation.Paragraph{
					{ID: "p1", Spans: []ui.Span{{Text: "Starting next week, all teams will gradually receive the new reports."}}},
					{ID: "p2", Spans: []ui.Span{{Text: "Keep the current workflow and notify the teams in advance."}}},
				})
				if err != nil {
					t.Fatal(err)
				}
				var st annotation.State
				st.Reset(doc)
				if err := st.Select(doc, annotation.Range{
					Start: annotation.Position{Paragraph: "p1", Offset: 9},
					End:   annotation.Position{Paragraph: "p1", Offset: 19},
				}); err != nil {
					t.Fatal(err)
				}

				var ringSwatch ui.Element
				h := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
						annotation.Reader(&st, doc, annotation.ReaderOptions{Embedded: embedded})
						ringSwatch = ui.Box().Style(s.Width(16), s.Height(16), s.Background(func() s.Color {
							return tokens.Get().Focus.Ring
						}))
					})
				}, testkit.WithSize(720, 420), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				draft, ok := h.AccessByRole(ui.RoleTextField, "Annotation comment")
				if !ok || !h.Focused("Annotation comment") {
					t.Fatalf("annotation comment editor missing or unfocused (ok=%v)", ok)
				}

				im := h.Image()
				sb := ringSwatch.Bounds()
				wantRing := im.RGBAAt(int(sb.X+sb.W/2), int(sb.Y+sb.H/2))
				b := draft.Bounds

				midX0, midX1 := int(b.X+b.W/4), int(b.X+3*b.W/4)
				midY0, midY1 := int(b.Y+b.H/4), int(b.Y+3*b.H/4)
				// Framed inputs use a single-ring focus border flush on all four edges (no outer gap ring).
				edges := []struct {
					name    string
					onEdge  image.Rectangle
					outside image.Rectangle
				}{
					{"top", image.Rect(midX0, int(b.Y), midX1, int(b.Y)+3), image.Rect(midX0, int(b.Y)-5, midX1, int(b.Y)-2)},
					{"bottom", image.Rect(midX0, int(b.Y+b.H)-3, midX1, int(b.Y+b.H)+1), image.Rect(midX0, int(b.Y+b.H)+2, midX1, int(b.Y+b.H)+5)},
					{"left", image.Rect(int(b.X), midY0, int(b.X)+3, midY1), image.Rect(int(b.X)-5, midY0, int(b.X)-2, midY1)},
					{"right", image.Rect(int(b.X+b.W)-3, midY0, int(b.X+b.W)+1, midY1), image.Rect(int(b.X+b.W)+2, midY0, int(b.X+b.W)+5, midY1)},
				}
				for _, edge := range edges {
					if !hasColorInRect(im, edge.onEdge, wantRing) {
						t.Errorf("%s/%s: single-ring focus border %v missing or clipped on %s edge (region=%v, editor=%+v)",
							mode, variant, wantRing, edge.name, edge.onEdge, b)
					}
					if hasColorInRect(im, edge.outside, wantRing) {
						t.Errorf("%s/%s: unexpected outer focus ring %v outside %s edge (region=%v, editor=%+v)",
							mode, variant, wantRing, edge.name, edge.outside, b)
					}
				}
			})
		}
	}
}

func TestFloatingPopoverShortViewportScrollsActivatesAndDismisses(t *testing.T) {
	doc, err := annotation.NewDocument("short-vp-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "Starting next week, all teams will gradually receive the new reports."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sel := annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: 0},
		End:   annotation.Position{Paragraph: "p1", Offset: 18},
	}

	var st annotation.State
	st.Reset(doc)
	if err := st.Select(doc, sel); err != nil {
		t.Fatal(err)
	}

	var readerEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			readerEl = annotation.Reader(&st, doc, annotation.ReaderOptions{})
		})
	}, testkit.WithSize(420, 170), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if !h.Focused("Annotation comment") {
		t.Fatal("draft editor did not focus in short viewport")
	}
	// Type enough text to enable submission and grow the editor so the footer
	// requires scrolling inside the constrained popover viewport.
	h.Type("Line 1\nLine 2\nLine 3\nConfirm date?")
	h.Frame()

	// Access bounds are clipped by the scroll viewport. Click uses the
	// center of the complete button, even when only its edge is visible.
	reachable := func() bool {
		info := h.MustAccessByRole(ui.RoleButton, "Add annotation")
		return !info.Offscreen && info.Bounds.Contains(h.MustFind("Add annotation").Center())
	}
	if reachable() {
		t.Fatal("expected to scroll to reach the submit button")
	}
	wheelAt := h.MustFind("Comment on selection").Center()
	for range 8 {
		if reachable() {
			break
		}
		h.Wheel(wheelAt, 0, 60, false, 0)
		h.Frame()
	}
	if !reachable() || h.MustAccessByRole(ui.RoleButton, "Add annotation").Disabled {
		t.Fatal("submit button unreachable after scrolling")
	}
	if err := h.Click("Add annotation"); err != nil {
		t.Fatalf("clicking Add annotation in short viewport failed: %v", err)
	}
	if notes := st.Notes(); len(notes) != 1 || notes[0].Comment != "Line 1\nLine 2\nLine 3\nConfirm date?" {
		t.Fatalf("short viewport popover did not collect note: %+v", notes)
	}
	if _, stillOpen := h.AccessByRole(ui.RoleTextField, "Annotation comment"); stillOpen {
		t.Fatal("popover remained open after collecting note")
	}
	if !readerEl.FocusWithin() {
		t.Fatal("focus did not return to reader after collecting note")
	}

	// Re-open selection in the short viewport, dismiss with Escape, and verify
	// the draft clears and focus returns to the reader.
	if err := st.Select(doc, sel); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.Focused("Annotation comment") {
		t.Fatal("re-opened draft editor did not focus in short viewport")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, stillOpen := h.AccessByRole(ui.RoleTextField, "Annotation comment"); stillOpen {
		t.Fatal("popover remained open after Escape")
	}
	if !readerEl.FocusWithin() {
		t.Fatal("focus did not return to reader after Escape dismiss")
	}
}
