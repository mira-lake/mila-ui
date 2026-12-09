package threadpanel

import (
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const artifactViewDefaultMaxWidth float32 = 780

// ArtifactViewState holds caller-owned scroll and reader state for one mounted
// standalone ArtifactView tab. Its zero value is ready to use and requires no
// Close call.
type ArtifactViewState struct {
	// Scroll retains vertical scroll position of the reading canvas.
	Scroll ui.ScrollState
	// Markdown retains reader state for documentation artifacts.
	Markdown markdown.State
	// Code retains code-block state for data/code artifacts.
	Code codeblock.State
}

// ArtifactViewOptions configures revision selection, reading width, and motion
// preference for ArtifactView.
type ArtifactViewOptions struct {
	// Revision optionally supplies the resolved revision to display. When zero
	// (empty ID/Path/Content/Summary), ArtifactView displays the latest revision
	// in artifact.Revisions.
	Revision ArtifactRevision
	// MaxWidth caps the centered reading column width in DIPs (defaults to 780
	// when <= 0).
	MaxWidth float32
	// ReduceMotion additionally disables optional badge/reader transitions.
	ReduceMotion bool
}

// ArtifactView renders a standalone workspace artifact tab: a 36-DIP header
// with artifact title, version badge, and path above a centered reading column
// dispatching Markdown docs, code/data blocks, or summary cards.
func ArtifactView(c *ui.Context, state *ArtifactViewState, artifact *Artifact, o ArtifactViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ArtifactView requires a non-nil *ArtifactViewState")
	}
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)

	if artifact == nil {
		return ui.Column(c.Key("artifact-view-missing")).Fill().Center().
			Padding(theme.SpaceSection).Children(func() {
			ui.Text(c, panelText(c, "threadPanelArtifactNotFound", nil)).
				FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
		})
	}

	rev := o.Revision
	if rev.ID == "" && rev.Path == "" && rev.Content == "" && rev.Summary == "" && len(artifact.Revisions) > 0 {
		rev = artifact.Revisions[len(artifact.Revisions)-1]
	}
	revLabel := "v1"
	if rev.ID != "" {
		revLabel = "v" + strings.TrimPrefix(strings.TrimPrefix(rev.ID, "v"), "V")
	}
	maxW := o.MaxWidth
	if !isFinitePositive(maxW) {
		maxW = artifactViewDefaultMaxWidth
	}

	return ui.Column(c.Key("artifact-view")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c.Key("artifact-view-bar")).FillWidth().Height(fileViewSubHeaderHeight).Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceMicro).AlignItems(ui.Center).
			Background(tok.Surface.Subtle).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
			ui.Icon(c, icons.Layers()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			ui.Text(c, artifact.Title).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Shrink(0)
			badge.Badge(c.Key("rev"), badge.Options{
				Text:         revLabel,
				Tone:         badge.BadgeNeutral,
				Size:         badge.BadgeSmall,
				ReduceMotion: reduced,
			})
			if rev.Path != "" {
				ui.Text(c, rev.Path).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
					SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(rev.Path)
			}
		})

		ui.Scroll(c.Key("artifact-view-scroll")).TrackScroll(&state.Scroll).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			ui.Column(c.Key("artifact-view-content")).FillWidth().MaxWidth(maxW).MinWidth(0).
				Padding(theme.SpacePanel, theme.SpaceSection).Gap(theme.SpaceControl).AlignSelf(ui.Center).Children(func() {
				switch artifact.Kind {
				case ArtifactKindDoc:
					markdown.MarkdownReader(c.Key("artifact-view-md"), &state.Markdown, rev.Content, markdown.MarkdownReaderOptions{
						Label:        artifact.Title,
						HideHeader:   true,
						CopyCode:     true,
						ReduceMotion: reduced,
					})
				case ArtifactKindData:
					codeblock.CodeBlock(c.Key("artifact-view-code"), &state.Code, rev.Content, codeblock.Options{
						Title:    path.Base(rev.Path),
						Language: rev.Language,
						Label:    artifact.Title,
						Copy:     true,
					})
				default:
					ui.Column(c.Key("artifact-view-summary")).FillWidth().Padding(theme.SpacePanel).Gap(theme.SpaceMicro).
						Radius(tok.Radius.Card).Border(theme.BorderWidthBase, tok.Border.Subtle).
						Background(tok.Surface.Subtle).Children(func() {
						ui.Text(c, artifact.Title).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary)
						if rev.Summary != "" {
							ui.Text(c, rev.Summary).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
						}
						if rev.SizeLabel != "" {
							ui.Text(c, rev.SizeLabel).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).FontFeatures("tnum")
						}
					})
				}
			})
		})
	})
}
