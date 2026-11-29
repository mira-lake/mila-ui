package gallery

import (
	"fmt"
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
	c.Key(id)
	// Omit FillWidth so the stretched column absorbs both -6 DIP horizontal
	// margins and keeps list.Row's 6-DIP insets aligned with both edges of the section.
	ui.Column(c).MinWidth(0).Margin(0, -6).Children(func() {
		list.List(c, state, items, list.Options{
			Label: label, SelectedID: d.Selected[id], Timeline: timeline,
			Limit: limit, Expanded: d.Expanded[id], TrailingWidth: trailing, ActionsWidth: 24,
			RevealActions:    true,
			MoreLabel:        fmt.Sprintf(threadInfoText(c.Locale(), "MoreItems"), max(0, len(items)-limit)),
			LessLabel:        threadInfoText(c.Locale(), "LessItems"),
			OnSelect:         func(key string) { d.Selected[id] = key },
			OnExpandedChange: func(value bool) { d.Expanded[id] = value },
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
	})
}
