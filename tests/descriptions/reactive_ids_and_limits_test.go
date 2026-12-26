package descriptions_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsReactiveDuplicateAndEmptyIDs(t *testing.T) {
	t.Run("stable-sibling", func(t *testing.T) {
		mounts := 0
		stable := descriptions.DescriptionItem{ID: "empty:0", Label: prop.Str("Stable"), Content: func() { mounts++; ui.Button("Keep focus") }}
		normal := []descriptions.DescriptionItem{stable, {ID: "a", Value: prop.Str("First")}}
		items := ui.NewSignalFunc(normal, nil)
		h := testkit.New(t, func() { descriptions.Descriptions(items, descriptions.Options{}) }, testkit.WithSize(360, 420))
		h.MustFocus("Keep focus")
		for _, rows := range [][]descriptions.DescriptionItem{
			{{Value: prop.Str("Empty")}, normal[1], stable, {ID: "a", Value: prop.Str("Second")}}, normal,
		} {
			items.Set(rows)
			h.Frame()
			if mounts != 1 || !h.Focused("Keep focus") {
				t.Fatalf("stable content mounts=%d focused=%v", mounts, h.Focused("Keep focus"))
			}
		}
	})
	t.Run("all-rows", func(t *testing.T) {
		items := ui.NewSignalFunc([]descriptions.DescriptionItem{
			{ID: "a", Label: prop.Str("Row 1"), Value: prop.Str("Val 1")},
			{ID: "a", Label: prop.Str("Row 2"), Value: prop.Str("Val 2")},
			{ID: "dup:2:a", Label: prop.Str("Row 3"), Value: prop.Str("Val 3")},
			{ID: "", Label: prop.Str("Row 4"), Value: prop.Str("Val 4")},
			{ID: "", Label: prop.Str("Row 5"), Value: prop.Str("Val 5")},
			{ID: "empty:0", Label: prop.Str("Row 6"), Value: prop.Str("Val 6")},
		}, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				descriptions.Descriptions(items, descriptions.Options{Compact: true})
			})
		}, testkit.WithSize(360, 420), testkit.WithMode(theme.AppearanceLight))

		prevY := float32(-1)
		for i := 1; i <= 6; i++ {
			label := fmt.Sprintf("Row %d", i)
			val := fmt.Sprintf("Val %d", i)
			lr, ok := h.Find(label)
			if !ok {
				t.Fatalf("missing label %q (row silently dropped)", label)
			}
			if _, ok := h.Find(val); !ok {
				t.Fatalf("missing value %q (row silently dropped)", val)
			}
			if lr.Y <= prevY {
				t.Fatalf("row %d out of order: Y=%.1f prevY=%.1f", i, lr.Y, prevY)
			}
			prevY = lr.Y
		}

		// Update duplicate and empty rows reactively without losing rows.
		items.Set([]descriptions.DescriptionItem{
			{ID: "a", Label: prop.Str("Row 1"), Value: prop.Str("Updated 1")},
			{ID: "a", Label: prop.Str("Row 2"), Value: prop.Str("Updated 2")},
			{ID: "", Label: prop.Str("Row 4"), Value: prop.Str("Updated 4")},
		})
		h.Frame()
		for _, want := range []string{"Updated 1", "Updated 2", "Updated 4"} {
			if !h.HasText(want) {
				t.Fatalf("after reactive update missing %q", want)
			}
		}
	})
}

func TestDescriptionsExtremeFiniteColumnWidths(t *testing.T) {
	items := []descriptions.DescriptionItem{
		{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
	}
	for _, tc := range []struct {
		name string
		w    float32
	}{
		{"1e12", 1e12},
		{"1e20", 1e20},
		{"1e30", 1e30},
		{"MaxFloat32", math.MaxFloat32},
	} {
		for _, bordered := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bordered=%v", tc.name, bordered), func(t *testing.T) {
				var root ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						root = descriptions.Descriptions(items, descriptions.Options{
							Bordered:       bordered,
							MinColumnWidth: tc.w,
							LabelWidth:     tc.w,
						})
					})
				}, testkit.WithSize(420, 300), testkit.WithMode(theme.AppearanceLight))

				h.Frame()
				_ = h.Image()
				rb := root.Bounds()
				if math.IsNaN(float64(rb.W)) || math.IsInf(float64(rb.W), 0) || rb.W <= 0 || rb.W > 420 {
					t.Fatalf("invalid root bounds %+v", rb)
				}
				for _, txt := range []string{"Model", "Sol", "Region", "US West"} {
					r, ok := h.Find(txt)
					if !ok || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 || r.X+r.W > 421 {
						t.Fatalf("text %q escaped or broke layout: ok=%v rect=%+v", txt, ok, r)
					}
				}
			})
		}
	}
}
