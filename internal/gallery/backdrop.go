package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	backdropID   = "hexagon-backdrop"
	backdropPage = 822
)

type backdropCodeKey struct {
	Size      string
	Gap       string
	EdgeFade  bool
	Reduced   bool
	ExitStyle string
	Dismissed bool
}

type backdropDemo struct {
	Size      *ui.Signal[string]
	Gap       *ui.Signal[string]
	EdgeFade  *ui.Signal[bool]
	Reduced   *ui.Signal[bool]
	ExitStyle *ui.Signal[string]
	Dismissed *ui.Signal[bool]
	code      exampleCodeCache
}

type backdropFamily struct {
	Forms, Modules, Previews [1]backdropDemo
}

func newBackdropFamily() backdropFamily {
	makeDemo := func(size, gap string) backdropDemo {
		return backdropDemo{
			Size:      ui.NewSignal(size),
			Gap:       ui.NewSignal(gap),
			EdgeFade:  ui.NewSignal(true),
			Reduced:   ui.NewSignal(false),
			Dismissed: ui.NewSignal(false),
			ExitStyle: ui.NewSignal(string(backdrop.HexagonExitRipple)),
		}
	}
	return backdropFamily{
		Forms:    [1]backdropDemo{makeDemo("72", "3")},
		Modules:  [1]backdropDemo{makeDemo("72", "3")},
		Previews: [1]backdropDemo{makeDemo("32", "2")},
	}
}

func backdropCopy(locale, key string) string {
	return galleryText(locale, "backdrop"+key)
}

func backdropCellSize(size string) float32 {
	switch size {
	case "32":
		return 32
	case "48":
		return 48
	case "96":
		return 96
	default:
		return 72
	}
}

func backdropCellGap(gap string) float32 {
	switch gap {
	case "2":
		return 2
	case "6":
		return 6
	default:
		return 3
	}
}

func backdropExitStyle(style string) backdrop.HexagonExitStyle {
	switch backdrop.HexagonExitStyle(style) {
	case backdrop.HexagonExitZoomFade:
		return backdrop.HexagonExitZoomFade
	case backdrop.HexagonExitSweep:
		return backdrop.HexagonExitSweep
	default:
		return backdrop.HexagonExitRipple
	}
}

func backdropExitStyleConst(style string) string {
	switch backdrop.HexagonExitStyle(style) {
	case backdrop.HexagonExitZoomFade:
		return "backdrop.HexagonExitZoomFade"
	case backdrop.HexagonExitSweep:
		return "backdrop.HexagonExitSweep"
	default:
		return "backdrop.HexagonExitRipple"
	}
}

func renderBackdropStage(d *backdropDemo, preview bool) {
	locale := ui.Current().Locale()
	height := float32(380)
	if preview {
		height = 96
	}

	type hexCfg struct {
		size       float32
		gap        float32
		noEdgeFade bool
		exitStyle  backdrop.HexagonExitStyle
	}
	frame := ui.Box().Style(style.Width(style.Fill), style.Height(height), style.Overflow(style.Clip), theme.Style(func(tok *theme.Tokens) style.Attr {
		if tok.Mode == theme.AppearanceBlack {
			return tok.OLEDFrameStyle(tok.Radius.Panel, theme.OLEDFrameRest)
		}
		return style.Of(style.Background(tok.Surface.Canvas), style.Radius(tok.Radius.Panel), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
	}))
	frame.Children(func() {
		galleryWithReduced(d.Reduced.Get, func() {
			ui.DynamicOn(func() hexCfg {
				cfg := hexCfg{
					size:       backdropCellSize(d.Size.Get()),
					gap:        backdropCellGap(d.Gap.Get()),
					noEdgeFade: !d.EdgeFade.Get(),
				}
				if !preview {
					cfg.exitStyle = backdropExitStyle(d.ExitStyle.Get())
				}
				return cfg
			}, func(cfg hexCfg) {
				opts := backdrop.HexagonOptions{
					CellSize:   cfg.size,
					CellGap:    cfg.gap,
					NoEdgeFade: cfg.noEdgeFade,
					ExitStyle:  cfg.exitStyle,
				}
				if !preview {
					opts.Dismissed = d.Dismissed.Get
				}
				backdrop.Hexagon(opts, func() {
					if preview {
						return
					}
					ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection)).PassThrough(true).Children(func() {
						ui.Text(backdropCopy(locale, "StageHint")).
							Style(theme.Style(func(tok *theme.Tokens) style.Attr {
								return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
							}))
					})
				})
			})
		}, style.Width(style.Fill), style.Height(style.Fill))
	})
}

func renderBackdropPreview(d *backdropDemo) {
	renderBackdropStage(d, true)
}

func renderBackdropSettings(d *backdropDemo) {
	locale := ui.Current().Locale()
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceSection), style.Align(style.End)).Children(func() {
		galleryWithReduced(d.Reduced.Get, func() {
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceSection), style.Align(style.End)).Children(func() {
				pageTransitionLabel(backdropCopy(locale, "SizeLabel"), func() {
					segmented.Segmented(d.Size, []segmented.SegmentOption{
						{ID: "48", Label: backdropCopy(locale, "SizeCompact")},
						{ID: "72", Label: backdropCopy(locale, "SizeStandard")},
						{ID: "96", Label: backdropCopy(locale, "SizeSpacious")},
					}, segmented.Options{Label: prop.Str(backdropCopy(locale, "SizeLabel")), Size: button.Small})
				})
				pageTransitionLabel(backdropCopy(locale, "GapLabel"), func() {
					segmented.Segmented(d.Gap, []segmented.SegmentOption{
						{ID: "2", Label: backdropCopy(locale, "GapTight")},
						{ID: "3", Label: backdropCopy(locale, "GapStandard")},
						{ID: "6", Label: backdropCopy(locale, "GapWide")},
					}, segmented.Options{Label: prop.Str(backdropCopy(locale, "GapLabel")), Size: button.Small})
				})
				pageTransitionLabel(backdropCopy(locale, "ExitLabel"), func() {
					segmented.Segmented(d.ExitStyle, []segmented.SegmentOption{
						{ID: string(backdrop.HexagonExitRipple), Label: backdropCopy(locale, "ExitRipple")},
						{ID: string(backdrop.HexagonExitZoomFade), Label: backdropCopy(locale, "ExitZoomFade")},
						{ID: string(backdrop.HexagonExitSweep), Label: backdropCopy(locale, "ExitSweep")},
					}, segmented.Options{Label: prop.Str(backdropCopy(locale, "ExitLabel")), Size: button.Small})
				})
			})
		})

		actionLabel := func() string {
			if d.Dismissed.Get() {
				return backdropCopy(locale, "Restore")
			}
			return backdropCopy(locale, "Dismiss")
		}
		button.Button(actionLabel, button.Options{
			Style: button.Style{Variant: button.Neutral, Size: button.Small},
		}).OnClick(func() {
			d.Dismissed.Set(!d.Dismissed.Peek())
		})

		checkbox.Checkbox(d.EdgeFade, checkbox.Options{Label: prop.Str(backdropCopy(locale, "EdgeFade"))})

		checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(backdropCopy(locale, "ReduceMotion"))})
	})
}

func (d *backdropDemo) source() string {
	key := backdropCodeKey{
		Size:      d.Size.Get(),
		Gap:       d.Gap.Get(),
		EdgeFade:  d.EdgeFade.Get(),
		Reduced:   d.Reduced.Get(),
		ExitStyle: string(backdropExitStyle(d.ExitStyle.Get())),
		Dismissed: d.Dismissed.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("backdrop.Hexagon(backdrop.HexagonOptions{\n")
		fmt.Fprintf(&b, "    CellSize:   %.0f,\n", backdropCellSize(key.Size))
		fmt.Fprintf(&b, "    CellGap:    %.0f,\n", backdropCellGap(key.Gap))
		if !key.EdgeFade {
			b.WriteString("    NoEdgeFade: true,\n")
		}
		b.WriteString("    Dismissed:  dismissed.Get,\n")
		if key.Dismissed || key.ExitStyle != string(backdrop.HexagonExitRipple) {
			fmt.Fprintf(&b, "    ExitStyle:  %s,\n", backdropExitStyleConst(key.ExitStyle))
		}
		b.WriteString("}, func() {\n")
		b.WriteString("    welcomeContent()\n")
		b.WriteString("}).Style(style.Grow(1), style.MinHeight(0))")
		call := b.String()
		if key.Reduced {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		return fmt.Sprintf("// Call dismissed.Set(true) when content takes over and dismissed.Set(false) to restore.\ndismissed := ui.NewSignal(%t)\n%s", key.Dismissed, call)
	})
}

func (s *State) backdropSections() documentDetail {
	d := &s.Backdrops.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.Backdrops.Modules[0]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: backdropCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderBackdropStage(d, false)
			},
			Settings: func() {
				renderBackdropSettings(d)
			},
		}},
		BuildCode: d.source,
	}
}

func backdropCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_backdrop_hexagon_name")
	return CatalogEntry{
		Index:            backdropPage,
		ID:               backdropID,
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", "catalog_backdrop_hexagon_purpose"),
		PurposeKey:       "catalog_backdrop_hexagon_purpose",
		NavigationGroup:  "视觉与动效",
		NavigationModule: "交互底纹",
		Category:         "布局与容器",
		Topic:            "backdrop",
		Guide:            "backdrop",
		sourceFile:       "backdrop.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.backdropSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.backdropSections(), d.ContentWidth)
		},
	}
}
