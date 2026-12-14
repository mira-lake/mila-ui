package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	panelRevealID   = "panel-reveal"
	panelRevealPage = 811
)

type panelRevealDemo struct {
	Open        *ui.Signal[bool]
	Mode        *ui.Signal[string]
	Edge        *ui.Signal[string]
	Reduced     *ui.Signal[bool]
	Filter      *ui.Signal[string]
	Checkpoints *ui.Signal[int]
	code        exampleCodeCache
}

type panelRevealCodeKey struct {
	Mode, Edge string
	Reduced    bool
}

type panelRevealFamily struct {
	Forms, Modules, Previews [1]panelRevealDemo
}

func newPanelRevealFamily() panelRevealFamily {
	return panelRevealFamily{
		Forms:    [1]panelRevealDemo{newPanelRevealDemo(3)},
		Modules:  [1]panelRevealDemo{newPanelRevealDemo(3)},
		Previews: [1]panelRevealDemo{newPanelRevealDemo(0)},
	}
}

func newPanelRevealDemo(checkpoints int) panelRevealDemo {
	return panelRevealDemo{
		Open:        ui.NewSignal(true),
		Mode:        ui.NewSignal("push"),
		Edge:        ui.NewSignal("right"),
		Reduced:     ui.NewSignal(false),
		Filter:      ui.NewSignal(""),
		Checkpoints: ui.NewSignal(checkpoints),
	}
}

func panelRevealCopy(locale, key string) string {
	return galleryText(locale, "panelReveal"+key)
}

func panelRevealMode(value string) (motion.PanelRevealMode, string) {
	if value == "overlay" {
		return motion.PanelRevealOverlay, "PanelRevealOverlay"
	}
	return motion.PanelRevealPush, "PanelRevealPush"
}

func panelRevealEdge(value string) (motion.PanelRevealEdge, string) {
	switch value {
	case "left":
		return motion.PanelEdgeLeft, "PanelEdgeLeft"
	case "top":
		return motion.PanelEdgeTop, "PanelEdgeTop"
	case "bottom":
		return motion.PanelEdgeBottom, "PanelEdgeBottom"
	default:
		return motion.PanelEdgeRight, "PanelEdgeRight"
	}
}

func panelRevealToggleIcon(edge motion.PanelRevealEdge) *ui.SVG {
	switch edge {
	case motion.PanelEdgeLeft:
		return icons.PanelLeft()
	case motion.PanelEdgeTop:
		return icons.PanelTop()
	case motion.PanelEdgeBottom:
		return icons.PanelBottom()
	default:
		return icons.PanelRight()
	}
}

func panelRevealModeOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "push", Label: panelRevealCopy(locale, "ModePush")},
		{ID: "overlay", Label: panelRevealCopy(locale, "ModeOverlay")},
	}
}

func panelRevealEdgeOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "right", Label: panelRevealCopy(locale, "EdgeRight")},
		{ID: "left", Label: panelRevealCopy(locale, "EdgeLeft")},
		{ID: "top", Label: panelRevealCopy(locale, "EdgeTop")},
		{ID: "bottom", Label: panelRevealCopy(locale, "EdgeBottom")},
	}
}

func panelRevealSettings(d *panelRevealDemo) {
	locale := ui.Current().Locale()
	ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
		pageTransitionLabel(panelRevealCopy(locale, "Mode"), func() {
			segmented.Segmented(d.Mode, panelRevealModeOptions(locale), segmented.Options{
				Label: prop.Str(panelRevealCopy(locale, "Mode")),
				Size:  button.Small,
			})
		})
		pageTransitionLabel(panelRevealCopy(locale, "Edge"), func() {
			segmented.Segmented(d.Edge, panelRevealEdgeOptions(locale), segmented.Options{
				Label: prop.Str(panelRevealCopy(locale, "Edge")),
				Size:  button.Small,
			})
		})
		checkbox.Checkbox(d.Reduced, checkbox.Options{
			Label: prop.Str(panelRevealCopy(locale, "ReduceMotion")),
		})
	})
}

type panelRevealItem struct {
	name string
	meta string
}

var panelRevealItems = []panelRevealItem{
	{name: "ui/motion/panel.go", meta: "+312"},
	{name: "ui/split/workbench.go", meta: "+148"},
	{name: "ui/split/shell.go", meta: "+8"},
	{name: "tests/motion/panel_test.go", meta: "+290"},
	{name: "tests/split/workbench_reveal_test.go", meta: "+184"},
}

func panelRevealOverlayShadow(tok *theme.Tokens, edge motion.PanelRevealEdge) theme.ShadowSpec {
	col := tok.Shadow.Floating.Color
	if col.A == 0 {
		return theme.ShadowSpec{}
	}
	switch edge {
	case motion.PanelEdgeLeft:
		return theme.ShadowSpec{X: 6, Y: 0, Blur: 22, Spread: 0, Color: col}
	case motion.PanelEdgeTop:
		return theme.ShadowSpec{X: 0, Y: 6, Blur: 22, Spread: 0, Color: col}
	case motion.PanelEdgeBottom:
		return theme.ShadowSpec{X: 0, Y: -6, Blur: 22, Spread: 0, Color: col}
	default: // PanelEdgeRight
		return theme.ShadowSpec{X: -6, Y: 0, Blur: 22, Spread: 0, Color: col}
	}
}

func panelRevealSurface(tok *theme.Tokens, mode motion.PanelRevealMode, edge motion.PanelRevealEdge) style.Attr {
	if mode == motion.PanelRevealOverlay {
		border := tok.Border.Control
		if tok.Mode == theme.AppearanceBlack {
			border = tok.Border.Strong
		} else if tok.HighContrast {
			border = tok.Border.Base
		}

		return style.Of(style.Background(tok.Surface.Overlay), style.BorderColor(border), panelRevealOverlayShadow(tok, edge).Attr())
	}
	border := tok.Border.Subtle
	bg := tok.Surface.Raised
	switch tok.Mode {
	case theme.AppearanceBlack:
		border = tok.Border.Control
		bg = tok.Surface.Canvas
	case theme.AppearanceDark:
		bg = tok.Surface.Subtle
	}

	return style.Of(style.Background(bg), style.BorderColor(border))
}

func panelEdgeBorder(edge motion.PanelRevealEdge) style.Attr {
	switch edge {
	case motion.PanelEdgeLeft:

		return style.BorderWidth(0, 1, 0, 0)
	case motion.PanelEdgeTop:

		return style.BorderWidth(0, 0, 1, 0)
	case motion.PanelEdgeBottom:

		return style.BorderWidth(1, 0, 0, 0)
	default: // PanelEdgeRight

		return style.BorderWidth(0, 0, 0, 1)
	}
}

func renderPanelRevealInspector(d *panelRevealDemo, mode motion.PanelRevealMode, edge motion.PanelRevealEdge, horizontal bool) {
	locale := ui.Current().Locale()
	surface := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
	surface.Style(panelEdgeBorder(edge), theme.Style(func(tok *theme.Tokens) style.Attr { return panelRevealSurface(tok, mode, edge) }))
	surface.Children(func() {
		ui.Row().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Padding(8, 10), style.Gap(8), style.Align(style.Center), style.BorderColor(tok.Border.Hairline), style.BorderWidth(0, 0, 1, 0))
		})).Children(func() {
			ui.Text(panelRevealCopy(locale, "InspectorTitle")).
				Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				}))

			button.IconButton(panelRevealCopy(locale, "ClosePanel"), icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Style(style.Width(24), style.Height(24)).OnClick(func() {
				d.Open.Set(false)
			})
		})

		body := ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(10), style.Gap(8))
		body.Children(func() {
			input.Input(d.Filter, input.Options{
				Label:       func() string { return panelRevealCopy(locale, "FilterLabel") },
				Placeholder: func() string { return panelRevealCopy(locale, "FilterPlaceholder") },
				Size:        button.Small,
			})
			matched := readers.MemoFunc(func() []int {
				query := strings.ToLower(strings.TrimSpace(d.Filter.Get()))
				var items []int
				for i, it := range panelRevealItems {
					if strings.Contains(strings.ToLower(it.name), query) {
						items = append(items, i)
					}
				}
				return items
			}, slices.Equal[[]int])
			renderItem := func(it panelRevealItem) {
				row := ui.Row().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.Width(style.Fill), style.MinWidth(0), style.Padding(5, 8), style.Gap(8), style.Radius(tok.Radius.Control), style.Align(style.Center), style.Background(tok.Surface.Canvas))
				}))
				row.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					if tok.Mode == theme.AppearanceBlack {
						return style.Of(style.BorderWidth(1), style.BorderColor(tok.Border.Hairline))
					}
					return style.BorderWidth(0)
				}))
				row.Children(func() {
					ui.Icon(icons.FileCode()).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(tok.Text.Muted))
					})).AccessHidden(true)
					ui.Text(it.name).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Primary), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
					}))
					ui.Text(it.meta).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Status.Success.Text), style.NoShrink(true))
					}))
				})
			}
			list, gap := ui.Column, 4
			if !horizontal {
				list, gap = ui.Row, 6
			}
			list().Style(style.Width(style.Fill), style.Wrap(!horizontal), style.Gap(gap)).Children(func() {
				ui.For(matched.Get, intKey, func(i int) {
					it := panelRevealItems[i]
					if horizontal {
						renderItem(it)
						return
					}
					ui.Box().Style(style.Width(190), style.MaxWidth(style.Percent(100))).Children(func() { renderItem(it) })
				})
			})
			ui.Show(func() bool { return len(matched.Get()) == 0 }, func() {
				ui.Text(panelRevealCopy(locale, "FilterEmpty")).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.Padding(4, 2))
				}))
			})
		})
	})
}

func renderPanelRevealMain(d *panelRevealDemo, mode motion.PanelRevealMode) {
	locale := ui.Current().Locale()

	ui.Column().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		return style.Of(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Padding(18), style.Gap(12), style.Background(tok.Surface.Canvas))
	})).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text(panelRevealCopy(locale, "WorkspaceTitle")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Section), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…"))
					}))
				hintKey := "WorkspaceHintPush"
				if mode == motion.PanelRevealOverlay {
					hintKey = "WorkspaceHintOverlay"
				}

				ui.Text(panelRevealCopy(locale, hintKey)).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.LineHeight(1.45))
					}))
			})
		})

		card := ui.Column().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Padding(12, 14), style.Gap(8), style.Radius(tok.Radius.Card), style.Background(tok.Surface.Subtle), style.BorderWidth(1), style.BorderColor(tok.Border.Hairline))
		}))
		card.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(panelRevealCopy(locale, "CardTitle")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					}))

				pill := ui.Row().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.Padding(2, 8), style.Radius(theme.RadiusPill), style.Background(tok.Status.Info.Surface))
				}))
				pill.Children(func() {
					ui.Textf("%s %d", panelRevealCopy(locale, "CheckpointCount"), d.Checkpoints).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(500), style.TextColor(tok.Status.Info.Text))
						}))
				})
			})

			ui.Text(panelRevealCopy(locale, "CardBody")).
				Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary), style.LineHeight(1.5))
				}))
			ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
				button.Button(panelRevealCopy(locale, "CheckpointAction"), button.Options{
					Style: button.Style{
						Variant: button.Neutral,
						Size:    button.Small,
					},
				}).OnClick(func() {
					d.Checkpoints.Set(d.Checkpoints.Peek() + 1)
				})

				ui.Text(panelRevealCopy(locale, "RetainNote")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
					}))
			})
		})
	})
}

func renderPanelReveal(d *panelRevealDemo) {
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		panelRevealSettings(d)

		ui.Column().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Height(396), style.MinWidth(0), style.BorderWidth(1), style.BorderColor(tok.Border.Base), style.Radius(tok.Radius.Panel), style.Overflow(style.Clip), style.Background(tok.Surface.Canvas))
		})).Children(func() {
			// Workbench header bar with persistent toggle button.
			ui.Row().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Width(style.Fill), style.Height(42), style.NoShrink(true), style.Padding(0, 12), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderColor(tok.Border.Hairline), style.Background(tok.Surface.Canvas), style.BorderWidth(0, 0, 1, 0))
			})).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinWidth(0)).Children(func() {
					ui.Text(panelRevealCopy(locale, "HeaderTitle")).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Label), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.SingleLine(true))
						}))
					badgeText := func() string {
						if d.Mode.Get() == "overlay" {
							return panelRevealCopy(locale, "ModeOverlay")
						}
						return panelRevealCopy(locale, "ModePush")
					}
					ui.Row().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.Padding(2, 7), style.Radius(theme.RadiusPill), style.Background(tok.Surface.Inset))
					})).Children(func() {
						ui.Text(badgeText).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
						}))
					})
				})

				button.Button(panelRevealCopy(locale, "TogglePanel"), button.Options{
					Icon: func() *ui.SVG {
						edge, _ := panelRevealEdge(d.Edge.Get())
						return panelRevealToggleIcon(edge)
					},
					Style: button.Style{IconOnly: true, Variant: button.Quiet, Size: button.Small},
				}).Style(panelToggleStyle(d.Open)).OnClick(toggleFlag(d.Open))
			})
			// Stage body: push uses flex flow with zero gap; overlay keeps main untouched.
			stage := ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
			stage.Children(func() {
				galleryWithReduced(d.Reduced, func() {
					ui.DynamicOn(func() [2]string { return [2]string{d.Mode.Get(), d.Edge.Get()} }, func(layout [2]string) {
						mode, _ := panelRevealMode(layout[0])
						edge, _ := panelRevealEdge(layout[1])
						renderPanelLayout(d, mode, edge)
					})
				}, style.Width(style.Fill), style.Height(style.Fill))
			})
		})
	})
}

func panelToggleStyle(open *ui.Signal[bool]) style.Attr {
	return theme.Style(func(tok *theme.Tokens) style.Attr {
		if open.Get() {
			return style.Of(style.Background(tok.Selection.Surface), style.TextColor(tok.Selection.Text))
		}
		return style.Of()
	})
}

func renderPanelLayout(d *panelRevealDemo, mode motion.PanelRevealMode, edge motion.PanelRevealEdge) {
	horizontal := edge == motion.PanelEdgeLeft || edge == motion.PanelEdgeRight
	size := float32(248)
	if !horizontal {
		size = 152
	}
	reveal := func() {
		motion.PanelReveal(d.Open, motion.PanelRevealOptions{Mode: mode, Edge: edge, Size: size}, func() {
			renderPanelRevealInspector(d, mode, edge, horizontal)
		})
	}
	main := func() { renderPanelRevealMain(d, mode) }
	if mode == motion.PanelRevealOverlay {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(main)
		reveal()
		return
	}
	container := ui.Column
	if horizontal {
		container = ui.Row
	}
	flow := container().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch))
	if horizontal {
		flow.Direction(ui.LeftToRight)
	}
	flow.Children(func() {
		leading := edge == motion.PanelEdgeLeft || edge == motion.PanelEdgeTop
		if leading {
			reveal()
		}
		ui.Box().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(main)
		if !leading {
			reveal()
		}
	})
}

func renderPanelRevealPreview(d *panelRevealDemo) {
	locale := ui.Current().Locale()

	ui.Column().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		return style.Of(style.Width(style.Fill), style.Height(112), style.MinWidth(0), style.BorderWidth(1), style.BorderColor(tok.Border.Base), style.Radius(tok.Radius.Card), style.Overflow(style.Clip), style.Background(tok.Surface.Canvas))
	})).Children(func() {
		ui.Row().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Height(30), style.NoShrink(true), style.Padding(0, 8), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderColor(tok.Border.Hairline), style.BorderWidth(0, 0, 1, 0))
		})).Children(func() {
			ui.Text(panelRevealCopy(locale, "HeaderTitle")).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(600))
			}))

			btn := button.IconButton(panelRevealCopy(locale, "TogglePanel"), icons.PanelRight(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Style(style.Width(22), style.Height(22), panelToggleStyle(d.Open))
			btn.OnClick(func() {
				d.Open.Set(!d.Open.Peek())
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Gap(0), style.Align(style.Stretch)).Direction(ui.LeftToRight).Children(func() {
			ui.Column().Key("preview-main").Style(style.Grow(1), style.MinWidth(0), style.Padding(8, 10), style.Gap(4)).Children(func() {
				ui.Text(panelRevealCopy(locale, "WorkspaceTitle")).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"))
				}))

				ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.Width(style.Fill), style.Height(6), style.Radius(3), style.Background(tok.Surface.Inset))
				}))

				ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.Width(style.Percent(70)), style.Height(6), style.Radius(3), style.Background(tok.Surface.Inset))
				}))
			})

			motion.PanelReveal(d.Open, motion.PanelRevealOptions{
				Mode: motion.PanelRevealPush,
				Edge: motion.PanelEdgeRight,
				Size: 88,
			}, func() {
				ui.Column().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8), style.Gap(4), style.Background(tok.Surface.Subtle), style.BorderColor(tok.Border.Hairline), style.BorderWidth(0, 0, 0, 1))
				})).Children(func() {
					ui.Text(panelRevealCopy(locale, "InspectorTitle")).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(600), style.SingleLine(true))
					}))

					ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.Width(style.Fill), style.Height(5), style.Radius(2.5), style.Background(tok.Border.Subtle))
					}))

					ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.Width(style.Percent(75)), style.Height(5), style.Radius(2.5), style.Background(tok.Border.Subtle))
					}))
				})
			})
		})
	})
}

func panelRevealCode(d *panelRevealDemo) string {
	key := panelRevealCodeKey{Mode: d.Mode.Get(), Edge: d.Edge.Get(), Reduced: d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		mode, modeName := panelRevealMode(key.Mode)
		edge, edgeName := panelRevealEdge(key.Edge)
		size := 248
		if edge == motion.PanelEdgeTop || edge == motion.PanelEdgeBottom {
			size = 152
		}

		var reveal strings.Builder

		reveal.WriteString("    motion.PanelReveal(model.Open, motion.PanelRevealOptions{\n")
		fmt.Fprintf(&reveal, "        Mode: motion.%s,\n", modeName)
		fmt.Fprintf(&reveal, "        Edge: motion.%s,\n", edgeName)
		fmt.Fprintf(&reveal, "        Size: %d,\n", size)
		reveal.WriteString("    }, func() {\n")
		reveal.WriteString("        inspectorPanel()\n")
		reveal.WriteString("    })\n")
		revealBlock := reveal.String()

		var body strings.Builder
		if mode == motion.PanelRevealOverlay {
			body.WriteString("ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {\n")
			body.WriteString("    mainWorkspace()\n")
			body.WriteString(revealBlock)
			body.WriteString("})")
		} else {
			mainSlot := "    ui.Box().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() { mainWorkspace() })\n"
			if edge == motion.PanelEdgeTop || edge == motion.PanelEdgeBottom {
				body.WriteString("ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch)).Children(func() {\n")
			} else {
				body.WriteString("ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch)).Direction(ui.LeftToRight).Children(func() {\n")
			}
			if edge == motion.PanelEdgeLeft || edge == motion.PanelEdgeTop {
				body.WriteString(revealBlock)
				body.WriteString(mainSlot)
			} else {
				body.WriteString(mainSlot)
				body.WriteString(revealBlock)
			}
			body.WriteString("})")
		}

		var b strings.Builder
		b.WriteString("// Store model.Open as a *ui.Signal[bool] to keep the inspector mounted while closed.\n")
		if key.Reduced {
			b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
			for _, line := range strings.Split(body.String(), "\n") {
				b.WriteString("    " + line + "\n")
			}
			b.WriteString("})")
		} else {
			b.WriteString(body.String())
		}
		return b.String()
	})
}

func (s *State) panelRevealSections() documentDetail {
	d := &s.PanelReveals.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.PanelReveals.Modules[0]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: panelRevealCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderPanelReveal(d)
			},
		}},
		BuildCode: func() string { return panelRevealCode(d) },
	}
}

func panelRevealCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_panel_reveal_name")
	return CatalogEntry{
		Index:            panelRevealPage,
		ID:               panelRevealID,
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", "catalog_panel_reveal_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "面板滑出揭示",
		Category:         "布局与容器",
		Topic:            "panel-reveal", Guide: "panel-reveal",
		sourceFile:  "panel_reveal.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.panelRevealSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.panelRevealSections(), d.ContentWidth)
		},
	}
}
