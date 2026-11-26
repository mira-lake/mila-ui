package inlineedit

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type instructionKey struct {
	command   barCommand
	text      string
	mods      ui.Modifiers
	composing bool
	textKey   bool
	live      bool
}

type instructionBatch struct {
	key                instructionKey
	compositionChanged bool
}

func instructionCommand(mods ui.Modifiers, key ui.Key) barCommand {
	switch {
	case key == ui.KeyEscape && mods == 0:
		return dismiss
	case key == ui.KeyEnter && mods == 0:
		return requestRewrite
	case key == ui.KeyEnter && (mods == ui.Ctrl || mods == ui.Super):
		return acceptProposal
	}
	return 0
}

type barInput struct {
	command         barCommand
	fresh, repeated bool
}

// The SDK can reroute a shortcut after a focused control is replaced. Keep
// its original bar and distinguish a held activation key from a new press.
func observeBar(content ui.Element) barInput {
	seen := ui.Local(content, "bar-input", func() barInput { return barInput{} })
	last := *seen
	*seen = barInput{}
	content.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp:
			seen.fresh = true
		case ui.InputKeyDown:
			cmd := instructionCommand(ev.Mods, ev.Key)
			if cmd == 0 && ev.Key != ui.KeySpace {
				return
			}
			if ev.Repeat {
				seen.repeated = true
			} else {
				seen.fresh = true
				seen.command = cmd
			}
		}
	})
	return last
}

func barShortcuts(content ui.Element, actions barActions, command barCommand) {
	escape := content.Shortcut(0, ui.KeyEscape)
	ctrlEnter := content.Shortcut(ui.Ctrl, ui.KeyEnter)
	superEnter := content.Shortcut(ui.Super, ui.KeyEnter)
	if escape && command == dismiss {
		actions.escape()
	} else if (ctrlEnter || superEnter) && command == acceptProposal {
		actions.queue(acceptProposal, "")
	}
}

func instructionKeys(c *ui.Context, editor ui.Element, actions barActions, embedded bool) {
	pending := ui.Local(editor, "instruction-keys", func() instructionBatch { return instructionBatch{} })
	last := *pending
	*pending = instructionBatch{}
	focused := editor.Focused()
	key := last.key
	delivered := key.textKey
	if focused || embedded && key.command != 0 {
		// An in-flow field claims its shortcuts before enclosing controls.
		// In a popup OnTextKey sees keys left to the overlay.
		shortcut := editor.OverlayShortcut
		if embedded {
			shortcut = editor.Shortcut
		}
		escape := shortcut(0, ui.KeyEscape)
		ctrlEnter := shortcut(ui.Ctrl, ui.KeyEnter)
		superEnter := shortcut(ui.Super, ui.KeyEnter)
		delivered = delivered || key.command == dismiss && escape ||
			key.command == acceptProposal && (key.mods == ui.Ctrl && ctrlEnter || key.mods == ui.Super && superEnter)
	}
	marked := editor.Composing()
	composingAtKey := marked
	if key.live || last.compositionChanged {
		composingAtKey = key.composing
	}
	if delivered && !composingAtKey && actions.queue(key.command, key.text) {
		actions.pending.fromField = true
		c.After(0)
	}
	if !focused {
		return
	}

	// A surface delivers composition changes in input order. A direct native
	// client can change only the editor itself between two builds.
	var captured bool
	editor.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			marked = ev.Kind == ui.InputCompose && ev.Text != ""
			pending.compositionChanged = true
		case ui.InputKeyDown:
			command := instructionCommand(ev.Mods, ev.Key)
			captured = !ev.Repeat && command != 0 && (pending.key.command == 0 || pending.key.composing)
			if captured {
				pending.key = instructionKey{command: command, mods: ev.Mods, composing: marked}
			}
		}
	})
	editor.OnTextKey(func(k ui.TextKey) bool {
		command := instructionCommand(k.Mods, k.Key)
		if command == 0 {
			return false
		}
		if captured {
			key := &pending.key
			key.textKey = true
			_, key.live = any(k).(interface{ Composing() bool })
			key.composing = overlay.TextKeyComposing(k, marked)
			if command == requestRewrite {
				key.text = k.Text()
			}
		}
		return true
	})
}
