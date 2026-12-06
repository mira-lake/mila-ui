package gallery

import (
	"fmt"
	"path"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/list"
)

const (
	threadInfoPage = 580

	// Shared right-column alignment geometry inside the ThreadInfo scroll panel.
	// Commit RelativeTime buttons carry 4 DIP horizontal padding + 1 DIP border
	// on each side (5 DIP), placing their right text edge 47 DIP inside the panel
	// right edge (scrollPad 4 + cardPad 8 + actionSlot 24 + gap 6 + buttonFace 5).
	threadInfoScrollPadX        float32 = 4
	threadInfoCardPadX          float32 = 8
	threadInfoSectionInnerPadX  float32 = threadInfoScrollPadX + threadInfoCardPadX
	threadInfoRowActionWidth    float32 = 24
	threadInfoRowActionGap      float32 = 6
	threadInfoRelativeTimeInset float32 = 5
	threadInfoRightColumnInset  float32 = threadInfoSectionInnerPadX + threadInfoRowActionWidth + threadInfoRowActionGap + threadInfoRelativeTimeInset
	threadInfoFileStatsPadX     float32 = 4
	threadInfoFileTreeEdgePadX  float32 = 8

	// Derived trailing insets so Collaboration counts, Commit timestamps,
	// Files changed totals, and FileTree rows share threadInfoRightColumnInset.
	threadInfoFilesHeaderPadEnd  float32 = threadInfoRightColumnInset - threadInfoScrollPadX - threadInfoCardPadX - threadInfoFileStatsPadX
	threadInfoFileRowStatsPadEnd float32 = threadInfoRightColumnInset - threadInfoSectionInnerPadX - threadInfoFileTreeEdgePadX - threadInfoFileStatsPadX
	threadInfoFileDirCountPadEnd float32 = threadInfoRightColumnInset - threadInfoSectionInnerPadX - threadInfoFileTreeEdgePadX
	threadInfoFileTrailingWidth  float32 = 76 + threadInfoFileRowStatsPadEnd
	threadInfoCollabCountWidth   float32 = 16 + threadInfoRelativeTimeInset
)

type threadInfoModel struct {
	initialized                                  bool
	Parent, ParentQuery, Notify, Base, BaseQuery string
	Extras, Narrow                               bool
	Scroll                                       ui.ScrollState
	Collaboration                                threadInfoCollaboration
	Artifacts                                    threadInfoArtifactsModel
	Open                                         map[string]*bool
	Lists                                        map[string]*list.State
	FileTrees                                    map[string]*threadInfoFileTree
	Expanded                                     map[string]bool
	Selected                                     map[string]string
	Now                                          time.Time
	// FitViewport adapts Files changed and Artifacts to fit within C1's viewport
	// height on initial load until the user explicitly toggles a section.
	FitViewport        bool
	FilesExpanded      map[string]bool
	userToggled        map[string]bool
	lastOpen           map[string]bool
	autoCommitsLimit   int
	autoFilesLimit     int
	autoArtifactsLimit int
	viewportHandle     ui.Handle
	// OpenSession reports navigation to the host; it never stands in for a reader.
	OpenSession func(string)
}

func (d *threadInfoModel) init() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.Parent, d.Notify, d.Base = "none", "changes", "main"
	d.Now = time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	d.Open = make(map[string]*bool)
	d.Lists = make(map[string]*list.State)
	d.FileTrees = make(map[string]*threadInfoFileTree)
	d.Expanded = make(map[string]bool)
	d.FilesExpanded = make(map[string]bool)
	d.userToggled = make(map[string]bool)
	d.lastOpen = make(map[string]bool)
	d.Selected = make(map[string]string)
	d.Collaboration.Open = map[string]*bool{}
	d.Collaboration.FilterOpen = map[string]*bool{}
	*d.Collaboration.disclosure("revision", false) = true
	d.Artifacts.States = make(map[string]*threadInfoArtifactState)
	for _, artifact := range threadInfoArtifacts {
		d.Artifacts.States[artifact.ID] = &threadInfoArtifactState{Version: artifact.Revisions[len(artifact.Revisions)-1].ID}
	}
}

func threadInfoText(language, key string) string { return galleryText(language, "threadInfo"+key) }

func (d *threadInfoModel) section(c *ui.Context, id, title string, count int, actions, body func()) ui.Element {
	open := d.Open[id]
	if open == nil {
		value := true
		d.Open[id] = &value
		open = &value
	}
	c.Key(id)
	section := card.ExpandableCard(c, open, card.ExpandableCardOptions{
		Title: title, Flat: true, LeadingDisclosure: true,
		RevealActions: !(id == "files" || id == "uncommitted" || id == "collaboration" && d.Collaboration.Search || id == "artifacts" && d.Artifacts.Search),
		Summary:       func() { ui.Text(c, fmt.Sprint(count)).FontSize(12).FontFeatures("tnum").TextColor(c.Theme().TextMuted) },
		Actions:       actions,
	}, body)
	if id == "artifacts" {
		section.BorderWidth(0)
	}
	return section
}

func (d *threadInfoModel) rows(c *ui.Context, id, label string, items []list.Item, timeline bool, trailing float32) {
	state := d.Lists[id]
	if state == nil {
		state = &list.State{}
		d.Lists[id] = state
	}
	limit := 0
	if len(items) > 6 {
		limit = 5
	}
	if d.FitViewport && id == "commits" && d.autoCommitsLimit > 0 && d.autoCommitsLimit < len(items) && !d.Expanded[id] {
		limit = d.autoCommitsLimit
	}
	c.Key(id)
	// Omit FillWidth so the stretched column absorbs both -6 DIP horizontal
	// margins and keeps list.Row's 6-DIP insets aligned with both edges of the section.
	ui.Column(c).MinWidth(0).Margin(0, -6).Children(func() {
		list.List(c, state, items, list.Options{
			Label: label, SelectedID: d.Selected[id], Timeline: timeline,
			Limit: limit, Expanded: d.Expanded[id], TrailingWidth: trailing, ActionsWidth: 24,
			RevealActions: true,
			MoreLabel:     fmt.Sprintf(threadInfoText(c.Locale(), "MoreItems"), max(0, len(items)-limit)),
			LessLabel:     threadInfoText(c.Locale(), "LessItems"),
			OnSelect:      func(key string) { d.Selected[id] = key },
			OnExpandedChange: func(value bool) {
				d.Expanded[id] = value
				if value {
					d.userToggled[id] = true
				}
			},
		})
	})
}

// renderThreadInfo composes only the information-tab content. Its readers and
// execution services remain with a consuming application.
func renderThreadInfo(c *ui.Context, d *threadInfoModel, height float32) ui.Element {
	d.init()
	return ui.Column(c).FillWidth().MaxWidth(520).MinWidth(0).Height(height).
		Background(c.Theme().Surface.Mix(c.Theme().Background, .35)).Border(1, c.Theme().Border.Alpha(.5)).Radius(6).Padding(2).Clip().
		Role(ui.RoleGroup).Label(threadInfoText(c.Locale(), "Title")).Children(func() {
		renderThreadInfoBody(c, d)
	})
}

// renderThreadInfoPane renders ThreadInfo-01 full-bleed inside a workbench C1 panel.
func renderThreadInfoPane(c *ui.Context, d *threadInfoModel) {
	d.init()
	d.FitViewport = true
	detectThreadInfoUserToggles(d)
	applyThreadInfoViewportFit(c, d)
	recordThreadInfoOpenSnapshot(d)
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&d.viewportHandle).
		Role(ui.RoleGroup).Label(threadInfoText(c.Locale(), "Title")).Children(func() {
		renderThreadInfoBody(c, d)
	})
	if detectThreadInfoUserToggles(d) {
		recordThreadInfoOpenSnapshot(d)
		c.Invalidate()
	}
}

func detectThreadInfoUserToggles(d *threadInfoModel) bool {
	changed := false
	for id, open := range d.Open {
		if open == nil {
			continue
		}
		if prev, seen := d.lastOpen[id]; seen && *open != prev {
			d.userToggled[id] = true
			if *open {
				switch id {
				case "files":
					d.FilesExpanded[id] = true
				case "commits", "artifacts":
					d.Expanded[id] = true
				}
			}
			changed = true
		}
	}
	return changed
}

func (d *threadInfoModel) ensureOpenFlag(id string, defaultOpen bool) *bool {
	open := d.Open[id]
	if open == nil {
		value := defaultOpen
		d.Open[id] = &value
		open = &value
		d.lastOpen[id] = value
	}
	return open
}

func recordThreadInfoOpenSnapshot(d *threadInfoModel) {
	for id, open := range d.Open {
		if open != nil {
			d.lastOpen[id] = *open
		}
	}
}

func threadInfoVisibleTreeRows(files []threadInfoFile) int {
	dirs := make(map[string]struct{}, len(files))
	for _, f := range files {
		for dir := path.Dir(f.Path); dir != "." && dir != "/"; dir = path.Dir(dir) {
			dirs[dir] = struct{}{}
		}
	}
	return len(dirs) + len(files)
}

func threadInfoCountVisibleCollaborators(d *threadInfoModel) int {
	var count func(parent string) int
	count = func(parent string) int {
		total := 0
		for _, item := range threadInfoCollaborators {
			if item.Parent != parent {
				continue
			}
			total++
			if d.Collaboration.Open[item.ID] != nil && *d.Collaboration.Open[item.ID] {
				total += count(item.ID)
			}
		}
		return total
	}
	return count("")
}

func applyThreadInfoViewportFit(c *ui.Context, d *threadInfoModel) {
	availH := d.viewportHandle.Bounds(c).H
	if availH <= 0 {
		_, winH := c.Size()
		// Fallback on first build before viewport bounds commit (34 TitleBar + 36 C1 header).
		availH = max(float32(0), winH-70)
	}
	if availH <= 0 {
		return
	}

	const (
		scrollPadH   float32 = 20
		metaRowH     float32 = 28
		metaBasePadH float32 = 20
		sectionHeadH float32 = 42
		sectionPadH  float32 = 10
		gitHeadingH  float32 = 26
		listRowH     float32 = 28
		treeRowH     float32 = 26
		moreRowH     float32 = 28
	)

	// Measure/estimate fixed top blocks (Metadata + Collaboration + Commits) plus
	// reserved collapsed headers for Files changed and Artifacts.
	metaRows := 8
	if d.Parent != "none" {
		metaRows++
	}
	if d.Extras {
		metaRows++
	}
	used := scrollPadH + float32(metaRows)*metaRowH + metaBasePadH

	collabOpen := d.ensureOpenFlag("collaboration", true)
	used += sectionHeadH
	if *collabOpen {
		used += float32(threadInfoCountVisibleCollaborators(d))*listRowH + sectionPadH
		if d.Collaboration.Search {
			used += 36
		}
	}

	used += gitHeadingH

	// Reserve collapsed headers for the synchronized secondary group
	// (Commits, Files changed, Artifacts) so every section header stays visible.
	commitsOpen := d.ensureOpenFlag("commits", false)
	filesOpen := d.ensureOpenFlag("files", false)
	artifactsOpen := d.ensureOpenFlag("artifacts", false)
	used += 3 * sectionHeadH

	remaining := availH - used
	d.autoCommitsLimit = 0
	d.autoFilesLimit = 0
	d.autoArtifactsLimit = 0

	sectionCost := func(id string, quota int) float32 {
		switch id {
		case "commits":
			total := len(threadInfoCommits)
			shown := total
			if quota > 0 && quota < total {
				shown = quota
			} else if quota == 0 && total > 6 && !d.Expanded["commits"] {
				shown = 5
			}
			cost := float32(shown)*listRowH + sectionPadH
			if shown < total {
				cost += moreRowH
			}
			return cost
		case "files":
			total := len(threadInfoCommittedFiles)
			shown := total
			if quota > 0 && quota < total {
				shown = quota
			}
			cost := float32(threadInfoVisibleTreeRows(threadInfoCommittedFiles[:shown]))*treeRowH + sectionPadH
			if shown < total {
				cost += moreRowH
			}
			return cost
		case "artifacts":
			total := len(threadInfoArtifacts)
			shown := total
			if quota > 0 && quota < total {
				shown = quota
			}
			cost := float32(shown)*listRowH + sectionPadH
			if shown < total {
				cost += moreRowH
			}
			if d.Artifacts.Search {
				cost += 36
			}
			return cost
		default:
			return 0
		}
	}

	// Account for any secondary section already under explicit user control,
	// and collect the remaining auto-managed sections to expand/fold in sync.
	type secEntry struct {
		id    string
		open  *bool
		total int
		limit *int
	}
	allSecondary := []secEntry{
		{"commits", commitsOpen, len(threadInfoCommits), &d.autoCommitsLimit},
		{"files", filesOpen, len(threadInfoCommittedFiles), &d.autoFilesLimit},
		{"artifacts", artifactsOpen, len(threadInfoArtifacts), &d.autoArtifactsLimit},
	}
	var autoGroup []secEntry
	for _, sec := range allSecondary {
		manual := d.userToggled[sec.id] ||
			(sec.id == "commits" && d.Expanded["commits"]) ||
			(sec.id == "files" && d.FilesExpanded["files"]) ||
			(sec.id == "artifacts" && (d.Expanded["artifacts"] || d.Artifacts.Search))
		if manual {
			if *sec.open {
				remaining -= sectionCost(sec.id, 0)
			}
			continue
		}
		autoGroup = append(autoGroup, sec)
	}
	if len(autoGroup) == 0 {
		return
	}

	// Tier 0: all auto-managed sections fit completely within one screen.
	fullTotal := float32(0)
	for _, sec := range autoGroup {
		fullTotal += sectionCost(sec.id, 0)
	}
	if remaining >= fullTotal {
		for _, sec := range autoGroup {
			*sec.open = true
			*sec.limit = 0
		}
		return
	}

	// Tier 1: find the largest synchronized equal item quota (k >= 2) where every
	// auto-managed section stays open with balanced visual weight and zero scroll.
	for k := 5; k >= 2; k-- {
		sum := float32(0)
		for _, sec := range autoGroup {
			sum += sectionCost(sec.id, k)
		}
		if sum <= remaining {
			for _, sec := range autoGroup {
				*sec.open = true
				if k < sec.total {
					*sec.limit = k
				} else {
					*sec.limit = 0
				}
			}
			return
		}
	}

	// Tier 2: not enough room for balanced open previews -> fold all in sync.
	for _, sec := range autoGroup {
		*sec.open = false
		*sec.limit = 0
	}
}

func renderThreadInfoBody(c *ui.Context, d *threadInfoModel) {
	ui.Scroll(c).TrackScroll(&d.Scroll).Fill().Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(8, threadInfoScrollPadX, 12).Children(func() {
			renderThreadInfoMetadata(c, d)
			if d.Extras {
				renderThreadInfoAutomations(c, d)
			}
			renderThreadInfoCollaboration(c, d)
			renderThreadInfoGit(c, d)
			renderThreadInfoArtifacts(c, d)
		})
	})
}
