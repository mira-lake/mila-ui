package descriptions_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDescriptionsResponsivePairsAndFullWidth(t *testing.T) {
	for _, width := range []float32{280, 760} {
		modelValue := "Sol with a long caller-formatted model description that wraps across lines"
		items := []descriptions.DescriptionItem{
			{ID: "a", Label: prop.Str("Model"), Value: prop.Str(modelValue)},
			{ID: "b", Label: prop.Str("Region"), Value: prop.Str("US West")},
			{ID: "c", Label: prop.Str("Note"), Value: prop.Str("Full row"), FullWidth: true},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				descriptions.Descriptions(items, descriptions.Options{MinColumnWidth: 240})
			})
		}, testkit.WithSize(width, 600), testkit.WithMode(theme.AppearanceLight))

		model := h.MustFind("Model")
		region := h.MustFind("Region")
		note := h.MustFind("Note")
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
			r, found := h.Find(text)
			if !found || r.X < 16 || r.X+r.W > width-16+1 {
				t.Fatalf("%q escaped %.0f DIPs: %v", text, width, r)
			}
		}
	}
}

func TestInlineFieldsUseIntrinsicWidthsAndRespectFullRows(t *testing.T) {
	fields := []descriptions.DescriptionItem{
		{ID: "region", Label: prop.Str("Region"), Value: prop.Str("West")},
		{ID: "count", Label: prop.Str("Count"), Value: prop.Str("23")},
		{ID: "age", Label: prop.Str("Age"), Value: prop.Str("2 days")},
	}
	items := ui.NewSignalFunc(fields, nil)
	h := testkit.New(t, func() {
		descriptions.Descriptions(items, descriptions.Options{
			Inline: true, Compact: true, LabelWidth: 200, MinColumnWidth: 400,
		})
	}, testkit.WithSize(600, 200))

	region := h.MustAccessByRole(ui.RoleText, "Region").Bounds
	west := h.MustFind("West")
	count, age := h.MustFind("Count"), h.MustFind("Age")
	if gap := west.X - region.X - region.W; gap < 0 || gap > 10 || count.Y != region.Y || age.Y != region.Y || count.X >= 160 {
		t.Fatalf("expected natural field widths: %v %v %v %v", region, west, count, age)
	}
	full := fields[1]
	full.FullWidth = true
	items.Set([]descriptions.DescriptionItem{fields[0], full, fields[2]})
	h.Frame()
	count, age = h.MustFind("Count"), h.MustFind("Age")
	if count.Y <= region.Y || age.Y <= count.Y || count.X != region.X || age.X != region.X {
		t.Fatalf("full-width update did not isolate the field: %v %v %v", region, count, age)
	}
	items.Set(fields)
	h.Frame()
	if h.MustFind("Age").Y != region.Y {
		t.Fatal("field kept a full row after FullWidth was cleared")
	}
}

func TestInlineReadingKeepsShortLabelAndFillsPathRow(t *testing.T) {
	const path = "/notes/meeting.md"
	status := ui.NewSignal("Ready")
	h := testkit.New(t, func() {
		descriptions.Descriptions([]descriptions.DescriptionItem{
			{Label: prop.Str("Status"), Value: status.Get, SingleLine: true},
			{Label: prop.Str("File"), FullWidth: true, Content: func() {
				descriptions.PathValue(path, descriptions.PathValueOptions{})
			}},
			{Label: prop.Str("A much longer label than the available width"), Value: prop.Str("9"), SingleLine: true},
		}, descriptions.Options{Inline: true})
	}, testkit.WithSize(240, 160))
	before := h.MustAccessByRole(ui.RoleText, "Status").Bounds
	status.Set("Waiting for confirmation from all participants")
	h.Frame()
	after := h.MustAccessByRole(ui.RoleText, "Status").Bounds
	if after.W < before.W {
		t.Errorf("long value squeezed a short label: %v to %v", before, after)
	}
	file := h.MustFind(path)
	if file.W <= 0 || math.Abs(float64(file.X+file.W-240)) > 1 {
		t.Errorf("path did not fill the remaining row: %v", file)
	}
	if number := h.MustFind("9"); number.W <= 0 || number.X+number.W > 240 {
		t.Errorf("long label displaced its value: %v", number)
	}
}

func TestDescriptionsExactUpdatesAndNativeContentIdentity(t *testing.T) {
	valueSig := ui.NewSignal("85.7142857143 %")
	clicks := 0
	var rich ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			descriptions.Descriptions([]descriptions.DescriptionItem{
				{ID: "rate", Label: prop.Str("Rate"), Value: valueSig.Get},
				{ID: "zero", Label: prop.Str("Zero"), Value: prop.Str("0 Token")},
				{ID: "unknown", Label: prop.Str("Cost"), Value: prop.Str("Unknown")},
				{ID: "empty", Label: prop.Str("Empty")},
				{ID: "rich", Label: prop.Str("Native slot"), Content: func() {
					ui.Button("Native action").Ref(&rich).OnClick(func() { clicks++ })
				}},
			}, descriptions.Options{
				Label:    prop.Str("Readings"),
				Compact:  true,
				ValueEnd: true,
			})
		})
	}, testkit.WithSize(320, 600), testkit.WithMode(theme.AppearanceDark))

	for _, text := range []string{valueSig.Peek(), "0 Token", "Unknown", "Empty"} {
		if !h.HasText(text) {
			t.Fatalf("lost %q", text)
		}
	}
	word := h.MustFind("Unknown")
	pt := ui.Point{X: word.X + 8, Y: word.Y + word.H/2}
	h.PressButton(pt, 0, 3)
	h.ReleaseButton(pt, 0)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != "Unknown" {
		t.Fatalf("native text copy failed: %q", h.Clipboard())
	}
	h.MustClick("Native action")
	valueSig.Set("99.0000000001 %")
	h.Frame()
	if !h.Focused("Native action") || !ui.Untrack(rich.Focused) || !h.HasText(valueSig.Peek()) || clicks != 1 {
		t.Fatal("refresh lost current data or native content focus")
	}
	if n := h.MustAccessByRole(ui.RoleList, "Readings"); n.Bounds.W <= 0 {
		t.Fatal("missing native list semantics")
	}
}

func TestDescriptionsLongContentAndVerticalOrder(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, bordered := range []bool{false, true} {
			t.Run(fmt.Sprintf("vertical=%v/bordered=%v", vertical, bordered), func(t *testing.T) {
				path := "/workspace/project/a-very-long-unbroken-component-name/description-list"
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
						descriptions.Descriptions([]descriptions.DescriptionItem{
							{ID: "path", Label: prop.Str("Workspace"), Value: prop.Str(path), Detail: prop.Str("Caller-provided location")},
							{ID: "next", Label: prop.Str("Next"), Value: prop.Str("Ready")},
						}, descriptions.Options{
							Vertical: vertical,
							Bordered: bordered,
						})
					})
				}, testkit.WithSize(280, 700), testkit.WithMode(theme.AppearanceLight))

				labelText := h.MustAccessByRole(ui.RoleText, "Workspace")
				label := labelText.Bounds
				value, ok := h.Find(path)
				next := h.MustFind("Next")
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

func TestDescriptionsLiveThemeModeAndHighContrastSwitch(t *testing.T) {
	var root ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			root = descriptions.Descriptions([]descriptions.DescriptionItem{
				{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
				{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
			}, descriptions.Options{
				Label:      prop.Str("Specs"),
				Bordered:   true,
				LabelWidth: 110,
			})
		})
	}, testkit.WithSize(480, 200), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

	checkBorderAndDivider := func(opts theme.AppearanceOptions, expectOLEDColumnDivider bool) {
		t.Helper()
		h.SetAppearanceOptions(opts)
		tok := theme.ResolveOptions(opts, false)
		img := h.Image()
		rb := root.Bounds()

		midX := int(rb.X + rb.W/2)
		topY := int(rb.Y)
		wantEdge := tok.PanelBorder()
		if tok.Traits.StrokeElevation {
			wantEdge = tok.OLEDFrameBorder(theme.OLEDFrameRest)
		}
		wantEdge = wantEdge.Over(tok.Surface.Base)
		wantEdgeRGBA := color.RGBA{R: wantEdge.R, G: wantEdge.G, B: wantEdge.B, A: 255}
		if got := img.RGBAAt(midX, topY); got != wantEdgeRGBA {
			t.Fatalf("%+v: top border at (%d,%d) = %v, want %v", opts, midX, topY, got, wantEdgeRGBA)
		}

		labelRect := h.MustFind("Model")
		valueRect := h.MustFind("Sol")
		wantDiv := tok.Border.Quiet
		wantDiv = wantDiv.Over(tok.Surface.Canvas)
		wantDivRGBA := color.RGBA{R: wantDiv.R, G: wantDiv.G, B: wantDiv.B, A: 255}
		midY := int(valueRect.Y + valueRect.H/2)
		foundDivider := false
		for x := int(labelRect.X + 90); x < int(valueRect.X); x++ {
			if img.RGBAAt(x, midY) == wantDivRGBA {
				foundDivider = true
				break
			}
		}
		if foundDivider != expectOLEDColumnDivider {
			t.Fatalf("%+v: vertical OLED divider present=%v, want %v", opts, foundDivider, expectOLEDColumnDivider)
		}
	}

	checkBorderAndDivider(theme.AppearanceOptions{Mode: theme.AppearanceLight}, false)
	checkBorderAndDivider(theme.AppearanceOptions{Mode: theme.AppearanceDark}, false)
	checkBorderAndDivider(theme.AppearanceOptions{Mode: theme.AppearanceBlack}, true)
	checkBorderAndDivider(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}, true)
	checkBorderAndDivider(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}, false)
}
