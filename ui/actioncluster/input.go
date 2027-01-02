package actioncluster

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// bindTriggerClick guards clicks on the returned trigger via mount's root
// click guard (keeping ObserveInput, OnHover, OnPress, Draw, and DrawOver free
// for callers) while mirroring primary press state into a.pressed for the
// trigger's own face paint.
func bindTriggerClick(target ui.Element, a *clusterAnchor, click func()) {
	c := ui.Current()
	ui.Watch(a.disabled.Get, func(dis, _ bool) {
		if dis {
			a.pressed.Set(false)
		}
	})
	mount.ObserveRelease(target, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				a.pressed.Set(!mount.DisabledSync(target, a.disProbe))
				a.inPressDown = true
				a.pointerToggle = true
				a.pressSawFocus = false
				c.Post(func() { a.inPressDown = false })
			} else {
				a.pressed.Set(false)
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				a.pressed.Set(false)
				c.Post(func() {
					a.pointerToggle = false
					a.pressSawFocus = false
				})
			}
		}
	})
	mount.BindRootGuardedClick(target, func() bool {
		return a.canAct()
	}, click)
}

// bindOverlayClick guards close-button and backdrop clicks
// through mount.BindGuardedClick while forwarding visual press state.
func bindOverlayClick(target ui.Element, pressed *ui.Signal[bool], click func()) {
	if pressed != nil {
		mount.ObservePress(target, pressed.Set)
	}
	mount.BindGuardedClick(target, nil, click)
}

type resolvedItem struct {
	item        Item
	key         string
	shortcutKey ui.Key
	badgeText   string
	hasShortcut bool
}

var emptyPreparedItems preparedItems

// prepareItems resolves unique stable identity keys, deduplicated single-key
// shortcuts, and an O(1) key->index table so shortcut registration, visible
// keycap badges, and item layout/paint lookups stay synchronized and linear.
func prepareItems(items []Item) *preparedItems {
	if len(items) == 0 {
		return &emptyPreparedItems
	}
	out := make([]resolvedItem, len(items))
	ids := make([]string, len(items))
	index := make(map[string]int, len(items))
	for i, it := range items {
		if it.ID != "" {
			if _, exists := index[it.ID]; !exists {
				index[it.ID] = i
			}
		}
	}
	var suffix map[string]int
	var usedKeys map[ui.Key]bool
	hasShortcuts := false

	for i, it := range items {
		key := it.ID
		if key == "" || index[key] != i {
			base := it.ID
			if base == "" {
				base = "#" + strconv.Itoa(i)
			}
			key = base
			for {
				if j, exists := index[key]; !exists || j == i {
					break
				}
				if suffix == nil {
					suffix = make(map[string]int)
				}
				suffix[base]++
				key = base + "#" + strconv.Itoa(suffix[base])
			}
			index[key] = i
		}

		var sk ui.Key
		var badge string
		granted := false
		if !it.Disabled && it.Shortcut != "" {
			if parsedKey, capText, ok := parseShortcutKey(it.Shortcut); ok {
				if usedKeys == nil {
					usedKeys = make(map[ui.Key]bool, 4)
				}
				if !usedKeys[parsedKey] {
					usedKeys[parsedKey] = true
					sk, badge, granted = parsedKey, capText, true
					hasShortcuts = true
				}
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
	}
	return &preparedItems{
		items:        out,
		ids:          ids,
		index:        index,
		hasShortcuts: hasShortcuts,
	}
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
