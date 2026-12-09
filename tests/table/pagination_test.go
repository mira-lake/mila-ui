package table_test

import (
	"fmt"
	"image/color"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaginationIntentsAndAvailability(t *testing.T) {
	next, previous := 0, 0
	o := table.PageOptions{Page: 1, PageSize: 5, Loaded: 5, Total: -1, HasMore: true, OnNext: func() { next++ }, OnPrevious: func() { previous++ }}
	status := table.CollectionStatus{Count: 5, Error: "offline"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Children(func() { table.Pagination(c, o); table.CollectionNotice(c, status); ui.Text(c, "retained row") })
	}, 390, 844)
	_ = tt.Click("上一页")
	if previous != 0 {
		t.Fatal("previous on first page")
	}
	if err := tt.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	if next != 1 {
		t.Fatal("no next intent")
	}
	found := false
	for _, x := range tt.Texts() {
		if strings.Contains(x, "已载入 5 · 总量未知") {
			found = true
		}
	}
	if !found {
		t.Fatal("positive unknown rendered as zero")
	}
	o.Busy = true
	tt.Frame()
	_ = tt.Click("下一页")
	if next != 1 {
		t.Fatal("busy executed")
	}
	o.Busy = false
	o.More = true
	tt.Frame()
	if err := tt.Click("加载更多"); err != nil {
		t.Fatal(err)
	}
	o.HasMore = false
	tt.Frame()
	_ = tt.Click("加载更多")
	if next != 2 {
		t.Fatal("exhausted executed")
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Load more") {
		t.Fatal("expected localized English Load more button")
	}
	for _, s := range []table.CollectionStatus{{Unknown: true}, {Loading: true}, {Count: 0}} {
		status = s
		tt.Frame()
		if _, ok := tt.Find("retained row"); !ok {
			t.Fatal("notice hid retained content")
		}
	}
}

func TestCollectionNoticeAndQueryBarFollowLocale(t *testing.T) {
	status := table.CollectionStatus{Count: 2, Error: "host service offline"}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			table.QueryBar(c, func() { ui.Text(c, "Caller filter") })
			table.CollectionNotice(c, status)
		})
	}, 700, 280)
	if _, ok := tt.AccessByRole(ui.RoleToolbar, "查询工具条"); !ok {
		t.Fatal("missing Chinese query toolbar name")
	}
	tt.SetLocale("en-GB")
	if _, ok := tt.AccessByRole(ui.RoleToolbar, "Query toolbar"); !ok {
		t.Fatal("missing English query toolbar name")
	}
	for _, tc := range []struct {
		status table.CollectionStatus
		text   string
	}{
		{status, "Couldn’t refresh results: host service offline. Previous results are still available."},
		{table.CollectionStatus{Error: "offline"}, "Couldn’t load results: offline. There are no results to display."},
		{table.CollectionStatus{Loading: true, Count: 2}, "Refreshing results. Previous results are still available."},
		{table.CollectionStatus{Loading: true}, "Loading results…"},
		{table.CollectionStatus{Unknown: true}, "Results haven’t been loaded. The total is unknown."},
		{table.CollectionStatus{}, "No matches"},
	} {
		status = tc.status
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, tc.text); !ok || !tt.HasText("Caller filter") {
			t.Errorf("status %+v missing %q in %v", status, tc.text, tt.Texts())
		}
	}
}

func TestPaginationFooterKeepsActionsStableAcrossDigitCount(t *testing.T) {
	for _, width := range []float32{380, 733, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			page, loaded := 9, 9
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(24).Children(func() {
					table.Pagination(c, table.PageOptions{
						Page: page, PageSize: 1, Loaded: loaded, Total: 100,
						HasMore: true, OnPrevious: func() {}, OnNext: func() {},
					})
				})
			}, int(width), 240)
			tt.SetLocale("en")
			before, ok := tt.Find("Next page")
			if !ok {
				t.Fatal("missing next action")
			}
			page, loaded = 10, 10
			tt.Frame()
			after, _ := tt.Find("Next page")
			previous, _ := tt.Find("Previous page")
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
	page, pageCount := 1, 0
	var intents []int
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("pager")
			table.PageNav(c, table.PageNavOptions{
				Page:      page,
				PageCount: pageCount,
				OnPageChange: func(next int) {
					intents = append(intents, next)
					page = next
				},
			})
		})
	}, 480, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	nav, ok := tt.AccessByRole(ui.RoleNavigation, "分页导航")
	if !ok {
		t.Fatal("missing navigation landmark when PageCount <= 0")
	}
	if nav.Disabled || len(pageNumerals(tt.Texts())) != 0 || tt.FramePending() {
		t.Fatalf("empty PageNav invented pages or pending frames: texts=%v pending=%v", tt.Texts(), tt.FramePending())
	}

	pageCount = 1
	tt.Frame()
	if !reflect.DeepEqual(pageNumerals(tt.Texts()), []string{"1"}) {
		t.Fatalf("PageCount=1 numerals = %v, want [1]", pageNumerals(tt.Texts()))
	}
	prevBtn, _ := tt.AccessByRole(ui.RoleButton, "上一页")
	nextBtn, _ := tt.AccessByRole(ui.RoleButton, "下一页")
	curBtn, _ := tt.AccessByRole(ui.RoleButton, "第 1 页")
	if !prevBtn.Disabled || !nextBtn.Disabled || curBtn.Current != ui.CurrentPage {
		t.Fatalf("PageCount=1 boundary/current mismatch: prev=%+v next=%+v cur=%+v", prevBtn, nextBtn, curBtn)
	}
	_ = tt.Click("1")
	if len(intents) != 0 {
		t.Fatalf("clicking already active page emitted duplicate intent: %v", intents)
	}

	pageCount = 3
	page = 2
	tt.Frame()
	if !reflect.DeepEqual(pageNumerals(tt.Texts()), []string{"1", "2", "3"}) {
		t.Fatalf("PageCount=3 numerals = %v, want [1 2 3]", pageNumerals(tt.Texts()))
	}

	pageCount = 12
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
		page = p
		tt.Frame()
		if got := pageNumerals(tt.Texts()); !reflect.DeepEqual(got, wantWindows[p]) {
			t.Fatalf("page=%d window = %v, want %v", p, got, wantWindows[p])
		}
		info, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("第 %d 页", p))
		if !ok || info.Current != ui.CurrentPage {
			t.Fatalf("page=%d missing CurrentPage: %+v", p, info)
		}
	}
}

func TestPageNavClickFiveSlidesOutSixAndSettles(t *testing.T) {
	page := 1
	var intents []int
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("pager")
			table.PageNav(c, table.PageNavOptions{
				Page:      page,
				PageCount: 6,
				OnPageChange: func(next int) {
					intents = append(intents, next)
					page = next
				},
			})
		})
	}, 480, 200)

	if tt.FramePending() {
		t.Fatal("initial mount must start at rest without requesting frames")
	}
	r5Initial, ok := tt.Find("第 5 页")
	if !ok {
		t.Fatal("missing page 5 before click")
	}

	if err := tt.Click("5"); err != nil {
		t.Fatalf("click 5: %v", err)
	}
	if !reflect.DeepEqual(intents, []int{5}) || page != 5 {
		t.Fatalf("after click 5: intents=%v page=%d", intents, page)
	}
	if !tt.FramePending() {
		t.Fatal("expected spring animation frames after clicking 5")
	}

	tt.Advance(70 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "第 1 页"); ok {
		t.Fatal("outgoing page 1 must not remain an accessible button once window targets 2..6")
	}
	if !tt.HasText("1") || !tt.HasText("6") {
		t.Fatalf("expected mid-flight conveyor to carry outgoing 1 and incoming 6; got texts %v", tt.Texts())
	}
	r6Early, ok := tt.Find("第 6 页")
	if !ok {
		t.Fatal("incoming page 6 button missing mid-flight")
	}

	tt.Advance(90 * time.Millisecond)
	r6Mid, _ := tt.Find("第 6 页")
	if !(r6Mid.X < r6Early.X) {
		t.Fatalf("expected page 6 to slide left from right edge: early=%v mid=%v", r6Early.X, r6Mid.X)
	}

	tt.Advance(800 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("animation must stop requesting frames once settled")
	}
	if got := pageNumerals(tt.Texts()); !reflect.DeepEqual(got, []string{"2", "3", "4", "5", "6"}) {
		t.Fatalf("settled numerals = %v, want [2 3 4 5 6]", got)
	}
	r6Settled, _ := tt.Find("第 6 页")
	r5Settled, _ := tt.Find("第 5 页")
	if pageNavTestAbs(r6Settled.X-r5Initial.X) > 0.5 {
		t.Fatalf("page 6 settled X = %v, want slot-4 X %v", r6Settled.X, r5Initial.X)
	}
	if !(r5Settled.X < r6Settled.X) {
		t.Fatalf("page 5 settled X = %v should sit one slot left of page 6 (%v)", r5Settled.X, r6Settled.X)
	}
	p5Info, _ := tt.AccessByRole(ui.RoleButton, "第 5 页")
	if p5Info.Current != ui.CurrentPage {
		t.Fatalf("settled page 5 lost CurrentPage: %+v", p5Info)
	}
}

func TestPageNavRapidConsecutiveAndReverseClicks(t *testing.T) {
	page := 1
	var intents []int
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("pager")
			table.PageNav(c, table.PageNavOptions{
				Page:      page,
				PageCount: 12,
				OnPageChange: func(next int) {
					intents = append(intents, next)
					page = next
				},
			})
		})
	}, 520, 200)

	// Rapid forward sequence while mid-flight: 1 -> click 5 -> Next (6) -> Next (7).
	if err := tt.Click("5"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("下一页"); err != nil {
		t.Fatal(err)
	}

	// Immediately reverse mid-flight toward page 4 while belt is still sliding right.
	tt.Advance(40 * time.Millisecond)
	r5BeforeReverse, _ := tt.Find("第 5 页")
	if err := tt.Click("第 5 页"); err != nil {
		t.Fatalf("mid-flight reverse click on page 5: %v", err)
	}
	tt.Advance(40 * time.Millisecond)
	if err := tt.Click("上一页"); err != nil {
		t.Fatalf("mid-flight reverse previous click: %v", err)
	}
	r5AfterReverse, _ := tt.Find("第 5 页")
	if r5AfterReverse.X == r5BeforeReverse.X && !tt.FramePending() {
		t.Fatal("expected continuous mid-flight retargeting on reversal")
	}

	wantIntents := []int{5, 6, 7, 5, 4}
	if !reflect.DeepEqual(intents, wantIntents) || page != 4 {
		t.Fatalf("rapid+reverse intents = %v (page=%d), want %v (page=4)", intents, page, wantIntents)
	}

	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("frame still pending after mid-flight reversal settled")
	}
	if got := pageNumerals(tt.Texts()); !reflect.DeepEqual(got, []string{"2", "3", "4", "5", "6"}) {
		t.Fatalf("settled window after reversal = %v, want [2 3 4 5 6]", got)
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "第 4 页")
	if !ok || info.Current != ui.CurrentPage {
		t.Fatalf("page 4 missing CurrentPage after reversal: %+v", info)
	}
}

func TestPageNavExternalUpdatesKeyboardFocusAndReduceMotion(t *testing.T) {
	callerPage, pageCount := 99, 12
	reduceMotion := false
	callbacks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("pager")
			table.PageNav(c, table.PageNavOptions{
				Page:         callerPage,
				PageCount:    pageCount,
				ReduceMotion: reduceMotion,
				OnPageChange: func(next int) {
					callbacks++
					callerPage = next
				},
			})
		})
	}, 520, 200)

	// Out-of-bounds callerPage clamps display without mutating callerPage or invoking callback.
	if callerPage != 99 || callbacks != 0 {
		t.Fatalf("render mutated caller state: callerPage=%d callbacks=%d", callerPage, callbacks)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "第 12 页"); !ok || info.Current != ui.CurrentPage {
		t.Fatalf("clamped page 12 not marked current: %+v", info)
	}

	// External PageCount shrink while animating must drop stale high pages immediately.
	callerPage = 10
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	callerPage, pageCount = 2, 3
	tt.Frame()
	if got := pageNumerals(tt.Texts()); !reflect.DeepEqual(got, []string{"1", "2", "3"}) {
		t.Fatalf("after external PageCount shrink, numerals = %v, want [1 2 3]", got)
	}
	if tt.FramePending() {
		t.Fatal("PageCount shrink must snap cleanly without stale ghost frames")
	}

	// Keyboard traversal and focus retention when window shifts (Page 3 -> Enter on Page 4 shifts 1..5 to 2..6).
	callerPage, pageCount = 3, 8
	tt.Frame()
	// Tab order: Previous -> Page 1 -> Page 2 -> Page 3 -> Page 4.
	for range 5 {
		tt.Key(0, ui.KeyTab)
	}
	p4Before, ok := tt.AccessByRole(ui.RoleButton, "第 4 页")
	if !ok || !p4Before.Focused {
		t.Fatalf("expected Tab to focus page 4; got %+v", p4Before)
	}
	tt.Key(0, ui.KeyEnter)
	if callerPage != 4 || callbacks != 1 {
		t.Fatalf("Enter on focused page 4 did not emit intent: callerPage=%d callbacks=%d", callerPage, callbacks)
	}
	p4After, ok := tt.AccessByRole(ui.RoleButton, "第 4 页")
	if !ok || !p4After.Focused || p4After.Current != ui.CurrentPage {
		t.Fatalf("page 4 lost focus or CurrentPage when window shifted 1..5 -> 2..6: %+v", p4After)
	}
	tt.Advance(time.Second)

	// Component-level ReduceMotion jumps immediately with zero pending animation frames.
	reduceMotion = true
	tt.Frame()
	if err := tt.Click("第 6 页"); err != nil {
		t.Fatal(err)
	}
	if callerPage != 6 || tt.FramePending() {
		t.Fatalf("ReduceMotion jump left pending frames or wrong page: page=%d pending=%v", callerPage, tt.FramePending())
	}
	if got := pageNumerals(tt.Texts()); !reflect.DeepEqual(got, []string{"4", "5", "6", "7", "8"}) {
		t.Fatalf("ReduceMotion window = %v, want [4 5 6 7 8]", got)
	}
}

func TestPageNavFarJumpEntersNearDestination(t *testing.T) {
	page := 2
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(24).Children(func() {
			table.PageNav(c.Key("pager"), table.PageNavOptions{
				Page: page, PageCount: 50,
				OnPageChange: func(next int) { page = next },
			})
			ui.Button(c, "Last page").OnClick(func() { page = 50 })
			ui.Button(c, "First page").OnClick(func() { page = 1 })
		})
	}, 520, 200)

	for _, jump := range []struct {
		label string
		page  int
	}{
		{"Last page", 50},
		{"First page", 1},
	} {
		if err := tt.Click(jump.label); err != nil {
			t.Fatal(err)
		}
		if !tt.FramePending() {
			t.Fatal("far jump must retain a short directional spring")
		}
		for range 24 {
			for p := 20; p <= 30; p++ {
				if tt.HasText(fmt.Sprint(p)) {
					t.Fatalf("far jump toward %d swept unrelated page %d", jump.page, p)
				}
			}
			tt.Advance(20 * time.Millisecond)
		}
		tt.Advance(time.Second)
		info, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("第 %d 页", jump.page))
		if !ok || info.Current != ui.CurrentPage || page != jump.page || tt.FramePending() {
			t.Fatalf("far jump did not settle on %d: info=%+v page=%d pending=%v", jump.page, info, page, tt.FramePending())
		}
	}
}

func TestPageNavLargeRangeStaysBounded(t *testing.T) {
	page := 1
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("pager")
			table.PageNav(c, table.PageNavOptions{
				Page:         page,
				PageCount:    1000,
				OnPageChange: func(next int) { page = next },
			})
		})
	}, 520, 200)

	page = 998
	tt.Frame()
	for range 20 {
		tt.Advance(30 * time.Millisecond)
		if n := len(pageNumerals(tt.Texts())); n > 11 {
			t.Fatalf("unbounded transit elements built on 1000-page jump: %d numerals", n)
		}
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("large jump failed to settle")
	}
	if got := pageNumerals(tt.Texts()); !reflect.DeepEqual(got, []string{"996", "997", "998", "999", "1000"}) {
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
			tt := ui.NewTester(func(c *ui.Context) {
				table.PageNav(c, table.PageNavOptions{Page: page, PageCount: count, ReduceMotion: true, OnPageChange: func(int) {}})
			}, 500, 100)
			start := min(page-2, count-4)
			assertPageNavPitch(t, tt, start, 5)
			if tt.FramePending() {
				t.Fatal("reduced-motion geometry left a pending frame")
			}
		})
	}
}

func TestPageNavLargePageMotionGeometry(t *testing.T) {
	for _, base := range []int{100, 10_000_000, 1_000_000_000, int(^uint(0)>>1) - 10} {
		t.Run(fmt.Sprint(base), func(t *testing.T) {
			page := base
			tt := ui.NewTester(func(c *ui.Context) {
				table.PageNav(c.Key("pager"), table.PageNavOptions{Page: page, PageCount: base + 10, OnPageChange: func(next int) { page = next }})
			}, 500, 100)
			// One/two-slot shifts, reversals before rest, then far jumps both
			// locally and across the entire page range.
			for _, next := range []int{base + 1, base, base + 2, base, base + 8, base + 10, base - 8, 1, base} {
				old := page
				page = next
				tt.Frame()
				if !tt.FramePending() {
					t.Fatalf("%d -> %d did not animate", old, next)
				}
				var earlyX float32
				for frame := range 4 {
					tt.Advance(20 * time.Millisecond)
					start := min(max(page-2, 1), base+6)
					assertPageNavPitch(t, tt, start, 5)
					middle, _ := tt.Find("第 " + groupPageDigits(start+2) + " 页")
					if frame == 0 {
						earlyX = middle.X
					} else if frame == 3 && pageNavTestAbs(middle.X-earlyX) < .1 {
						t.Fatalf("%d -> %d belt did not move between frames", old, next)
					}
					numerals := pageNumerals(tt.Texts())
					if len(numerals) > 11 {
						t.Fatalf("unbounded numeral count: %v", numerals)
					}
					for _, text := range numerals {
						p, err := strconv.Atoi(text)
						if err != nil {
							t.Fatal(err)
						}
						if p < start-3 || p-start > 7 {
							t.Fatalf("jump to %d swept unrelated page %d", page, p)
						}
						// Includes transient outgoing numerals, whose geometry must
						// share the same local reference as interactive buttons.
						r, ok := tt.Find(text)
						anchor, found := tt.Find(fmt.Sprint(start + 2))
						if !ok || !found {
							t.Fatalf("missing numeral %d or anchor", p)
						}
						if pageNavTestAbs(r.W-anchor.W) < .01 && pageNavTestAbs((r.X+r.W/2)-(anchor.X+anchor.W/2)-float32(p-(start+2))*36) > .02 {
							t.Fatalf("page %d transit geometry: rect=%+v anchor=%+v", p, r, anchor)
						}
					}
				}
				if old == base && next == base+1 && !tt.HasText(fmt.Sprint(base-2)) {
					t.Fatal("near jump lost the outgoing numeral")
				}
			}
			tt.Advance(time.Second)
			assertPageNavPitch(t, tt, base-2, 5)
			info, ok := tt.AccessByRole(ui.RoleButton, "第 "+groupPageDigits(base)+" 页")
			if !ok || info.Current != ui.CurrentPage || tt.FramePending() || len(pageNumerals(tt.Texts())) != 5 {
				t.Fatalf("failed to converge: current=%+v texts=%v pending=%v", info, tt.Texts(), tt.FramePending())
			}
		})
	}
}

func assertPageNavPitch(t *testing.T, tt *ui.Tester, start, count int) {
	t.Helper()
	var previous float32
	previousIndex, pairs := -1, 0
	for i := range count {
		page := start + i
		r, ok := tt.Find("第 " + groupPageDigits(page) + " 页")
		if !ok {
			t.Fatalf("missing page %d", page)
		}
		if r.W < 33.99 { // Find returns clipped bounds for entering/leaving slots.
			continue
		}
		center := r.X + r.W/2
		if previousIndex >= 0 && pageNavTestAbs(center-previous-float32(i-previousIndex)*36) > .01 {
			t.Fatalf("page %d center pitch = %g DIP, want 36 (centers %g, %g)", page, center-previous, previous, center)
		}
		if previousIndex >= 0 {
			pairs++
		}
		previous, previousIndex = center, i
	}
	if pairs < 1 {
		t.Fatal("fewer than two full slots available for pitch measurement")
	}
}

func groupPageDigits(page int) string {
	s := strconv.Itoa(page)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func pageNumerals(texts []string) []string {
	var out []string
	for _, s := range texts {
		if s == "" {
			continue
		}
		digits := true
		for i := 0; i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				digits = false
				break
			}
		}
		if digits {
			out = append(out, s)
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
	page := 1
	var intents []int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			table.PageNav(c.Key("pager"), table.PageNavOptions{
				Page: page, PageCount: 100,
				OnPageChange: func(next int) { intents = append(intents, next) },
			})
		})
	}, 520, 200)

	page = 50
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "第 52 页"); ok {
		t.Error("fully faded page 52 exposed as a button during far-jump entry")
	}
	// The forward arrow follows Previous and the four incoming visible pages.
	for range 6 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(intents, []int{51}) {
		t.Fatalf("Tab and Enter activated %v, want the forward arrow (51)", intents)
	}

	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("far jump left pending frames after settling")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	last, ok := tt.AccessByRole(ui.RoleButton, "第 52 页")
	if !ok || !last.Focused {
		t.Fatalf("page 52 did not join the tab order after entry: %+v", last)
	}
	tt.Key(0, ui.KeySpace)
	if !reflect.DeepEqual(intents, []int{51, 52}) {
		t.Fatalf("visible incoming page did not activate: %v", intents)
	}
	current, _ := tt.AccessByRole(ui.RoleButton, "第 50 页")
	if current.Current != ui.CurrentPage || tt.FramePending() {
		t.Fatal("host rejection changed the current page or started motion")
	}

	page = 100
	tt.Frame()
	current, ok = tt.AccessByRole(ui.RoleButton, "第 100 页")
	if !ok || current.Current != ui.CurrentPage {
		t.Fatalf("host's current page was hidden during entry: %+v", current)
	}
}

func TestPageNavAvailabilityAndMaxIntIntent(t *testing.T) {
	o := table.PageNavOptions{Page: math.MaxInt - 1, PageCount: math.MaxInt, ReduceMotion: true}
	var intents []int
	accept := false
	onChange := func(next int) {
		intents = append(intents, next)
		if accept {
			o.Page = next
		}
	}
	o.OnPageChange = onChange
	tt := ui.NewTester(func(c *ui.Context) {
		table.PageNav(c.Key("pager"), o)
	}, 520, 200)

	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	current := func(page int) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, "第 "+groupPageDigits(page)+" 页")
		if !ok || info.Current != ui.CurrentPage {
			t.Fatalf("page %d is not current: %+v", page, info)
		}
	}
	click("下一页")
	current(math.MaxInt - 1)
	if !reflect.DeepEqual(intents, []int{math.MaxInt}) {
		t.Fatalf("host rejection got intents %v", intents)
	}
	for _, state := range []struct {
		busy, disabled bool
		callback       func(int)
	}{
		{true, false, onChange},
		{true, true, onChange},
		{false, true, onChange},
		{false, false, nil},
	} {
		o.Busy, o.Disabled, o.OnPageChange = state.busy, state.disabled, state.callback
		tt.Frame()
		nav, ok := tt.AccessByRole(ui.RoleNavigation, "分页导航")
		next, hasNext := tt.AccessByRole(ui.RoleButton, "下一页")
		if !ok || nav.Busy != state.busy || nav.Disabled != state.disabled || !hasNext || !next.Disabled {
			t.Fatalf("availability state mismatch: nav=%+v next=%+v", nav, next)
		}
		tt.ClickAt(next.Bounds.X+next.Bounds.W/2, next.Bounds.Y+next.Bounds.H/2)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		if len(intents) != 1 {
			t.Fatalf("unavailable navigation emitted extra intents: %v", intents)
		}
	}

	accept = true
	o.OnPageChange = onChange
	tt.Frame()
	click("下一页")
	current(math.MaxInt)
	last, ok := tt.AccessByRole(ui.RoleButton, "下一页")
	if !ok || !last.Disabled || !reflect.DeepEqual(intents, []int{math.MaxInt, math.MaxInt}) {
		t.Fatalf("MaxInt boundary: next=%+v intents=%v", last, intents)
	}

	o.Page = math.MinInt
	tt.Frame()
	current(1)
	if o.Page != math.MinInt || len(intents) != 2 || tt.FramePending() {
		t.Fatal("clamping MinInt mutated the host, emitted an intent, or left pending motion")
	}
}

func TestPageNavMotionRestartsFromRest(t *testing.T) {
	for _, reset := range []string{"option", "preference", "empty", "unmount", "page count"} {
		t.Run(reset, func(t *testing.T) {
			page, count := 2, 12
			reduced, mounted := false, true
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					table.PageNav(c.Key("pager"), table.PageNavOptions{
						Page: page, PageCount: count, ReduceMotion: reduced,
					})
				}
			}, 520, 200)
			page = 5
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("fixture did not start a spring")
			}

			switch reset {
			case "option":
				reduced = true
			case "preference":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "empty":
				count = 0
			case "unmount":
				mounted = false
			case "page count":
				count = 10
			}
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("%s kept the old spring running", reset)
			}
			tt.Advance(16 * time.Millisecond)

			page = 7
			count, reduced, mounted = 12, false, true
			if reset == "preference" {
				tt.SetPreferences(ui.Preferences{})
			}
			tt.Frame()
			if tt.FramePending() || !reflect.DeepEqual(pageNumerals(tt.Texts()), []string{"5", "6", "7", "8", "9"}) {
				t.Fatalf("restart replayed old motion: pending=%v texts=%v", tt.FramePending(), tt.Texts())
			}
			page = 8
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("ordinary navigation stopped animating after restart")
			}
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("restarted spring did not return to idle")
			}
		})
	}
}

func TestPageNavDropsMotionWhileUnavailable(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled"} {
		t.Run(interrupt, func(t *testing.T) {
			page, hidden, disabled := 3, false, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Hidden(hidden).Disabled(disabled).Children(func() {
					table.PageNav(c, table.PageNavOptions{Page: page, PageCount: 20, OnPageChange: func(int) {}})
				})
			}, 380, 160)
			page = 4
			tt.Frame()
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden = true
			case "disabled":
				disabled = true
			}
			tt.Frame()
			tt.Advance(32 * time.Millisecond)
			page = 8
			tt.Frame()
			hidden, disabled = false, false
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("unavailable page navigation resumed obsolete motion")
			}
			if got, ok := tt.AccessByRole(ui.RoleButton, "第 8 页"); !ok || got.Current != ui.CurrentPage {
				t.Fatalf("current page after interruption: %+v, present=%t", got, ok)
			}
		})
	}
}

func TestPaginationBusyDistinguishesFromExhaustedDisabled(t *testing.T) {
	o := table.PageOptions{
		Page: 1, PageSize: 10, Loaded: 10, Total: -1,
		HasMore: true, More: true, Busy: true,
		OnNext: func() {},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.Pagination(c, o)
		})
	}, 640, 140)
	tt.SetLocale("en")

	busyBtn, ok := tt.AccessByRole(ui.RoleButton, "Load more")
	if !ok || !busyBtn.Disabled || !busyBtn.Busy {
		t.Fatalf("busy Load more semantics = %+v (found=%v), want disabled+busy", busyBtn, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Loading…"); !ok {
		t.Fatalf("busy pagination missing Loading… status: %v", tt.Texts())
	}
	busyImg := tt.Image()

	// Chinese locale uses localized loading copy.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "加载中…"); !ok {
		t.Fatalf("busy pagination missing Chinese loading status: %v", tt.Texts())
	}

	// Exhausted disabled state (not busy) drops loading indicator and looks distinct.
	tt.SetLocale("en")
	o.Busy = false
	o.HasMore = false
	tt.Frame()
	exhaustedBtn, ok := tt.AccessByRole(ui.RoleButton, "Load more")
	if !ok || !exhaustedBtn.Disabled || exhaustedBtn.Busy {
		t.Fatalf("exhausted Load more semantics = %+v (found=%v), want disabled+not busy", exhaustedBtn, ok)
	}
	if tt.HasText("Loading…") {
		t.Fatal("exhausted pagination retained Loading… indicator")
	}
	exhaustedImg := tt.Image()
	if string(busyImg.Pix) == string(exhaustedImg.Pix) {
		t.Fatal("busy and exhausted disabled pagination rendered identical pixels")
	}

	// Transitioning Busy -> idle leaves no pending animation frames.
	o.HasMore = true
	o.Busy = true
	tt.Frame()
	o.Busy = false
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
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
			o := table.PageOptions{
				Page: 1, PageSize: 10, Loaded: 10, Total: -1,
				HasMore: true, More: true, Busy: true,
				OnNext: func() { nextCalls++ },
			}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Disabled(tc.disabledAncestor).Children(func() {
					table.Pagination(c, o)
				})
			}, 640, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduceMotion}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			settled := tt.Image()

			tt.Advance(200 * time.Millisecond)
			tt.Advance(200 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s left pending animation frames while busy", tc.name)
			}
			after := tt.Image()
			if string(settled.Pix) != string(after.Pix) {
				t.Fatalf("%s changed pixels across idle Advance ticks", tc.name)
			}

			load, ok := tt.AccessByRole(ui.RoleButton, "Load more")
			if !ok || !load.Disabled || !load.Busy {
				t.Fatalf("%s Load more semantics = %+v (found=%v)", tc.name, load, ok)
			}
			tt.ClickAt(load.Bounds.X+load.Bounds.W/2, load.Bounds.Y+load.Bounds.H/2)
			if nextCalls != 0 {
				t.Fatalf("%s fired Next callback %d times while busy", tc.name, nextCalls)
			}
		})
	}
}

func TestPageNavDisabledActivePageContrastIsDimmed(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Box(c).Fill().Center().Background(tok.Surface.Canvas).Children(func() {
					c.Key("nav")
					table.PageNav(c, table.PageNavOptions{
						Page:         2,
						PageCount:    6,
						Disabled:     disabled,
						ReduceMotion: true,
						OnPageChange: func(int) {},
					})
				})
			}, 320, 80)
			tt.SetLocale("en")
			enabledPix := string(tt.Image().Pix)
			disabled = true
			tt.Frame()
			disabledPix := string(tt.Image().Pix)
			if enabledPix == disabledPix {
				t.Fatalf("%s: disabled PageNav active page painted identically to enabled", mode)
			}
			// Sample active page button area and verify no primary-contrast pixel remains.
			cur, ok := tt.AccessByRole(ui.RoleButton, "Page 2")
			if !ok || !cur.Disabled {
				t.Fatalf("%s: disabled current page button missing or not disabled: %+v", mode, cur)
			}
			img := tt.Image()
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
