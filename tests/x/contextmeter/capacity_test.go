package contextmeter_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func contextTestSnapshot() contextmeter.ContextSnapshot {
	return contextmeter.ContextSnapshot{
		Ref:                  contextmeter.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1", Source: "native"},
		Scope:                "程序 · 会话",
		Basis:                "最近确认快照",
		At:                   "14:30 +08:00",
		Body:                 "原生仅提供统计",
		Percent:              "46.4%",
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 464, Text: "464"},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 1000, Text: "1000"},
		Remaining:            contextmeter.ContextAmount{Known: true, Amount: 536, Text: "536"},
		CategoriesComparable: true,
		Readable:             true,
		Categories: []contextmeter.ContextCategory{{
			ID:       "tools",
			Name:     "工具定义",
			Value:    contextmeter.ContextAmount{Known: true, Amount: 100, Text: "≈100", Quality: "估算"},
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
			r, ok := contextmeter.ContextRatio(v)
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
		v := contextmeter.ContextSnapshot{
			Used:   contextmeter.ContextAmount{Known: true, Amount: used},
			Window: contextmeter.ContextAmount{Known: true, Amount: 100},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() { contextmeter.ContextRing(snapConst(v)) })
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
		v := ui.NewSignalFunc(contextmeter.ContextSnapshot{
			Window: contextmeter.ContextAmount{Known: true, Amount: 100},
		}, nil)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12)).Children(func() { contextmeter.ContextRing(v.Get) })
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
	st := contextmeter.NewContextCapacityState(v)
	var reads []contextmeter.ContextRead
	var latestReads []contextmeter.ContextRead
	readMode := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.DynamicOn(readMode.Get, func(mode int) {
				var cb func(contextmeter.ContextRead)
				switch mode {
				case 1:
					cb = func(r contextmeter.ContextRead) { reads = append(reads, r) }
				case 2:
					cb = func(r contextmeter.ContextRead) { latestReads = append(latestReads, r) }
				}
				contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{Read: cb})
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
	if len(reads) != 1 || reads[0] != (contextmeter.ContextRead{Ref: v.Ref}) {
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
	if reads[1] != (contextmeter.ContextRead{Ref: v.Ref, Category: "tools"}) {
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
	if len(reads) != 2 || len(latestReads) != 1 || latestReads[0] != (contextmeter.ContextRead{Ref: next.Ref, Category: "messages"}) {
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
	st.Dismiss()
	tt.Frame()
	if st.Open() || !st.Expanded() {
		t.Fatal("host dismissal did not preserve disclosure preference")
	}
}

func TestContextIndependentReadingCapabilities(t *testing.T) {
	v := contextTestSnapshot()
	v.Readable = false
	st := contextmeter.NewContextCapacityState(v)
	var reads []contextmeter.ContextRead
	h := testkit.New(t, func() {
		contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
			Read: func(r contextmeter.ContextRead) { reads = append(reads, r) },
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
	st := contextmeter.NewContextCapacityState(contextTestSnapshot())
	show := ui.NewSignal(true)
	var reads []contextmeter.ContextRead
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Show(show.Get, func() {
				contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
					Read: func(r contextmeter.ContextRead) { reads = append(reads, r) },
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
	if !st.Open() || testkit.HasPendingWork(tt) {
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
	if st.Open() || !st.AnchorFocused() || testkit.HasPendingWork(tt) {
		t.Fatalf("dismissal left open=%t, anchor focused=%t, pending=%t", st.Open(), st.AnchorFocused(), testkit.HasPendingWork(tt))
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
	if tt.HasText("46.4%") || st.AnchorFocused() || testkit.HasPendingWork(tt) {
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
			contextmeter.ContextCapacityTrack(v.Get)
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
	st := contextmeter.NewContextCapacityState(v)
	reads := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
				Read: func(contextmeter.ContextRead) { reads++ },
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
	st := contextmeter.NewContextCapacityState(v)
	skin := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
	var reads []contextmeter.ContextRead
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(12)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(44),
				s.Justify(s.End),
				s.Align(s.Center),
			).Role(ui.RoleGroup).Label("toolbar-row").Children(func() {
				contextmeter.ContextCapacity(st, contextmeter.ContextCapacityOptions{
					Read:      func(r contextmeter.ContextRead) { reads = append(reads, r) },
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

	checkPreview := func(want string) {
		t.Helper()
		tt.Advance(time.Second)
		var names []string
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleTooltip {
				names = append(names, node.Name)
			}
		}
		if len(names) != 1 || names[0] != want || st.Open() || len(reads) != 0 {
			t.Fatalf("hover: tooltips=%q open=%v reads=%v, want one read-only tooltip %q", names, st.Open(), reads, want)
		}
	}
	center := ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2}
	tt.MoveTo(center)
	checkPreview("Context capacity 46.4% · 464 / 1000")

	// Keep the pointer still while the host changes both the reading and its formatting.
	next := st.Snapshot()
	next.Percent = "62.50%"
	next.Used = contextmeter.ContextAmount{Known: true, Amount: 625, Text: "625"}
	next.Window.Text = "1,000"
	if !st.Update(v.Ref, next) {
		t.Fatal("hover update rejected")
	}
	checkPreview("Context capacity 62.50% · 625 / 1,000")
	pct, hasPct := tt.Find(next.Percent)
	amounts, hasAmounts := tt.Find("625 / 1,000")
	sameRow := max(pct.Y, amounts.Y) < min(pct.Y+pct.H, amounts.Y+amounts.H)
	if !hasPct || !hasAmounts || !sameRow || pct.X+pct.W > amounts.X {
		t.Errorf("want updated percentage and amounts side by side, got %+v and %+v, texts=%v", pct, amounts, tt.Texts())
	}
	next.Compaction = contextmeter.ContextCompaction{ID: "compact", Phase: contextmeter.ContextCompactionRunning}
	st.Update(v.Ref, next)
	checkPreview("Compacting context…")
	if !tt.HasExactText("Compacting context…") || tt.HasExactText(next.Percent) {
		t.Fatalf("compaction did not replace the reading: %v", tt.Texts())
	}
	next.Compaction = contextmeter.ContextCompaction{}
	next.Used = contextmeter.ContextAmount{}
	st.Update(v.Ref, next)
	checkPreview("Context capacity — · — / 1,000")
	if !tt.HasExactText("—") || !tt.HasExactText("— / 1,000") || tt.HasExactText(next.Percent) {
		t.Fatalf("unknown reading retained an earlier percentage: %v", tt.Texts())
	}
	next.Window = contextmeter.ContextAmount{}
	st.Update(v.Ref, next)
	checkPreview("Context capacity —")
	next.Used = contextmeter.ContextAmount{Known: true, Amount: math.NaN()}
	next.Window = contextmeter.ContextAmount{Known: true, Amount: math.Inf(1)}
	st.Update(v.Ref, next)
	checkPreview("Context capacity —")
	if !tt.HasExactText("—") || tt.HasExactText("— / —") {
		t.Fatalf("invalid amounts should leave just the unknown percentage: %v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok || tt.HasExactText("—") {
		t.Fatal("compact reading remained after pointer left")
	}
	if !st.Update(next.Ref, v) {
		t.Fatal("restoring original reading failed")
	}
	tt.MoveTo(center)
	checkPreview("Context capacity 46.4% · 464 / 1000")

	// Open the popover and check active background fill and upward placement.
	if err := tt.Click("Context capacity 46.4%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("compact tooltip remained while details were open")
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
	// A click dismisses an existing hover. Re-enter to test the open popover's guard.
	tt.MoveTo(center)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok || !st.Open() {
		t.Fatal("hover while the popover was open should leave only the popover")
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("View full context"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 1 || reads[0] != (contextmeter.ContextRead{Ref: v.Ref}) {
		t.Fatalf("compact popover read = %+v, want ref %+v", reads, v.Ref)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.Open() || !st.AnchorFocused() || testkit.HasPendingWork(tt) {
		t.Fatalf("compact popover failed to dismiss/settle: open=%v focused=%v pending=%v", st.Open(), st.AnchorFocused(), testkit.HasPendingWork(tt))
	}
	closedBg := tt.Image().RGBAAt(sampleX, sampleY)
	if closedBg != initialBg {
		t.Fatalf("closed trigger background = %v, want initial idle fill %v", closedBg, initialBg)
	}
}
