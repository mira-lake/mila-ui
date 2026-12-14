package annotation_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAnnotationOLEDVisibilityForInactiveSpanSelectedCardAndReaderBorder(t *testing.T) {
	doc, err := annotation.NewDocument("oled-doc", "v1", []annotation.Paragraph{
		{ID: "p1", Spans: []ui.Span{{Text: "First annotated passage for OLED verification."}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Second annotated passage selected in review."}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var state annotation.State
	state.Reset(doc)
	if _, err := state.Add(annotation.Range{
		Start: annotation.Position{Paragraph: "p1", Offset: 0},
		End:   annotation.Position{Paragraph: "p1", Offset: 23},
	}, "Note one"); err != nil {
		t.Fatal(err)
	}
	note2, err := state.Add(annotation.Range{
		Start: annotation.Position{Paragraph: "p2", Offset: 0},
		End:   annotation.Position{Paragraph: "p2", Offset: 24},
	}, "Note two")
	if err != nil {
		t.Fatal(err)
	}
	state.LocateNote(note2.ID)

	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := blackApp.Tokens()
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(16)).Children(func() {
			annotation.Reader(&state, doc, annotation.ReaderOptions{Label: prop.Str("Document")}).Key("reader")
			annotation.Review(&state, doc, annotation.ReviewOptions{}).Key("review")
		})
	}, testkit.WithSize(640, 560), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	img := tt.Image()

	// 1. Reader container renders hairline border in OLED mode.
	hairline := color.RGBA{R: tok.Border.Hairline.R, G: tok.Border.Hairline.G, B: tok.Border.Hairline.B, A: 255}
	foundReaderBorder := false
	for x := 30; x < 600; x++ {
		for y := 10; y <= 16; y++ {
			if img.RGBAAt(x, y) == hairline {
				foundReaderBorder = true
				break
			}
		}
		if foundReaderBorder {
			break
		}
	}
	if !foundReaderBorder {
		t.Fatalf("OLED annotation reader missing hairline frame border %v", hairline)
	}

	// 2. Inactive note #1 span has a visible non-black highlight tint distinct from pure black.
	pureBlack := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	blueTint := tok.Accent.Blue.SurfaceHover
	foundInactiveTint := false
	for y := 24; y < 80; y++ {
		for x := 24; x < 240; x++ {
			px := img.RGBAAt(x, y)
			if px != pureBlack && px.B > px.R+4 && px.B >= blueTint.B-4 {
				foundInactiveTint = true
				break
			}
		}
		if foundInactiveTint {
			break
		}
	}
	if !foundInactiveTint {
		t.Fatalf("OLED inactive annotated span lacked visible blue wash near %v", blueTint)
	}

	// 3. Selected review card #2 displays high-contrast focus ring accent border on leading edge.
	card2, ok := tt.AccessByRole(ui.RoleGroup, "Annotation card 2")
	if !ok {
		t.Fatal("missing Annotation card 2 review card")
	}
	ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
	foundSelectedEdge := false
	for x := int(card2.Bounds.X); x <= int(card2.Bounds.X)+4; x++ {
		for y := int(card2.Bounds.Y) + 12; y < int(card2.Bounds.Y+card2.Bounds.H)-12; y++ {
			if img.RGBAAt(x, y) == ring {
				foundSelectedEdge = true
				break
			}
		}
		if foundSelectedEdge {
			break
		}
	}
	if !foundSelectedEdge {
		t.Fatalf("OLED selected review card missing accent border %v along leading edge of %+v", ring, card2.Bounds)
	}
}
