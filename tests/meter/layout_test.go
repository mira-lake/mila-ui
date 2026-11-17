package meter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
)

func TestUsageMeterSplitLayoutLinksInspectionAcrossDisclosure(t *testing.T) {
	open := true
	o := usageMotionOptions()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(380).Padding(16).Children(func() {
			o.Layout = func(overview, breakdown func()) {
				card.ExpandableCard(c, &open, card.ExpandableCardOptions{
					Title: "Resources", OverviewStyle: card.OverviewStrip, Overview: overview,
				}, breakdown)
			}
			meterui.UsageMeter(c, o)
		})
	}, 420, 450)
	tt.Advance(time.Second)
	track, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing capacity track")
	}
	// The span and the detail have the same accessible name. Their visible
	// legend text identifies the detail for the two-direction pointer check.
	d, ok := tt.Find("Documents")
	if !ok || d.Y <= track.Bounds.Y+track.Bounds.H {
		t.Fatal("breakdown is not separately placed below the summary track")
	}
	k, ok := tt.Find("Cache")
	if !ok {
		t.Fatal("missing separately interactive breakdown")
	}
	b := track.Bounds
	docPointX, docPointY := b.X+b.W*.2, b.Y+b.H/2
	idleTrack := usagePixel(tt.Image(), docPointX, docPointY)
	dx, dy := d.X-2, d.Y+d.H/2
	idleLegend := usagePixel(tt.Image(), dx, dy)
	tt.Move(docPointX, docPointY)
	tt.Advance(time.Second)
	if !tt.HasText("Documents · 占额度 40.0%") || usagePixel(tt.Image(), dx, dy) == idleLegend {
		t.Fatal("track hover did not highlight its breakdown and reading")
	}
	tt.Move(k.X+k.W/2, k.Y+k.H/2)
	tt.Advance(time.Second)
	if !tt.HasText("Cache · 占额度 20.0%") || usagePixel(tt.Image(), docPointX, docPointY) == idleTrack {
		t.Fatal("breakdown hover did not update the summary and dim the other track")
	}
	tt.ClickAt(k.X+k.W/2, k.Y+k.H/2)
	if err := tt.Click("Resources"); err != nil {
		t.Fatal(err)
	}
	tt.Move(410, 440)
	tt.Advance(time.Second)
	if open || !tt.HasText("Cache · 占额度 20.0%") {
		t.Fatal("folding lost pinned breakdown inspection")
	}
	if span, ok := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); !ok || !span.Focusable || !span.Checked {
		t.Fatal("folded pinned span is missing from the native accessibility tree")
	}
	if err := tt.Click("Resources"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if cache, ok := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); !ok || !cache.Checked {
		t.Fatal("opening details lost the native checked inspection state")
	}
	tt.ClickAt(k.X+k.W/2, k.Y+k.H/2)
	tt.ClickAt(k.X+k.W/2, k.Y+k.H/2)
	tt.Move(410, 440)
	tt.Key(0, ui.KeyEscape)
	if !open || !tt.HasText("60.0% 已使用") {
		t.Fatal("first Escape did not clear pinned inspection in its own region")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open || !tt.Focused("Resources") {
		t.Fatal("second Escape did not fold and restore disclosure focus")
	}
}

func TestUsageMeterSplitLayoutKeepsUnknownAndMismatchSemantics(t *testing.T) {
	o := usageMotionOptions()
	o.Unknown = true
	placements := 0
	o.Layout = func(overview, breakdown func()) { placements++; overview(); breakdown() }
	tt := ui.NewTester(func(c *ui.Context) { meterui.UsageMeter(c, o) }, 400, 400)
	if placements == 0 || !tt.HasText("用量未知") || tt.HasText("0.0") {
		t.Fatal("unknown data bypassed layout or fabricated a numeric amount")
	}
	o.Unknown = false
	o.Segments[0].Value = 7
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Documents, 7.0 GB"); ok {
		t.Fatal("mismatched categories acquired fabricated comparable geometry")
	}
	if !tt.HasText("7.0 GB") {
		t.Fatal("mismatched category amounts disappeared")
	}
}
