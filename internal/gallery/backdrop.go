package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	backdropID   = "hexagon-backdrop"
	backdropPage = 822
)

type backdropCodeKey struct {
	Size       string
	Gap        string
	EdgeFade   bool
	ReduceMode bool
	ExitStyle  string
	Dismissed  bool
}

type backdropDemo struct {
	Size      string
	Gap       string
	EdgeFade  bool
	Reduced   bool
	ExitStyle string
	Dismissed bool
	code      exampleCodeCache[backdropCodeKey]
}

type backdropFamily struct {
	Forms, Modules, Previews [1]backdropDemo
}

func newBackdropFamily() backdropFamily {
	live := backdropDemo{
		Size:      "72",
		Gap:       "3",
		EdgeFade:  true,
		ExitStyle: string(backdrop.HexagonExitRipple),
	}
	preview := backdropDemo{
		Size:      "32",
		Gap:       "2",
		EdgeFade:  true,
		ExitStyle: string(backdrop.HexagonExitRipple),
	}
	return backdropFamily{
		Forms:    [1]backdropDemo{live},
		Modules:  [1]backdropDemo{live},
		Previews: [1]backdropDemo{preview},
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

func backdropOptions(d *backdropDemo, preview bool) backdrop.HexagonOptions {
	opts := backdrop.HexagonOptions{
		CellSize:     backdropCellSize(d.Size),
		CellGap:      backdropCellGap(d.Gap),
		NoEdgeFade:   !d.EdgeFade,
		ReduceMotion: d.Reduced,
	}
	if !preview {
		opts.Dismissed = d.Dismissed
		opts.ExitStyle = backdropExitStyle(d.ExitStyle)
	}
	return opts
}

func renderBackdropStage(c *ui.Context, d *backdropDemo, preview bool) {
	tok := theme.TokensOf(c)
	locale := c.Locale()
	height := float32(380)
	if preview {
		height = 96
	}

	frame := ui.Box(c).FillWidth().Height(height).Background(tok.Surface.Canvas).
		Radius(tok.Radius.Panel).Clip()
	if tok.Mode == theme.AppearanceBlack {
		frame = tok.ApplyOLEDFrame(frame, tok.Radius.Panel, theme.OLEDFrameRest)
	} else {
		frame.Border(theme.BorderWidthBase, tok.Border.Subtle)
	}

	frame.Children(func() {
		c.Key("backdrop-hexagon-stage")
		backdrop.Hexagon(c, backdropOptions(d, preview), func() {
			if preview {
				return
			}
			ui.Box(c).Fill().Center().Padding(theme.SpaceSection).PassThrough().Children(func() {
				ui.Text(c, backdropCopy(locale, "StageHint")).
					FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted)
			})
		})
	})
}

func renderBackdropPreview(c *ui.Context, d *backdropDemo) {
	renderBackdropStage(c, d, true)
}

func renderBackdropSettings(c *ui.Context, d *backdropDemo) {
	locale := c.Locale()
	if d.ExitStyle == "" {
		d.ExitStyle = string(backdrop.HexagonExitRipple)
	}
	ui.Row(c).Wrap().Gap(theme.SpaceSection).AlignItems(ui.End).Children(func() {
		pageTransitionLabel(c, backdropCopy(locale, "SizeLabel"), func() {
			c.Key("backdrop-size")
			segmented.Segmented(c, &d.Size, []segmented.SegmentOption{
				{ID: "48", Label: backdropCopy(locale, "SizeCompact")},
				{ID: "72", Label: backdropCopy(locale, "SizeStandard")},
				{ID: "96", Label: backdropCopy(locale, "SizeSpacious")},
			}, segmented.Options{Label: backdropCopy(locale, "SizeLabel"), Size: button.Small, ReduceMotion: d.Reduced})
		})
		pageTransitionLabel(c, backdropCopy(locale, "GapLabel"), func() {
			c.Key("backdrop-gap")
			segmented.Segmented(c, &d.Gap, []segmented.SegmentOption{
				{ID: "2", Label: backdropCopy(locale, "GapTight")},
				{ID: "3", Label: backdropCopy(locale, "GapStandard")},
				{ID: "6", Label: backdropCopy(locale, "GapWide")},
			}, segmented.Options{Label: backdropCopy(locale, "GapLabel"), Size: button.Small, ReduceMotion: d.Reduced})
		})
		pageTransitionLabel(c, backdropCopy(locale, "ExitLabel"), func() {
			c.Key("backdrop-exit-style")
			segmented.Segmented(c, &d.ExitStyle, []segmented.SegmentOption{
				{ID: string(backdrop.HexagonExitRipple), Label: backdropCopy(locale, "ExitRipple")},
				{ID: string(backdrop.HexagonExitZoomFade), Label: backdropCopy(locale, "ExitZoomFade")},
				{ID: string(backdrop.HexagonExitSweep), Label: backdropCopy(locale, "ExitSweep")},
			}, segmented.Options{Label: backdropCopy(locale, "ExitLabel"), Size: button.Small, ReduceMotion: d.Reduced})
		})
		c.Key("backdrop-dismiss-toggle")
		actionLabel := backdropCopy(locale, "Dismiss")
		if d.Dismissed {
			actionLabel = backdropCopy(locale, "Restore")
		}
		button.Button(c, actionLabel, button.Options{
			Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
		}).OnClick(func() {
			d.Dismissed = !d.Dismissed
		})
		c.Key("backdrop-edge-fade")
		checkbox.Checkbox(c, &d.EdgeFade, checkbox.Options{Label: backdropCopy(locale, "EdgeFade")})
		c.Key("backdrop-reduce-motion")
		checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: backdropCopy(locale, "ReduceMotion")})
	})
}

func (d *backdropDemo) source() string {
	style := string(backdropExitStyle(d.ExitStyle))
	key := backdropCodeKey{
		Size:       d.Size,
		Gap:        d.Gap,
		EdgeFade:   d.EdgeFade,
		ReduceMode: d.Reduced,
		ExitStyle:  style,
		Dismissed:  d.Dismissed,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Mount backdrop.Hexagon behind empty or welcome surfaces and flip Dismissed when active content takes over.\n")
		b.WriteString("c.Key(\"welcome-backdrop\")\n")
		b.WriteString("backdrop.Hexagon(c, backdrop.HexagonOptions{\n")
		fmt.Fprintf(&b, "    CellSize:     %.0f,\n", backdropCellSize(d.Size))
		fmt.Fprintf(&b, "    CellGap:      %.0f,\n", backdropCellGap(d.Gap))
		if !d.EdgeFade {
			b.WriteString("    NoEdgeFade:   true,\n")
		}
		if d.Reduced {
			b.WriteString("    ReduceMotion: true,\n")
		}
		if d.Dismissed {
			b.WriteString("    Dismissed:    true,\n")
		}
		if d.Dismissed || style != string(backdrop.HexagonExitRipple) {
			fmt.Fprintf(&b, "    ExitStyle:    %s,\n", backdropExitStyleConst(style))
		}
		b.WriteString("}, func() {\n")
		b.WriteString("    welcomeContent(c)\n")
		b.WriteString("}).Grow(1).MinHeight(0)")
		return b.String()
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
			Preview: func(c *ui.Context, _ float32) {
				renderBackdropStage(c, d, false)
			},
			Settings: func(c *ui.Context) {
				renderBackdropSettings(c, d)
			},
		}},
		Code: d.source(),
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
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.backdropSections(), d.ContentWidth)
		},
	}
}
