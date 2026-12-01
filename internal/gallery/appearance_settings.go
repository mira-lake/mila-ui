package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	appearanceSettingsID    = "settings-appearance"
	appearanceSettingsIndex = 819
)

type appearancePresetCacheKey struct {
	radius       theme.RadiusStyle
	accent       ui.Color
	highContrast bool
}

type appearancePresetSwatch struct {
	canvas        ui.Color
	borderSubtle  ui.Color
	brandPrimary  ui.Color
	textPrimary   ui.Color
	textMuted     ui.Color
	actionPrimary ui.Color
	smallRadius   float32
}

type appearanceSettingsDemo struct {
	initialized         bool
	pinnedPreview       bool
	previewCollapsed    bool
	previewToolExpanded bool
	previewMarkdown     uimarkdown.State
	previewScroll       ui.ScrollState

	tintEdit        settings.SliderEdit
	readingSizeEdit settings.SliderEdit
	readingSizeVal  float64
	readingDragging bool
	readingInit     bool
	lastReadingBase float32
	lastReadingOpt  float32

	accentPicker          colorpicker.State
	customAccentColor     ui.Color
	contrastOpen          bool
	advancedTypoOpen      bool
	hoverMotionOpen       bool
	readingFontSynced     bool
	lastSharedReadingFont string
	readingFontCustom     bool
	customReadingFont     string

	presetCacheReady bool
	presetCacheKey   appearancePresetCacheKey
	presetSwatches   map[string]appearancePresetSwatch
}

func (d *appearanceSettingsDemo) ensureInit() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.pinnedPreview = true
	d.customAccentColor = ui.Hex("#3A6EA5")
}

func (d *appearanceSettingsDemo) presetSwatch(opts theme.AppearanceOptions, mode theme.AppearanceMode, id theme.PresetID) appearancePresetSwatch {
	key := appearancePresetCacheKey{
		radius:       opts.Radius,
		accent:       opts.Accent,
		highContrast: opts.HighContrast,
	}
	if !d.presetCacheReady || d.presetCacheKey != key || d.presetSwatches == nil {
		d.presetCacheKey = key
		d.presetCacheReady = true
		d.presetSwatches = make(map[string]appearancePresetSwatch, 8)
	}
	cacheID := string(mode) + ":" + string(id)
	if sw, ok := d.presetSwatches[cacheID]; ok {
		return sw
	}
	candidate := theme.AppearanceOptions{
		Mode:         mode,
		Radius:       opts.Radius,
		Accent:       opts.Accent,
		HighContrast: opts.HighContrast,
	}
	switch mode {
	case theme.AppearanceLight:
		candidate.LightPreset = id
	case theme.AppearanceDark:
		candidate.DarkPreset = id
	}
	tok := theme.NewAppearance(candidate).Tokens()
	sw := appearancePresetSwatch{
		canvas:        tok.Surface.Canvas,
		borderSubtle:  tok.Border.Subtle,
		brandPrimary:  tok.Brand.Primary,
		textPrimary:   tok.Text.Primary,
		textMuted:     tok.Text.Muted,
		actionPrimary: tok.Action.Primary,
		smallRadius:   tok.Radius.Small,
	}
	d.presetSwatches[cacheID] = sw
	return sw
}

func (d *appearanceSettingsDemo) syncReadingFontState(shared string) string {
	isFollow := shared == ""
	isSerif := !isFollow && strings.EqualFold(fontStackLead(shared), "Georgia")
	if !d.readingFontSynced || shared != d.lastSharedReadingFont {
		d.readingFontSynced = true
		d.lastSharedReadingFont = shared
		if isFollow || isSerif {
			d.readingFontCustom = false
		} else {
			d.readingFontCustom = true
			d.customReadingFont = shared
		}
	}
	switch {
	case d.readingFontCustom:
		return "custom"
	case isFollow:
		return "follow"
	case isSerif:
		return "serif"
	default:
		return "custom"
	}
}

func isStandardTooltipDelay(d time.Duration) bool {
	return d == 0 || d == 600*time.Millisecond
}

func tooltipDelayID(d time.Duration) string {
	switch {
	case d > 0 && d <= 400*time.Millisecond:
		return "brisk"
	case d >= 800*time.Millisecond:
		return "calm"
	default:
		return "standard"
	}
}

func tooltipDelayFromID(id string) time.Duration {
	switch id {
	case "brisk":
		return 300 * time.Millisecond
	case "calm":
		return 1000 * time.Millisecond
	default:
		return 600 * time.Millisecond
	}
}

func motionFPSID(fps float32) string {
	switch {
	case fps == motion.FPS120:
		return "120"
	case fps == motion.FPS60:
		return "60"
	case fps == motion.FPS30:
		return "30"
	default:
		return "auto"
	}
}

func motionFPSFromID(id string) float32 {
	switch id {
	case "120":
		return motion.FPS120
	case "60":
		return motion.FPS60
	case "30":
		return motion.FPS30
	default:
		return motion.FPSAuto
	}
}

func zoomLevelID(z float32) string {
	snapped := theme.StepZoom(z, 0)
	return fmt.Sprintf("%d", int(math.Round(float64(snapped*100))))
}

func zoomFromID(id string) float32 {
	for _, z := range theme.ZoomLevels() {
		if fmt.Sprintf("%d", int(math.Round(float64(z*100)))) == id {
			return z
		}
	}
	return 1.0
}

func effectiveBaseSizeDIP(opts theme.AppearanceOptions) int {
	if opts.Typography.BaseSize <= 0 {
		return 14
	}
	v := int(math.Round(float64(opts.Typography.BaseSize)))
	if v < int(theme.BaseSizeMin) {
		return int(theme.BaseSizeMin)
	}
	if v > int(theme.BaseSizeMax) {
		return int(theme.BaseSizeMax)
	}
	return v
}

func (s *State) appearanceThemeModifiedCount() int {
	opts := s.currentAppearanceOptions()
	n := 0
	if opts.Mode != theme.AppearanceDark {
		n++
	}
	if (opts.Mode == theme.AppearanceLight && opts.LightPreset != theme.PresetMoon) ||
		(opts.Mode == theme.AppearanceDark && opts.DarkPreset != theme.PresetMoon) {
		n++
	}
	if opts.Accent.A != 0 {
		n++
	}
	if s.appearanceTint.IsSet() {
		n++
	}
	if opts.Radius != theme.RadiusCompact {
		n++
	}
	if opts.PanelMaterial != theme.PanelSolid {
		n++
	}
	if opts.HighContrast {
		n++
	}
	if opts.HighContrastDiff {
		n++
	}
	if s.codeStyle != codeblock.CodeStyleAuto {
		n++
	}
	return n
}

func (s *State) appearanceLayoutModifiedCount() int {
	opts := s.currentAppearanceOptions()
	n := 0
	if math.Abs(float64(s.effectiveZoom()-1.0)) > 0.001 {
		n++
	}
	if s.effectiveReadingWidth() != "regular" {
		n++
	}
	if opts.Typography.ReadingSize != 0 {
		n++
	}
	if opts.Typography.UIFont != "" {
		n++
	}
	if opts.Typography.MonoFont != "" {
		n++
	}
	if effectiveBaseSizeDIP(opts) != 14 {
		n++
	}
	if opts.Typography.ReadingFont != "" {
		n++
	}
	return n
}

func (s *State) appearanceMotionModifiedCount() int {
	n := 0
	if s.motionPolicy.MaxFPS != motion.FPSAuto {
		n++
	}
	if s.motionPolicy.ReduceMotion {
		n++
	}
	if s.motionPolicy.NoBackgroundThrottle {
		n++
	}
	if !isStandardTooltipDelay(s.tooltipDelay) {
		n++
	}
	return n
}

func (s *State) appearanceTotalModifiedCount() int {
	return s.appearanceThemeModifiedCount() + s.appearanceLayoutModifiedCount() + s.appearanceMotionModifiedCount()
}

func (s *State) appearanceContextSummary(locale string, tok theme.Tokens) string {
	text := func(key string) string { return galleryText(locale, key) }
	parts := make([]string, 0, 6)

	switch tok.Mode {
	case theme.AppearanceLight:
		parts = append(parts, text("appearanceModeLight"))
	case theme.AppearanceBlack:
		parts = append(parts, text("appearanceModeBlack"))
	default:
		parts = append(parts, text("appearanceModeDark"))
	}

	if tok.Mode != theme.AppearanceBlack {
		presetName := "Moon"
		for _, info := range theme.PresetsFor(tok.Mode) {
			if info.ID == tok.Preset {
				presetName = foundationPresetLabel(locale, info)
				break
			}
		}
		parts = append(parts, presetName)
	}

	switch tok.Radius.Style {
	case theme.RadiusSharp:
		parts = append(parts, foundationCopy(locale, "RadiusSharp"))
	case theme.RadiusSoft:
		parts = append(parts, foundationCopy(locale, "RadiusSoft"))
	default:
		parts = append(parts, foundationCopy(locale, "RadiusCompact"))
	}

	parts = append(parts, fmt.Sprintf("%d%%", int(math.Round(float64(s.effectiveZoom()*100)))))

	switch s.effectiveReadingWidth() {
	case "wide":
		parts = append(parts, text("appearanceReadingWidthWideShort"))
	case "full":
		parts = append(parts, text("appearanceReadingWidthFull"))
	default:
		parts = append(parts, text("appearanceReadingWidthRegularShort"))
	}

	if s.motionPolicy.ReduceMotion {
		parts = append(parts, text("appearanceMotionReducedShort"))
	} else {
		switch s.motionPolicy.MaxFPS {
		case motion.FPS120:
			parts = append(parts, "120 FPS")
		case motion.FPS60:
			parts = append(parts, "60 FPS")
		case motion.FPS30:
			parts = append(parts, "30 FPS")
		default:
			parts = append(parts, text("appearanceFPSAutoShort"))
		}
	}

	return strings.Join(parts, " · ")
}

func (s *State) renderAppearanceSettingsPage(c *ui.Context, width float32) {
	d := &s.appearanceSettings
	if s.Browser.ModuleStageOnly {
		d = &s.moduleAppearanceSettings
	}
	d.ensureInit()
	locale := c.Locale()
	tok := theme.TokensOf(c)
	text := func(key string) string { return galleryText(locale, key) }

	totalMod := s.appearanceTotalModifiedCount()
	tintPct := int(math.Round(float64(tok.DefaultTint.Percent(theme.DefaultTintAmount))))
	readingDIP := int(math.Round(float64(tok.Typography.ReadingSize)))
	stageStatus := galleryText(locale, "appearanceStageStatus", map[string]any{
		"size": readingDIP,
		"tint": tintPct,
	})

	var viewportH float32
	if !s.Browser.ModuleStageOnly {
		viewportH = 620
		if _, winH := c.Size(); winH > 0 {
			viewportH = min(float32(620), max(float32(360), winH-180))
		}
	}

	settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
		settings.PageHeader(c.Key("appearance-head"), settings.PageHeaderOptions{
			Title:       text("appearancePageTitle"),
			Context:     s.appearanceContextSummary(locale, tok),
			Description: text("appearancePageDesc"),
			Actions: func() {
				button.Button(c.Key("restore-defaults"), text("appearanceRestoreDefaults"), button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Small,
						Disabled: totalMod == 0,
					},
				}).OnClick(func() {
					d.readingDragging = false
					s.resetAllAppearanceSettings()
				})
			},
		})

		collapseLabel := text("appearanceStageCollapse")
		collapseIcon := icons.ChevronUp()
		if d.previewCollapsed {
			collapseLabel = text("appearanceStageExpand")
			collapseIcon = icons.ChevronDown()
		}
		stageOpts := settings.PinnedStageOptions{
			Title:          text("appearanceStageTitle"),
			Status:         stageStatus,
			Scroll:         &d.previewScroll,
			ViewportHeight: viewportH,
			Gap:            22,
			HeaderExtra: func() {
				button.Button(c.Key("stage-collapse"), collapseLabel, button.Options{
					Icon: collapseIcon,
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: true,
					},
				}).Height(22).Padding(0, 7).FontSize(tok.Typography.Micro).OnClick(func() {
					d.previewCollapsed = !d.previewCollapsed
				})
			},
		}

		var previewFn func()
		if !d.previewCollapsed {
			previewFn = func() {
				s.renderAppearanceLiveSandbox(c, d, width)
			}
		}

		settings.PinnedStage(c.Key("appearance-stage"), &d.pinnedPreview, stageOpts, previewFn, func() {
			s.renderAppearanceThemeSection(c, d)
			s.renderAppearanceLayoutSection(c, d)
			s.renderAppearanceMotionSection(c, d)
		})
	})
}

func (s *State) renderAppearanceLiveSandbox(c *ui.Context, d *appearanceSettingsDemo, width float32) {
	locale := c.Locale()
	tok := theme.TokensOf(c)
	text := func(key string) string { return galleryText(locale, key) }

	winW, _ := c.Size()
	effectiveW := width
	if effectiveW <= 0 || (winW > 0 && winW < effectiveW) {
		effectiveW = winW
	}
	stacked := effectiveW > 0 && effectiveW < 560

	layout := ui.Row(c.Key("sandbox-cols")).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Stretch)
	if stacked {
		layout.Column()
	}
	layout.Children(func() {
		// Left column: ToolCall + tinted badges + primary/secondary buttons + overlay finish sample.
		left := ui.Column(c.Key("sandbox-left")).MinWidth(0).Gap(8).Padding(10, 12).
			Radius(tok.Radius.Card).Background(tok.Surface.Subtle).Border(theme.BorderWidthBase, tok.Border.Hairline)
		if stacked {
			left.FillWidth()
		} else {
			left.Grow(1)
		}
		left.Children(func() {
			card.ToolCall(c.Key("sandbox-tool"), &d.previewToolExpanded, card.ToolCallOptions{
				Succeeded: true,
				Icon:      icons.FileSearch(),
				IconTone:  card.ToolIconInspect,
				Name:      text("appearanceSandboxToolTitle"),
				Summary:   text("appearanceSandboxToolSummary"),
				Elapsed:   "18ms",
				Detail: func() {
					ui.Text(c, text("appearanceSandboxToolDetail")).
						Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
				},
			})

			ui.Row(c.Key("sandbox-badges")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
				status.SessionWorkerBadge(c.Key("sandbox-workers"), status.SessionWorkerBadgeOptions{Count: 2})
				status.SessionRuntimeTag(c.Key("sandbox-runtime"), status.SessionRuntimeOptions{
					Kind: status.RuntimeAgent,
				})
				matLabel := foundationCopy(locale, "MaterialSolid")
				if s.currentAppearanceOptions().PanelMaterial == theme.PanelTranslucent &&
					tok.Mode != theme.AppearanceBlack && !c.Preferences().ReduceTransparency {
					matLabel = foundationCopy(locale, "MaterialTranslucent")
				}
				ui.Row(c.Key("sandbox-panel-chip")).Padding(2, 7).Radius(tok.Radius.Small).
					Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Subtle).AlignItems(ui.Center).Children(func() {
					ui.Text(c, matLabel).FontSize(tok.Typography.Micro).TextColor(tok.Text.Secondary).SingleLine()
				})
			})

			ui.Row(c.Key("sandbox-actions")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
				button.Button(c.Key("sandbox-primary"), text("appearanceSandboxPrimary"), button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Small},
				})
				button.Button(c.Key("sandbox-secondary"), text("appearanceSandboxSecondary"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				})
			})
		})

		// Right column: 2-line Markdown reading excerpt + inline code + mini composer strip edge.
		right := ui.Column(c.Key("sandbox-right")).MinWidth(0).Gap(8).Padding(10, 12).Justify(ui.SpaceBetween).
			Radius(tok.Radius.Card).Background(tok.Surface.Subtle).Border(theme.BorderWidthBase, tok.Border.Hairline)
		if stacked {
			right.FillWidth()
		} else {
			right.Grow(1)
		}
		right.Children(func() {
			uimarkdown.MarkdownReader(c.Key("sandbox-md"), &d.previewMarkdown, text("appearanceSandboxMarkdown"), uimarkdown.MarkdownReaderOptions{
				Style:      s.codeStyle,
				HideHeader: true,
			})

			widthBadge := "680 / 680"
			switch s.effectiveReadingWidth() {
			case "wide":
				widthBadge = "960 / 960"
			case "full":
				widthBadge = text("appearanceSandboxFullCap")
			}
			fpsBadge := text("appearanceFPSAutoShort")
			if s.motionPolicy.ReduceMotion {
				fpsBadge = text("appearanceMotionReducedShort")
			} else if s.motionPolicy.MaxFPS > 0 {
				fpsBadge = fmt.Sprintf("%d FPS", int(s.motionPolicy.MaxFPS))
			}

			ui.Row(c.Key("sandbox-composer")).FillWidth().MinWidth(0).Padding(6, 10).Gap(8).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Radius(tok.Radius.Panel).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Control).Children(func() {
				ui.Text(c, text("appearanceSandboxComposerHint")).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, widthBadge).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
						FontFeatures("tnum").TextColor(tok.Text.Secondary).SingleLine()
					ui.Text(c, "·").FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
					ui.Text(c, fpsBadge).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
						FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine()
				})
			})
		})
	})
}

const appearanceSettingsExampleCode = `// Retain host appearance options, motion policy, zoom, and slider edits outside View.
app := theme.NewAppearance(m.AppearanceOpts)
app.Theme.TooltipDelay = m.TooltipDelay

c.SetZoom(m.Zoom)
theme.Adopt(c, app)
motion.Adopt(c, m.MotionPolicy)

// Register window zoom shortcuts using theme.StepZoom.
c.OnWindowShortcut(ui.Cmd, ui.KeyEqual, func() { m.Zoom = theme.StepZoom(m.Zoom, 1) })
c.OnWindowShortcut(ui.Cmd, ui.KeyMinus, func() { m.Zoom = theme.StepZoom(m.Zoom, -1) })
c.OnWindowShortcut(ui.Cmd, ui.Key0, func() { m.Zoom = 1 })

settings.Page(c, settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
    settings.Section(c.Key("theme-sec"), settings.SectionOptions{Title: "Theme, Color & Shape"}, func(sc *settings.Scope) {
        sc.TintRow(c.Key("global-tint"), &m.TintEdit, &m.AppearanceOpts.Tint, settings.TintRowOptions{
            Global:   true,
            OnCommit: m.rebuildAppearance,
            OnReset:  m.rebuildAppearance,
        })
    })
})`

func appearanceSettingsCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_settings_appearance_name")
	purpose := galleryText("zh-Hans", "catalog_settings_appearance_purpose")
	return CatalogEntry{
		Index:            appearanceSettingsIndex,
		ID:               appearanceSettingsID,
		Name:             name,
		ShortName:        name,
		Purpose:          purpose,
		NavigationGroup:  "基础控件",
		NavigationModule: "设置原语",
		Category:         "容器与布局",
		Topic:            "settings",
		sourceFile:       "appearance_settings.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		customPhoneFrame: true,
		frame:            scrollFrame,
		sections: func(s *State) []documentSection {
			return []documentSection{{
				ID:    "usage",
				Title: galleryText(s.locale, "appearancePageTitle"),
				Body: func(c *ui.Context, width float32) {
					code := ""
					if !s.Browser.ModuleStageOnly {
						code = appearanceSettingsExampleCode
					}
					s.documentExample(c, documentExampleOptions{
						ID:    appearanceSettingsID,
						Label: galleryText(c.Locale(), "appearancePageTitle"),
						Code:  code,
						Preview: func() {
							s.renderAppearanceSettingsPage(c, width)
						},
					})
				},
			}}
		},
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderAppearanceSettingsPage(c, size.ContentWidth)
		},
	}
}
