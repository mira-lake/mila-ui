package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

	activeCodeKey artifactRevisionKey
}

// Reset detaches the attached Markdown reader state and clears transient mount
// state while keeping ArtifactViewState reusable across remounts. Safe on a
// nil receiver and idempotent.
func (s *ArtifactViewState) Reset() {
	if s != nil {
		s.Markdown.Reset()
	}
}

// ArtifactViewOptions configures revision selection and reading width for
// ArtifactView. Configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type ArtifactViewOptions struct {
	// Revision optionally supplies the resolved revision to display. When nil or
	// returning a zero revision (empty ID/Path/Content/Summary), ArtifactView
	// displays the latest revision in artifact.Revisions.
	Revision func() ArtifactRevision
	// MaxWidth caps the centered reading column width in DIPs (defaults to 780
	// when <= 0).
	MaxWidth float32
}

type artifactViewResolved struct {
	rev ArtifactRevision
	idx int
}

func resolveArtifactViewRevision(art *Artifact, readRev func() ArtifactRevision) (ArtifactRevision, int) {
	if art == nil {
		return ArtifactRevision{}, -1
	}
	var rev ArtifactRevision
	if readRev != nil {
		rev = readRev()
	}
	if rev.ID == "" && rev.Path == "" && rev.Content == "" && rev.Summary == "" && len(art.Revisions) > 0 {
		idx := len(art.Revisions) - 1
		return art.Revisions[idx], idx
	}
	idx := -1
	if rev.ID == "" {
		for i, r := range art.Revisions {
			if sameArtifactRevision(r, rev) {
				if idx >= 0 {
					return rev, -1
				}
				idx = i
			}
		}
	}
	return rev, idx
}

func resetArtifactCodePosition(code *codeblock.State) {
	if ui.Untrack(func() string { return code.Source() }) != "" {
		code.Select(0, 0)
		code.Editor().SetScrollX(0)
		code.Editor().SetScrollY(0)
	}
}

// ArtifactView renders a standalone workspace artifact tab: a 36-DIP header
// with artifact title, version badge, and path above a centered reading column
// dispatching Markdown docs, code/data blocks, or summary cards.
// Standalone readers receive the full revision content.
func ArtifactView(state *ArtifactViewState, artifact *ui.Signal[*Artifact], o ArtifactViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: ArtifactView requires a non-nil *ArtifactViewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()

	maxW := o.MaxWidth
	if !isFinitePositive(maxW) {
		maxW = artifactViewDefaultMaxWidth
	}

	readArtifact := func() *Artifact {
		state.changes()
		return readPtr(artifact)
	}
	hasArtifact := ui.NewMemo(func() bool { return readArtifact() != nil })

	readTitle := func() string {
		if a := readArtifact(); a != nil {
			return a.Title
		}
		return ""
	}
	resolvedRev := ui.NewMemo(func() *artifactViewResolved {
		rev, idx := resolveArtifactViewRevision(readArtifact(), o.Revision)
		return &artifactViewResolved{rev: rev, idx: idx}
	})
	ui.Watch(resolvedRev.Get, func(r, _ *artifactViewResolved) {
		a := readArtifact()
		if a == nil || a.Kind != ArtifactKindData {
			return
		}
		key := artifactRevisionKey{artifactID: a.ID, valid: true}
		// A host-supplied anonymous revision can outpace the artifact's revision list.
		if o.Revision == nil || r.rev.ID != "" {
			key.revisionID = revisionSelectID(r.rev, r.idx)
		}
		if state.activeCodeKey.valid && state.activeCodeKey != key {
			resetArtifactCodePosition(&state.Code)
		}
		state.activeCodeKey = key
	})
	readRevTag := func() string {
		r := resolvedRev.Get()
		if r.rev.ID == "" && r.idx < 0 {
			return ""
		}
		return versionTag(r.rev.ID, r.idx)
	}
	readRevPath := func() string { return resolvedRev.Get().rev.Path }
	readRevContent := func() string { return resolvedRev.Get().rev.Content }
	readRevLang := func() string { return resolvedRev.Get().rev.Language }
	readRevSummary := func() string { return resolvedRev.Get().rev.Summary }
	readRevSize := func() string { return resolvedRev.Get().rev.SizeLabel }

	root := panelFrame()
	return root.Children(func() {
		ui.Show(hasArtifact, func() {
			ui.Column().Key("artifact-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				ui.Row().Key("artifact-view-bar").Style(
					s.Width(s.Fill),
					s.Height(panelchrome.SubHeaderHeight),
					s.NoShrink(true),
					s.MinWidth(0),
					s.Padding(0, theme.SpaceControl),
					s.Gap(theme.SpaceMicro),
					s.Align(s.Center),
					paintutil.SurfaceSubtle(tokens),
					seamBorderColor(tokens),
					s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
				).Children(func() {
					ui.Icon(icons.Layers()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
					ui.Text(readTitle).Style(paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.MaxWidth(s.Percent(50))).Tooltip(readTitle)
					ui.Show(func() bool { return readRevTag() != "" }, func() {
						badge.Text(readRevTag, badge.Options{
							Tone: func() badge.Tone { return badge.Neutral },
							Size: badge.Small,
						}).Key("rev").Style(s.NoShrink(true), s.MaxWidth(s.Percent(30)), s.Overflow(s.ClipX)).Tooltip(readRevTag)
					})
					hasPath := ui.NewMemo(func() bool { return readRevPath() != "" })
					ui.Show(hasPath, func() {
						ui.Text(readRevPath).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).Tooltip(readRevPath)
					})
				})

				ui.ScrollView().Key("artifact-view-scroll").TrackScroll(scrollState(&state.Scroll)).Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					ui.Column().Key("artifact-view-content").Style(s.Width(s.Fill), s.MaxWidth(maxW), s.MinWidth(0), s.Padding(theme.SpacePanel, theme.SpaceSection), s.Gap(theme.SpaceControl), s.AlignSelf(s.Center)).Children(func() {
						mount.KeyedInt(func() int {
							a := readArtifact()
							if a == nil {
								return 0
							}
							switch a.Kind {
							case ArtifactKindDoc:
								return 1
							case ArtifactKindData:
								return 2
							default:
								return 3
							}
						}, func(branch int) {
							switch branch {
							case 1:
								markdown.Reader(&state.Markdown, readRevContent, markdown.ReaderOptions{
									Label:      readTitle,
									HideHeader: true,
									CopyCode:   true,
								}).Key("artifact-view-md").Style(s.Width(s.Fill), s.MinWidth(0))
							case 2:
								codeblock.CodeBlock(&state.Code, readRevContent, codeblock.Options{
									Title:    func() string { return pathBaseOrTitle(readRevPath(), readTitle()) },
									Language: readRevLang,
									Label:    readTitle,
									Copy:     true,
								}).Key("artifact-view-code")
							case 3:
								ui.Column().Key("artifact-view-summary").Style(
									s.Width(s.Fill),
									s.Padding(theme.SpacePanel),
									s.Gap(theme.SpaceMicro),
									paintutil.CardRadius(tokens),
									paintutil.SubtleBorder(tokens),
									paintutil.SurfaceSubtle(tokens),
								).Children(func() {
									ui.Text(readTitle).Style(paintutil.PrimaryBody(tokens), s.FontWeight(600))
									mount.OptionalText(readRevSummary, paintutil.SecondaryCaption(tokens))
									mount.OptionalText(readRevSize, paintutil.MicroSize(tokens), paintutil.MutedText(tokens), s.FontFeatures("tnum"))
								})
							}
						})
					})
				})
			})
		}, func() {
			ui.Column().Key("artifact-view-missing").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection)).Children(func() {
				ui.Text(i18n.Live(c, "threadPanelArtifactNotFound")).Style(paintutil.SecondaryBody(tokens))
			})
		})
	})
}
