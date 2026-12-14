package pathpicker_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
