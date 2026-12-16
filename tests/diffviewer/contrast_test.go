package diffviewer_test

import (
	"fmt"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func allPresetAppearances() []theme.AppearanceOptions {
	appearances := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			appearances = append(appearances, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return appearances
}

func TestDiffViewerGutterAndOpenStatisticsContrast(t *testing.T) {
	for _, opts := range allPresetAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			d := editor.DiffState{
				Old:    editor.NewBuffer("package example\nvar total = 10\n"),
				New:    editor.NewBuffer("package example\nvar total = 155\n"),
				Layout: editor.DiffSplit,
			}
			h := testkit.New(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{HideHeader: true, HideStatus: true, Height: 96})
			}, testkit.WithSize(440, 110), testkit.WithAppearanceOptions(opts))
			img := h.Image()
			for _, entry := range []struct {
				x   int
				ink st.Color
			}{{8, d.Theme.Deleted}, {228, d.Theme.Added}} {
				p := img.RGBAAt(entry.x, 30)
				bg := st.RGB(p.R, p.G, p.B)
				if ratio := theme.ContrastRatio(entry.ink, bg); ratio < theme.ContrastNormalText {
					t.Errorf("diff gutter ink %v on %v has contrast %.4f", entry.ink, bg, ratio)
				}
			}
			for _, host := range []st.Color{tok.Surface.Canvas, tok.Surface.Base, theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)} {
				stats := diffviewer.DiffCounts{Added: 888, Deleted: 444, Status: diffviewer.StatsPartial}
				snapshot := ui.NewSignal(stats)
				sh := testkit.New(t, func() {
					ui.Column().Style(st.Size(st.Fill)).Style(st.Background(host)).Style(st.Padding(14)).Children(func() {
						diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsCompact})
					})
				}, testkit.WithSize(300, 150), testkit.WithAppearanceOptions(opts))
				sh.SetLocale("en")
				sh.SetScale(3)
				if err := sh.Click("Changes"); err != nil {
					t.Fatal(err)
				}
				r, ok := sh.AccessByRole(ui.RoleButton, "Changes")
				if !ok || !r.Expanded {
					t.Fatal("statistics did not open")
				}
				p := sh.Image().RGBAAt(int(3*(r.Bounds.X+2)), int(3*(r.Bounds.Y+r.Bounds.H/2)))
				bg := testkit.ColorFromStyle(st.RGB(p.R, p.G, p.B))
				contrastOpts := testkit.TextContrastOptions{InsetPx: 1}
				for _, label := range []string{"≥", "+888", "−444"} {
					sh.AssertTextContrastWith(label, bg, contrastOpts)
				}
				stats.Added = 0
				snapshot.Set(stats)
				sh.Frame()
				sh.AssertTextContrastWith("+0", bg, contrastOpts)
			}
		})
	}
}
