package threadpanel

import (
	"path"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func withPanelReduced(reduced bool, build func(), attrs ...s.Attr) {
	if !reduced {
		build()
		return
	}
	el := theme.WithReducedMotion(readers.FlagOf(prop.True), build)
	if len(attrs) > 0 {
		el.Style(attrs...)
	}
}

const artifactViewDefaultMaxWidth float32 = 780

// ArtifactViewState holds caller-owned scroll and reader state for one mounted
// standalone ArtifactView tab. Its zero value is ready to use.
type ArtifactViewState struct {
	panelUpdates
	// Scroll retains vertical scroll position of the reading canvas.
	Scroll *ui.ScrollState
	// Markdown retains reader state for documentation artifacts.
	Markdown markdown.State
	// Code retains code-block state for data/code artifacts.
	Code codeblock.State
}

// Close dismisses the attached Markdown reader and releases its resources.
// It is safe to call on a nil receiver or more than once.
func (s *ArtifactViewState) Close() {
	if s != nil {
		s.Markdown.Close()
	}
}

// ArtifactViewOptions configures revision selection, reading width, and motion
// preference for ArtifactView.
type ArtifactViewOptions struct {
	// Snapshot reads the current document and its display options.
	Snapshot func() (*Artifact, ArtifactViewOptions)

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
func ArtifactView(state *ArtifactViewState, artifact *Artifact, o ArtifactViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ArtifactView requires a non-nil *ArtifactViewState")
	}

	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, nil, artifact, o, o.Snapshot, func(d *Artifact, options ArtifactViewOptions) { renderArtifactView(state, d, options) })
	})
}

func renderArtifactView(state *ArtifactViewState, artifact *Artifact, o ArtifactViewOptions) ui.Element {
	tok := *theme.TokensOf().Peek()
	reduced := motion.Reduced(o.ReduceMotion).Peek()

	if artifact == nil {
		return ui.Column().Key("artifact-view-missing").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection)).Children(func() {
			ui.Text(panelText("threadPanelArtifactNotFound", nil)).
				Style(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Secondary))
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

	return ui.Column().Key("artifact-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Row().Key("artifact-view-bar").Style(s.Width(s.Fill), s.Height(fileViewSubHeaderHeight), s.NoShrink(true), s.MinWidth(0), s.Padding(0, theme.SpaceControl), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Background(tok.Surface.Subtle), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
			ui.Icon(icons.Layers()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
			ui.Text(artifact.Title).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"), s.NoShrink(true))
			withPanelReduced(reduced, func() {
				badge.Text(revLabel, badge.Options{
					Tone: func() badge.Tone { return badge.BadgeNeutral },
					Size: badge.BadgeSmall,
				}).Key("rev")
			}, s.NoShrink(true))
			if rev.Path != "" {
				ui.Text(rev.Path).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).Tooltip(rev.Path)
			}
		})

		ui.ScrollView().Key("artifact-view-scroll").TrackScroll(scrollState(&state.Scroll)).Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Column().Key("artifact-view-content").Style(s.Width(s.Fill), s.MaxWidth(maxW), s.MinWidth(0), s.Padding(theme.SpacePanel, theme.SpaceSection), s.Gap(theme.SpaceControl), s.AlignSelf(s.Center)).Children(func() {
				switch artifact.Kind {
				case ArtifactKindDoc:
					withPanelReduced(reduced, func() {
						markdown.MarkdownReader(&state.Markdown, rev.Content, markdown.MarkdownReaderOptions{
							Label:      prop.Str(artifact.Title),
							HideHeader: true,
							CopyCode:   true,
						}).Key("artifact-view-md")
					}, s.Width(s.Fill), s.MinWidth(0))
				case ArtifactKindData:
					codeblock.CodeBlock(&state.Code, rev.Content, codeblock.Options{
						Title:    prop.Str(path.Base(rev.Path)),
						Language: prop.Str(rev.Language),
						Label:    prop.Str(artifact.Title),
						Copy:     true,
					}).Key("artifact-view-code")
				default:
					ui.Column().Key("artifact-view-summary").Style(s.Width(s.Fill), s.Padding(theme.SpacePanel), s.Gap(theme.SpaceMicro), s.Radius(tok.Radius.Card), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle), s.Background(tok.Surface.Subtle)).Children(func() {
						ui.Text(artifact.Title).Style(s.FontSize(tok.Typography.Body), s.FontWeight(600), s.TextColor(tok.Text.Primary))
						if rev.Summary != "" {
							ui.Text(rev.Summary).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary))
						}
						if rev.SizeLabel != "" {
							ui.Text(rev.SizeLabel).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.FontFeatures("tnum"))
						}
					})
				}
			})
		})
	})
}
