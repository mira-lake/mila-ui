package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type threadInfoArtifactState struct {
	Version string
	Open    bool
	focus   bool
	anchor  ui.Handle
}

type threadInfoArtifactsModel struct {
	List            list.State
	States          map[string]*threadInfoArtifactState
	Search          bool
	Query, Selected string
	queryField      ui.Handle
	searchButton    ui.Handle
}

func (m *threadInfoArtifactsModel) open(id string) {
	for key, state := range m.States {
		state.Open = key == id
		state.focus = state.Open
	}
}

func threadInfoArtifactGlyph(kind string) *ui.SVG {
	switch kind {
	case "image":
		return icons.Images()
	case "page":
		return icons.Globe()
	case "data":
		return icons.FileJson()
	default:
		return icons.FileText()
	}
}

func threadInfoArtifactDetails(c *ui.Context, d *threadInfoModel, artifact threadInfoArtifact, state *threadInfoArtifactState) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	options := make([]picker.SelectOption, 0, len(artifact.Revisions))
	var revision threadInfoArtifactRevision
	for _, version := range artifact.Revisions {
		options = append(options, picker.SelectOption{ID: version.ID, Label: "v" + version.ID})
		if version.ID == state.Version {
			revision = version
		}
	}
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, threadInfoArtifactGlyph(artifact.Kind)).Size(16, 16).Shrink(0).TextColor(c.Theme().TextMuted)
		ui.Text(c, t(artifact.Title)).FontSize(14).FontWeight(500).MinWidth(0).Grow(1)
		button.IconButton(c.Key("close-details"), t("CloseDetails"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).
			Size(24, 24).OnClick(func() { state.Open = false; state.anchor.Focus(c) })
	})
	descriptions.Descriptions(c, descriptions.Options{Label: t("ArtifactDetails"), Compact: true, LabelWidth: 76, Items: []descriptions.DescriptionItem{
		{ID: "version", Label: t("ArtifactVersion"), SingleLine: true, Content: func() {
			picker.Select(c, &state.Version, options, picker.SelectOptions{Label: t("ArtifactVersion"), Variant: picker.SelectMinimal}).MarginStart(selectMinimalLeadingInset)
		}},
		{ID: "source", Label: t("ArtifactSource"), SingleLine: true, Content: func() {
			if artifact.Source == "" {
				ui.Text(c, t("CurrentThread")).FontSize(13)
				return
			}
			source := threadInfoCollaboratorByID(artifact.Source)
			button.Button(c, t(source.Title), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).
				Padding(0).Height(24).FillWidth().MinWidth(0).Justify(ui.Start).TextColor(c.Theme().Accent).
				Label(t("LocateArtifactSource")).Tooltip(t(source.Title)).OnClick(func() {
				state.Open = false
				d.revealCollaborator(artifact.Source)
			})
		}},
		{ID: "updated", Label: t("Updated"), SingleLine: true, Value: d.Now.Add(-time.Duration(revision.Minutes) * time.Minute).Format("2006-01-02 15:04")},
		{ID: "path", Label: t("ArtifactLocation"), SingleLine: true, Content: func() { threadInfoPath(c, revision.Path, t("CopyArtifactPath")) }},
	}})
}

func renderThreadInfoArtifacts(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	m := &d.Artifacts
	d.section(c, "artifacts", t("Artifacts"), len(threadInfoArtifacts), func() {
		threadInfoSearchAction(c, d.Open["artifacts"], &m.Search, &m.Query, &m.queryField, &m.searchButton, t("Search"), t("CloseSearch"))
	}, func() {
		if m.Search {
			input.StyleInput(c, ui.SearchField(c.Key("artifact-query"), &m.Query)).
				Bind(&m.queryField).Label(t("Search")).Placeholder(t("Search")).FillWidth().
				OnShortcut(0, ui.KeyEscape, func() {
					m.Search, m.Query = false, ""
					m.searchButton.Focus(c)
				})
		}
		needle := strings.ToLower(strings.TrimSpace(m.Query))
		items := make([]list.Item, 0, len(threadInfoArtifacts))
		for _, artifact := range threadInfoArtifacts {
			state := m.States[artifact.ID]
			searchText := t(artifact.Title)
			for _, version := range artifact.Revisions {
				searchText += "\n" + version.Path
			}
			if !strings.Contains(strings.ToLower(searchText), needle) {
				continue
			}
			items = append(items, list.Item{ID: artifact.ID, Title: t(artifact.Title), Icon: threadInfoArtifactGlyph(artifact.Kind), Trailing: func(c *ui.Context) {
				toggle := func() {
					if state.Open {
						state.Open = false
					} else {
						m.open(artifact.ID)
					}
				}
				tTheme := c.Theme()
				black := theme.ModeOf(tTheme) == theme.AppearanceBlack
				anchor := button.Button(c, "v"+state.Version, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).
					Bind(&state.anchor).
					Label(t("ArtifactDetails")+": "+t(artifact.Title)).Description(t("ArtifactDetails")).
					Padding(0, 6).Height(20).MinWidth(28).Radius(4).
					Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).FontWeight(500).FontFeatures("tnum").TextColor(tTheme.TextMuted).
					OnClick(toggle).OnShortcut(0, ui.KeyEnter, toggle)
				active := state.Open || anchor.Hovered() || anchor.FocusVisible()
				if black {
					edge := tTheme.Border.Alpha(.55)
					if active {
						edge = tTheme.TextMuted
						anchor.TextColor(tTheme.Text)
					}
					anchor.Border(1, edge).Background(ui.Transparent)
				} else if active {
					anchor.Background(tTheme.SurfaceHover).Border(1, tTheme.Border.Alpha(.65)).TextColor(tTheme.Text)
				} else {
					anchor.Background(tTheme.Text.Alpha(.045)).Border(1, tTheme.Border.Alpha(.35))
				}
				if state.Open {
					c.Key(state)
				} else {
					anchor.Tooltip(t("ArtifactDetails"))
				}
				popup := ui.PopoverBase(c, anchor, &state.Open, func(panel ui.Element) {
					width, _ := c.Size()
					theme.TokensOf(c).ApplyFloating(panel).Column().Width(min(360, width-24)).MaxWidthPercent(100).MinWidth(0).
						Padding(12).Gap(8).Radius(8).AttachEdgeMargin(12).Label(t("ArtifactDetails")).TabStop(true).FocusRing(false)
					// Focus belongs to the open overlay, so Escape does not also
					// reach the expandable section under the original title.
					if state.focus {
						panel.Focus()
						state.focus = false
					}
					threadInfoArtifactDetails(c, d, artifact, state)
				})
				if popup.Dismissed() && !popup.PressedOutside() {
					state.anchor.Focus(c)
				}
			}})
		}
		artLimit := 0
		if d.FitViewport && !m.Search && d.autoArtifactsLimit > 0 && d.autoArtifactsLimit < len(items) && !d.Expanded["artifacts"] {
			artLimit = d.autoArtifactsLimit
		}
		ui.Column(c.Key("artifact-list")).MinWidth(0).Margin(0, -6).Children(func() {
			list.List(c, &m.List, items, list.Options{
				Label: t("Artifacts"), TrailingWidth: 36, SelectedID: m.Selected, EmptyMessage: t("NoArtifacts"),
				Limit:      artLimit,
				Expanded:   d.Expanded["artifacts"],
				MoreLabel:  fmt.Sprintf(t("MoreItems"), max(0, len(items)-artLimit)),
				LessLabel:  t("LessItems"),
				OnSelect:   func(id string) { m.Selected = id },
				OnActivate: m.open,
				OnExpandedChange: func(value bool) {
					d.Expanded["artifacts"] = value
					if value {
						d.userToggled["artifacts"] = true
					}
				},
			})
		})
	})
}
