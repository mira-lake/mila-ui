package table_test

import (
	"fmt"
	"image/color"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func tableFrameActive(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func TestPaginationIntentsAndAvailability(t *testing.T) {
	next, previous := 0, 0
	page := ui.NewSignal(1)
	busy := ui.NewSignal(false)
	hasMore := ui.NewSignal(true)
	more := ui.NewSignal(false)

	type noticeState struct {
		count            int
		unknown, loading bool
		errText          string
	}
	status := ui.NewSignal(noticeState{count: 5, errText: "offline"})
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.DynamicOn(more.Get, func(isMore bool) {
				table.Pagination(table.PageOptions{
					Page:       page.Get,
					PageSize:   func() int { return 5 },
					Loaded:     func() int { return 5 },
					Total:      func() int { return -1 },
					HasMore:    hasMore.Get,
					More:       isMore,
					Busy:       busy.Get,
					OnNext:     func() { next++ },
					OnPrevious: func() { previous++ },
				})
			})
			table.CollectionNotice(table.CollectionNoticeOptions{
				Count:   func() int { return status.Get().count },
				Unknown: func() bool { return status.Get().unknown },
				Loading: func() bool { return status.Get().loading },
				Error:   func() string { return status.Get().errText },
			})
			ui.Text("retained row")
		})
	}, testkit.WithSize(390, 844), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("zh-Hans")

	_ = h.Click("上一页")
	if previous != 0 {
		t.Fatal("previous on first page")
	}
	if err := h.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	if next != 1 {
		t.Fatal("no next intent")
	}
	found := false
	for _, x := range h.Texts() {
		if strings.Contains(x, "已载入 5 · 总量未知") {
			found = true
		}
	}
	if !found {
		t.Fatalf("positive unknown rendered as zero: %v", h.Texts())
	}

	busy.Set(true)
	h.Frame()
	_ = h.Click("下一页")
	if next != 1 {
		t.Fatal("busy executed")
	}

	busy.Set(false)
	more.Set(true)
	h.Frame()
	if err := h.Click("加载更多"); err != nil {
		t.Fatal(err)
	}

	hasMore.Set(false)
	h.Frame()
	_ = h.Click("加载更多")
	if next != 2 {
		t.Fatal("exhausted executed")
	}

	h.SetLocale("en")
	h.Frame()
	if !h.HasText("Load more") {
		t.Fatal("expected localized English Load more button")
	}
	for _, st := range []noticeState{{unknown: true}, {loading: true}, {count: 0}} {
		status.Set(st)
		h.Frame()
		if _, ok := h.Find("retained row"); !ok {
			t.Fatal("notice hid retained content")
		}
	}
}

func TestCollectionNoticeAndQueryBarFollowLocale(t *testing.T) {
	type noticeState struct {
		count            int
		unknown, loading bool
		errText          string
	}
	status := ui.NewSignal(noticeState{count: 2, errText: "host service offline"})
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			table.QueryBar(func() { ui.Text("Caller filter") })
			table.CollectionNotice(table.CollectionNoticeOptions{
				Count:   func() int { return status.Get().count },
				Unknown: func() bool { return status.Get().unknown },
				Loading: func() bool { return status.Get().loading },
				Error:   func() string { return status.Get().errText },
			})
		})
	}, testkit.WithSize(700, 280), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("zh-Hans")

	if _, ok := h.AccessByRole(ui.RoleToolbar, "查询工具条"); !ok {
		t.Fatal("missing Chinese query toolbar name")
	}
	h.SetLocale("en-GB")
	if _, ok := h.AccessByRole(ui.RoleToolbar, "Query toolbar"); !ok {
		t.Fatal("missing English query toolbar name")
	}
	for _, tc := range []struct {
		status noticeState
		text   string
	}{
		{noticeState{count: 2, errText: "host service offline"}, "Couldn’t refresh results: host service offline. Previous results are still available."},
		{noticeState{errText: "offline"}, "Couldn’t load results: offline. There are no results to display."},
		{noticeState{loading: true, count: 2}, "Refreshing results. Previous results are still available."},
		{noticeState{loading: true}, "Loading results…"},
		{noticeState{unknown: true}, "Results haven’t been loaded. The total is unknown."},
		{noticeState{}, "No matches"},
	} {
		status.Set(tc.status)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleStatus, tc.text); !ok || !h.HasText("Caller filter") {
			t.Errorf("status %+v missing %q in %v", tc.status, tc.text, h.Texts())
		}
	}
}

func TestPaginationFooterKeepsActionsStableAcrossDigitCount(t *testing.T) {
	for _, width := range []float32{380, 733, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			page := ui.NewSignal(9)
			loaded := ui.NewSignal(9)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					table.Pagination(table.PageOptions{
						Page:       page.Get,
						PageSize:   func() int { return 1 },
						Loaded:     loaded.Get,
						Total:      func() int { return 100 },
						HasMore:    prop.True,
						OnPrevious: func() {},
						OnNext:     func() {},
					})
				})
			}, testkit.WithSize(width, 240), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			before, ok := h.Find("Next page")
			if !ok {
				t.Fatal("missing next action")
			}
			page.Set(10)
			loaded.Set(10)
			h.Frame()
			after, _ := h.Find("Next page")
			previous, _ := h.Find("Previous page")
			if before != after {
				t.Fatalf("digit count moved action: before=%+v after=%+v", before, after)
			}
			if after.X+after.W > width-24 || previous.X < 24 || previous.Y != after.Y || previous.X+previous.W > after.X {
				t.Fatalf("footer actions overlap or escape width %v: previous=%+v next=%+v", width, previous, after)
			}
		})
	}
}

func TestPageNavWindowRulesAndBoundaries(t *testing.T) {
	page := ui.NewSignal(1)
	pageCount := ui.NewSignal(0)
	var intents []int
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			table.PageNav(page.Get, pageCount.Get, table.PageNavOptions{
				OnPageChange: func(next int) {
					intents = append(intents, next)
					page.Set(next)
				},
			})
		})
	}, testkit.WithSize(480, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")

	nav, ok := h.AccessByRole(ui.RoleNavigation, "分页导航")
	if !ok {
		t.Fatal("missing navigation landmark when PageCount <= 0")
	}
	if nav.Disabled || len(pageNumerals(h.Texts())) != 0 || tableFrameActive(h) {
		t.Fatalf("empty PageNav invented pages or pending frames: texts=%v active=%v", h.Texts(), tableFrameActive(h))
	}

	pageCount.Set(1)
	h.Frame()
	if !reflect.DeepEqual(pageNumerals(h.Texts()), []string{"1"}) {
		t.Fatalf("PageCount=1 numerals = %v, want [1]", pageNumerals(h.Texts()))
	}
	prevBtn, _ := h.AccessByRole(ui.RoleButton, "上一页")
	nextBtn, _ := h.AccessByRole(ui.RoleButton, "下一页")
	curBtn, _ := h.AccessByRole(ui.RoleButton, "第 1 页")
	if !prevBtn.Disabled || !nextBtn.Disabled || curBtn.Current != ui.CurrentPage {
		t.Fatalf("PageCount=1 boundary/current mismatch: prev=%+v next=%+v cur=%+v", prevBtn, nextBtn, curBtn)
	}
	_ = h.Click("1")
	if len(intents) != 0 {
		t.Fatalf("clicking already active page emitted duplicate intent: %v", intents)
	}

	pageCount.Set(3)
	page.Set(2)
	h.Frame()
	if !reflect.DeepEqual(pageNumerals(h.Texts()), []string{"1", "2", "3"}) {
		t.Fatalf("PageCount=3 numerals = %v, want [1 2 3]", pageNumerals(h.Texts()))
	}

	pageCount.Set(12)
	wantWindows := map[int][]string{
		1:  {"1", "2", "3", "4", "5"},
		2:  {"1", "2", "3", "4", "5"},
		3:  {"1", "2", "3", "4", "5"},
		4:  {"2", "3", "4", "5", "6"},
		5:  {"3", "4", "5", "6", "7"},
		8:  {"6", "7", "8", "9", "10"},
		10: {"8", "9", "10", "11", "12"},
		11: {"8", "9", "10", "11", "12"},
		12: {"8", "9", "10", "11", "12"},
	}
	for _, p := range []int{1, 2, 3, 4, 5, 8, 10, 11, 12, 10, 8, 4, 3, 1} {
		page.Set(p)
		h.Frame()
		if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, wantWindows[p]) {
			t.Fatalf("page=%d window = %v, want %v", p, got, wantWindows[p])
		}
		info, ok := h.AccessByRole(ui.RoleButton, fmt.Sprintf("第 %d 页", p))
		if !ok || info.Current != ui.CurrentPage {
			t.Fatalf("page=%d missing CurrentPage: %+v", p, info)
		}
	}
}

func TestPageNavClickFiveSlidesOutSixAndSettles(t *testing.T) {
	page := ui.NewSignal(1)
	var intents []int
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			table.PageNav(page.Get, 6, table.PageNavOptions{
				OnPageChange: func(next int) {
					intents = append(intents, next)
					page.Set(next)
				},
			})
		})
	}, testkit.WithSize(480, 200), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("zh-Hans")

	if tableFrameActive(h) {
		t.Fatal("initial mount must start at rest without requesting frames")
	}
	r5Initial, ok := h.Find("第 5 页")
	if !ok {
		t.Fatal("missing page 5 before click")
	}

	if err := h.Click("5"); err != nil {
		t.Fatalf("click 5: %v", err)
	}
	if !reflect.DeepEqual(intents, []int{5}) || page.Peek() != 5 {
		t.Fatalf("after click 5: intents=%v page=%d", intents, page.Peek())
	}
	if !tableFrameActive(h) {
		t.Fatal("expected spring animation frames after clicking 5")
	}

	h.Advance(70 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleButton, "第 1 页"); ok {
		t.Fatal("outgoing page 1 must not remain an accessible button once window targets 2..6")
	}
	if !h.HasText("1") || !h.HasText("6") {
		t.Fatalf("expected mid-flight conveyor to carry outgoing 1 and incoming 6; got texts %v", h.Texts())
	}
	r6Early, ok := h.Find("第 6 页")
	if !ok {
		t.Fatal("incoming page 6 button missing mid-flight")
	}

	// Steady spring motion frame must be pure paint (Made==0, Measured==0).
	h.AssertBudget("pagenav-steady-slide", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(90 * time.Millisecond)
	})

	r6Mid, _ := h.Find("第 6 页")
	if !(r6Mid.X < r6Early.X) {
		t.Fatalf("expected page 6 to slide left from right edge: early=%v mid=%v", r6Early.X, r6Mid.X)
	}

	h.SettleMotion(2 * time.Second)
	if tableFrameActive(h) {
		t.Fatal("animation must stop requesting frames once settled")
	}
	if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, []string{"2", "3", "4", "5", "6"}) {
		t.Fatalf("settled numerals = %v, want [2 3 4 5 6]", got)
	}
	r6Settled, _ := h.Find("第 6 页")
	r5Settled, _ := h.Find("第 5 页")
	if pageNavTestAbs(r6Settled.X-r5Initial.X) > 0.5 {
		t.Fatalf("page 6 settled X = %v, want slot-4 X %v", r6Settled.X, r5Initial.X)
	}
	if !(r5Settled.X < r6Settled.X) {
		t.Fatalf("page 5 settled X = %v should sit one slot left of page 6 (%v)", r5Settled.X, r6Settled.X)
	}
	p5Info, _ := h.AccessByRole(ui.RoleButton, "第 5 页")
	if p5Info.Current != ui.CurrentPage {
		t.Fatalf("settled page 5 lost CurrentPage: %+v", p5Info)
	}
}

func TestPageNavRapidConsecutiveAndReverseClicks(t *testing.T) {
	page := ui.NewSignal(1)
	var intents []int
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			table.PageNav(page.Get, 12, table.PageNavOptions{
				OnPageChange: func(next int) {
					intents = append(intents, next)
					page.Set(next)
				},
			})
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("zh-Hans")

	if err := h.Click("5"); err != nil {
		t.Fatal(err)
	}
	h.Advance(50 * time.Millisecond)
	if err := h.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	h.Advance(50 * time.Millisecond)
	if err := h.Click("下一页"); err != nil {
		t.Fatal(err)
	}

	h.Advance(40 * time.Millisecond)
	r5BeforeReverse, _ := h.Find("第 5 页")
	if err := h.Click("第 5 页"); err != nil {
		t.Fatalf("mid-flight reverse click on page 5: %v", err)
	}
	h.Advance(40 * time.Millisecond)
	if err := h.Click("上一页"); err != nil {
		t.Fatalf("mid-flight reverse previous click: %v", err)
	}
	r5AfterReverse, _ := h.Find("第 5 页")
	if r5AfterReverse.X == r5BeforeReverse.X && !tableFrameActive(h) {
		t.Fatal("expected continuous mid-flight retargeting on reversal")
	}

	wantIntents := []int{5, 6, 7, 5, 4}
	if !reflect.DeepEqual(intents, wantIntents) || page.Peek() != 4 {
		t.Fatalf("rapid+reverse intents = %v (page=%d), want %v (page=4)", intents, page.Peek(), wantIntents)
	}

	h.SettleMotion(2 * time.Second)
	if tableFrameActive(h) {
		t.Fatal("frame still pending after mid-flight reversal settled")
	}
	if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, []string{"2", "3", "4", "5", "6"}) {
		t.Fatalf("settled window after reversal = %v, want [2 3 4 5 6]", got)
	}
	info, ok := h.AccessByRole(ui.RoleButton, "第 4 页")
	if !ok || info.Current != ui.CurrentPage {
		t.Fatalf("page 4 missing CurrentPage after reversal: %+v", info)
	}
}

func TestPageNavExternalUpdatesKeyboardFocusAndReduceMotion(t *testing.T) {
	callerPage := ui.NewSignal(99)
	pageCount := ui.NewSignal(12)
	reduceMotion := ui.NewSignal(false)
	callbacks := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			theme.WithReducedMotion(reduceMotion, func() {
				table.PageNav(callerPage.Get, pageCount.Get, table.PageNavOptions{
					OnPageChange: func(next int) {
						callbacks++
						callerPage.Set(next)
					},
				})
			})
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("zh-Hans")

	if callerPage.Peek() != 99 || callbacks != 0 {
		t.Fatalf("render mutated caller state: callerPage=%d callbacks=%d", callerPage.Peek(), callbacks)
	}
	if info, ok := h.AccessByRole(ui.RoleButton, "第 12 页"); !ok || info.Current != ui.CurrentPage {
		t.Fatalf("clamped page 12 not marked current: %+v", info)
	}

	callerPage.Set(10)
	h.Frame()
	h.Advance(40 * time.Millisecond)
	callerPage.Set(2)
	pageCount.Set(3)
	h.Frame()
	if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, []string{"1", "2", "3"}) {
		t.Fatalf("after external PageCount shrink, numerals = %v, want [1 2 3]", got)
	}
	if tableFrameActive(h) {
		t.Fatal("PageCount shrink must snap cleanly without stale ghost frames")
	}

	callerPage.Set(3)
	pageCount.Set(8)
	h.Frame()
	for range 5 {
		h.Key(0, ui.KeyTab)
	}
	p4Before, ok := h.AccessByRole(ui.RoleButton, "第 4 页")
	if !ok || !p4Before.Focused {
		t.Fatalf("expected Tab to focus page 4; got %+v", p4Before)
	}
	h.Key(0, ui.KeyEnter)
	if callerPage.Peek() != 4 || callbacks != 1 {
		t.Fatalf("Enter on focused page 4 did not emit intent: callerPage=%d callbacks=%d", callerPage.Peek(), callbacks)
	}
	p4After, ok := h.AccessByRole(ui.RoleButton, "第 4 页")
	if !ok || !p4After.Focused || p4After.Current != ui.CurrentPage {
		t.Fatalf("page 4 lost focus or CurrentPage when window shifted 1..5 -> 2..6: %+v", p4After)
	}
	h.SettleMotion(2 * time.Second)

	reduceMotion.Set(true)
	h.Frame()
	if err := h.Click("第 6 页"); err != nil {
		t.Fatal(err)
	}
	if callerPage.Peek() != 6 || tableFrameActive(h) {
		t.Fatalf("ReduceMotion jump left pending frames or wrong page: page=%d active=%v", callerPage.Peek(), tableFrameActive(h))
	}
	if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, []string{"4", "5", "6", "7", "8"}) {
		t.Fatalf("ReduceMotion window = %v, want [4 5 6 7 8]", got)
	}
}

func TestPageNavFarJumpEntersNearDestination(t *testing.T) {
	page := ui.NewSignal(2)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			table.PageNav(page.Get, 50, table.PageNavOptions{
				OnPageChange: func(next int) { page.Set(next) },
			})
			ui.Button("Last page").OnClick(func() { page.Set(50) })
			ui.Button("First page").OnClick(func() { page.Set(1) })
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("zh-Hans")

	for _, jump := range []struct {
		label string
		page  int
	}{
		{"Last page", 50},
		{"First page", 1},
	} {
		if err := h.Click(jump.label); err != nil {
			t.Fatal(err)
		}
		if !tableFrameActive(h) {
			t.Fatal("far jump must retain a short directional spring")
		}
		for range 24 {
			for p := 20; p <= 30; p++ {
				if h.HasText(fmt.Sprint(p)) {
					t.Fatalf("far jump toward %d swept unrelated page %d", jump.page, p)
				}
			}
			h.Advance(20 * time.Millisecond)
		}
		h.SettleMotion(2 * time.Second)
		info, ok := h.AccessByRole(ui.RoleButton, fmt.Sprintf("第 %d 页", jump.page))
		if !ok || info.Current != ui.CurrentPage || page.Peek() != jump.page || tableFrameActive(h) {
			t.Fatalf("far jump did not settle on %d: info=%+v page=%d active=%v", jump.page, info, page.Peek(), tableFrameActive(h))
		}
	}
}

func TestPageNavLargeRangeStaysBounded(t *testing.T) {
	page := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			table.PageNav(page.Get, 1000, table.PageNavOptions{
				OnPageChange: func(next int) { page.Set(next) },
			})
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight))

	page.Set(998)
	h.Frame()
	for range 20 {
		h.Advance(30 * time.Millisecond)
		if n := len(pageNumerals(h.Texts())); n > 11 {
			t.Fatalf("unbounded transit elements built on 1000-page jump: %d numerals", n)
		}
	}
	h.SettleMotion(2 * time.Second)
	if tableFrameActive(h) {
		t.Fatal("large jump failed to settle")
	}
	if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, []string{"996", "997", "998", "999", "1000"}) {
		t.Fatalf("settled 1000-page window = %v, want [996 997 998 999 1000]", got)
	}
}

func TestPageNavLargePageGeometry(t *testing.T) {
	for _, page := range []int{100, 10_000_000, 1_000_000_000, int(^uint(0) >> 1)} {
		t.Run(fmt.Sprint(page), func(t *testing.T) {
			count := page
			if page < int(^uint(0)>>1)-10 {
				count += 10
			}
			h := testkit.New(t, func() {
				table.PageNav(page, count, table.PageNavOptions{OnPageChange: func(int) {}})
			}, testkit.WithSize(1100, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("zh-Hans")
			start := min(page-2, count-4)
			assertPageNavPitch(t, h, start, 5)
			if tableFrameActive(h) {
				t.Fatal("reduced-motion geometry left a pending frame")
			}
		})
	}
}

func TestPageNavLargePageMotionGeometry(t *testing.T) {
	for _, base := range []int{100, 10_000_000, 1_000_000_000, int(^uint(0)>>1) - 10} {
		t.Run(fmt.Sprint(base), func(t *testing.T) {
			page := ui.NewSignal(base)
			h := testkit.New(t, func() {
				table.PageNav(page.Get, base+10, table.PageNavOptions{
					OnPageChange: func(next int) { page.Set(next) },
				})
			}, testkit.WithSize(1100, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("zh-Hans")

			for _, next := range []int{base + 1, base, base + 2, base, base + 8, base + 10, base - 8, 1, base} {
				old := page.Peek()
				page.Set(next)
				h.Frame()
				if !tableFrameActive(h) {
					t.Fatalf("%d -> %d did not animate", old, next)
				}
				var earlyX float32
				for frame := range 4 {
					h.Frame()
					start := min(max(page.Peek()-2, 1), base+6)
					pitch := assertPageNavPitch(t, h, start, 5)
					middle, _ := h.Find("第 " + groupPageDigits(start+2) + " 页")
					if frame == 0 {
						earlyX = middle.X
					} else if frame == 3 && pageNavTestAbs(middle.X-earlyX) < .1 {
						t.Fatalf("%d -> %d belt did not move between frames", old, next)
					}
					numerals := pageNumerals(h.Texts())
					if len(numerals) > 11 {
						t.Fatalf("unbounded numeral count: %v", numerals)
					}
					for _, text := range numerals {
						p, err := strconv.Atoi(text)
						if err != nil {
							t.Fatal(err)
						}
						if p < start-3 || p-start > 7 {
							t.Fatalf("jump to %d swept unrelated page %d", page.Peek(), p)
						}
						r, ok := h.Find(text)
						anchor, found := h.Find(fmt.Sprint(start + 2))
						if !ok || !found {
							t.Fatalf("missing numeral %d or anchor", p)
						}
						if pageNavTestAbs(r.W-anchor.W) < .01 && pageNavTestAbs((r.X+r.W/2)-(anchor.X+anchor.W/2)-float32(p-(start+2))*pitch) > .02 {
							t.Fatalf("page %d transit geometry: rect=%+v anchor=%+v", p, r, anchor)
						}
					}
				}
				if old == base && next == base+1 && !h.HasText(fmt.Sprint(base-2)) {
					t.Fatal("near jump lost the outgoing numeral")
				}
			}
			h.SettleMotion(2 * time.Second)
			assertPageNavPitch(t, h, base-2, 5)
			info, ok := h.AccessByRole(ui.RoleButton, "第 "+groupPageDigits(base)+" 页")
			if !ok || info.Current != ui.CurrentPage || tableFrameActive(h) || len(pageNumerals(h.Texts())) != 5 {
				t.Fatalf("failed to converge: current=%+v texts=%v active=%v", info, h.Texts(), tableFrameActive(h))
			}
		})
	}
}

func assertPageNavPitch(t *testing.T, h *testkit.Harness, start, count int) float32 {
	t.Helper()
	var previous float32
	var width float32
	for i := range count {
		r, _ := h.Find("第 " + groupPageDigits(start+i) + " 页")
		width = max(width, r.W)
	}
	if width < 33.99 || (start < 100 && pageNavTestAbs(width-34) > .01) {
		t.Fatalf("window starting at %d has slot width %g", start, width)
	}
	pitch := width + 2
	previousIndex, pairs := -1, 0
	for i := range count {
		page := start + i
		r, ok := h.Find("第 " + groupPageDigits(page) + " 页")
		if !ok {
			t.Fatalf("missing page %d", page)
		}
		if r.W < width-.01 {
			continue
		}
		center := r.X + r.W/2
		if previousIndex >= 0 && pageNavTestAbs(center-previous-float32(i-previousIndex)*pitch) > .01 {
			t.Fatalf("page %d center pitch = %g DIP, want %g (centers %g, %g)", page, center-previous, pitch, previous, center)
		}
		if previousIndex >= 0 {
			pairs++
		}
		previous, previousIndex = center, i
	}
	if pairs < 1 {
		t.Fatal("fewer than two full slots available for pitch measurement")
	}
	return pitch
}

func groupPageDigits(page int) string {
	str := strconv.Itoa(page)
	for i := len(str) - 3; i > 0; i -= 3 {
		str = str[:i] + "," + str[i:]
	}
	return str
}

func pageNumerals(texts []string) []string {
	var out []string
	for _, str := range texts {
		if str == "" {
			continue
		}
		digits := true
		for i := 0; i < len(str); i++ {
			if str[i] < '0' || str[i] > '9' {
				digits = false
				break
			}
		}
		if digits {
			out = append(out, str)
		}
	}
	return out
}

func pageNavTestAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestPageNavSkipsFadedPagesInKeyboardOrder(t *testing.T) {
	page := ui.NewSignal(1)
	var intents []int
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			table.PageNav(page.Get, 100, table.PageNavOptions{
				OnPageChange: func(next int) { intents = append(intents, next) },
			})
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("zh-Hans")

	page.Set(50)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "第 52 页"); ok {
		t.Error("fully faded page 52 exposed as a button during far-jump entry")
	}
	for range 6 {
		h.Key(0, ui.KeyTab)
	}
	h.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(intents, []int{51}) {
		t.Fatalf("Tab and Enter activated %v, want the forward arrow (51)", intents)
	}

	h.SettleMotion(2 * time.Second)
	if tableFrameActive(h) {
		t.Fatal("far jump left pending frames after settling")
	}
	h.Key(ui.Shift, ui.KeyTab)
	last, ok := h.AccessByRole(ui.RoleButton, "第 52 页")
	if !ok || !last.Focused {
		t.Fatalf("page 52 did not join the tab order after entry: %+v", last)
	}
	h.Key(0, ui.KeySpace)
	if !reflect.DeepEqual(intents, []int{51, 52}) {
		t.Fatalf("visible incoming page did not activate: %v", intents)
	}
	current, _ := h.AccessByRole(ui.RoleButton, "第 50 页")
	if current.Current != ui.CurrentPage || tableFrameActive(h) {
		t.Fatal("host rejection changed the current page or started motion")
	}

	page.Set(100)
	h.Frame()
	current, ok = h.AccessByRole(ui.RoleButton, "第 100 页")
	if !ok || current.Current != ui.CurrentPage {
		t.Fatalf("host's current page was hidden during entry: %+v", current)
	}
}

func TestPageNavAvailabilityAndMaxIntIntent(t *testing.T) {
	page := ui.NewSignal(math.MaxInt - 1)
	busy := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	hasCB := ui.NewSignal(true)
	var intents []int
	accept := false
	onChange := func(next int) {
		intents = append(intents, next)
		if accept {
			page.Set(next)
		}
	}

	h := testkit.New(t, func() {
		ui.DynamicOn(hasCB.Get, func(withCB bool) {
			var cb func(int)
			if withCB {
				cb = onChange
			}
			table.PageNav(page.Get, math.MaxInt, table.PageNavOptions{
				Busy:         busy.Get,
				OnPageChange: cb,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")

	click := func(label string) {
		t.Helper()
		if err := h.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	current := func(p int) {
		t.Helper()
		info, ok := h.AccessByRole(ui.RoleButton, "第 "+groupPageDigits(p)+" 页")
		if !ok || info.Current != ui.CurrentPage {
			t.Fatalf("page %d is not current: %+v", p, info)
		}
	}
	click("下一页")
	current(math.MaxInt - 1)
	if !reflect.DeepEqual(intents, []int{math.MaxInt}) {
		t.Fatalf("host rejection got intents %v", intents)
	}
	for _, state := range []struct {
		busy, disabled, withCB bool
	}{
		{true, false, true},
		{true, true, true},
		{false, true, true},
		{false, false, false},
	} {
		busy.Set(state.busy)
		disabled.Set(state.disabled)
		hasCB.Set(state.withCB)
		h.Frame()
		nav, ok := h.AccessByRole(ui.RoleNavigation, "分页导航")
		next, hasNext := h.AccessByRole(ui.RoleButton, "下一页")
		if !ok || nav.Busy != state.busy || nav.Disabled != state.disabled || !hasNext || !next.Disabled {
			t.Fatalf("availability state mismatch: nav=%+v next=%+v", nav, next)
		}
		h.ClickAt(pt(next.Bounds.X+next.Bounds.W/2, next.Bounds.Y+next.Bounds.H/2))
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		if len(intents) != 1 {
			t.Fatalf("unavailable navigation emitted extra intents: %v", intents)
		}
	}

	accept = true
	busy.Set(false)
	disabled.Set(false)
	hasCB.Set(true)
	h.Frame()
	click("下一页")
	current(math.MaxInt)
	last, ok := h.AccessByRole(ui.RoleButton, "下一页")
	if !ok || !last.Disabled || !reflect.DeepEqual(intents, []int{math.MaxInt, math.MaxInt}) {
		t.Fatalf("MaxInt boundary: next=%+v intents=%v", last, intents)
	}

	page.Set(math.MinInt)
	h.Frame()
	current(1)
	if page.Peek() != math.MinInt || len(intents) != 2 || tableFrameActive(h) {
		t.Fatal("clamping MinInt mutated the host, emitted an intent, or left pending motion")
	}
}

func TestPageNavMotionRestartsFromRest(t *testing.T) {
	for _, reset := range []string{"option", "preference", "empty", "unmount", "page count"} {
		t.Run(reset, func(t *testing.T) {
			page := ui.NewSignal(2)
			count := ui.NewSignal(12)
			reduced := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					theme.WithReducedMotion(reduced, func() {
						table.PageNav(page.Get, count.Get, table.PageNavOptions{})
					})
				})
			}, testkit.WithSize(520, 200), testkit.WithMode(theme.AppearanceLight))

			page.Set(5)
			h.Frame()
			h.Advance(50 * time.Millisecond)
			if !tableFrameActive(h) {
				t.Fatal("fixture did not start a spring")
			}

			switch reset {
			case "option":
				reduced.Set(true)
			case "preference":
				h.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "empty":
				count.Set(0)
			case "unmount":
				mounted.Set(false)
			case "page count":
				count.Set(10)
			}
			h.Frame()
			if tableFrameActive(h) {
				t.Fatalf("%s kept the old spring running", reset)
			}
			h.Advance(16 * time.Millisecond)

			page.Set(7)
			count.Set(12)
			reduced.Set(false)
			mounted.Set(true)
			if reset == "preference" {
				h.SetPreferences(ui.Preferences{})
			}
			h.Frame()
			if tableFrameActive(h) || !reflect.DeepEqual(pageNumerals(h.Texts()), []string{"5", "6", "7", "8", "9"}) {
				t.Fatalf("restart replayed old motion: active=%v texts=%v", tableFrameActive(h), h.Texts())
			}
			page.Set(8)
			h.Frame()
			if !tableFrameActive(h) {
				t.Fatal("ordinary navigation stopped animating after restart")
			}
			h.SettleMotion(2 * time.Second)
			if tableFrameActive(h) {
				t.Fatal("restarted spring did not return to idle")
			}
		})
	}
}

func TestPageNavDropsMotionWhileUnavailable(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled"} {
		t.Run(interrupt, func(t *testing.T) {
			page := ui.NewSignal(3)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
					table.PageNav(page.Get, 20, table.PageNavOptions{
						OnPageChange: func(int) {},
					})
				})
			}, testkit.WithSize(380, 160), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("zh-Hans")

			page.Set(4)
			h.Frame()
			switch interrupt {
			case "window":
				h.SetWindowHidden(true)
			case "route":
				hidden.Set(true)
			case "disabled":
				disabled.Set(true)
			}
			h.Frame()
			h.Advance(32 * time.Millisecond)
			page.Set(8)
			h.Frame()
			hidden.Set(false)
			disabled.Set(false)
			h.SetWindowHidden(false)
			h.Frame()
			if tableFrameActive(h) {
				t.Fatal("unavailable page navigation resumed obsolete motion")
			}
			if got, ok := h.AccessByRole(ui.RoleButton, "第 8 页"); !ok || got.Current != ui.CurrentPage {
				t.Fatalf("current page after interruption: %+v, present=%t", got, ok)
			}
		})
	}
}

func TestPageNavInitiallyInvisibleDoesNotAnimate(t *testing.T) {
	t.Run("initially-hidden", func(t *testing.T) {
		page := ui.NewSignal(3)
		hidden := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				table.PageNav(page.Get, 20, table.PageNavOptions{OnPageChange: func(int) {}})
			})
		}, testkit.WithSize(380, 160), testkit.WithMode(theme.AppearanceLight))

		page.Set(6)
		h.Frame()
		h.Frame()
		if tableFrameActive(h) {
			t.Fatalf("initially hidden PageNav started background motion: animating=%v frameReq=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		hidden.Set(false)
		h.Frame()
		if tableFrameActive(h) {
			t.Fatal("revealing initially hidden PageNav replayed obsolete motion")
		}
		if got := pageNumerals(h.Texts()); !reflect.DeepEqual(got, []string{"4", "5", "6", "7", "8"}) {
			t.Fatalf("revealed numerals = %v, want [4 5 6 7 8]", got)
		}
		// Normal visible navigation still animates.
		page.Set(7)
		h.Frame()
		if !tableFrameActive(h) {
			t.Fatal("visible navigation after reveal did not animate")
		}
	})

	t.Run("initially-clipped", func(t *testing.T) {
		page := ui.NewSignal(3)
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(s.Fill)).Children(func() {
				ui.Box().Style(s.Height(300), s.Shrink(0))
				table.PageNav(page.Get, 20, table.PageNavOptions{OnPageChange: func(int) {}})
			})
		}, testkit.WithSize(380, 160), testkit.WithMode(theme.AppearanceLight))

		page.Set(6)
		h.Frame()
		h.Frame()
		if tableFrameActive(h) {
			t.Fatalf("initially clipped PageNav started background motion: animating=%v frameReq=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
	})

	t.Run("empty-to-nonempty-while-hidden", func(t *testing.T) {
		page := ui.NewSignal(3)
		count := ui.NewSignal(0)
		hidden := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				table.PageNav(page.Get, count.Get, table.PageNavOptions{OnPageChange: func(int) {}})
			})
		}, testkit.WithSize(380, 160), testkit.WithMode(theme.AppearanceLight))

		count.Set(20)
		h.Frame()
		page.Set(6)
		h.Frame()
		if tableFrameActive(h) {
			t.Fatalf("empty-to-nonempty hidden PageNav started background motion: animating=%v frameReq=%v",
				h.Animating(), h.FrameRequested())
		}
	})
}

func TestPaginationKnownTotalRespectsHasMore(t *testing.T) {
	nextCalls := 0
	hasMore := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.Pagination(table.PageOptions{
				Page:     func() int { return 1 },
				PageSize: func() int { return 10 },
				Loaded:   func() int { return 10 },
				Total:    func() int { return 100 },
				HasMore:  hasMore.Get,
				OnNext:   func() { nextCalls++ },
			})
		})
	}, testkit.WithSize(640, 140), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	nextBtn, ok := h.AccessByRole(ui.RoleButton, "Next page")
	if !ok || !nextBtn.Disabled {
		t.Fatalf("known total with HasMore=false: next=%+v (ok=%v), want disabled", nextBtn, ok)
	}
	hasMore.Set(true)
	h.Frame()
	nextBtn, ok = h.AccessByRole(ui.RoleButton, "Next page")
	if !ok || nextBtn.Disabled {
		t.Fatalf("known total with HasMore=true: next=%+v (ok=%v), want enabled", nextBtn, ok)
	}
	h.ClickAt(nextBtn.Bounds.Center())
	if nextCalls != 1 {
		t.Fatalf("OnNext calls = %d, want 1", nextCalls)
	}
}

func TestPageNavDynamicGetterNotDoubleReadOnMount(t *testing.T) {
	page := ui.NewSignal(3)
	reads := 0
	h := testkit.New(t, func() {
		table.PageNav(func() int {
			reads++
			return page.Get()
		}, 20, table.PageNavOptions{OnPageChange: func(int) {}})
	}, testkit.WithSize(380, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	if reads != 1 {
		t.Fatalf("initial page getter reads = %d, want 1", reads)
	}
	page.Set(4)
	h.Frame()
	if reads != 2 {
		t.Fatalf("page getter reads after one update = %d, want 2", reads)
	}
}

func TestPaginationBusyDistinguishesFromExhaustedDisabled(t *testing.T) {
	busy := ui.NewSignal(true)
	hasMore := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			table.Pagination(table.PageOptions{
				Page:     func() int { return 1 },
				PageSize: func() int { return 10 },
				Loaded:   func() int { return 10 },
				Total:    func() int { return -1 },
				HasMore:  hasMore.Get,
				More:     true,
				Busy:     busy.Get,
				OnNext:   func() {},
			})
		})
	}, testkit.WithSize(640, 140), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	busyBtn, ok := h.AccessByRole(ui.RoleButton, "Load more")
	if !ok || !busyBtn.Disabled || !busyBtn.Busy {
		t.Fatalf("busy Load more semantics = %+v (found=%v), want disabled+busy", busyBtn, ok)
	}
	if _, ok := h.AccessByRole(ui.RoleStatus, "Loading…"); !ok {
		t.Fatalf("busy pagination missing Loading… status: %v", h.Texts())
	}
	busyImg := h.Image()

	h.SetLocale("zh-Hans")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "加载中…"); !ok {
		t.Fatalf("busy pagination missing Chinese loading status: %v", h.Texts())
	}

	h.SetLocale("en")
	busy.Set(false)
	hasMore.Set(false)
	h.Frame()
	exhaustedBtn, ok := h.AccessByRole(ui.RoleButton, "Load more")
	if !ok || !exhaustedBtn.Disabled || exhaustedBtn.Busy {
		t.Fatalf("exhausted Load more semantics = %+v (found=%v), want disabled+not busy", exhaustedBtn, ok)
	}
	if h.HasText("Loading…") {
		t.Fatal("exhausted pagination retained Loading… indicator")
	}
	exhaustedImg := h.Image()
	if string(busyImg.Pix) == string(exhaustedImg.Pix) {
		t.Fatal("busy and exhausted disabled pagination rendered identical pixels")
	}

	hasMore.Set(true)
	busy.Set(true)
	h.Frame()
	busy.Set(false)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if tableFrameActive(h) {
		t.Fatal("Busy -> idle transition left pending animation frames")
	}
}

func TestPaginationBusySteadyUnderReduceMotionAndDisabledAncestor(t *testing.T) {
	for _, tc := range []struct {
		name             string
		reduceMotion     bool
		disabledAncestor bool
	}{
		{"reduce-motion", true, false},
		{"disabled-ancestor", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nextCalls := 0
			opts := table.PageOptions{
				Page:     func() int { return 1 },
				PageSize: func() int { return 10 },
				Loaded:   func() int { return 10 },
				Total:    func() int { return -1 },
				HasMore:  prop.True,
				More:     true,
				Busy:     prop.True,
				OnNext:   func() { nextCalls++ },
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(tc.disabledAncestor).Children(func() {
					table.Pagination(opts)
				})
			}, testkit.WithSize(640, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(tc.reduceMotion))
			h.SetLocale("en")
			h.Frame()
			h.Advance(200 * time.Millisecond)
			settled := h.Image()

			h.Advance(200 * time.Millisecond)
			h.Advance(200 * time.Millisecond)
			if tableFrameActive(h) {
				t.Fatalf("%s left pending animation frames while busy", tc.name)
			}
			after := h.Image()
			if string(settled.Pix) != string(after.Pix) {
				t.Fatalf("%s changed pixels across idle Advance ticks", tc.name)
			}

			load, ok := h.AccessByRole(ui.RoleButton, "Load more")
			if !ok || !load.Disabled || !load.Busy {
				t.Fatalf("%s Load more semantics = %+v (found=%v)", tc.name, load, ok)
			}
			h.ClickAt(pt(load.Bounds.X+load.Bounds.W/2, load.Bounds.Y+load.Bounds.H/2))
			if nextCalls != 0 {
				t.Fatalf("%s fired Next callback %d times while busy", tc.name, nextCalls)
			}
		})
	}
}

func TestPageNavDisabledActivePageContrastIsDimmed(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
					return s.Background(tok.Get().Surface.Canvas)
				})).Children(func() {
					table.PageNav(2, 6, table.PageNavOptions{
						OnPageChange: func(int) {},
					}).Disabled(disabled)
				})
			}, testkit.WithSize(320, 80), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			tok := h.Tokens().Peek()

			enabledPix := string(h.Image().Pix)
			disabled.Set(true)
			h.Frame()
			disabledPix := string(h.Image().Pix)
			if enabledPix == disabledPix {
				t.Fatalf("%s: disabled PageNav active page painted identically to enabled", mode)
			}
			cur, ok := h.AccessByRole(ui.RoleButton, "Page 2")
			if !ok || !cur.Disabled {
				t.Fatalf("%s: disabled current page button missing or not disabled: %+v", mode, cur)
			}
			img := h.Image()
			primary := color.RGBA{R: tok.Text.Primary.R, G: tok.Text.Primary.G, B: tok.Text.Primary.B, A: 255}
			for y := int(cur.Bounds.Y); y < int(cur.Bounds.Y+cur.Bounds.H); y++ {
				for x := int(cur.Bounds.X); x < int(cur.Bounds.X+cur.Bounds.W); x++ {
					if img.RGBAAt(x, y) == primary {
						t.Fatalf("%s: disabled active page still paints full primary ink %v at (%d,%d)", mode, primary, x, y)
					}
				}
			}
		})
	}
}

func TestTableStaticNilConstantClosuresAndStyleTreeRow(t *testing.T) {
	var nilInt func() int
	var nilFloat *ui.Signal[float64]

	treeSelected := ui.NewSignal(false)
	reduced := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(4)).Children(func() {
			table.Pagination(table.PageOptions{})
			table.Pagination(table.PageOptions{Page: func() int { return 1 }, Loaded: func() int { return 1 }, Total: func() int { return 1 }})
			table.PageNav(nilInt, nilInt, table.PageNavOptions{})
			theme.WithReducedMotion(reduced, func() {
				table.PageNav(1, 3, table.PageNavOptions{})
			})
			table.CollectionNotice(table.CollectionNoticeOptions{})
			table.CollectionNotice(table.CollectionNoticeOptions{Count: func() int { return 0 }})
			table.ValueBarCell(nilFloat, table.ValueBarOptions{})
			theme.WithReducedMotion(reduced, func() {
				table.ValueBarCell(10, table.ValueBarOptions{
					Scale: func() float64 { return 20 },
					Text:  prop.Str("10"),
				})
			})
			_ = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(20, 20)), table.ValueBarEntranceOptions{})
			theme.WithReducedMotion(reduced, func() {
				_ = table.ValueBarEntranceProgress(ui.Box().Style(s.Size(20, 20)), table.ValueBarEntranceOptions{})
			})
			table.Table([]string{"a"}, func(v string) string { return v }, []ui.TableColumn{{ID: "c", Title: "Col", Width: 100}},
				func(v string, _ int) { ui.Text(v) }, table.Options{}).Style(s.Height(80))
			theme.WithReducedMotion(reduced, func() {
				table.Table([]string{"b"}, func(v string) string { return v }, []ui.TableColumn{{ID: "c", Title: "Col", Width: 100}},
					func(v string, _ int) { ui.Text(v) }, table.Options{
						HideSortColumnSurface: prop.False,
						SubtleSelection:       prop.True,
					}).Style(s.Height(80))
			})
			row := ui.Row().Children(func() { ui.Text("tree-node") })
			table.StyleTreeRow(row, 1, treeSelected)
		})
	}, testkit.WithSize(420, 400), testkit.WithMode(theme.AppearanceLight))

	treeSelected.Set(true)
	h.Frame()
	h.SetMode(theme.AppearanceDark)
	h.SetMode(theme.AppearanceBlack)
	if !h.HasText("tree-node") {
		t.Fatal("StyleTreeRow node missing")
	}
}

func TestCollectionNoticeNonZeroHandleWhenInitiallyNone(t *testing.T) {
	countSig := ui.NewSignal(5)
	errSig := ui.NewSignal("")
	var noticeEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			noticeEl = table.CollectionNotice(table.CollectionNoticeOptions{
				Count: countSig.Get,
				Error: errSig.Get,
			})
		})
	}, testkit.WithSize(400, 160), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	h.Frame()

	if !noticeEl.Valid() {
		t.Fatal("CollectionNotice returned a zero/invalid ui.Element when initially NoticeNone")
	}
	if _, ok := h.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("CollectionNotice should not expose a status role while NoticeNone")
	}

	// Transition from NoticeNone to NoticeErrorRetained and verify notice renders cleanly.
	errSig.Set("timeout")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, "Couldn’t refresh results: timeout. Previous results are still available."); !ok {
		t.Fatalf("CollectionNotice did not appear after transitioning from NoticeNone; texts=%v", h.Texts())
	}

	// Transition back to NoticeNone.
	errSig.Set("")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("CollectionNotice status role remained mounted after returning to NoticeNone")
	}
}

func TestPaginationAndPageNavBlockSynchronousAncestorDisable(t *testing.T) {
	t.Run("Pagination", func(t *testing.T) {
		disabledSig := ui.NewSignal(false)
		pageSig := ui.NewSignal(2)
		prevCalls, nextCalls := 0, 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabledSig).Children(func() {
				table.Pagination(table.PageOptions{
					Page:       pageSig.Get,
					PageSize:   func() int { return 10 },
					Loaded:     func() int { return 10 },
					Total:      func() int { return 30 },
					HasMore:    func() bool { return true },
					OnPrevious: func() { prevCalls++ },
					OnNext:     func() { nextCalls++ },
				})
			})
		}, testkit.WithSize(500, 140), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.Frame()

		// Zero-frame synchronous disable between press and release must block click.
		prevBtn := h.MustAccessByRole(ui.RoleButton, "Previous page")
		prevPt := testkit.AccessCenter(prevBtn)
		h.Press(prevPt, 0)
		disabledSig.Set(true)
		h.Release(prevPt)
		h.Frame()
		if prevCalls != 0 {
			t.Fatalf("Pagination Previous fired %d times while ancestor was synchronously disabled", prevCalls)
		}

		// Re-enable and verify next button also blocks zero-frame disable on release.
		disabledSig.Set(false)
		h.Frame()
		nextBtn := h.MustAccessByRole(ui.RoleButton, "Next page")
		nextPt := testkit.AccessCenter(nextBtn)
		h.Press(nextPt, 0)
		disabledSig.Set(true)
		h.Release(nextPt)
		h.Frame()
		if nextCalls != 0 {
			t.Fatalf("Pagination Next fired %d times while ancestor was synchronously disabled", nextCalls)
		}

		// Re-enable and verify normal clicks still work.
		disabledSig.Set(false)
		h.Frame()
		h.MustClick("Previous page")
		h.MustClick("Next page")
		if prevCalls != 1 || nextCalls != 1 {
			t.Fatalf("Pagination did not recover after re-enabling: prev=%d next=%d", prevCalls, nextCalls)
		}
	})

	t.Run("PageNav", func(t *testing.T) {
		disabledSig := ui.NewSignal(false)
		pageSig := ui.NewSignal(2)
		var changes []int

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabledSig).Children(func() {
				table.PageNav(pageSig.Get, 5, table.PageNavOptions{
					OnPageChange: func(p int) { changes = append(changes, p) },
				})
			})
		}, testkit.WithSize(500, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Test arrow button and numbered page button under zero-frame synchronous ancestor disable.
		for _, label := range []string{"Previous page", "Next page", "Page 3"} {
			btn := h.MustAccessByRole(ui.RoleButton, label)
			center := testkit.AccessCenter(btn)
			h.Press(center, 0)
			disabledSig.Set(true)
			h.Release(center)
			h.Frame()
			disabledSig.Set(false)
			h.Frame()
		}
		if len(changes) != 0 {
			t.Fatalf("PageNav emitted %v while ancestor was synchronously disabled", changes)
		}

		// Normal click after re-enabling still works.
		h.MustClick("Page 3")
		if len(changes) != 1 || changes[0] != 3 {
			t.Fatalf("PageNav did not recover after re-enabling: changes=%v", changes)
		}
	})
}

func TestPaginationAndPageNavOffElementReleaseDoesNotSwallowKeyboard(t *testing.T) {
	t.Run("pagination next button", func(t *testing.T) {
		nextCalls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				table.Pagination(table.PageOptions{
					Page:     func() int { return 1 },
					PageSize: func() int { return 10 },
					Loaded:   func() int { return 10 },
					Total:    func() int { return 30 },
					HasMore:  prop.True,
					OnNext:   func() { nextCalls++ },
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")

		nextBtn := h.MustAccessByRole(ui.RoleButton, "Next page")
		if nextBtn.Disabled {
			t.Fatalf("expected enabled Next page button: %+v", nextBtn)
		}
		center := nextBtn.Bounds.Center()
		// Press on button (focusing it), drag outside bounds, release outside.
		h.Press(center, 0)
		h.MoveTo(pt(2, 2))
		h.Release(pt(2, 2))
		if nextCalls != 0 {
			t.Fatalf("off-element release should not click: got %d", nextCalls)
		}
		// Immediately send Enter without inserting a Frame/Post pump.
		h.Key(0, ui.KeyEnter)
		if nextCalls != 1 {
			t.Fatalf("Enter immediately after off-element release was swallowed: calls=%d, want 1", nextCalls)
		}

		// Repeat with Space press/release.
		h.Press(center, 0)
		h.MoveTo(pt(2, 2))
		h.Release(pt(2, 2))
		h.Key(0, ui.KeySpace)
		if nextCalls != 2 {
			t.Fatalf("Space immediately after off-element release was swallowed: calls=%d, want 2", nextCalls)
		}
	})

	t.Run("pagenav arrow button", func(t *testing.T) {
		var intents []int
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				table.PageNav(2, 8, table.PageNavOptions{
					OnPageChange: func(p int) { intents = append(intents, p) },
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		nextBtn := h.MustAccessByRole(ui.RoleButton, "Next page")
		center := nextBtn.Bounds.Center()
		h.Press(center, 0)
		h.MoveTo(pt(2, 2))
		h.Release(pt(2, 2))
		if len(intents) != 0 {
			t.Fatalf("off-element release should not emit intent: %v", intents)
		}
		h.Key(0, ui.KeyEnter)
		if len(intents) != 1 || intents[0] != 3 {
			t.Fatalf("Enter immediately after off-element release was swallowed: intents=%v", intents)
		}
	})
}

func TestPageNavNumeralsFitAtZoom(t *testing.T) {
	for _, page := range []int{100, 1234567, 1234567890, math.MaxInt} {
		t.Run(strconv.Itoa(page), func(t *testing.T) {
			var ctx *ui.Context
			h := testkit.New(t, func() {
				ctx = ui.Current()
				table.PageNav(page, math.MaxInt, table.PageNavOptions{OnPageChange: func(int) {}})
			}, testkit.WithSize(1800, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("zh-Hans")
			const zoom = 1.5
			h.SetZoom(zoom)
			h.Frame()
			tok := h.Tokens().Peek()
			var lastRight float32
			start := min(page-2, math.MaxInt-4)
			for i := range 5 {
				p := start + i
				text := strconv.Itoa(p)
				size := tok.Typography.Micro
				if p < 1000 {
					size = tok.Typography.Body
				}
				weight := s.Regular
				if p == page {
					weight = s.Semibold
				}
				natural := ctx.ShapeText(text, s.Of(s.FontSize(size), s.FontWeight(weight), s.FontFeatures("tnum"), s.SingleLine(true)), 0).Width * zoom
				btn, ok := h.Find("第 " + groupPageDigits(p) + " 页")
				label, shown := h.Find(text)
				if !ok || !shown || label.W+.01 < natural || label.X+.01 < btn.X || label.X+label.W > btn.X+btn.W+.01 || btn.X < lastRight-.01 {
					t.Fatalf("page %d natural=%g label=%+v button=%+v previous right=%g", p, natural, label, btn, lastRight)
				}
				if page == 100 && pageNavTestAbs(btn.W-34*zoom) > .01 {
					t.Fatalf("ordinary page width=%g", btn.W)
				}
				lastRight = btn.X + btn.W
			}
		})
	}
}

func TestPageNavResponsiveWindow(t *testing.T) {
	page := ui.NewSignal(math.MaxInt - 10)
	h := testkit.New(t, func() {
		table.PageNav(page.Get, math.MaxInt, table.PageNavOptions{OnPageChange: page.Set})
	}, testkit.WithSize(1200, 110), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("zh-Hans")
	current := func() ui.Rect { return h.MustAccessNamed("第 " + groupPageDigits(page.Peek()) + " 页").Bounds }
	slot := current().W
	if slot <= 34 {
		t.Fatalf("large page width = %g", slot)
	}
	for _, n := range []int{5, 4, 3, 2, 1, 5} {
		width := 70 + float32(n)*(slot+2)
		h.Resize(width, 110)
		h.SettleFrames(2)
		want := make([]string, n)
		for i := range n {
			want[i] = strconv.Itoa(page.Peek() - n/2 + i)
		}
		for range 3 {
			if got := pageNumerals(h.Texts()); !slices.Equal(got, want) {
				t.Fatalf("width %g got %v, want %v", width, got, want)
			}
			prev, next := h.MustAccessNamed("上一页").Bounds, h.MustAccessNamed("下一页").Bounds
			r := current()
			if prev.X < -.01 || next.X+next.W > width+.01 || r.X < prev.X+prev.W || r.X+r.W > next.X || r.W < slot-.01 || tableFrameActive(h) {
				t.Fatalf("width=%g previous=%+v current=%+v next=%+v active=%t", width, prev, r, next, tableFrameActive(h))
			}
			h.Frame()
		}
	}
}

func TestPageNavCompactWindowAtZoom(t *testing.T) {
	for _, zoom := range []float32{1.5, .5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			// Start with five slots, then zoom into 200 content DIPs.
			width := 200 * zoom
			h := testkit.New(t, func() {
				table.PageNav(6, 12, table.PageNavOptions{OnPageChange: func(int) {}})
			}, testkit.WithSize(width, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("zh-Hans")
			h.SetZoom(zoom / 1.5)
			h.SettleFrames(2)
			if got := pageNumerals(h.Texts()); !slices.Equal(got, []string{"4", "5", "6", "7", "8"}) {
				t.Fatalf("wide pages=%v", got)
			}

			h.SetZoom(zoom)
			for frame := range 3 {
				got := pageNumerals(h.Texts())
				prev, next := h.MustAccessNamed("上一页").Bounds, h.MustAccessNamed("下一页").Bounds
				if !slices.Equal(got, []string{"5", "6", "7"}) || prev.X < -.01 || next.X+next.W > width+.01 ||
					pageNavTestAbs(prev.W-34*zoom) > .01 || pageNavTestAbs(next.W-34*zoom) > .01 {
					t.Fatalf("frame=%d width=%g pages=%v previous=%+v next=%+v", frame, width, got, prev, next)
				}
				h.Frame()
			}
		})
	}
}

func TestPageBoundaryFocus(t *testing.T) {
	for _, kind := range []string{"PageNav", "Pagination"} {
		for _, action := range []string{"single", "held", "mouse", "busy", "reject", "shrink"} {
			t.Run(kind+"/"+action, func(t *testing.T) {
				watch := action == "busy" || action == "reject" || action == "shrink"
				count, page, busy := ui.NewSignal(5), ui.NewSignal(1), ui.NewSignal(false)
				want := []int{2, 3, 4, 5}
				if watch {
					count.Set(2)
					want = want[:1]
				}
				var root ui.Element
				var intents []int
				var escaped int
				request := func(i int) { intents = append(intents, i); page.Set(i) }
				h := testkit.New(t, func() {
					ui.Shortcut(0, ui.KeyEnter, func() {
						if ui.Current().ShortcutRepeated() {
							escaped++
						}
					})
					ui.Watch(page.Get, func(next, _ int) {
						if next != count.Peek() {
							return
						}
						switch action {
						case "busy":
							busy.Set(true)
						case "reject":
							page.Set(1)
						case "shrink":
							count.Set(1)
							page.Set(1)
						}
					})
					ui.Column().Style(s.Padding(12)).Children(func() {
						if kind == "PageNav" {
							root = table.PageNav(page.Get, count.Get, table.PageNavOptions{Busy: busy.Get, OnPageChange: request})
						} else {
							root = table.Pagination(table.PageOptions{
								Page: page.Get, Total: count.Get, PageSize: prop.IntVal(1), Busy: busy.Get,
								HasMore:    func() bool { return page.Get() < count.Get() },
								OnPrevious: func() { request(page.Peek() - 1) },
								OnNext:     func() { request(page.Peek() + 1) },
							})
						}
						ui.Button("After")
					})
				}, testkit.WithSize(520, 240), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()
				checkOrdinaryFocus := func() {
					t.Helper()
					for _, node := range h.AccessAll() {
						if node.Focusable && node.Role != ui.RoleButton {
							t.Fatalf("unexpected focus target %q", node.Name)
						}
					}
				}
				checkOrdinaryFocus()
				h.MustFocus("Next page")
				switch action {
				case "held":
					h.KeyPress(0, ui.KeyEnter)
					for range 5 {
						h.KeyRepeat(0, ui.KeyEnter)
					}
					h.KeyRelease(0, ui.KeyEnter)
				case "mouse":
					for range 4 {
						h.MustClick("Next page")
					}
				case "single":
					for i := range 6 {
						h.Key(0, ui.KeyEnter)
						if i == 0 {
							checkOrdinaryFocus()
						}
					}
				default:
					h.Key(0, ui.KeyEnter)
				}
				prev := h.MustAccessByRole(ui.RoleButton, "Previous page")
				next := h.MustAccessByRole(ui.RoleButton, "Next page")
				if !slices.Equal(intents, want) || escaped != 0 {
					t.Fatalf("intents=%v escaped repeats=%d", intents, escaped)
				}
				switch action {
				case "busy", "reject", "shrink":
					if !prev.Disabled || next.Disabled != (action != "reject") {
						t.Fatalf("disabled previous=%t next=%t", prev.Disabled, next.Disabled)
					}
				default:
					if page.Peek() != 5 || !root.Focused() || prev.Disabled || !next.Disabled {
						t.Fatalf("page=%d focus=%v", page.Peek(), root.Focused())
					}
					if action == "mouse" && root.FocusVisible() {
						t.Fatal("mouse showed keyboard focus")
					}
					h.Key(0, ui.KeyTab)
					if !h.Focused("Previous page") {
						t.Fatal("Tab did not reach previous page")
					}
					h.Key(0, ui.KeyEnter)
					if page.Peek() != 4 {
						t.Fatal("previous page did not activate")
					}
				}
			})
		}
	}
}
