package pathpicker_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPlacesRailDividerFollowsDirection(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{HomePath: prop.Str("~"), OnLoadDirectory: newFakeFS().load(st)})
	}, 800, 600)
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		h.SetDirection(dir)
		h.Frame()
		list, ok := h.AccessByRole(ui.RoleList, "~/workspaces")
		if !ok {
			t.Fatal("missing directory viewport")
		}
		var rail ui.Rect
		for _, node := range h.AccessAll() {
			if node.Role == ui.RoleScroll && node.Bounds.Y == list.Bounds.Y && node.Bounds.H == list.Bounds.H {
				rail = node.Bounds
				break
			}
		}
		if rail.W <= 0 {
			t.Fatalf("missing rail beside %+v", list.Bounds)
		}
		inner, outer, step := int(rail.X+rail.W)-1, int(rail.X), 1
		if dir == ui.RightToLeft {
			inner, outer, step = outer, inner, -1
		}
		if (step == 1 && rail.X+rail.W != list.Bounds.X) || (step < 0 && list.Bounds.X+list.Bounds.W != rail.X) {
			t.Fatalf("direction %v, rail %+v and list %+v are not adjacent", dir, rail, list.Bounds)
		}
		img := h.Image()
		y := int(rail.Y+rail.H) - 20
		bg := img.RGBAAt(inner-2*step, y)
		if img.RGBAAt(inner, y) == bg || img.RGBAAt(inner-step, y) != bg || img.RGBAAt(inner+step, y) != bg || img.RGBAAt(outer, y) != bg {
			t.Fatalf("direction %v, rail %+v and list %+v, inside %v, divider %v, directory %v, outside %v", dir, rail, list.Bounds, bg, img.RGBAAt(inner, y), img.RGBAAt(inner+step, y), img.RGBAAt(outer, y))
		}
	}
}

func TestRowPressVisualAfterSecondaryCapture(t *testing.T) {
	for _, button := range []int{1, 2} {
		t.Run(fmt.Sprint(button), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			h := newEnTester(t, func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: newFakeFS().load(st)})
				})
			}, 800, 600)
			a := centerOf(t, h, ui.RoleListItem, "mila-ui")
			b := centerOf(t, h, ui.RoleListItem, "backend-api")
			info, _ := h.AccessByRole(ui.RoleListItem, "mila-ui")
			r := info.Bounds
			area := image.Rect(int(r.X)-5, int(r.Y), int(r.X+r.W), int(r.Y+r.H))
			pixels := func() []byte {
				img := h.Image()
				var result []byte
				for y := area.Min.Y; y < area.Max.Y; y++ {
					result = append(result, img.Pix[img.PixOffset(area.Min.X, y):img.PixOffset(area.Max.X, y)]...)
				}
				return result
			}
			away := ui.Point{X: 480, Y: 365}
			h.MoveTo(away)
			h.Advance(time.Second)
			rest := pixels()
			h.MoveTo(a)
			hover := pixels()
			h.PressButton(a, 0, 1)
			if bytes.Equal(hover, pixels()) {
				t.Fatal("row did not respond to press")
			}
			h.PressButton(b, button, 1)
			h.ReleaseButton(b, 0)
			h.ReleaseButton(b, button)
			h.MoveTo(away)
			h.Advance(time.Second)
			if !bytes.Equal(rest, pixels()) {
				t.Fatal("old row retained press after capture moved to its sibling")
			}
			if st.SelectedPath() != "~/workspaces" {
				t.Fatal("secondary capture selected a row")
			}
			h.ClickAt(a)
			if st.SelectedPath() != "~/workspaces/mila-ui" {
				t.Fatal("new primary click lost")
			}
		})
	}
}

func TestPathInputFavoriteButtonMatchesBrowserAmberTransparentStyle(t *testing.T) {
	for _, ac := range testkit.StandardAppearances() {
		t.Run(ac.Name, func(t *testing.T) {
			fs := newFakeFS()
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			value := ui.NewSignal("~/workspaces/")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
					pathpicker.PathInput(value, st, pathpicker.InputOptions{
						Label: prop.Str("Workspace"),
						Options: pathpicker.Options{
							HomePath:         prop.Str("~"),
							OnLoadDirectory:  fs.load(st),
							OnToggleFavorite: func(string, bool) {},
							Favorites:        placesOf(pathpicker.Place{Label: "mila-ui", Path: "~/workspaces/mila-ui"}),
						},
					}).Style(s.Width(520))
				})
			}, testkit.WithSize(640, 480), testkit.WithAppearanceOptions(ac.Opts), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			ed, ok := h.AccessByRole(ui.RoleComboBox, "")
			if !ok {
				t.Fatal("missing PathInput combobox")
			}
			h.ClickAt(ui.Point{X: ed.Bounds.X + 40, Y: ed.Bounds.Center().Y})
			h.SettleFrames(4)

			// Move pointer away from dropdown rows so hover fill does not affect resting pixels.
			h.MoveTo(ui.Point{X: ed.Bounds.X + 8, Y: ed.Bounds.Y - 12})
			h.Frame()

			star, ok := h.AccessByRole(ui.RoleButton, "Remove from favorites mila-ui")
			if !ok {
				t.Fatalf("missing favorite button for mila-ui in PathInput dropdown")
			}
			img := h.Image()
			tok := h.Tokens().Peek()

			// Favorited star glyph must use Accent.Amber.Text (matching Browser rows).
			area := h.PixelRect(star.Bounds)
			center := area.Center()
			if !testkit.AreaHasColor(img, ui.Rect{X: center.X - 1, Y: center.Y - 1, W: 2, H: 2}, tok.Accent.Amber.Text, 24) {
				t.Fatalf("%s PathInput favorite star missing amber glyph ink %v inside %+v", ac.Name, tok.Accent.Amber.Text, star.Bounds)
			}

			// Resting button interior corner must stay transparent (matching adjacent row surface, not opaque selected box fill).
			insideCorner := img.RGBAAt(int(star.Bounds.X+3), int(star.Bounds.Y+3))
			outsideRow := img.RGBAAt(int(star.Bounds.X-4), int(star.Bounds.Y+3))
			if !testkit.RGBANear(insideCorner, outsideRow, 4) {
				t.Fatalf("%s PathInput favorite button painted opaque resting background %v, want transparent matching row %v",
					ac.Name, insideCorner, outsideRow)
			}
		})
	}
}

func TestFavoritePlaceGlyph(t *testing.T) {
	for _, surface := range []string{"rail", "strip", "completion"} {
		t.Run(surface, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "docs", IsDir: true})
			icon := ui.NewSignal[*ui.SVG](nil)
			value := ui.NewSignal("/work/")
			h := newEnTester(t, func() {
				o := pathpicker.Options{Favorites: func() []pathpicker.Place {
					return []pathpicker.Place{{Label: "Saved", Path: "/work/docs", Icon: icon.Get()}}
				}}
				if surface == "completion" {
					pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: o})
					return
				}
				if surface == "strip" {
					o.Width = 440
				}
				pathpicker.Browser(st, o)
			}, 820, 600)
			if surface == "completion" {
				focusOmnibar(t, h)
			}
			pixels := func(glyph *ui.SVG) []byte {
				icon.Set(glyph)
				h.Frame()
				h.Frame()
				node, ok := h.AccessByRole(ui.RoleButton, "Saved")
				if !ok {
					t.Fatal("missing favorite place")
				}
				r := node.Bounds
				img := h.Image()
				var out []byte
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					out = append(out, img.Pix[img.PixOffset(int(r.X), y):img.PixOffset(int(r.X+r.W), y)]...)
				}
				return out
			}
			got := pixels(nil)
			if bytes.Equal(got, pixels(icons.Star())) || !bytes.Equal(got, pixels(icons.StarFilled())) {
				t.Fatal("favorite place should use the filled star")
			}
		})
	}
}
