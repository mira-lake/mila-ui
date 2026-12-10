package threadpanel

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func collabHoverTimeFooter(c *ui.Context, m CollabMember, now time.Time) string {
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
	rel := timer.FormatRelativeTime(ts, now, c.Locale())
	if rel == "" || rel == "—" {
		return ""
	}
	return panelText(c, labelKey, nil) + " · " + rel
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
	reduced     bool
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

func buildCollabHoverFields(c *ui.Context, spec collabHoverMetaSpec) []collabHoverField {
	fields := make([]collabHoverField, 0, 6)
	if role := collabRelationLabel(c, spec.relation); role != "" {
		fields = append(fields, collabHoverField{
			key:   "role",
			label: panelText(c, "threadPanelCollabFieldRole", nil),
			value: role,
		})
	}
	if spec.subscription != "" {
		fields = append(fields, collabHoverField{
			key:   "subscription",
			label: panelText(c, "threadPanelCollabFieldSubscription", nil),
			value: spec.subscription,
		})
	}
	if spec.originText != "" {
		fields = append(fields, collabHoverField{
			key:   "origin",
			label: panelText(c, "threadPanelCollabFieldOrigin", nil),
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
			label: panelText(c, "threadPanelCollabFieldRuntime", nil),
			value: rtText,
		})
	}
	if wt := strings.TrimSpace(spec.worktree); wt != "" {
		fields = append(fields, collabHoverField{
			key:       "worktree",
			label:     panelText(c, "threadPanelCollabFieldWorktree", nil),
			value:     wt,
			monospace: true,
		})
	}
	if dur := strings.TrimSpace(spec.duration); dur != "" {
		fields = append(fields, collabHoverField{
			key:     "duration",
			label:   panelText(c, "threadPanelCollabFieldDuration", nil),
			value:   dur,
			tabular: true,
		})
	}
	return fields
}

func renderCollabMemberHoverCard(
	c *ui.Context,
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

	fields := buildCollabHoverFields(c, collabHoverMetaSpec{
		relation:     rel,
		subscription: subSummary,
		originText:   originText,
		runtimeKind:  runtimeKind,
		worktree:     m.Worktree,
		duration:     collabHoverDuration(spec.entry, statusTone, spec.now),
	})

	renderCollabHoverCardBody(c, collabHoverCardData{
		icon:        leadIcon,
		title:       title,
		statusText:  statusText,
		completed:   completedCheck,
		tone:        statusTone,
		queuePaused: spec.status.QueuePaused,
		summary:     strings.TrimSpace(m.Summary),
		fields:      fields,
		footer:      collabHoverTimeFooter(c, m, spec.now),
		reduced:     spec.reduced,
	})
}

func renderCollabHoverCardBody(c *ui.Context, d collabHoverCardData) {
	tok := theme.TokensOf(c)
	subtitle := d.statusText
	if !d.completed && d.queuePaused && subtitle != "" {
		subtitle = panelText(c, "sessionWithQueuePaused", map[string]any{"status": subtitle})
	}

	var extra func()
	if len(d.fields) > 0 {
		extra = func() {
			divider.Divider(c, divider.Options{Decorative: true})
			ui.Column(c.Key("meta-fields")).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				for _, f := range d.fields {
					if f.value == "" {
						continue
					}
					ui.Row(c.Key("field-" + f.key)).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
						ui.Text(c, f.label).FontSize(tok.Typography.Caption).
							TextColor(tok.Text.Muted).SingleLine().Shrink(0)
						val := ui.Text(c, f.value).Grow(1).MinWidth(0).
							FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).
							TextAlign(ui.End).SingleLine().Ellipsis("…").Selectable()
						if f.monospace {
							val.Font(tok.Typography.MonoFont)
						}
						if f.tabular {
							val.FontFeatures("tnum")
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

	hovercard.Summary(c, hovercard.SummaryOptions{
		Leading: func() {
			well := ui.Row(c).Size(28, 28).Shrink(0).Radius(tok.Radius.Control).
				AlignItems(ui.Center).Justify(ui.Center)
			tok.ApplyIconWell(well, ui.Color{}).Children(func() {
				ui.Icon(c, d.icon).Size(15, 15).TextColor(tok.IconWellGlyph(ui.Color{})).AccessHidden(true)
			})
		},
		Title:    d.title,
		Subtitle: subtitle,
		Status: func() {
			if d.completed {
				ui.Icon(c, icons.CircleCheck()).Size(13, 13).
					TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				return
			}
			status.SessionStatusDot(c, status.SessionStatusOptions{
				Tone:         d.tone,
				Unread:       false,
				QueuePaused:  d.queuePaused,
				ReduceMotion: d.reduced,
			})
		},
		Body:       d.summary,
		Extra:      extra,
		FooterIcon: footerIcon,
		Footer:     d.footer,
	})
}
