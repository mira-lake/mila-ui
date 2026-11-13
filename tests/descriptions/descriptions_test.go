package descriptions_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"testing"
)

func TestDescriptionsResponsivePairsAndFullWidth(t *testing.T) {
	for _, width := range []int{280, 760} {
		modelValue := "Sol with a long caller-formatted model description that wraps across lines"
		items := []descriptions.DescriptionItem{{ID: "a", Label: "Model", Value: modelValue}, {ID: "b", Label: "Region", Value: "US West"}, {ID: "c", Label: "Note", Value: "Full row", FullWidth: true}}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				descriptions.Descriptions(c, descriptions.DescriptionsOptions{Items: items, MinColumnWidth: 240})
			})
		}, width, 600)
		model, _ := tt.Find("Model")
		region, _ := tt.Find("Region")
		note, _ := tt.Find("Note")
		if width == 280 && region.Y <= model.Y {
			t.Fatal("narrow container did not wrap whole field pairs")
		}
		if width == 760 && math.Abs(float64(region.Y-model.Y)) > 1 {
			t.Fatal("wide container did not share a row")
		}
		if note.Y <= region.Y || note.X != model.X {
			t.Fatalf("full-width field did not start its own row: %v %v %v", model, region, note)
		}
		for _, text := range []string{modelValue, "US West", "Full row"} {
			r, found := tt.Find(text)
			if !found || r.X < 16 || r.X+r.W > float32(width-16)+1 {
				t.Fatalf("%q escaped %d DIPs: %v", text, width, r)
			}
		}
	}
}

func TestDescriptionsExactUpdatesAndNativeContentIdentity(t *testing.T) {
	value := "85.7142857143 %"
	clicks := 0
	var rich ui.Handle
	items := func(c *ui.Context) []descriptions.DescriptionItem {
		return []descriptions.DescriptionItem{
			{ID: "rate", Label: "Rate", Value: value},
			{ID: "zero", Label: "Zero", Value: "0 Token"},
			{ID: "unknown", Label: "Cost", Value: "Unknown"},
			{ID: "empty", Label: "Empty", Value: ""},
			{ID: "rich", Label: "Native slot", Content: func() { ui.Button(c, "Native action").Bind(&rich).OnClick(func() { clicks++ }) }},
		}
	}
	var focused bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: "Readings", Compact: true, ValueEnd: true, Items: items(c)})
		})
		focused = rich.Focused(c)
	}, 320, 600)
	for _, text := range []string{value, "0 Token", "Unknown", "Empty"} {
		if !tt.HasText(text) {
			t.Fatalf("lost %q", text)
		}
	}
	word, _ := tt.Find("Unknown")
	for range 3 {
		tt.ClickAt(word.X+8, word.Y+word.H/2)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "Unknown" {
		t.Fatalf("native text copy failed: %q", tt.Clipboard())
	}
	if err := tt.Click("Native action"); err != nil {
		t.Fatal(err)
	}
	value = "99.0000000001 %"
	tt.Frame()
	if !focused || !tt.HasText(value) || clicks != 1 {
		t.Fatal("refresh lost current data or native content focus")
	}
	if n, ok := tt.AccessByRole(ui.RoleList, "Readings"); !ok || n.Bounds.W <= 0 {
		t.Fatal("missing native list semantics")
	}
}

func TestDescriptionsLongContentAndVerticalOrder(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, bordered := range []bool{false, true} {
			t.Run(fmt.Sprintf("vertical=%v/bordered=%v", vertical, bordered), func(t *testing.T) {
				path := "/workspace/project/a-very-long-unbroken-component-name/description-list"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Padding(12).Children(func() {
						descriptions.Descriptions(c, descriptions.DescriptionsOptions{Vertical: vertical, Bordered: bordered, Items: []descriptions.DescriptionItem{{ID: "path", Label: "Workspace", Value: path, Detail: "Caller-provided location"}, {ID: "next", Label: "Next", Value: "Ready"}}})
					})
				}, 280, 700)
				labelText, _ := tt.AccessByRole(ui.RoleText, "Workspace")
				label := labelText.Bounds
				value, ok := tt.Find(path)
				next, _ := tt.Find("Next")
				if !ok || value.H < 35 || value.X+value.W > 269 || next.Y < value.Y+value.H {
					t.Fatalf("long content overlapped or escaped: %v %v", value, next)
				}
				if !vertical && math.Abs(float64(value.Y-label.Y)) > 1 {
					t.Fatalf("long field label did not align to the first line: label=%v value=%v", label, value)
				}
				if vertical && value.Y <= label.Y {
					t.Fatal("vertical field lost reading order")
				}
			})
		}
	}
}
