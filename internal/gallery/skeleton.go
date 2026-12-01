package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	Index  int
	Locale string
	Style  skeleton.Style
	Loaded bool
}

type skeletonDemo struct {
	Style  skeleton.Style
	Loaded bool
	code   exampleCodeCache[skeletonCodeKey]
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

func skeletonHeading(c *ui.Context, style skeleton.Style, width, height float32) {
	skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: height, Radius: 4}).WidthPercent(width)
}

func skeletonTextRows(c *ui.Context, style skeleton.Style, rows int) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(20).Children(func() {
		for row := range rows {
			c.Key(row)
			ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
				skeleton.Circle(c, 40, style)
				ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(10).Children(func() {
					skeletonHeading(c, style, 38, 12)
					skeletonHeading(c, style, 82-float32(row)*6, 12)
				})
			})
		}
	})
}

func skeletonTable(c *ui.Context, style skeleton.Style, rows int) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
		for row := range rows + 1 {
			c.Key(row)
			ui.Row(c).FillWidth().MinWidth(0).Height(40).AlignItems(ui.Center).Gap(20).Children(func() {
				for col, weight := range []float32{3, 2, 1} {
					c.Key(col)
					ui.Column(c).Width(0).Grow(weight).MinWidth(0).Children(func() {
						skeletonHeading(c, style, 80-float32((row+col)%3)*12, 12)
					})
				}
			})
			if row == 0 {
				ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.5))
			}
		}
	})
}

func skeletonComposition(c *ui.Context, index int, style skeleton.Style, compact bool) {
	lines, rows, imageHeight := 4, 3, float32(120)
	if compact {
		lines, rows, imageHeight = 2, 2, 40
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		switch index {
		case 0, 2:
			skeletonHeading(c, style, 44, 18)
			skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: lines})
		case 1:
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				skeleton.Circle(c, 48, style)
				skeleton.Block(c, skeleton.BlockOptions{Style: style, Width: 84, Height: 40, Radius: 6})
				skeleton.Block(c, skeleton.BlockOptions{Style: style, Width: 40, Height: 40})
			})
			skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 64, Radius: 6})
		case 3:
			skeletonTextRows(c, style, rows)
		case 4:
			ui.Column(c).FillWidth().MinWidth(0).Padding(16).Gap(16).Radius(theme.TokensOf(c).Radius.Panel).Border(1, c.Theme().Border.Alpha(.6)).Children(func() {
				skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: imageHeight, Radius: 6})
				skeletonHeading(c, style, 60, 18)
				skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: lines - 1})
			})
		case 5:
			skeletonTable(c, style, rows)
		case 6:
			titleHeight, metaHeight, bodyLines := float32(26), float32(10), lines+1
			if compact {
				titleHeight, metaHeight, bodyLines = 18, 8, 2
			}
			skeletonHeading(c, style, 72, titleHeight)
			skeletonHeading(c, style, 28, metaHeight)
			skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: imageHeight, Radius: 6})
			skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: bodyLines})
		case 7:
			ui.Row(c).FillWidth().Height(84).AlignItems(ui.Center).Gap(12).Children(func() {
				skeleton.Circle(c, 40, style)
				ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(10).Children(func() {
					skeletonHeading(c, style, 44, 16)
					skeletonHeading(c, style, 82, 14)
				})
			})
		}
	})
}

func skeletonLoaded(c *ui.Context) {
	ui.Row(c).FillWidth().Height(84).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Box(c).Size(40, 40).Shrink(0).Radius(20).Background(c.Theme().SurfaceHover).Center().Children(func() { ui.Text(c, "Q").FontWeight(600) })
		ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(6).Children(func() {
			ui.Text(c, skeletonCopy(c.Locale(), "ContentTitle")).FontSize(16).FontWeight(600)
			ui.Text(c, skeletonCopy(c.Locale(), "ContentBody")).FontSize(14).TextColor(c.Theme().TextMuted)
		})
	})
}

func renderSkeleton(c *ui.Context, index int, d *skeletonDemo, compact bool) {
	if index == 7 && d.Loaded {
		skeletonLoaded(c)
		return
	}
	style := d.Style
	if compact {
		style.Animation = skeleton.Static
	}
	skeleton.Group(c, skeletonCopy(c.Locale(), "Loading"), func() { skeletonComposition(c, index, style, compact) })
}

func (d *skeletonDemo) source(index int, locale string) string {
	return d.code.get(skeletonCodeKey{index, locale, d.Style, d.Loaded}, func() string {
		animation := []string{"skeleton.Pulse", "skeleton.Static", "skeleton.Shimmer"}[d.Style.Animation]
		var b strings.Builder
		fmt.Fprintf(&b, "style := skeleton.Style{Animation: %s, ReduceMotion: %t}\n", animation, d.Style.ReduceMotion)
		if index == 7 {
			fmt.Fprintf(&b, "// The host supplies loaded after accepting its request result.\nloaded := %t\nif loaded {\n", d.Loaded)
			fmt.Fprintf(&b, `    ui.Row(c).FillWidth().Height(84).AlignItems(ui.Center).Gap(12).Children(func() {
        ui.Box(c).Size(40, 40).Shrink(0).Radius(20).Background(c.Theme().SurfaceHover).Center().Children(func() { ui.Text(c, "Q").FontWeight(600) })
        ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(6).Children(func() {
            ui.Text(c, %q).FontSize(16).FontWeight(600)
            ui.Text(c, %q).FontSize(14).TextColor(c.Theme().TextMuted)
        })
    })
} else {
`, skeletonCopy(locale, "ContentTitle"), skeletonCopy(locale, "ContentBody"))
		}
		indent := ""
		if index == 7 {
			indent = "    "
		}
		fmt.Fprintf(&b, "%sskeleton.Group(c, %q, func() {\n%s    ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {\n", indent, skeletonCopy(locale, "Loading"), indent)
		for _, line := range strings.Split(strings.TrimSuffix(skeletonLayoutSource(index), "\n"), "\n") {
			fmt.Fprintln(&b, indent+"        "+line)
		}
		b.WriteString(indent + "    })\n" + indent + "})")
		if index == 7 {
			b.WriteString("\n}")
		}
		return b.String()
	})
}

func skeletonLayoutSource(index int) string {
	heading := func(width, height int) string {
		return fmt.Sprintf("skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: %d, Radius: 4}).WidthPercent(%d)\n", height, width)
	}
	switch index {
	case 0, 2:
		return heading(44, 18) + "skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 4})\n"
	case 1:
		return `ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
    skeleton.Circle(c, 48, style)
    skeleton.Block(c, skeleton.BlockOptions{Style: style, Width: 84, Height: 40, Radius: 6})
    skeleton.Block(c, skeleton.BlockOptions{Style: style, Width: 40, Height: 40})
})
skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 64, Radius: 6})
`
	case 3:
		return `ui.Column(c).FillWidth().MinWidth(0).Gap(20).Children(func() {
    for row := range 3 {
        c.Key(row)
        ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
            skeleton.Circle(c, 40, style)
            ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(10).Children(func() {
                skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 12, Radius: 4}).WidthPercent(38)
                skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 12, Radius: 4}).WidthPercent(82-float32(row)*6)
            })
        })
    }
})
`
	case 4:
		return `ui.Column(c).FillWidth().MinWidth(0).Padding(16).Gap(16).Radius(theme.TokensOf(c).Radius.Panel).Border(1, c.Theme().Border.Alpha(.6)).Children(func() {
    skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 120, Radius: 6})
` + "    " + heading(60, 18) + "    skeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 3})\n})\n"
	case 5:
		return `ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
    for row := range 4 {
        c.Key(row)
        ui.Row(c).FillWidth().MinWidth(0).Height(40).AlignItems(ui.Center).Gap(20).Children(func() {
            for col, weight := range []float32{3, 2, 1} {
                c.Key(col)
                ui.Column(c).Width(0).Grow(weight).MinWidth(0).Children(func() {
                    skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 12, Radius: 4}).WidthPercent(80-float32((row+col)%3)*12)
                })
            }
        })
        if row == 0 { ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.5)) }
    }
})
`
	case 6:
		return heading(72, 26) + heading(28, 10) + "skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 120, Radius: 6})\nskeleton.Paragraph(c, skeleton.ParagraphOptions{Style: style, Lines: 5})\n"
	default:
		return `ui.Row(c).FillWidth().Height(84).AlignItems(ui.Center).Gap(12).Children(func() {
    skeleton.Circle(c, 40, style)
    ui.Column(c).Width(0).Grow(1).MinWidth(0).Gap(10).Children(func() {
        skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 16, Radius: 4}).WidthPercent(44)
        skeleton.Block(c, skeleton.BlockOptions{Style: style, Height: 14, Radius: 4}).WidthPercent(82)
    })
})
`
	}
}

func (s *State) skeletonSections(index int) []documentSection {
	d := &s.Skeletons.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Skeletons.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: skeletonCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source(index, c.Locale())
			}
			previewMax := float32(640)
			if index == 3 || index == 7 {
				previewMax = 300
			}
			s.documentExample(c, documentExampleOptions{ID: skeletonIDs[index], Label: skeletonCopy(c.Locale(), "Usage"), Code: code, Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(previewMax).MinWidth(0).Children(func() { renderSkeleton(c, index, d, false) })
			}, Settings: func() {
				button.ActionGroup(c).Children(func() {
					for animation := range 3 {
						c.Key(animation)
						variant := button.Quiet
						if d.Style.Animation == skeleton.Animation(animation) {
							variant = button.Neutral
						}
						button.Button(c, skeletonCopy(c.Locale(), fmt.Sprintf("Animation%d", animation)), button.Options{Style: button.Style{Variant: variant, Size: button.Small}}).OnClick(func() { d.Style.Animation = skeleton.Animation(animation) })
					}
				})
				checkbox.Checkbox(c, &d.Style.ReduceMotion, checkbox.Options{Label: skeletonCopy(c.Locale(), "Reduced")})
				if index == 7 {
					checkbox.Checkbox(c, &d.Loaded, checkbox.Options{Label: skeletonCopy(c.Locale(), "Loaded")})
				}
			}})
		}},
		{ID: "contract", Title: skeletonCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, skeletonCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func skeletonCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 402 + index, ID: skeletonIDs[index], Name: skeletonCatalogCopy("zh-Hans", index, "name"), ShortName: skeletonCatalogCopy("zh-Hans", index, "name"), Purpose: skeletonCatalogCopy("zh-Hans", index, "purpose"), NavigationGroup: "基础控件", NavigationModule: "骨架屏", Category: "反馈与状态", Topic: "skeleton", sourceFile: "skeleton.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.skeletonSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.skeletonSections(index) {
				section.Body(c, size.ContentWidth)
			}
		},
	}
}
