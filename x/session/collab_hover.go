package session

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CollabHoverData holds one reactive collaboration hover-card snapshot rendered
// by [CollabHoverCard].
type CollabHoverData struct {
	// Locale selects localized field labels and status-wording deduplication.
	Locale string
	// Icon is the leading provider or role glyph rendered inside the icon well.
	Icon *ui.SVG
	// Title is the primary collaborator heading.
	Title string
	// StatusText is the localized status wording displayed in the subtitle.
	StatusText string
	// Completed displays a quiet check glyph instead of a live [StatusDot].
	Completed bool
	// Tone selects the typed [StatusDot] tone when Completed is false.
	Tone Tone
	// QueuePaused displays the orthogonal queue-paused mark on the live [StatusDot].
	QueuePaused bool
	// Summary is an optional body description omitted when it repeats StatusText.
	Summary string
	// Relation classifies the collaborator's lineage relationship to the focal session.
	Relation CollabRelation
	// Subscription is the pre-formatted localized subscription/delivery summary row.
	Subscription string
	// Origin classifies how the collaborator session was spawned.
	Origin CollabOrigin
	// RuntimeText is the localized runtime kind label (for example Agent or CLI).
	RuntimeText string
	// KindLabel is an optional fallback role label used when RuntimeText is empty.
	KindLabel string
	// Worktree is the optional Git branch or worktree label shown in monospace.
	Worktree string
	// Duration is the optional formatted execution duration shown with tabular numerals.
	Duration string
	// Footer is the optional trailing timestamp line rendered beside a clock icon.
	Footer string
}

func findCollabHoverField(fields []panelchrome.CollabHoverField, key string) panelchrome.CollabHoverField {
	for _, f := range fields {
		if f.Key == key {
			return f
		}
	}
	return panelchrome.CollabHoverField{}
}

// CollabHoverCard mounts the shared collaboration hover-card body using a typed
// [StatusDot] for active collaborators and a quiet check glyph for settled ones.
// A nil readData renders an empty card snapshot.
func CollabHoverCard(readData func() CollabHoverData) {
	read := readData
	if read == nil {
		read = func() CollabHoverData { return CollabHoverData{} }
	}
	tokens := theme.TokensOf()
	dataMemo := ui.NewMemo(func() CollabHoverData {
		d := read()
		if d.Completed && strings.TrimSpace(d.StatusText) == "" {
			d.StatusText = i18n.TextFor(d.Locale, "threadPanelCollabStatusCompleted", nil)
		}
		return d
	})
	fieldsMemo := ui.NewMemoFunc(func() []panelchrome.CollabHoverField {
		d := dataMemo.Get()
		return panelchrome.BuildCollabHoverFields(d.Locale, panelchrome.CollabHoverMetaSpec{
			Relation:     threadcore.CollabRelation(d.Relation),
			Subscription: d.Subscription,
			OriginText:   panelchrome.CollabOriginLabel(d.Locale, string(d.Origin)),
			RuntimeText:  d.RuntimeText,
			KindLabel:    d.KindLabel,
			Worktree:     d.Worktree,
			Duration:     d.Duration,
		})
	}, slices.Equal)
	readSubtitle := func() string {
		d := dataMemo.Get()
		return panelchrome.CollabHoverSubtitle(d.Locale, d.StatusText, d.Completed, d.QueuePaused)
	}
	readBody := func() string {
		d := dataMemo.Get()
		sub := readSubtitle()
		return panelchrome.CollabHoverBody(d.Locale, d.Summary, sub, d.StatusText, d.Completed, d.Tone == Running)
	}
	fieldKeysMemo := ui.NewMemoFunc(func() []string {
		fs := fieldsMemo.Get()
		keys := make([]string, 0, len(fs))
		for _, f := range fs {
			if f.Value != "" {
				keys = append(keys, f.Key)
			}
		}
		return keys
	}, slices.Equal)
	hasFields := ui.NewMemo(func() bool {
		return len(fieldKeysMemo.Get()) > 0
	})

	mount.KeyedBool(hasFields.Get, func(showExtra bool) {
		var extra func()
		if showExtra {
			extra = func() {
				divider.Divider(divider.Options{Decorative: true})
				ui.Column().Key("meta-fields").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
					mount.ForStrings(fieldKeysMemo.Get, func(fk string) {
						ui.Row().Key("field-"+fk).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
							ui.Text(func() string {
								return findCollabHoverField(fieldsMemo.Get(), fk).Label
							}).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.NoShrink(true))
							val := ui.Text(func() string {
								return findCollabHoverField(fieldsMemo.Get(), fk).Value
							}).Style(s.Grow(1), s.MinWidth(0), paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							if fk == "worktree" {
								val.Style(panelchrome.MonoFont(tokens))
							}
							if fk == "duration" {
								val.Style(s.FontFeatures("tnum"))
							}
						})
					})
				})
			}
		}

		hovercard.Summary(hovercard.SummaryOptions{
			Leading: func() {
				well := ui.Row().Style(
					s.Width(28),
					s.Height(28),
					s.NoShrink(true),
					paintutil.ControlRadius(tokens),
					s.Align(s.Center),
					s.Justify(s.Center),
					theme.Style(func(tok *theme.Tokens) s.Attr { return tok.IconWellStyle(s.Color{}) }),
				)
				well.Children(func() {
					ui.Icon(func() *ui.SVG { return dataMemo.Get().Icon }).Style(
						s.Width(15),
						s.Height(15),
						s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.IconWellGlyph(s.Color{}) })),
					).AccessHidden(true)
				})
			},
			Title:    func() string { return dataMemo.Get().Title },
			Subtitle: readSubtitle,
			Status: func() {
				completedMemo := ui.NewMemo(func() bool { return dataMemo.Get().Completed })
				ui.Show(completedMemo.Get, func() {
					ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				}, func() {
					hasSub := ui.NewMemo(func() bool { return readSubtitle() != "" })
					readTone := func() Tone { return dataMemo.Get().Tone }
					readPaused := func() bool { return dataMemo.Get().QueuePaused }
					ui.Show(hasSub.Get, func() {
						StatusDot(readTone, StatusOptions{QueuePaused: readPaused}).AccessHidden(true).Label("")
					}, func() {
						StatusDot(readTone, StatusOptions{QueuePaused: readPaused})
					})
				})
			},
			Body:       readBody,
			Extra:      extra,
			FooterIcon: icons.Clock(),
			Footer:     func() string { return dataMemo.Get().Footer },
		})
	})
}
