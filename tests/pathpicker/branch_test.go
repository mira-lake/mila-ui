package pathpicker_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type branchSample struct {
	fill             color.RGBA
	icon, text, edge int
}

func tealAmount(c color.RGBA) int { return min(int(c.G), int(c.B)) - int(c.R) }

// Sample the gap beside the branch name, the icon, the label and the
// straight part of the top border independently of the row background.
func sampleBranch(t *testing.T, h *ui.Tester) branchSample {
	t.Helper()
	r, ok := h.Find("main")
	if !ok {
		t.Fatal("missing branch name")
	}
	x, y := int(r.X), int(r.Y+r.H/2)
	img := h.Image()
	peak := func(left, right, top, bottom int) int {
		var amount int
		for py := top; py < bottom; py++ {
			for px := left; px < right; px++ {
				amount = max(amount, tealAmount(img.RGBAAt(px, py)))
			}
		}
		return amount
	}
	return branchSample{
		fill: img.RGBAAt(x-2, y),
		icon: peak(x-16, x-4, y-6, y+6),
		text: peak(x, x+int(r.W), y-7, y+7),
		edge: peak(x, x+int(r.W), y-11, y-8),
	}
}

func TestBranchSelectionColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			h := testkit.New(t, func() {
				pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: newFakeFS().load(st)})
			}, testkit.WithSize(800, 600), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			p := centerOf(t, h.Tester, ui.RoleListItem, "mila-ui")
			h.MoveTo(p)
			rest := sampleBranch(t, h.Tester)
			if rest.icon < 20 || rest.text > 5 || rest.edge > 5 || tealAmount(rest.fill) > 5 {
				t.Errorf("unselected branch %+v", rest)
			}
			h.ClickAt(p)
			on := sampleBranch(t, h.Tester)
			if on.icon < 20 || on.text < 30 || on.edge <= tealAmount(on.fill) || tealAmount(on.fill) <= 5 {
				t.Errorf("selected branch %+v", on)
			}
			h.Key(0, ui.KeyDown)
			if got := sampleBranch(t, h.Tester); got != rest {
				t.Fatalf("keyboard selection retained accent: got %+v want %+v", got, rest)
			}
		})
	}
}

func TestBranchTransitionPaintOnly(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	reduced := ui.NewSignal(false)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: newFakeFS().load(st)})
		})
	}, testkit.WithMode(theme.AppearanceDark), testkit.WithSize(800, 600))
	h.Advance(time.Second)
	p := centerOf(t, h.Tester, ui.RoleListItem, "mila-ui")
	h.MoveTo(p)
	h.ClickAt(p)
	begin := sampleBranch(t, h.Tester)
	h.AssertBudget("branch transition", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero}, func() { h.Advance(theme.DurationFast / 3) })
	middle := sampleBranch(t, h.Tester)
	h.Advance(theme.DurationFast)
	end := sampleBranch(t, h.Tester)
	if !(begin.text < middle.text && middle.text < end.text) {
		t.Fatalf("missing intermediate ink: %v -> %v -> %v", begin, middle, end)
	}
	h.Key(0, ui.KeyDown)
	h.Advance(theme.DurationFast / 3)
	reduced.Set(true)
	h.Frame()
	if snap := sampleBranch(t, h.Tester); snap.text > 5 {
		t.Fatalf("reduced motion retained selection ink: %+v", snap)
	}
	// A focused editor keeps its own caret clock while the window
	// merely draws as inactive. Transfer keyboard focus as well.
	h.SetWindowActive(false)
	h.SetFocused(false)
	if h.Timers() != 0 {
		t.Fatalf("inactive picker retained %d timers", h.Timers())
	}
	h.Frame()
	before := h.Stats().Frames
	h.Advance(time.Second)
	if h.Stats().Frames != before || h.Timers() != 0 {
		t.Fatalf("inactive picker produced %d frames, pending timers %d", h.Stats().Frames-before, h.Timers())
	}
}

func TestBranchPlacementInPathInput(t *testing.T) {
	for _, surface := range []string{"completion", "draft"} {
		t.Run(surface, func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			value := ui.NewSignal("~/workspaces/")
			var confirmed []string
			h := newEnTester(t, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Label: prop.Str("Workspace"), Options: pathpicker.Options{
					OnLoadDirectory: newFakeFS().load(st),
					OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev.Path) },
				}})
			}, 800, 600)
			if surface == "completion" {
				focusOmnibar(t, h)
			} else {
				h.ClickAt(centerOf(t, h, ui.RoleButton, "Browse"))
			}
			h.Frame()
			// The compact badge stays beside the name in both input lists.
			mid := centerOf(t, h, ui.RoleListItem, "mila-ui")
			branch, ok := h.Find("main")
			if !ok || branch.X+branch.W > mid.X || mid.Y < branch.Y || mid.Y > branch.Y+branch.H {
				t.Fatalf("branch %+v is not beside the entry, row center %+v", branch, mid)
			}
			browserPress(h, mid, 1)
			if surface == "completion" {
				if _, open := h.AccessByRole(ui.RolePopup, ""); open || len(confirmed) != 1 || confirmed[0] != "~/workspaces/mila-ui" || value.Peek() != confirmed[0] {
					t.Fatalf("completion did not commit on first click: %q %v", value.Peek(), confirmed)
				}
				return
			}
			if tab, ok := h.Find("Tab"); !ok || mid.Y < tab.Y || mid.Y > tab.Y+tab.H {
				t.Fatal("draft lost its inline Tab hint")
			}
			browserPress(h, mid, 2)
			if !h.HasText("docs") {
				t.Fatal("draft did not enter folder")
			}
			h.Key(0, ui.KeyEscape)
			if _, open := h.AccessByRole(ui.RoleDialog, ""); open || len(confirmed) != 0 || value.Peek() != "~/workspaces/" {
				t.Fatal("canceling the draft changed the field")
			}
		})
	}
}
