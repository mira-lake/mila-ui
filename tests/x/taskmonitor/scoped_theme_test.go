package taskmonitor_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestTaskMonitorRespectsScopedThemeInCustomPaint(t *testing.T) {
	base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	custom := base
	custom.Border.Subtle = s.Hex("#E020B0")
	custom.Surface.Hover = s.Hex("#10B8D8")
	tokensSig := ui.NewSignal(&custom)

	var state taskmonitor.State
	state.SetExpanded(true)
	tasks := []taskmonitor.Task{{
		ID:      "job-1",
		Title:   "Compile assets",
		Status:  taskmonitor.TaskRunning,
		Elapsed: "12s",
	}}
	h := testkit.New(t, func() {
		theme.WithTokens(tokensSig, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
				taskmonitor.Panel(&state, tasks, taskmonitor.Options{
					Title:  prop.Str("Background jobs"),
					OnOpen: func(string) {},
				})
			})
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Advance(time.Second)

	header, ok := tt.Find("Background jobs")
	if !ok {
		t.Fatal("missing panel header text")
	}
	rowRect, ok := tt.Find("Compile assets")
	if !ok {
		t.Fatal("missing task row text")
	}

	// 1) Top 1px divider of expanded inner panel must paint with scoped Border.Subtle (#E020B0).
	img := tt.Image()
	foundDivider := false
	divX := int(header.X + header.W/2)
	for y := int(header.Y + header.H); y < int(rowRect.Y); y++ {
		px := img.RGBAAt(divX, y)
		if px.R > 180 && px.B > 130 && px.G < 80 {
			foundDivider = true
			break
		}
	}
	if !foundDivider {
		t.Fatal("expanded inner top divider ignored scoped Border.Subtle token")
	}

	// 2) Hovered row action fade must paint with scoped Surface.Hover (#10B8D8).
	tt.MoveTo(ui.Point{X: rowRect.X + 16, Y: rowRect.Y + rowRect.H/2})
	tt.Frame()
	img = tt.Image()
	foundFade := false
	rowMidY := int(rowRect.Y + rowRect.H/2)
	for x := int(rowRect.X + rowRect.W); x < 470; x++ {
		px := img.RGBAAt(x, rowMidY)
		if px.B > 180 && px.G > 140 && px.R < 60 {
			foundFade = true
			break
		}
	}
	if !foundFade {
		t.Fatal("hovered row action fade ignored scoped Surface.Hover token")
	}
}
