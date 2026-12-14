package actioncluster_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClusterSettledLayout(t *testing.T) {
	for _, change := range []string{"direction", "orbit"} {
		t.Run(change, func(t *testing.T) {
			open := ui.NewSignal(true)
			layout := ui.NewSignal(actioncluster.LayoutLineUp)
			orbit := ui.NewSignal(float32(64))
			if change == "orbit" {
				layout.Set(actioncluster.LayoutFanUp)
			}
			hits := 0
			h := testkit.New(t, func() {
				// Contrast the surface with the page and avoid shadow backing.
				page := theme.Color(func(tok *theme.Tokens) s.Color { return tok.Text.Primary })
				ui.Box().Style(fillCenter(), s.Background(page)).Children(func() {
					ui.DynamicOn(func() [2]int {
						return [2]int{int(layout.Get()), int(orbit.Get())}
					}, func(key [2]int) {
						actioncluster.Cluster(open, []actioncluster.Item{{
							ID: "note", Label: "Note", OnAction: func() { hits++ },
						}}, actioncluster.Options{
							Layout: actioncluster.Layout(key[0]),
							Orbit:  float32(key[1]),
						})
					})
				})
			}, testkit.WithSize(480, 360), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
			h.Frame()
			old := h.MustAccessNamed("Note").Bounds
			before := h.Image()
			if change == "orbit" {
				orbit.Set(124)
			} else {
				layout.Set(actioncluster.LayoutLineRight)
			}
			open.Set(true)
			h.Frame()
			h.Frame()
			cur := h.MustAccessNamed("Note").Bounds
			after := h.Image()
			// Sample inside the circle, clear of the center glyph and rim.
			x0, y0 := int(old.X+0.8*old.W), int(old.Center().Y)
			x1, y1 := int(cur.X+0.8*cur.W), int(cur.Center().Y)
			fill, page := before.RGBAAt(x0, y0), before.RGBAAt(x1, y1)
			if fill == page {
				t.Fatalf("action did not move to a clear area: old=%v new=%v", old, cur)
			}
			if left, moved := after.RGBAAt(x0, y0), after.RGBAAt(x1, y1); left != page || moved != fill {
				t.Fatalf("old/new positions show %v/%v, want page/fill %v/%v", left, moved, page, fill)
			}
			if change == "orbit" {
				orbit.Set(64)
			} else {
				layout.Set(actioncluster.LayoutLineUp)
			}
			open.Set(true)
			h.Frame()
			h.Frame()
			restored := h.Image()
			if back, left := restored.RGBAAt(x0, y0), restored.RGBAAt(x1, y1); back != fill || left != page {
				t.Fatalf("return positions show %v/%v, want fill/page %v/%v", back, left, fill, page)
			}
			if hasPendingWork(h) {
				t.Fatal("settled layout change left pending work")
			}
			h.ClickAt(old.Center())
			if hits != 1 {
				t.Fatalf("click at restored center fired %d actions", hits)
			}
		})
	}
}

func TestClusterSettledIconAndLiveTriggerIconGetter(t *testing.T) {
	open := ui.NewSignal(true)
	icon := ui.NewSignal[*ui.SVG](nil)
	trigIcon := ui.NewSignal[*ui.SVG](nil)
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, func() []actioncluster.Item {
				return []actioncluster.Item{{ID: "note", Label: "Note", Icon: icon.Get()}}
			}, actioncluster.Options{
				Label: prop.Str("Open"),
				Icon:  trigIcon.Get,
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()
	h.MustFocus("Note")
	h.Advance(time.Second)
	center := h.MustAccessNamed("Note").Bounds.Center()
	x, y := int(center.X), int(center.Y)
	before := h.Image()
	dot, surface := before.RGBAAt(x, y), before.RGBAAt(x+6, y)
	if dot == surface {
		t.Fatal("expected fallback dot at center")
	}
	icon.Set(icons.Circle())
	h.Frame()
	after := h.Image()
	if got := after.RGBAAt(x, y); got != surface {
		t.Fatalf("hollow icon center shows %v, want surface %v", got, surface)
	}
	if after.RGBAAt(x+int(actioncluster.SizeMedium.IconSize()*0.4), y) == surface {
		t.Fatal("missing circle stroke")
	}
	if !h.Focused("Note") || hasPendingWork(h) {
		t.Fatalf("icon change: focused=%v, pending=%v", h.Focused("Note"), hasPendingWork(h))
	}

	// Verify live Options.Icon getter updates repaint the collapsed trigger.
	open.Set(false)
	h.Frame()
	beforeTrig := bytes.Clone(h.Image().Pix)
	trigIcon.Set(icons.Circle())
	h.Frame()
	if bytes.Equal(beforeTrig, h.Image().Pix) {
		t.Fatal("updating live Options.Icon getter did not repaint trigger")
	}
}

func TestClusterSettledRole(t *testing.T) {
	open := ui.NewSignal(true)
	keep := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(fillCenter()).Children(func() {
			ui.Button("Other")
			actioncluster.Cluster(open, func() []actioncluster.Item {
				return []actioncluster.Item{{ID: "note", Label: "Note", KeepOpen: keep.Get()}}
			}, actioncluster.Options{})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	// With MYGO_CHECK_ACCESS=1 the SDK also checks the incremental tree
	// sent to the screen reader against the full tree read below.
	h.UseScreenReader()
	h.MustFocus("Other")
	h.Frame()
	h.MustAccessByRole(ui.RoleMenuItem, "Note")
	keep.Set(true)
	h.Frame()
	cur := h.MustAccessByRole(ui.RoleMenuItemCheckBox, "Note")
	if cur.Checked || !h.Focused("Other") || hasPendingWork(h) {
		t.Fatalf("role change: checked=%v, external focus=%v, pending=%v", cur.Checked, h.Focused("Other"), hasPendingWork(h))
	}
}
