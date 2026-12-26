package composer_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestPreviewPanelAppearanceFollowsWindow(t *testing.T) {
	for _, tc := range []struct {
		name, marker string
		role         ui.AccessRole
		open         func(*testing.T, *testkit.Harness)
	}{
		{"draft slots", "Draft box", ui.RoleStatus, func(t *testing.T, tt *testkit.Harness) {
			click(t, tt, "Message composer")
			tt.Key(ui.Alt, ui.KeyDown)
		}},
		{"queue turn", "queued.pdf", ui.RoleTooltip, func(t *testing.T, tt *testkit.Harness) {
			r := queuePillBounds(t, tt, "#1 queued")
			tt.MoveTo(ui.Point{X: r.X + 12, Y: r.Y + r.H/2})
			tt.Advance(200 * time.Millisecond)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			state.Text = "draft"
			state.EnqueueBlock("queued", nil, []composer.QueuedAttachment{{Kind: "file", Name: "queued.pdf"}})
			host := theme.Theme(false)
			tint := s.RGB(38, 154, 103)
			app := ui.NewSignal(&theme.Appearance{Theme: host, Overlay: tint})
			tt := testkit.NewDeferred(t, func() {
				// Only adopt appearances bound to this window. A detached or
				// foreign source leaves its native surface colors in effect.
				native := theme.TokensFor(host)
				theme.AdoptTokens(ui.NewMemo(func() *theme.Tokens {
					a := app.Get()
					if a.Theme == host {
						return a.TokensPtr()
					}
					return &native
				}))
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
					composer.Composer(&state, composer.Options{
						Orchestration: composer.OrchestrationOptions{Enabled: true},
					})
				})
			}, 700, 540, testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tc.open(t, tt)
			for _, sample := range []struct {
				name  string
				theme *ui.Theme
				want  s.Color
			}{
				{"matched", host, tint},
				{"unbound", nil, theme.TokensFor(host).Surface.Overlay},
				{"foreign", theme.Theme(false), theme.TokensFor(host).Surface.Overlay},
			} {
				app.Set(&theme.Appearance{Theme: sample.theme, Overlay: tint})
				tt.SettleFrames(2)
				r := previewContaining(t, tt, tc.role, tc.marker)
				got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+5))
				if !testkit.ColorNear(got, sample.want) {
					t.Errorf("%s: panel pixel = %v, want %v", sample.name, got, sample.want)
				}
			}
		})
	}
}

func previewContaining(t *testing.T, tt *testkit.Harness, role ui.AccessRole, marker string) ui.Rect {
	t.Helper()
	label, ok := tt.Find(marker)
	if ok {
		for _, node := range tt.AccessAll() {
			if node.Role == role && !node.Offscreen && node.Bounds.Contains(ui.Point{X: label.X + label.W/2, Y: label.Y + label.H/2}) {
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
			font := ui.NewSignal(host)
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
			tt := testkit.NewDeferred(t, func() {
				c := ui.Current()
				ui.Watch(font.Get, func(v, _ *ui.Theme) { c.SetTheme(v) })
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).Children(func() {
					composer.Composer(&state, composer.Options{
						Completion: composer.CompletionOptions{Items: itemsVal([]composer.CompletionItem{item})},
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
			next := *host
			next.Font = "monospace"
			font.Set(&next)
			tt.Frame()
			if !stacked() {
				t.Fatal("font switch reused the narrower inline measurements")
			}
		})
	}
}
