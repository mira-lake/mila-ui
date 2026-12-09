package composer_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/slider"
)

type executionSpeedHost struct {
	opts             composer.ExecutionOptions
	buildRenderLevel func(*ui.Context) composer.ExecutionLevelRenderer
	calls            []string
}

func newExecutionSpeedHost(control string, fast bool) *executionSpeedHost {
	h := &executionSpeedHost{opts: composer.ExecutionOptions{
		Models: []composer.ExecutionModel{
			{ID: "a", Label: "First", SupportsFast: true},
			{ID: "b", Label: "Second", SupportsFast: true},
		},
		ModelID: "a", Speed: "normal", Fast: fast, FastLabel: "Boost", ReduceMotion: true,
	}}
	if fast {
		h.opts.Speed = "boost"
	}
	if control == "tier" {
		for i := range h.opts.Models {
			h.opts.Models[i].SupportedSpeeds = []composer.ExecutionSpeedMode{
				{ID: "normal"}, {ID: "boost", Label: "Boost", Speed: slider.ReasoningSpeedFast},
			}
		}
	}
	h.receive("a")
	return h
}

func (h *executionSpeedHost) receive(owner string) {
	h.opts.OnSpeedChange = func(id string) {
		h.calls = append(h.calls, owner+" "+id)
		h.opts.Speed = id
	}
	h.opts.OnFastChange = func(fast bool) {
		h.calls = append(h.calls, owner+" "+strconv.FormatBool(fast))
		h.opts.Fast = fast
	}
}

func (h *executionSpeedHost) setBoostAvailable(index int, available bool) {
	model := &h.opts.Models[index]
	if len(model.SupportedSpeeds) > 0 {
		model.SupportedSpeeds[1].Disabled = !available
	} else {
		model.SupportsFast = available
	}
}

func (h *executionSpeedHost) open(t *testing.T, entry string) *ui.Tester {
	t.Helper()
	var state composer.ExecutionState
	tt := newComposerTester(820, 600, false, func(c *ui.Context) {
		opts := h.opts
		if h.buildRenderLevel != nil {
			opts.RenderLevel = h.buildRenderLevel(c)
		}
		if entry == "panel" {
			composer.ExecutionPanel(c, &state, opts, 0)
		} else {
			composer.ExecutionPicker(c, &state, opts)
		}
	})
	if entry == "picker" {
		label := "First"
		if h.opts.Fast {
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
	tt.Press(x, y)
	h.opts.ModelID = "b"
	h.receive("b")
	if rebuild {
		tt.Frame()
	}
	tt.Release(x, y)
	if len(h.calls) != 0 {
		t.Fatalf("press spanning models dispatched %v", h.calls)
	}

	click(t, tt, "Boost")
	h.checkChange(t, control, "b", !fast)
	tt.Press(x, y)
	h.opts.Models[1].Meta = "Updated"
	h.receive("updated")
	if rebuild {
		tt.Frame()
	}
	tt.Release(x, y)
	h.checkChange(t, control, "updated", fast)

	tt.Press(x, y)
	h.setBoostAvailable(1, false)
	if rebuild {
		tt.Frame()
	}
	tt.Release(x, y)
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
				tt.Press(x, y)
				for _, disabled := range []bool{true, false} {
					h.setBoostAvailable(0, !disabled)
					tt.Frame()
					node, ok := tt.AccessByRole(ui.RoleSwitch, "Boost")
					if !ok || node.Disabled != disabled {
						t.Fatalf("want disabled=%t: present=%t disabled=%t", disabled, ok, node.Disabled)
					}
				}
				tt.Release(x, y)
				if len(h.calls) != 0 {
					t.Fatalf("press spanning disabled state dispatched %v", h.calls)
				}
				click(t, tt, "Boost")
				h.checkChange(t, control, "a", true)
			})
		}
	}
}

func focusExecutionSpeed(t *testing.T, tt *ui.Tester) {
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
					tt.KeyDown(key)
					h.checkChange(t, control, "a", true)
					h.opts.ModelID, h.opts.Speed, h.opts.Fast = "b", "normal", false
					h.receive("b")
					tt.Frame()
					tt.KeyUp(key)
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
			h.buildRenderLevel = func(c *ui.Context) composer.ExecutionLevelRenderer {
				return func(_ composer.ExecutionLevelContext) {
					root := ui.Column(c).FillWidth()
					draft := ui.Local(root, "draft", func() string { return "" })
					root.Children(func() {
						ui.TextInputBase(c, draft).FillWidth().Height(24).Label("Budget")
					})
				}
			}
			tt := h.open(t, entry)
			click(t, tt, "Budget")
			tt.Type("4")
			b := executionBounds(t, tt, ui.RoleSwitch, "Boost")
			tt.Move(b.X+b.W/2, b.Y+b.H/2)
			h.opts.ModelID = "b"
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
