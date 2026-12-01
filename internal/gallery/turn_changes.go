package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

const turnChangesID = "turn-changes-card"

const (
	turnChangesScenarioCompact = iota
	turnChangesScenarioLarge
	turnChangesScenarioSpecial
)

type turnChangesCodeKey struct {
	Language       string
	Scenario       int
	HideFileIcons  bool
	HideKindBadges bool
	BadgeTintPct   int
	FoldLimit      bool
	Narrow         bool
}

type turnChangesSampleFile struct {
	id, path, prevPath string
	kind               diffviewer.FileChangeKind
	stats              diffviewer.DiffStatsOptions
	language           string
	oldSrc, newSrc     string
}

type turnChangesDrawerState struct {
	open       bool
	mode       string // "diff" or "source"
	allMode    bool
	selectedID string
	path       string
	language   string
	stats      diffviewer.DiffStatsOptions
	scroll     ui.ScrollState
	diffState  *editor.DiffState
	sourceText string
	sourceCode codeblock.State
}

type turnChangesDemo struct {
	Scenario       int
	HideFileIcons  bool
	HideKindBadges bool
	BadgeTintPct   float64
	TintEdit       settings.SliderEdit
	FoldLimit      bool
	Narrow         bool
	Feedback       string
	Card           diffviewer.TurnChangesState
	Drawer         turnChangesDrawerState
	inlineDiffs    map[string]*editor.DiffState
	seeded         bool
	code           exampleCodeCache[turnChangesCodeKey]
}

type turnChangesFamily struct {
	Form, Module, Preview turnChangesDemo
}

func turnChangesCopy(locale, key string) string {
	return galleryText(locale, "turnChanges"+key)
}

func (d *turnChangesDemo) ensureInit(preview bool) {
	if d.seeded {
		return
	}
	d.seeded = true
	d.FoldLimit = true
	d.BadgeTintPct = float64(theme.DefaultTintPercent)
	d.inlineDiffs = make(map[string]*editor.DiffState)
	if preview {
		d.Card.Expanded = true
	}
}

func (d *turnChangesDemo) inlineDiff(sample turnChangesSampleFile) *editor.DiffState {
	if sample.oldSrc == "" && sample.newSrc == "" {
		return nil
	}
	if d.inlineDiffs == nil {
		d.inlineDiffs = make(map[string]*editor.DiffState)
	}
	if existing := d.inlineDiffs[sample.id]; existing != nil {
		return existing
	}
	ds := &editor.DiffState{
		Old:            editor.NewBuffer(sample.oldSrc),
		New:            editor.NewBuffer(sample.newSrc),
		Layout:         editor.DiffUnified,
		ContextLines:   2,
		KeepScrollbars: true,
	}
	if sample.language != "" {
		if lang := editor.LanguageNamed(sample.language); lang != nil {
			ds.Old.SetLanguage(lang)
			ds.New.SetLanguage(lang)
		}
	}
	d.inlineDiffs[sample.id] = ds
	return ds
}

func (d *turnChangesDemo) openDrawer(sample turnChangesSampleFile, mode string, allMode bool) {
	d.Drawer.open = true
	d.Drawer.allMode = allMode
	d.Drawer.selectedID = sample.id
	d.Drawer.path = sample.path
	d.Drawer.language = sample.language
	d.Drawer.stats = sample.stats
	d.Drawer.sourceText = sample.newSrc
	if d.Drawer.sourceText == "" {
		d.Drawer.sourceText = sample.oldSrc
	}
	d.Drawer.sourceCode.LineNumbers = true
	if sample.oldSrc != "" || sample.newSrc != "" {
		ds := &editor.DiffState{
			Old:            editor.NewBuffer(sample.oldSrc),
			New:            editor.NewBuffer(sample.newSrc),
			Layout:         editor.DiffSplit,
			ContextLines:   3,
			KeepScrollbars: true,
		}
		if sample.language != "" {
			if lang := editor.LanguageNamed(sample.language); lang != nil {
				ds.Old.SetLanguage(lang)
				ds.New.SetLanguage(lang)
			}
		}
		d.Drawer.diffState = ds
	} else {
		d.Drawer.diffState = nil
	}
	if mode == "source" && d.Drawer.sourceText != "" {
		d.Drawer.mode = "source"
	} else if d.Drawer.diffState != nil {
		d.Drawer.mode = "diff"
	} else {
		d.Drawer.mode = "source"
	}
}

func turnChangesCompactSamples() []turnChangesSampleFile {
	return []turnChangesSampleFile{
		{
			id:       "turn_changes.go",
			path:     "ui/diffviewer/turn_changes.go",
			kind:     diffviewer.FileAdded,
			stats:    diffviewer.DiffStatsOptions{Added: 42, Deleted: 0, Status: diffviewer.StatsComplete},
			language: "go",
			oldSrc:   "",
			newSrc:   "package diffviewer\n\n// TurnChangesState keeps disclosure state for one summary card.\ntype TurnChangesState struct {\n\tExpanded     bool\n\tShowAll      bool\n\tExpandedFile map[string]bool\n}\n\nfunc (s *TurnChangesState) ToggleFile(id string) {\n\ts.SetFileExpanded(id, !s.FileExpanded(id))\n}\n",
		},
		{
			id:       "viewer.go",
			path:     "ui/diffviewer/viewer.go",
			kind:     diffviewer.FileModified,
			stats:    diffviewer.DiffStatsOptions{Added: 12, Deleted: 5, Status: diffviewer.StatsComplete},
			language: "go",
			oldSrc:   "package diffviewer\n\nfunc defaultHeight(h float32) float32 {\n\tif h <= 0 {\n\t\treturn 340\n\t}\n\treturn h\n}\n",
			newSrc:   "package diffviewer\n\nimport \"math\"\n\nfunc defaultHeight(h float32) float32 {\n\tif !(h > 0) || math.IsInf(float64(h), 0) {\n\t\treturn 340\n\t}\n\treturn h\n}\n",
		},
		{
			id:       "turn_changes_path.go",
			path:     "ui/diffviewer/turn_changes_path.go",
			kind:     diffviewer.FileModified,
			stats:    diffviewer.DiffStatsOptions{Added: 9, Deleted: 3, Status: diffviewer.StatsComplete},
			language: "go",
			oldSrc:   "package diffviewer\n\nfunc splitPath(p string) (string, string) {\n\treturn p, \"\"\n}\n",
			newSrc:   "package diffviewer\n\nimport \"strings\"\n\nfunc splitPath(p string) (name, dir string) {\n\tidx := strings.LastIndexByte(p, '/')\n\tif idx < 0 {\n\t\treturn p, \"\"\n\t}\n\treturn p[idx+1:], p[:idx]\n}\n",
		},
		{
			id:       "diff-viewer.md",
			path:     "docs/components/diff-viewer.md",
			kind:     diffviewer.FileModified,
			stats:    diffviewer.DiffStatsOptions{Added: 16, Deleted: 2, Status: diffviewer.StatsComplete},
			language: "markdown",
			oldSrc:   "# Diff Viewer\n\n`diffviewer.DiffViewer` renders split and unified comparisons.\n",
			newSrc:   "# Diff Viewer\n\n`diffviewer.DiffViewer` renders split and unified comparisons.\n\n## Turn changes summary card\n\n`diffviewer.TurnChanges` summarizes files touched during a turn and expands compact unified previews in place.\n",
		},
	}
}

func turnChangesLargeSamples() []turnChangesSampleFile {
	// Ordered with the most recently updated files first.
	base := turnChangesCompactSamples()
	extra := []struct {
		path     string
		lang     string
		kind     diffviewer.FileChangeKind
		added    uint64
		deleted  uint64
		prevPath string
	}{
		{"internal/session/runtime/turn_tracker.go", "go", diffviewer.FileModified, 38, 11, ""},
		{"internal/session/runtime/snapshot_index.go", "go", diffviewer.FileAdded, 64, 0, ""},
		{"ui/sidebar/workspace_tree.go", "go", diffviewer.FileModified, 24, 9, ""},
		{"ui/working/round.go", "go", diffviewer.FileModified, 15, 4, ""},
		{"ui/theme/recipes.go", "go", diffviewer.FileModified, 11, 6, ""},
		{"ui/card/expandable.go", "go", diffviewer.FileModified, 7, 3, ""},
		{"internal/gallery/locales/zh-Hans.json", "json", diffviewer.FileModified, 26, 2, ""},
		{"internal/gallery/locales/en.json", "json", diffviewer.FileModified, 26, 2, ""},
		{"web/styles/surface_tokens.css", "css", diffviewer.FileModified, 19, 8, ""},
		{"scripts/check-locales.py", "python", diffviewer.FileModified, 12, 4, ""},
		{"tests/diffviewer/turn_changes_test.go", "go", diffviewer.FileAdded, 94, 0, ""},
		{"internal/session/legacy/summary_old.go", "go", diffviewer.FileDeleted, 0, 41, ""},
		{"internal/session/runtime/change_feed.go", "go", diffviewer.FileRenamed, 14, 5, "internal/session/runtime/feed.go"},
		{"README.md", "markdown", diffviewer.FileModified, 6, 2, ""},
	}
	out := make([]turnChangesSampleFile, 0, len(base)+len(extra))
	out = append(out, base...)
	for i, item := range extra {
		oldSrc := fmt.Sprintf("// Snapshot before turn update %d\n// File: %s\nconst version = 1\n", i+1, item.path)
		newSrc := fmt.Sprintf("// Snapshot after turn update %d\n// File: %s\nconst version = 2\nconst verified = true\n", i+1, item.path)
		if item.kind == diffviewer.FileAdded {
			oldSrc = ""
		} else if item.kind == diffviewer.FileDeleted {
			newSrc = ""
		}
		out = append(out, turnChangesSampleFile{
			id:       item.path,
			path:     item.path,
			prevPath: item.prevPath,
			kind:     item.kind,
			stats:    diffviewer.DiffStatsOptions{Added: item.added, Deleted: item.deleted, Status: diffviewer.StatsComplete},
			language: item.lang,
			oldSrc:   oldSrc,
			newSrc:   newSrc,
		})
	}
	return out
}

func turnChangesSpecialSamples() []turnChangesSampleFile {
	return []turnChangesSampleFile{
		{
			id:       "special-added",
			path:     "ui/diffviewer/turn_changes_row.go",
			kind:     diffviewer.FileAdded,
			stats:    diffviewer.DiffStatsOptions{Added: 128, Deleted: 0, Status: diffviewer.StatsComplete},
			language: "go",
			oldSrc:   "",
			newSrc:   "package diffviewer\n\n// renderTurnChangesRow renders one file entry and its optional inline preview.\nfunc rowHeight() float32 { return 34 }\n",
		},
		{
			id:       "special-renamed",
			path:     "internal/workbench/panels/diff_summary_card.go",
			prevPath: "internal/workbench/panels/changes_box.go",
			kind:     diffviewer.FileRenamed,
			stats:    diffviewer.DiffStatsOptions{Added: 19, Deleted: 7, Status: diffviewer.StatsComplete},
			language: "go",
			oldSrc:   "package panels\n\ntype ChangesBox struct{}\n",
			newSrc:   "package panels\n\ntype DiffSummaryCard struct {\n\tExpanded bool\n}\n",
		},
		{
			id:       "special-deleted",
			path:     "internal/workbench/legacy/old_footer.go",
			kind:     diffviewer.FileDeleted,
			stats:    diffviewer.DiffStatsOptions{Added: 0, Deleted: 53, Status: diffviewer.StatsComplete},
			language: "go",
			oldSrc:   "package legacy\n\n// OldFooter has been replaced by TurnChanges.\ntype OldFooter struct{}\n",
			newSrc:   "",
		},
		{
			id:    "special-binary",
			path:  "assets/icons/turn-changes-preview.png",
			kind:  diffviewer.FileAdded,
			stats: diffviewer.DiffStatsOptions{Status: diffviewer.StatsBinary},
		},
		{
			id:       "special-partial",
			path:     "internal/generated/catalog_snapshot.json",
			kind:     diffviewer.FileModified,
			stats:    diffviewer.DiffStatsOptions{Added: 340, Deleted: 120, Status: diffviewer.StatsPartial},
			language: "json",
			oldSrc:   "{\n  \"version\": 1\n}\n",
			newSrc:   "{\n  \"version\": 2,\n  \"entries\": 532\n}\n",
		},
		{
			id:    "special-pending",
			path:  "dist/bundle/worker.wasm",
			kind:  diffviewer.FileModified,
			stats: diffviewer.DiffStatsOptions{Status: diffviewer.StatsPending},
		},
	}
}

func (d *turnChangesDemo) samples() []turnChangesSampleFile {
	switch d.Scenario {
	case turnChangesScenarioLarge:
		return turnChangesLargeSamples()
	case turnChangesScenarioSpecial:
		return turnChangesSpecialSamples()
	default:
		return turnChangesCompactSamples()
	}
}

func (d *turnChangesDemo) roundFooterSnapshot(locale string) working.MetricsSnapshot {
	ref := working.MetricsRef{Session: "turn-demo", Thread: "main", Round: "12", Window: "turn-changes"}
	return working.MetricsSnapshot{
		Ref:      ref,
		Terminal: true,
		Outcome:  workCopy(locale, "Completed"),
		Source:   workCopy(locale, "SampleSource"),
		Coverage: workCopy(locale, "SampleCoverage"),
		Observed: "2026-11-30T21:20:00+08:00",
		Metrics: []working.Metric{
			{ID: "model", Label: workCopy(locale, "Metric1"), Value: "Sol", Known: true, Group: workCopy(locale, "GroupIdentity")},
			{ID: "thinking", Label: workCopy(locale, "Metric2"), Value: "high", Known: true, Group: workCopy(locale, "GroupIdentity")},
			{ID: "elapsed", Label: workCopy(locale, "Metric3"), Value: "2m 18s", Compact: "2m 18s", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "total", Label: workCopy(locale, "Metric4"), Value: "31,400", Compact: "31.4k", Unit: "Token", Known: true, Group: workCopy(locale, "GroupReadings")},
			{ID: "hit", Label: workCopy(locale, "Metric6"), Value: "88.4", Compact: "88.4", Unit: "%", Known: true, Group: workCopy(locale, "GroupQuality")},
		},
	}
}

func renderTurnChanges(c *ui.Context, d *turnChangesDemo, compactPreview bool) {
	d.ensureInit(compactPreview)
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	samples := d.samples()
	if compactPreview && len(samples) > 3 {
		samples = samples[:3]
	}

	sampleByID := make(map[string]turnChangesSampleFile, len(samples))
	files := make([]diffviewer.FileChange, len(samples))
	for i, sample := range samples {
		sampleByID[sample.id] = sample
		var diffState *editor.DiffState
		if !compactPreview {
			diffState = d.inlineDiff(sample)
		}
		files[i] = diffviewer.FileChange{
			ID:           sample.id,
			Path:         sample.path,
			PreviousPath: sample.prevPath,
			Kind:         sample.kind,
			Stats:        sample.stats,
			Diff:         diffState,
		}
	}

	limit := 0
	if d.FoldLimit && !compactPreview {
		limit = 5
	}
	maxW := float32(760)
	if d.Narrow {
		maxW = 390
	}

	wrap := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	if !compactPreview {
		wrap.MaxWidth(maxW)
	}
	wrap.Children(func() {
		if !compactPreview {
			ui.Column(c.Key("reply")).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				ui.Text(c, turnChangesCopy(locale, "ReplyLead")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(tok.Text.Primary)
				ui.Text(c, turnChangesCopy(locale, "ReplyBody")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(tok.Text.Secondary)
			})
		}

		liveTint := d.TintEdit.Preview(d.BadgeTintPct)
		opts := diffviewer.TurnChangesOptions{
			VisibleLimit:   limit,
			HideFileIcons:  d.HideFileIcons,
			HideKindBadges: d.HideKindBadges,
			BadgeTint:      theme.TintPercent(float32(liveTint)),
			PreviewHeight:  200,
			ReduceMotion:   compactPreview,
		}
		if !compactPreview {
			opts.OnOpenDiff = func(f diffviewer.FileChange) {
				if sample, ok := sampleByID[f.ID]; ok {
					d.openDrawer(sample, "diff", false)
				}
				d.Feedback = galleryText(locale, "turnChangesFeedbackDiff", map[string]any{"path": f.Path})
			}
			opts.OnOpenFile = func(f diffviewer.FileChange) {
				if sample, ok := sampleByID[f.ID]; ok {
					d.openDrawer(sample, "source", false)
				}
				d.Feedback = galleryText(locale, "turnChangesFeedbackFile", map[string]any{"path": f.Path})
			}
			opts.OnOpenAll = func() {
				if len(samples) > 0 {
					d.openDrawer(samples[0], "diff", true)
				}
				d.Feedback = galleryText(locale, "turnChangesFeedbackAll", map[string]any{"count": len(samples)})
			}
		}
		diffviewer.TurnChanges(c.Key("summary-card"), &d.Card, files, opts)

		if !compactPreview {
			snap := d.roundFooterSnapshot(locale)
			working.RoundMetrics(c, working.MetricsOptions{
				Snapshot: snap,
				Slot:     snap.Ref,
				Actions: func() {
					style := button.Style{Size: button.Small, Variant: button.Quiet}
					c.Key("turn-copy")
					button.CopyButton(c, roundMetricsCopy(locale, "ActionCopy"), turnChangesCopy(locale, "ReplyLead"), button.CopyButtonOptions{Style: style, ExpandLabel: true})
				},
			})
			if d.Feedback != "" {
				ui.Text(c, d.Feedback).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
			}
			d.renderDrawer(c, locale, samples)
		}
	})
}

func turnChangesSampleBase(path string) string {
	if idx := strings.LastIndexByte(path, '/'); idx >= 0 && idx+1 < len(path) {
		return path[idx+1:]
	}
	return path
}

func (d *turnChangesDemo) renderDrawer(c *ui.Context, locale string, samples []turnChangesSampleFile) {
	if d.Drawer.open && d.Drawer.allMode && len(samples) > 0 {
		found := false
		for _, sample := range samples {
			if sample.id == d.Drawer.selectedID {
				found = true
				break
			}
		}
		if !found {
			d.openDrawer(samples[0], d.Drawer.mode, true)
		}
	}
	desc := turnChangesCopy(locale, "DrawerDiff")
	if d.Drawer.allMode {
		desc = turnChangesCopy(locale, "DrawerAll")
	} else if d.Drawer.mode == "source" {
		desc = turnChangesCopy(locale, "DrawerSource")
	}
	surface.Drawer(c.Key("turn-changes-drawer"), &d.Drawer.open, surface.DrawerOptions{
		Title:       d.Drawer.path,
		Description: desc,
		Side:        surface.DrawerRight,
		Width:       640,
	}, func() {
		tok := theme.TokensFor(c.Theme())
		if d.Drawer.allMode && len(samples) > 1 {
			ui.Row(c.Key("drawer-files")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
				for _, sample := range samples {
					item := sample
					active := item.id == d.Drawer.selectedID
					variant := button.Quiet
					if active {
						variant = button.Neutral
					}
					button.Button(c.Key(item.id), turnChangesSampleBase(item.path), button.Options{
						Style: button.Style{Size: button.Small, Variant: variant},
					}).Label(item.path).Checked(active).Tooltip(item.path).OnClick(func() {
						d.openDrawer(item, d.Drawer.mode, true)
					})
				}
			})
		}
		hasDiff := d.Drawer.diffState != nil
		hasSource := d.Drawer.sourceText != ""
		ui.Row(c.Key("drawer-bar")).FillWidth().MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
			if hasDiff && hasSource {
				segmented.Segmented(c.Key("drawer-mode"), &d.Drawer.mode, []segmented.SegmentOption{
					{ID: "diff", Label: turnChangesCopy(locale, "DrawerDiff")},
					{ID: "source", Label: turnChangesCopy(locale, "DrawerSource")},
				}, segmented.Options{Size: button.Small, Label: desc})
			} else {
				ui.Text(c, desc).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted)
			}
			ui.Spacer(c)
			diffviewer.DiffStats(c.Key("drawer-stats"), d.Drawer.stats)
		})
		ui.Text(c, turnChangesCopy(locale, "DrawerHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).LineHeight(1.5)
		if d.Drawer.mode == "diff" && hasDiff {
			diffviewer.DiffViewer(c.Key("drawer-diff"), d.Drawer.diffState, diffviewer.Options{
				Title:    d.Drawer.path,
				OldTitle: "before",
				NewTitle: "after",
				Height:   440,
				Controls: true,
				CopyNew:  true,
			})
		} else if hasSource {
			codeblock.CodeBlock(c.Key("drawer-source"), &d.Drawer.sourceCode, d.Drawer.sourceText, codeblock.Options{
				Title:     d.Drawer.path,
				Language:  d.Drawer.language,
				Controls:  true,
				Copy:      true,
				MaxHeight: 440,
			})
		} else {
			ui.Text(c, turnChangesCopy(locale, "PreviewFallback")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(tok.Text.Muted)
		}
	}, nil, &d.Drawer.scroll)
}

func (d *turnChangesDemo) settings(c *ui.Context) {
	locale := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		workingSettingGroup(c, turnChangesCopy(locale, "ScenarioSettings"), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				for _, sc := range []struct {
					id  int
					key string
				}{
					{turnChangesScenarioCompact, "ScenarioCompact"},
					{turnChangesScenarioLarge, "ScenarioLarge"},
					{turnChangesScenarioSpecial, "ScenarioSpecial"},
				} {
					c.Key(sc.key)
					id := sc.id
					workingChoice(c, turnChangesCopy(locale, sc.key), d.Scenario == id, func() {
						d.Scenario = id
						d.Card.ShowAll = false
						d.Card.CollapseFiles()
						d.Feedback = ""
					})
				}
			})
		})
		workingSettingGroup(c, turnChangesCopy(locale, "IconSettings"), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				c.Key("icons-show")
				workingChoice(c, turnChangesCopy(locale, "IconsShow"), !d.HideFileIcons, func() { d.HideFileIcons = false })
				c.Key("icons-hide")
				workingChoice(c, turnChangesCopy(locale, "IconsHide"), d.HideFileIcons, func() { d.HideFileIcons = true })
				c.Key("badges-show")
				workingChoice(c, turnChangesCopy(locale, "BadgeShow"), !d.HideKindBadges, func() { d.HideKindBadges = false })
				c.Key("badges-hide")
				workingChoice(c, turnChangesCopy(locale, "BadgeHide"), d.HideKindBadges, func() { d.HideKindBadges = true })
			})
		})
		defaultTint := float64(theme.DefaultTintPercent)
		liveTint := d.TintEdit.Preview(d.BadgeTintPct)
		modified := math.Round(d.BadgeTintPct) != defaultTint
		modCount := 0
		if modified {
			modCount = 1
		}
		settings.Section(c.Key("turn-changes-tint-section"), settings.SectionOptions{
			Title:         turnChangesCopy(locale, "BadgeSettings"),
			ModifiedCount: modCount,
			OnReset:       func() { d.BadgeTintPct = defaultTint },
		}, func(sc *settings.Scope) {
			pct := int(math.Round(liveTint))
			sc.StackedRow(c.Key("badge-tint-intensity"), settings.StackedRowOptions{
				Title:       turnChangesCopy(locale, "BadgeTintLabel"),
				Description: turnChangesCopy(locale, "BadgeTintDesc"),
				Value:       fmt.Sprintf("%d%%", pct),
				Modified:    modified,
				OnReset:     func() { d.BadgeTintPct = defaultTint },
			}, func() {
				d.TintEdit.ElasticSlider(c.Key("badge-tint-slider"), &d.BadgeTintPct, 0, 100, slider.ElasticSliderOptions{
					Label: turnChangesCopy(locale, "BadgeTintLabel"),
					Step:  5,
					Slim:  true,
				}).Disabled(d.HideKindBadges)
				scaleInk := theme.TokensFor(c.Theme()).Text.Muted
				ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, galleryText(locale, "projectNavWorkbenchBadgeTintMono")).FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
					ui.Text(c, galleryText(locale, "bubbleInlineTintDefault")).FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
					ui.Text(c, galleryText(locale, "callIconIntensityVivid")+" 100%").FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
				})
			})
		})
		workingSettingGroup(c, turnChangesCopy(locale, "LimitSettings"), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				c.Key("limit-5")
				workingChoice(c, turnChangesCopy(locale, "Limit5"), d.FoldLimit, func() {
					d.FoldLimit = true
					d.Card.ShowAll = false
				})
				c.Key("limit-all")
				workingChoice(c, turnChangesCopy(locale, "LimitAll"), !d.FoldLimit, func() {
					d.FoldLimit = false
				})
			})
		})
		workingSettingGroup(c, turnChangesCopy(locale, "WidthSettings"), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				c.Key("width-regular")
				workingChoice(c, turnChangesCopy(locale, "WidthRegular"), !d.Narrow, func() { d.Narrow = false })
				c.Key("width-narrow")
				workingChoice(c, turnChangesCopy(locale, "WidthNarrow"), d.Narrow, func() { d.Narrow = true })
			})
		})
	})
}

func (d *turnChangesDemo) source(locale string) string {
	d.ensureInit(false)
	tintPct := int(math.Round(d.TintEdit.Preview(d.BadgeTintPct)))
	return d.code.get(turnChangesCodeKey{
		Language:       locale,
		Scenario:       d.Scenario,
		HideFileIcons:  d.HideFileIcons,
		HideKindBadges: d.HideKindBadges,
		BadgeTintPct:   tintPct,
		FoldLimit:      d.FoldLimit,
		Narrow:         d.Narrow,
	}, func() string {
		limit := 0
		if d.FoldLimit {
			limit = 5
		}
		var b strings.Builder
		b.WriteString("// Retain card state and optional inline DiffState per turn outside View.\n")
		b.WriteString("var summaryState diffviewer.TurnChangesState // zero value starts collapsed\n")
		b.WriteString("inlineDiff := &editor.DiffState{\n")
		b.WriteString("    Old: editor.NewBuffer(oldSource), New: editor.NewBuffer(newSource),\n")
		b.WriteString("    Layout: editor.DiffUnified, ContextLines: 2, KeepScrollbars: true,\n")
		b.WriteString("}\n\n")
		b.WriteString("files := []diffviewer.FileChange{\n")
		b.WriteString("    {\n")
		b.WriteString("        ID: \"turn_changes.go\", Path: \"ui/diffviewer/turn_changes.go\",\n")
		b.WriteString("        Kind: diffviewer.FileAdded,\n")
		b.WriteString("        Stats: diffviewer.DiffStatsOptions{Added: 42, Deleted: 0, Status: diffviewer.StatsComplete},\n")
		b.WriteString("        Diff: inlineDiff,\n")
		b.WriteString("    },\n")
		b.WriteString("    {\n")
		b.WriteString("        ID: \"viewer.go\", Path: \"ui/diffviewer/viewer.go\",\n")
		b.WriteString("        Stats: diffviewer.DiffStatsOptions{Added: 12, Deleted: 5, Status: diffviewer.StatsComplete},\n")
		b.WriteString("    },\n")
		b.WriteString("}\n\n")
		b.WriteString("diffviewer.TurnChanges(c.Key(\"turn-12\"), &summaryState, files, diffviewer.TurnChangesOptions{\n")
		fmt.Fprintf(&b, "    VisibleLimit:   %d,\n", limit)
		fmt.Fprintf(&b, "    HideFileIcons:  %t,\n", d.HideFileIcons)
		if d.HideKindBadges {
			b.WriteString("    HideKindBadges: true,\n")
		} else {
			fmt.Fprintf(&b, "    BadgeTint:      theme.TintPercent(%d),\n", tintPct)
		}
		b.WriteString("    PreviewHeight:  200,\n")
		b.WriteString("    OnOpenDiff:     openFullDiffPanel,\n")
		b.WriteString("    OnOpenFile:     openSourceFile,\n")
		b.WriteString("    OnOpenAll:      openAllTurnDiffs,\n")
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) turnChangesSections() []documentSection {
	d := &s.TurnChanges.Form
	if s.Browser.ModuleStageOnly {
		d = &s.TurnChanges.Module
	}
	return []documentSection{
		{ID: "usage", Title: turnChangesCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, turnChangesCopy(c.Locale(), "Description")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(theme.TokensOf(c).Text.Secondary)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    turnChangesID,
				Label: turnChangesCopy(c.Locale(), "Title"),
				Code:  d.source(c.Locale()),
				Preview: func() {
					renderTurnChanges(c, d, false)
				},
				Settings: func() { d.settings(c) },
			})
		}},
		{ID: "contract", Title: workCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, turnChangesCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func turnChangesCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            818,
		NavigationOrder:  1,
		ID:               turnChangesID,
		Name:             turnChangesCopy("zh-Hans", "Title"),
		ShortName:        turnChangesCopy("zh-Hans", "Title"),
		Purpose:          turnChangesCopy("zh-Hans", "Purpose"),
		PurposeKey:       "turnChangesPurpose",
		NavigationGroup:  "AI 组件",
		NavigationModule: "回合变更",
		Category:         "Mila 专用组合",
		Topic:            "turn-changes",
		sourceFile:       "turn_changes.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.turnChangesSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.turnChangesSections() },
	}
}
