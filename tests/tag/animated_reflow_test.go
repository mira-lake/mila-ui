package tag_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const longReflowLabel = "Multi-line Flex Wrap Reflow Verification"

func scrollingTags(t *testing.T, initial []string, reduced bool) (*testkit.Harness, *ui.Signal[[]string]) {
	t.Helper()
	items := slices.Insert(sampleAnimatedItems(), 7, tag.AnimatedItem{ID: "diff", Label: "Diff Review", Icon: icons.Layers()})
	items = append(items, tag.AnimatedItem{ID: "long", Label: longReflowLabel, Icon: icons.Sparkles()})
	selected := ui.NewSignalFunc(initial, slices.Equal)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(620, 320), s.Overflow(s.Scroll)).Children(func() {
			// Leave space for Diff Review beside Test Runner before the transfer.
			ui.Column().Style(s.Width(600), s.NoShrink(true), s.Padding(0, 0, 320, 0)).Children(func() {
				tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{})
			})
		})
	}, testkit.WithSize(620, 320), testkit.WithReduceMotion(reduced))
	tt.SetLocale("en")
	return tt, selected
}

func TestAnimatedTagsSoftenOnlyChangesOfRowWithinZone(t *testing.T) {
	tt, _ := scrollingTags(t, []string{"search", "terminal", "git", "sql"}, false)
	bounds := func(label string) ui.Rect { return tt.MustAccessByRole(ui.RoleButton, "Add "+label).Bounds }
	for _, action := range []string{"Add Web Browser", "Remove Web Browser"} {
		patch, audit := bounds("Code Patch"), bounds("Policy Audit")
		tt.MustClick(action)
		tt.SettleFrames(2)
		for _, scroll := range []float32{0, 17} {
			if scroll != 0 {
				tt.Scroll(patch.Center(), 0, scroll)
			}
			// The soft-focus pose shrinks its face. A whole-zone slide
			// should leave the other buttons at full height.
			for _, name := range []string{"Code Patch", "Test Runner", "Diff Review", longReflowLabel} {
				if b := bounds(name); math.Abs(float64(b.H-patch.H)) > .01 {
					t.Errorf("%s: %s softened on the same row: %v", action, name, b)
				}
			}
			if b := bounds("Policy Audit"); b.H >= audit.H-.01 || b.X == audit.X {
				t.Errorf("%s: crossing button stayed sharp or stationary: %v -> %v", action, audit, b)
			}
		}
		tt.SettleMotion(time.Second)
		if now := bounds("Policy Audit"); now.Y+17 != audit.Y || (now.Y == bounds("Code Patch").Y) == (audit.Y == patch.Y) {
			t.Fatalf("%s did not move Policy Audit between rows: %v -> %v", action, audit, now)
		}
	}
}

func TestAnimatedTagsCanReverseOverEmptyHint(t *testing.T) {
	for _, startSelected := range []bool{false, true} {
		t.Run(fmt.Sprint(startSelected), func(t *testing.T) {
			var initial []string
			from, to, hint := "Add Code Search", "Remove Code Search", "All tags are selected"
			if startSelected {
				initial = []string{"search"}
				from, to, hint = to, from, "Click tags below to add them here"
			}
			selected := ui.NewSignalFunc(initial, slices.Equal)
			tt := testkit.New(t, func() {
				tag.AnimatedTags(selected, sampleAnimatedItems()[:1], tag.AnimatedTagsOptions{})
			}, testkit.WithSize(420, 260))
			tt.SetLocale("en")
			origin := tt.MustAccessByRole(ui.RoleButton, from).Bounds
			start := tt.Now()
			tt.ClickAt(origin.Center())
			for tt.Now().Sub(start) <= theme.DurationPress {
				tt.Frame()
			}
			tt.MustAccessByRole(ui.RoleText, hint)
			moving := tt.MustAccessByRole(ui.RoleButton, to).Bounds
			top, bottom := max(origin.Y, moving.Y), min(origin.Y+origin.H, moving.Y+moving.H)
			if top >= bottom {
				t.Fatalf("button already left the hint: %v -> %v", origin, moving)
			}
			tt.ClickAt(ui.Point{X: origin.Center().X, Y: (top + bottom) / 2})
			if !slices.Equal(selected.Peek(), initial) {
				t.Fatal("the empty hint intercepted the return click")
			}
		})
	}
}

func TestAnimatedTagsReindexDuringTransfer(t *testing.T) {
	tt, selected := scrollingTags(t, []string{"search", "terminal", "git"}, false)
	before := tt.MustAccessByRole(ui.RoleButton, "Add "+longReflowLabel).Bounds
	tt.ClickAt(before.Center())
	tt.Frame()
	tt.MustClick("Remove Terminal")
	for range 6 {
		moving := tt.MustAccessByRole(ui.RoleButton, "Remove "+longReflowLabel).Bounds
		neighbor := tt.MustAccessByRole(ui.RoleButton, "Add Web Browser").Bounds.Center()
		if moving.H >= before.H-.01 {
			t.Errorf("reindexing interrupted a transfer: %v", moving)
		}
		if moving.Contains(neighbor) {
			tt.ClickAt(neighbor)
			if got := selected.Peek(); !slices.Equal(got, []string{"search", "git", "long", "browser"}) {
				t.Fatalf("visible neighbor missed the click: %v", got)
			}
			return
		}
		tt.Frame()
	}
	t.Fatal("the moving tag never overlapped the visible neighbor")
}

func TestAnimatedTagsRepeatAfterScroll(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			tt, selected := scrollingTags(t, []string{"search", "terminal", "git"}, reduced)
			at := tt.MustAccessByRole(ui.RoleButton, "Add SQL Query").Bounds.Center()
			tt.ClickAt(at)
			if !reduced {
				tt.Advance(theme.DurationNormal)
			}
			neighbor := tt.MustAccessByRole(ui.RoleButton, "Add "+longReflowLabel).Bounds
			if neighbor.Y <= at.Y {
				t.Fatalf("expected a lower row before scrolling: %v", neighbor)
			}
			tt.Scroll(at, 0, neighbor.Center().Y-at.Y)
			if b := tt.MustAccessByRole(ui.RoleButton, "Add "+longReflowLabel).Bounds; !b.Contains(at) {
				t.Fatalf("scroll did not move neighbor %v under %v", b, at)
			}
			tt.PressButton(at, 0, 2)
			tt.ReleaseButton(at, 0)
			if got := selected.Peek(); !slices.Equal(got, []string{"search", "terminal", "git", "sql", "long"}) {
				t.Fatalf("click after scroll lost: %v", got)
			}
		})
	}
}
