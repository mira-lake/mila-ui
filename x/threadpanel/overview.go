package threadpanel

import (
	"fmt"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	overviewScrollPadX     float32 = theme.SpaceMicro
	overviewRowActionWidth float32 = 24
	overviewRowActionGap   float32 = theme.SpaceInline
	overviewFileStatsWidth float32 = 76
)

// Overview renders the session summary inspector panel showing thread metadata,
// optional automations, collaboration tree, Git commits and changed file tree,
// and deliverables. It performs no I/O and renders full-bleed inside its parent.
func Overview(state *OverviewState, data *ui.Signal[*OverviewData], o OverviewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: Overview requires a non-nil *OverviewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()

	var prepared OverviewData
	peekData := func() OverviewData { return prepared }
	var index threadcore.OverviewCollabIndex
	var hierarchy []threadcore.OverviewCollabMeta
	getIndex := func() threadcore.OverviewCollabIndex {
		items := prepared.Collaborators
		if index.Children == nil {
			hierarchy = make([]threadcore.OverviewCollabMeta, len(items))
			for i, item := range items {
				hierarchy[i] = threadcore.OverviewCollabMeta{ID: item.ID, ParentID: item.ParentID}
			}
			index = threadcore.BuildOverviewCollabIndex(len(items), func(i int) threadcore.OverviewCollabMeta { return hierarchy[i] })
		}
		return index
	}
	root := panelFrame().Role(ui.RoleGroup).Label(i18n.Live(c, "threadPanelOverviewTitle")).Ref(&state.viewportHandle)
	ui.OnCleanup(func() {
		if state.viewportHandle == root {
			state.viewportHandle = ui.Element{}
		}
	})

	sizeRev := ui.NewSignal(uint64(0)).OwnedWrite()
	fitRev := ui.NewSignal(uint64(0)).OwnedWrite()
	var lastRootSize ui.Size
	mount.WatchSize(root, &lastRootSize, func(wChanged, hChanged bool) {
		if wChanged {
			sizeRev.Set(sizeRev.Peek() + 1)
		}
		if o.FitViewport && (wChanged || hChanged) {
			fitRev.Set(fitRev.Peek() + 1)
		}
	})

	query := state.bindString(&state.ArtifactQuery, func() {
		if o.FitViewport && state.ArtifactSearch && o.OnOpenArtifacts == nil {
			fitRev.Set(fitRev.Peek() + 1)
		}
	})
	prepare := func() {
		var d OverviewData
		if p := peekPtr(data); p != nil {
			d = *p
		}
		d.CommittedFiles = overviewFiles(d.CommittedFiles, prepared.CommittedFiles)
		d.UncommittedFiles = overviewFiles(d.UncommittedFiles, prepared.UncommittedFiles)
		prepared = d
		if len(hierarchy) != len(d.Collaborators) {
			index = threadcore.OverviewCollabIndex{}
		} else {
			for i, item := range d.Collaborators {
				if hierarchy[i].ID != item.ID || hierarchy[i].ParentID != item.ParentID {
					index = threadcore.OverviewCollabIndex{}
					break
				}
			}
		}
		state.EnsureInitialized(d)
		syncOverviewFileTreeRoot(state, d)
		hasArtifacts := len(d.Artifacts) > 0 || o.OnOpenArtifacts != nil
		if o.FitViewport {
			detectOverviewUserToggles(state)
			height := lastRootSize.Height
			if height <= 0 {
				height = resolveViewportFitHeight(root)
			}
			artifactSearch := o.OnOpenArtifacts == nil && state.ArtifactSearch
			count := len(d.Artifacts)
			if needle := threadcore.NormalizeQuery(state.ArtifactQuery); artifactSearch && needle != "" {
				count = 0
				for _, art := range d.Artifacts {
					if overviewArtifactMatches(art, needle) {
						count++
					}
				}
			}
			applyOverviewViewportFit(state, d, hasArtifacts, getIndex, height, artifactSearch, count, o.OnOpenCollaboration == nil && state.CollaborationSearch)
			recordOverviewOpenSnapshot(state)
		}
	}

	prepGen := ui.NewSignal(uint64(0)).OwnedWrite()
	readers.WatchChange(func() any {
		d := readPtr(data)
		rev := state.changes()
		var fr uint64
		if o.FitViewport {
			fr = fitRev.Get()
		}
		return struct {
			d   *OverviewData
			rev uint64
			fr  uint64
		}{d, rev, fr}
	}, func() {
		prepare()
		prepGen.Set(prepGen.Peek() + 1)
	})

	type overviewMetaSnap struct {
		locale       string
		font         string
		size         float32
		parent       string
		notify       string
		base         string
		parentOpts   []OverviewSelectOption
		notifyOpts   []OverviewSelectOption
		baseOpts     []OverviewSelectOption
		project      string
		environment  string
		machine      string
		directory    string
		branch       string
		baseRevision string
		ahead        int
		behind       int
		pullRequest  string
		metaPtr      *descriptions.DescriptionItem
		metaLen      int
	}
	metaSnap := ui.NewMemoFunc(func() *overviewMetaSnap {
		prepGen.Get()
		tok := tokens.Get()
		d := peekData()
		var metaPtr *descriptions.DescriptionItem
		if len(d.Metadata) > 0 {
			metaPtr = &d.Metadata[0]
		}
		return &overviewMetaSnap{

			locale:       c.Locale(),
			font:         tok.Typography.UIFont,
			size:         tok.Typography.Label,
			parent:       state.Parent,
			notify:       state.Notify,
			base:         state.Base,
			parentOpts:   d.ParentOptions,
			notifyOpts:   d.NotifyOptions,
			baseOpts:     d.BaseOptions,
			project:      d.Project,
			environment:  d.Environment,
			machine:      d.Machine,
			directory:    d.Directory,
			branch:       d.Branch,
			baseRevision: d.BaseRevision,
			ahead:        d.Ahead,
			behind:       d.Behind,
			pullRequest:  d.PullRequest,
			metaPtr:      metaPtr,
			metaLen:      len(d.Metadata),
		}
	}, func(a, b *overviewMetaSnap) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.locale == b.locale &&
			a.font == b.font &&
			a.size == b.size &&
			a.parent == b.parent &&
			a.notify == b.notify &&
			a.base == b.base &&
			a.project == b.project &&
			a.environment == b.environment &&
			a.machine == b.machine &&
			a.directory == b.directory &&
			a.branch == b.branch &&
			a.baseRevision == b.baseRevision &&
			a.ahead == b.ahead &&
			a.behind == b.behind &&
			a.pullRequest == b.pullRequest &&
			a.metaPtr == b.metaPtr &&
			a.metaLen == b.metaLen &&
			slices.Equal(a.parentOpts, b.parentOpts) &&
			slices.Equal(a.notifyOpts, b.notifyOpts) &&
			slices.Equal(a.baseOpts, b.baseOpts)
	})

	type overviewAutoSnap struct {
		locale      string
		automations []OverviewAutomation
		selected    string
		expanded    bool
	}
	autoSnap := ui.NewMemoFunc(func() *overviewAutoSnap {
		prepGen.Get()
		d := peekData()
		return &overviewAutoSnap{
			locale:      c.Locale(),
			automations: d.Automations,
			selected:    state.Selected["automations"],
			expanded:    state.Expanded["automations"],
		}
	}, func(a, b *overviewAutoSnap) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.locale == b.locale &&
			a.selected == b.selected &&
			a.expanded == b.expanded &&
			slices.Equal(a.automations, b.automations)
	})

	type overviewCommitKey struct {
		sha       string
		shortSHA  string
		subject   string
		timestamp time.Time
	}
	type overviewGitSnap struct {
		locale               string
		font                 string
		size                 float32
		hasArtifacts         bool
		rootPath             string
		committedUnavailable bool
		forks                []OverviewFork
		commits              []overviewCommitKey
		committedFiles       []GitCommitFile
		uncommittedFiles     []GitCommitFile
		forksSel             string
		commitsSel           string
		forksExp             bool
		commitsExp           bool
		filesExp             bool
		uncommittedExp       bool
		autoCommitsLimit     int
		autoFilesLimit       int
		fileTreeGen          uint64
		forksTimeWidth       float32
		commitsTimeWidth     float32
	}
	var previous *overviewGitSnap
	var lastNow time.Time
	gitSnap := ui.NewMemoFunc(func() *overviewGitSnap {
		prepGen.Get()
		tok := tokens.Get()
		locale := c.Locale()
		d := peekData()
		var commits []overviewCommitKey
		var commitsTW, forksTW float32
		sameMetrics := previous != nil && previous.locale == locale && previous.font == tok.Typography.UIFont && previous.size == tok.Typography.Caption && sameTimeWithLocation(lastNow, d.Now)
		if previous != nil {
			commits = previous.commits
		}
		sameCommits := len(commits) == len(d.Commits)
		if sameCommits {
			for i, cm := range d.Commits {
				key := commits[i]
				if key.sha != cm.SHA || key.shortSHA != cm.ShortSHA || key.subject != cm.Subject || !sameTimeWithLocation(key.timestamp, cm.Timestamp) {
					sameCommits = false
					break
				}
			}
		}
		if !sameCommits {
			commits = make([]overviewCommitKey, len(d.Commits))
			for i, cm := range d.Commits {
				commits[i] = overviewCommitKey{cm.SHA, cm.ShortSHA, cm.Subject, cm.Timestamp}
			}
		}
		if sameMetrics && sameCommits {
			commitsTW = previous.commitsTimeWidth
		} else if !d.Now.IsZero() {
			for _, cm := range commits {
				if !cm.timestamp.IsZero() {
					commitsTW = max(commitsTW, overviewTimestampWidth(state, locale, cm.timestamp, d.Now))
				}
			}
		}
		if sameMetrics && slices.Equal(previous.forks, d.Forks) {
			forksTW = previous.forksTimeWidth
		} else if !d.Now.IsZero() {
			for _, f := range d.Forks {
				if !f.UpdatedAt.IsZero() {
					forksTW = max(forksTW, overviewTimestampWidth(state, locale, f.UpdatedAt, d.Now))
				}
			}
		}
		lastNow = d.Now
		previous = &overviewGitSnap{
			locale:               locale,
			font:                 tok.Typography.UIFont,
			size:                 tok.Typography.Caption,
			hasArtifacts:         len(d.Artifacts) > 0 || o.OnOpenArtifacts != nil,
			rootPath:             overviewEffectiveRootPath(d),
			committedUnavailable: overviewCommittedFilesUnavailable(d),
			forks:                d.Forks,
			commits:              commits,
			committedFiles:       d.CommittedFiles,
			uncommittedFiles:     d.UncommittedFiles,
			forksSel:             state.Selected["forks"],
			commitsSel:           state.Selected["commits"],
			forksExp:             state.Expanded["forks"],
			commitsExp:           state.Expanded["commits"],
			filesExp:             state.FilesExpanded["files"],
			uncommittedExp:       state.FilesExpanded["uncommitted"],
			autoCommitsLimit:     state.autoCommitsLimit,
			autoFilesLimit:       state.autoFilesLimit,
			fileTreeGen:          state.fileTreeGen,
			forksTimeWidth:       forksTW,
			commitsTimeWidth:     commitsTW,
		}
		return previous
	}, func(a, b *overviewGitSnap) bool {
		if a == nil || b == nil {
			return a == b
		}
		if a.locale != b.locale ||
			a.font != b.font ||
			a.size != b.size ||
			a.hasArtifacts != b.hasArtifacts ||
			a.rootPath != b.rootPath ||
			a.committedUnavailable != b.committedUnavailable ||
			a.forksSel != b.forksSel ||
			a.commitsSel != b.commitsSel ||
			a.forksExp != b.forksExp ||
			a.commitsExp != b.commitsExp ||
			a.filesExp != b.filesExp ||
			a.uncommittedExp != b.uncommittedExp ||
			a.autoCommitsLimit != b.autoCommitsLimit ||
			a.autoFilesLimit != b.autoFilesLimit ||
			a.fileTreeGen != b.fileTreeGen ||
			a.forksTimeWidth != b.forksTimeWidth ||
			a.commitsTimeWidth != b.commitsTimeWidth ||
			len(a.forks) != len(b.forks) ||
			len(a.commits) != len(b.commits) ||
			!slices.Equal(a.committedFiles, b.committedFiles) ||
			!slices.Equal(a.uncommittedFiles, b.uncommittedFiles) {
			return false
		}
		for i := range a.forks {
			if a.forks[i].ID != b.forks[i].ID ||
				a.forks[i].Title != b.forks[i].Title ||
				!sameTimeWithLocation(a.forks[i].UpdatedAt, b.forks[i].UpdatedAt) {
				return false
			}
		}
		// Matching display keys reuse the previous immutable slice.
		return len(a.commits) == 0 || &a.commits[0] == &b.commits[0]
	})

	readNow := func() time.Time {
		prepGen.Get()
		return peekData().Now
	}

	return root.Children(func() {
		ui.ScrollView().TrackScroll(scrollState(&state.Scroll)).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(8, overviewScrollPadX, 12)).Children(func() {
				// Metadata section.
				ui.DynamicOn(metaSnap.Get, func(ms *overviewMetaSnap) {
					renderOverviewMetadata(state, peekData(), o, ms.locale, sizeRev, prepGen)
				})

				// Automations section.
				ui.DynamicOn(autoSnap.Get, func(as *overviewAutoSnap) {
					if len(as.automations) > 0 {
						renderOverviewAutomations(state, prepGen, peekData(), as.locale)
					}
				})

				// Collaboration section (outer card + SearchInput stay mounted across data, theme, and locale updates).
				renderOverviewCollaboration(state, peekData, getIndex, prepGen, o)

				// Git section (forks, commits, files changed, uncommitted).
				ui.DynamicOn(gitSnap.Get, func(gs *overviewGitSnap) {
					renderOverviewGit(state, prepGen, peekData(), readNow, o, gs.hasArtifacts, gs.locale, gs.forksTimeWidth, gs.commitsTimeWidth)
				})

				// Artifacts section (outer card + SearchInput stay mounted across data, theme, and locale updates).
				renderOverviewArtifacts(state, query, peekData, prepGen, o)
			})
		})
	})
}

// renderOverviewTrailingSlot aligns a section header or row metric against a
// shared trailing action slot so Collaboration counts, Commit timestamps,
// Files changed totals, and FileTree rows share one right-column edge.
func renderOverviewTrailingSlot(content, action func()) {
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(overviewRowActionGap)).Children(func() {
		if content != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.End)).Children(content)
		}
		if action != nil {
			action()
		} else {
			ui.Box().Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth), s.NoShrink(true)).AccessHidden(true)
		}
	})
}

func overviewCopyButton(label prop.Text, value string) ui.Element {
	b := button.CopyButton(propTextOr(label, ""), value, button.CopyButtonOptions{
		RetainFocus: true,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Small,
			IconOnly: true,
		},
	}).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth), s.NoShrink(true))
	b.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		hot := s.TextColor(tok.Text.Primary)
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
	}))
	return b
}

func overviewDrillButton(label prop.Text, onClick func()) ui.Element {
	lbl := propTextOr(label, "")
	b := bindPanelClick(button.IconButton(lbl, icons.ArrowUpRight(), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth), s.NoShrink(true)).Tooltip(lbl), onClick)
	b.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		hot := s.TextColor(tok.Text.Primary)
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
	}))
	return b
}

func overviewPath(value string, label prop.Text) {
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center))
	row.Children(func() {
		descriptions.PathValue(value, descriptions.PathValueOptions{Compact: true, Mono: true}).Style(s.Grow(1), s.MinWidth(0))
		action := overviewCopyButton(label, value)
		over := hoverOf(row)
		action.Style(ui.LiveOpacity(func() float32 {
			if over.Get() || row.FocusWithin() {
				return 1
			}
			return 0
		}))
	})
}

func overviewSelectChoices(opts []OverviewSelectOption) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(opts))
	for _, opt := range opts {
		label := opt.Label
		if label == "" {
			label = opt.ID
		}
		out = append(out, picker.SelectOption{ID: opt.ID, Label: label})
	}
	return out
}

func overviewComparisonLabel(locale, base string, data OverviewData) string {
	ref := base
	if data.BaseRevision != "" && data.BaseRevision != ref {
		if ref != "" {
			ref += " · " + data.BaseRevision
		} else {
			ref = data.BaseRevision
		}
	}
	return panelTextFor(locale, "threadPanelOverviewAheadBehind", map[string]any{
		"ahead":  data.Ahead,
		"behind": data.Behind,
		"ref":    ref,
	})
}

func overviewSearchAction(state *OverviewState, section string, open *bool, query *string, target, trigger *ui.Element, label, closeLabel prop.Text) {
	glyph := icons.Search()
	activeLabel := label
	if *open {
		glyph, activeLabel = icons.X(), closeLabel
	}
	btn := button.IconButton(activeLabel, glyph, button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Ref(trigger).Style(s.Width(overviewRowActionWidth), s.Height(overviewRowActionWidth))
	ui.OnCleanup(func() {
		if *trigger == btn {
			*trigger = ui.Element{}
		}
	})
	if *open {
		// A new close action can appear under the pointer during search.
		// Its first layout must finish before a warm tooltip can take over.
		size := btn.Size()
		btn.Tooltip(func() string {
			if size.Get().Width == 0 {
				return ""
			}
			return prop.ReadText(activeLabel)
		})
	}
	bindPanelClick(btn, func() {
		defer state.Refresh()
		*open = !*open
		if !*open {
			*query = ""
		} else {
			*state.ensureOpenFlag(section, true) = true
			state.pendingSearch = target
		}
	})
}

func renderOverviewMetadata(state *OverviewState, data OverviewData, o OverviewOptions, locale string, sizeRev, prepGen *ui.Signal[uint64]) {
	c := ui.Current()
	tokens := theme.TokensOf()

	// A host can clear a choice to request its default without changing the
	// prepared metadata. Reconcile retained pickers after EnsureInitialized.
	bindChoice := func(field *string) *ui.Signal[string] {
		choice := ui.NewSignal(*field)
		readers.WatchUint64(prepGen.Get, func(_, _ uint64) { choice.Set(*field) })
		return choice
	}
	monoFont := func() string { return tokens.Get().Typography.MonoFont }
	var items []descriptions.DescriptionItem

	if len(data.ParentOptions) > 0 {
		parentLabel := i18n.Live(c, "threadPanelOverviewParent")
		parentChoices := overviewSelectChoices(data.ParentOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "parent",
			Label:      parentLabel,
			SingleLine: true,
			Content: func() {
				choice := bindChoice(&state.Parent)
				field := picker.Select(choice, parentChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        parentLabel,
					Query:        state.bindString(&state.ParentQuery),
					OnChange: func() {
						state.Parent = choice.Peek()
						defer state.Refresh()
						if o.OnParentChange != nil {
							o.OnParentChange(state.Parent)
						}
					},
				})
				if state.Parent == "none" || state.Parent == "" {
					field.Style(paintutil.MutedText(tokens))
				}
			},
		})
		if state.Parent != "" && state.Parent != "none" {
			notifyLabel := i18n.Live(c, "threadPanelOverviewNotify")
			notifyChoices := overviewSelectChoices(data.NotifyOptions)
			if len(notifyChoices) == 0 {
				notifyChoices = []picker.SelectOption{
					{ID: "changes", Label: panelTextFor(locale, "threadPanelOverviewOnChanges", nil)},
					{ID: "off", Label: panelTextFor(locale, "threadPanelOverviewOff", nil)},
				}
			}
			items = append(items, descriptions.DescriptionItem{
				ID:         "notify",
				Label:      notifyLabel,
				SingleLine: true,
				Content: func() {
					choice := bindChoice(&state.Notify)
					picker.Select(choice, notifyChoices, picker.SelectOptions{
						Variant:      picker.SelectMinimal,
						FlushLeading: true,
						Label:        notifyLabel,
						OnChange: func() {
							state.Notify = choice.Peek()
							defer state.Refresh()
							if o.OnNotifyChange != nil {
								o.OnNotifyChange(state.Notify)
							}
						},
					})
				},
			})
		}
	}

	if data.Project != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "project", Label: i18n.Live(c, "threadPanelOverviewProject"), SingleLine: true, Value: prop.Str(data.Project),
		})
	}
	if data.Environment != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "environment", Label: i18n.Live(c, "threadPanelOverviewEnvironment"), SingleLine: true, Value: prop.Str(data.Environment),
		})
	}
	if data.Machine != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "machine", Label: i18n.Live(c, "threadPanelOverviewMachine"), SingleLine: true, Value: prop.Str(data.Machine),
		})
	}
	if data.Directory != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "directory", Label: i18n.Live(c, "threadPanelOverviewDirectory"), SingleLine: true,
			Content: func() {
				overviewPath(data.Directory, i18n.Live(c, "threadPanelOverviewCopyDirectory"))
			},
		})
	}
	if data.Branch != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "branch", Label: i18n.Live(c, "threadPanelGitBranch"), SingleLine: true,
			Content: func() {
				overviewPath(data.Branch, i18n.Live(c, "threadPanelOverviewCopyBranch"))
			},
		})
	}
	if len(data.BaseOptions) > 0 {
		baseLabel := i18n.Live(c, "threadPanelOverviewBase")
		baseChoices := overviewSelectChoices(data.BaseOptions)
		items = append(items, descriptions.DescriptionItem{
			ID:         "base",
			Label:      baseLabel,
			SingleLine: true,
			Content: func() {
				choice := bindChoice(&state.Base)
				picker.Select(choice, baseChoices, picker.SelectOptions{
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
					Label:        baseLabel,
					Query:        state.bindString(&state.BaseQuery),
					OnChange: func() {
						state.Base = choice.Peek()
						defer state.Refresh()
						if o.OnBaseChange != nil {
							o.OnBaseChange(state.Base)
						}
					},
				}).Style(s.Font(monoFont))
			},
		})
	}
	if data.Branch != "" || len(data.BaseOptions) > 0 || data.Ahead > 0 || data.Behind > 0 {
		statusDesc := overviewComparisonLabel(locale, state.Base, data)
		items = append(items, descriptions.DescriptionItem{
			ID: "git", Label: i18n.Live(c, "threadPanelOverviewGitStatus"), SingleLine: true,
			Content: func() {
				ui.Textf("↑ %d   ↓ %d", data.Ahead, data.Behind).
					Style(paintutil.LabelSize(tokens), s.FontFeatures("tnum")).
					Tooltip(statusDesc).Label(statusDesc)
			},
		})
	}
	if data.PullRequest != "" {
		items = append(items, descriptions.DescriptionItem{
			ID: "pr", Label: i18n.Live(c, "threadPanelOverviewPullRequest"), SingleLine: true, Value: prop.Str(data.PullRequest),
		})
	}
	builtIn := len(items)
	items = append(items, data.Metadata...)
	if len(items) == 0 {
		return
	}

	type layout struct {
		width  float32
		single float32
	}
	widths := make([]float32, builtIn)
	measure := func() any {
		sizeRev.Get()
		tok := tokens.Get()
		width := float32(76)
		for i, item := range items {
			w := state.metaLabelWidthCache.Measure(textmeasure.Key{Text: prop.ReadText(item.Label), Font: tok.Typography.UIFont, Size: tok.Typography.Label})
			if i < builtIn {
				widths[i] = w
			}
			width = max(width, float32(math.Ceil(float64(w)))+theme.SpaceControl)
		}
		width = min(width, 132)
		panelW := state.viewportHandle.Bounds().W
		if panelW <= 0 {
			panelW = c.Size().Peek().Width
		}
		budget := width
		if rowW := panelW - 2*overviewScrollPadX - 24; rowW > 0 {
			budget = min(width, rowW*0.42)
		}
		l := layout{width: width}
		for _, w := range widths {
			if w <= max(0, budget-theme.SpaceControl) {
				l.single = max(l.single, w)
			}
		}
		return l
	}
	mount.KeyedAny(measure, func(value any) {
		l := value.(layout)
		for i := range builtIn {
			items[i].SingleLine = widths[i] <= l.single
		}
		descriptions.Descriptions(items, descriptions.Options{
			Label:      i18n.Live(c, "threadPanelOverviewMetadata"),
			Compact:    true,
			LabelWidth: l.width,
		}).Style(s.Padding(0, 12, 12), s.BorderWidth(0, 0, 1, 0), seamBorderColor(tokens))
	})
}

func renderOverviewSection(state *OverviewState, prepGen *ui.Signal[uint64], id string, title prop.Text, count func() int, revealActions bool, actions, body func()) ui.Element {
	tokens := theme.TokensOf()
	flag := func() *bool { return state.ensureOpenFlag(id, true) }
	openSig := ui.NewSignal(*flag())
	readers.WatchBool(openSig.Get, func(v, _ bool) {
		if current := flag(); *current != v {
			*current = v
			state.Refresh()
		}
	})
	readers.WatchUint64(prepGen.Get, func(_, _ uint64) { openSig.Set(*flag()) })
	section := card.ExpandableCard(openSig, card.ExpandableCardOptions{
		Title:             title,
		Flat:              true,
		LeadingDisclosure: true,
		RevealActions:     revealActions,
		Summary: func() {
			ui.Show(func() bool { return count() >= 0 }, func() {
				ui.Text(func() string { return fmt.Sprint(count()) }).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"))
			})
		},
		Actions: actions,
	}, body).Key(id).Style(s.Width(s.Fill), s.MinWidth(0))
	if id == "artifacts" {
		section.Style(s.BorderWidth(0))
	}
	return section
}

func renderOverviewListRows(state *OverviewState, id, label string, items []list.Item, timeline bool, trailing float32, fitViewport bool, onSelect func(string)) {
	lState := state.lists[id]
	if lState == nil {
		lState = &list.State{}
		state.lists[id] = lState
	}
	limit := 0
	if len(items) > 6 {
		limit = 5
	}
	if fitViewport && id == "commits" && state.autoCommitsLimit > 0 && state.autoCommitsLimit < len(items) {
		limit = state.autoCommitsLimit
	}
	// Omit FillWidth so the stretched column absorbs both -6 DIP horizontal
	// margins and keeps list.Row's 6-DIP insets aligned with both edges of the section.
	ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Children(func() {
		list.List(lState, items, list.Options{
			Label:         prop.Str(label),
			SelectedID:    prop.Str(state.Selected[id]),
			Timeline:      timeline,
			Limit:         func() int { return limit },
			Expanded:      prop.Flag(state.Expanded[id]),
			TrailingWidth: trailing,
			ActionsWidth:  overviewRowActionWidth,
			RevealActions: true,
			MoreLabel:     panelTextLive("threadPanelMoreItems", map[string]any{"count": max(0, len(items)-limit)}),
			LessLabel:     panelTextLive("threadPanelLessItems", nil),
			OnSelect: func(key string) {
				defer state.Refresh()
				state.selectItem(id, key)
				if onSelect != nil {
					onSelect(key)
				}
			},
			OnExpandedChange: func(value bool) {
				state.setListExpanded(id, value)
			},
		})
	})
}

func (state *OverviewState) setListExpanded(id string, expanded bool) {
	if state == nil {
		return
	}
	if state.Expanded == nil {
		state.Expanded = make(map[string]bool)
	}
	state.Expanded[id] = expanded
	if expanded {
		if state.userToggled == nil {
			state.userToggled = make(map[string]bool)
		}
		state.userToggled[id] = true
	}
	state.Refresh()
}

func detectOverviewUserToggles(state *OverviewState) {
	for id, open := range state.Open {
		if open == nil {
			continue
		}
		if prev, seen := state.lastOpen[id]; seen && *open != prev {
			state.userToggled[id] = true
			if *open {
				switch id {
				case "files":
					state.FilesExpanded[id] = true
				case "commits", "artifacts":
					state.Expanded[id] = true
				}
			}
		}
	}
}

func recordOverviewOpenSnapshot(state *OverviewState) {
	for id, open := range state.Open {
		if open != nil {
			state.lastOpen[id] = *open
		}
	}
}

func overviewEffectiveRootPath(data OverviewData) string {
	if data.RootPath != "" {
		return data.RootPath
	}
	return data.Directory
}

// syncOverviewFileTreeRoot retires cached file-section trees and selections
// before conditional section rendering whenever the effective repository root
// changes or a file group becomes empty, so folded or omitted sections cannot
// retain stale tree models or restore old selections when the same paths return.
func syncOverviewFileTreeRoot(state *OverviewState, data OverviewData) {
	rootPath := overviewEffectiveRootPath(data)
	if !state.hasFileTreeRoot {
		state.fileTreeRoot = rootPath
		state.hasFileTreeRoot = true
	} else if state.fileTreeRoot != rootPath {
		state.fileTreeRoot = rootPath
		state.fileTreeGen++
		for id := range state.fileTrees {
			delete(state.Selected, id)
		}
		delete(state.Selected, "files")
		delete(state.Selected, "uncommitted")
		clear(state.fileTrees)
		return
	}
	retireEmpty := func(id string, empty bool) {
		if !empty {
			return
		}
		if state.fileTrees[id] != nil {
			delete(state.fileTrees, id)
			state.fileTreeGen++
		}
		delete(state.Selected, id)
	}
	retireEmpty("files", len(data.CommittedFiles) == 0)
	retireEmpty("uncommitted", len(data.UncommittedFiles) == 0)
}

func overviewGitPathParts(raw string) (dir, base string) {
	return threadcore.GitPathParts(raw)
}
