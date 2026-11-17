package meter_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func readableSnapshot() meterui.ContextSnapshot {
	v := contextPanelSnapshot()
	v.CategoriesEstimated = true
	v.Categories = []meterui.ContextCategory{
		{ID: "tools", Name: "Tools", Value: meterui.ContextAmount{Known: true, Amount: 30}, Color: meterui.UsageColor(0)},
		{ID: "messages", Name: "Messages", Value: meterui.ContextAmount{Known: true, Amount: 20}, Color: meterui.UsageColor(2)},
	}
	return v
}

func TestContextUsageReadableCompositionIndependentOfNativeTotal(t *testing.T) {
	v, open := readableSnapshot(), true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(360).Children(func() { meterui.ContextUsage(c, v, &open) })
	}, 400, 600)
	label := "可读内容组成 · 粗估 · ≈ 50 / 100"
	track, ok := tt.AccessByRole(ui.RoleMeter, label)
	if !ok || track.Now != 50 || track.Max != 100 || !tt.HasText("60 / 100") || !tt.HasText("占窗口 50.0%") {
		t.Fatal("readable estimates replaced native occupancy or lost their own scope")
	}
	headline, ok := tt.AccessByRole(ui.RoleText, "60.0%")
	if !ok {
		t.Fatal("missing native occupancy percentage")
	}
	if tt.HasText("分类与总量未对齐") || !tt.HasText("窗口预算") {
		t.Fatal("readable estimates were reconciled with the native budget")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "剩余额度, 30, 30.0%"); ok {
		t.Fatal("native remaining capacity was made part of the readable composition")
	}
	b := track.Bounds
	// The second category starts at 30% of Window, not at 36% of Used or
	// 60% of the readable sum. Unfilled pixels are not an observed remainder.
	if got, want := usagePixel(tt.Image(), b.X+b.W*.35, b.Y+b.H/2), usagePixelColor(meterui.UsageColor(2)); got != want {
		t.Fatal("readable categories were rescaled to the native total or their own sum")
	}
	if got, want := usagePixel(tt.Image(), b.X+b.W*.75, b.Y+b.H/2), usagePixelColor(theme.Theme(false).Border); got != want {
		t.Fatal("unclassified window space lost its neutral track")
	}
	if row, ok := tt.AccessByRole(ui.RoleToggleButton, "Messages, ≈ 20, 20.0%"); !ok {
		t.Fatal("missing independently estimated category")
	} else {
		before := usagePixel(tt.Image(), b.X+b.W*.1, b.Y+b.H/2)
		tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
		tt.Advance(time.Second)
		if usagePixel(tt.Image(), b.X+b.W*.1, b.Y+b.H/2) == before {
			t.Fatal("readable row hover did not inspect the summary composition")
		}
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if folded, ok := tt.AccessByRole(ui.RoleMeter, label); !ok || open || folded.Bounds != b {
		t.Fatal("folding moved or hid the independent readable composition")
	}
	if folded, ok := tt.AccessByRole(ui.RoleText, "60.0%"); !ok || folded.Bounds != headline.Bounds {
		t.Fatal("folding moved or resized the native occupancy percentage")
	}
	x, y := b.X+b.W*.35, b.Y+b.H/2
	tt.Move(x, y)
	tt.Advance(time.Second)
	if !tt.HasText("Messages") || !tt.HasText("≈ 20") || !tt.HasText("60 / 100") {
		t.Fatal("a folded segment did not show its own estimate alongside native occupancy")
	}
	tt.ClickAt(x, y)
	tt.Move(b.X+b.W*.75, y)
	tt.Advance(time.Second)
	if open || !tt.HasText("Messages") {
		t.Fatal("pinning a folded segment did not retain its caption without opening the details")
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.HasText("占窗口 50.0%") {
		t.Fatal("clearing a pinned category did not restore the readable share")
	}
	v.Used.Known = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMeter, label); !ok || !tt.HasText("— / 100") {
		t.Fatal("unavailable native occupancy erased known readable estimates")
	}
	v.Used.Known, v.CategoriesEstimated = true, false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100"); !ok || !tt.HasText("分类与总量未对齐") {
		t.Fatal("the default decomposition silently accepted a mismatched partition")
	}
}

func usagePixelColor(c ui.Color) [4]uint32 {
	return [4]uint32{uint32(c.R) * 257, uint32(c.G) * 257, uint32(c.B) * 257, uint32(c.A) * 257}
}

func TestContextUsageReadableCompositionRequiresComparableKnownValues(t *testing.T) {
	for _, change := range []func(*meterui.ContextSnapshot){
		func(v *meterui.ContextSnapshot) { v.CategoriesComparable = false },
		func(v *meterui.ContextSnapshot) { v.Categories[0].Value.Known = false },
		func(v *meterui.ContextSnapshot) { v.Categories[0].Value.Amount = math.NaN() },
		func(v *meterui.ContextSnapshot) { v.Categories[0].Value.Amount = 90 },
		func(v *meterui.ContextSnapshot) { v.Window.Known = false },
	} {
		v := readableSnapshot()
		change(&v)
		tt := ui.NewTester(func(c *ui.Context) { meterui.ContextUsage(c, v, nil) }, 400, 600)
		if !tt.HasText("可读组成不可用") || !tt.HasText("≈ 20") {
			t.Fatal("invalid composition was fabricated or erased independent known rows")
		}
		if _, ok := tt.AccessByRole(ui.RoleMeter, ""); ok {
			t.Fatal("invalid readable estimates were replaced with a native-total chart")
		}
	}
}

func TestContextWindowReadableMapUsesItsOwnEstimate(t *testing.T) {
	v := readableSnapshot()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() { meterui.ContextWindow(c, v, meterui.ContextWindowOptions{}) })
	}, 400, 600)
	if track, ok := tt.AccessByRole(ui.RoleMeter, "可读内容组成 · 粗估 · ≈ 50 / 100"); !ok || track.Now != 50 || track.Max != 100 || !tt.HasText("60.0") {
		t.Fatal("the shared readable map claimed to represent native occupancy")
	}
}
