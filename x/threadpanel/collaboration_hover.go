package threadpanel

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
	"github.com/mira-lake/mila-ui/x/session"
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
	key   string
	label string
	value string
}

type collabHoverMetaSpec struct {
	relation     CollabRelation
	subscription string
	originText   string
	runtimeKind  session.RuntimeKind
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
	rtText := session.RuntimeText(spec.runtimeKind, "")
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
			key:   "worktree",
			label: panelTextFor(locale, "threadPanelCollabFieldWorktree", nil),
			value: wt,
		})
	}
	if dur := strings.TrimSpace(spec.duration); dur != "" {
		fields = append(fields, collabHoverField{
			key:   "duration",
			label: panelTextFor(locale, "threadPanelCollabFieldDuration", nil),
			value: dur,
		})
	}
	return fields
}

func renderCollabMemberHoverCardLive(
	readLive func() collabRowLive,
	readStatus func() threadcore.CollabStatusSummary,
) {
	renderCollabHoverCardBodyLive(func() *collabHoverCardLive {
		lv := readLive()
		st := readStatus()
		m := lv.member
		rel := CollabRelation(lv.entry.Relation)
		statusTone := session.Tone(st.Tone)
		completedCheck := m.Completed && statusTone != session.Error
		statusText := ui.Untrack(func() string { return session.StatusText(statusTone) })
		if completedCheck {
			statusText = panelTextFor(lv.locale, "threadPanelCollabStatusCompleted", nil)
		}
		runtimeKind := effectiveCollabRuntime(rel, m.Runtime)
		leadIcon := m.ProviderIcon
		if leadIcon == nil {
			leadIcon = collabFallbackIcon(rel, runtimeKind)
		}
		fields := buildCollabHoverFields(lv.locale, collabHoverMetaSpec{
			relation:     rel,
			subscription: collabSubscriptionSummary(lv.locale, lv.entry),
			originText:   collabOriginLabel(lv.locale, m.Origin),
			runtimeKind:  runtimeKind,
			worktree:     m.Worktree,
			duration:     collabHoverDuration(lv.entry, statusTone, lv.now),
		})
		return &collabHoverCardLive{
			locale:      lv.locale,
			icon:        leadIcon,
			title:       collabDisplayTitle(m),
			statusText:  statusText,
			completed:   completedCheck,
			tone:        statusTone,
			queuePaused: st.QueuePaused,
			summary:     strings.TrimSpace(m.Summary),
			fields:      fields,
			footer:      collabHoverTimeFooter(lv.locale, m, lv.now),
		}
	})
}

func collabHoverSubtitle(locale, statusText string, completed, queuePaused bool) string {
	subtitle := statusText
	if !completed && queuePaused && subtitle != "" {
		subtitle = panelTextFor(locale, "sessionWithQueuePaused", map[string]any{"status": subtitle})
	}
	return subtitle
}

func isSynonymousCollabStatus(locale, text, subtitle, statusText string, completed bool, tone session.Tone) bool {
	if subtitle != "" && strings.EqualFold(text, strings.TrimSpace(subtitle)) {
		return true
	}
	if statusText != "" && strings.EqualFold(text, strings.TrimSpace(statusText)) {
		return true
	}
	zh := strings.HasPrefix(strings.ToLower(locale), "zh")
	if completed {
		if zh {
			return text == "已完成"
		}
		return strings.EqualFold(text, "Completed")
	}
	if tone == session.Running {
		if zh {
			switch text {
			case "正在执行", "执行中", "运行中":
				return true
			}
			return false
		}
		return strings.EqualFold(text, "Running")
	}
	return false
}

func collabHoverBody(locale, summary, subtitle, statusText string, completed bool, tone session.Tone) string {
	trimmed := strings.TrimSpace(summary)
	if trimmed == "" {
		return ""
	}
	if isSynonymousCollabStatus(locale, trimmed, subtitle, statusText, completed, tone) {
		return ""
	}
	return trimmed
}

type collabHoverCardLive struct {
	locale      string
	icon        *ui.SVG
	title       string
	statusText  string
	completed   bool
	tone        session.Tone
	queuePaused bool
	summary     string
	fields      []collabHoverField
	footer      string
}

func sameCollabHoverCardLive(a, b *collabHoverCardLive) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.locale == b.locale &&
		a.icon == b.icon &&
		a.title == b.title &&
		a.statusText == b.statusText &&
		a.completed == b.completed &&
		a.tone == b.tone &&
		a.queuePaused == b.queuePaused &&
		a.summary == b.summary &&
		a.footer == b.footer &&
		slices.Equal(a.fields, b.fields)
}

func findCollabHoverField(fields []collabHoverField, key string) collabHoverField {
	for _, f := range fields {
		if f.key == key {
			return f
		}
	}
	return collabHoverField{}
}

func renderCollabHoverCardBodyLive(readData func() *collabHoverCardLive) {
	tokens := theme.TokensOf()
	dataMemo := ui.NewMemoFunc(readData, sameCollabHoverCardLive)
	readSubtitle := func() string {
		d := dataMemo.Get()
		return collabHoverSubtitle(d.locale, d.statusText, d.completed, d.queuePaused)
	}
	readBody := func() string {
		d := dataMemo.Get()
		sub := collabHoverSubtitle(d.locale, d.statusText, d.completed, d.queuePaused)
		return collabHoverBody(d.locale, d.summary, sub, d.statusText, d.completed, d.tone)
	}
	fieldKeysMemo := ui.NewMemoFunc(func() []string {
		fs := dataMemo.Get().fields
		keys := make([]string, 0, len(fs))
		for _, f := range fs {
			if f.value != "" {
				keys = append(keys, f.key)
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
								return findCollabHoverField(dataMemo.Get().fields, fk).label
							}).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.NoShrink(true))
							val := ui.Text(func() string {
								return findCollabHoverField(dataMemo.Get().fields, fk).value
							}).Style(s.Grow(1), s.MinWidth(0), paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							if fk == "worktree" {
								val.Style(monoFont(tokens))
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
					ui.Icon(func() *ui.SVG { return dataMemo.Get().icon }).Style(
						s.Width(15),
						s.Height(15),
						s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.IconWellGlyph(s.Color{}) })),
					).AccessHidden(true)
				})
			},
			Title:    func() string { return dataMemo.Get().title },
			Subtitle: readSubtitle,
			Status: func() {
				completedMemo := ui.NewMemo(func() bool { return dataMemo.Get().completed })
				ui.Show(completedMemo.Get, func() {
					ui.Icon(icons.CircleCheck()).Style(s.Width(13), s.Height(13), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				}, func() {
					hasSub := ui.NewMemo(func() bool { return readSubtitle() != "" })
					ui.Show(hasSub.Get, func() {
						session.StatusDot(func() session.Tone { return dataMemo.Get().tone }, session.StatusOptions{
							QueuePaused: func() bool { return dataMemo.Get().queuePaused },
						}).AccessHidden(true).Label("")
					}, func() {
						session.StatusDot(func() session.Tone { return dataMemo.Get().tone }, session.StatusOptions{
							QueuePaused: func() bool { return dataMemo.Get().queuePaused },
						})
					})
				})
			},
			Body:       readBody,
			Extra:      extra,
			FooterIcon: icons.Clock(),
			Footer:     func() string { return dataMemo.Get().footer },
		})
	})
}
