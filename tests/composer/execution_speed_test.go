package composer_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type executionSpeedHost struct {
	rev              *ui.Signal[int]
	models           []composer.ExecutionModel
	modelID          string
	speed            string
	fast             bool
	fastLabel        string
	onSpeedChange    func(string)
	onFastChange     func(bool)
	buildRenderLevel func() composer.ExecutionLevelRenderer
	calls            []string
}

func newExecutionSpeedHost(control string, fast bool) *executionSpeedHost {
	h := &executionSpeedHost{
		rev: ui.NewSignal(0),
		models: []composer.ExecutionModel{
			{ID: "a", Label: "First", SupportsFast: true},
			{ID: "b", Label: "Second", SupportsFast: true},
		},
		modelID:   "a",
		speed:     "normal",
		fast:      fast,
		fastLabel: "Boost",
	}
	if fast {
		h.speed = "boost"
	}
	if control == "tier" {
		for i := range h.models {
			h.models[i].SupportedSpeeds = []composer.ExecutionSpeedMode{
				{ID: "normal"}, {ID: "boost", Label: "Boost", Speed: slider.ReasoningSpeedFast},
			}
		}
	}
	h.receive("a")
	return h
}

func (h *executionSpeedHost) receive(owner string) {
	defer func() { h.rev.Set(h.rev.Peek() + 1) }()
	h.onSpeedChange = func(id string) {
		h.calls = append(h.calls, owner+" "+id)
		h.speed = id
		h.rev.Set(h.rev.Peek() + 1)
	}
	h.onFastChange = func(fast bool) {
		h.calls = append(h.calls, owner+" "+strconv.FormatBool(fast))
		h.fast = fast
		h.rev.Set(h.rev.Peek() + 1)
	}
}

func (h *executionSpeedHost) setBoostAvailable(index int, available bool) {
	defer func() { h.rev.Set(h.rev.Peek() + 1) }()
	model := &h.models[index]
	if len(model.SupportedSpeeds) > 0 {
		model.SupportedSpeeds[1].Disabled = !available
	} else {
		model.SupportsFast = available
	}
}

func (h *executionSpeedHost) open(t *testing.T, entry string) *testkit.Harness {
	t.Helper()
	var state composer.ExecutionState
	tt := newComposerTester(t, 820, 600, false, func() {
		withReducedMotion(func() {
			source := composer.ExecutionOptions{
				Models:        func() []composer.ExecutionModel { h.rev.Get(); return h.models },
				ModelID:       func() string { h.rev.Get(); return h.modelID },
				Speed:         func() string { h.rev.Get(); return h.speed },
				Fast:          func() bool { h.rev.Get(); return h.fast },
				FastLabel:     prop.Str(h.fastLabel),
				OnSpeedChange: func(id string) { h.onSpeedChange(id) },
				OnFastChange:  func(on bool) { h.onFastChange(on) },
			}
			if h.buildRenderLevel != nil {
				source.RenderLevel = h.buildRenderLevel()
			}
			if entry == "panel" {
				composer.ExecutionPanel(&state, source, 0)
			} else {
				composer.ExecutionPicker(&state, source)
			}
		})
	})
	if entry == "picker" {
		label := "First"
		if h.fast {
			label += " · Boost"
		}
		click(t, tt, label)
	}
	return tt
}

func (h *executionSpeedHost) checkChange(t *testing.T, control, owner string, fast bool) {
	t.Helper()
	var want []string
	if control == "tier" {
		id := "normal"
		if fast {
			id = "boost"
		}
		want = append(want, owner+" "+id)
	}
	want = append(want, owner+" "+strconv.FormatBool(fast))
	if !slices.Equal(h.calls, want) {
		t.Fatalf("speed callbacks = %v, want %v", h.calls, want)
	}
	h.calls = nil
}

func TestExecutionSpeedPointerOwnership(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		for _, control := range []string{"tier", "binary"} {
			for _, fast := range []bool{false, true} {
				for _, rebuild := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/fast=%t/rebuild=%t", entry, control, fast, rebuild), func(t *testing.T) {
						testExecutionSpeedPress(t, entry, control, fast, rebuild)
					})
				}
			}
		}
	}
}

func testExecutionSpeedPress(t *testing.T, entry, control string, fast, rebuild bool) {
	h := newExecutionSpeedHost(control, fast)
	tt := h.open(t, entry)
	b := executionBounds(t, tt, ui.RoleSwitch, "Boost")
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	h.modelID = "b"
	h.receive("b")
	if rebuild {
		tt.Frame()
	}
	tt.Release(ui.Point{X: x, Y: y})
	if len(h.calls) != 0 {
		t.Fatalf("press spanning models dispatched %v", h.calls)
	}

	click(t, tt, "Boost")
	h.checkChange(t, control, "b", !fast)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	h.models[1].Meta = "Updated"
	h.receive("updated")
	if rebuild {
		tt.Frame()
	}
	tt.Release(ui.Point{X: x, Y: y})
	h.checkChange(t, control, "updated", fast)

	tt.Press(ui.Point{X: x, Y: y}, 0)
	h.setBoostAvailable(1, false)
	if rebuild {
		tt.Frame()
	}
	tt.Release(ui.Point{X: x, Y: y})
	node, ok := tt.AccessByRole(ui.RoleSwitch, "Boost")
	if !ok || !node.Disabled || len(h.calls) != 0 {
		t.Fatalf("revoked switch: present=%t disabled=%t callbacks=%v", ok, node.Disabled, h.calls)
	}
}

func TestExecutionSpeedRestoredDuringPress(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		for _, control := range []string{"tier", "binary"} {
			t.Run(entry+"/"+control, func(t *testing.T) {
				h := newExecutionSpeedHost(control, false)
				tt := h.open(t, entry)
				b := executionBounds(t, tt, ui.RoleSwitch, "Boost")
				x, y := b.X+b.W/2, b.Y+b.H/2
				tt.Press(ui.Point{X: x, Y: y}, 0)
				for _, disabled := range []bool{true, false} {
					h.setBoostAvailable(0, !disabled)
					tt.Frame()
					node, ok := tt.AccessByRole(ui.RoleSwitch, "Boost")
					if !ok || node.Disabled != disabled {
						t.Fatalf("want disabled=%t: present=%t disabled=%t", disabled, ok, node.Disabled)
					}
				}
				tt.Release(ui.Point{X: x, Y: y})
				if len(h.calls) != 0 {
					t.Fatalf("press spanning disabled state dispatched %v", h.calls)
				}
				click(t, tt, "Boost")
				h.checkChange(t, control, "a", true)
			})
		}
	}
}

func focusExecutionSpeed(t *testing.T, tt *testkit.Harness) {
	t.Helper()
	for range len(tt.AccessAll()) + 1 {
		if n, ok := tt.AccessByRole(ui.RoleSwitch, "Boost"); ok && n.Focused && !n.Disabled {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatal("Tab did not reach the enabled speed switch")
}

func TestExecutionSpeedKeyboardOwnership(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		for _, control := range []string{"tier", "binary"} {
			for _, key := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
				t.Run(fmt.Sprintf("%s/%s/%v", entry, control, key), func(t *testing.T) {
					h := newExecutionSpeedHost(control, false)
					tt := h.open(t, entry)
					focusExecutionSpeed(t, tt)
					tt.KeyPress(0, key)
					h.checkChange(t, control, "a", true)
					h.modelID, h.speed, h.fast = "b", "normal", false
					h.receive("b")
					tt.Frame()
					tt.KeyRelease(0, key)
					if len(h.calls) != 0 {
						t.Fatalf("key release after model change dispatched %v", h.calls)
					}
					focusExecutionSpeed(t, tt)
					tt.Key(0, key)
					h.checkChange(t, control, "b", true)
				})
			}
		}
	}
}

func TestExecutionModelChangeKeepsCustomLevelState(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		t.Run(entry, func(t *testing.T) {
			h := newExecutionSpeedHost("tier", false)
			h.buildRenderLevel = func() composer.ExecutionLevelRenderer {
				return func(_ ui.Reader[*composer.ExecutionLevelContext]) {
					root := ui.Column().Style(s.Width(s.Fill))
					draft := ui.NewSignal("")
					root.Children(func() {
						ui.TextInputBase(draft).Style(s.Width(s.Fill), s.Height(24)).Label("Budget")
					})
				}
			}
			tt := h.open(t, entry)
			click(t, tt, "Budget")
			tt.Type("4")
			b := executionBounds(t, tt, ui.RoleSwitch, "Boost")
			tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			h.modelID = "b"
			h.receive("b")
			tt.Frame()
			tt.Type("2")
			field, ok := tt.AccessByRole(ui.RoleTextField, "Budget")
			if !ok || !field.Focused || field.Value != "42" || len(h.calls) != 0 {
				t.Fatalf("model change while hovering: editor=%+v speed callbacks=%v", field, h.calls)
			}
			click(t, tt, "Boost")
			h.checkChange(t, "tier", "b", true)
		})
	}
}
