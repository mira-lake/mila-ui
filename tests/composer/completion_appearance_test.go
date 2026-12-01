package composer_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPreviewPanelAppearanceFollowsWindow(t *testing.T) {
	for _, tc := range []struct {
		name, marker string
		role         ui.Role
		open         func(*testing.T, *ui.Tester)
	}{
		{"draft slots", "Draft box", ui.RoleStatus, func(t *testing.T, tt *ui.Tester) {
			click(t, tt, "Message composer")
			tt.Key(ui.Alt, ui.KeyDown)
		}},
		{"queue turn", "queued.pdf", ui.RoleTooltip, func(t *testing.T, tt *ui.Tester) {
			r := queuePillBounds(t, tt, "#1 queued")
			tt.Move(r.X+12, r.Y+r.H/2)
			tt.Advance(200 * time.Millisecond)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			state.Text = "draft"
			state.EnqueueBlock("queued", nil, []composer.QueuedAttachment{{Kind: "file", Name: "queued.pdf"}})
			host := theme.Theme(false)
			tint := ui.RGB(38, 154, 103)
			app := &theme.Appearance{Theme: host, Overlay: tint}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				c.SetTheme(host)
				ui.Column(c).Fill().Justify(ui.End).Padding(16).Children(func() {
					composer.Composer(c, &state, composer.Options{
						ReduceMotion:  true,
						Orchestration: composer.OrchestrationOptions{Enabled: true},
					})
				})
			}, 700, 540)
			tt.SetLocale("en")
			tt.Frame()
			tc.open(t, tt)
			for _, sample := range []struct {
				name  string
				theme *ui.Theme
				want  ui.Color
			}{
				{"matched", host, tint},
				{"unbound", nil, theme.TokensFor(host).Surface.Overlay},
				{"foreign", theme.Theme(false), theme.TokensFor(host).Surface.Overlay},
			} {
				app.Theme = sample.theme
				tt.Frame()
				r := previewContaining(t, tt, tc.role, tc.marker)
				got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+5))
				if !composerColorNear(got, sample.want) {
					t.Errorf("%s: panel pixel = %v, want %v", sample.name, got, sample.want)
				}
			}
		})
	}
}

func previewContaining(t *testing.T, tt *ui.Tester, role ui.Role, marker string) ui.Rect {
	t.Helper()
	label, ok := tt.Find(marker)
	if ok {
		for _, node := range tt.AccessAll() {
			if node.Role == role && !node.Offscreen && node.Bounds.Contains(label.X+label.W/2, label.Y+label.H/2) {
				return node.Bounds
			}
		}
	}
	t.Fatalf("missing visible preview containing %q", marker)
	return ui.Rect{}
}

func TestCompletionVariantMeasurementFollowsWindowFont(t *testing.T) {
	for _, mode := range []string{"matched", "overlay only", "foreign"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			host := theme.Theme(false)
			host.Font = "sans-serif"
			app := &theme.Appearance{Theme: host}
			switch mode {
			case "overlay only":
				app.Theme = nil
			case "foreign":
				app.Theme = theme.Theme(false)
				app.Theme.Font = "serif"
			}
			item := composer.CompletionItem{ID: "mode", Label: "Mode", Trigger: composer.TriggerEntity,
				Variants: []string{strings.Repeat("i", 22), strings.Repeat("l", 22)}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(host)
				ui.Column(c).Fill().Justify(ui.End).Children(func() {
					composer.Composer(c, &state, composer.Options{
						Completion: composer.CompletionOptions{Items: []composer.CompletionItem{item}},
					})
				})
			}, 448, 560)
			tt.SetLocale("en")
			click(t, tt, "Message composer")
			tt.Type("#")
			stacked := func() bool {
				t.Helper()
				row, ok := tt.Find("Mode")
				variant, found := tt.Find(item.Variants[0])
				if !ok || !found {
					t.Fatal("missing completion or variant")
				}
				return variant.Y >= row.Y+row.H-1
			}
			if stacked() {
				t.Fatal("proportional variants should fit inline")
			}
			host.Font = "monospace"
			tt.Frame()
			if !stacked() {
				t.Fatal("font switch reused the narrower inline measurements")
			}
		})
	}
}
