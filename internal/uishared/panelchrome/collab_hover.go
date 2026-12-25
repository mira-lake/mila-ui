package panelchrome

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// CollabHoverField is one label/value metadata row inside a collaboration hover card.
type CollabHoverField struct {
	Key   string
	Label string
	Value string
}

// CollabHoverMetaSpec supplies raw collaboration metadata to BuildCollabHoverFields.
type CollabHoverMetaSpec struct {
	Relation     threadcore.CollabRelation
	Subscription string
	OriginText   string
	RuntimeText  string
	KindLabel    string
	Worktree     string
	Duration     string
}

// CollabRelationLabel returns the localized display label for rel.
func CollabRelationLabel(locale string, rel threadcore.CollabRelation) string {
	switch rel {
	case threadcore.CollabRelationParent:
		return i18n.TextFor(locale, "threadPanelCollabRelationParent", nil)
	case threadcore.CollabRelationCurrent:
		return i18n.TextFor(locale, "threadPanelCollabRelationCurrent", nil)
	case threadcore.CollabRelationSibling:
		return i18n.TextFor(locale, "threadPanelCollabRelationSibling", nil)
	case threadcore.CollabRelationChildSession:
		return i18n.TextFor(locale, "threadPanelCollabRelationChildSession", nil)
	case threadcore.CollabRelationSubagent:
		return i18n.TextFor(locale, "threadPanelCollabRelationSubagent", nil)
	default:
		return ""
	}
}

// CollabOriginLabel returns the localized display label for a session spawn origin.
func CollabOriginLabel(locale, origin string) string {
	switch origin {
	case "fork":
		return i18n.TextFor(locale, "threadPanelCollabOriginFork", nil)
	case "cross-model-fork":
		return i18n.TextFor(locale, "threadPanelCollabOriginCrossModelFork", nil)
	default:
		return ""
	}
}

func collabDeliveryModeLabel(locale string, mode threadcore.CollabDeliveryMode) string {
	if mode == threadcore.CollabDeliveryImmediate {
		return i18n.TextFor(locale, "threadPanelCollabDeliveryImmediate", nil)
	}
	return i18n.TextFor(locale, "threadPanelCollabDeliveryQueued", nil)
}

// FormatCollabSubscriptionSummary returns the localized subscription/delivery summary.
func FormatCollabSubscriptionSummary(
	locale string,
	rel threadcore.CollabRelation,
	sub threadcore.CollabSubscription,
	delivery threadcore.CollabDeliveryMode,
	allowUnclassified bool,
) string {
	var effectiveSub threadcore.CollabSubscription
	switch rel {
	case threadcore.CollabRelationSibling, threadcore.CollabRelationChildSession, threadcore.CollabRelationSubagent:
		effectiveSub = threadcore.EffectiveCollabSubscription(rel, sub)
	case "":
		if !allowUnclassified || (sub == "" && delivery == "") {
			return ""
		}
		if sub == threadcore.CollabSubscriptionUnwatched {
			effectiveSub = threadcore.CollabSubscriptionUnwatched
		} else {
			effectiveSub = threadcore.CollabSubscriptionSubscribed
		}
	default:
		return ""
	}
	if effectiveSub == threadcore.CollabSubscriptionSubscribed {
		mode := threadcore.EffectiveCollabDeliveryMode(rel, delivery)
		return i18n.TextFor(locale, "threadPanelCollabSubSubscribed", nil) + " · " + collabDeliveryModeLabel(locale, mode)
	}
	return i18n.TextFor(locale, "threadPanelCollabSubUnwatched", nil)
}

// BuildCollabHoverFields formats non-empty collaboration metadata rows for a hover card.
func BuildCollabHoverFields(locale string, spec CollabHoverMetaSpec) []CollabHoverField {
	fields := make([]CollabHoverField, 0, 6)
	if role := CollabRelationLabel(locale, spec.Relation); role != "" {
		fields = append(fields, CollabHoverField{
			Key:   "role",
			Label: i18n.TextFor(locale, "threadPanelCollabFieldRole", nil),
			Value: role,
		})
	}
	if spec.Subscription != "" {
		fields = append(fields, CollabHoverField{
			Key:   "subscription",
			Label: i18n.TextFor(locale, "threadPanelCollabFieldSubscription", nil),
			Value: spec.Subscription,
		})
	}
	if spec.OriginText != "" {
		fields = append(fields, CollabHoverField{
			Key:   "origin",
			Label: i18n.TextFor(locale, "threadPanelCollabFieldOrigin", nil),
			Value: spec.OriginText,
		})
	}
	rtText := spec.RuntimeText
	if rtText == "" {
		rtText = spec.KindLabel
	}
	if rtText != "" {
		fields = append(fields, CollabHoverField{
			Key:   "runtime",
			Label: i18n.TextFor(locale, "threadPanelCollabFieldRuntime", nil),
			Value: rtText,
		})
	}
	if wt := strings.TrimSpace(spec.Worktree); wt != "" {
		fields = append(fields, CollabHoverField{
			Key:   "worktree",
			Label: i18n.TextFor(locale, "threadPanelCollabFieldWorktree", nil),
			Value: wt,
		})
	}
	if dur := strings.TrimSpace(spec.Duration); dur != "" {
		fields = append(fields, CollabHoverField{
			Key:   "duration",
			Label: i18n.TextFor(locale, "threadPanelCollabFieldDuration", nil),
			Value: dur,
		})
	}
	return fields
}

// CollabHoverSubtitle formats the hover card status subtitle including queue pause.
func CollabHoverSubtitle(locale, statusText string, completed, queuePaused bool) string {
	subtitle := statusText
	if !completed && queuePaused && subtitle != "" {
		subtitle = i18n.TextFor(locale, "sessionWithQueuePaused", map[string]any{"status": subtitle})
	}
	return subtitle
}

func isSynonymousCollabStatus(locale, text, subtitle, statusText string, completed, isRunning bool) bool {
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
	if isRunning {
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

// CollabHoverBody returns summary unless it merely repeats the status wording.
func CollabHoverBody(locale, summary, subtitle, statusText string, completed, isRunning bool) string {
	trimmed := strings.TrimSpace(summary)
	if trimmed == "" {
		return ""
	}
	if isSynonymousCollabStatus(locale, trimmed, subtitle, statusText, completed, isRunning) {
		return ""
	}
	return trimmed
}
