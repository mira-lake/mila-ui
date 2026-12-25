package threadpanel

import "github.com/mira-lake/mila-ui/internal/uikernel/threadcore"

// CollaborationPrefs stores persistent CollaborationPanel filter and
// runtime-tag visibility preferences. Its zero value selects Active filter
// with runtime tags hidden, and marshals to "{}".
type CollaborationPrefs struct {
	// Filter selects CollabFilterActive (default when empty) or CollabFilterAll.
	Filter CollabFilter `json:"filter,omitempty"`
	// ShowRuntimeTags reveals inline runtime-kind tags (Agent, CLI, Exec) on
	// non-subagent rows when true.
	ShowRuntimeTags bool `json:"show_runtime_tags,omitempty"`
}

// EffectiveFilter returns the normalized filter mode, mapping the empty zero
// value to CollabFilterActive.
func (p CollaborationPrefs) EffectiveFilter() CollabFilter {
	return CollabFilter(threadcore.CollaborationPrefs{
		Filter:          threadcore.CollabFilter(p.Filter),
		ShowRuntimeTags: p.ShowRuntimeTags,
	}.EffectiveFilter())
}

// Clone returns a copy of p.
func (p CollaborationPrefs) Clone() CollaborationPrefs {
	return p
}

func notifyCollabPrefsChange(fn func(CollaborationPrefs), prefs *CollaborationPrefs) {
	if fn != nil && prefs != nil {
		fn(prefs.Clone())
	}
}
