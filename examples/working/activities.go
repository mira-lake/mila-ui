package workingexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

// Working03 demonstrates WorkingBar with the Codex sheen dot activity indicator.
//
//mila:example Working-03
func Working03() {
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityCodex})
}

// Working04 demonstrates WorkingBar with the Kimi moon phases activity indicator.
//
//mila:example Working-04
func Working04() {
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityKimi})
}

// Working05 demonstrates WorkingBar with the Claude starburst activity indicator.
//
//mila:example Working-05
func Working05() {
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityClaude})
}

// Working06 demonstrates WorkingBar with the Gemini color dots activity indicator.
//
//mila:example Working-06
func Working06() {
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityGemini})
}

// Working07 demonstrates WorkingBar with the Mila five-line raster mark activity indicator.
//
//mila:example Working-07
func Working07() {
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityRaster})
}

// Working08 demonstrates WorkingBar with the fluid orb activity indicator.
//
//mila:example Working-08
func Working08() {
	working.Bar(func() working.BarData {
		return working.BarData{
			OrbPhase:        working.OrbWorking,
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityOrb})
}

// Working09 demonstrates WorkingBar with the particle orb activity indicator.
//
//mila:example Working-09
func Working09() {
	working.Bar(func() working.BarData {
		return working.BarData{
			OrbPhase:        working.OrbWorking,
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityParticles})
}

// Working10 demonstrates WorkingBar with the particle ring activity indicator.
//
//mila:example Working-10
func Working10() {
	working.Bar(func() working.BarData {
		return working.BarData{
			OrbPhase:        working.OrbWorking,
			Visible:         true,
			Status:          "Working",
			Execution:       working.ExecutionWorking,
			Disconnected:    false,
			AnimateActivity: true,
		}
	}, working.BarOptions{Activity: working.ActivityParticleRing})
}

// ActivityIndicator01 demonstrates a standalone 144-DIP particle orb with status text.
//
//mila:example ActivityIndicator-01
func ActivityIndicator01() {
	tok := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(14), style.Padding(16, 0)).Children(func() {
		working.ParticleOrb(true, working.ParticleOrbOptions{
			Size:  144,
			Phase: func() working.WorkingOrbPhase { return working.OrbWorking },
		})
		ui.Text("Working").Style(
			style.FontSize(func() float32 { return tok.Get().Typography.Body }),
			style.FontWeight(500),
			style.TextColor(func() style.Color { return tok.Get().Text.Secondary }),
		).Role(ui.RoleStatus)
	})
}

// ActivityIndicator02 demonstrates a standalone 144-DIP particle ring with status text.
//
//mila:example ActivityIndicator-02
func ActivityIndicator02() {
	tok := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(14), style.Padding(16, 0)).Children(func() {
		working.ParticleRing(true, working.ParticleRingOptions{
			Size:  144,
			Phase: func() working.WorkingOrbPhase { return working.OrbWorking },
		})
		ui.Text("Working").Style(
			style.FontSize(func() float32 { return tok.Get().Typography.Body }),
			style.FontWeight(500),
			style.TextColor(func() style.Color { return tok.Get().Text.Secondary }),
		).Role(ui.RoleStatus)
	})
}
