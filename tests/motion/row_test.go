package motion_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRowMotionHelpersNilSafe(t *testing.T) {
	if motion.ApplyRowMotion[int, int](nil, false) != nil {
		t.Fatal("ApplyRowMotion(nil) returned non-nil")
	}
	if motion.ApplyTableRowMotion[int, int](nil, false) != nil {
		t.Fatal("ApplyTableRowMotion(nil) returned non-nil")
	}
	if motion.ApplyListSelectionColors[int, int](nil, s.RGB(10, 20, 30), s.RGB(255, 255, 255)) != nil {
		t.Fatal("ApplyListSelectionColors(nil) returned non-nil")
	}
	if got := motion.RowSelectionBorderStyle(false, s.RGB(10, 20, 30), 1); got != (s.Attr{}) {
		t.Fatal("RowSelectionBorderStyle(false) returned non-empty attr")
	}
	sel := ui.NewSignal(true)
	if got := motion.RowSelectionBorderStyle(sel, s.Transparent, 1); got != (s.Attr{}) {
		t.Fatal("RowSelectionBorderStyle(transparent) returned non-empty attr")
	}
	if got := motion.RowSelectionBorderStyle(sel, s.RGB(10, 20, 30), 0); got != (s.Attr{}) {
		t.Fatal("RowSelectionBorderStyle(width=0) returned non-empty attr")
	}
	for _, bad := range []float32{-1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if got := motion.RowSelectionBorderStyle(sel, s.RGB(10, 20, 30), bad); got != (s.Attr{}) {
			t.Fatalf("RowSelectionBorderStyle(width=%v) returned non-empty attr", bad)
		}
	}
	if motion.ApplyTableRowSurface[int, int](nil, s.RGB(10, 20, 30)) != nil {
		t.Fatal("ApplyTableRowSurface(nil) returned non-nil")
	}
	if anim := motion.RowMoveAnimation(); anim.Spring != motion.SpringRow.Spring {
		t.Fatalf("RowMoveAnimation().Spring = %+v, want %+v", anim.Spring, motion.SpringRow.Spring)
	}
}

func TestApplyRowMotionGlidesAndRespectsReduceMotion(t *testing.T) {
	for _, tc := range []struct {
		name      string
		localRed  bool
		sysRed    bool
		wantGlide bool
	}{
		{"normal-glide", false, false, true},
		{"local-reduce", true, false, false},
		{"system-reduce", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := ui.NewSignalFunc([]int{0, 1, 2, 3, 4, 5}, nil)
			sel := ui.NewSignal(3)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				list := ui.List(items, func(v int) int { return v }, func(v int, row ui.ListRow) {
					ui.Box().Style(
						s.Height(32), s.Width(s.Fill),
						motion.RowSelectionBorderStyle(row.Selected, tok.Peek().Selection.Border, 1),
					).Children(func() {
						ui.Text(fmt.Sprintf("row-%d", v))
					})
				}).Select(sel).RowHeight(32).Style(s.Width(s.Fill), s.Height(s.Fill))
				motion.ApplyRowMotion(list, tc.localRed)
				motion.ApplyListSelectionColors(list, tok.Peek().Selection.Surface, tok.Peek().Selection.Text)
			}, testkit.WithSize(240, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.sysRed))

			before := h.MustFind("row-3")
			if before.Y < 90 {
				t.Fatalf("initial row-3 Y=%v, want >= 90", before.Y)
			}

			// Drop the first three rows so row-3 moves up to Y=0.
			items.Set([]int{3, 4, 5})
			h.Frame()
			mid := h.MustFind("row-3")
			if tc.wantGlide {
				if !h.Animating() && !h.FrameRequested() {
					t.Fatal("ApplyRowMotion did not animate row move")
				}
				if mid.Y <= 0 {
					t.Fatalf("expected row-3 to glide down from %v, snapped immediately to %v", before.Y, mid.Y)
				}
				h.SettleMotion(2 * time.Second)
				settled := h.MustFind("row-3")
				if settled.Y != 0 {
					t.Fatalf("row-3 settled Y=%v, want 0", settled.Y)
				}
			} else {
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("ReduceMotion scheduled row animation (animating=%v requested=%v)",
						h.Animating(), h.FrameRequested())
				}
				if mid.Y != 0 {
					t.Fatalf("ReduceMotion did not snap row-3 to Y=0, got %v", mid.Y)
				}
			}
		})
	}
}

func TestApplyRowMotionReactiveTogglePreservesScrollAndFocus(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		items := ui.NewSignalFunc([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, nil)
		sel := ui.NewSignal(5)
		localRed := ui.NewSignal(true)
		polSig := ui.NewSignal(motion.Policy{})
		listMounts := 0
		var list *ui.ListElement[int, int]

		h := testkit.New(t, func() {
			motion.Adopt(polSig)
			listMounts++
			list = ui.List(items, func(v int) int { return v }, func(v int, _ ui.ListRow) {
				ui.Box().Style(s.Height(32), s.Width(s.Fill)).Children(func() {
					ui.Text(fmt.Sprintf("item-%d", v))
				})
			}).Select(sel).RowHeight(32).Label("items-list").Style(s.Width(s.Fill), s.Height(s.Fill))
			motion.ApplyRowMotion(list, localRed)
		}, testkit.WithSize(240, 160), testkit.WithMode(theme.AppearanceDark))

		// Focus list and scroll down before toggling reduced motion.
		h.Click("item-1")
		list.ScrollBy(64)
		h.Frame()
		firstBefore, _ := list.Visible()
		if firstBefore == 0 {
			t.Fatalf("expected scrolled list first visible > 0, got %d", firstBefore)
		}

		// Initial localRed=true: reorder snaps immediately with zero glide.
		items.Set([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("initial localRed=true animated row move")
		}

		// Toggle localRed off -> next reorder glides without remounting or losing focus/scroll.
		localRed.Set(false)
		h.Frame()
		if listMounts != 1 {
			t.Fatalf("list remounted on local reduce toggle: mounts=%d", listMounts)
		}
		if !h.Focused("items-list") {
			t.Fatal("list lost focus after toggling local reduce off")
		}
		list.ScrollTo(0, s.Start)
		h.Frame()
		items.Set([]int{4, 5, 6, 7, 8, 9, 10, 11})
		h.Frame()
		h.Advance(48 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("toggling local reduce off did not enable row glide")
		}
		if mid := h.MustFind("item-4"); mid.Y <= 0 {
			t.Fatalf("expected item-4 mid-glide Y > 0, got %v", mid.Y)
		}
		h.SettleMotion(2 * time.Second)

		// Toggle window Adopt policy ReduceMotion on -> subsequent reorder settles immediately.
		polSig.Set(motion.Policy{ReduceMotion: true})
		h.Frame()
		if listMounts != 1 || !h.Focused("items-list") {
			t.Fatalf("Adopt toggle disturbed list mount/focus: mounts=%d focused=%v", listMounts, h.Focused("items-list"))
		}
		items.Set([]int{6, 7, 8, 9, 10, 11})
		h.Frame()
		h.Advance(16 * time.Millisecond)
		if h.Animating() || h.FrameRequested() {
			t.Fatal("Adopt ReduceMotion=true did not suppress row glide")
		}
		if y := h.MustFind("item-6").Y; y != 0 {
			t.Fatalf("Adopt ReduceMotion=true left item-6 at Y=%v, want 0", y)
		}

		// Toggle Adopt policy back off -> row glide resumes cleanly.
		polSig.Set(motion.Policy{ReduceMotion: false})
		h.Frame()
		items.Set([]int{8, 9, 10, 11})
		h.Frame()
		h.Advance(48 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("Adopt ReduceMotion=false did not restore row glide")
		}
		if mid := h.MustFind("item-8"); mid.Y <= 0 {
			t.Fatalf("restored glide snapped item-8 to Y=%v", mid.Y)
		}
		h.SettleMotion(2 * time.Second)
	})

	t.Run("table", func(t *testing.T) {
		type entry struct {
			id   int
			name string
		}
		items := ui.NewSignalFunc([]entry{
			{0, "r0"}, {1, "r1"}, {2, "r2"}, {3, "r3"}, {4, "r4"}, {5, "r5"},
		}, nil)
		localRed := ui.NewSignal(true)
		polSig := ui.NewSignal(motion.Policy{})
		cols := []ui.TableColumn{{Title: "Name", ID: "name", Width: 180}}

		h := testkit.New(t, func() {
			motion.Adopt(polSig)
			tbl := ui.Table(items, func(e entry) int { return e.id }, cols, func(e entry, _ int) {
				ui.Text(e.name)
			}).RowHeight(32).Style(s.Width(s.Fill), s.Height(s.Fill))
			motion.ApplyTableRowMotion(tbl, localRed)
		}, testkit.WithSize(240, 220), testkit.WithMode(theme.AppearanceDark))

		// Toggle localRed off -> table rows glide.
		localRed.Set(false)
		h.Frame()
		r3Before := h.MustFind("r3").Y
		items.Set([]entry{{3, "r3"}, {4, "r4"}, {5, "r5"}})
		h.Frame()
		h.Advance(48 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("ApplyTableRowMotion did not enable glide after local reduce turned off")
		}
		if r3Mid := h.MustFind("r3").Y; r3Mid >= r3Before {
			t.Fatalf("expected r3 to move upward from %v, got %v", r3Before, r3Mid)
		}
		h.SettleMotion(2 * time.Second)

		// Toggle Adopt policy ReduceMotion on -> table rows settle immediately.
		polSig.Set(motion.Policy{ReduceMotion: true})
		h.Frame()
		r5Target := h.MustFind("r3").Y
		items.Set([]entry{{5, "r5"}})
		h.Frame()
		h.Advance(16 * time.Millisecond)
		if h.Animating() || h.FrameRequested() {
			t.Fatal("ApplyTableRowMotion did not honor Adopt ReduceMotion=true")
		}
		if got := h.MustFind("r5").Y; got != r5Target {
			t.Fatalf("table row r5 settled at Y=%v, want %v", got, r5Target)
		}
	})
}

func TestTableRowSurfaceAndSortedColumnTint(t *testing.T) {
	type record struct {
		id   int
		name string
		size string
	}
	items := ui.NewSignalFunc([]record{
		{1, "alpha", "12 KB"},
		{2, "beta", "24 KB"},
	}, nil)
	sel := ui.NewSignal(1)
	sortOrder := ui.NewSignal(ui.SortOrder{Column: "name"})
	rowFill := ui.NewSignal(s.RGB(24, 28, 36))
	sortFill := s.RGB(52, 68, 96)
	selFill := s.RGB(180, 70, 40)
	cols := []ui.TableColumn{
		{Title: "Name", ID: "name", Width: 120, Sortable: true},
		{Title: "Size", ID: "size", Width: 120, Sortable: true},
	}

	h := testkit.New(t, func() {
		tbl := ui.Table(items, func(r record) int { return r.id }, cols, func(r record, col int) {
			colID := cols[col].ID
			motion.TableCellSurface(
				func() bool { return sortOrder.Get().Column == colID },
				func() bool { return sel.Get() == r.id },
				sortFill,
			)
			if col == 0 {
				ui.Text(r.name)
			} else {
				ui.Text(r.size)
			}
		}).Sort(sortOrder).Select(sel).RowHeight(32).Style(s.Width(s.Fill), s.Height(s.Fill))
		motion.ApplyTableRowSurface(tbl, rowFill)
		motion.ApplyListSelectionColors(tbl.Rows, selFill, s.RGB(255, 255, 255))
	}, testkit.WithSize(260, 140), testkit.WithMode(theme.AppearanceDark))

	wantRow := color.RGBA{R: 24, G: 28, B: 36, A: 255}
	wantRowUpdated := color.RGBA{R: 38, G: 44, B: 54, A: 255}
	wantSort := color.RGBA{R: 52, G: 68, B: 96, A: 255}
	wantSel := color.RGBA{R: 180, G: 70, B: 40, A: 255}

	// Sample unobstructed cell padding corners (top-left inside each cell).
	betaName := h.MustFind("beta")
	betaSize := h.MustFind("24 KB")
	alphaName := h.MustFind("alpha")
	sampleAt := func(x, y int) color.RGBA { return h.Image().RGBAAt(x, y) }

	// Initially sorted by "name" (col 0): unselected beta col 0 has sortFill,
	// col 1 has rowFill, selected alpha col 0 keeps selFill.
	unselectedCol0Y := int(betaName.Y) - 4
	selectedCol0Y := int(alphaName.Y) - 4
	col0X := 4
	col1X := 124
	if got := sampleAt(col0X, unselectedCol0Y); got != wantSort {
		t.Fatalf("unselected sorted col 0 pixel = %v, want %v", got, wantSort)
	}
	if got := sampleAt(col1X, unselectedCol0Y); got != wantRow {
		t.Fatalf("unselected non-sorted col 1 pixel = %v, want %v", got, wantRow)
	}
	if got := sampleAt(col0X, selectedCol0Y); got != wantSel {
		t.Fatalf("selected row col 0 pixel = %v, want %v (must not be covered by sort tint)", got, wantSel)
	}
	_ = betaSize

	// Switching sort column to "size" updates unselected cell pixels reactively.
	sortOrder.Set(ui.SortOrder{Column: "size"})
	h.Frame()
	if got := sampleAt(col0X, unselectedCol0Y); got != wantRow {
		t.Fatalf("after sort switch, unselected col 0 pixel = %v, want %v", got, wantRow)
	}
	if got := sampleAt(col1X, unselectedCol0Y); got != wantSort {
		t.Fatalf("after sort switch, unselected col 1 pixel = %v, want %v", got, wantSort)
	}
	if got := sampleAt(col1X, selectedCol0Y); got != wantSel {
		t.Fatalf("after sort switch, selected row col 1 pixel = %v, want %v", got, wantSel)
	}

	// Updating reactive row surface signal updates unselected non-sorted pixels live.
	rowFill.Set(s.RGB(38, 44, 54))
	h.Frame()
	if got := sampleAt(col0X, unselectedCol0Y); got != wantRowUpdated {
		t.Fatalf("after row surface update, unselected col 0 pixel = %v, want %v", got, wantRowUpdated)
	}
	if got := sampleAt(col1X, unselectedCol0Y); got != wantSort {
		t.Fatalf("after row surface update, unselected sorted col 1 pixel = %v, want %v", got, wantSort)
	}
	if got := sampleAt(col1X, selectedCol0Y); got != wantSel {
		t.Fatalf("after row surface update, selected row col 1 pixel = %v, want %v", got, wantSel)
	}
}

func TestRowMotionInterrupted(t *testing.T) {
	for _, kind := range []string{"local", "policy"} {
		t.Run(kind, func(t *testing.T) {
			items := ui.NewSignalFunc([]int{0, 1, 2, 3}, nil)
			reduce := ui.NewSignal(false)
			policy := ui.NewSignal(motion.Policy{})
			h := testkit.New(t, func() {
				motion.Adopt(policy)
				list := ui.List(items, func(v int) int { return v }, func(v int, row ui.ListRow) { ui.Text(fmt.Sprintf("item-%d", v)) }).RowHeight(32).Style(s.Size(s.Fill))

				motion.ApplyRowMotion(list, reduce)
			}, testkit.WithSize(240, 180))
			items.Set([]int{2, 3})
			h.Frame()

			h.Advance(48 * time.Millisecond)
			if h.MustFind("item-2").Y <= 0 {
				t.Fatal("no initial glide")
			}
			if kind == "policy" {
				policy.Set(motion.Policy{ReduceMotion: true})
			} else {
				reduce.Set(true)
			}
			h.Frame()
			if y := h.MustFind("item-2").Y; y != 0 {
				t.Fatalf("reduced row still at y=%v", y)
			}
			reduce.Set(false)
			policy.Set(motion.Policy{})
			h.Advance(16 * time.Millisecond)
			if y := h.MustFind("item-2").Y; y != 0 {
				t.Fatalf("old glide resumed at y=%v", y)
			}
			h.SettleMotion(time.Second)
			items.Set([]int{3, 2})
			h.Frame()
			h.Advance(48 * time.Millisecond)
			if y := h.MustFind("item-3").Y; y <= 0 {
				t.Fatal("new glide did not start")
			}
		})
	}
}
