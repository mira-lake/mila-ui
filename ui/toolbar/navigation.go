package toolbar

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type menuTarget struct {
	group, item string
	row         ui.Element
	disabled    ui.Reader[bool]
}

// MenuParts registers traversal order as rows mount. Rebuild only for
// structural edits, retaining focus by identity or the nearest enabled row.
func mountMenuLevel(order func() []string, build func(add func(string, string) *menuTarget)) {
	var keys []string
	var rows []*menuTarget
	var focus *menuTarget
	var index, generation int
	mount.KeyedInt(func() int {
		next := order()
		if !slices.Equal(keys, next) {
			focus = nil
			for i, r := range rows {
				if r.row.Valid() && ui.Untrack(r.row.Focused) {
					focus, index = r, i
					break
				}
			}
			keys = next
			generation++
		}
		return generation
	}, func(_ int) {
		rows = nil
		build(func(group, item string) *menuTarget {
			target := &menuTarget{group: group, item: item}
			rows = append(rows, target)
			return target
		})
		if focus == nil {
			return
		}
		var best *menuTarget
		for i, r := range rows {
			if !r.row.Valid() || r.disabled.Peek() {
				continue
			}
			if r.item == focus.item && r.group == focus.group {
				best = r
				break
			}
			if best == nil || i <= index {
				best = r
			}
		}
		focus = nil
		if best != nil {
			best.row.Focus()
		}
	})
}

func (m *overflowMenu) headerAction(parts *ui.MenuParts, tokens ui.Reader[*theme.Tokens], label func() string, target *menuTarget, invoke func()) {
	row := button.StyleButton(parts.Item(), button.Style{Variant: button.Quiet, Size: theme.ControlCompact, NoTabStop: true}).KeepOpen().Label(label)
	row.Style(s.MaxWidth(s.Percent(60)), s.Padding(0, 4), s.Align(s.Center))
	row.Children(func() {
		ui.Text(label).Style(paintutil.Caption(tokens), s.MaxLines(1), s.TextColor(func() s.Color { return tokens.Get().Status.Info.Text })).AccessHidden(true)
	})
	pressed := ui.NewSignal(false).OwnedWrite()
	suppress := ui.NewSignal(false).OwnedWrite()
	disabled := ui.NewMemo(func() bool { return m.readDisabled() || label() == "" })
	target.row, target.disabled = row, disabled
	row.Disabled(func() bool { return disabled.Get() || suppress.Get() })
	canChoose := func() bool { return row.Valid() && m.available() && !disabled.Peek() && !suppress.Peek() }
	m.bindMenuPress(row, func() overflowEntry { return overflowEntry{Entry: menu.Entry{Label: label()}} }, disabled, pressed, suppress, canChoose)
	row.OnClick(func() {
		if canChoose() {
			invoke()
		}
	})
}

func invokeGroupAction(groups []menu.MenuGroup, path toolbarcore.MenuPath, key toolbarcore.IdentityKey) {
	if path != (toolbarcore.MenuPath{}) {
		level, gi, ei, disabled := toolbarcore.ResolveMenuPath(&menuGroupLevel{groups: groups}, path)
		if level == nil || disabled || level.EntryDisabled(gi, ei) {
			return
		}
		groups = level.(*menuGroupLevel).groups[gi].Items[ei].Children
	}
	for _, group := range groups {
		if group.ID != key.ID {
			continue
		}
		key.Occurrence--
		if key.Occurrence == 0 {
			if group.ActionLabel != "" && group.OnAction != nil && len(group.Items) > 0 {
				group.OnAction()
			}
			return
		}
	}
}
