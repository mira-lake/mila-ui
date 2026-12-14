package threadpanel

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func collabHoverTimeFooter(locale string, m CollabMember, now time.Time) string {
	if now.IsZero() {
		return ""
	}
	var labelKey string
	var ts time.Time
	switch {
	case m.Completed && !m.FinishedAt.IsZero():
		labelKey, ts = "threadPanelCollabFieldFinished", m.FinishedAt
	case !m.UpdatedAt.IsZero():
		labelKey, ts = "threadPanelCollabFieldUpdated", m.UpdatedAt
	case !m.Completed && !m.StartedAt.IsZero():
		labelKey, ts = "threadPanelCollabFieldStarted", m.StartedAt
	default:
		return ""
	}
	rel := timer.FormatRelativeTime(ts, now, locale)
	if rel == "" || rel == "—" {
		return ""
	}
	return panelTextFor(locale, labelKey, nil) + " · " + rel
}

type collabHoverField struct {
	key       string
	label     string
	value     string
	monospace bool
	tabular   bool
}

type collabHoverCardData struct {
	icon        *ui.SVG
	title       string
	statusText  string
	completed   bool
	tone        status.SessionTone
	queuePaused bool
	summary     string
	fields      []collabHoverField
	footer      string
}

type collabHoverMetaSpec struct {
	relation     CollabRelation
	subscription string
	originText   string
	runtimeKind  status.SessionRuntimeKind
	kindLabel    string
	worktree     string
	duration     string
}

func buildCollabHoverFields(locale string, spec collabHoverMetaSpec) []collabHoverField {
	fields := make([]collabHoverField, 0, 6)
	if role := collabRelationLabel(locale, spec.relation); role != "" {
		fields = append(fields, collabHoverField{
			key:   "role",
			label: panelTextFor(locale, "threadPanelCollabFieldRole", nil),
			value: role,
		})
	}
	if spec.subscription != "" {
		fields = append(fields, collabHoverField{
			key:   "subscription",
			label: panelTextFor(locale, "threadPanelCollabFieldSubscription", nil),
			value: spec.subscription,
		})
	}
	if spec.originText != "" {
		fields = append(fields, collabHoverField{
			key:   "origin",
			label: panelTextFor(locale, "threadPanelCollabFieldOrigin", nil),
			value: spec.originText,
		})
	}
	rtText := status.SessionRuntimeText(spec.runtimeKind, "")
	if rtText == "" {
		rtText = spec.kindLabel
	}
	if rtText != "" {
		fields = append(fields, collabHoverField{
			key:   "runtime",
			label: panelTextFor(locale, "threadPanelCollabFieldRuntime", nil),
			value: rtText,
		})
	}
	if wt := strings.TrimSpace(spec.worktree); wt != "" {
		fields = append(fields, collabHoverField{
			key:       "worktree",
			label:     panelTextFor(locale, "threadPanelCollabFieldWorktree", nil),
			value:     wt,
			monospace: true,
		})
	}
	if dur := strings.TrimSpace(spec.duration); dur != "" {
		fields = append(fields, collabHoverField{
			key:     "duration",
			label:   panelTextFor(locale, "threadPanelCollabFieldDuration", nil),
			value:   dur,
			tabular: true,
		})
	}
	return fields
}

func renderCollabMemberHoverCard(
	spec collabRowSpec,
	title, statusText string,
	completedCheck bool,
	runtimeKind status.SessionRuntimeKind,
	subSummary, originText string,
) {
	m := spec.member
	rel := CollabRelation(spec.entry.Relation)
	statusTone := status.SessionTone(spec.status.Tone)
	leadIcon := m.ProviderIcon
	if leadIcon == nil {
		leadIcon = collabFallbackIcon(rel, runtimeKind)
	}

	fields := buildCollabHoverFields(spec.locale, collabHoverMetaSpec{
		relation:     rel,
		subscription: subSummary,
		originText:   originText,
		runtimeKind:  runtimeKind,
		worktree:     m.Worktree,
		duration:     collabHoverDuration(spec.entry, statusTone, spec.now),
	})

	renderCollabHoverCardBody(spec.locale, collabHoverCardData{
		icon:        leadIcon,
		title:       title,
		statusText:  statusText,
		completed:   completedCheck,
		tone:        statusTone,
		queuePaused: spec.status.QueuePaused,
		summary:     strings.TrimSpace(m.Summary),
		fields:      fields,
		footer:      collabHoverTimeFooter(spec.locale, m, spec.now),
	})
}

func renderCollabHoverCardBody(locale string, d collabHoverCardData) {
	tokens := theme.TokensOf()
	subtitle := d.statusText
	if !d.completed && d.queuePaused && subtitle != "" {
		subtitle = panelTextFor(locale, "sessionWithQueuePaused", map[string]any{"status": subtitle})
	}

	var extra func()
	if len(d.fields) > 0 {
		extra = func() {
			divider.Divider(divider.Options{Decorative: true})
			ui.Column().Key("meta-fields").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
				for _, f := range d.fields {
					if f.value == "" {
						continue
					}
					ui.Row().Key("field-"+f.key).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
						ui.Text(f.label).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.NoShrink(true))
						val := ui.Text(f.value).Style(s.Grow(1), s.MinWidth(0), paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
						if f.monospace {
							val.Style(monoFont(tokens))
						}
						if f.tabular {
							val.Style(s.FontFeatures("tnum"))
						}
					})
				}
			})
		}
	}

	var footerIcon *ui.SVG
	if d.footer != "" {
		footerIcon = icons.Clock()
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
				ui.Icon(d.icon).Style(
					s.Width(15),
					s.Height(15),
					s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.IconWellGlyph(s.Color{}) })),
				).AccessHidden(true)
			})
		},
		Title:    prop.Str(d.title),
		Subtitle: prop.Str(subtitle),
		Status: func() {
			if d.completed {
				ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				return
			}
			status.SessionStatusDot(func() status.SessionTone { return d.tone }, status.SessionStatusOptions{
				QueuePaused: prop.Flag(d.queuePaused),
			})
		},
		Body:       prop.Str(d.summary),
		Extra:      extra,
		FooterIcon: footerIcon,
		Footer:     prop.Str(d.footer),
	})
}
