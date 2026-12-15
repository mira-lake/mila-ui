package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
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
	BadgeTint      theme.Tint
	FoldLimit      bool
}

type turnChangesSampleFile struct {
	id, path, prevPath string
	kind               diffviewer.FileChangeKind
	stats              diffviewer.DiffCounts
	language           string
	oldSrc, newSrc     string
}

type turnChangesDrawerState struct {
	open, allMode *ui.Signal[bool]
	mode          *ui.Signal[string]
	selected      *ui.Signal[*turnDrawerFile]
	scroll        *ui.ScrollState
}

type turnDrawerFile struct {
	turnChangesSampleFile
	diff   *editor.DiffState
	source string
	code   codeblock.State
}

type turnChangesDemo struct {
	Scenario                                 *ui.Signal[int]
	HideFileIcons, HideKindBadges, FoldLimit *ui.Signal[bool]
	BadgeTint                                *ui.Signal[theme.Tint]
	TintEdit                                 settings.SliderEdit
	Feedback                                 *ui.Signal[string]
	Card                                     diffviewer.TurnChangesState
	Drawer                                   *turnChangesDrawerState
	samplesByScenario                        [turnChangesScenarioSpecial + 1][]turnChangesSampleFile
	inlineDiffs                              map[string]*editor.DiffState
	code                                     exampleCodeCache
}

type turnChangesFamily struct {
	Form, Module, Preview turnChangesDemo
}

func turnChangesCopy(locale, key string) string {
	return galleryText(locale, "turnChanges"+key)
}

func (d *turnChangesDemo) ensureInit(preview bool) {
	if d.Scenario != nil {
		return
	}
	d.Scenario = ui.NewSignal(turnChangesScenarioCompact)
	d.HideFileIcons, d.HideKindBadges, d.FoldLimit = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	d.BadgeTint = ui.NewSignal(theme.Tint{})
	d.Feedback = ui.NewSignal("")
	d.inlineDiffs = make(map[string]*editor.DiffState)
	d.Card.Expanded = preview
}

func (sample turnChangesSampleFile) diff(layout editor.DiffLayout, context int) *editor.DiffState {
	if sample.oldSrc == "" && sample.newSrc == "" {
		return nil
	}
	ds := &editor.DiffState{
		Old: editor.NewBuffer(sample.oldSrc), New: editor.NewBuffer(sample.newSrc),
		Layout: layout, ContextLines: context, KeepScrollbars: true,
	}
	if lang := editor.LanguageNamed(sample.language); lang != nil {
		ds.Old.SetLanguage(lang)
		ds.New.SetLanguage(lang)
	}
	return ds
}

func (d *turnChangesDemo) inlineDiff(sample turnChangesSampleFile) *editor.DiffState {
	if ds, ok := d.inlineDiffs[sample.id]; ok {
		return ds
	}
	ds := sample.diff(editor.DiffUnified, 2)
	d.inlineDiffs[sample.id] = ds
	return ds
}

func (d *turnChangesDrawerState) show(sample turnChangesSampleFile, mode string, all bool) {
	file := &turnDrawerFile{turnChangesSampleFile: sample, source: sample.newSrc, diff: sample.diff(editor.DiffSplit, 3)}
	if file.source == "" {
		file.source = sample.oldSrc
	}
	file.code.SetLineNumbers(true)
	if file.diff == nil {
		mode = "source"
	}
	d.allMode.Set(all)
	d.mode.Set(mode)
	d.selected.Set(file)
	d.scroll.ScrollTo(0, 0)
	d.open.Set(true)
}

func turnChangesCompleteStats(oldSrc, newSrc string) diffviewer.DiffCounts {
	ds := editor.DiffState{Old: editor.NewBuffer(oldSrc), New: editor.NewBuffer(newSrc)}
	added, deleted := ds.Stats()
	return diffviewer.DiffCounts{Added: uint64(added), Deleted: uint64(deleted), Status: diffviewer.StatsComplete}
}

func turnChangesCompactSamples() []turnChangesSampleFile {
	files := []turnChangesSampleFile{
		{
			id:       "turn_changes.go",
			path:     "ui/diffviewer/turn_changes.go",
			kind:     diffviewer.FileAdded,
			language: "go",
			oldSrc:   "",
			newSrc:   "package diffviewer\n\n// TurnChangesState keeps disclosure state for one summary card.\ntype TurnChangesState struct {\n\tExpanded     bool\n\tShowAll      bool\n\tExpandedFile map[string]bool\n}\n\nfunc (s *TurnChangesState) ToggleFile(id string) {\n\ts.SetFileExpanded(id, !s.FileExpanded(id))\n}\n",
		},
		{
			id:       "viewer.go",
			path:     "ui/diffviewer/viewer.go",
			kind:     diffviewer.FileModified,
			language: "go",
			oldSrc:   "package diffviewer\n\nfunc defaultHeight(h float32) float32 {\n\tif h <= 0 {\n\t\treturn 340\n\t}\n\treturn h\n}\n",
			newSrc:   "package diffviewer\n\nimport \"math\"\n\nfunc defaultHeight(h float32) float32 {\n\tif !(h > 0) || math.IsInf(float64(h), 0) {\n\t\treturn 340\n\t}\n\treturn h\n}\n",
		},
		{
			id:       "turn_changes_path.go",
			path:     "ui/diffviewer/turn_changes_path.go",
			kind:     diffviewer.FileModified,
			language: "go",
			oldSrc:   "package diffviewer\n\nfunc splitPath(p string) (string, string) {\n\treturn p, \"\"\n}\n",
			newSrc:   "package diffviewer\n\nimport \"strings\"\n\nfunc splitPath(p string) (name, dir string) {\n\tidx := strings.LastIndexByte(p, '/')\n\tif idx < 0 {\n\t\treturn p, \"\"\n\t}\n\treturn p[idx+1:], p[:idx]\n}\n",
		},
		{
			id:       "diff-viewer.md",
			path:     "docs/components/diff-viewer.md",
			kind:     diffviewer.FileModified,
			language: "markdown",
			oldSrc:   "# Diff Viewer\n\n`diffviewer.DiffViewer` renders split and unified comparisons.\n",
			newSrc:   "# Diff Viewer\n\n`diffviewer.DiffViewer` renders split and unified comparisons.\n\n## Turn changes summary card\n\n`diffviewer.TurnChanges` summarizes files touched during a turn and expands compact unified previews in place.\n",
		},
	}
	for i := range files {
		files[i].stats = turnChangesCompleteStats(files[i].oldSrc, files[i].newSrc)
	}
	return files
}

func turnChangesLargeSamples() []turnChangesSampleFile {
	// Ordered with the most recently updated files first.
	base := turnChangesCompactSamples()
	extra := []struct {
		path     string
		lang     string
		kind     diffviewer.FileChangeKind
		prevPath string
	}{
		{"internal/session/runtime/turn_tracker.go", "go", diffviewer.FileModified, ""},
		{"internal/session/runtime/snapshot_index.go", "go", diffviewer.FileAdded, ""},
		{"ui/sidebar/workspace_tree.go", "go", diffviewer.FileModified, ""},
		{"ui/working/round.go", "go", diffviewer.FileModified, ""},
		{"ui/theme/recipes.go", "go", diffviewer.FileModified, ""},
		{"ui/card/expandable.go", "go", diffviewer.FileModified, ""},
		{"internal/gallery/locales/zh-Hans.json", "json", diffviewer.FileModified, ""},
		{"internal/gallery/locales/en.json", "json", diffviewer.FileModified, ""},
		{"web/styles/surface_tokens.css", "css", diffviewer.FileModified, ""},
		{"scripts/check-locales.py", "python", diffviewer.FileModified, ""},
		{"tests/diffviewer/turn_changes_test.go", "go", diffviewer.FileAdded, ""},
		{"internal/session/legacy/summary_old.go", "go", diffviewer.FileDeleted, ""},
		{"internal/session/runtime/change_feed.go", "go", diffviewer.FileRenamed, "internal/session/runtime/feed.go"},
		{"README.md", "markdown", diffviewer.FileModified, ""},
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
			stats:    turnChangesCompleteStats(oldSrc, newSrc),
			language: item.lang,
			oldSrc:   oldSrc,
			newSrc:   newSrc,
		})
	}
	return out
}

func turnChangesSpecialSamples() []turnChangesSampleFile {
	files := []turnChangesSampleFile{
		{
			id:       "special-added",
			path:     "ui/diffviewer/turn_changes_row.go",
			kind:     diffviewer.FileAdded,
			language: "go",
			oldSrc:   "",
			newSrc:   "package diffviewer\n\n// renderTurnChangesRow renders one file entry and its optional inline preview.\nfunc rowHeight() float32 { return 34 }\n",
		},
		{
			id:       "special-renamed",
			path:     "internal/workbench/panels/diff_summary_card.go",
			prevPath: "internal/workbench/panels/changes_box.go",
			kind:     diffviewer.FileRenamed,
			language: "go",
			oldSrc:   "package panels\n\ntype ChangesBox struct{}\n",
			newSrc:   "package panels\n\ntype DiffSummaryCard struct {\n\tExpanded bool\n}\n",
		},
		{
			id:       "special-deleted",
			path:     "internal/workbench/legacy/old_footer.go",
			kind:     diffviewer.FileDeleted,
			language: "go",
			oldSrc:   "package legacy\n\n// OldFooter has been replaced by TurnChanges.\ntype OldFooter struct{}\n",
			newSrc:   "",
		},
		{
			id:    "special-binary",
			path:  "assets/icons/turn-changes-preview.png",
			kind:  diffviewer.FileAdded,
			stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary},
		},
		{
			id:       "special-partial",
			path:     "internal/generated/catalog_snapshot.json",
			kind:     diffviewer.FileModified,
			stats:    diffviewer.DiffCounts{Added: 2, Deleted: 1, Status: diffviewer.StatsPartial},
			language: "json",
			oldSrc:   "{\n  \"version\": 1\n}\n",
			newSrc:   "{\n  \"version\": 2,\n  \"entries\": 532\n}\n",
		},
		{
			id:    "special-pending",
			path:  "dist/bundle/worker.wasm",
			kind:  diffviewer.FileModified,
			stats: diffviewer.DiffCounts{Status: diffviewer.StatsPending},
		},
	}
	for i := range files {
		if files[i].stats.Status == diffviewer.StatsUnknown && (files[i].oldSrc != "" || files[i].newSrc != "") {
			files[i].stats = turnChangesCompleteStats(files[i].oldSrc, files[i].newSrc)
		}
	}
	return files
}

func (d *turnChangesDemo) samples() []turnChangesSampleFile {
	scenario := d.Scenario.Get()
	if scenario < 0 || scenario >= len(d.samplesByScenario) {
		scenario = turnChangesScenarioCompact
	}
	cached := &d.samplesByScenario[scenario]
	if *cached == nil {
		switch scenario {
		case turnChangesScenarioLarge:
			*cached = turnChangesLargeSamples()
		case turnChangesScenarioSpecial:
			*cached = turnChangesSpecialSamples()
		default:
			*cached = turnChangesCompactSamples()
		}
	}
	return *cached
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

func renderTurnChanges(d *turnChangesDemo, compactPreview bool) {
	renderTurnChangesWithStyle(d, compactPreview, codeblock.CodeStyleAuto)
}

func renderTurnChangesWithStyle(d *turnChangesDemo, compactPreview bool, codeStyle codeblock.CodeStyle) {
	d.ensureInit(compactPreview)
	locale := ui.Current().Locale()
	wrap := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl))
	if !compactPreview {
		wrap.Style(style.MaxWidth(760))
	}
	wrap.Children(func() {
		if !compactPreview {
			ui.Column().Key("reply").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
				ui.Text(turnChangesCopy(locale, "ReplyLead")).Style(style.LineHeight(1.6), theme.Style(func(t *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(t.Typography.Body), style.TextColor(t.Text.Primary))
				}))
				ui.Text(turnChangesCopy(locale, "ReplyBody")).Style(style.LineHeight(1.6), theme.Style(func(t *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(t.Typography.Body), style.TextColor(t.Text.Secondary))
				}))
			})
		}
		var curSamples []turnChangesSampleFile
		samplesVer := memoVersion(func() bool {
			curSamples = d.samples()
			return true
		})
		getSamples := func() []turnChangesSampleFile { samplesVer.Get(); return curSamples }
		peekSamples := func() []turnChangesSampleFile { samplesVer.Peek(); return curSamples }
		var curFiles []diffviewer.FileChange
		filesVer := memoVersion(func() bool {
			items := getSamples()
			if compactPreview && len(items) > 3 {
				items = items[:3]
			}
			result := make([]diffviewer.FileChange, len(items))
			for i, item := range items {
				result[i] = diffviewer.FileChange{ID: item.id, Path: item.path, PreviousPath: item.prevPath, Kind: item.kind, Stats: item.stats}
				if !compactPreview {
					result[i].Diff = d.inlineDiff(item)
				}
			}
			curFiles = result
			return true
		})
		files := func() []diffviewer.FileChange { filesVer.Get(); return curFiles }
		opts := diffviewer.TurnChangesOptions{
			Style: codeStyle, PreviewHeight: 200,
			Revision: func() uint64 { return uint64(d.Scenario.Get()) },
		}
		if compactPreview {
			galleryReduced(true, func() {
				diffviewer.TurnChanges(&d.Card, files, opts)
			}, style.Width(style.Fill), style.MinWidth(0))
			return
		}
		drawer := &turnChangesDrawerState{
			open: ui.NewSignal(false), mode: ui.NewSignal("diff"), allMode: ui.NewSignal(false),
			selected: ui.NewSignal[*turnDrawerFile](nil), scroll: ui.NewScrollState(),
		}
		d.Drawer = drawer
		scenario := d.Scenario.Peek()
		ui.Watch(d.Scenario.Get, func(next, _ int) {
			if next == scenario {
				return
			}
			scenario = next
			drawer.open.Set(false)
			d.Card.ShowAll = false
			d.Card.CollapseFiles()
			d.Feedback.Set("")
		})
		ui.OnCleanup(func() {
			if d.Drawer == drawer {
				d.Drawer = nil
			}
		})
		open := func(file diffviewer.FileChange, mode, key string) {
			for _, sample := range peekSamples() {
				if sample.id == file.ID && sample.path == file.Path {
					drawer.show(sample, mode, false)
					d.Feedback.Set(galleryText(locale, key, map[string]any{"path": file.Path}))
					return
				}
			}
		}
		opts.OnOpenDiff = func(f diffviewer.FileChange) { open(f, "diff", "turnChangesFeedbackDiff") }
		opts.OnOpenFile = func(f diffviewer.FileChange) { open(f, "source", "turnChangesFeedbackFile") }
		opts.OnOpenAll = func() {
			items := peekSamples()
			if len(items) == 0 {
				return
			}
			drawer.show(items[0], "diff", true)
			d.Feedback.Set(galleryText(locale, "turnChangesFeedbackAll", map[string]any{"count": len(items)}))
		}
		// These options determine the card's icon, limit, and marker columns at construction.
		type columns struct {
			iconsHidden, badgesHidden, foldLimit bool
			tint                                 theme.Tint
		}
		mount.KeyedAny(func() any {
			c := columns{iconsHidden: d.HideFileIcons.Get(), badgesHidden: d.HideKindBadges.Get(), foldLimit: d.FoldLimit.Get()}
			if !c.badgesHidden {
				c.tint = d.TintEdit.PreviewTint(d.BadgeTint.Get())
			}
			return c
		}, func(raw any) {
			c, _ := raw.(columns)
			o := opts
			o.HideFileIcons, o.HideKindBadges, o.BadgeTint = c.iconsHidden, c.badgesHidden, c.tint
			if c.foldLimit {
				o.VisibleLimit = 5
			}
			diffviewer.TurnChanges(&d.Card, files, o)
		})
		snap := d.roundFooterSnapshot(locale)
		working.RoundMetrics(
			func() working.MetricsSnapshot { return snap },
			func() working.MetricsRef { return snap.Ref },
			working.MetricsOptions{
				Actions: func() {
					button.CopyButton(roundMetricsCopy(locale, "ActionCopy"), turnChangesCopy(locale, "ReplyLead"), button.CopyButtonOptions{Style: button.Style{Size: button.Small, Variant: button.Quiet}, ExpandLabel: true})
				},
			},
		)
		ui.Text(d.Feedback).Style(chatCaption()).Role(ui.RoleStatus).Hidden(textEquals(d.Feedback, ""))
		drawer.render(locale, getSamples, peekSamples, codeStyle)
	})
}

func turnChangesSampleBase(path string) string {
	if idx := strings.LastIndexByte(path, '/'); idx >= 0 && idx+1 < len(path) {
		return path[idx+1:]
	}
	return path
}

func (d *turnChangesDrawerState) render(locale string, getSamples, peekSamples func() []turnChangesSampleFile, codeStyle codeblock.CodeStyle) {
	description := func() string {
		if d.allMode.Get() {
			return turnChangesCopy(locale, "DrawerAll")
		}
		if d.mode.Get() == "source" {
			return turnChangesCopy(locale, "DrawerSource")
		}
		return turnChangesCopy(locale, "DrawerDiff")
	}
	title := func() string {
		if f := d.selected.Get(); f != nil {
			return f.path
		}
		return ""
	}
	surface.Drawer(d.open, surface.DrawerOptions{
		Title: title, Description: description, Side: surface.DrawerRight, Width: 640,
	}, func() {
		ui.Show(func() bool { return d.allMode.Get() && len(getSamples()) > 1 }, func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
				for _, item := range peekSamples() {
					item := item
					active := func() bool { return title() == item.path }
					button.Button(turnChangesSampleBase(item.path), button.Options{Style: button.Style{
						Size: button.Small, Variant: button.Quiet, Selected: active,
					}}).Label(item.path).Tooltip(item.path).OnClick(func() {
						if d.open.Peek() && !active() {
							d.show(item, d.mode.Peek(), true)
						}
					})
				}
			})
		})
		hasText := func() bool { file := d.selected.Get(); return file != nil && file.diff != nil }
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
			ui.Show(hasText, func() {
				segmented.Segmented(d.mode, []segmented.SegmentOption{
					{ID: "diff", Label: turnChangesCopy(locale, "DrawerDiff")},
					{ID: "source", Label: turnChangesCopy(locale, "DrawerSource")},
				}, segmented.Options{Size: button.Small, Label: description})
			}, func() { ui.Text(description).Style(chatCaption(), style.FontWeight(500)) })
			ui.Spacer()
			diffviewer.DiffStats(func() diffviewer.DiffCounts {
				if f := d.selected.Get(); f != nil {
					return f.stats
				}
				return diffviewer.DiffCounts{}
			}, diffviewer.DiffStatsOptions{})
		})
		ui.Text(turnChangesCopy(locale, "DrawerHint")).Style(chatCaption(), style.LineHeight(1.5))
		ui.DynamicOn(d.selected.Get, func(file *turnDrawerFile) {
			if file == nil {
				return
			}
			if file.diff == nil {
				ui.Text(turnChangesCopy(locale, "PreviewFallback")).Style(paintutil.BodySize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
				return
			}
			ui.DynamicOn(d.mode.Get, func(mode string) {
				if mode == "diff" {
					diffviewer.DiffViewer(file.diff, diffviewer.Options{Title: prop.Str(file.path), OldTitle: prop.Str("before"), NewTitle: prop.Str("after"), Height: 440, Style: codeStyle, Controls: true, CopyNew: true})
				} else {
					codeblock.CodeBlock(&file.code, file.source, codeblock.Options{Title: prop.Str(file.path), Language: prop.Str(file.language), Style: codeStyle, Controls: true, Copy: true, MaxHeight: 440})
				}
			})
		})
	}, nil, d.scroll)
}

func (d *turnChangesDemo) settings() {
	locale := ui.Current().Locale()
	group := func(key string, body func()) {
		workingSettingGroup(turnChangesCopy(locale, key), func() {
			ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(body)
		})
	}
	choice := func(key string, selected func() bool, choose func()) {
		workingChoice(turnChangesCopy(locale, key), selected, choose)
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		group("ScenarioSettings", func() {
			for id, key := range []string{"ScenarioCompact", "ScenarioLarge", "ScenarioSpecial"} {
				choice(key, func() bool { return d.Scenario.Get() == id }, func() {
					d.Scenario.Set(id)
				})
			}
		})
		group("IconSettings", func() {
			choice("IconsShow", inverted(d.HideFileIcons), setFlag(d.HideFileIcons, false))
			choice("IconsHide", d.HideFileIcons.Get, setFlag(d.HideFileIcons, true))
			choice("BadgeShow", inverted(d.HideKindBadges), setFlag(d.HideKindBadges, false))
			choice("BadgeHide", d.HideKindBadges.Get, setFlag(d.HideKindBadges, true))
		})
		settings.Section(settings.SectionOptions{
			Title: prop.Str(turnChangesCopy(locale, "BadgeSettings")),
			ModifiedCount: func() int {
				if d.BadgeTint.Get().IsSet() {
					return 1
				}
				return 0
			},
			OnReset: func() { d.BadgeTint.Set(theme.Tint{}) },
		}, func(sc *settings.Scope) {
			sc.TintRow(&d.TintEdit, d.BadgeTint, settings.TintRowOptions{
				Title:       prop.Str(turnChangesCopy(locale, "BadgeTintLabel")),
				Description: prop.Str(turnChangesCopy(locale, "BadgeTintDesc")),
			}).Disabled(d.HideKindBadges.Get)
		})
		group("LimitSettings", func() {
			choice("Limit5", d.FoldLimit.Get, func() {
				d.Card.ShowAll = false
				d.Card.Refresh()
				d.FoldLimit.Set(true)
			})
			choice("LimitAll", inverted(d.FoldLimit), setFlag(d.FoldLimit, false))
		})
	})
}

func (d *turnChangesDemo) source(locale string) string {
	d.ensureInit(false)
	liveTint := d.TintEdit.PreviewTint(d.BadgeTint.Get())
	cacheKey := turnChangesCodeKey{
		Language:       locale,
		Scenario:       d.Scenario.Get(),
		HideFileIcons:  d.HideFileIcons.Get(),
		HideKindBadges: d.HideKindBadges.Get(),
		BadgeTint:      liveTint,
		FoldLimit:      d.FoldLimit.Get(),
	}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	limit := 0
	if d.FoldLimit.Get() {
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
	kinds := map[diffviewer.FileChangeKind]string{
		diffviewer.FileModified: "FileModified", diffviewer.FileAdded: "FileAdded", diffviewer.FileDeleted: "FileDeleted", diffviewer.FileRenamed: "FileRenamed",
	}
	statuses := map[diffviewer.StatsStatus]string{
		diffviewer.StatsComplete: "StatsComplete", diffviewer.StatsPartial: "StatsPartial", diffviewer.StatsBinary: "StatsBinary", diffviewer.StatsPending: "StatsPending",
	}
	for i, file := range d.samples() {
		fmt.Fprintf(&b, "    {\n        ID: %q, Path: %q,\n        Kind: diffviewer.%s,\n", file.id, file.path, kinds[file.kind])
		if file.prevPath != "" {
			fmt.Fprintf(&b, "        PreviousPath: %q,\n", file.prevPath)
		}
		fmt.Fprintf(&b, "        Stats: diffviewer.DiffCounts{Added: %d, Deleted: %d, Status: diffviewer.%s},\n", file.stats.Added, file.stats.Deleted, statuses[file.stats.Status])
		if i == 0 {
			b.WriteString("        Diff: inlineDiff,\n")
		}
		b.WriteString("    },\n")
	}
	b.WriteString("}\n\n")
	b.WriteString("diffviewer.TurnChanges(&summaryState, files, diffviewer.TurnChangesOptions{\n")
	fmt.Fprintf(&b, "    VisibleLimit:   %d,\n", limit)
	fmt.Fprintf(&b, "    HideFileIcons:  %t,\n", d.HideFileIcons.Get())
	if d.HideKindBadges.Get() {
		b.WriteString("    HideKindBadges: true,\n")
	} else {
		fmt.Fprintf(&b, "    BadgeTint:      %s,\n", formatTintCodeExpr(liveTint))
	}
	b.WriteString("    PreviewHeight:  200,\n")
	b.WriteString("    OnOpenDiff:     openFullDiffPanel,\n")
	b.WriteString("    OnOpenFile:     openSourceFile,\n")
	b.WriteString("    OnOpenAll:      openAllTurnDiffs,\n")
	b.WriteString("})")
	return d.code.store(cacheKey, b.String())

}

func (s *State) turnChangesSections() documentDetail {
	d := &s.TurnChanges.Form
	if s.Browser.ModuleStageOnly {
		d = &s.TurnChanges.Module
	}
	d.ensureInit(false)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: turnChangesCopy(s.locale, "Title"),
			Preview: func(_ float32) {
				renderTurnChangesWithStyle(d, false, s.codeStyle)
			},
			Settings: func() {
				d.settings()
			},
		}},
		BuildCode: func() string { return d.source(s.locale) },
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
		NavigationModule: "Turn 变更",
		Category:         "Mila 专用组合",
		Topic:            "turn-changes", Guide: "turn-changes",
		sourceFile:  "turn_changes.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.turnChangesSections() },
	}
}
