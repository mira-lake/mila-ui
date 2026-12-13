package actioncluster

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// Observe releases on a child so callers can still bind ObserveInput on the trigger.
// Ignore a primary release delivered to a later secondary capture.
func bindTriggerClick(target ui.Element, a *clusterAnchor, click func()) {
	guard := mount.GuardRelease(target, a.probe.IsDisabledSync)
	var edges uint64
	var canceled bool
	target.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			edges = a.probe.DisabledEdges()
			a.pressed.Set(ev.Button == 0)
			canceled = false
		case ui.PointerRelease:
			canceled = ev.Button == 0 && (!a.pressed.Peek() || edges != a.probe.DisabledEdges())
			a.pressed.Set(false)
		case ui.PointerCancel:
			canceled = false
			a.pressed.Set(false)
		}
	})
	target.OnKey(func(ui.KeyEvent) bool {
		canceled = false
		return false
	})
	target.OnClick(func() {
		if !guard.ConsumeBlocked() && !canceled && !a.probe.IsDisabledSync() {
			click()
		}
		canceled = false
	})
}

func bindClusterClick(target ui.Element, host *paintutil.HostProbe, pressed *ui.Signal[bool], click func()) {
	guard := mount.GuardPress(target, host, nil, nil)
	if pressed != nil {
		target.OnPress(pressed.Set)
	}
	target.OnClick(func() {
		if guard.AllowClick() {
			click()
		}
	})
}

type resolvedItem struct {
	item        Item
	key         string
	shortcutKey ui.Key
	badgeText   string
	hasShortcut bool
}

// prepareItems resolves unique stable identity keys, deduplicated single-key
// shortcuts, and an O(1) key->index table so shortcut registration, visible
// keycap badges, and item layout/paint lookups stay synchronized and linear.
func prepareItems(items []Item) ([]resolvedItem, []string, map[string]int) {
	out := make([]resolvedItem, len(items))
	ids := make([]string, len(items))
	index := make(map[string]int, len(items))
	owner := make(map[string]int, len(items))
	for i, it := range items {
		if _, exists := owner[it.ID]; it.ID != "" && !exists {
			owner[it.ID] = i
		}
	}
	suffix := make(map[string]int)
	usedKeys := make(map[ui.Key]bool, len(items))

	for i, it := range items {
		base := it.ID
		if base == "" {
			base = "#" + strconv.Itoa(i)
		}
		key := base
		for {
			if j, exists := owner[key]; !exists || j == i {
				break
			}
			suffix[base]++
			key = base + "#" + strconv.Itoa(suffix[base])
		}
		owner[key] = i

		var sk ui.Key
		var badge string
		granted := false
		if !it.Disabled {
			if parsedKey, capText, ok := parseShortcutKey(it.Shortcut); ok && !usedKeys[parsedKey] {
				usedKeys[parsedKey] = true
				sk, badge, granted = parsedKey, capText, true
			}
		}

		out[i] = resolvedItem{
			item:        it,
			key:         key,
			shortcutKey: sk,
			badgeText:   badge,
			hasShortcut: granted,
		}
		ids[i] = key
		index[key] = i
	}
	return out, ids, index
}

// parseShortcutKey maps a single ASCII letter or digit into its MyGo Key and
// canonical uppercase badge label.
func parseShortcutKey(raw string) (ui.Key, string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) != 1 {
		return ui.KeyUnknown, "", false
	}
	ch := s[0]
	switch {
	case ch >= '0' && ch <= '9':
		return ui.Key0 + ui.Key(ch-'0'), s, true
	case ch >= 'a' && ch <= 'z':
		return ui.KeyA + ui.Key(ch-'a'), strings.ToUpper(s), true
	case ch >= 'A' && ch <= 'Z':
		return ui.KeyA + ui.Key(ch-'A'), s, true
	default:
		return ui.KeyUnknown, "", false
	}
}

func firstEnabledIndex(items []resolvedItem) int {
	for i, ri := range items {
		if !ri.item.Disabled {
			return i
		}
	}
	return -1
}

func lastEnabledIndex(items []resolvedItem) int {
	for i := len(items) - 1; i >= 0; i-- {
		if !items[i].item.Disabled {
			return i
		}
	}
	return -1
}

func stepEnabledIndex(items []resolvedItem, current, delta int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	if current < 0 || current >= n {
		if delta >= 0 {
			return firstEnabledIndex(items)
		}
		return lastEnabledIndex(items)
	}
	for step := 1; step <= n; step++ {
		idx := (current + delta*step) % n
		if idx < 0 {
			idx += n
		}
		if !items[idx].item.Disabled {
			return idx
		}
	}
	return -1
}

func fallbackLabels(c *ui.Context, label, closeLabel string) (string, string) {
	if strings.TrimSpace(label) == "" {
		label = resolveFallbackLabel(c, "actionClusterLabel")
	}
	if strings.TrimSpace(closeLabel) == "" {
		closeLabel = resolveFallbackLabel(c, "actionClusterCloseLabel")
	}
	return label, closeLabel
}

func resolveFallbackLabel(c *ui.Context, key string) string {
	if c != nil {
		if loc := strings.TrimSpace(c.Locale()); loc != "" {
			if i18n.IsChineseLocale(loc) {
				return i18n.Catalog.Format(loc, key, nil)
			}
			// Prefer any host-registered mila.* override matching the actual
			// locale; fall back to English when lookup only reaches the
			// library's zh-Hans source catalog.
			if _, lang, ok := i18n.Catalog.Message(loc, key); ok && lang != i18n.Catalog.Source() {
				return i18n.Catalog.Format(loc, key, nil)
			}
		}
	}
	return i18n.Catalog.Format("en", key, nil)
}
