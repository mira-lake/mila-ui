package turnchanges

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// A raw key may have changed owners. Prefer an exact file match when an
// ID is duplicated, then allow a unique ID to follow a rename.
func (s *fileSnapshot) locate(f FileChange, key string) int {
	if i, ok := s.index[key]; ok && identity(f) == identity(s.files[i]) {
		return i
	}
	match, count := -1, 0
	for i, next := range s.files {
		if next.ID != f.ID {
			continue
		}
		if next.Path == f.Path && (f.ID != "" || f.Path != "") {
			return i
		}
		if f.ID != "" {
			match = i
			count++
		}
	}
	if count == 1 {
		return match
	}
	return -1
}

func (t *turnCard) watchFocus() {
	t.rows = make(map[string]ui.Element)
	var next, prev *fileSnapshot
	var vis, previous *diffviewercore.TurnVisibility
	readers.Watch(func() bool {
		next, vis = t.snapshot.Get(), t.vis.Get()
		return prev == next && vis == previous
	}, func() {
		t.pending = ""
		if prev != nil && vis.Expanded && t.body.FocusWithin() && !t.dis.isDisabled() {
			if previous.HasOverflow && !vis.HasOverflow && t.toggle.Valid() && t.toggle.Focused() {
				t.header.Focus()
			} else if i, ok := prev.index[t.focused]; ok {
				t.recoverFocus(prev, next, vis, i)
			}
		}
		prev, previous = next, vis
	})
}

func (t *turnCard) recoverFocus(prev, next *fileSnapshot, vis *diffviewercore.TurnVisibility, i int) {
	target := next.locate(prev.files[i], t.focused)
	if target < 0 {
		target = t.neighbor(prev, next, vis.VisibleCount, i)
	}
	if target < 0 || target >= vis.VisibleCount {
		key, keys := t.focused, next.keys
		if target >= 0 {
			key = keys[target]
		} else {
			// The original key may already identify an unrelated file.
			keys = nil
		}
		switch diffviewercore.ResolveTurnFocusRecovery(keys, vis.VisibleCount, key, vis.Expanded, false, true, false, vis.HasOverflow, t.state != nil, vis.Disclosable) {
		case diffviewercore.FocusRecoverHeader:
			t.header.Focus()
		case diffviewercore.FocusRecoverToggleMore:
			t.toggle.Focus()
		}
		return
	}
	key := next.keys[target]
	if key == t.focused {
		return
	}
	if row := t.rows[key]; row.Valid() {
		row.Focus()
	} else {
		// The keyed list mounts a newly assigned occurrence after this watch.
		t.pending = key
	}
}

// Search in the previous order so a batch deletion or reorder still
// lands on a surviving neighbor.
func (t *turnCard) neighbor(prev, next *fileSnapshot, visible, i int) int {
	for d := 1; d < len(prev.keys); d++ {
		for _, j := range []int{i + d, i - d} {
			if j < 0 || j >= len(prev.keys) {
				continue
			}
			k, ok := next.index[prev.keys[j]]
			if !ok || k >= visible {
				continue
			}
			old, current := prev.files[j], next.files[k]
			if old.ID == current.ID && (old.ID != "" || old.Path == current.Path) && (t.fallback != nil || t.state != nil && (t.o.RenderPreview != nil || current.Diff != nil)) {
				return k
			}
		}
	}
	return -1
}
