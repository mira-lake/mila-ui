package meter_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func contextTestSnapshot() meter.ContextSnapshot {
	return meter.ContextSnapshot{Ref: meter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"}, Scope: "程序 · 会话", Basis: "最近确认快照", At: "14:30 +08:00", Body: "原生仅提供统计", Percent: "46.4%", Used: meter.ContextAmount{Known: true, Amount: 464, Text: "464"}, Window: meter.ContextAmount{Known: true, Amount: 1000, Text: "1000"}, Remaining: meter.ContextAmount{Known: true, Amount: 536, Text: "536"}, CategoriesComparable: true, Readable: true, Categories: []meter.ContextCategory{{ID: "tools", Name: "工具定义", Value: meter.ContextAmount{Known: true, Amount: 100, Text: "≈100", Quality: "估算"}, Percent: "10%", Readable: true}}}
}
func TestContextRatio(t *testing.T) {
	for _, tc := range []struct {
		name          string
		used, window  float64
		uk, wk, valid bool
		ratio         float64
	}{
		{"near half", 464, 1000, true, true, true, .464}, {"zero", 0, 1000, true, true, true, 0}, {"unknown use", 464, 1000, false, true, false, 0}, {"unknown window", 464, 1000, true, false, false, 0}, {"no window", 464, 0, true, true, false, 0}, {"NaN", math.NaN(), 1000, true, true, false, 0}, {"infinite window", 464, math.Inf(1), true, true, false, 0}, {"negative use", -1, 1000, true, true, false, 0}, {"over window", 1100, 1000, true, true, true, 1.1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := contextTestSnapshot()
			v.Used.Amount = tc.used
			v.Window.Amount = tc.window
			v.Used.Known = tc.uk
			v.Window.Known = tc.wk
			r, ok := meter.ContextRatio(v)
			if ok != tc.valid || r != tc.ratio {
				t.Fatalf("ratio=%v/%v want %v/%v", r, ok, tc.ratio, tc.valid)
			}
		})
	}
}

func TestContextRingUsesSharedOccupancyTone(t *testing.T) {
	tok := theme.TokensFor(theme.Theme(false))
	for _, tc := range []struct {
		used float64
		mark ui.Color
	}{{67, tok.Status.Success.Mark}, {82, tok.Status.Warning.Mark}, {95, tok.Status.Danger.Mark}, {110, tok.Status.Danger.Mark}} {
		used := tc.used
		v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: true, Amount: used}, Window: meter.ContextAmount{Known: true, Amount: 100}}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Padding(12).Children(func() { meter.ContextRing(c, v) })
		}, 80, 60)
		img, found := tt.Image(), false
		for y := 0; y < 40; y++ {
			for x := 0; x < 40; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				found = found || uint8(r>>8) == tc.mark.R && uint8(g>>8) == tc.mark.G && uint8(b>>8) == tc.mark.B
			}
		}
		if !found {
			t.Fatalf("ring did not use the shared tone at %v%%", used)
		}
	}
}

func TestContextRingUnknownDiffersFromKnownZero(t *testing.T) {
	for _, dark := range []bool{false, true} {
		skin := theme.Theme(dark)
		mark := theme.TokensFor(skin).Status.Neutral.Mark
		v := meter.ContextSnapshot{Window: meter.ContextAmount{Known: true, Amount: 100}}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(skin)
			ui.Row(c).Padding(12).Children(func() { meter.ContextRing(c, v) })
		}, 60, 60)
		unknown := tt.Image()
		v.Used.Known = true
		tt.Frame()
		zero := tt.Image()
		var gaps, marks int
		for y := 12; y < 12+int(theme.IconSmall); y++ {
			for x := 12; x < 12+int(theme.IconSmall); x++ {
				inZero, inUnknown := zero.RGBAAt(x, y), unknown.RGBAAt(x, y)
				if inZero != zero.RGBAAt(0, 0) && inUnknown == unknown.RGBAAt(0, 0) {
					gaps++
				}
				if inUnknown.R == mark.R && inUnknown.G == mark.G && inUnknown.B == mark.B {
					marks++
				}
			}
		}
		if gaps == 0 || marks == 0 {
			t.Fatalf("dark=%t: unavailable ring needs both visible marks and gaps, got %d marks and %d gaps", dark, marks, gaps)
		}
	}
}

func TestContextOriginalIntentAndUpdate(t *testing.T) {
	v := contextTestSnapshot()
	s := meter.NewContextCapacityState(v)
	var reads []meter.ContextRead
	var callback func(meter.ContextRead) = func(r meter.ContextRead) { reads = append(reads, r) }
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() { meter.ContextCapacity(c, s, callback) })
	}, 390, 844)
	for range 4 {
		tt.Frame()
	}
	if len(reads) != 0 {
		t.Fatal("render dispatched")
	}
	if err := tt.Click("上下文容量 46.4%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("464 / 1000") {
		t.Fatalf("missing Level 1 ratio quantity: %v", tt.Texts())
	}
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("536") {
		t.Fatal("missing Level 2 remaining quantity")
	}
	if err := tt.Click("查看完整上下文"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 1 || reads[0] != (meter.ContextRead{Ref: v.Ref}) {
		t.Fatalf("wrong full read: %+v", reads)
	}
	next := s.Snapshot()
	next.Used.Text = "464.0"
	if !s.Update(v.Ref, next) {
		t.Fatal("same snapshot rejected")
	}
	tt.Frame()
	if !s.Expanded() {
		t.Fatal("update reset disclosure")
	}
	if err := tt.Click("工具定义, ≈100, 估算, 10%"); err != nil {
		t.Fatal(err)
	}
	if reads[1] != (meter.ContextRead{Ref: v.Ref, Category: "tools"}) {
		t.Fatal("wrong category intent")
	}
	next.Ref.Snapshot = "2"
	next.Ref.Request = "latest"
	next.Categories[0].ID = "messages"
	if !s.Update(v.Ref, next) {
		t.Fatal("new snapshot rejected")
	}
	if s.Update(v.Ref, v) {
		t.Fatal("obsolete update accepted")
	}
	other := next
	other.Ref.Window = "new-window"
	if s.Update(next.Ref, other) {
		t.Fatal("window crossed")
	}
	other = next
	other.Ref.Session = "other"
	if s.Update(next.Ref, other) {
		t.Fatal("session crossed")
	}
	next.Categories[0].Name = "mutated"
	if s.Snapshot().Categories[0].Name == "mutated" {
		t.Fatal("borrowed categories")
	}
	var latestReads []meter.ContextRead
	callback = func(r meter.ContextRead) { latestReads = append(latestReads, r) }
	tt.Frame()
	if err := tt.Click("工具定义, ≈100, 估算, 10%"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 2 || len(latestReads) != 1 || latestReads[0] != (meter.ContextRead{Ref: next.Ref, Category: "messages"}) {
		t.Fatalf("replacement did not use the displayed ref and current host callback: old=%+v current=%+v", reads, latestReads)
	}
	callback = nil
	tt.Frame()
	if tt.HasText("查看完整上下文") {
		t.Fatal("nil Read callback must hide full-context button instead of showing a disabled button")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open() {
		t.Fatal("Escape did not dismiss")
	}
	if err := tt.Click("上下文容量 46.4%"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	tt.Frame()
	if s.Open() || !s.Expanded() {
		t.Fatal("host dismissal did not preserve disclosure preference")
	}
}

func TestContextIndependentReadingCapabilities(t *testing.T) {
	v := contextTestSnapshot()
	v.Readable = false
	s := meter.NewContextCapacityState(v)
	var reads []meter.ContextRead
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacity(c, s, func(r meter.ContextRead) { reads = append(reads, r) })
	}, 390, 844)
	if err := tt.Click("上下文容量 46.4%"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if tt.HasText("查看完整上下文") {
		t.Fatal("unavailable full reading button should be omitted")
	}
	if err := tt.Click("工具定义, ≈100, 估算, 10%"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 1 || reads[0].Category != "tools" {
		t.Fatal("independent category reading blocked")
	}
}

func TestContextCapacityKeyboardDismissRestoresAnchorAndSettles(t *testing.T) {
	s := meter.NewContextCapacityState(contextTestSnapshot())
	show := true
	var anchorFocused bool
	var reads []meter.ContextRead
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Children(func() {
			if show {
				c.Key("capacity")
				meter.ContextCapacity(c, s, func(r meter.ContextRead) { reads = append(reads, r) })
			}
			c.Key("other")
			ui.Button(c, "Next control").AlignSelf(ui.End)
		})
		anchorFocused = s.AnchorFocused(c)
	}, 540, 600)
	assertPopupState := func(open bool) {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, "上下文容量 46.4%")
		if !ok || trigger.HasPopup != ui.PopupDialog || trigger.Expanded != open {
			t.Fatalf("capacity trigger accessibility state while open=%t: %+v", open, trigger)
		}
	}
	assertPopupState(false)
	tt.Key(0, ui.KeyTab)
	if !anchorFocused {
		t.Fatal("Tab did not reach the capacity trigger")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !s.Open() || tt.FramePending() {
		t.Fatal("opened popup failed to settle")
	}
	assertPopupState(true)
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("查看完整上下文"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 1 || !tt.Focused("查看完整上下文") || anchorFocused {
		t.Fatal("the reading action was not activated and focused in the popup")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open() || !anchorFocused || tt.FramePending() {
		t.Fatalf("dismissal left open=%t, anchor focused=%t, pending frame=%t", s.Open(), anchorFocused, tt.FramePending())
	}
	assertPopupState(false)
	tt.Key(0, ui.KeyEnter)
	if !s.Open() {
		t.Fatal("restored trigger could not reopen the popup")
	}
	if err := tt.Click("Next control"); err != nil {
		t.Fatal(err)
	}
	if s.Open() || !tt.Focused("Next control") {
		t.Fatal("light dismissal did not let the outside control receive focus")
	}
	show = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("46.4%") || anchorFocused || tt.FramePending() {
		t.Fatal("unmounted capacity remained visible, focused, or active")
	}
	show = true
	tt.Frame()
	assertPopupState(false)
}

func TestContextTrackUsesWindowWithoutNormalizingEstimates(t *testing.T) {
	v := contextTestSnapshot()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).FillWidth().Children(func() { meter.ContextCapacityTrack(c, v) })
	}, 1000, 80)
	// The estimate is 100/1000, while native usage is 464/1000. Inspect the
	// painted capacity, not just the input helper, to catch stretching/double count.
	accent := tt.Image().At(50, 4)
	base := tt.Image().At(200, 4)
	if accent == base {
		t.Fatal("estimate was normalized, duplicated, or not painted")
	}
	if tt.Image().At(460, 4) != base {
		t.Fatal("native total added to estimate")
	}
	v.Categories = nil
	tt.Frame()
	if tt.Image().At(200, 4) == base {
		t.Fatal("native fallback capacity missing")
	}
	v.Window.Known = false
	tt.Frame()
	if !tt.HasText("占用比例未知") || tt.Image().At(50, 4) != base {
		t.Fatal("unknown denominator must retain an empty rail with an unavailable reading")
	}
}

func TestContextShortScreenAndLongChinese(t *testing.T) {
	v := contextTestSnapshot()
	v.Detail = "长中文补充说明：这是为了核对较短窗口中的完整说明与可达入口，不应裁掉必要操作或改成另一个浮层"
	s := meter.NewContextCapacityState(v)
	reads := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Children(func() { meter.ContextCapacity(c, s, func(meter.ContextRead) { reads++ }) })
	}, 390, 320)
	if err := tt.Click("上下文容量 46.4%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Scroll(200, 200, 0, 500)
	tt.Frame()
	if err := tt.Click("查看完整上下文"); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatal("short screen reading action unreachable")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if s.Open() {
		t.Fatal("short screen Escape failed")
	}
}

func TestContextCapacityWithCompactTooltipPlacementAndActiveFill(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			checkCompactTooltipPlacementAndActiveFill(t, mode)
		})
	}
}

func checkCompactTooltipPlacementAndActiveFill(t *testing.T, mode theme.AppearanceMode) {
	t.Helper()
	v := contextTestSnapshot()
	s := meter.NewContextCapacityState(v)
	skin := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
	var reads []meter.ContextRead
	var rowBounds ui.Rect
	var anchorFocused bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(skin)
		ui.Column(c).Fill().Justify(ui.End).Padding(12).Children(func() {
			row := ui.Row(c).FillWidth().Height(44).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				c.Key("compact-capacity")
				meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
					Read:      func(r meter.ContextRead) { reads = append(reads, r) },
					Compact:   true,
					Placement: surface.PlacementAboveEnd,
				})
			})
			rowBounds = row.Bounds()
		})
		anchorFocused = s.AnchorFocused(c)
	}, 400, 360)
	tt.SetLocale("en")
	tt.Frame()

	// Compact mode shows ring only without inline percentage text.
	if _, found := tt.Find("46.4%"); found {
		t.Fatal("compact capacity rendered inline percentage text")
	}
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Context capacity 46.4%")
	if !ok {
		t.Fatal("compact capacity trigger missing")
	}
	if math.Abs(float64(trigger.Bounds.W-28)) > 1 || math.Abs(float64(trigger.Bounds.H-28)) > 1 {
		t.Fatalf("compact trigger bounds = %+v, want 28x28", trigger.Bounds)
	}
	// Removing hardcoded AlignSelf(ui.Start) lets the trigger center in a 44-DIP toolbar row.
	wantY := rowBounds.Y + (rowBounds.H-trigger.Bounds.H)/2
	if math.Abs(float64(trigger.Bounds.Y-wantY)) > 1 {
		t.Fatalf("trigger not vertically centered in 44-DIP row: trigger=%+v row=%+v", trigger.Bounds, rowBounds)
	}
	sampleX, sampleY := int(trigger.Bounds.X+trigger.Bounds.W/2), int(trigger.Bounds.Y+trigger.Bounds.H-3)
	initialBg := tt.Image().RGBAAt(sampleX, sampleY)

	// Hovering the compact ring shows an occupancy tooltip.
	tt.Move(trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2)
	tt.Advance(time.Second)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "46.4%") || !strings.Contains(tip.Name, "464 / 1000") {
		t.Fatalf("compact hover tooltip = %+v (found=%v), want percentage and amounts", tip, ok)
	}

	// Open the popover and check active background fill and upward placement.
	if err := tt.Click("Context capacity 46.4%"); err != nil {
		t.Fatal(err)
	}
	// Move pointer away so active fill comes from s.open rather than hover.
	tt.Move(2, 2)
	tt.Advance(time.Second)
	trigger, _ = tt.AccessByRole(ui.RoleButton, "Context capacity 46.4%")
	if !s.Open() || !trigger.Expanded {
		t.Fatalf("compact trigger did not expose its open state: %+v", trigger)
	}
	activeBg := tt.Image().RGBAAt(sampleX, sampleY)
	if activeBg == initialBg {
		t.Fatalf("open trigger has its idle background: %v", activeBg)
	}
	// Light mode composites the floating shadow over the trigger. The
	// shadow-free OLED popover isolates the actual pressed fill.
	if mode == theme.AppearanceBlack && (activeBg.R != skin.SurfacePressed.R || activeBg.G != skin.SurfacePressed.G || activeBg.B != skin.SurfacePressed.B) {
		t.Fatalf("open trigger background = %v, want SurfacePressed %v", activeBg, skin.SurfacePressed)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("compact capacity popover missing")
	}
	if popup.Bounds.Y < 11.5 || popup.Bounds.Y+popup.Bounds.H > trigger.Bounds.Y-3.5 {
		t.Fatalf("expected upward capacity popover above %+v, got %+v", trigger.Bounds, popup.Bounds)
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("View full context"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 1 || reads[0] != (meter.ContextRead{Ref: v.Ref}) {
		t.Fatalf("compact popover read = %+v, want ref %+v", reads, v.Ref)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open() || !anchorFocused || tt.FramePending() {
		t.Fatalf("compact popover failed to dismiss/settle: open=%v focused=%v pending=%v", s.Open(), anchorFocused, tt.FramePending())
	}
	closedBg := tt.Image().RGBAAt(sampleX, sampleY)
	if closedBg != initialBg {
		t.Fatalf("closed trigger background = %v, want initial idle fill %v", closedBg, initialBg)
	}
}

func TestContextCapacityInspectionKeepsPopoverGeometry(t *testing.T) {
	for _, tc := range []struct {
		name, locale, trigger, label, track, caption, action string
		placement                                            surface.Placement
		width                                                int
	}{
		{"below", "zh-Hans", "上下文容量 46.4%", "上下文", "上下文 · 46.4% · 464 / 1000", "工具定义 · ≈100 · 10.0%", "压缩上下文", surface.PlacementBelowStart, 390},
		{"above", "en", "Context capacity 46.4%", "Context", "Context · 46.4% · 464 / 1000", "Tools · ≈100 · 10.0%", "Compact context", surface.PlacementAboveEnd, 270},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := contextTestSnapshot()
			v.Categories = append(v.Categories, meter.ContextCategory{
				ID: "messages", Name: "Messages", Value: meter.ContextAmount{Known: true, Amount: 364},
			})
			if tc.locale == "en" {
				v.Categories[0].Name = "Tools"
			}
			s := meter.NewContextCapacityState(v)
			tt := ui.NewTester(func(c *ui.Context) {
				column := ui.Column(c).Fill().Padding(12)
				if tc.placement == surface.PlacementAboveEnd {
					column.Justify(ui.End)
				}
				column.Children(func() {
					meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
						Compact: tc.placement == surface.PlacementAboveEnd, Placement: tc.placement, OnCompact: func() {},
					})
				})
			}, tc.width, 430)
			tt.SetLocale(tc.locale)
			tt.Frame()
			if err := tt.Click(tc.trigger); err != nil {
				t.Fatal(err)
			}
			tt.Move(1, 1)
			tt.Advance(time.Second)
			bounds := func(role ui.Role, name string) ui.Rect {
				t.Helper()
				info, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q: %v", name, tt.Texts())
				}
				return info.Bounds
			}
			popup := bounds(ui.RolePopup, "")
			track := bounds(ui.RoleMeter, tc.track)
			action := bounds(ui.RoleButton, tc.action)
			if slices.Contains(tt.Texts(), tc.label) || tt.HasText(tc.caption) {
				t.Fatalf("idle header contains a caption: %v", tt.Texts())
			}
			for _, x := range []float32{track.X + 3, 1, track.X + 3, 1} {
				tt.Move(x, track.Y+track.H/2)
				tt.Advance(time.Second)
				if tt.HasText(tc.caption) != (x != 1) {
					t.Fatalf("caption visibility for x=%g: %v", x, tt.Texts())
				}
				if bounds(ui.RolePopup, "") != popup || bounds(ui.RoleMeter, tc.track) != track || bounds(ui.RoleButton, tc.action) != action {
					t.Fatalf("inspection moved the popup, track or compact action at x=%g", x)
				}
			}
		})
	}
}

func TestContextCapacityTwoStageQuickCompactAutoCloseAndCompacting(t *testing.T) {
	v := meter.ContextSnapshot{
		Ref:                  meter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"},
		Used:                 meter.ContextAmount{Known: true, Amount: 134000, Text: "134k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 50000, Text: "50k"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: "系统指令", Value: meter.ContextAmount{Known: true, Amount: 20000, Text: "20k"}},
			{ID: "files", Name: "引用文件", Value: meter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}},
			{ID: "history", Name: "对话历史", Value: meter.ContextAmount{Known: true, Amount: 42000, Text: "42k"}},
			{ID: "tools", Name: "工具输出", Value: meter.ContextAmount{Known: true, Amount: 24000, Text: "24k"}},
		},
	}
	buf := meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
	s := meter.NewContextCapacityState(v)
	compacts := 0
	compacting := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
				Buffer:     &buf,
				Compacting: compacting,
				OnCompact:  func() { compacts++ },
			})
		})
	}, 420, 640)

	if err := tt.Click("上下文容量 67.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)

	// Level 1: compact hero + ratio + segmented track + footer actions, no defensive prose or dead read button.
	texts := tt.Texts()
	if !tt.HasText("134k / 200k") || !tt.HasText("展开明细") || !tt.HasText("压缩上下文") {
		t.Fatalf("missing Level 1 chrome: %v", texts)
	}
	if tt.HasText("查看完整上下文") || slices.Contains(texts, "剩余可用") || slices.Contains(texts, "50k") || slices.Contains(texts, "系统指令") || tt.HasText("收起明细") || s.Expanded() {
		t.Fatalf("Level 1 leaked Level 2 or disabled read button: %v", texts)
	}

	// Level 2: expand breakdown + reserve buffer + remaining.
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	texts = tt.Texts()
	for _, want := range []string{"收起明细", "系统指令", "引用文件", "对话历史", "工具输出", "预留缓冲", "16k", "剩余可用", "50k"} {
		if !slices.Contains(texts, want) {
			t.Fatalf("Level 2 missing %q in %v", want, texts)
		}
	}

	// Clicking 压缩上下文 invokes OnCompact and automatically closes the popover.
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if compacts != 1 {
		t.Fatalf("compacts = %d, want 1", compacts)
	}
	if s.Open() {
		t.Fatal("clicking quick compact did not automatically close the popover")
	}

	// While Compaction is Running, reopening the popover shows compacting badge + PixelButton busy label and ignores clicks.
	compacting = true
	if err := tt.Click("上下文容量 67.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("正在压缩") || !tt.HasText("正在生成摘要") {
		t.Fatalf("expected reopened compacting badge and PixelButton busy label, got %v", tt.Texts())
	}
	_ = tt.Click("正在生成摘要")
	if compacts != 1 || !s.Open() {
		t.Fatalf("compacting button should remain disabled: compacts=%d open=%v", compacts, s.Open())
	}
}

func TestContextCapacitySiblingInstancesDoNotCollide(t *testing.T) {
	s1 := meter.NewContextCapacityState(meter.ContextSnapshot{
		Ref:    meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "1"},
		Used:   meter.ContextAmount{Known: true, Amount: 40, Text: "40k"},
		Window: meter.ContextAmount{Known: true, Amount: 100, Text: "100k"},
	})
	s2 := meter.NewContextCapacityState(meter.ContextSnapshot{
		Ref:    meter.ContextRef{Program: "p", Session: "s2", Window: "w2", Snapshot: "1"},
		Used:   meter.ContextAmount{Known: true, Amount: 85, Text: "85k"},
		Window: meter.ContextAmount{Known: true, Amount: 100, Text: "100k"},
	})

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(16).Gap(12).Children(func() {
			c.Key("first")
			meter.ContextCapacity(c, s1, nil)
			c.Key("second")
			meter.ContextCapacity(c, s2, nil)
		})
	}, 480, 400)

	if err := tt.Click("上下文容量 85.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if s1.Open() || !s2.Open() || !tt.HasText("85k / 100k") {
		t.Fatalf("sibling capacity popovers collided: s1.open=%v s2.open=%v", s1.Open(), s2.Open())
	}
}

func TestContextCapacityLevel1ReadIconAndCompactingRingMotion(t *testing.T) {
	ref := meter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1"}
	high := meter.ContextSnapshot{
		Readable: true,
		Ref:      ref,
		Used:     meter.ContextAmount{Known: true, Amount: 164000, Text: "164k"},
		Window:   meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
	}
	low := high
	low.Used = meter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}
	s := meter.NewContextCapacityState(high)
	compaction := meter.ContextCompaction{}
	var reads []meter.ContextRead

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Padding(16).Children(func() {
			meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
				Compact:    true,
				Compaction: compaction,
				Read:       func(r meter.ContextRead) { reads = append(reads, r) },
				OnCompact: func() {
					compaction = meter.ContextCompaction{ID: "c-1", Phase: meter.ContextCompactionRunning}
				},
			})
		})
	}, 420, 420)

	// Open popover and click View full context directly from Level 1 (without expanding details).
	if err := tt.Click("上下文容量 82.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if s.Expanded() {
		t.Fatal("popover should start collapsed at Level 1")
	}
	if err := tt.Click("查看完整上下文"); err != nil {
		t.Fatalf("Level 1 missing direct View full context icon button: %v", err)
	}
	if len(reads) != 1 || reads[0].Category != "" || reads[0].Ref != ref {
		t.Fatalf("direct Level 1 read icon failed: %+v", reads)
	}

	// Trigger compact: closes popover and animates the compact ring continuously while Running.
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.Open() || compaction.Phase != meter.ContextCompactionRunning || !tt.FramePending() {
		t.Fatalf("compacting waiting animation did not activate: open=%v phase=%v pending=%v", s.Open(), compaction.Phase, tt.FramePending())
	}
	img1 := tt.Image()
	tt.Advance(240 * time.Millisecond)
	img2 := tt.Image()
	if bytesEqualImage(img1.Pix, img2.Pix) {
		t.Fatal("compacting ring did not animate across frames while waiting")
	}

	// Complete compaction: drop occupancy 82% -> 24%; ring smoothly retracts and settles cleanly.
	compaction.Phase = meter.ContextCompactionDone
	compaction.Released = meter.ContextAmount{Known: true, Amount: 116000, Text: "116k"}
	if !s.Update(ref, low) {
		t.Fatal("failed to update snapshot after compaction")
	}
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("ring did not schedule smooth retraction animation when usage dropped")
	}
	midImg := tt.Image()
	tt.Advance(1800 * time.Millisecond)
	endImg := tt.Image()
	if bytesEqualImage(midImg.Pix, endImg.Pix) {
		t.Fatal("ring did not visibly retract from high to low occupancy")
	}
	if tt.FramePending() {
		t.Fatal("ring kept requesting frames after retraction and settle pulse completed")
	}
}

func bytesEqualImage(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCapacityPopoverKeepsTrueOverageReading(t *testing.T) {
	v := meter.ContextSnapshot{
		Used:   meter.ContextAmount{Known: true, Amount: 125},
		Window: meter.ContextAmount{Known: true, Amount: 100},
	}
	s := meter.NewContextCapacityState(v)
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{ReduceMotion: true})
	}, 450, 400)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 125.0%"); err != nil {
		t.Fatal(err)
	}
	name := "Context · 125.0% · 125 / 100"
	rail, ok := tt.AccessByRole(ui.RoleMeter, name)
	if !ok {
		t.Fatalf("missing capacity reading %q", name)
	}
	tt.Move(rail.Bounds.X+4, rail.Bounds.Y+rail.Bounds.H/2)
	if got := tt.HasText("Used · 125 · 125.0%"); !got {
		t.Errorf("overage inspection lost the real amount or share: %v", tt.Texts())
	}
	if rail.Now != 125 || rail.Max != 125 {
		t.Errorf("overage accessibility range reported %.1f / %.1f, want 125 / 125", rail.Now, rail.Max)
	}
}

func TestCapacityPopoverInvalidReserveLeavesBudgetUnclassified(t *testing.T) {
	v := meter.ContextSnapshot{
		Used:      meter.ContextAmount{Known: true, Amount: 70},
		Window:    meter.ContextAmount{Known: true, Amount: 100},
		Remaining: meter.ContextAmount{Known: true, Amount: 30},
	}
	buffer := meter.ContextAmount{Known: true, Amount: 120}
	s := meter.NewContextCapacityState(v)
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{Buffer: &buffer, ReduceMotion: true})
	}, 450, 400)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 70.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 70.0% · 70 / 100")
	if !ok {
		t.Fatal("missing capacity rail")
	}
	tt.Move(rail.Bounds.X+rail.Bounds.W*.85, rail.Bounds.Y+rail.Bounds.H/2)
	if tt.HasText("Remaining · 30 · 30.0%") {
		t.Fatalf("contradictory budget exposed an interactive free segment: %v", tt.Texts())
	}
}

func TestCapacityPopoverDoesNotPlotReserveOverIndependentEstimate(t *testing.T) {
	v := meter.ContextSnapshot{
		Used:                 meter.ContextAmount{Known: true, Amount: 20},
		Window:               meter.ContextAmount{Known: true, Amount: 100},
		CategoriesComparable: true,
		CategoriesEstimated:  true,
		Categories: []meter.ContextCategory{{
			ID: "tools", Name: "Tools", Value: meter.ContextAmount{Known: true, Amount: 90},
		}},
	}
	buffer := meter.ContextAmount{Known: true, Amount: 30}
	s := meter.NewContextCapacityState(v)
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
			Buffer: &buffer, ReserveLabel: "Output reserve", ReduceMotion: true,
		})
	}, 450, 400)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 20.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 20.0% · 20 / 100")
	if !ok {
		t.Fatal("missing capacity rail")
	}
	y := rail.Bounds.Y + rail.Bounds.H/2
	tt.Move(rail.Bounds.X+rail.Bounds.W*.75, y)
	if !tt.HasText("Tools · 90 · 90.0%") {
		t.Fatalf("independent estimate did not retain its width: %v", tt.Texts())
	}
	tt.Move(rail.Bounds.X+rail.Bounds.W*.95, y)
	if tt.HasText("Output reserve · 30 · 30.0%") {
		t.Fatalf("overflowing reserve was rendered alongside the estimate: %v", tt.Texts())
	}
}

func TestCapacityPopoverDoesNotChartNonzeroBreakdownAgainstKnownZero(t *testing.T) {
	v := meter.ContextSnapshot{
		Used:   meter.ContextAmount{Known: true, Amount: 0},
		Window: meter.ContextAmount{Known: true, Amount: 1e-9, Text: "1 nano-unit"},
		// The category fills half the window but is within 1e-9 of Used in
		// absolute terms. Comparison must be relative to observed usage.
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{{
			ID: "tools", Name: "Tools", Value: meter.ContextAmount{Known: true, Amount: 5e-10, Text: "0.5 nano-unit"},
		}},
	}
	s := meter.NewContextCapacityState(v)
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{ReduceMotion: true})
	}, 450, 400)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 0.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 0.0% · 0 / 1 nano-unit")
	if !ok {
		t.Fatal("missing known-zero rail")
	}
	tt.Move(rail.Bounds.X+rail.Bounds.W*.25, rail.Bounds.Y+rail.Bounds.H/2)
	if tt.HasText("Tools · 0.5 nano-unit · 50.0%") {
		t.Fatalf("positive category occupied a known-zero rail: %v", tt.Texts())
	}
}

func TestCapacityPopoverNarrowFooterKeepsWholeAction(t *testing.T) {
	v := contextTestSnapshot()
	s := meter.NewContextCapacityState(v)
	calls := 0
	const width = 215
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacityWith(c, s, meter.ContextCapacityOptions{
			Read: func(meter.ContextRead) {}, OnCompact: func() { calls++ },
		})
	}, width, 450)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 46.4%"); err != nil {
		t.Fatal(err)
	}
	popup, popupOK := tt.AccessByRole(ui.RolePopup, "")
	compact, compactOK := tt.AccessByRole(ui.RoleButton, "Compact context")
	if !popupOK || !compactOK || compact.Bounds.W < 148 || compact.Bounds.X+compact.Bounds.W > popup.Bounds.X+popup.Bounds.W || compact.Bounds.X+compact.Bounds.W > width {
		t.Fatalf("compact action clipped at narrow width: popup=%+v action=%+v", popup.Bounds, compact.Bounds)
	}
	if err := tt.Click("Compact context"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || s.Open() {
		t.Fatalf("narrow compact action: calls=%d open=%v", calls, s.Open())
	}
}

func TestCapacityPopoverReceiptStaysWithOriginalState(t *testing.T) {
	v := meter.ContextSnapshot{
		Used:      meter.ContextAmount{Known: true, Amount: 40},
		Window:    meter.ContextAmount{Known: true, Amount: 100},
		Remaining: meter.ContextAmount{Known: true, Amount: 60},
		Ref:       meter.ContextRef{Session: "first"},
	}
	first := meter.NewContextCapacityState(v)
	v.Ref.Session = "second"
	second := meter.NewContextCapacityState(v)
	state := first
	options := meter.ContextCapacityOptions{
		Compaction: meter.ContextCompaction{Phase: meter.ContextCompactionFailed, Detail: "First session failed"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		meter.ContextCapacityWith(c, state, options)
	}, 450, 400)
	tt.SetLocale("en")
	openDetails := func() {
		t.Helper()
		for _, label := range []string{"Context capacity 40.0%", "Details"} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		remaining, ok := tt.Find("Remaining")
		if !ok {
			t.Fatal("remaining row is missing")
		}
		tt.Move(remaining.X+remaining.W/2, remaining.Y+remaining.H/2)
		tt.Advance(time.Second)
	}
	openDetails()
	if !tt.HasText("First session failed") {
		t.Fatal("first state's receipt is missing")
	}
	first.Close()
	tt.Move(1, 1)
	state = second
	options.Compaction = meter.ContextCompaction{}
	tt.Frame()
	openDetails()
	if tt.HasText("First session failed") {
		t.Fatal("replacement state showed the previous session's receipt")
	}
}
