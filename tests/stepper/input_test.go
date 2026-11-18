package stepper_test

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperHorizontalKeyboardRevealKeepsFocusRingVisible(t *testing.T) {
	for _, layout := range []struct {
		name    string
		options stepper.StepperOptions
	}{
		{"inline", stepper.StepperOptions{}},
		{"below", stepper.StepperOptions{LabelsBelow: true}},
		{"dots", stepper.StepperOptions{Style: stepper.StepperDots}},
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
				look := theme.Theme(false)
				look.Focus = ui.RGB(0, 160, 0)
				options := layout.options
				options.ReduceMotion = true
				options.OnSelect = func(id string) { selected = append(selected, id) }
				const width = 200
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(look)
					ui.Column(c).FillWidth().Children(func() {
						ui.Button(c, "Before")
						stepper.Stepper(c, items, options)
						ui.Button(c, "After")
					})
				}, width, 200)
				tt.SetDirection(direction.value)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				assertVisibleFocusRing(t, tt, "First", width)
				tt.Key(0, ui.KeyTab)
				assertVisibleFocusRing(t, tt, "Last", width)
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("After") {
					t.Fatal("Tab did not leave the step sequence")
				}
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(ui.Shift, ui.KeyTab)
				assertVisibleFocusRing(t, tt, "First", width)
				tt.Key(0, ui.KeySpace)
				if !slices.Equal(selected, []string{"c", "a"}) {
					t.Fatalf("selected IDs = %v, want [c a]", selected)
				}
			})
		}
	}
}

func assertVisibleFocusRing(t *testing.T, tt *ui.Tester, title string, width float32) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RoleButton, title)
	r := button.Bounds
	if !ok || !tt.Focused(title) || r.X < -0.1 || r.X+r.W > width+0.1 {
		t.Fatalf("focused %q not fully revealed: %+v", title, r)
	}
	img := tt.Image()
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
	items := []stepper.StepItem{{ID: "long", Title: title, Detail: "Wrapped details for the original step", State: status.StatusPending}}
	var selected string
	tt := ui.NewTester(func(c *ui.Context) {
		stepper.Stepper(c, items, stepper.StepperOptions{Vertical: true, OnSelect: func(id string) { selected = id }})
	}, 170, 220)
	btn, ok := tt.AccessByRole(ui.RoleButton, title)
	if !ok || btn.Bounds.X+btn.Bounds.W > 170 {
		t.Fatalf("vertical action exceeded its host: %+v", btn.Bounds)
	}
	detail, ok := tt.Find(items[0].Detail)
	if !ok || detail.X+detail.W > 170 || detail.H < 30 {
		t.Fatalf("detail did not wrap inside its host: %+v", detail)
	}
	if err := tt.Click(title); err != nil {
		t.Fatal(err)
	}
	if selected != "long" {
		t.Fatalf("selected %q, want long", selected)
	}
}

func TestStepperFocusedIDSurvivesHostReplacement(t *testing.T) {
	var model stepper.StepperState
	steps := []stepper.StepItem{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
	if err := model.Replace(steps, "a"); err != nil {
		t.Fatal(err)
	}
	var selected []string
	visible := true
	tt := ui.NewTester(func(c *ui.Context) {
		if visible {
			c.Key("original-plan")
			stepper.Stepper(c, model.Items, stepper.StepperOptions{
				CurrentID: model.CurrentID,
				OnSelect:  func(id string) { selected = append(selected, id) },
			})
		}
	}, 540, 180)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("initial focus missed the first step")
	}
	reordered := []stepper.StepItem{steps[1], steps[0]}
	reordered[1].Title = "Renamed"
	if err := model.Replace(reordered, "b"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Renamed") {
		t.Fatal("focus followed the position instead of the original ID")
	}
	if err := model.Replace(reordered, "missing"); err == nil {
		t.Fatal("invalid current ID was accepted")
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	current, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !slices.Equal(selected, []string{"a"}) || model.CurrentID != "b" || !ok || current.Current != ui.CurrentStep {
		t.Fatalf("selected = %v, current = %q, metadata = %v", selected, model.CurrentID, current.Current)
	}
	visible = false
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if tt.Focused("Renamed") || !slices.Equal(selected, []string{"a"}) {
		t.Fatal("detached sequence received input")
	}
	// MyGo can restore remembered focus when a keyed control is mounted again.
	visible = true
	tt.Frame()
	if !slices.Equal(selected, []string{"a"}) {
		t.Fatal("remount replayed input from the detached sequence")
	}
}

func TestStepperHorizontalScrollReachesOriginalStep(t *testing.T) {
	items := []stepper.StepItem{
		{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}, {ID: "c", Title: "Last"},
	}
	var selected []string
	tt := ui.NewTester(func(c *ui.Context) {
		stepper.Stepper(c, items, stepper.StepperOptions{
			OnSelect:     func(id string) { selected = append(selected, id) },
			ReduceMotion: true,
		})
	}, 240, 180)
	before, ok := tt.Find("Last")
	if !ok || before.X < 240 {
		t.Fatalf("expected last step beyond the viewport, got %v", before)
	}
	tt.Scroll(120, 18, 400, 0)
	after, ok := tt.Find("Last")
	if !ok || after.X+after.W > 240 || len(selected) != 0 {
		t.Fatalf("scroll did not reveal the last step without selecting it: %v -> %v, selected = %v", before, after, selected)
	}
	if err := tt.Click("Last"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(selected, []string{"c"}) {
		t.Fatalf("after horizontal scroll, selected = %v, want [c]", selected)
	}
}

func TestStepperLongInlineTitleStaysInItsButton(t *testing.T) {
	title := strings.Repeat("Original verification step ", 8)
	look := theme.Theme(false)
	look.Text = ui.RGB(0, 0, 255)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(look)
		stepper.Stepper(c, []stepper.StepItem{{ID: "check", Title: title, Caption: "Account ownership"}},
			stepper.StepperOptions{CurrentID: "check", OnSelect: func(string) {}})
	}, 220, 180)
	btn, ok := tt.AccessByRole(ui.RoleButton, title)
	if !ok {
		t.Fatal("full title missing from accessible button")
	}
	img := tt.Image()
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
