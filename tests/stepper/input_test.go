package stepper_test

import (
	"image/color"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperHorizontalKeyboardRevealKeepsFocusRingVisible(t *testing.T) {
	for _, layout := range []struct {
		name    string
		options stepper.Options
	}{
		{"inline", stepper.Options{}},
		{"below", stepper.Options{LabelsBelow: true}},
		{"dots", stepper.Options{Style: stepper.Dots}},
	} {
		for _, direction := range []struct {
			name  string
			value ui.Direction
		}{
			{"LTR", ui.LeftToRight},
			{"RTL", ui.RightToLeft},
		} {
			t.Run(layout.name+"/"+direction.name, func(t *testing.T) {
				items := []stepper.StepItem{
					{ID: "a", Title: "First"},
					{ID: "b", Title: "Unavailable", Disabled: true},
					{ID: "c", Title: "Last"},
				}
				var selected []string
				look := *theme.Theme(false)
				look.Focus = s.RGB(0, 160, 0)
				options := layout.options
				options.OnSelect = func(id string) { selected = append(selected, id) }
				const width = 200
				h := testkit.New(t, func() {
					ui.Current().SetTheme(&look)
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Button("Before")
						stepper.Stepper(items, options)
						ui.Button("After")
					})
				}, testkit.WithSize(width, 200), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
				h.SetDirection(direction.value)
				h.SettleFrames(2)
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				assertVisibleFocusRing(t, h, "First", width)
				h.Key(0, ui.KeyTab)
				assertVisibleFocusRing(t, h, "Last", width)
				h.Key(0, ui.KeyEnter)
				h.Key(0, ui.KeyTab)
				if !h.Focused("After") {
					t.Fatal("Tab did not leave the step sequence")
				}
				h.Key(ui.Shift, ui.KeyTab)
				h.Key(ui.Shift, ui.KeyTab)
				assertVisibleFocusRing(t, h, "First", width)
				h.Key(0, ui.KeySpace)
				if !slices.Equal(selected, []string{"c", "a"}) {
					t.Fatalf("selected IDs = %v, want [c a]", selected)
				}
			})
		}
	}
}

func assertVisibleFocusRing(t *testing.T, h *testkit.Harness, title string, width float32) {
	t.Helper()
	btn, ok := h.AccessByRole(ui.RoleButton, title)
	r := btn.Bounds
	if !ok || !h.Focused(title) || r.X < -0.1 || r.X+r.W > width+0.1 {
		t.Fatalf("focused %q not fully revealed: ok=%v focused=%v bounds=%+v", title, ok, h.Focused(title), r)
	}
	img := h.Image()
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	for _, side := range []struct {
		name         string
		x, y, dx, dy int
	}{
		{"top", x, int(r.Y), 0, 1},
		{"left", int(r.X), y, 1, 0},
		{"right", int(r.X + r.W), y, 1, 0},
		{"bottom", x, int(r.Y + r.H), 0, 1},
	} {
		found := false
		for d := -6; d <= 6; d++ {
			if img.RGBAAt(side.x+d*side.dx, side.y+d*side.dy) == (color.RGBA{G: 160, A: 255}) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%q missing %s edge of focus ring at %v", title, side.name, r)
		}
	}
}

func TestStepperVerticalSelectionFitsNarrowHost(t *testing.T) {
	title := strings.Repeat("Long step title ", 12)
	items := []stepper.StepItem{{ID: "long", Title: title, Detail: "Wrapped details for the original step", State: status.Pending}}
	var selected string
	h := testkit.New(t, func() {
		stepper.Stepper(items, stepper.Options{Vertical: true, OnSelect: func(id string) { selected = id }})
	}, testkit.WithSize(170, 220))
	h.SettleFrames(2)
	btn, ok := h.AccessByRole(ui.RoleButton, title)
	if !ok || btn.Bounds.X+btn.Bounds.W > 170.5 {
		t.Fatalf("vertical action exceeded its host: ok=%v bounds=%+v", ok, btn.Bounds)
	}
	detail, ok := h.Find(items[0].Detail)
	if !ok || detail.X+detail.W > 170.5 || detail.H < 30 {
		t.Fatalf("detail did not wrap inside its host: ok=%v bounds=%+v", ok, detail)
	}
	h.MustClick(title)
	if selected != "long" {
		t.Fatalf("selected %q, want long", selected)
	}
}

func TestStepperFocusedIDSurvivesHostReplacement(t *testing.T) {
	var model stepper.State
	steps := []stepper.StepItem{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
	if err := model.Replace(steps, "a"); err != nil {
		t.Fatal(err)
	}
	var selected []string
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible, func() {
			stepper.Stepper(model.StepItems, stepper.Options{
				Current:  model.Current,
				OnSelect: func(id string) { selected = append(selected, id) },
			})
		})
	}, testkit.WithSize(540, 180))
	h.SettleFrames(2)
	h.Key(0, ui.KeyTab)
	if !h.Focused("First") {
		t.Fatal("initial focus missed the first step")
	}
	reordered := []stepper.StepItem{steps[1], steps[0]}
	reordered[1].Title = "Renamed"
	if err := model.Replace(reordered, "b"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.Focused("Renamed") {
		t.Fatal("focus followed the position instead of the original ID")
	}
	if err := model.Replace(reordered, "missing"); err == nil {
		t.Fatal("invalid current ID was accepted")
	}
	h.Frame()
	h.Key(0, ui.KeyEnter)
	current, ok := h.AccessByRole(ui.RoleButton, "Second")
	if !slices.Equal(selected, []string{"a"}) || model.Current() != "b" || !ok || current.Current != ui.CurrentStep {
		t.Fatalf("selected = %v, current = %q, metadata = %v", selected, model.Current(), current.Current)
	}
	visible.Set(false)
	h.Frame()
	h.Key(0, ui.KeySpace)
	if h.Focused("Renamed") || !slices.Equal(selected, []string{"a"}) {
		t.Fatal("detached sequence received input")
	}
	visible.Set(true)
	h.Frame()
	if !slices.Equal(selected, []string{"a"}) {
		t.Fatal("remount replayed input from the detached sequence")
	}
}

func TestStepperHorizontalScrollReachesOriginalStep(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}, {ID: "c", Title: "Last"},
	}
	var selected []string
	h := testkit.New(t, func() {
		stepper.Stepper(items, stepper.Options{
			OnSelect: func(id string) { selected = append(selected, id) },
		})
	}, testkit.WithSize(240, 180), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	before, ok := h.Find("Last")
	if !ok || before.X < 240 {
		t.Fatalf("expected last step beyond the viewport, got %v", before)
	}
	h.Scroll(ui.Point{X: 120, Y: 18}, 400, 0)
	after, ok := h.Find("Last")
	if !ok || after.X+after.W > 240 || len(selected) != 0 {
		t.Fatalf("scroll did not reveal the last step without selecting it: %v -> %v, selected = %v", before, after, selected)
	}
	h.MustClick("Last")
	if !slices.Equal(selected, []string{"c"}) {
		t.Fatalf("after horizontal scroll, selected = %v, want [c]", selected)
	}
}

func TestStepperLongInlineTitleStaysInItsButton(t *testing.T) {
	title := strings.Repeat("Original verification step ", 8)
	look := *theme.Theme(false)
	look.Text = s.RGB(0, 0, 255)
	h := testkit.New(t, func() {
		ui.Current().SetTheme(&look)
		stepper.Stepper([]stepper.StepItem{{ID: "check", Title: title, Caption: "Account ownership"}},
			stepper.Options{Current: prop.Str("check"), OnSelect: func(string) {}})
	}, testkit.WithSize(220, 180), testkit.WithoutTheme())
	h.SettleFrames(2)
	btn, ok := h.AccessByRole(ui.RoleButton, title)
	if !ok {
		t.Fatal("full title missing from accessible button")
	}
	img := h.Image()
	titlePainted := false
	for y := 0; y < img.Bounds().Max.Y; y++ {
		for x := 36; x < img.Bounds().Max.X; x++ {
			if ink := img.RGBAAt(x, y); int(ink.B)-int(ink.R) > 30 && int(ink.B)-int(ink.G) > 30 {
				if y >= int(btn.Bounds.Y+btn.Bounds.H) {
					t.Fatalf("title ink overflowed its button at (%d, %d): %v", x, y, btn.Bounds)
				}
				titlePainted = true
			}
		}
	}
	if !titlePainted {
		t.Fatal("button did not paint its title")
	}
}

func TestDirectListEmptyCurrentClearsAllSteps(t *testing.T) {
	current := ui.NewSignal("b")
	h := testkit.New(t, func() {
		stepper.Stepper([]stepper.StepItem{{Title: "Alpha"}, {ID: "b", Title: "Beta"}},
			stepper.Options{Current: current.Get, OnSelect: func(string) {}})
	}, testkit.WithSize(480, 120))
	if h.MustAccessByRole(ui.RoleButton, "Beta").Current != ui.CurrentStep {
		t.Fatal("Beta should be current before clearing")
	}
	current.Set("")
	h.SettleFrames(2)
	for _, title := range []string{"Alpha", "Beta"} {
		if got := h.MustAccessByRole(ui.RoleButton, title).Current; got != ui.CurrentNone {
			t.Errorf("%s current = %v after clearing", title, got)
		}
	}
}

func TestReplaceMemoPair(t *testing.T) {
	var st stepper.State
	replace := func(id string) {
		if err := st.Replace([]stepper.StepItem{{ID: id}}, id); err != nil {
			t.Fatal(err)
		}
	}
	replace("a")
	var seen []string
	testkit.New(t, func() {
		first := ui.NewMemo(func() string { return st.StepItems()[0].ID })
		current := ui.NewMemo(st.Current)
		ui.Effect(func() { seen = append(seen, first.Get()+current.Get()) })
	})
	replace("b")
	if !slices.Equal(seen, []string{"aa", "bb"}) {
		t.Fatalf("observed %v", seen)
	}
}

func TestStepPointerLosesFocus(t *testing.T) {
	var selected []string
	h := testkit.New(t, func() {
		stepper.Stepper([]stepper.StepItem{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}, stepper.Options{OnSelect: func(id string) { selected = append(selected, id) }})
	}, testkit.WithSize(480, 120))
	p := h.MustAccessByRole(ui.RoleButton, "Alpha").Bounds.Center()
	h.Press(p, 0)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Release(p)
	if !slices.Equal(selected, []string{"b"}) {
		t.Fatalf("selected %v", selected)
	}
}

func TestFocusedStepReorderReveal(t *testing.T) {
	items := []stepper.StepItem{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}, {ID: "d", Title: "Delta"}}
	list := ui.NewSignalFunc(items, slices.Equal)
	h := testkit.New(t, func() { stepper.Stepper(list, stepper.Options{OnSelect: func(string) {}}) }, testkit.WithSize(200, 120))
	h.Key(0, ui.KeyTab)
	list.Set([]stepper.StepItem{items[3], items[1], items[2], items[0]})
	h.SettleFrames(2)
	if r := h.MustAccessByRole(ui.RoleButton, "Alpha").Bounds; !h.Focused("Alpha") || r.Empty() {
		t.Fatalf("lost visible focus %v", r)
	}
}

func TestVerticalButtonTooltip(t *testing.T) {
	title := strings.Repeat("Long title ", 10)
	h := testkit.New(t, func() {
		stepper.Stepper([]stepper.StepItem{{ID: "a", Title: title}}, stepper.Options{Vertical: true, OnSelect: func(string) {}})
	}, testkit.WithSize(190, 120))
	h.SettleFrames(2)
	checkStepTooltip(t, h, title, "状态未知")
}

func checkStepTooltip(t *testing.T, h *testkit.Harness, title, state string) {
	t.Helper()
	btn := h.MustAccessByRole(ui.RoleButton, title)
	if btn.Description != state {
		t.Fatalf("button %q description = %q, want only %q", title, btn.Description, state)
	}
	h.MoveTo(btn.Bounds.Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, title)
}

func TestNumberedMarkerFits(t *testing.T) {
	items := make([]stepper.StepItem, 1000)
	for i := range items {
		items[i] = stepper.StepItem{ID: strconv.Itoa(i), Title: "Stage", State: status.Pending}
	}
	h := testkit.New(t, func() { stepper.Stepper(items, stepper.Options{Vertical: true}) }, testkit.WithSize(200, 400))
	for _, number := range []string{"99", "100", "1000"} {
		r := h.MustFind(number)
		if r.Empty() || r.X < 2 || r.X+r.W > 26 || r.H > 24 {
			t.Errorf("number %s outside marker: %v", number, r)
		}
	}
}

func stepperFailureHarness(t *testing.T, onSelect func(string)) (*testkit.Harness, *ui.Signal[string], *ui.Signal[status.State]) {
	t.Helper()
	current := ui.NewSignal("a")
	state := ui.NewSignal(status.Pending)
	h := testkit.New(t, func() {
		stepper.Stepper(func() []stepper.StepItem {
			return []stepper.StepItem{
				{ID: "a", Title: "Start"}, {ID: "b", Title: "Process"},
				{ID: "c", Title: "Finish", State: state.Get(), Detail: "Check delivery"},
			}
		}, stepper.Options{Current: current.Get, Style: stepper.Dots, OnSelect: onSelect})
	}, testkit.WithSize(260, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	return h, current, state
}

func TestStepperRevealsCurrentFailureWithoutFocus(t *testing.T) {
	h, current, state := stepperFailureHarness(t, nil)
	current.Set("c")
	h.SettleFrames(3)
	check := func() {
		t.Helper()
		if r := h.MustFind("Check delivery"); r.X < 0 || r.X+r.W > 260 {
			t.Errorf("current step detail outside viewport: %v", r)
		}
	}
	check()
	h.SendScroll(ui.Point{X: 100, Y: 20}, ui.ScrollEvent{DX: -500})
	h.SettleFrames(3)
	state.Set(status.Failed)
	h.SettleFrames(3)
	check()
}

func TestSelectableStepperPreservesViewUntilFailure(t *testing.T) {
	h, current, state := stepperFailureHarness(t, func(string) {})
	start := h.MustFind("Start")
	current.Set("c")
	h.SettleFrames(3)
	if h.MustFind("Start").X != start.X {
		t.Fatal("advancing interrupted the viewed step")
	}
	state.Set(status.Failed)
	h.SettleFrames(3)
	if r := h.MustFind("Check delivery"); r.X < 0 || r.X+r.W > 260 {
		t.Fatalf("failure detail outside viewport: %v", r)
	}
}

func TestStepperStatusClearsHorizontalScrollbar(t *testing.T) {
	var root ui.Element
	var track float32
	h := testkit.New(t, func() {
		track = (ui.ScrollbarStyle{}).Resolve(ui.Untrack(ui.Current().Theme)).TrackWidth
		root = stepper.Stepper([]stepper.StepItem{
			{ID: "a", Title: "First", Detail: "Check status"}, {ID: "b", Title: "Last"},
		}, stepper.Options{Style: stepper.Dots})
	}, testkit.WithSize(480, 200), testkit.WithAlwaysShowScrollbars())
	h.SettleFrames(3)
	wide := root.Bounds()
	top := h.MustFind("First").Y
	h.Resize(260, 200)
	h.SettleFrames(3)
	r := h.MustFind("Check status")
	if bottom := root.Bounds().Y + root.Bounds().H; r.Y+r.H > bottom-track+.5 {
		t.Errorf("status bottom %v overlaps track starting at %v", r.Y+r.H, bottom-track)
	}
	if root.Bounds().H <= wide.H || h.MustFind("First").Y != top {
		t.Error("extra space must appear below the steps only on overflow")
	}
	h.Resize(480, 200)
	h.SettleFrames(3)
	if root.Bounds().H != wide.H {
		t.Fatal("scrollbar gutter remained after widening")
	}
}
