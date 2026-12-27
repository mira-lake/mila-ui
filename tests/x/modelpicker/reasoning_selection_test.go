package modelpicker_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningSingleLabelBounds(t *testing.T) {
	const label = "Very long tier with a long and detailed description beyond bounds"
	for _, kind := range []string{"basic", "capsule"} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprint(kind, dir), func(t *testing.T) {
				selected := ui.NewSignal("unknown")
				calls := 0
				h := testkit.New(t, func() {
					ui.Column().Direction(dir).Style(s.Width(150), s.MarginStart(160)).Children(func() {
						renderTestReasoningSlider(kind, selected, []modelpicker.Level{{ID: "only", Label: label}}, nil, func(string) { calls++ })
					})
				}, testkit.WithSize(500, 140))
				track := h.MustAccessByRole(ui.RoleSlider, "Effort")
				btn := h.MustAccessByRole(ui.RoleButton, label).Bounds
				if btn.X < track.Bounds.X || btn.X+btn.W > track.Bounds.X+track.Bounds.W {
					t.Errorf("button %v outside track %v", btn, track.Bounds)
				}
				for _, x := range []float32{track.Bounds.X - 20, track.Bounds.X + track.Bounds.W + 20} {
					h.ClickAt(ui.Point{X: x, Y: btn.Center().Y})
				}
				if calls != 0 {
					t.Fatalf("outside clicks made %d changes", calls)
				}
				h.ClickAt(ui.Point{X: track.Bounds.Center().X, Y: btn.Center().Y})
				if calls != 1 || selected.Peek() != "only" || h.MustAccessByRole(ui.RoleSlider, "Effort").Value != label {
					t.Errorf("activation calls=%d selected=%q", calls, selected.Peek())
				}
			})
		}
	}
}

func TestReasoningCatalogIdentity(t *testing.T) {
	for _, kind := range []string{"basic", "capsule"} {
		t.Run(kind, func(t *testing.T) {
			selected := ui.NewSignal("unknown")
			levels := ui.NewSignalFunc([]modelpicker.Level{{ID: "a", Label: "First"}, {ID: "b", Label: "Last"}}, slices.Equal)
			var changes []string
			h := testkit.New(t, func() {
				renderTestReasoningSlider(kind, selected, levels, nil, func(id string) { changes = append(changes, id) })
			}, testkit.WithSize(500, 140))
			value := func() string { return h.MustAccessByRole(ui.RoleSlider, "Effort").Value }
			unknown := value()
			h.MustFocus("Effort")
			h.Key(0, ui.KeyHome)
			if got := value(); got == unknown || got != "First" {
				t.Errorf("unknown=%q first=%q", unknown, got)
			}
			levels.Set([]modelpicker.Level{{ID: "a", Label: "Updated"}, {Label: "Empty"}, {ID: "a", Label: "Duplicate"}, {ID: "b", Label: "Last"}})
			h.SettleFrames(2)
			if got := value(); got != "Updated" {
				t.Errorf("updated value=%q", got)
			}
			h.Key(0, ui.KeyRight)
			if !slices.Equal(changes, []string{"a", "b"}) {
				t.Fatalf("steps = %q", changes)
			}
			for _, label := range []string{"Empty", "Duplicate"} {
				if _, ok := h.AccessByRole(ui.RoleButton, label); ok {
					t.Errorf("invalid button %s", label)
				}
			}
			h.MustClick("Updated")
			if selected.Peek() != "a" {
				t.Error("first stop unavailable")
			}
		})
	}
}

func TestReasoningDirectionChangeDuringDrag(t *testing.T) {
	for _, kind := range []string{"basic", "capsule"} {
		t.Run(kind, func(t *testing.T) {
			selected := ui.NewSignal("medium")
			var changes []string
			h := testkit.New(t, func() {
				renderTestReasoningSlider(kind, selected, sampleReasoningLevels(), nil, func(id string) { changes = append(changes, id) })
			}, testkit.WithSize(420, 140))
			r := h.MustAccessByRole(ui.RoleSlider, "Effort").Bounds
			p := ui.Point{X: r.X + 8, Y: r.Center().Y}
			h.PressButton(p, 0, 1)
			h.SetDirection(ui.RightToLeft)
			h.Frame()
			h.ReleaseButton(p, 0)
			if !slices.Equal(changes, []string{"low"}) {
				t.Fatalf("stationary press changed selection: %q", changes)
			}
		})
	}
}

func BenchmarkReasoningInteraction(b *testing.B) {
	levels := make([]modelpicker.Level, 500)
	for i := range levels {
		id := fmt.Sprintf("s%d", i)
		levels[i] = modelpicker.Level{ID: id, Label: id}
	}
	for _, operation := range []string{"move", "resize", "paint"} {
		b.Run(operation, func(b *testing.B) {
			selected := ui.NewSignal("s499")
			levels[499].Ultra = true
			h := testkit.New(b, func() { renderTestReasoningSlider("capsule", selected, levels, nil, nil) }, testkit.WithSize(420, 140))
			pt := h.MustAccessByRole(ui.RoleSlider, "Effort").Bounds.Center()
			if operation == "move" {
				h.PressButton(pt, 0, 1)
			}
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				i++
				switch operation {
				case "move":
					pt.X = 210 + float32(i%2)*0.1
					h.MoveTo(pt)
				case "resize":
					h.Resize(float32(420+i%2), 140)
				case "paint":
					h.Frame()
				}
			}
		})
	}
}

func TestReasoningClearedCatalog(t *testing.T) {
	for _, kind := range []string{"basic", "capsule"} {
		t.Run(kind, func(t *testing.T) {
			selected := ui.NewSignal("b")
			levels := ui.NewSignalFunc([]modelpicker.Level{{ID: "a", Label: "First"}, {ID: "b", Label: "Last"}}, slices.Equal)
			h := testkit.New(t, func() { renderTestReasoningSlider(kind, selected, levels, nil, nil) }, testkit.WithSize(400, 120))
			if a := h.MustAccessByRole(ui.RoleSlider, "Effort"); a.Now != 1 || a.Value != "Last" {
				t.Fatalf("initial range %+v", a)
			}
			levels.Set(nil)
			h.SettleFrames(2)
			if a, ok := h.AccessByRole(ui.RoleSlider, "Effort"); ok && (a.Now != 0 || a.Max != 0 || a.Value != "—") {
				t.Fatalf("empty range %+v", a)
			}
			levels.Set([]modelpicker.Level{{ID: "b", Label: "Restored"}})
			h.SettleFrames(2)
			if a := h.MustAccessByRole(ui.RoleSlider, "Effort"); a.Now != 0 || a.Max != 1 || a.Value != "Restored" {
				t.Fatalf("restored range %+v", a)
			}
		})
	}
}
