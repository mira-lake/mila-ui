package meter_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func contextTestSnapshot() meter.ContextSnapshot {
	return meter.ContextSnapshot{
		Ref:                  meter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"},
		Scope:                "程序 · 会话",
		Basis:                "最近确认快照",
		At:                   "14:30 +08:00",
		Body:                 "原生仅提供统计",
		Percent:              "46.4%",
		Used:                 meter.ContextAmount{Known: true, Amount: 464, Text: "464"},
		Window:               meter.ContextAmount{Known: true, Amount: 1000, Text: "1000"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 536, Text: "536"},
		CategoriesComparable: true,
		Readable:             true,
		Categories: []meter.ContextCategory{{
			ID:       "tools",
			Name:     "工具定义",
			Value:    meter.ContextAmount{Known: true, Amount: 100, Text: "≈100", Quality: "估算"},
			Percent:  "10%",
			Readable: true,
		}},
	}
}

func TestContextRatio(t *testing.T) {
	for _, tc := range []struct {
		name          string
		used, window  float64
		uk, wk, valid bool
		ratio         float64
	}{
		{"near half", 464, 1000, true, true, true, .464},
		{"zero", 0, 1000, true, true, true, 0},
		{"unknown use", 464, 1000, false, true, false, 0},
		{"unknown window", 464, 1000, true, false, false, 0},
		{"no window", 464, 0, true, true, false, 0},
		{"NaN", math.NaN(), 1000, true, true, false, 0},
		{"infinite window", 464, math.Inf(1), true, true, false, 0},
		{"negative use", -1, 1000, true, true, false, 0},
		{"over window", 1100, 1000, true, true, true, 1.1},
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
		mark s.Color
	}{
		{67, tok.Status.Success.Mark},
		{82, tok.Status.Warning.Mark},
		{95, tok.Status.Danger.Mark},
		{110, tok.Status.Danger.Mark},
	} {
		used := tc.used
		v := meter.ContextSnapshot{
			Used:   meter.ContextAmount{Known: true, Amount: used},
			Window: meter.ContextAmount{Known: true, Amount: 100},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() { meter.ContextRing(snapConst(v)) })
		}, testkit.WithSize(80, 60), testkit.WithMode(theme.AppearanceLight))
		img, found := h.Image(), false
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
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		skin := theme.Theme(dark)
		mark := theme.TokensFor(skin).Status.Neutral.Mark
		v := ui.NewSignalFunc(meter.ContextSnapshot{
			Window: meter.ContextAmount{Known: true, Amount: 100},
		}, nil)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12)).Children(func() { meter.ContextRing(v.Get) })
		}, testkit.WithSize(60, 60), testkit.WithMode(mode))
		tt := h.Tester
		unknown := tt.Image()
		next := v.Peek()
		next.Used.Known = true
		v.Set(next)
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
	st := meter.NewContextCapacityState(v)
	var reads []meter.ContextRead
	var latestReads []meter.ContextRead
	readMode := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.DynamicOn(readMode.Get, func(mode int) {
				var cb func(meter.ContextRead)
				switch mode {
				case 1:
					cb = func(r meter.ContextRead) { reads = append(reads, r) }
				case 2:
					cb = func(r meter.ContextRead) { latestReads = append(latestReads, r) }
				}
				meter.ContextCapacity(st, meter.ContextCapacityOptions{Read: cb})
			})
		})
	}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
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
	next := st.Snapshot()
	next.Used.Text = "464.0"
	if !st.Update(v.Ref, next) {
		t.Fatal("same snapshot rejected")
	}
	tt.Frame()
	if !st.Expanded() {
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
	if !st.Update(v.Ref, next) {
		t.Fatal("new snapshot rejected")
	}
	if st.Update(v.Ref, v) {
		t.Fatal("obsolete update accepted")
	}
	other := next
	other.Ref.Window = "new-window"
	if st.Update(next.Ref, other) {
		t.Fatal("window crossed")
	}
	other = next
	other.Ref.Session = "other"
	if st.Update(next.Ref, other) {
		t.Fatal("session crossed")
	}
	next.Categories[0].Name = "mutated"
	if st.Snapshot().Categories[0].Name == "mutated" {
		t.Fatal("borrowed categories")
	}
	readMode.Set(2)
	tt.Frame()
	if err := tt.Click("工具定义, ≈100, 估算, 10%"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 2 || len(latestReads) != 1 || latestReads[0] != (meter.ContextRead{Ref: next.Ref, Category: "messages"}) {
		t.Fatalf("replacement did not use the displayed ref and current host callback: old=%+v current=%+v", reads, latestReads)
	}
	readMode.Set(0)
	tt.Frame()
	if tt.HasText("查看完整上下文") {
		t.Fatal("nil Read callback must hide full-context button instead of showing a disabled button")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.Open() {
		t.Fatal("Escape did not dismiss")
	}
	if err := tt.Click("上下文容量 46.4%"); err != nil {
		t.Fatal(err)
	}
	st.Close()
	tt.Frame()
	if st.Open() || !st.Expanded() {
		t.Fatal("host dismissal did not preserve disclosure preference")
	}
}

func TestContextIndependentReadingCapabilities(t *testing.T) {
	v := contextTestSnapshot()
	v.Readable = false
	st := meter.NewContextCapacityState(v)
	var reads []meter.ContextRead
	h := testkit.New(t, func() {
		meter.ContextCapacity(st, meter.ContextCapacityOptions{
			Read: func(r meter.ContextRead) { reads = append(reads, r) },
		})
	}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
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
	st := meter.NewContextCapacityState(contextTestSnapshot())
	show := ui.NewSignal(true)
	var reads []meter.ContextRead
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Show(show.Get, func() {
				meter.ContextCapacity(st, meter.ContextCapacityOptions{
					Read: func(r meter.ContextRead) { reads = append(reads, r) },
				})
			})
			ui.Button("Next control").Style(s.AlignSelf(s.End))
		})
	}, testkit.WithSize(540, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	assertPopupState := func(open bool) {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, "上下文容量 46.4%")
		if !ok || trigger.HasPopup != ui.PopupDialog || trigger.Expanded != open {
			t.Fatalf("capacity trigger accessibility state while open=%t: %+v", open, trigger)
		}
	}
	assertPopupState(false)
	tt.Key(0, ui.KeyTab)
	if !st.AnchorFocused() {
		t.Fatal("Tab did not reach the capacity trigger")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !st.Open() || hasPendingWork(tt) {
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
	if len(reads) != 1 || !tt.Focused("查看完整上下文") || st.AnchorFocused() {
		t.Fatal("the reading action was not activated and focused in the popup")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.Open() || !st.AnchorFocused() || hasPendingWork(tt) {
		t.Fatalf("dismissal left open=%t, anchor focused=%t, pending=%t", st.Open(), st.AnchorFocused(), hasPendingWork(tt))
	}
	assertPopupState(false)
	tt.Key(0, ui.KeyEnter)
	if !st.Open() {
		t.Fatal("restored trigger could not reopen the popup")
	}
	if err := tt.Click("Next control"); err != nil {
		t.Fatal(err)
	}
	if st.Open() || !tt.Focused("Next control") {
		t.Fatal("light dismissal did not let the outside control receive focus")
	}
	show.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("46.4%") || st.AnchorFocused() || hasPendingWork(tt) {
		t.Fatal("unmounted capacity remained visible, focused, or active")
	}
	show.Set(true)
	tt.Frame()
	assertPopupState(false)
}

func TestContextTrackUsesWindowWithoutNormalizingEstimates(t *testing.T) {
	v := ui.NewSignalFunc(contextTestSnapshot(), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			meter.ContextCapacityTrack(v.Get)
		})
	}, testkit.WithSize(1000, 80), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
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
	next := v.Peek()
	next.Categories = nil
	v.Set(next)
	tt.Frame()
	if tt.Image().At(200, 4) == base {
		t.Fatal("native fallback capacity missing")
	}
	next = v.Peek()
	next.Window.Known = false
	v.Set(next)
	tt.Frame()
	if !tt.HasText("占用比例未知") || tt.Image().At(50, 4) != base {
		t.Fatal("unknown denominator must retain an empty rail with an unavailable reading")
	}
}

func TestContextShortScreenAndLongChinese(t *testing.T) {
	v := contextTestSnapshot()
	v.Detail = "长中文补充说明：这是为了核对较短窗口中的完整说明与可达入口，不应裁掉必要操作或改成另一个浮层"
	st := meter.NewContextCapacityState(v)
	reads := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			meter.ContextCapacity(st, meter.ContextCapacityOptions{
				Read: func(meter.ContextRead) { reads++ },
			})
		})
	}, testkit.WithSize(390, 320), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if err := tt.Click("上下文容量 46.4%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("展开明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Scroll(ui.Point{X: 200, Y: 200}, 0, 500)
	tt.Frame()
	if err := tt.Click("查看完整上下文"); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatal("short screen reading action unreachable")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if st.Open() {
		t.Fatal("short screen Escape failed")
	}
}

func TestContextCapacityCompactTooltipPlacementAndActiveFill(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			checkCompactTooltipPlacementAndActiveFill(t, mode)
		})
	}
}

func checkCompactTooltipPlacementAndActiveFill(t *testing.T, mode theme.AppearanceMode) {
	t.Helper()
	v := contextTestSnapshot()
	st := meter.NewContextCapacityState(v)
	skin := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
	var reads []meter.ContextRead
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(12)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(44),
				s.Justify(s.End),
				s.Align(s.Center),
			).Role(ui.RoleGroup).Label("toolbar-row").Children(func() {
				meter.ContextCapacity(st, meter.ContextCapacityOptions{
					Read:      func(r meter.ContextRead) { reads = append(reads, r) },
					Compact:   true,
					Placement: surface.PlacementAboveEnd,
				})
			})
		})
	}, testkit.WithSize(400, 360), testkit.WithMode(mode))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	rowInfo, ok := tt.AccessByRole(ui.RoleGroup, "toolbar-row")
	if !ok {
		t.Fatal("toolbar row missing")
	}
	rowBounds := rowInfo.Bounds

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
	// Removing hardcoded AlignSelf(Start) lets the trigger center in a 44-DIP toolbar row.
	wantY := rowBounds.Y + (rowBounds.H-trigger.Bounds.H)/2
	if math.Abs(float64(trigger.Bounds.Y-wantY)) > 1 {
		t.Fatalf("trigger not vertically centered in 44-DIP row: trigger=%+v row=%+v", trigger.Bounds, rowBounds)
	}
	sampleX, sampleY := int(trigger.Bounds.X+trigger.Bounds.W/2), int(trigger.Bounds.Y+trigger.Bounds.H-3)
	initialBg := tt.Image().RGBAAt(sampleX, sampleY)

	// Hovering the compact ring shows an occupancy tooltip.
	tt.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Advance(time.Second)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	tipText := tip.Name
	if tipText == "" {
		tipText = strings.Join(tt.Texts(), "\n")
	}
	if !ok || !strings.Contains(tipText, "46.4%") || !strings.Contains(tipText, "464 / 1000") {
		t.Fatalf("compact hover tooltip = %+v texts=%v (found=%v), want percentage and amounts", tip, tt.Texts(), ok)
	}

	// Open the popover and check active background fill and upward placement.
	if err := tt.Click("Context capacity 46.4%"); err != nil {
		t.Fatal(err)
	}
	// Move pointer away so active fill comes from st.Open rather than hover.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(time.Second)
	trigger, _ = tt.AccessByRole(ui.RoleButton, "Context capacity 46.4%")
	if !st.Open() || !trigger.Expanded {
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
	if st.Open() || !st.AnchorFocused() || hasPendingWork(tt) {
		t.Fatalf("compact popover failed to dismiss/settle: open=%v focused=%v pending=%v", st.Open(), st.AnchorFocused(), hasPendingWork(tt))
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
			st := meter.NewContextCapacityState(v)
			h := testkit.New(t, func() {
				attrs := []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)}
				if tc.placement == surface.PlacementAboveEnd {
					attrs = append(attrs, s.Justify(s.End))
				}
				ui.Column().Style(attrs...).Children(func() {
					meter.ContextCapacity(st, meter.ContextCapacityOptions{
						Compact:   tc.placement == surface.PlacementAboveEnd,
						Placement: tc.placement,
						OnCompact: func() {},
					})
				})
			}, testkit.WithSize(float32(tc.width), 430), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale(tc.locale)
			tt.Frame()
			if err := tt.Click(tc.trigger); err != nil {
				t.Fatal(err)
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(time.Second)
			bounds := func(role ui.AccessRole, name string) ui.Rect {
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
				tt.MoveTo(ui.Point{X: x, Y: track.Y + track.H/2})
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
	buf := meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
	v := meter.ContextSnapshot{
		Ref:                  meter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"},
		Used:                 meter.ContextAmount{Known: true, Amount: 134000, Text: "134k"},
		Window:               meter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining:            meter.ContextAmount{Known: true, Amount: 50000, Text: "50k"},
		Buffer:               &buf,
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: "系统指令", Value: meter.ContextAmount{Known: true, Amount: 20000, Text: "20k"}},
			{ID: "files", Name: "引用文件", Value: meter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}},
			{ID: "history", Name: "对话历史", Value: meter.ContextAmount{Known: true, Amount: 42000, Text: "42k"}},
			{ID: "tools", Name: "工具输出", Value: meter.ContextAmount{Known: true, Amount: 24000, Text: "24k"}},
		},
	}
	st := meter.NewContextCapacityState(v)
	compacts := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			meter.ContextCapacity(st, meter.ContextCapacityOptions{
				OnCompact: func() { compacts++ },
			})
		})
	}, testkit.WithSize(420, 640), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	if err := tt.Click("上下文容量 67.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)

	// Level 1: compact hero + ratio + segmented track + footer actions, no defensive prose or dead read button.
	texts := tt.Texts()
	if !tt.HasText("134k / 200k") || !tt.HasText("展开明细") || !tt.HasText("压缩上下文") {
		t.Fatalf("missing Level 1 chrome: %v", texts)
	}
	if tt.HasText("查看完整上下文") || slices.Contains(texts, "剩余可用") || slices.Contains(texts, "50k") || slices.Contains(texts, "系统指令") || tt.HasText("收起明细") || st.Expanded() {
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
	if st.Open() {
		t.Fatal("clicking quick compact did not automatically close the popover")
	}

	// While Compaction is Running, reopening the popover shows compacting badge + PixelButton busy label and ignores clicks.
	next := st.Snapshot()
	next.Compaction = meter.ContextCompaction{ID: "c1", Phase: meter.ContextCompactionRunning}
	if !st.Update(next.Ref, next) {
		t.Fatal("running compaction update rejected")
	}
	if err := tt.Click("上下文容量 67.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("正在压缩") || !tt.HasText("正在生成摘要") {
		t.Fatalf("expected reopened compacting badge and PixelButton busy label, got %v", tt.Texts())
	}
	_ = tt.Click("正在生成摘要")
	if compacts != 1 || !st.Open() {
		t.Fatalf("compacting button should remain disabled: compacts=%d open=%v", compacts, st.Open())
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

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			meter.ContextCapacity(s1, meter.ContextCapacityOptions{})
			meter.ContextCapacity(s2, meter.ContextCapacityOptions{})
		})
	}, testkit.WithSize(480, 400), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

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
	st := meter.NewContextCapacityState(high)
	var reads []meter.ContextRead

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(16)).Children(func() {
			meter.ContextCapacity(st, meter.ContextCapacityOptions{
				Compact: true,
				Read:    func(r meter.ContextRead) { reads = append(reads, r) },
				OnCompact: func() {
					cur := st.Snapshot()
					cur.Compaction = meter.ContextCompaction{ID: "c-1", Phase: meter.ContextCompactionRunning}
					st.Update(cur.Ref, cur)
				},
			})
		})
	}, testkit.WithSize(420, 420), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	// Open popover and click View full context directly from Level 1 (without expanding details).
	if err := tt.Click("上下文容量 82.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if st.Expanded() {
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
	if st.Open() || st.Snapshot().Compaction.Phase != meter.ContextCompactionRunning || !hasPendingWork(tt) {
		t.Fatalf("compacting waiting animation did not activate: open=%v phase=%v pending=%v", st.Open(), st.Snapshot().Compaction.Phase, hasPendingWork(tt))
	}
	img1 := tt.Image()
	tt.Advance(240 * time.Millisecond)
	img2 := tt.Image()
	if bytesEqualImage(img1.Pix, img2.Pix) {
		t.Fatal("compacting ring did not animate across frames while waiting")
	}

	// Complete compaction: drop occupancy 82% -> 24%; ring smoothly retracts and settles cleanly.
	low := st.Snapshot()
	low.Used = meter.ContextAmount{Known: true, Amount: 48000, Text: "48k"}
	low.Compaction.Phase = meter.ContextCompactionDone
	low.Compaction.Released = meter.ContextAmount{Known: true, Amount: 116000, Text: "116k"}
	if !st.Update(ref, low) {
		t.Fatal("failed to update snapshot after compaction")
	}
	tt.Frame()
	if !hasPendingWork(tt) {
		t.Fatal("ring did not schedule smooth retraction animation when usage dropped")
	}
	midImg := tt.Image()
	tt.Advance(1800 * time.Millisecond)
	endImg := tt.Image()
	if bytesEqualImage(midImg.Pix, endImg.Pix) {
		t.Fatal("ring did not visibly retract from high to low occupancy")
	}
	if hasPendingWork(tt) {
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
	st := meter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		meter.ContextCapacity(st, meter.ContextCapacityOptions{})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 125.0%"); err != nil {
		t.Fatal(err)
	}
	name := "Context · 125.0% · 125 / 100"
	rail, ok := tt.AccessByRole(ui.RoleMeter, name)
	if !ok {
		t.Fatalf("missing capacity reading %q", name)
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + 4, Y: rail.Bounds.Y + rail.Bounds.H/2})
	if got := tt.HasText("Used · 125 · 125.0%"); !got {
		t.Errorf("overage inspection lost the real amount or share: %v", tt.Texts())
	}
	if rail.Now != 125 || rail.Max != 125 {
		t.Errorf("overage accessibility range reported %.1f / %.1f, want 125 / 125", rail.Now, rail.Max)
	}
}

func TestCapacityPopoverInvalidReserveLeavesBudgetUnclassified(t *testing.T) {
	buffer := meter.ContextAmount{Known: true, Amount: 120}
	v := meter.ContextSnapshot{
		Used:      meter.ContextAmount{Known: true, Amount: 70},
		Window:    meter.ContextAmount{Known: true, Amount: 100},
		Remaining: meter.ContextAmount{Known: true, Amount: 30},
		Buffer:    &buffer,
	}
	st := meter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		meter.ContextCapacity(st, meter.ContextCapacityOptions{})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 70.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 70.0% · 70 / 100")
	if !ok {
		t.Fatal("missing capacity rail")
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.85, Y: rail.Bounds.Y + rail.Bounds.H/2})
	if tt.HasText("Remaining · 30 · 30.0%") {
		t.Fatalf("contradictory budget exposed an interactive free segment: %v", tt.Texts())
	}
}

func TestCapacityPopoverDoesNotPlotReserveOverIndependentEstimate(t *testing.T) {
	buffer := meter.ContextAmount{Known: true, Amount: 30}
	v := meter.ContextSnapshot{
		Used:                 meter.ContextAmount{Known: true, Amount: 20},
		Window:               meter.ContextAmount{Known: true, Amount: 100},
		Buffer:               &buffer,
		CategoriesComparable: true,
		CategoriesEstimated:  true,
		Categories: []meter.ContextCategory{{
			ID: "tools", Name: "Tools", Value: meter.ContextAmount{Known: true, Amount: 90},
		}},
	}
	st := meter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		meter.ContextCapacity(st, meter.ContextCapacityOptions{
			ReserveLabel: prop.Str("Output reserve"),
		})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 20.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 20.0% · 20 / 100")
	if !ok {
		t.Fatal("missing capacity rail")
	}
	y := rail.Bounds.Y + rail.Bounds.H/2
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.75, Y: y})
	if !tt.HasText("Tools · 90 · 90.0%") {
		t.Fatalf("independent estimate did not retain its width: %v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.95, Y: y})
	if tt.HasText("Output reserve · 30 · 30.0%") {
		t.Fatalf("overflowing reserve was rendered alongside the estimate: %v", tt.Texts())
	}
}

func TestCapacityPopoverDoesNotChartNonzeroBreakdownAgainstKnownZero(t *testing.T) {
	v := meter.ContextSnapshot{
		Used:                 meter.ContextAmount{Known: true, Amount: 0},
		Window:               meter.ContextAmount{Known: true, Amount: 1e-9, Text: "1 nano-unit"},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{{
			ID: "tools", Name: "Tools", Value: meter.ContextAmount{Known: true, Amount: 5e-10, Text: "0.5 nano-unit"},
		}},
	}
	st := meter.NewContextCapacityState(v)
	h := testkit.New(t, func() {
		meter.ContextCapacity(st, meter.ContextCapacityOptions{})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Context capacity 0.0%"); err != nil {
		t.Fatal(err)
	}
	rail, ok := tt.AccessByRole(ui.RoleMeter, "Context · 0.0% · 0 / 1 nano-unit")
	if !ok {
		t.Fatal("missing known-zero rail")
	}
	tt.MoveTo(ui.Point{X: rail.Bounds.X + rail.Bounds.W*.25, Y: rail.Bounds.Y + rail.Bounds.H/2})
	if tt.HasText("Tools · 0.5 nano-unit · 50.0%") {
		t.Fatalf("positive category occupied a known-zero rail: %v", tt.Texts())
	}
}

func TestCapacityPopoverNarrowFooterKeepsWholeAction(t *testing.T) {
	v := contextTestSnapshot()
	st := meter.NewContextCapacityState(v)
	calls := 0
	const width = 215
	h := testkit.New(t, func() {
		meter.ContextCapacity(st, meter.ContextCapacityOptions{
			Read: func(meter.ContextRead) {}, OnCompact: func() { calls++ },
		})
	}, testkit.WithSize(width, 450), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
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
	if calls != 1 || st.Open() {
		t.Fatalf("narrow compact action: calls=%d open=%v", calls, st.Open())
	}
}

func TestCapacityPopoverReceiptStaysWithOriginalState(t *testing.T) {
	v1 := meter.ContextSnapshot{
		Used:       meter.ContextAmount{Known: true, Amount: 40},
		Window:     meter.ContextAmount{Known: true, Amount: 100},
		Remaining:  meter.ContextAmount{Known: true, Amount: 60},
		Ref:        meter.ContextRef{Session: "first"},
		Compaction: meter.ContextCompaction{Phase: meter.ContextCompactionFailed, Detail: "First session failed"},
	}
	first := meter.NewContextCapacityState(v1)
	v2 := v1
	v2.Ref.Session = "second"
	v2.Compaction = meter.ContextCompaction{}
	second := meter.NewContextCapacityState(v2)
	state := ui.NewSignal(first)
	h := testkit.New(t, func() {
		ui.DynamicOn(state.Get, func(st *meter.ContextCapacityState) {
			meter.ContextCapacity(st, meter.ContextCapacityOptions{})
		})
	}, testkit.WithSize(450, 400), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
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
		tt.MoveTo(ui.Point{X: remaining.X + remaining.W/2, Y: remaining.Y + remaining.H/2})
		tt.Advance(time.Second)
	}
	openDetails()
	if !tt.HasText("First session failed") {
		t.Fatal("first state's receipt is missing")
	}
	first.Close()
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	state.Set(second)
	tt.Frame()
	openDetails()
	if tt.HasText("First session failed") {
		t.Fatal("replacement state showed the previous session's receipt")
	}
}
