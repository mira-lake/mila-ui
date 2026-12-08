package seamdivider_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSeamDividerCommitRollbackAndInterrupts(t *testing.T) {
	widthA := float32(200)
	widthB := float32(240)
	target := &widthA
	visible := true
	disabled := false
	mounted := true
	var commits []float32
	collapses := 0

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		if !mounted {
			ui.Box(c).Fill()
			return
		}
		ui.Box(c.Key("host")).Fill().Disabled(disabled).Children(func() {
			shown := *target
			if shown <= 0 {
				shown = 200
			}
			seamdivider.Render(c, seamdivider.Options{
				Key:               "pane",
				Label:             "Pane divider",
				Visible:           visible,
				SeamX:             shown,
				Sign:              1,
				Width:             target,
				Shown:             shown,
				Reset:             200,
				DefaultWidth:      200,
				DragMin:           120,
				DragMax:           360,
				MinBound:          120,
				StaticMax:         360,
				DragCollapse:      true,
				CollapseThreshold: 72,
				OnCollapse:        func() { collapses++ },
				OnCommit:          func(w float32) { commits = append(commits, w) },
			})
		})
	}, 600, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// Normal drag updates live width and commits once on release.
	tt.Press(200, 150)
	tt.Move(240, 150)
	tt.Frame()
	if widthA != 240 || len(commits) != 0 {
		t.Fatalf("mid-drag state: widthA=%v commits=%v", widthA, commits)
	}
	tt.Release(240, 150)
	tt.Frame()
	if widthA != 240 || len(commits) != 1 || commits[0] != 240 {
		t.Fatalf("release commit failed: widthA=%v commits=%v", widthA, commits)
	}

	// CancelPress rolls back ordinary drag with zero commit.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(280, 150)
	tt.Frame()
	tt.CancelPress()
	tt.Frame()
	if widthA != 240 || len(commits) != 1 {
		t.Fatalf("CancelPress rollback failed: widthA=%v commits=%v", widthA, commits)
	}

	// Escape while dragging rolls back and ignores remaining motion/release.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(290, 150)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Move(310, 150)
	tt.Release(310, 150)
	tt.Frame()
	if widthA != 240 || len(commits) != 1 {
		t.Fatalf("Escape rollback failed: widthA=%v commits=%v", widthA, commits)
	}

	// Collapse-armed drag canceled via CancelPress restores pre-drag width without collapsing.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(20, 150)
	tt.Frame()
	tt.CancelPress()
	tt.Frame()
	if widthA != 240 || collapses != 0 || len(commits) != 1 {
		t.Fatalf("collapse-armed cancel failed: widthA=%v collapses=%d commits=%v", widthA, collapses, commits)
	}

	// Source swap mid-drag restores old width pointer and delivers zero stale commits.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(275, 150)
	tt.Frame()
	target = &widthB
	tt.Frame()
	tt.Move(300, 150)
	tt.Release(300, 150)
	tt.Frame()
	if widthA != 240 || widthB != 240 || len(commits) != 1 {
		t.Fatalf("source swap rollback failed: widthA=%v widthB=%v commits=%v", widthA, widthB, commits)
	}

	// Hiding mid-drag restores widthB with zero commit.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(270, 150)
	tt.Frame()
	visible = false
	tt.Frame()
	tt.Release(270, 150)
	visible = true
	tt.Frame()
	if widthB != 240 || len(commits) != 1 {
		t.Fatalf("hide rollback failed: widthB=%v commits=%v", widthB, commits)
	}

	// Disabling mid-drag restores widthB with zero commit.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(270, 150)
	tt.Frame()
	disabled = true
	tt.Frame()
	tt.Release(270, 150)
	disabled = false
	tt.Frame()
	if widthB != 240 || len(commits) != 1 {
		t.Fatalf("disable rollback failed: widthB=%v commits=%v", widthB, commits)
	}

	// Unmounting mid-drag invokes Close() and restores widthB with zero commit.
	tt.Advance(time.Second)
	tt.Press(240, 150)
	tt.Move(270, 150)
	tt.Frame()
	mounted = false
	tt.Frame()
	tt.Release(270, 150)
	tt.Frame()
	if widthB != 240 || len(commits) != 1 {
		t.Fatalf("unmount rollback failed: widthB=%v commits=%v", widthB, commits)
	}
}
