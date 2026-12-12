package actioncluster

import (
	"reflect"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// bindClusterClick pairs a captured primary press with a release over the
// same control. Capture can move to another button on a secondary press,
// and the native click follows the button released. The trigger observes
// releases on its host to leave its own ObserveInput available to callers.
func bindClusterClick(target, region ui.Element, pressed *ui.Signal[bool], click func()) {
	c := ui.Current()
	var primary, matched, reject bool
	var pressProbe ui.Element
	if target != region {
		// The public trigger's OnPress can be replaced by its caller. Its
		// native pressed state still reaches a passive child before release.
		target.Group().Children(func() {
			pressProbe = ui.Box().Style(
				s.Position(s.Absolute), s.Size(0),
				s.GroupPressed(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
			).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		})
	} else {
		target.OnPress(func(down bool) {
			// A disable can end the press while the pointer is still captured.
			if !down {
				primary = false
				if pressed != nil {
					pressed.Set(false)
				}
			}
		})
	}
	region.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp {
			// Capture runs before a normal release clears native pressed state.
			matched = primary && ev.Button == 0 && !ev.Canceled
			if matched && pressProbe.Valid() {
				_, _, invertible := pressProbe.WindowToLocal(0, 0)
				matched = !invertible
			}
		}
	})
	target.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary = ev.Button == 0
			matched, reject = false, false
		case ui.PointerRelease:
			reject = ev.Button == 0 && !matched
			primary, matched = false, false
			if reject {
				// A release outside can have no click. Never carry the
				// rejection into keyboard or assistive activation.
				c.Post(func() { reject = false })
			}
		case ui.PointerCancel:
			primary, matched, reject = false, false, false
		default:
			return
		}
		if pressed != nil {
			pressed.Set(primary)
		}
	})
	target.OnClick(func() {
		if reject {
			reject = false
			return
		}
		click()
	})
}

type resolvedItem struct {
	item        Item
	key         string
	shortcutKey ui.Key
	badgeText   string
	hasShortcut bool
}

func normalizeItems[V ui.ListValue[Item]](v V) func() []Item {
	switch x := any(v).(type) {
	case nil:
		return func() []Item { return nil }
	case []Item:
		return func() []Item { return x }
	case func() []Item:
		if x == nil {
			return func() []Item { return nil }
		}
		return x
	case ui.Reader[[]Item]:
		if isNilListReader(x) {
			return func() []Item { return nil }
		}
		return x.Get
	default:
		return func() []Item { return nil }
	}
}

func isNilListReader(r ui.Reader[[]Item]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[[]Item]:
		return x == nil
	case *ui.Memo[[]Item]:
		return x == nil
	case *ui.Async[[]Item]:
		return x == nil
	}
	rv := reflect.ValueOf(r)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return rv.IsNil()
	default:
		return false
	}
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
