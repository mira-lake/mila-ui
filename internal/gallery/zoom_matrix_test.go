package gallery

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGalleryTopBarZoomMatrixNoOverflow(t *testing.T) {
	viewports := []struct {
		w, h int
	}{
		{1440, 900},
		{1280, 800},
	}

	for _, vp := range viewports {
		for _, z := range theme.ZoomLevels() {
			pct := int(math.Round(float64(z * 100)))
			t.Run(fmt.Sprintf("%dx%d@%d%%", vp.w, vp.h, pct), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/Settings-03")
				s.setZoom(z)

				var observedZoom float32
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					s.View()
					ui.Effect(func() { observedZoom = c.Zoom() })
				}, float32(vp.w), float32(vp.h), ui.TesterOptions{
					Preferences: ui.Preferences{ReduceMotion: true},
				})
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()

				winW := float32(vp.w)
				contentW := float32(vp.w) / z
				if contentW >= browserNarrowWidth {
					search, ok := tt.AccessNamed("Search names or purposes")
					if !ok {
						t.Fatalf("missing sidebar directory filter input at contentW=%.1f", contentW)
					}
					if search.Bounds.W <= 0 || search.Bounds.H <= 0 || search.Bounds.X < 0 || search.Bounds.X+search.Bounds.W > winW+1 {
						t.Fatalf("sidebar directory filter overflowed window width %.1f: %+v", winW, search)
					}
				} else {
					dirBtn, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "shellDirectory"))
					if !ok || dirBtn.Bounds.W <= 0 || dirBtn.Bounds.X+dirBtn.Bounds.W > winW+1 {
						t.Fatalf("compact top-bar directory button invalid at contentW=%.1f: ok=%v node=%+v", contentW, ok, dirBtn)
					}
				}
				triggerName := galleryText("en", "shellSearchTrigger", map[string]any{"shortcut": browserPaletteShortcutLabel("en")})
				paletteBtn, ok := tt.AccessByRole(ui.RoleButton, triggerName)
				if !ok || paletteBtn.Bounds.W <= 0 || paletteBtn.Bounds.H <= 0 || paletteBtn.Bounds.X < 0 || paletteBtn.Bounds.X+paletteBtn.Bounds.W > winW+1 {
					t.Fatalf("top-bar search trigger invalid at contentW=%.1f: ok=%v node=%+v", contentW, ok, paletteBtn)
				}
				appBtn, ok := tt.AccessByRole(ui.RoleButton, "Appearance & Display")
				if !ok {
					t.Fatal("missing top-bar Appearance & Display button")
				}
				if appBtn.Bounds.W <= 0 || appBtn.Bounds.H <= 0 || appBtn.Bounds.X < 0 || appBtn.Bounds.X+appBtn.Bounds.W > winW+1 {
					t.Fatalf("top-bar Appearance button overflowed window width %.1f: %+v", winW, appBtn)
				}
				// Verify every control inside the top bar stays within the window without horizontal overflow.
				topBarLimit := browserToolbarHeight*z + 2
				for _, node := range tt.AccessAll() {
					if node.Bounds.W > 0 && node.Bounds.H > 0 && node.Bounds.Y+node.Bounds.H <= topBarLimit {
						if node.Bounds.X < -1 || node.Bounds.X+node.Bounds.W > winW+1 {
							t.Fatalf("top-bar node overflowed window width %.1f: %+v", winW, node)
						}
					}
				}

				zoomLabel := fmt.Sprintf("Zoom %d%% — click to reset to 100%%", pct)
				zoomBadge, hasBadge := tt.AccessByRole(ui.RoleButton, zoomLabel)
				if pct == 100 {
					if hasBadge {
						t.Fatalf("zoom badge must stay hidden at 100%%, got %+v", zoomBadge)
					}
				} else {
					if !hasBadge {
						t.Fatalf("expected zoom badge %q at %d%%", zoomLabel, pct)
					}
					if zoomBadge.Bounds.W <= 0 || zoomBadge.Bounds.H <= 0 || zoomBadge.Bounds.X+zoomBadge.Bounds.W > winW+1 {
						t.Fatalf("zoom badge overflowed window width %.1f: %+v", winW, zoomBadge)
					}
					// Clicking the zoom badge resets zoom back to 100%.
					tt.ClickAt(zoomBadge.Bounds.Center())
					tt.Frame()
					tt.Frame()
					if math.Abs(float64(observedZoom-1.0)) > 0.001 {
						t.Fatalf("clicking zoom badge did not reset zoom to 100%%: got %.2f", observedZoom)
					}
				}
			})
		}
	}
}

func TestGalleryNarrow320TopBarWithActiveZoomBadge(t *testing.T) {
	cases := []struct {
		name   string
		w, h   int
		zoom   float32
		locale string
	}{
		{"320dip-125pct-en", 400, 800, 1.25, "en"},
		{"320dip-125pct-zh", 400, 800, 1.25, "zh-Hans"},
		{"320dip-150pct-en", 480, 960, 1.50, "en"},
		{"320dip-150pct-zh", 480, 960, 1.50, "zh-Hans"},
		{"320px-125pct-en", 320, 640, 1.25, "en"},
		{"320px-125pct-zh", 320, 640, 1.25, "zh-Hans"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Settings-03")
			s.setZoom(tc.zoom)

			tt := newGalleryTester(t, s.View, float32(tc.w), float32(tc.h), ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			winW := float32(tc.w)
			pct := int(math.Round(float64(tc.zoom * 100)))
			zoomTip := galleryText(tc.locale, "shellZoomResetTooltip", map[string]any{"pct": pct})
			zoomBadge, ok := tt.AccessByRole(ui.RoleButton, zoomTip)
			if !ok || zoomBadge.Bounds.W <= 0 || zoomBadge.Bounds.H <= 0 || zoomBadge.Bounds.X < 0 || zoomBadge.Bounds.X+zoomBadge.Bounds.W > winW+1 {
				t.Fatalf("narrow top-bar zoom badge invalid at %s: ok=%v node=%+v", tc.name, ok, zoomBadge)
			}
			appBtn, ok := tt.AccessByRole(ui.RoleButton, galleryText(tc.locale, "shellAppearanceSettings"))
			if !ok || appBtn.Bounds.W <= 0 || appBtn.Bounds.H <= 0 || appBtn.Bounds.X < 0 || appBtn.Bounds.X+appBtn.Bounds.W > winW+1 {
				t.Fatalf("narrow top-bar Appearance button invalid at %s: ok=%v node=%+v", tc.name, ok, appBtn)
			}
			topBarLimit := browserToolbarHeight*tc.zoom + 2
			for _, node := range tt.AccessAll() {
				if node.Bounds.W > 0 && node.Bounds.H > 0 && node.Bounds.Y+node.Bounds.H <= topBarLimit {
					if node.Bounds.X < -1 || node.Bounds.X+node.Bounds.W > winW+1 {
						t.Fatalf("narrow top-bar node overflowed %.0f px window at %s: %+v", winW, tc.name, node)
					}
				}
			}
		})
	}
}

func TestShellLayoutPreservedAcrossZoomRoundTrip(t *testing.T) {
	navWidth := ui.NewSignal(float32(280))
	toolWidth := ui.NewSignal(float32(340))
	var zoom float32 = 1.0

	var observedZoom float32
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		theme.AdoptAppearance(app)
		c.SetZoom(zoom)
		ui.Effect(func() { observedZoom = c.Zoom() })
		galleryReduced(true, func() {
			split.ShellLayout(split.ShellLayoutOptions{
				NavigationWidth: navWidth,
				ToolWidth:       toolWidth,
			}, split.ShellLayoutSlots{
				NavigationRail: func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Text("R") })
				},
				Navigation: func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10)).Children(func() { ui.Text("Projects") })
				},
				Conversation: func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() { ui.Text("Conversation main") })
				},
				Tool: func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10)).Children(func() { ui.Text("Inspector") })
				},
				ToolSwitch: func() {
					ui.Text("Tools")
				},
			}).Key("shell").Style(style.Height(style.Fill))
		}, style.Width(style.Fill), style.Height(style.Fill))
	}, 1440, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	tt.SetLocale("en")
	tt.Frame()

	if navWidth.Peek() != 280 || toolWidth.Peek() != 340 {
		t.Fatalf("initial shell widths changed: nav=%.1f tool=%.1f", navWidth.Peek(), toolWidth.Peek())
	}
	tt.SetZoom(1.50)
	tt.Frame()
	tt.Frame()
	if math.Abs(float64(observedZoom-1.50)) > 0.001 {
		t.Fatalf("zoom = %.2f, want 1.50", observedZoom)
	}
	tt.SetZoom(1.0)
	tt.Frame()
	tt.Frame()
	if navWidth.Peek() != 280 || toolWidth.Peek() != 340 {
		t.Fatalf("ShellLayout widths drifted after 100%%->150%%->100%% zoom round trip: nav=%.1f tool=%.1f", navWidth.Peek(), toolWidth.Peek())
	}
}

func TestZoomedShortViewportPopoversDialogsAndHoverCardsStayInBounds(t *testing.T) {
	const (
		winW = 1280
		winH = 800
		zoom = float32(1.50)
	)
	boundW := float32(winW)
	boundH := float32(winH)

	// 1. Dialog with tall content fits cleanly inside 1280x800 @ 150% (853x533 DIP) viewport.
	t.Run("dialog", func(t *testing.T) {
		open := ui.NewSignal(true)
		dlgScroll := ui.NewScrollState()
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			theme.AdoptAppearance(app)
			c.SetZoom(zoom)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				ui.Text("Backdrop")
			})
			surface.Dialog(open, surface.DialogOptions{
				Title:       prop.Str("Zoomed dialog check"),
				Description: prop.Str("Confirms tall dialogs stay bounded at 150% zoom."),
			}, func() {
				for i := range 20 {
					ui.Textf("Detail row %d", i+1)
				}
			}, func() {
				button.Button("Confirm", button.Options{
					Style: button.Style{Variant: button.Primary},
				})
			}, dlgScroll)
		}, winW, winH, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		dlg, ok := tt.AccessByRole(ui.RoleDialog, "Zoomed dialog check")
		if !ok {
			t.Fatal("missing zoomed dialog")
		}
		if dlg.Bounds.W <= 0 || dlg.Bounds.H <= 0 || dlg.Bounds.X < 0 || dlg.Bounds.Y < 0 ||
			dlg.Bounds.X+dlg.Bounds.W > boundW+2 || dlg.Bounds.Y+dlg.Bounds.H > boundH+2 {
			t.Fatalf("zoomed dialog overflowed %.0fx%.0f window: %+v", boundW, boundH, dlg.Bounds)
		}
		confirm, ok := tt.AccessByRole(ui.RoleButton, "Confirm")
		if !ok || confirm.Bounds.Y+confirm.Bounds.H > boundH+2 {
			t.Fatalf("zoomed dialog footer button clipped: ok=%v node=%+v", ok, confirm)
		}
	})

	// 2. Picker popover opens within 1280x800 @ 150% (853x533 DIP) viewport even near the bottom edge.
	t.Run("picker-popover", func(t *testing.T) {
		val := ui.NewSignal("item-1")
		opts := make([]picker.SelectOption, 0, 12)
		for i := range 12 {
			opts = append(opts, picker.SelectOption{ID: fmt.Sprintf("item-%d", i+1), Label: fmt.Sprintf("Option %d", i+1)})
		}
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			theme.AdoptAppearance(app)
			c.SetZoom(zoom)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.End), style.Padding(20)).Children(func() {
				ui.Box().Style(style.Width(220)).Children(func() {
					picker.Select(val, opts, picker.SelectOptions{
						Label:      prop.Str("Bottom picker"),
						PopupWidth: 240,
					})
				})
			})
		}, winW, winH, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Toggle options")
		if !ok {
			btn, ok = tt.AccessNamed("Option 1")
		}
		if !ok {
			t.Fatal("missing bottom picker trigger")
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()
		// The platform tree represents a listbox as a selectable list.
		list, ok := tt.AccessByRole(ui.RoleList, "Bottom picker")
		if !ok || !list.Selectable || list.Offscreen {
			t.Fatalf("missing selectable picker list: %+v (texts=%v)", list, tt.Texts())
		}
		first, ok := tt.AccessByRole(ui.RoleListItem, "Option 1")
		if !ok || !first.Selectable || !first.Selected || !list.Bounds.Contains(first.Bounds.Center()) {
			t.Fatalf("selection missing from the visible popup: %+v", first)
		}
		if list.Bounds.W <= 0 || list.Bounds.H <= 0 || list.Bounds.Y < 0 || list.Bounds.Y+list.Bounds.H > boundH+2 ||
			list.Bounds.X < 0 || list.Bounds.X+list.Bounds.W > boundW+2 {
			t.Fatalf("zoomed picker popup overflowed %.0fx%.0f window: %+v", boundW, boundH, list.Bounds)
		}
	})

	// 3. HoverCard stays within bounds across dynamic 1.0 -> 1.50 zoom change.
	t.Run("hovercard-dynamic-zoom", func(t *testing.T) {
		curZoom := float32(1.0)
		tt := newGalleryTester(t, func() {
			c := ui.Current()
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			theme.AdoptAppearance(app)
			c.SetZoom(curZoom)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Justify(style.End), style.Align(style.End)).Children(func() {
				b := button.Button("Inspect node", button.Options{}).Key("hc-anchor")
				hovercard.HoverCard(b, hovercard.Options{
					ID:        "zoom-hc",
					OpenDelay: -1,
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{
						Title: prop.Str("Node metadata"),
						Body:  prop.Str("Remains inside the zoomed viewport when zoom changes dynamically."),
					})
				})
			})
		}, winW, winH, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Inspect node")
		if !ok {
			t.Fatal("missing HoverCard trigger")
		}
		tt.MoveTo(btn.Bounds.Center())
		tt.Frame()
		tt.SetZoom(zoom)
		tt.Frame()
		tt.Frame()
		// Re-hover the zoomed anchor position if zoom shifted window geometry.
		btn, ok = tt.AccessByRole(ui.RoleButton, "Inspect node")
		if !ok {
			t.Fatal("missing HoverCard trigger after dynamic zoom")
		}
		tt.MoveTo(btn.Bounds.Center())
		tt.Frame()

		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatal("HoverCard did not open after dynamic zoom")
		}
		if tip.Bounds.W <= 0 || tip.Bounds.H <= 0 || tip.Bounds.X < 0 || tip.Bounds.Y < 0 ||
			tip.Bounds.X+tip.Bounds.W > boundW+2 || tip.Bounds.Y+tip.Bounds.H > boundH+2 {
			t.Fatalf("HoverCard overflowed zoomed %.0fx%.0f window: %+v", boundW, boundH, tip.Bounds)
		}
	})
}

func TestExtremeTripleComboZoomRadiusReadingSizeOLEDHighContrast(t *testing.T) {
	pages := []struct {
		code string
		want string
	}{
		{"Settings-03", "Appearance & Display"},
		{"Markdown-01", "Markdown"},
		{"SpeechBubble-01", ""},
		{"ToolCall-01", ""},
	}

	const (
		winW = 1280
		winH = 800
		zoom = float32(1.50)
	)
	boundW := float32(winW)

	for _, tc := range pages {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			s.setZoom(zoom)
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
				Mode:         theme.AppearanceBlack,
				Radius:       theme.RadiusSoft,
				HighContrast: true,
				Typography: theme.TypographyOptions{
					ReadingSize: 18,
				},
			}))

			tt := newGalleryTester(t, s.View, winW, winH, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			if tc.want != "" && !tt.HasText(tc.want) {
				t.Fatalf("%s missing expected text %q under extreme combo", tc.code, tc.want)
			}
			nodes := tt.AccessAll()
			if len(nodes) == 0 {
				t.Fatalf("%s rendered zero accessible nodes under extreme combo", tc.code)
			}
			for _, n := range nodes {
				if n.Bounds.W < 0 || n.Bounds.H < 0 {
					t.Fatalf("%s produced negative bounds under extreme combo: %+v", tc.code, n)
				}
				if n.Role == ui.RoleButton && n.Bounds.W > 0 && n.Bounds.X+n.Bounds.W > boundW+2 {
					t.Fatalf("%s button clipped horizontally past %.0f px window: %+v", tc.code, boundW, n)
				}
			}
		})
	}
}
