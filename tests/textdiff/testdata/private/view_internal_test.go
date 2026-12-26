package textdiff

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/diffspans"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBatchedMarkerPlacerMatchesSelectionGeometry(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
		width  float32
		rtl    bool
	}{
		{
			name:   "ltr-multiline",
			before: "alpha beta gamma delta\nepsilon zeta eta theta iota",
			after:  "alpha BETA gamma delta\nepsilon ZETA eta THETA iota",
			width:  180,
			rtl:    false,
		},
		{
			name:   "rtl-short-digits",
			before: "12",
			after:  "34",
			width:  420,
			rtl:    true,
		},
		{
			name:   "rtl-bidi-mixed",
			before: "مرحبا 12 world old نص\nسطر ثاني before هنا",
			after:  "مرحبا 34 world new نص\nسطر ثاني after هنا",
			width:  200,
			rtl:    true,
		},
		{
			name:   "consecutive-newlines",
			before: "top\nbottom",
			after:  "top\n\n\n\nbottom",
			width:  240,
			rtl:    false,
		},
		{
			name:   "rtl-consecutive-newlines",
			before: "أول\nآخر",
			after:  "أول\n\n\nآخر",
			width:  240,
			rtl:    true,
		},
	}

	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			cmp, err := Compare(tc.before, tc.after, Words)
			if err != nil {
				t.Fatal(err)
			}
			var root ui.Element
			var winCtx *ui.Context
			tokSig := ui.NewSignal(tok)
			tt := ui.NewTester(func() {
				winCtx = ui.Current()
				theme.WithTokens(tokSig, func() {
					ui.Column().Style(s.Width(tc.width)).Children(func() {
						root = View(cmp, Options{})
						if tc.rtl {
							root.Direction(ui.RightToLeft)
						}
					})
				})
			}, tc.width+40, 320)
			t.Cleanup(func() {
				if got := tt.Untracked(); len(got) > 0 {
					t.Errorf("untracked: %v", got)
				}
				if got := tt.OwnedWrites(); len(got) > 0 {
					t.Errorf("owned writes: %v", got)
				}
				if got := tt.StaticEffects(); len(got) > 0 {
					t.Errorf("static effects: %v", got)
				}
				if got := tt.StoreWrites(); len(got) > 0 {
					t.Errorf("store writes: %v", got)
				}
				tt.Close()
			})

			font := tok.Typography.UIFont
			if font == "" {
				font = winCtx.Theme().Font
			}
			attr := paragraphAttr(font, tok.Typography.Body, 1.7)
			spans, markers := diffspans.BuildSpans(cmp.coreSegs, diffspans.Combined, tok, s.Attr{})
			if len(markers) == 0 {
				t.Fatal("expected markers")
			}

			rb := root.Bounds()
			layout := ui.ShapeRichTextWith(spans, attr, ui.TextShape{Width: max(rb.W, 0.01), RTL: tc.rtl})

			// Collect actual placed accessibility nodes for deletions and insertions in order.
			access := tt.AccessAll()
			var placed []ui.AccessInfo
			for _, node := range access {
				if node.Role == ui.RoleDeletion || node.Role == ui.RoleInsertion {
					placed = append(placed, node)
				}
			}
			if len(placed) != len(markers) {
				t.Fatalf("placed marker nodes = %d, want %d", len(placed), len(markers))
			}

			for i, m := range markers {
				rects := layout.Selection(m.StartRune, m.EndRune)
				if len(rects) == 0 {
					if placed[i].Bounds.W != 0 || placed[i].Bounds.H != 0 {
						t.Fatalf("marker %d (%q): placed=%+v, Selection empty", i, m.Label, placed[i].Bounds)
					}
					continue
				}
				x0, y0 := rects[0].X, rects[0].Y
				x1, y1 := rects[0].X+rects[0].W, rects[0].Y+rects[0].H
				for _, rc := range rects[1:] {
					x0 = min(x0, rc.X)
					y0 = min(y0, rc.Y)
					x1 = max(x1, rc.X+rc.W)
					y1 = max(y1, rc.Y+rc.H)
				}
				wantW, wantH := max(x1-x0, 0), max(y1-y0, 0)
				got := placed[i].Bounds
				gotRelX := got.X - rb.X
				gotRelY := got.Y - rb.Y
				if math.Abs(float64(gotRelX-x0)) > 0.5 || math.Abs(float64(gotRelY-y0)) > 0.5 ||
					math.Abs(float64(got.W-wantW)) > 0.5 || math.Abs(float64(got.H-wantH)) > 0.5 {
					t.Fatalf("marker %d (%q): placed rel=(%.2f,%.2f,%.2f,%.2f) != Selection=(%.2f,%.2f,%.2f,%.2f)",
						i, m.Label, gotRelX, gotRelY, got.W, got.H, x0, y0, wantW, wantH)
				}
			}
		})
	}
}

func TestMarkerPlacerReusesRecentWidths(t *testing.T) {
	ui.TakeTurn(t)
	cmp, err := Compare("old one old two", "new one new two", Words)
	if err != nil {
		t.Fatal(err)
	}
	var p diffMarkerPlacer
	tt := ui.NewTester(func() {
		p.c = ui.Current()
		tok := theme.Resolve(theme.AppearanceLight, false)
		spans, markers := diffspans.BuildSpans(cmp.coreSegs, diffspans.Combined, tok, s.Attr{})
		p.state = ui.NewMemoFunc(func() *diffRenderState {
			return &diffRenderState{spans: spans, markers: markers, paraAttr: paragraphAttr(p.c.Theme().Font, tok.Typography.Body, 1.7), key: diffLayoutKey{fontSize: tok.Typography.Body}}
		}, nil)
	}, 320, 160)
	defer tt.Close()
	if n := testing.AllocsPerRun(10, func() { p.Place(120, 100); p.Place(240, 100) }); n > 0 {
		t.Errorf("revisiting two widths allocated %.1f objects", n)
	}
}
