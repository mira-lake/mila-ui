package card_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolGroupMovesActivityToTheVisibleLevel(t *testing.T) {
	var state card.ToolGroupState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolGroup(c, &state, card.ToolGroupOptions{
				Header: card.ToolCallOptions{Name: "Group", Status: "Running", Busy: true, HideStatusText: true},
				Rows: func() {
					card.ToolCall(c, nil, card.ToolCallOptions{Name: "Process", Status: "Running", Busy: true, ActivityMarkerOnly: true, HideStatusText: true})
				},
			})
		})
	}, 410, 180)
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

func TestToolGroupCloseDismissesFilterOverflow(t *testing.T) {
	var state card.ToolGroupState
	tt := ui.NewTesterWith(func(c *ui.Context) {
		card.ToolGroup(c, &state, card.ToolGroupOptions{
			Header: card.ToolCallOptions{Name: "Stage", Summary: "Four calls", Status: "Done"},
			Filters: []card.ToolGroupFilter{
				{ID: "read", Label: "Read", Count: 1},
				{ID: "search", Label: "Search historical output", Count: 1},
				{ID: "edit", Label: "Edit document", Count: 1},
				{ID: "command", Label: "Run command", Count: 1},
			},
			MoreLabel: "More categories",
			Rows:      func() { ui.Text(c, "Child row") },
		})
	}, 390, 280, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click("Read 1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("More categories"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenu, "More categories"); !ok {
		t.Fatal("category overflow did not open")
	}
	state.Close()
	state.Close()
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
			var state card.ToolGroupState
			o := card.ToolGroupOptions{Header: card.ToolCallOptions{Name: "Process", Summary: "Four calls", Status: "Recorded"}}
			tt := ui.NewTester(func(c *ui.Context) {
				o.Rows = func() { ui.Text(c, "Recorded child") }
				card.ToolGroup(c, &state, o)
			}, 400, 160)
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
			o.Reading, o.Reveal = mode == "reader", mode == "permission"
			o.FollowingText = true
			tt.Frame()
			visible := func() bool { _, ok := tt.AccessByRole(ui.RoleText, "Recorded child"); return ok }
			if visible() != (mode != "automatic") {
				t.Fatal("wrong disclosure at prose boundary")
			}
			if mode == "automatic" {
				o.Reveal = true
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
		var state card.ToolGroupState
		following := false
		rowBuilds := 0
		const label = "Process Four calls Done"
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
				card.ToolGroup(c, &state, card.ToolGroupOptions{
					Header:        card.ToolCallOptions{Name: "Process", Summary: "Four calls", Status: "Done", Succeeded: true},
					FollowingText: following,
					Rows: func() {
						rowBuilds++
						for _, name := range []string{"Search", "Read", "Edit", "Run"} {
							ui.Button(c.Key(name), name).Height(30)
						}
					},
				})
				ui.Text(c, "Following paragraph")
			})
		}, 420, 370, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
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
		following = true
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Read"); ok || !tt.Focused(label) {
			t.Fatal("closing should remove child actions and restore their focus to the header")
		}
		atBoundary := afterY()
		tt.Advance(90 * time.Millisecond)
		tt.Frame() // Sample the precise input time between display refreshes.
		mid := afterY()
		if reduced {
			if atBoundary != mid || openY-mid < 100 {
				t.Fatalf("reduced motion left a partial panel: %v %v %v", openY, atBoundary, mid)
			}
		} else {
			if atBoundary < openY-2 || mid >= openY-2 || mid <= head.Y+head.H+10 {
				t.Fatalf("following text skipped the fold: open %.1f boundary %.1f mid %.1f", openY, atBoundary, mid)
			}
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if math.Abs(float64(afterY()-mid)) > 2 {
				t.Fatalf("reversing jumped from %.1f to %.1f", mid, afterY())
			}
			tt.Advance(90 * time.Millisecond)
			if y := afterY(); y <= mid || y >= openY {
				t.Fatalf("opening did not continue from %.1f: %.1f", mid, y)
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
		if h, _ := tt.Find(label); h.Y != head.Y || h.H != head.H || closedY != head.Y+head.H+9 {
			t.Fatalf("header moved or closed gap remained: head=%v after=%v y=%.1f", head, h, closedY)
		}
		restBuilds := rowBuilds
		tt.Frame()
		if rowBuilds != restBuilds || tt.FramePending() {
			t.Fatal("folded group kept building or animating")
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
	var state card.ToolGroupState
	var following bool
	height := float32(120)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			card.ToolGroup(c, &state, card.ToolGroupOptions{Header: card.ToolCallOptions{Name: "Group", Summary: "Tasks", Status: "Done"},
				FollowingText: following, Rows: func() { ui.Box(c).Height(height) }})
			ui.Text(c, "Next")
		})
	}, 360, 760)
	tt.Frame()
	following = true
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	tt.Frame()
	before, _ := tt.Find("Next")
	height = 520
	tt.Frame()
	tt.Frame()
	after, _ := tt.Find("Next")
	if math.Abs(float64(before.Y-after.Y)) > 1 {
		t.Fatalf("late receipt shifted visible height during closure: %.1f to %.1f", before.Y, after.Y)
	}
	if err := tt.Click("Group Tasks Done"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	end, _ := tt.Find("Next")
	if end.Y < height+28 {
		t.Fatalf("reopened panel lost its updated content height: %v", end)
	}
}

func TestToolGroupCategorySurvivesNewReceiptsAndRevealsRequests(t *testing.T) {
	var group card.ToolGroupState
	follow := false
	var requests []string
	filters := []card.ToolGroupFilter{{ID: "thought", Label: "Thought", Count: 1}, {ID: "read", Label: "Read", Count: 99}}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		card.ToolGroup(c, &group, card.ToolGroupOptions{
			Header: card.ToolCallOptions{Name: "Process", Status: "Working"}, Filters: filters, FollowingText: follow, RevealIDs: requests,
			Rows: func() { ui.Text(c, "Viewing "+group.Filter()) },
		})
	}, 630, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	head, ok := tt.AccessByRole(ui.RoleDisclosure, "Process  Working")
	if !ok {
		t.Fatal("group disclosure missing")
	}
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleToggleButton, "Thought 1")
	if !ok || first.Bounds.X <= head.Bounds.X+head.Bounds.W/2 {
		t.Fatalf("filters should sit together at the trailing side: %v", first.Bounds)
	}
	tt.ClickAt(first.Bounds.X-16, head.Bounds.Y+head.Bounds.H/2)
	if head, _ = tt.AccessByRole(ui.RoleDisclosure, "Process  Working"); head.Expanded {
		t.Fatal("blank space before the toolbar must still fold the header")
	}

	if err := tt.Click("Read 99"); err != nil {
		t.Fatal(err)
	}
	filters[1].Count = 200
	follow = true
	tt.Frame()
	if group.Filter() != "read" || !tt.HasText("Viewing read") {
		t.Fatal("a count update or following prose displaced the active filter")
	}
	requests = []string{"p1"}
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
	requests = []string{"p1", "p2"}
	tt.Frame()
	if !group.Includes("p2", "approval") || group.Includes("p1", "approval") {
		t.Fatal("arrival should reveal only the new ID")
	}
	requests = nil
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
	filters = filters[:1]
	tt.Frame()
	if group.Filter() != "" {
		t.Fatal("removed category left the group filtered")
	}
}

func TestToolGroupReconcilesLargeReorderedRevealSnapshots(t *testing.T) {
	var group card.ToolGroupState
	requests := make([]string, 64)
	for i := range requests {
		requests[i] = fmt.Sprintf("request-%d", i)
	}
	const header = "Process  Working"
	tt := ui.NewTesterWith(func(c *ui.Context) {
		card.ToolGroup(c, &group, card.ToolGroupOptions{
			Header:    card.ToolCallOptions{Name: "Process", Status: "Working"},
			Filters:   []card.ToolGroupFilter{{ID: "read", Label: "Read", Count: 64}},
			RevealIDs: requests,
			Rows:      func() { ui.Text(c, "Receipts") },
		})
	}, 630, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	slices.Reverse(requests)
	requests = append(requests, "", "fresh")
	tt.Frame()
	if group.Filter() != "read" || !group.Includes("fresh", "approval") ||
		group.Includes("request-0", "approval") || group.Includes("", "approval") {
		t.Fatal("only the newly appended non-empty ID should pass the current filter")
	}
	click(header)
	checkOpen(false)
	slices.Reverse(requests)
	tt.Frame()
	checkOpen(false)
	requests = append(requests, "another")
	tt.Frame()
	checkOpen(true)
}

func TestToolGroupStylesAndFailureSurfacing(t *testing.T) {
	renderStyle := func(style card.ToolGroupStyle) []byte {
		var group card.ToolGroupState
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(ui.DarkTheme())
			ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(12).Children(func() {
				card.ToolGroup(c, &group, card.ToolGroupOptions{
					Style:  style,
					Header: card.ToolCallOptions{Name: "Execution", Summary: "Calls · 2", Status: "Done", Succeeded: true},
					Rows: func() {
						card.ToolCall(c.Key("r1"), nil, card.ToolCallOptions{Name: "Read", Summary: "a.go", Succeeded: true})
						card.ToolCall(c.Key("r2"), nil, card.ToolCallOptions{Name: "Edit", Summary: "b.go", Succeeded: true})
					},
				})
			})
		}, 420, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		return bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(renderStyle(card.ToolGroupContained), renderStyle(card.ToolGroupSeparated)) {
		t.Fatal("ToolGroupContained and ToolGroupSeparated rendered identically")
	}

	// Collapsed group surfaces FailureText inside the header and keeps Attention independent.
	var group card.ToolGroupState
	attention := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(ui.DarkTheme())
		ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(12).Children(func() {
			card.ToolGroup(c, &group, card.ToolGroupOptions{
				Header: card.ToolCallOptions{
					Name:            "Execution",
					Summary:         "Calls · 4",
					ExpandedSummary: "Calls · 4",
					Status:          "Done",
					Succeeded:       !attention,
					Attention:       attention,
					HideStatusText:  true,
				},
				FailureText:   "1 failed",
				FollowingText: true,
				Rows:          func() { ui.Text(c, "Child row") },
			})
		})
	}, 420, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if !tt.HasText("1 failed") {
		t.Fatalf("collapsed group did not surface FailureText: %v", tt.Texts())
	}
	collapsedNoAttn := bytes.Clone(tt.Image().Pix)
	attention = true
	tt.Frame()
	if bytes.Equal(collapsedNoAttn, tt.Image().Pix) {
		t.Fatal("FailureText masked Attention visual state on collapsed group")
	}
}

func TestToolGroupDisclosurePrecedesFiltersAndRows(t *testing.T) {
	var group card.ToolGroupState
	const header = "Process Three calls Done"
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(black.Theme)
		ui.Column(c).Fill().Background(black.Theme.Background).Children(func() {
			card.ToolGroup(c, &group, card.ToolGroupOptions{
				Header:  card.ToolCallOptions{Name: "Process", Summary: "Three calls", Status: "Done", Succeeded: true},
				Filters: []card.ToolGroupFilter{{ID: "read", Label: "Read", Count: 3}},
				Rows:    func() { ui.Button(c, "Child") },
			})
		})
	}, 640, 180)
	tt.Frame()
	for _, step := range []struct {
		mods  ui.Modifiers
		label string
	}{
		{0, header}, {0, "Read 3"}, {0, "Child"}, {ui.Shift, "Read 3"}, {ui.Shift, header},
	} {
		tt.Key(step.mods, ui.KeyTab)
		if !tt.Focused(step.label) {
			t.Fatalf("Tab with modifiers %v did not reach %q", step.mods, step.label)
		}
	}
	head, _ := tt.Find(header)
	x, y := head.X+head.W/3, head.Y+head.H/2
	tt.Move(x, y)
	tt.Advance(time.Second)
	if px := tt.Image().RGBAAt(int(x), int(y)); px.R != 0 || px.G != 0 || px.B != 0 {
		t.Errorf("hover filled ordinary group row %v", px)
	}
	for _, label := range []string{"Process", "Three calls"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		head, _ := tt.AccessByRole(ui.RoleDisclosure, header)
		if head.Expanded != (label == "Three calls") {
			t.Fatalf("%s did not toggle the disclosure", label)
		}
	}
}

func TestToolGroupUnifiedHeaderWithoutFiltersAndAttentionHierarchy(t *testing.T) {
	var state card.ToolGroupState
	following := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(ui.DarkTheme())
		ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(12).Children(func() {
			card.ToolGroup(c, &state, card.ToolGroupOptions{
				Style: card.ToolGroupContained,
				Header: card.ToolCallOptions{
					Name: "Stage", Summary: "2 calls", ExpandedSummary: "2 calls",
					Status: "Waiting", Attention: true, HideStatusText: true,
				},
				FollowingText: following,
				Rows: func() {
					card.ToolCall(c.Key("r1"), nil, card.ToolCallOptions{
						Style: card.ToolCallOutlined, Name: "Approval", Summary: "git push",
						Status: "Pending", Attention: true,
					})
				},
			})
		})
	}, 460, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	nameRect, ok1 := tt.Find("Stage")
	pillRect, ok2 := tt.Find("2 calls")
	if !ok1 || !ok2 {
		t.Fatalf("missing unfiltered group header text: name=%v pill=%v", ok1, ok2)
	}
	if gap := pillRect.X - (nameRect.X + nameRect.W); gap < 2 || gap > 22 {
		t.Fatalf("unfiltered group count pill should sit snugly beside its title, gap=%.1f (name=%+v pill=%+v)", gap, nameRect, pillRect)
	}
	openEdge := tt.Image().RGBAAt(200, 12)

	following = true
	tt.Frame()
	closedEdge := tt.Image().RGBAAt(200, 12)
	if openEdge == closedEdge {
		t.Fatalf("open contained attention group should soften its outer attention border relative to collapsed: both %v", openEdge)
	}
}

func TestToolGroupNarrowOverflowPriorityAndReducedIndentation(t *testing.T) {
	cases := []struct {
		name    string
		filters []card.ToolGroupFilter
		keep    string
		folded  []string
	}{
		{
			name: "pending approval stays visible ahead of completed categories",
			filters: []card.ToolGroupFilter{
				{ID: "thought", Label: "Thinking", Count: 1, Priority: card.ToolGroupFilterCompleted},
				{ID: "read", Label: "Read", Count: 2, Priority: card.ToolGroupFilterCompleted},
				{ID: "approval", Label: "Approvals", Count: 1, Priority: card.ToolGroupFilterPending},
			},
			keep:   "Approvals 1",
			folded: []string{"Thinking 1", "Read 2"},
		},
		{
			name: "failed stays visible ahead of running and completed categories",
			filters: []card.ToolGroupFilter{
				{ID: "thought", Label: "Thinking", Count: 2, Priority: card.ToolGroupFilterCompleted},
				{ID: "read", Label: "Read", Count: 3, Priority: card.ToolGroupFilterRunning},
				{ID: "command", Label: "Command", Count: 1, Priority: card.ToolGroupFilterFailed},
			},
			keep:   "Command 1",
			folded: []string{"Thinking 2"},
		},
		{
			name: "running stays visible ahead of completed categories",
			filters: []card.ToolGroupFilter{
				{ID: "thought", Label: "Thinking", Count: 2, Priority: card.ToolGroupFilterCompleted},
				{ID: "read", Label: "Read", Count: 2, Priority: card.ToolGroupFilterCompleted},
				{ID: "command", Label: "Command", Count: 1, Priority: card.ToolGroupFilterRunning},
			},
			keep:   "Command 1",
			folded: []string{"Thinking 2", "Read 2"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state card.ToolGroupState
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Children(func() {
					card.ToolGroup(c.Key("grp"), &state, card.ToolGroupOptions{
						Header:    card.ToolCallOptions{Name: "Execution", Summary: "Calls · 3", Status: "Approval needed", HideStatusText: true},
						Filters:   tc.filters,
						MoreLabel: "More activity types",
						Rows:      func() { ui.Text(c, "Child row") },
					})
				})
			}, 390, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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

	// Narrow ToolGroup tightens nested child start indentation compared to desktop.
	measureChildOffset := func(width int) float32 {
		var state card.ToolGroupState
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(16).Children(func() {
				card.ToolGroup(c.Key("grp"), &state, card.ToolGroupOptions{
					Style:  card.ToolGroupContained,
					Header: card.ToolCallOptions{Name: "Execution", Summary: "Calls · 1", Status: "Done", Succeeded: true, HideStatusText: true},
					Rows: func() {
						card.ToolCall(c.Key("child"), nil, card.ToolCallOptions{
							Style: card.ToolCallOutlined, Name: "Read", Summary: "main.go", Succeeded: true,
						})
					},
				})
			})
		}, width, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		head, ok1 := tt.Find("Execution Calls · 1 Done")
		child, ok2 := tt.Find("Read")
		if !ok1 || !ok2 {
			t.Fatalf("missing group (%v) or child (%v) at width %d", ok1, ok2, width)
		}
		return child.X - head.X
	}
	narrowOffset := measureChildOffset(390)
	desktopOffset := measureChildOffset(780)
	if narrowOffset >= desktopOffset-8 {
		t.Fatalf("expected narrow ToolGroup child indentation (%.1f) to be substantially tighter than desktop (%.1f)", narrowOffset, desktopOffset)
	}
}

func TestFilterToolbarMeasuresCaption(t *testing.T) {
	const label = "Completed actions"
	var group card.ToolGroupState
	var expectedWidth, expectedTextWidth float32
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		typ := theme.TokensOf(c).Typography
		width, _ := c.MeasureText(0, ui.Span{Text: label, Font: c.Theme().Font, Size: typ.Caption, Weight: 500})
		count, _ := c.MeasureText(0, ui.Span{Text: "3", Font: c.Theme().Font, Size: typ.Micro, Weight: 400, Features: "tnum"})
		expectedTextWidth = width
		expectedWidth = float32(math.Ceil(float64(width))+math.Ceil(float64(count))) + 4 + c.Theme().Space(5)
		card.ToolGroup(c, &group, card.ToolGroupOptions{Header: card.ToolCallOptions{Name: "Activity"}, Filters: []card.ToolGroupFilter{{ID: "done", Label: label, Count: 3}}})
	}, 700, 200)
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
