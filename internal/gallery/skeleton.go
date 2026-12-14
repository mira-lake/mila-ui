package gallery

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var skeletonIDs = []string{"skeleton-paragraph", "skeleton-shapes", "skeleton-shimmer", "skeleton-list", "skeleton-card", "skeleton-table", "skeleton-article", "skeleton-replacement"}

func skeletonIndex(id string) int            { return slices.Index(skeletonIDs, id) }
func skeletonCopy(locale, key string) string { return galleryText(locale, "skeleton"+key) }

func skeletonCatalogCopy(locale string, index int, field string) string {
	return galleryText(locale, "catalog_"+strings.ReplaceAll(skeletonIDs[index], "-", "_")+"_"+field)
}

type skeletonCodeKey struct {
	Index           int
	Locale          string
	Animation       skeleton.Animation
	Reduced, Loaded bool
}

type skeletonDemo struct {
	// The host may specify the initial style before a demo is mounted.
	Style           skeleton.Style
	Reduced         bool
	animation       *ui.Signal[uint8]
	reduced, loaded *ui.Signal[bool]
	code            exampleCodeCache
}

func (d *skeletonDemo) init() {
	if d.animation == nil {
		d.animation = ui.NewSignal(uint8(d.Style.Animation))
		d.reduced = ui.NewSignal(d.Reduced)
		d.loaded = ui.NewSignal(false)
	}
}

type skeletonFamily struct{ Forms, Modules [8]skeletonDemo }

func newSkeletonFamily() skeletonFamily {
	var f skeletonFamily
	for _, forms := range []*[8]skeletonDemo{&f.Forms, &f.Modules} {
		forms[1].Style.Animation = skeleton.Static
		forms[2].Style.Animation = skeleton.Shimmer
	}
	return f
}

func skeletonHeading(style skeleton.Style, width, height float32) {
	skeleton.Block(skeleton.BlockOptions{Style: style, Height: height, Radius: 4}).Style(s.Width(s.Percent(width)))
}

func skeletonTextRows(style skeleton.Style, rows int) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(20)).Children(func() {
		for row := range rows {
			ui.Row().Key(row).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Center)).Children(func() {
				skeleton.Circle(40, style)
				ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
					skeletonHeading(style, 38, 12)
					skeletonHeading(style, 82-float32(row)*6, 12)
				})
			})
		}
	})
}

func skeletonTable(style skeleton.Style, rows int) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
		for row := range rows + 1 {
			ui.Row().Key(row).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(40), s.Align(s.Center), s.Gap(20)).Children(func() {
				for col, weight := range []float32{3, 2, 1} {
					ui.Column().Key(col).Style(s.Width(0), s.Grow(weight), s.MinWidth(0)).Children(func() {
						skeletonHeading(style, 80-float32((row+col)%3)*12, 12)
					})
				}
			})
			if row == 0 {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(.5)))
			}
		}
	})
}

func skeletonComposition(index int, style skeleton.Style, compact bool) {
	lines, rows, imageHeight := 4, 3, float32(120)
	if compact {
		lines, rows, imageHeight = 2, 2, 40
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
		switch index {
		case 0, 2:
			skeletonHeading(style, 44, 18)
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: style, Lines: lines})
		case 1:
			ui.Row().Style(s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
				skeleton.Circle(48, style)
				skeleton.Block(skeleton.BlockOptions{Style: style, Width: 84, Height: 40, Radius: 6})
				skeleton.Block(skeleton.BlockOptions{Style: style, Width: 40, Height: 40})
			})
			skeleton.Block(skeleton.BlockOptions{Style: style, Height: 64, Radius: 6})
		case 3:
			skeletonTextRows(style, rows)
		case 4:
			ui.Column().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Padding(16), s.Gap(16), s.Radius(tok.Radius.Panel), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.6)))
			})).Children(func() {
				skeleton.Block(skeleton.BlockOptions{Style: style, Height: imageHeight, Radius: 6})
				skeletonHeading(style, 60, 18)
				skeleton.Paragraph(skeleton.ParagraphOptions{Style: style, Lines: lines - 1})
			})
		case 5:
			skeletonTable(style, rows)
		case 6:
			titleHeight, metaHeight, bodyLines := float32(26), float32(10), lines+1
			if compact {
				titleHeight, metaHeight, bodyLines = 18, 8, 2
			}
			skeletonHeading(style, 72, titleHeight)
			skeletonHeading(style, 28, metaHeight)
			skeleton.Block(skeleton.BlockOptions{Style: style, Height: imageHeight, Radius: 6})
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: style, Lines: bodyLines})
		case 7:
			ui.Row().Style(s.Width(s.Fill), s.Height(84), s.Align(s.Center), s.Gap(12)).Children(func() {
				skeleton.Circle(40, style)
				ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
					skeletonHeading(style, 44, 16)
					skeletonHeading(style, 82, 14)
				})
			})
		}
	})
}

func skeletonLoaded() {
	locale := ui.Current().Locale()
	ui.Row().Style(s.Width(s.Fill), s.Height(84), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(20), s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("Q").Style(s.FontWeight(600)) })
		ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
			ui.Text(skeletonCopy(locale, "ContentTitle")).Style(s.FontSize(16), s.FontWeight(600))
			ui.Text(skeletonCopy(locale, "ContentBody")).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func renderSkeleton(index int, d *skeletonDemo, compact bool) {
	label := skeletonCopy(ui.Current().Locale(), "Loading")
	if compact {
		skeleton.Group(label, func() { skeletonComposition(index, skeleton.Style{Animation: skeleton.Static}, true) })
		return
	}
	d.init()
	loading := func() {
		galleryWithReduced(d.reduced, func() {
			ui.DynamicOn(d.animation.Get, func(anim uint8) {
				style := skeleton.Style{Animation: skeleton.Animation(anim)}
				skeleton.Group(label, func() { skeletonComposition(index, style, false) })
			})
		}, s.Width(s.Fill))
	}
	if index == 7 {
		ui.Show(d.loaded, skeletonLoaded, loading)
	} else {
		loading()
	}
}

func (d *skeletonDemo) source(index int, locale string) string {
	d.init()
	key := skeletonCodeKey{index, locale, skeleton.Animation(d.animation.Get()), d.reduced.Get(), d.loaded.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		animation := []string{"skeleton.Pulse", "skeleton.Static", "skeleton.Shimmer"}[key.Animation]
		var b strings.Builder
		fmt.Fprintf(&b, "style := skeleton.Style{Animation: %s}\n", animation)
		if index == 7 {
			fmt.Fprintf(&b, "// The host supplies loaded after accepting its request result.\nloaded := ui.NewSignal(%t)\nui.Show(loaded, func() {\n", key.Loaded)
			fmt.Fprintf(&b, `    ui.Row().Style(s.Width(s.Fill), s.Height(84), s.Align(s.Center), s.Gap(12)).Children(func() {
        ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(20), s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("Q").Style(s.FontWeight(600)) })
        ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
            ui.Text(%q).Style(s.FontSize(16), s.FontWeight(600))
            ui.Text(%q).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
        })
    })
}, func() {
`, skeletonCopy(locale, "ContentTitle"), skeletonCopy(locale, "ContentBody"))
		}
		indent := ""
		if index == 7 {
			indent = "    "
		}
		fmt.Fprintf(&b, "%stheme.WithReducedMotion(ui.NewSignal(%t), func() {\n", indent, key.Reduced)
		fmt.Fprintf(&b, "%s    skeleton.Group(%q, func() {\n%s        ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {\n", indent, skeletonCopy(locale, "Loading"), indent)
		for _, line := range strings.Split(strings.TrimSuffix(skeletonLayoutSource(index), "\n"), "\n") {
			fmt.Fprintln(&b, indent+"            "+line)
		}
		b.WriteString(indent + "        })\n" + indent + "    })\n" + indent + "}).Style(s.Width(s.Fill))")
		if index == 7 {
			b.WriteString("\n})")
		}
		return b.String()
	})
}

func skeletonLayoutSource(index int) string {
	heading := func(width, height int) string {
		return fmt.Sprintf("skeleton.Block(skeleton.BlockOptions{Style: style, Height: %d, Radius: 4}).Style(s.Width(s.Percent(%d)))\n", height, width)
	}
	switch index {
	case 0, 2:
		return heading(44, 18) + "skeleton.Paragraph(skeleton.ParagraphOptions{Style: style, Lines: 4})\n"
	case 1:
		return `ui.Row().Style(s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
    skeleton.Circle(48, style)
    skeleton.Block(skeleton.BlockOptions{Style: style, Width: 84, Height: 40, Radius: 6})
    skeleton.Block(skeleton.BlockOptions{Style: style, Width: 40, Height: 40})
})
skeleton.Block(skeleton.BlockOptions{Style: style, Height: 64, Radius: 6})
`
	case 3:
		return `ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(20)).Children(func() {
    for row := range 3 {
        ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Center)).Children(func() {
            skeleton.Circle(40, style)
            ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
                skeleton.Block(skeleton.BlockOptions{Style: style, Height: 12, Radius: 4}).Style(s.Width(s.Percent(38)))
                skeleton.Block(skeleton.BlockOptions{Style: style, Height: 12, Radius: 4}).Style(s.Width(s.Percent(82-float32(row)*6)))
            })
        })
    }
})
`
	case 4:
		return `ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(16), s.Gap(16)).Style(theme.Style(func(tok *theme.Tokens) s.Attr { return s.Radius(tok.Radius.Panel) }), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.6))).Children(func() {
    skeleton.Block(skeleton.BlockOptions{Style: style, Height: 120, Radius: 6})
` + "    " + heading(60, 18) + "    skeleton.Paragraph(skeleton.ParagraphOptions{Style: style, Lines: 3})\n})\n"
	case 5:
		return `ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
    for row := range 4 {
        ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(40), s.Align(s.Center), s.Gap(20)).Children(func() {
            for col, weight := range []float32{3, 2, 1} {
                ui.Column().Style(s.Width(0), s.Grow(weight), s.MinWidth(0)).Children(func() {
                    skeleton.Block(skeleton.BlockOptions{Style: style, Height: 12, Radius: 4}).Style(s.Width(s.Percent(80-float32((row+col)%3)*12)))
                })
            }
        })
        if row == 0 { ui.Box().Style(s.Width(s.Fill), s.Height(1)).Style(s.Background(s.Palette.Border.Alpha(.5))) }
    }
})
`
	case 6:
		return heading(72, 26) + heading(28, 10) + "skeleton.Block(skeleton.BlockOptions{Style: style, Height: 120, Radius: 6})\nskeleton.Paragraph(skeleton.ParagraphOptions{Style: style, Lines: 5})\n"
	default:
		return `ui.Row().Style(s.Width(s.Fill), s.Height(84), s.Align(s.Center), s.Gap(12)).Children(func() {
    skeleton.Circle(40, style)
    ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(10)).Children(func() {
        skeleton.Block(skeleton.BlockOptions{Style: style, Height: 16, Radius: 4}).Style(s.Width(s.Percent(44)))
        skeleton.Block(skeleton.BlockOptions{Style: style, Height: 14, Radius: 4}).Style(s.Width(s.Percent(82)))
    })
})
`
	}
}

func (st *State) skeletonSections(index int) documentDetail {
	d := &st.Skeletons.Forms[index]
	if st.Browser.ModuleStageOnly {
		d = &st.Skeletons.Modules[index]
	}
	d.init()
	var build func() string
	if !st.Browser.ModuleStageOnly {
		build = func() string { return d.source(index, st.locale) }
	}
	previewMax := float32(640)
	if index == 3 || index == 7 {
		previewMax = 300
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: skeletonCopy(st.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(previewMax), s.MinWidth(0)).Children(func() { renderSkeleton(index, d, false) })
			},
			Settings: func() {
				locale := ui.Current().Locale()
				button.ActionGroup().Children(func() {
					for animation := range 3 {
						animation := animation
						variant := func() button.Variant {
							if skeleton.Animation(d.animation.Get()) == skeleton.Animation(animation) {
								return button.Neutral
							}
							return button.Quiet
						}
						ui.DynamicOn(variant, func(v button.Variant) {
							button.Button(skeletonCopy(locale, fmt.Sprintf("Animation%d", animation)), button.Options{Style: button.Style{Variant: v, Size: button.Small}}).OnClick(func() { d.animation.Set(uint8(skeleton.Animation(animation))) })
						})
					}
				})
				checkbox.Checkbox(d.reduced, checkbox.Options{Label: prop.Str(skeletonCopy(locale, "Reduced"))})
				if index == 7 {
					checkbox.Checkbox(d.loaded, checkbox.Options{Label: prop.Str(skeletonCopy(locale, "Loaded"))})
				}
			},
		}},
		BuildCode: build,
	}
}

func skeletonCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 402 + index, ID: skeletonIDs[index], Name: skeletonCatalogCopy("zh-Hans", index, "name"), ShortName: skeletonCatalogCopy("zh-Hans", index, "name"), Purpose: skeletonCatalogCopy("zh-Hans", index, "purpose"), NavigationGroup: "基础控件", NavigationModule: "骨架屏", Category: "反馈与状态", Topic: "skeleton", Guide: "skeleton", sourceFile: "skeleton.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.skeletonSections(index) },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.skeletonSections(index), size.ContentWidth)
		},
	}
}
