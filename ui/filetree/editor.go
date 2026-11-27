package filetree

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
)

func (v *treeView) nameEditor(c *ui.Context) {
	m, o := v.m, v.o
	target, action, gen := m.Edit, m.editAction, m.editGen
	v.builtDraft = gen
	n := m.index[target]
	readOnly := o.ReadOnly || o.Action == nil || n == nil || n.ReadOnly || m.pending != nil
	current := func() bool {
		return v.canAct() && m.Edit == target && m.editGen == gen
	}
	invalidName := fileTreeText(c, "InvalidName")
	commit := func() {
		if !current() || readOnly {
			return
		}
		name := m.Name
		v.queueInput(func(live *treeView) {
			if m.Edit != target || m.editGen != gen || live.o.ReadOnly || live.o.Action == nil {
				return
			}
			node := live.s.prepare(live.o.Compact).index[target]
			if node == nil || node.ReadOnly || m.pending != nil {
				return
			}
			if strings.TrimSpace(name) == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
				m.errorText = invalidName
				return
			}
			if q, ok := live.s.Request(action, target, []Item{target}, name); ok {
				live.o.Action(q)
			}
		})
	}
	cancel := v.cancelDraft(target, gen)
	// Each draft owns its native undo history and any pending button press.
	ui.Row(c.Key(struct {
		model *fileTreeModel
		draft uint64
	}{m, gen})).Bind(v.editor).Disabled(!m.available).Grow(1).MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
		input := ui.TextInput(c.Key(target), &m.Name)
		inputpkg.StyleInput(c, input).Height(28).Grow(1).MinWidth(0).ReadOnly(readOnly).Label(fileTreeText(c, "Name"))
		if m.focusEdit && m.visibleDraft == gen && v.canAct() {
			input.Focus()
			end := utf8.RuneCountInString(m.Name)
			if action == FileTreeRename && n != nil && !n.Directory {
				if dot := strings.LastIndex(m.Name, "."); dot > 0 {
					end = utf8.RuneCountInString(m.Name[:dot])
				}
			}
			input.SetTextSelection(0, end)
			m.focusEdit = false
		}
		marked := input.Composing()
		blockEscape := ui.Local(input, "candidate-escape", func() bool { return false })
		input.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputCompose:
				marked = ev.Text != ""
			case ui.InputText, ui.InputCommand:
				marked = false
			case ui.InputKeyDown:
				if ev.Key == ui.KeyEscape && ev.Mods == 0 {
					*blockEscape = marked
				}
			}
		}).OnTextKey(func(k ui.TextKey) bool {
			composing := (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && overlay.TextKeyComposing(k, marked)
			if composing && k.Key == ui.KeyEscape {
				*blockEscape = true
			}
			return composing
		}).OnSubmit(commit).OnShortcut(0, ui.KeyEscape, func() {
			if !*blockEscape {
				cancel()
			}
		})
		// These buttons also claim Enter when reached by keyboard inside the outline.
		confirm := button.IconButton(c, fileTreeText(c, "Confirm"), icons.Check(), button.Style{Variant: button.Quiet, Size: button.Small, Disabled: readOnly})
		bindNameAction(confirm, &marked, commit)
		dismiss := button.IconButton(c, fileTreeText(c, "Cancel"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small, Disabled: m.pending != nil})
		bindNameAction(dismiss, &marked, cancel)
	})
}

func (v *treeView) cancelDraft(target Item, gen uint64) func() {
	return func() {
		v.queueInput(func(live *treeView) {
			if live.m.Edit == target && live.m.editGen == gen {
				live.s.CancelEdit()
			}
		})
	}
}

type nameGesture struct {
	pressed, markedAtPress bool
	released, allowClick   bool
}

func bindNameAction(b ui.Element, marked *bool, action func()) {
	g := ui.Local(b, "gesture", func() nameGesture { return nameGesture{} })
	allow := !*marked
	if g.released {
		allow = g.allowClick
	}
	g.released, g.allowClick = false, false
	if _, held := b.PressedButton(); !held {
		g.pressed = false
	}
	b.KeepFocus().ObserveInput(func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			g.pressed, g.markedAtPress = true, *marked
		case ui.InputPointerUp:
			if g.pressed && !ev.Canceled {
				g.released = true
				g.allowClick = g.allowClick || (!g.markedAtPress && !*marked)
			}
			g.pressed = false
		}
	}).OnClick(func() {
		if allow {
			action()
		}
	}).OnShortcut(0, ui.KeyEnter, func() {
		if !*marked {
			action()
		}
	})
}
