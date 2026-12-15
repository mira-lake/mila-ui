// Package skeletonexamples contains canonical, compilable Mila UI skeleton usage examples.
package skeletonexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned loading state for skeleton content replacement examples.
type Model struct {
	Loaded *ui.Signal[bool]
}

// Skeleton01 demonstrates a pulse-animated paragraph skeleton with heading block.
//
//mila:example Skeleton-01
func Skeleton01() {
	look := skeleton.Style{Animation: skeleton.Pulse}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 18, Radius: 4}).Style(style.Width(style.Percent(44)))
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: look, Lines: 4})
		})
	})
}

// Skeleton02 demonstrates static skeleton primitive shapes (circle, rounded blocks, and banner).
//
//mila:example Skeleton-02
func Skeleton02() {
	look := skeleton.Style{Animation: skeleton.Static}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				skeleton.Circle(48, look)
				skeleton.Block(skeleton.BlockOptions{Style: look, Width: 84, Height: 40, Radius: 6})
				skeleton.Block(skeleton.BlockOptions{Style: look, Width: 40, Height: 40})
			})
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 64, Radius: 6})
		})
	})
}

// Skeleton03 demonstrates a shimmer-animated paragraph skeleton.
//
//mila:example Skeleton-03
func Skeleton03() {
	look := skeleton.Style{Animation: skeleton.Shimmer}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 18, Radius: 4}).Style(style.Width(style.Percent(44)))
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: look, Lines: 4})
		})
	})
}

// Skeleton04 demonstrates a repeated avatar-and-text list skeleton.
//
//mila:example Skeleton-04
func Skeleton04() {
	look := skeleton.Style{Animation: skeleton.Pulse}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
			for row := range 3 {
				ui.Row().Key(row).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
					skeleton.Circle(40, look)
					ui.Column().Style(style.Width(0), style.Grow(1), style.MinWidth(0), style.Gap(10)).Children(func() {
						skeleton.Block(skeleton.BlockOptions{Style: look, Height: 12, Radius: 4}).Style(style.Width(style.Percent(38)))
						skeleton.Block(skeleton.BlockOptions{Style: look, Height: 12, Radius: 4}).Style(style.Width(style.Percent(82 - float32(row)*6)))
					})
				})
			}
		})
	})
}

// Skeleton05 demonstrates a bordered media card skeleton.
//
//mila:example Skeleton-05
func Skeleton05() {
	look := skeleton.Style{Animation: skeleton.Pulse}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(
			style.Width(style.Fill),
			style.MinWidth(0),
			style.Padding(16),
			style.Gap(16),
			theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Panel) }),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border.Alpha(.6)),
		).Children(func() {
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 120, Radius: 6})
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 18, Radius: 4}).Style(style.Width(style.Percent(60)))
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: look, Lines: 3})
		})
	})
}

// Skeleton06 demonstrates a multi-column table skeleton with header divider.
//
//mila:example Skeleton-06
func Skeleton06() {
	look := skeleton.Style{Animation: skeleton.Pulse}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(0)).Children(func() {
			for row := range 4 {
				ui.Row().Key(row).Style(style.Width(style.Fill), style.MinWidth(0), style.Height(40), style.Align(style.Center), style.Gap(20)).Children(func() {
					for col, weight := range []float32{3, 2, 1} {
						ui.Column().Key(col).Style(style.Width(0), style.Grow(weight), style.MinWidth(0)).Children(func() {
							skeleton.Block(skeleton.BlockOptions{Style: look, Height: 12, Radius: 4}).Style(style.Width(style.Percent(80 - float32((row+col)%3)*12)))
						})
					}
				})
				if row == 0 {
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(.5)))
				}
			}
		})
	})
}

// Skeleton07 demonstrates an article layout skeleton with title, metadata, cover, and body.
//
//mila:example Skeleton-07
func Skeleton07() {
	look := skeleton.Style{Animation: skeleton.Pulse}
	skeleton.Group("Loading content", func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 26, Radius: 4}).Style(style.Width(style.Percent(72)))
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 10, Radius: 4}).Style(style.Width(style.Percent(28)))
			skeleton.Block(skeleton.BlockOptions{Style: look, Height: 120, Radius: 6})
			skeleton.Paragraph(skeleton.ParagraphOptions{Style: look, Lines: 5})
		})
	})
}

// Skeleton08 demonstrates replacing a geometry-matched skeleton once host data finishes loading.
//
//mila:example Skeleton-08
func Skeleton08(model *Model) {
	// Initialize model.Loaded with ui.NewSignal(false) on the owning model.
	look := skeleton.Style{Animation: skeleton.Pulse}
	ui.Show(model.Loaded, func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(84), style.Align(style.Center), style.Gap(12)).Children(func() {
			ui.Box().Style(
				style.Width(40),
				style.Height(40),
				style.NoShrink(true),
				style.Radius(20),
				style.Background(style.Palette.SurfaceHover),
				style.Align(style.Center),
				style.Justify(style.Center),
			).Children(func() {
				ui.Text("Q").Style(style.FontWeight(600))
			})
			ui.Column().Style(style.Width(0), style.Grow(1), style.MinWidth(0), style.Gap(6)).Children(func() {
				ui.Text("Quarterly report").Style(style.FontSize(16), style.FontWeight(600))
				ui.Text("The data is ready to read.").Style(style.FontSize(14), style.TextColor(style.Palette.TextMuted))
			})
		})
	}, func() {
		skeleton.Group("Loading content", func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(84), style.Align(style.Center), style.Gap(12)).Children(func() {
				skeleton.Circle(40, look)
				ui.Column().Style(style.Width(0), style.Grow(1), style.MinWidth(0), style.Gap(10)).Children(func() {
					skeleton.Block(skeleton.BlockOptions{Style: look, Height: 16, Radius: 4}).Style(style.Width(style.Percent(44)))
					skeleton.Block(skeleton.BlockOptions{Style: look, Height: 14, Radius: 4}).Style(style.Width(style.Percent(82)))
				})
			})
		})
	})
}
