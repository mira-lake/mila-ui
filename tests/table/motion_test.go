package table_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableReorderCapabilityAndIdle(t *testing.T) {
	for _, skip := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("SkipEntrance=%t/ReduceMotion=%t", skip, reduced), func(t *testing.T) {
				checkTableReorder(t, skip, reduced)
			})
		}
	}
}

func checkTableReorder(t *testing.T, skip, reduced bool) {
	rows := ui.NewSignalFunc([]string{"Alpha", "Beta", "Gamma", "Delta"}, nil)
	h := testkit.New(t, func() {
		table.Table(rows, func(r string) string { return r }, []ui.TableColumn{
			{ID: "name", Title: "Name"},
		}, func(row string, _ int) {
			ui.Text(row).Style(s.Height(32))
		}, table.Options{Label: prop.Str("Records"), SkipEntrance: skip}).KeepOffset(true).Style(s.Height(260))
	}, testkit.WithSize(400, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))

	before := h.MustFind("Alpha")
	rev := slices.Clone(rows.Peek())
	slices.Reverse(rev)
	rows.Set(rev)
	h.Frame()
	if reduced && tableFrameActive(h) {
		t.Fatal("reduced motion scheduled a row transition")
	}
	h.Advance(64 * time.Millisecond)
	during := h.MustFind("Alpha")

	h.SettleMotion(2 * time.Second)
	after := h.MustFind("Alpha")
	if after.Y <= before.Y {
		t.Fatalf("host reorder not reflected: before=%+v after=%+v", before, after)
	}
	if reduced {
		if during.Y != after.Y {
			t.Fatalf("reduced motion did not snap to the final position: during=%+v after=%+v", during, after)
		}
	} else if during.Y <= before.Y || during.Y >= after.Y {
		t.Fatalf("retained row did not travel: before=%+v during=%+v after=%+v", before, during, after)
	}
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("settled row transition keeps requesting frames: req=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
	}
}

func TestTableMotionInterruptions(t *testing.T) {
	for _, interruption := range []string{"option", "system", "scroll", "resize", "hidden"} {
		t.Run(interruption, func(t *testing.T) {
			initial := make([]string, 80)
			for i := range initial {
				initial[i] = fmt.Sprintf("Row %02d", i)
			}
			rows := ui.NewSignalFunc(initial, nil)
			reduced := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			var tbl *ui.TableElement[string, string]

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
					theme.WithReducedMotion(reduced, func() {
						tbl = table.Table(rows, func(r string) string { return r }, []ui.TableColumn{
							{ID: "name", Title: "Name"},
						}, func(row string, _ int) {
							ui.Text(row).Style(s.Height(30))
						}, table.Options{
							Label: prop.Str("Records"),
						}).KeepOffset(true).Style(s.Height(280))
					}).Style(s.Width(s.Fill))
				})
			}, testkit.WithSize(400, 360), testkit.WithMode(theme.AppearanceLight))

			before := h.MustFind("Row 00")
			next := slices.Clone(rows.Peek())
			slices.Reverse(next[:5])
			rows.Set(next)
			h.Frame()
			h.Advance(48 * time.Millisecond)
			during := h.MustFind("Row 00")
			if during.Y <= before.Y {
				t.Fatalf("interruption did not start from an active transition: before=%+v during=%+v", before, during)
			}

			switch interruption {
			case "option":
				reduced.Set(true)
				h.Frame()
			case "system":
				h.SetPreferences(ui.Preferences{ReduceMotion: true})
				h.Frame()
			case "scroll":
				tbl.Rows.ScrollTo(40, s.Start)
				h.Frame()
			case "resize":
				h.Resize(480, 360)
				h.Frame()
			case "hidden":
				hidden.Set(true)
				h.Frame()
			}

			h.SettleMotion(time.Second)
			if hidden.Peek() {
				hidden.Set(false)
				h.Frame()
			}
			label := "Row 00"
			if interruption == "scroll" {
				label = "Row 40"
			}
			still := h.MustFind(label)
			h.Advance(80 * time.Millisecond)
			after := h.MustFind(label)
			if still.Y != after.Y || h.FrameRequested() || h.Animating() {
				t.Fatalf("interrupted/rematerialized row resumed movement: before=%+v after=%+v req=%v anim=%v", still, after, h.FrameRequested(), h.Animating())
			}
		})
	}
}
