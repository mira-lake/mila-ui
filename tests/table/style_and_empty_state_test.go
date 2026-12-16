package table_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableEmptyStateDirectComposition(t *testing.T) {
	if got := table.EmptyState(ui.Element{}, true, "Ignored"); got.Valid() {
		t.Fatal("EmptyState on invalid element returned a valid element")
	}

	show := ui.NewSignal(true)
	msg := ui.NewSignal("Nothing queued")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(8), s.Padding(8)).Children(func() {
			tblStaticHidden := ui.Table([]string{"Row"}, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Static Hidden", Width: 200},
			}, func(row string, _ int) {
				ui.Text(row)
			}).Style(s.Height(70))
			table.EmptyState(tblStaticHidden.Element, false, "Should not show")

			tblStaticShown := ui.Table([]string{}, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Static Shown", Width: 200},
			}, func(row string, _ int) {
				ui.Text(row)
			}).Style(s.Height(70))
			table.EmptyState(tblStaticShown.Element, true, "")

			tblReactive := ui.Table([]string{}, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Reactive", Width: 200},
			}, func(row string, _ int) {
				ui.Text(row)
			}).Style(s.Height(90))
			table.EmptyState(tblReactive.Element, show, msg)
		})
	}, testkit.WithSize(360, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	if h.HasText("Should not show") {
		t.Fatal("static show=false mounted empty state overlay")
	}
	if _, ok := h.AccessByRole(ui.RoleStatus, "暂无数据"); !ok {
		t.Fatalf("empty message did not fall back to default zh-Hans status: %v", h.Texts())
	}
	if _, ok := h.AccessByRole(ui.RoleStatus, "Nothing queued"); !ok {
		t.Fatalf("reactive EmptyState missing initial custom status: %v", h.Texts())
	}

	h.SetLocale("en")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "No data"); !ok {
		t.Fatalf("default EmptyState did not follow en locale: %v", h.Texts())
	}

	msg.Set("Cleared")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "Cleared"); !ok || h.HasText("Nothing queued") {
		t.Fatalf("reactive EmptyState did not update message: %v", h.Texts())
	}

	show.Set(false)
	h.Frame()
	if h.HasText("Cleared") {
		t.Fatalf("reactive EmptyState stayed visible after show=false: %v", h.Texts())
	}
}

func TestTableApplyStyleThreeStateFrameAndLabel(t *testing.T) {
	if got := table.ApplyStyle(ui.Element{}, "Ignored"); got.Valid() {
		t.Fatal("ApplyStyle on invalid element returned a valid element")
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			label := ui.NewSignal("Direct table")

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(tok.Surface.Base)).Children(func() {
					tbl := ui.Table([]string{"Alpha", "Beta"}, func(r string) string { return r }, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 200},
					}, func(row string, _ int) {
						ui.Text(row).Style(s.Height(28))
					}).Style(s.Height(140))
					tbl.Element.Focusable()
					table.ApplyStyle(tbl.Element, label)
				})
			}, testkit.WithSize(320, 200), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			h.MoveTo(pt(2, 2))
			h.Frame()

			acc := h.MustAccessByRole(ui.RoleTable, "Direct table")
			b := acc.Bounds
			midX := int(b.X + b.W/2)
			topY := int(b.Y)

			// Resting perimeter uses Border.Frame over the table canvas.
			wantRest := theme.Composite(tok.Border.Frame, tok.Surface.Canvas)
			gotRest := h.Image().RGBAAt(midX, topY)
			if !tablePixelWithinRounding(gotRest, tableRGBA(wantRest)) {
				t.Fatalf("resting frame edge = %v, want %v (Border.Frame=%v)", gotRest, wantRest, tok.Border.Frame)
			}

			// Interior canvas uses Surface.Canvas.
			gotCanvas := h.Image().RGBAAt(int(b.X+b.W-10), int(b.Y+b.H-10))
			if !tablePixelWithinRounding(gotCanvas, tableRGBA(tok.Surface.Canvas)) {
				t.Fatalf("canvas pixel = %v, want %v", gotCanvas, tok.Surface.Canvas)
			}

			// Hovering lifts perimeter to Border.FrameHover.
			h.MoveTo(pt(b.X+b.W/2, b.Y+b.H/2))
			h.Frame()
			wantHover := theme.Composite(tok.Border.FrameHover, tok.Surface.Canvas)
			gotHover := h.Image().RGBAAt(midX, topY)
			if !tablePixelWithinRounding(gotHover, tableRGBA(wantHover)) {
				t.Fatalf("hovered frame edge = %v, want %v (Border.FrameHover=%v)", gotHover, wantHover, tok.Border.FrameHover)
			}

			// Keyboard focus elevates perimeter to Border.FrameFocus.
			h.MoveTo(pt(2, 2))
			h.Key(0, ui.KeyTab)
			h.Frame()
			wantFocus := theme.Composite(tok.Border.FrameFocus, tok.Surface.Canvas)
			gotFocus := h.Image().RGBAAt(midX, topY)
			if !tablePixelWithinRounding(gotFocus, tableRGBA(wantFocus)) {
				t.Fatalf("focused frame edge = %v, want %v (Border.FrameFocus=%v)", gotFocus, wantFocus, tok.Border.FrameFocus)
			}

			// Live label update propagates to the styled table element.
			label.Set("Updated table")
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTable, "Updated table"); !ok {
				t.Fatal("ApplyStyle reactive label did not update")
			}
		})
	}
}

func TestTableApplyBorderlessStyleOmitsFrameAcrossModes(t *testing.T) {
	if got := table.ApplyBorderlessStyle(ui.Element{}, "Ignored"); got.Valid() {
		t.Fatal("ApplyBorderlessStyle on invalid element returned a valid element")
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			label := ui.NewSignal("Borderless table")

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(tok.Surface.Canvas)).Children(func() {
					tbl := ui.Table([]string{"Alpha"}, func(r string) string { return r }, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 200},
					}, func(row string, _ int) {
						ui.Text(row).Style(s.Height(28))
					}).Style(s.Height(140))
					table.ApplyBorderlessStyle(tbl.Element, label)
				})
			}, testkit.WithSize(320, 200), testkit.WithMode(mode), testkit.WithReduceMotion(true))

			h.MoveTo(pt(2, 2))
			h.Frame()

			acc := h.MustAccessByRole(ui.RoleTable, "Borderless table")
			b := acc.Bounds
			// Bottom perimeter edge must stay pure canvas with zero outer stroke.
			gotBottom := h.Image().RGBAAt(int(b.X+b.W/2), int(b.Y+b.H)-1)
			if !tablePixelWithinRounding(gotBottom, tableRGBA(tok.Surface.Canvas)) {
				t.Fatalf("borderless bottom edge painted stroke %v, want canvas %v", gotBottom, tok.Surface.Canvas)
			}

			label.Set("Renamed borderless")
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTable, "Renamed borderless"); !ok {
				t.Fatal("ApplyBorderlessStyle reactive label did not update")
			}
		})
	}
}
