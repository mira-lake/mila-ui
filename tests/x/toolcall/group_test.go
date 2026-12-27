package toolcall_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolGroupMovesActivityToTheVisibleLevel(t *testing.T) {
	state := toolcall.NewGroupState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			toolcall.Group(state, toolcall.GroupOptions{
				Header: toolcall.Options{Name: prop.Str("Group"), Status: prop.Str("Running"), Busy: prop.True, HideStatusText: prop.True},
				Rows: func() {
					toolcall.ToolCall(nil, toolcall.Options{Name: prop.Str("Process"), Status: prop.Str("Running"), Busy: prop.True, ActivityMarkerOnly: prop.True, HideStatusText: prop.True})
				},
			})
		})
	}, testkit.WithSize(410, 180))
	tt := h.Tester
	const label = "Group  Running"
	header, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing group heading")
	}
	pixels := func(y0, y1 int) []byte {
		im := tt.Image()
		return bytes.Clone(im.Pix[y0*im.Stride : y1*im.Stride])
	}
	top, bottom := int(header.Y)-1, int(header.Y+header.H)+1
	beforeHead, beforeRows := pixels(top, bottom), pixels(bottom, 155)
	tt.Advance(180 * time.Millisecond)
	if !bytes.Equal(beforeHead, pixels(top, bottom)) || bytes.Equal(beforeRows, pixels(bottom, 155)) {
		t.Fatal("the running child alone should animate while expanded")
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	beforeHead = pixels(top, bottom)
	tt.Advance(180 * time.Millisecond)
	if bytes.Equal(beforeHead, pixels(top, bottom)) {
		t.Fatal("the collapsed group should carry the running marker")
	}
}

func TestToolGroupEmptyFiltersKeepTrailingControlsAligned(t *testing.T) {
	state := toolcall.NewGroupState()
	filters := ui.NewSignalFunc([]toolcall.GroupFilter(nil), nil)
	h := testkit.New(t, func() {
		toolcall.Group(state, toolcall.GroupOptions{
			Header: toolcall.Options{
				Name: prop.Str("Stage"), Summary: prop.Str("1 call"), Elapsed: prop.Str("<0.1 s"),
				Status: prop.Str("Done"), Succeeded: prop.True, HideStatusText: prop.True,
			},
			Filters: filters.Get,
			Rows:    func() { ui.Text("Child row") },
		})
	}, testkit.WithSize(640, 180), testkit.WithReduceMotion(true))
	checkHeader := func() ui.Rect {
		t.Helper()
		head := h.MustAccessByRole(ui.RoleDisclosure, "Stage 1 call Done <0.1 s").Bounds
		elapsed := h.MustFind("<0.1 s")
		// Only the status mark, disclosure chevron and their spacing follow the time.
		if gap := head.X + head.W - (elapsed.X + elapsed.W); gap < 32 || gap > 60 {
			t.Fatalf("elapsed time not aligned with the trailing controls: header=%v elapsed=%v", head, elapsed)
		}
		return head
	}
	head := checkHeader()
	h.ClickAt(head.Center())
	if h.MustAccessByRole(ui.RoleDisclosure, "").Expanded {
		t.Fatal("empty filter space intercepted the disclosure click")
	}
	filters.Set([]toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 1}, {ID: "edit", Label: "Edit", Count: 1}})
	h.Frame()
	checkHeader()
	read := h.MustAccessByRole(ui.RoleToggleButton, "Read 1").Bounds
	edit := h.MustAccessByRole(ui.RoleToggleButton, "Edit 1").Bounds
	if read.X < head.Center().X || read.X+read.W > edit.X || edit.X+edit.W > h.MustFind("<0.1 s").X {
		t.Fatalf("misplaced filter strip: read=%v edit=%v header=%v", read, edit, head)
	}
	h.ClickRect(edit)
	if state.Filter() != "edit" || !h.MustAccessByRole(ui.RoleDisclosure, "").Expanded {
		t.Fatal("selecting a category should filter and reopen the group")
	}
	filters.Set([]toolcall.GroupFilter{})
	h.Frame()
	head = checkHeader()
	if _, ok := h.AccessByRole(ui.RoleToggleButton, ""); ok || state.Filter() != "" {
		t.Fatal("empty filter slice retained a category")
	}
	h.ClickAt(ui.Point{X: head.X + head.W - 14, Y: head.Center().Y})
	if h.MustAccessByRole(ui.RoleDisclosure, "").Expanded {
		t.Fatal("trailing chevron did not close the group")
	}
}

func TestToolGroupSummaryWidthTracksPopulatedFilters(t *testing.T) {
	const name = "Workspace change inspection"
	const summary = "Read configuration and update workspace files"
	filters := ui.NewSignalFunc([]toolcall.GroupFilter(nil), nil)
	h := testkit.New(t, func() {
		toolcall.Group(toolcall.NewGroupState(), toolcall.GroupOptions{
			Header: toolcall.Options{
				Name: prop.Str(name), Summary: prop.Str(summary), HideStatusText: prop.True,
			},
			Filters: filters.Get,
			Rows:    func() { ui.Text("Child row") },
		})
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	checkWidths := func(nameFraction, summaryFraction float32) {
		t.Helper()
		// The compact header has 8 and 6 DIP insets. The summary text sits
		// inside the pill's two 6 DIP insets.
		available := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds.W - 14
		wantName, wantSummary := available*nameFraction, available*summaryFraction-12
		n, s := h.MustFind(name).W, h.MustFind(summary).W
		if math.Abs(float64(n-wantName)) > 1 || math.Abs(float64(s-wantSummary)) > 1 {
			t.Fatalf("header widths with filters %v: name %.1f, summary %.1f, want %.1f and %.1f", filters.Peek(), n, s, wantName, wantSummary)
		}
	}
	checkWidths(.34, .36)
	filters.Set([]toolcall.GroupFilter{{ID: "read", Label: "Read"}, {ID: "edit", Label: "Edit", Count: 1}})
	h.Frame()
	checkWidths(.23, .24)
	h.MustAccessByRole(ui.RoleToggleButton, "Edit 1")
	for _, list := range [][]toolcall.GroupFilter{
		{{ID: "read", Label: "Read"}, {ID: "edit", Label: "Edit"}},
		{{Label: "Missing ID", Count: 1}, {ID: "edit", Label: "Edit", Count: -1}},
	} {
		filters.Set(list)
		h.Frame()
		checkWidths(.34, .36)
		if _, ok := h.AccessByRole(ui.RoleToggleButton, ""); ok {
			t.Fatalf("unpopulated categories produced a filter: %v", list)
		}
	}
}

func TestToolGroupCloseDismissesFilterOverflow(t *testing.T) {
	state := toolcall.NewGroupState()
	h := testkit.New(t, func() {
		toolcall.Group(state, toolcall.GroupOptions{
			Header: toolcall.Options{Name: prop.Str("Stage"), Summary: prop.Str("Four calls"), Status: prop.Str("Done")},
			Filters: func() []toolcall.GroupFilter {
				return []toolcall.GroupFilter{
					{ID: "read", Label: "Read", Count: 1},
					{ID: "search", Label: "Search historical output", Count: 1},
					{ID: "edit", Label: "Edit document", Count: 1},
					{ID: "command", Label: "Run command", Count: 1},
				}
			},
			MoreLabel: prop.Str("More categories"),
			Rows:      func() { ui.Text("Child row") },
		})
	}, testkit.WithSize(390, 280), testkit.WithReduceMotion(true))
	tt := h.Tester
	if err := tt.Click("Read 1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("More categories"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenu, "More categories"); !ok {
		t.Fatal("category overflow did not open")
	}
	state.Dismiss()
	state.Dismiss()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenu, "More categories"); ok {
		t.Fatal("category overflow stayed open")
	}
	if state.Filter() != "read" || !tt.HasText("Child row") {
		t.Fatal("closing overflow changed the filter or group disclosure")
	}
}

func TestToolGroupFoldsOnlyAtAnUnprotectedProseBoundary(t *testing.T) {
	for _, mode := range []string{"automatic", "reader", "permission", "reopened"} {
		t.Run(mode, func(t *testing.T) {
			state := toolcall.NewGroupState()
			reading := ui.NewSignal(false)
			reveal := ui.NewSignal(false)
			following := ui.NewSignal(false)
			h := testkit.New(t, func() {
				toolcall.Group(state, toolcall.GroupOptions{
					Header:        toolcall.Options{Name: prop.Str("Process"), Summary: prop.Str("Four calls"), Status: prop.Str("Recorded")},
					Reading:       reading.Get,
					Reveal:        reveal.Get,
					FollowingText: following.Get,
					Rows:          func() { ui.Text("Recorded child") },
				})
			}, testkit.WithSize(400, 160))
			tt := h.Tester
			const label = "Process Four calls Recorded"
			if !tt.HasText("Recorded child") {
				t.Fatal("live group started folded")
			}
			if mode == "reopened" {
				for range 2 {
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
				}
			}
			reading.Set(mode == "reader")
			reveal.Set(mode == "permission")
			following.Set(true)
			tt.Frame()
			visible := func() bool { _, ok := tt.AccessByRole(ui.RoleText, "Recorded child"); return ok }
			if visible() != (mode != "automatic") {
				t.Fatal("wrong disclosure at prose boundary")
			}
			if mode == "automatic" {
				reveal.Set(true)
				tt.Frame()
				if !visible() {
					t.Fatal("late request or recap stayed hidden")
				}
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if visible() {
				t.Fatal("an unchanged receipt overrode the reader")
			}
		})
	}
}

func TestToolGroupFoldMovesLayoutAndReversesInPlace(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		state := toolcall.NewGroupState()
		following := ui.NewSignal(false)
		const label = "Process Four calls Done"
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				toolcall.Group(state, toolcall.GroupOptions{
					Header:        toolcall.Options{Name: prop.Str("Process"), Summary: prop.Str("Four calls"), Status: prop.Str("Done"), Succeeded: prop.True},
					FollowingText: following.Get,
					Rows: func() {
						for _, name := range []string{"Search", "Read", "Edit", "Run"} {
							ui.Button(name).Style(s.Height(30))
						}
					},
				})
				ui.Text("Following paragraph")
			})
		}, testkit.WithSize(420, 370), testkit.WithReduceMotion(reduced))
		tt := h.Tester
		afterY := func() float32 {
			t.Helper()
			r, ok := tt.Find("Following paragraph")
			if !ok {
				t.Fatal("missing following content")
			}
			return r.Y
		}
		openY := afterY()
		head, ok := tt.Find(label)
		if !ok {
			t.Fatal("missing heading")
		}
		if err := tt.Click("Read"); err != nil {
			t.Fatal(err)
		}
		following.Set(true)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Read"); ok || !tt.Focused(label) {
			t.Fatal("closing should remove child actions and restore their focus to the header")
		}
		atBoundary := afterY()
		tt.Advance(90 * time.Millisecond)
		tt.Frame()
		mid := afterY()
		if reduced {
			if atBoundary != mid || openY-mid < 100 {
				t.Fatalf("reduced motion left a partial panel: %v %v %v", openY, atBoundary, mid)
			}
		} else {
			if atBoundary < openY-10 || mid >= openY-10 || mid <= head.Y+head.H+10 {
				t.Fatalf("following text skipped the fold: open %.1f boundary %.1f mid %.1f", openY, atBoundary, mid)
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			revY := afterY()
			if revY < mid-2 || revY > mid+(openY-mid)*0.35 {
				t.Fatalf("reversing jumped from %.1f to %.1f (open %.1f)", mid, revY, openY)
			}
			tt.Advance(90 * time.Millisecond)
			if y := afterY(); y <= revY || y >= openY {
				t.Fatalf("opening did not continue from %.1f: %.1f", revY, y)
			}
			tt.Advance(time.Second)
			if y := afterY(); y != openY {
				t.Fatalf("open baseline changed: %.1f -> %.1f", openY, y)
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		tt.Advance(time.Second)
		closedY := afterY()
		if hd, _ := tt.Find(label); hd.Y != head.Y || hd.H != head.H || closedY != head.Y+head.H+9 {
			t.Fatalf("header moved or closed gap remained: head=%v after=%v y=%.1f", head, hd, closedY)
		}
		before := tt.Stats()
		tt.Frame()
		after := tt.Stats()
		if after.Made != before.Made || after.Measured != before.Measured || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("folded group kept working: Made=%d Measured=%d req=%v timers=%d", after.Made-before.Made, after.Measured-before.Measured, tt.FrameRequested(), tt.Timers())
		}
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if afterY() != openY {
			t.Fatal("settled group could not reopen at natural height")
		}
	}
}

func TestToolGroupLateOutputDuringFoldKeepsTheFollowingParagraphInPlace(t *testing.T) {
	run := func(lateGrow bool) (beforeY, afterY, endY float32) {
		state := toolcall.NewGroupState()
		following := ui.NewSignal(false)
		height := ui.NewSignal[float32](120)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				toolcall.Group(state, toolcall.GroupOptions{
					Header:        toolcall.Options{Name: prop.Str("Group"), Summary: prop.Str("Tasks"), Status: prop.Str("Done")},
					FollowingText: following.Get,
					Rows:          func() { ui.Box().Style(s.Height(height.Get)) },
				})
				ui.Text("Next")
			})
		}, testkit.WithSize(360, 760))
		tt := h.Tester
		tt.Frame()
		following.Set(true)
		tt.Frame()
		tt.Advance(70 * time.Millisecond)
		tt.Frame()
		before, _ := tt.Find("Next")
		if lateGrow {
			height.Set(520)
		}
		tt.Frame()
		tt.Frame()
		after, _ := tt.Find("Next")
		if lateGrow {
			if err := tt.Click("Group Tasks Done"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			end, _ := tt.Find("Next")
			endY = end.Y
		}
		return before.Y, after.Y, endY
	}
	_, baselineAfter, _ := run(false)
	beforeY, afterY, endY := run(true)
	if afterY > beforeY || math.Abs(float64(afterY-baselineAfter)) > 1 {
		t.Fatalf("late receipt shifted visible height during closure: before=%.1f after=%.1f baseline=%.1f", beforeY, afterY, baselineAfter)
	}
	if endY < 520+28 {
		t.Fatalf("reopened panel lost its updated content height: %.1f", endY)
	}
}

func TestToolGroupCategorySurvivesNewReceiptsAndRevealsRequests(t *testing.T) {
	group := toolcall.NewGroupState()
	follow := ui.NewSignal(false)
	requests := ui.NewSignalFunc([]string(nil), nil)
	filters := ui.NewSignalFunc([]toolcall.GroupFilter{
		{ID: "thought", Label: "Thought", Count: 1},
		{ID: "read", Label: "Read", Count: 99},
	}, nil)
	h := testkit.New(t, func() {
		toolcall.Group(group, toolcall.GroupOptions{
			Header:        toolcall.Options{Name: prop.Str("Process"), Status: prop.Str("Working")},
			Filters:       filters.Get,
			FollowingText: follow.Get,
			RevealIDs:     requests.Get,
			Rows:          func() { ui.Text(func() string { return "Viewing " + group.Filter() }) },
		})
	}, testkit.WithSize(630, 200), testkit.WithReduceMotion(true))
	tt := h.Tester
	head, ok := tt.AccessByRole(ui.RoleDisclosure, "Process  Working")
	if !ok {
		t.Fatal("group disclosure missing")
	}
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleToggleButton, "Thought 1")
	if !ok || first.Bounds.X <= head.Bounds.X+head.Bounds.W/2 {
		t.Fatalf("filters should sit together at the trailing side: %v", first.Bounds)
	}
	tt.ClickAt(ui.Point{X: first.Bounds.X - 16, Y: head.Bounds.Y + head.Bounds.H/2})
	if head, _ = tt.AccessByRole(ui.RoleDisclosure, "Process  Working"); head.Expanded {
		t.Fatal("blank space before the toolbar must still fold the header")
	}

	if err := tt.Click("Read 99"); err != nil {
		t.Fatal(err)
	}
	filters.Set([]toolcall.GroupFilter{
		{ID: "thought", Label: "Thought", Count: 1},
		{ID: "read", Label: "Read", Count: 200},
	})
	follow.Set(true)
	tt.Frame()
	if group.Filter() != "read" || !tt.HasText("Viewing read") {
		t.Fatal("a count update or following prose displaced the active filter")
	}
	requests.Set([]string{"p1"})
	tt.Frame()
	if group.Filter() != "read" || !tt.HasText("Viewing read") || !group.Includes("p1", "approval") || group.Includes("p2", "approval") {
		t.Fatal("only the new request should pass the selected filter")
	}
	if err := tt.Click("Thought 1"); err != nil {
		t.Fatal(err)
	}
	if group.Includes("p1", "approval") {
		t.Fatal("changing filters should retire the exception")
	}
	requests.Set([]string{"p1", "p2"})
	tt.Frame()
	if !group.Includes("p2", "approval") || group.Includes("p1", "approval") {
		t.Fatal("arrival should reveal only the new ID")
	}
	requests.Set(nil)
	tt.Frame()
	if !group.Includes("p2", "approval") {
		t.Fatal("answering must leave the receipt in place")
	}
	if err := tt.Click("Read 200"); err != nil {
		t.Fatal(err)
	}
	if group.Includes("p2", "approval") {
		t.Fatal("a receipt leaked into the next view")
	}
	filters.Set([]toolcall.GroupFilter{{ID: "thought", Label: "Thought", Count: 1}})
	tt.Frame()
	if group.Filter() != "" {
		t.Fatal("removed category left the group filtered")
	}
}

func TestToolGroupReconcilesLargeReorderedRevealSnapshots(t *testing.T) {
	group := toolcall.NewGroupState()
	base := make([]string, 64)
	for i := range base {
		base[i] = fmt.Sprintf("request-%d", i)
	}
	requests := ui.NewSignalFunc(slices.Clone(base), nil)
	const header = "Process  Working"
	h := testkit.New(t, func() {
		toolcall.Group(group, toolcall.GroupOptions{
			Header:    toolcall.Options{Name: prop.Str("Process"), Status: prop.Str("Working")},
			Filters:   func() []toolcall.GroupFilter { return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 64}} },
			RevealIDs: requests.Get,
			Rows:      func() { ui.Text("Receipts") },
		})
	}, testkit.WithSize(630, 200), testkit.WithReduceMotion(true))
	tt := h.Tester
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	checkOpen := func(want bool) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleDisclosure, header)
		if !ok || row.Expanded != want {
			t.Fatalf("group disclosure present=%v expanded=%v, want %v", ok, row.Expanded, want)
		}
	}
	click("Read 64")
	next := slices.Clone(requests.Peek())
	slices.Reverse(next)
	next = append(next, "", "fresh")
	requests.Set(next)
	tt.Frame()
	if group.Filter() != "read" || !group.Includes("fresh", "approval") ||
		group.Includes("request-0", "approval") || group.Includes("", "approval") {
		t.Fatal("only the newly appended non-empty ID should pass the current filter")
	}
	click(header)
	checkOpen(false)
	next2 := slices.Clone(requests.Peek())
	slices.Reverse(next2)
	requests.Set(next2)
	tt.Frame()
	checkOpen(false)
	next3 := append(slices.Clone(requests.Peek()), "another")
	requests.Set(next3)
	tt.Frame()
	checkOpen(true)
}

func TestToolGroupStylesAndFailureSurfacing(t *testing.T) {
	renderStyle := func(style toolcall.GroupStyle) []byte {
		group := toolcall.NewGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				toolcall.Group(group, toolcall.GroupOptions{
					Style:  style,
					Header: toolcall.Options{Name: prop.Str("Execution"), Summary: prop.Str("Calls · 2"), Status: prop.Str("Done"), Succeeded: prop.True},
					Rows: func() {
						toolcall.ToolCall(nil, toolcall.Options{Name: prop.Str("Read"), Summary: prop.Str("a.go"), Succeeded: prop.True})
						toolcall.ToolCall(nil, toolcall.Options{Name: prop.Str("Edit"), Summary: prop.Str("b.go"), Succeeded: prop.True})
					},
				})
			})
		}, testkit.WithSize(420, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		return bytes.Clone(h.Image().Pix)
	}
	if bytes.Equal(renderStyle(toolcall.GroupContained), renderStyle(toolcall.GroupSeparated)) {
		t.Fatal("GroupContained and GroupSeparated rendered identically")
	}

	group := toolcall.NewGroupState()
	attention := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			toolcall.Group(group, toolcall.GroupOptions{
				Header: toolcall.Options{
					Name:            prop.Str("Execution"),
					Summary:         prop.Str("Calls · 4"),
					ExpandedSummary: prop.Str("Calls · 4"),
					Status:          prop.Str("Done"),
					Succeeded:       func() bool { return !attention.Get() },
					Attention:       attention.Get,
					HideStatusText:  prop.True,
				},
				FailureText:   prop.Str("1 failed"),
				FollowingText: prop.True,
				Rows:          func() { ui.Text("Child row") },
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	if !tt.HasText("1 failed") {
		t.Fatalf("collapsed group did not surface FailureText: %v", tt.Texts())
	}
	collapsedNoAttn := bytes.Clone(tt.Image().Pix)
	attention.Set(true)
	tt.Frame()
	if bytes.Equal(collapsedNoAttn, tt.Image().Pix) {
		t.Fatal("FailureText masked Attention visual state on collapsed group")
	}
}

func TestToolGroupDisclosurePrecedesFiltersAndRows(t *testing.T) {
	group := toolcall.NewGroupState()
	const header = "Process Three calls Done"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			toolcall.Group(group, toolcall.GroupOptions{
				Header:  toolcall.Options{Name: prop.Str("Process"), Summary: prop.Str("Three calls"), Status: prop.Str("Done"), Succeeded: prop.True},
				Filters: func() []toolcall.GroupFilter { return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 3}} },
				Rows:    func() { ui.Button("Child") },
			})
		})
	}, testkit.WithSize(640, 180), testkit.WithMode(theme.AppearanceBlack))
	tt := h.Tester
	tt.Frame()
	tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()
	head, _ := tt.Find(header)
	filterBtn := h.MustAccessByRole(ui.RoleToggleButton, "Read 3").Bounds
	ringBand := max(tok.Focus.Width, 2) + 4
	for i, step := range []struct {
		mods  ui.Modifiers
		label string
	}{
		{0, header}, {0, "Read 3"}, {0, "Child"}, {ui.Shift, "Read 3"}, {ui.Shift, header},
	} {
		tt.Key(step.mods, ui.KeyTab)
		if !tt.Focused(step.label) {
			t.Fatalf("Tab with modifiers %v did not reach %q", step.mods, step.label)
		}
		if i == 0 {
			tt.Frame()
			if head.H != 30 {
				t.Errorf("filtered group header height = %g, want 30", head.H)
			}
			h.AssertInsetFocusRing(head)
			fx := filterBtn.X + filterBtn.W/2
			topSlice := ui.Rect{X: fx, Y: head.Y, W: 1, H: ringBand}
			bottomSlice := ui.Rect{X: fx, Y: head.Y + head.H - ringBand, W: 1, H: ringBand}
			if !h.AreaHasColor(topSlice, tok.Focus.Ring, 2) {
				t.Errorf("top inset focus ring occluded above filter button at x=%g (head=%v, filter=%v)", fx, head, filterBtn)
			}
			if !h.AreaHasColor(bottomSlice, tok.Focus.Ring, 2) {
				t.Errorf("bottom inset focus ring occluded below filter button at x=%g (head=%v, filter=%v)", fx, head, filterBtn)
			}
		} else if i == 1 {
			tt.Frame()
			leftEdge := ui.Rect{X: head.X, Y: head.Y + head.H/2 - 4, W: ringBand, H: 8}
			if h.AreaHasColor(leftEdge, tok.Focus.Ring, 2) {
				t.Errorf("header focus ring lingered after focus moved to filter button")
			}
		}
	}
	x, y := head.X+head.W/3, head.Y+head.H/2
	if px := tt.Image().RGBAAt(int(x), int(y)); px.R != 0 || px.G != 0 || px.B != 0 {
		t.Errorf("resting OLED group header fill = %v, want pure black", px)
	}
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Advance(time.Second)
	wantHover := testkit.ColorFromStyle(tok.Surface.Hover)
	if px := tt.Image().RGBAAt(int(x), int(y)); px != wantHover {
		t.Errorf("hovered OLED group header fill = %v, want Surface.Hover %v", px, wantHover)
	}
	tt.MoveTo(filterBtn.Center())
	tt.Advance(time.Second)
	if px := tt.Image().RGBAAt(int(x), int(y)); px.R != 0 || px.G != 0 || px.B != 0 {
		t.Errorf("hovering filter chip unexpectedly filled group disclosure row: %v", px)
	}
	for _, label := range []string{"Process", "Three calls"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		hd, _ := tt.AccessByRole(ui.RoleDisclosure, header)
		if hd.Expanded != (label == "Three calls") {
			t.Fatalf("%s did not toggle the disclosure", label)
		}
	}
}

func TestFilteredAndUnfilteredGroupHeaderFocusRingMatch(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, ap := range appearances {
		t.Run(fmt.Sprintf("%s/hc=%t", ap.Mode, ap.HighContrast), func(t *testing.T) {
			mountGroup := func(withFilters bool) (*testkit.Harness, ui.Rect) {
				group := toolcall.NewGroupState()
				opts := toolcall.GroupOptions{
					Header: toolcall.Options{
						Name:      prop.Str("Process"),
						Summary:   prop.Str("Three calls"),
						Status:    prop.Str("Done"),
						Succeeded: prop.True,
					},
					Rows: func() { ui.Button("Child") },
				}
				if withFilters {
					opts.Filters = func() []toolcall.GroupFilter {
						return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 3}}
					}
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
						toolcall.Group(group, opts)
					})
				}, testkit.WithSize(640, 180), testkit.WithAppearanceOptions(ap), testkit.WithReduceMotion(true))
				h.Frame()
				h.Key(0, ui.KeyTab)
				h.Frame()
				return h, h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
			}

			uh, uHdr := mountGroup(false)
			fh, fHdr := mountGroup(true)
			if uHdr != fHdr {
				t.Fatalf("header bounds differ: unfiltered=%v filtered=%v", uHdr, fHdr)
			}

			tok := fh.Tokens().Peek()
			ringW := int(max(tok.Focus.Width, 2))
			wantRing := testkit.ColorFromStyle(tok.Focus.Ring)
			wantGap := testkit.ColorFromStyle(tok.Surface.Base)
			if ap.Mode == theme.AppearanceBlack {
				wantGap = testkit.ColorFromStyle(tok.Surface.Canvas)
			}

			// Compare top and bottom edge bands (0-2 DIP outer gap + ring stroke) pixel-by-pixel.
			filterBtn := fh.MustAccessByRole(ui.RoleToggleButton, "Read 3").Bounds
			sx := int(fHdr.X + fHdr.W/2)
			if float32(sx) >= filterBtn.X-4 {
				t.Fatalf("midpoint x=%d overlaps filter button %v", sx, filterBtn)
			}
			uImg, fImg := uh.Image(), fh.Image()
			band := 2 + ringW
			for dy := range band {
				topY := int(fHdr.Y) + dy
				botY := int(fHdr.Y+fHdr.H) - 1 - dy
				wantPx := wantGap
				if dy >= 2 {
					wantPx = wantRing
				}
				for _, pt := range []struct {
					label string
					y     int
				}{{"top", topY}, {"bottom", botY}} {
					uPx := uImg.RGBAAt(sx, pt.y)
					fPx := fImg.RGBAAt(sx, pt.y)
					if fPx != uPx {
						t.Errorf("%s dy=%d pixel mismatch: filtered=%v unfiltered=%v", pt.label, dy, fPx, uPx)
					}
					if fPx != wantPx {
						t.Errorf("%s dy=%d pixel = %v, want %v", pt.label, dy, fPx, wantPx)
					}
				}
			}

			// Verify the ring stroke over the filter button matches Focus.Ring across all appearances.
			fx := int(filterBtn.X + filterBtn.W/2)
			for dy := 2; dy < 2+ringW; dy++ {
				if got := fImg.RGBAAt(fx, int(fHdr.Y)+dy); got != wantRing {
					t.Errorf("top ring over filter button at x=%d dy=%d = %v, want %v", fx, dy, got, wantRing)
				}
				if got := fImg.RGBAAt(fx, int(fHdr.Y+fHdr.H)-1-dy); got != wantRing {
					t.Errorf("bottom ring over filter button at x=%d dy=%d = %v, want %v", fx, dy, got, wantRing)
				}
			}
		})
	}
}

func TestToolGroupUnifiedHeaderWithoutFiltersAndAttentionHierarchy(t *testing.T) {
	state := toolcall.NewGroupState()
	following := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			toolcall.Group(state, toolcall.GroupOptions{
				Style: toolcall.GroupContained,
				Header: toolcall.Options{
					Name: prop.Str("Stage"), Summary: prop.Str("2 calls"), ExpandedSummary: prop.Str("2 calls"),
					Status: prop.Str("Waiting"), Attention: prop.True, HideStatusText: prop.True,
				},
				FollowingText: following.Get,
				Rows: func() {
					toolcall.ToolCall(nil, toolcall.Options{
						Style: toolcall.Outlined, Name: prop.Str("Approval"), Summary: prop.Str("git push"),
						Status: prop.Str("Pending"), Attention: prop.True,
					})
				},
			})
		})
	}, testkit.WithSize(460, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester

	nameRect, ok1 := tt.Find("Stage")
	pillRect, ok2 := tt.Find("2 calls")
	if !ok1 || !ok2 {
		t.Fatalf("missing unfiltered group header text: name=%v pill=%v", ok1, ok2)
	}
	if gap := pillRect.X - (nameRect.X + nameRect.W); gap < 2 || gap > 22 {
		t.Fatalf("unfiltered group count pill should sit snugly beside its title, gap=%.1f (name=%+v pill=%+v)", gap, nameRect, pillRect)
	}
	openEdge := tt.Image().RGBAAt(200, 12)

	following.Set(true)
	tt.Frame()
	closedEdge := tt.Image().RGBAAt(200, 12)
	if openEdge == closedEdge {
		t.Fatalf("open contained attention group should soften its outer attention border relative to collapsed: both %v", openEdge)
	}
}

func TestToolGroupNarrowOverflowPriorityAndReducedIndentation(t *testing.T) {
	cases := []struct {
		name    string
		filters []toolcall.GroupFilter
		keep    string
		folded  []string
	}{
		{
			name: "pending approval stays visible ahead of completed categories",
			filters: []toolcall.GroupFilter{
				{ID: "thought", Label: "Thinking", Count: 1, Priority: toolcall.GroupFilterCompleted},
				{ID: "read", Label: "Read", Count: 2, Priority: toolcall.GroupFilterCompleted},
				{ID: "approval", Label: "Approvals", Count: 1, Priority: toolcall.GroupFilterPending},
			},
			keep:   "Approvals 1",
			folded: []string{"Thinking 1", "Read 2"},
		},
		{
			name: "failed stays visible ahead of running and completed categories",
			filters: []toolcall.GroupFilter{
				{ID: "thought", Label: "Thinking", Count: 2, Priority: toolcall.GroupFilterCompleted},
				{ID: "read", Label: "Read", Count: 3, Priority: toolcall.GroupFilterRunning},
				{ID: "command", Label: "Command", Count: 1, Priority: toolcall.GroupFilterFailed},
			},
			keep:   "Command 1",
			folded: []string{"Thinking 2"},
		},
		{
			name: "running stays visible ahead of completed categories",
			filters: []toolcall.GroupFilter{
				{ID: "thought", Label: "Thinking", Count: 2, Priority: toolcall.GroupFilterCompleted},
				{ID: "read", Label: "Read", Count: 2, Priority: toolcall.GroupFilterCompleted},
				{ID: "command", Label: "Command", Count: 1, Priority: toolcall.GroupFilterRunning},
			},
			keep:   "Command 1",
			folded: []string{"Thinking 2", "Read 2"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := toolcall.NewGroupState()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					toolcall.Group(state, toolcall.GroupOptions{
						Header:    toolcall.Options{Name: prop.Str("Execution"), Summary: prop.Str("Calls · 3"), Status: prop.Str("Approval needed"), HideStatusText: prop.True},
						Filters:   func() []toolcall.GroupFilter { return tc.filters },
						MoreLabel: prop.Str("More activity types"),
						Rows:      func() { ui.Text("Child row") },
					})
				})
			}, testkit.WithSize(390, 220), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleToggleButton, tc.keep); !ok {
				t.Fatalf("urgent category %q folded into overflow at 390px: texts=%v", tc.keep, tt.Texts())
			}
			for _, folded := range tc.folded {
				if _, visible := tt.AccessByRole(ui.RoleToggleButton, folded); visible {
					t.Fatalf("completed category %q stayed visible outside overflow while space was tight", folded)
				}
			}
		})
	}

	measureChildOffset := func(width float32) float32 {
		state := toolcall.NewGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				toolcall.Group(state, toolcall.GroupOptions{
					Style:  toolcall.GroupContained,
					Header: toolcall.Options{Name: prop.Str("Execution"), Summary: prop.Str("Calls · 1"), Status: prop.Str("Done"), Succeeded: prop.True, HideStatusText: prop.True},
					Rows: func() {
						toolcall.ToolCall(nil, toolcall.Options{
							Style: toolcall.Outlined, Name: prop.Str("Read"), Summary: prop.Str("main.go"), Succeeded: prop.True,
						})
					},
				})
			})
		}, testkit.WithSize(width, 160), testkit.WithReduceMotion(true))
		h.Frame()
		head, ok1 := h.Find("Execution Calls · 1 Done")
		child, ok2 := h.Find("Read")
		if !ok1 || !ok2 {
			t.Fatalf("missing group (%v) or child (%v) at width %.0f", ok1, ok2, width)
		}
		return child.X - head.X
	}
	narrowOffset := measureChildOffset(390)
	desktopOffset := measureChildOffset(780)
	if narrowOffset >= desktopOffset-8 {
		t.Fatalf("expected narrow Group child indentation (%.1f) to be substantially tighter than desktop (%.1f)", narrowOffset, desktopOffset)
	}
}

func TestFilterToolbarMeasuresCaption(t *testing.T) {
	const label = "Completed actions"
	group := toolcall.NewGroupState()
	var expectedWidth, expectedTextWidth float32
	appOpts := theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}}
	h := testkit.New(t, func() {
		c := ui.Current()
		th := ui.Untrack(c.Theme)
		typ := theme.TokensOf().Peek().Typography
		expectedTextWidth = c.ShapeText(label, s.Of(
			s.Font(th.Font), s.FontSize(typ.Caption), s.FontWeight(s.Medium),
		), 0).Width
		countWidth := c.ShapeText("3", s.Of(
			s.Font(th.Font), s.FontSize(typ.Micro), s.FontWeight(s.Regular), s.FontFeatures("tnum"),
		), 0).Width
		expectedWidth = float32(math.Ceil(float64(expectedTextWidth))+math.Ceil(float64(countWidth))) + 4 + th.Space(5)
		toolcall.Group(group, toolcall.GroupOptions{
			Header:  toolcall.Options{Name: prop.Str("Activity")},
			Filters: func() []toolcall.GroupFilter { return []toolcall.GroupFilter{{ID: "done", Label: label, Count: 3}} },
		})
	}, testkit.WithSize(700, 200), testkit.WithAppearanceOptions(appOpts))
	tt := h.Tester
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleToggleButton, label+" 3")
	if !ok || math.Abs(float64(btn.Bounds.W-expectedWidth)) > 1 {
		t.Fatalf("filter width %v, want %.1f", btn.Bounds, expectedWidth)
	}
	text, ok := tt.Find(label)
	if !ok || math.Abs(float64(text.W-expectedTextWidth)) > 2 {
		t.Fatalf("label width %v, want %.1f", text, expectedTextWidth)
	}
}

func TestToolGroupCollapsedTailMarkPriority(t *testing.T) {
	failed := ui.NewSignal(true)
	failText := ui.NewSignal("")
	busy := ui.NewSignal(true)
	succeeded := ui.NewSignal(false)
	group := toolcall.NewGroupState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
			toolcall.Group(group, toolcall.GroupOptions{
				Header: toolcall.Options{
					Name:           prop.Str("Execution"),
					Summary:        prop.Str("Calls · 3"),
					Status:         prop.Str("Failed"),
					Failed:         failed.Get,
					Busy:           busy.Get,
					Succeeded:      succeeded.Get,
					HideStatusText: prop.True,
				},
				FailureText:   failText.Get,
				FollowingText: prop.True,
				Rows:          func() { ui.Text("Child row") },
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester
	tt.Frame()

	head, ok := tt.Find("Execution Calls · 3 Failed")
	if !ok {
		t.Fatalf("missing collapsed group header; texts=%v", tt.Texts())
	}
	bg := tt.Image().RGBAAt(int(head.X+head.W-40), int(head.Y+head.H-2))
	// Sample the status-slot region (16x16 slot immediately left of the 13-DIP chevron).
	sampleSlot := func() (reds, blues, neutrals int) {
		img := tt.Image()
		x0 := int(head.X + head.W - 42)
		x1 := int(head.X + head.W - 20)
		y0 := int(head.Y + 4)
		y1 := int(head.Y + head.H - 4)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if int(px.R)-int(px.B) > 45 && int(px.R)-int(px.G) > 35 {
					reds++
				} else if int(px.B)-int(px.R) > 35 {
					blues++
				} else if absDiff(px.R, bg.R)+absDiff(px.G, bg.G)+absDiff(px.B, bg.B) > 45 {
					neutrals++
				}
			}
		}
		return reds, blues, neutrals
	}

	// 1a. Failed=true + Busy=true (empty FailureText): red failure dot wins over busy spinner.
	reds, blues, _ := sampleSlot()
	if reds == 0 || blues > 0 {
		t.Fatalf("collapsed Failed+Busy group tail mark: reds=%d blues=%d, want red failure dot over blue spinner", reds, blues)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("collapsed Failed+Busy group still scheduled busy spinner frames: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// 1b. Failed=false + FailureText!="" + Busy=true: FailureText also suppresses busy spinner.
	failed.Set(false)
	failText.Set("1 failed")
	tt.Frame()
	reds, blues, _ = sampleSlot()
	if reds == 0 || blues > 0 {
		t.Fatalf("collapsed FailureText+Busy group tail mark: reds=%d blues=%d, want red failure dot over blue spinner", reds, blues)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("collapsed FailureText+Busy group still scheduled busy spinner frames: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// 2. Running only (no failure): blue busy spinner shows and animates.
	failText.Set("")
	tt.Frame()
	reds, blues, _ = sampleSlot()
	if blues == 0 || reds > 0 {
		t.Fatalf("collapsed Busy-only group tail mark: reds=%d blues=%d, want blue running spinner", reds, blues)
	}

	// 3. Completed only (neither failed nor busy): visible neutral dot, no red or blue.
	busy.Set(false)
	succeeded.Set(true)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	reds, blues, neutrals := sampleSlot()
	if reds > 0 || blues > 0 || neutrals == 0 {
		t.Fatalf("collapsed Completed group tail mark: reds=%d blues=%d neutrals=%d, want visible neutral dot", reds, blues, neutrals)
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestGroupHonorsOpenBeforeMount(t *testing.T) {
	for _, open := range []bool{false, true} {
		state := toolcall.NewGroupState()
		state.SetOpen(!open)
		state.SetOpen(open)
		request := ui.NewSignal("first")
		h := testkit.New(t, func() {
			toolcall.Group(state, toolcall.GroupOptions{
				Header:        toolcall.Options{Name: prop.Str("Stage"), Status: prop.Str("Waiting")},
				FollowingText: func() bool { return open },
				Reading:       func() bool { return !open },
				Reveal:        func() bool { return !open },
				RevealIDs: func() []string {
					if open {
						return nil
					}
					return []string{request.Get()}
				},
				Rows: func() { ui.Text("Child row") },
			})
		}, testkit.WithSize(480, 180), testkit.WithReduceMotion(true))
		h.Frame()
		if state.IsOpen() != open || h.MustAccessByRole(ui.RoleDisclosure, "").Expanded != open || h.HasText("Child row") != open {
			t.Errorf("SetOpen(%t) lost on mount: open=%t, texts=%v", open, state.IsOpen(), h.Texts())
		}
		if !open {
			request.Set("later")
			h.Frame()
			if !state.IsOpen() {
				t.Fatal("new request should reopen the group")
			}
		}
	}
}

func TestGroupShowsOnlyFirstFilterWithID(t *testing.T) {
	state := toolcall.NewGroupState()
	h := testkit.New(t, func() {
		toolcall.Group(state, toolcall.GroupOptions{
			Header: toolcall.Options{Name: prop.Str("Stage")},
			Filters: func() []toolcall.GroupFilter {
				return []toolcall.GroupFilter{
					{ID: "a", Label: "Read", Count: 3},
					{ID: "a", Label: "Inspect", Count: 9, Priority: toolcall.GroupFilterPending},
					{ID: "b", Label: "Empty"},
					{ID: "b", Label: "Late", Count: 2},
				}
			},
			Rows: func() { ui.Text("Child row") },
		})
	}, testkit.WithSize(800, 180), testkit.WithReduceMotion(true))
	h.Frame()
	for _, label := range []string{"Inspect 9", "Late 2"} {
		if _, ok := h.AccessByRole(ui.RoleToggleButton, label); ok {
			t.Errorf("duplicate selectable: %s", label)
		}
	}
	h.ClickRect(h.MustAccessByRole(ui.RoleToggleButton, "Read 3").Bounds)
	if state.Filter() != "a" {
		t.Fatal("first category was not selectable")
	}
}

func TestGroupSummaryChangesOncePerFold(t *testing.T) {
	state := toolcall.NewGroupState()
	reads := 0
	h := testkit.New(t, func() {
		toolcall.Group(state, toolcall.GroupOptions{
			Header:      toolcall.Options{Name: prop.Str("Stage"), Summary: func() string { reads++; return "Short" }, ExpandedSummary: prop.Str("Expanded")},
			FailureText: prop.Str("2 failed"),
			Rows:        func() { ui.Text("Child row") },
		})
	}, testkit.WithSize(540, 180))
	h.Advance(time.Second)
	if !h.HasText("Expanded") {
		t.Fatalf("expected expanded summary: %v", h.Texts())
	}
	state.SetOpen(false)
	h.Frame()
	reads = 0
	for range 24 {
		h.Frame()
	}
	if !h.HasText("Short") || !h.HasText("2 failed") || reads > 2 {
		t.Fatalf("fold read summary %d times, texts=%v", reads, h.Texts())
	}
}

func BenchmarkGroupFailureDisclosure(b *testing.B) {
	state := toolcall.NewGroupState()
	h := testkit.New(b, func() {
		toolcall.Group(state, toolcall.GroupOptions{
			Header:      toolcall.Options{Name: prop.Str("Stage"), Summary: prop.Str("Read files and inspected the resulting changes"), ExpandedSummary: prop.Str("Reading and editing files in this workspace")},
			FailureText: prop.Str("2 failed"),
			Rows:        func() { ui.Text("Child row") },
		})
	}, testkit.WithSize(540, 180))
	h.Advance(time.Second)
	b.ReportAllocs()
	for b.Loop() {
		state.SetOpen(!state.IsOpen())
		for range 24 {
			h.Frame()
		}
	}
}
