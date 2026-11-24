package editabletext

import (
	"math"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures typography, availability and the host adoption boundary.
// OnConfirm runs at most once per confirmation, with the exact untrimmed text.
// Return an error to retain the draft and show its message; nil ends editing,
// without changing Source or claiming persistence. Update Source in the host to
// adopt. Unchanged confirmation closes without invoking OnConfirm. Blank text is
// allowed unless the host rejects it. A nil OnConfirm behaves as ReadOnly.
// Multiline uses Enter for newline and Ctrl/Command+Enter for confirmation;
// single-line uses Enter. Escape and leaving the whole control cancel.
type Options struct {
	Label, Placeholder string
	FontSize           float32
	FontWeight         int
	Multiline          bool
	MaxLines           int
	ReadOnly, Disabled bool
	OnConfirm          func(Change) error
}

// Text builds a naturally styled native reader/editor with reserved action space.
// Key each instance before calling and retain a distinct State for each field.
// Reading and editing share typography, padding and available text width.
// Click text or the pencil, or focus the text and press Enter/F2, to edit with
// all text selected.
// Read-only text remains selectable/copyable. Confirm/cancel returns focus to the
// text; blur cancellation does not steal the destination's focus. External Source
// changes overwrite the current draft, including during editing. Changing ID
// closes editing. Returned layout is valid only during this build.
func Text(c *ui.Context, s *State, source Source, o Options) ui.Element {
	windowHidden := c.WindowHidden()
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(4).Disabled(o.Disabled || windowHidden)
	mount.Bind(c, root, "editable-text-state", s, (*State).retire)
	laidOut := ui.Local(root, "editable-text-layout", func() bool { return false })
	hasLayout := root.LayoutBounds().H > 0
	unavailable := root.IsDisabled() || (*laidOut && !hasLayout)
	*laidOut = *laidOut || hasLayout
	s.sync(source)
	writable := source.ID != "" && !o.ReadOnly && !unavailable && o.OnConfirm != nil
	if !writable && s.editing {
		s.retire()
	}
	if s.editing && !s.focus {
		if s.group.FocusWithin(c) {
			s.sawFocus = true
		} else if s.sawFocus {
			s.Cancel()
		}
	}
	actionLabel := func(key string) string {
		label := i18n.Text(c, key, nil)
		if o.Label != "" {
			label += ": " + o.Label
		}
		return label
	}
	epoch := s.epoch
	current := func() bool { return s.epoch == epoch && s.source == source }
	begin := func() {
		if !current() || !writable || s.editing {
			return
		}
		s.draft, s.errorText = source.Value, ""
		s.epoch++
		s.editing, s.focus, s.selectAll, s.sawFocus, s.showFocus = true, true, true, false, false
	}
	cancel := func() {
		if !current() || !s.editing {
			return
		}
		s.Cancel()
		s.focus, s.showFocus = true, true
	}
	confirm := func(value string) {
		if !current() || !s.editing || !writable {
			return
		}
		s.draft = value
		if value != source.Value {
			err := o.OnConfirm(Change{ID: source.ID, Revision: source.Revision, Value: value})
			// The callback may explicitly replace/cancel this draft.
			if !current() {
				return
			}
			if err != nil {
				s.errorText, s.focus = err.Error(), true
				return
			}
		}
		s.Cancel()
		s.focus, s.showFocus = true, true
	}
	fontSize := o.FontSize
	if !(fontSize > 0) || math.IsInf(float64(fontSize), 1) {
		fontSize = theme.FontBody
	}
	weight := o.FontWeight
	if weight <= 0 {
		weight = 400
	}
	lines := o.MaxLines
	if lines <= 0 {
		lines = 4
	}
	tok := theme.TokensFor(c.Theme())
	root.Children(func() {
		row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(4).Bind(&s.group)
		if !s.editing && row.Hovered() && writable {
			row.Background(tok.Action.GhostHover).Radius(theme.RadiusControl)
		}
		row.Children(func() {
			c.Key(struct {
				state *State
				epoch uint64
			}{s, epoch})
			var editor ui.Element
			readingName := !s.editing && !o.Multiline
			if readingName {
				display := s.draft
				if display == "" {
					display = o.Placeholder
				}
				editor = ui.Text(c, display).SingleLine().Focusable().Tooltip(s.draft).
					OnShortcut(0, ui.KeyEnter, begin).OnShortcut(0, ui.KeyF2, begin)
				if s.draft == "" {
					editor.TextColor(tok.Text.Muted)
				} else {
					editor.Selectable()
				}
			} else if o.Multiline {
				editor = ui.TextAreaBase(c, &s.draft).Lines(1, lines)
			} else {
				editor = ui.TextInputBase(c, &s.draft)
			}
			composing := editor.Composing()
			editor.Grow(1).MinWidth(0).MinHeight(30).Padding(4, 6).FontSize(fontSize).FontWeight(weight).LineHeight(1.5).
				Label(o.Label).Placeholder(o.Placeholder).ReadOnly(!s.editing).FocusRing(false).Radius(theme.RadiusControl).
				Border(1, ui.Transparent).Bind(&s.editor).Invalid(s.errorText != "").
				OnClick(begin).OnChange(func() {
				if current() {
					s.errorText = ""
				}
			}).
				OnTextKey(func(k ui.TextKey) bool {
					if !current() {
						return false
					}
					if !s.editing {
						if k.Key == ui.KeyEnter || k.Key == ui.KeyF2 {
							begin()
							return writable
						}
						return false
					}
					if (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && textKeyComposing(k, composing) {
						return true
					}
					if k.Key == ui.KeyEscape {
						k.SetText(source.Value)
						cancel()
						return true
					}
					if k.Key == ui.KeyEnter && ((!o.Multiline && k.Mods == 0) || (o.Multiline && (k.Mods == ui.Ctrl || k.Mods == ui.Super))) {
						confirm(k.Text())
						return true
					}
					return false
				})
			if !s.editing && !unavailable && (editor.FocusVisible() || s.showFocus && (s.editor.Focused(c) || s.focus)) {
				editor.BorderColor(tok.Focus.Ring)
			}
			if s.editing {
				tok.ApplyControl(editor).Radius(theme.RadiusControl).BorderColor(tok.Focus.Ring)
			}
			if s.errorText != "" {
				editor.BorderColor(tok.Focus.InvalidRing)
			}
			if s.focus {
				s.editor.Focus(c)
				s.focus = false
			}
			if !s.editing && !readingName && s.readEpoch != s.epoch {
				// A newly bound native editor starts with its caret at the end. Reading
				// must start at the beginning, not inherit the last editing viewport.
				editor.SetTextSelection(0, 0)
				s.readEpoch = s.epoch
			}
			if s.selectAll {
				// Reverse selection keeps the caret and viewport at the beginning.
				editor.SetTextSelection(utf8.RuneCountInString(s.draft), 0)
				s.selectAll = false
			}
			// Both modes reserve two 28 DIP action slots so wrapping never changes
			// simply because the editor was activated.
			// Key the actions separately so an old press cannot click a new draft's action.
			c.Key(struct {
				state       *State
				actionEpoch uint64
			}{s, epoch})
			ui.Row(c).Width(60).Height(max(float32(30), fontSize*1.5+8)).AlignItems(ui.Center).Gap(4).Children(func() {
				style := button.Style{Variant: button.Quiet, Size: button.Small, Disabled: !writable, ReduceMotion: true}
				if s.editing {
					button.IconButton(c, actionLabel("editableTextConfirm"), icons.Check(), style).Size(28, 28).OnClick(func() { confirm(s.draft) }).OnShortcut(0, ui.KeyEscape, cancel)
					button.IconButton(c, actionLabel("editableTextCancel"), icons.X(), style).Size(28, 28).OnClick(cancel).OnShortcut(0, ui.KeyEscape, cancel)
				} else if writable {
					button.IconButton(c, actionLabel("editableTextEdit"), icons.Pencil(), style).Size(28, 28).OnClick(begin)
				}
			})
		})
		if s.errorText != "" {
			ui.Text(c, s.errorText).FontSize(theme.FontCaption).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
		}
	})
	return root
}

func textKeyComposing(k ui.TextKey, composing bool) bool {
	// The enhanced SDK can see IME updates since the last build. The official
	// SDK exposes composition on the element during the build only.
	if live, ok := any(k).(interface{ Composing() bool }); ok {
		return live.Composing()
	}
	return composing
}
