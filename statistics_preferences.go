package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
)

// StatisticsItem retains disabled items in their original order, including
// unknown host IDs. Unknown IDs are preserved but not offered for editing.
type StatisticsItem struct {
	ID      string
	Enabled bool
}

// StatisticsPreferenceChange is a detached, immediate adoption intent. Target
// identifies the preference owner, not the session that opened the editor.
type StatisticsPreferenceChange struct {
	Target, Location string
	Version          uint64
	Items            []StatisticsItem
}

// StatisticsPreferencesState belongs to one preference target and location.
// Construct once when loading host preferences, never in a rendering function.
type StatisticsPreferencesState struct {
	target, location string
	version          uint64
	items            []StatisticsItem
	feedback         SaveState
	detail           string
}

// StatisticsCatalog returns the supported display labels in catalog order.
// An unsupported location has no catalog.
func StatisticsCatalog(location string) []Metric {
	ids := []string{"round", "model", "thinking", "elapsed", "total", "speed", "hit", "first", "input", "read", "write", "output", "reasoning"}
	labels := []string{"轮次", "模型", "思考", "耗时", "总计", "输出速度", "缓存命中", "首Token等待", "总输入", "缓存读", "缓存写", "输出", "推理"}
	if location == "session" {
		ids = []string{"round", "total", "input", "output", "hit", "read", "reasoning", "write", "requests", "cost"}
		labels = []string{"累计轮次", "累计Token", "总输入", "总输出", "缓存命中率", "缓存读取", "推理", "缓存写入", "请求次数", "费用"}
	} else if location != "working" && location != "round" {
		return nil
	}
	result := make([]Metric, len(ids))
	for i, id := range ids {
		result[i] = Metric{ID: id, Label: labels[i]}
	}
	return result
}
func statisticsDefaults(location string) []string {
	switch location {
	case "working":
		return []string{"elapsed", "total", "speed"}
	case "round":
		return []string{"model", "thinking", "elapsed", "total", "speed", "hit"}
	case "session":
		return []string{"round", "total", "input", "output", "hit"}
	}
	return nil
}

// NewStatisticsPreferences initializes defaults only if saved is nil. A pointer
// to an empty slice explicitly means all off. Missing supported IDs are appended
// disabled; existing order, unknown IDs and choices are retained. IDs must be
// unique. version is the host's current revision within this target/location.
func NewStatisticsPreferences(target, location string, version uint64, saved *[]StatisticsItem) *StatisticsPreferencesState {
	s := &StatisticsPreferencesState{target: target, location: location, version: version}
	if saved != nil {
		s.items = slices.Clone(*saved)
	} else {
		for _, id := range statisticsDefaults(location) {
			s.items = append(s.items, StatisticsItem{id, true})
		}
	}
	for _, m := range StatisticsCatalog(location) {
		if s.index(m.ID) < 0 {
			s.items = append(s.items, StatisticsItem{ID: m.ID})
		}
	}
	return s
}
func (s *StatisticsPreferencesState) index(id string) int {
	return slices.IndexFunc(s.items, func(x StatisticsItem) bool { return x.ID == id })
}
func (s *StatisticsPreferencesState) supported(id string) bool {
	return slices.ContainsFunc(StatisticsCatalog(s.location), func(m Metric) bool { return m.ID == id })
}

// Snapshot returns a detached copy suitable for host dispatch and receipts.
func (s *StatisticsPreferencesState) Snapshot() StatisticsPreferenceChange {
	return StatisticsPreferenceChange{s.target, s.location, s.version, slices.Clone(s.items)}
}

// IDs returns an explicit selection, including a non-nil empty slice for all off.
// Unknown enabled IDs remain present; renderers omit unsupported IDs.
func (s *StatisticsPreferencesState) IDs() []string {
	ids := []string{}
	for _, x := range s.items {
		if x.Enabled {
			ids = append(ids, x.ID)
		}
	}
	return ids
}
func (s *StatisticsPreferencesState) changed() { s.version++; s.feedback = Saving; s.detail = "" }

// SetEnabled changes a supported field without changing order.
func (s *StatisticsPreferencesState) SetEnabled(id string, enabled bool) bool {
	i := s.index(id)
	if i < 0 || !s.supported(id) || s.items[i].Enabled == enabled {
		return false
	}
	s.items[i].Enabled = enabled
	s.changed()
	return true
}

// Move moves the named supported item one row. Boundary actions are no-ops.
func (s *StatisticsPreferencesState) Move(id string, delta int) bool {
	i := s.index(id)
	j := i + delta
	if !s.supported(id) || i < 0 || (delta != -1 && delta != 1) || j < 0 || j >= len(s.items) {
		return false
	}
	s.items[i], s.items[j] = s.items[j], s.items[i]
	s.changed()
	return true
}

// Restore resets only known fields here. Unknown host entries remain intact.
func (s *StatisticsPreferencesState) Restore() {
	unknown := []StatisticsItem{}
	for _, x := range s.items {
		if !s.supported(x.ID) {
			unknown = append(unknown, x)
		}
	}
	fresh := NewStatisticsPreferences(s.target, s.location, s.version, nil)
	s.items = append(fresh.items, unknown...)
	s.changed()
}

// Receive applies only an exact original target/location/version receipt. It
// never replaces current choices. Host must publish from the original window's
// Window.Update and reject disposed windows/obsolete preference owners.
func (s *StatisticsPreferencesState) Receive(change StatisticsPreferenceChange, state SaveState, detail string) bool {
	if change.Target != s.target || change.Location != s.location || change.Version != s.version {
		return false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown && state != Saving {
		return false
	}
	s.feedback = state
	s.detail = detail
	return true
}

// StatisticsPreferencesOptions supplies immediate changes and optional original
// unknown-result reconciliation. Nil OnChange exposes a readable editor without
// executable editing actions. Check only queries this exact unknown revision.
type StatisticsPreferencesOptions struct {
	OnChange func(StatisticsPreferenceChange)
	Check    func(StatisticsPreferenceChange)
}

// StatisticsPreferences renders one location, composed from native checkboxes,
// shared buttons and SaveFeedback. Render has no dispatch side effects. Retain
// state across tabs and key each location before construction.
func StatisticsPreferences(c *ui.Context, s *StatisticsPreferencesState, o StatisticsPreferencesOptions) ui.Element {
	dispatch := func() { o.OnChange(s.Snapshot()) }
	return ui.Column(c).Gap(SpaceInline).FillWidth().Children(func() {
		for i, item := range s.items {
			label := ""
			for _, m := range StatisticsCatalog(s.location) {
				if m.ID == item.ID {
					label = m.Label
				}
			}
			c.Key(item.ID)
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(SpaceInline).Children(func() {
				if label == "" {
					ui.Text(c, "未支持的项目："+item.ID+"（保留原值）").Grow(1).MinWidth(0)
					return
				}
				enabled := item.Enabled
				c.Key("enabled")
				ui.Checkbox(c, &enabled, label).Grow(1).MinWidth(0).Disabled(o.OnChange == nil).OnClick(func() {
					if s.SetEnabled(item.ID, enabled) {
						dispatch()
					}
				})
				for _, d := range []struct {
					delta       int
					label, face string
				}{{-1, "上移", "↑"}, {1, "下移", "↓"}} {
					c.Key(d.label)
					StyleButton(c, ui.Button(c, d.face), ButtonStyle{Size: Small, Variant: Quiet, Disabled: o.OnChange == nil || i+d.delta < 0 || i+d.delta >= len(s.items)}).Label(label + " · " + d.label).OnClick(func() {
						if s.Move(item.ID, d.delta) {
							dispatch()
						}
					})
				}
			})
		}
		c.Key("restore")
		StyleButton(c, ui.Button(c, "恢复此处默认"), ButtonStyle{Variant: Quiet, Disabled: o.OnChange == nil}).OnClick(func() { s.Restore(); dispatch() })
		SaveFeedback(c, s.feedback, s.detail)
		if s.feedback == SaveUnknown && o.Check != nil {
			original := s.Snapshot()
			StyleButton(c, ui.Button(c, "核对原版本"), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(func() { o.Check(original) })
		}
	})
}
