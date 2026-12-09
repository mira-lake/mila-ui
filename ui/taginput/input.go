package taginput

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type tagKey struct {
	value string
	occ   int
}

func (key tagKey) index(values []string) int {
	for i, value := range values {
		if value == key.value {
			if key.occ == 0 {
				return i
			}
			key.occ--
		}
	}
	return -1
}

func tagAt(values []string, i int) tagKey {
	key := tagKey{value: values[i]}
	for _, v := range values[:i] {
		if v == key.value {
			key.occ++
		}
	}
	return key
}

// State retains the current draft and native focus identities for one instance.
// Keep it on the window model, separate from the application's confirmed values.
// Assign Draft directly to replace or clear current text; no backup is retained.
type State struct {
	Draft     string
	editor    ui.Handle
	field     ui.Handle
	tags      map[tagKey]*ui.Handle
	counts    map[string]int
	duplicate string
	input     editorInput
}

// Options configures free-text entry. The host owns validation and persistence.
type Options struct {
	Label, Placeholder, Description string
	Disabled, ReadOnly, Invalid     bool
	// Comma confirms a draft ending in an ASCII comma, including pasted text.
	// Other commas remain literal; this is not a bulk import parser.
	Comma        bool
	ReduceMotion bool
	// OnChange receives an independent full snapshot after an add or removal.
	// Draft edits, rejected duplicates and external assignments do not call it.
	OnChange func([]string)
	// Suggestions enables local completion when non-nil (an empty slice still
	// offers creation). Nil preserves free-entry behavior. Values are strings,
	// matched case-insensitively after trimming; the host retains ownership.
	Suggestions []string
}

// Input edits values using Enter and optional trailing comma confirmation.
// With non-nil Suggestions, Enter chooses only an active candidate or creation
// row; commas are literal. Up/Down navigate; Escape closes without clearing.
// Values are trimmed and deduplicated with strings.EqualFold on entry. Empty
// submissions clear whitespace only. Duplicates retain the draft for correction.
// Blur preserves the draft. With an empty draft, Left/Backspace focuses the last
// tag; arrows navigate tags, Escape returns to editing, Delete/Backspace removes.
// The host may replace values and State.Draft directly, including explicit clears.
// Tag actions locate the rendered occurrence in the host's current values.
// Give each instance a stable Context key and its own State. Passing a nil
// state or values renders a disabled read-only field. Returns the frame.
func Input(c *ui.Context, state *State, values *[]string, o Options) ui.Element {
	previous, next := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		previous, next = next, previous
	}
	tok := theme.TokensOf(c)
	disabled := o.Disabled || state == nil || values == nil
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(6).Disabled(disabled)
	disabled = root.IsDisabled()
	if state == nil {
		state = ui.Local(root, "disabled-state", func() State { return State{} })
	}
	if values == nil {
		values = new([]string)
	}
	if state.tags == nil {
		state.tags = make(map[tagKey]*ui.Handle)
	}
	pool := handlepool.For(c)
	mount.Bind(c, root, "tag-input-mount", state, func(s *State) {
		for _, h := range s.tags {
			pool.Put(*h)
		}
		clear(s.tags)
		s.counts = nil
		pool.Put(s.field)
		pool.Put(s.editor)
		s.field, s.editor = ui.Handle{}, ui.Handle{}
		s.input = editorInput{}
	})
	const maxReusableCounts = 256
	counts := state.counts
	if counts == nil || len(*values) > maxReusableCounts {
		counts = make(map[string]int, len(*values))
		if len(*values) <= maxReusableCounts {
			state.counts = counts
		}
	}
	for _, value := range *values {
		counts[value]++
	}
	for key, h := range state.tags {
		if key.occ >= counts[key.value] {
			pool.Put(*h)
			delete(state.tags, key)
		}
	}
	clear(counts)
	pool = handlepool.For(c)
	if state.field == (ui.Handle{}) {
		state.field = pool.Take()
	}
	if state.editor == (ui.Handle{}) {
		state.editor = pool.Take()
	}
	tagHandle := func(value tagKey) *ui.Handle {
		if h := state.tags[value]; h != nil {
			return h
		}
		h := pool.Take()
		state.tags[value] = &h
		return &h
	}
	if disabled || o.ReadOnly || c.WindowHidden() || !state.field.FocusWithin(c) || !slices.Contains(*values, state.duplicate) || !strings.EqualFold(strings.TrimSpace(state.Draft), strings.TrimSpace(state.duplicate)) {
		state.duplicate = ""
	}
	editable := !disabled && !o.ReadOnly && !c.WindowHidden()
	canEdit := func() bool {
		if !editable || c.WindowHidden() {
			return false
		}
		target := c.Resolve(state.field)
		return target.Valid() && !target.IsDisabled()
	}
	notify := func() {
		if o.OnChange != nil {
			o.OnChange(slices.Clone(*values))
		}
	}
	remove := func(value tagKey) {
		if !canEdit() {
			return
		}
		state.editor.Focus(c)
		index := value.index(*values)
		if index < 0 {
			return
		}
		*values = slices.Delete(slices.Clone(*values), index, index+1)
		state.duplicate = ""
		notify()
	}
	focusNeighbor := func(value tagKey, offset int) {
		index := value.index(*values)
		next := index + offset
		switch {
		case index < 0 || next >= len(*values):
			state.editor.Focus(c)
		case next >= 0:
			tagHandle(tagAt(*values, next)).Focus(c)
		}
	}
	commit := func(draft string, allowNew bool) {
		if !canEdit() {
			return
		}
		value := strings.TrimSpace(draft)
		if value == "" {
			if allowNew {
				state.Draft = ""
				state.duplicate = ""
			}
			return
		}
		for _, existing := range *values {
			if strings.EqualFold(strings.TrimSpace(existing), value) {
				state.Draft = draft
				state.duplicate = existing
				return
			}
		}
		if !allowNew {
			return
		}
		*values = append(slices.Clone(*values), value)
		state.Draft = ""
		state.duplicate = ""
		notify()
	}
	root.Bind(&state.field)
	var cb ui.ComboboxParts
	var field ui.Element
	var composing bool
	submittedQuery := state.input.submittedQuery
	state.input.submittedQuery = nil
	armedText := ""
	armedFromPreedit := false
	if editable {
		armedText = state.input.armedText
		armedFromPreedit = state.input.armedFromPreedit
	}
	state.input.armedText = ""
	state.input.armedFromPreedit = false
	if armedText != "" {
		state.duplicate = ""
		state.Draft += armedText
		if armedFromPreedit {
			state.input.preeditComma = true
		}
	}
	completion := o.Suggestions != nil
	root.Children(func() {
		var label ui.Element
		if o.Label != "" {
			label = ui.Text(c, o.Label).FontSize(tok.Typography.Body).FontWeight(500)
		}
		c.Key("field")
		frame := ui.Row(c).FillWidth().MinWidth(0).MinHeight(38).Wrap().Gap(6).Padding(6).
			AlignItems(ui.Center)
		tok.ApplyControl(frame).Radius(tok.Radius.Control)
		field = frame
		frame.Children(func() {
			var focusedChip ui.Handle
			for _, value := range *values {
				key := tagKey{value: value, occ: counts[value]}
				counts[value]++
				if chipID, focused := renderTagChip(c, state, tok, key, value, tagHandle, o, disabled, editable, previous, next, remove, focusNeighbor); focused {
					focusedChip = chipID
				}
			}
			if focusedChip == (ui.Handle{}) || (state.input.chipOwner != (ui.Handle{}) && state.input.chipOwner != focusedChip) {
				state.input.clearChipIME()
			} else if state.input.chipCandidate != confirmedByEnter {
				// Only a confirmed candidate can still be awaiting text after a build
				// with no marked range.
				state.input.chipCandidate = noCandidate
				if state.input.chipMarked {
					state.input.chipCandidate = awaitingText
				}
			}
			clear(counts)
			cb, composing = renderTagDraftEditor(c, state, values, tok, label, o, tagHandle, completion, editable, previous, armedText, armedFromPreedit, submittedQuery, commit)
		})
		if state.editor.Focused(c) && !disabled {
			ring := tok.Focus.Ring
			if o.Invalid {
				ring = tok.Focus.InvalidRing
			}
			frame.BorderColor(ring)
			tok.ApplyFocusRingRadius(frame, tok.Radius.Control, o.Invalid)
		}
		if o.Invalid {
			frame.BorderColor(tok.Focus.InvalidRing)
		}
		if state.duplicate != "" {
			ui.Text(c, i18n.Text(c, "tagInputDuplicate", map[string]any{"label": state.duplicate})).Role(ui.RoleStatus).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		} else if o.Description != "" {
			ui.Text(c, o.Description).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		}
	})
	if completion {
		wireTagSuggestionPopup(c, state, values, cb, field, o, editable, composing, submittedQuery, commit)
	}
	return root
}

func renderTagChip(
	c *ui.Context,
	state *State,
	tok theme.Tokens,
	key tagKey,
	value string,
	tagHandle func(tagKey) *ui.Handle,
	o Options,
	disabled, editable bool,
	previous, next ui.Key,
	remove func(tagKey),
	focusNeighbor func(tagKey, int),
) (ui.Handle, bool) {
	c.Key(formatTagElementKey(value, key.occ))
	h := tagHandle(key)
	chipID := *h
	focused := h.Focused(c)
	name := value
	if !o.ReadOnly {
		name = i18n.Text(c, "tagClose", map[string]any{"label": value})
	}
	chip := ui.ButtonBase(c).Bind(h).Label(name).
		MinWidth(0).MaxWidthPercent(100).Height(24).Padding(0, 7).Gap(5).
		Radius(tok.Radius.Small).Border(1, tok.Border.Control).Background(tok.Surface.Base).Disabled(disabled || o.ReadOnly).DimDisabled(false)
	edge := tok.Border.Control
	if state.duplicate == value {
		edge = tok.Text.Muted
		chip.Background(tok.Action.GhostHover)
	}
	if focused {
		edge = tok.Focus.Ring
	}
	if !motion.Reduced(c, o.ReduceMotion) {
		edge = chip.AnimateColor("edge", edge, ui.Animation{Duration: theme.DurationFast})
	}
	chip.BorderColor(edge)
	closeColor := tok.Text.Muted
	if editable {
		chip.Cursor(ui.CursorPointer)
		if chip.Hovered() || chip.Pressed() {
			chip.Background(tok.Action.GhostHover)
			if !focused {
				chip.BorderColor(tok.Text.Muted)
			}
			closeColor = tok.Text.Primary
		}
		if chip.Pressed() {
			chip.Background(tok.Action.GhostPressed)
		}
	}
	var text ui.Element
	chip.Children(func() {
		text = ui.Text(c, value).Font(tok.Typography.UIFont).FontSize(tok.Typography.Caption).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1).AccessHidden(true)
		if !o.ReadOnly {
			ui.Icon(c, icons.X()).Size(12, 12).Shrink(0).TextColor(closeColor).AccessHidden(true)
		}
	})
	// Compare native shaping with the committed text box, so only
	// ellipsized values describe themselves on hover/keyboard focus.
	if available := text.Bounds().W; available > 0 {
		width, _ := c.MeasureText(0, ui.Span{Text: value, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Weight: 500})
		if width > available+.5 {
			chip.Tooltip(value)
		}
	}
	if editable {
		bindTagChipIME(c, state, chip, chipID, key, previous, next, remove, focusNeighbor)
	}
	return chipID, focused
}

func bindTagChipIME(
	c *ui.Context,
	state *State,
	chip ui.Element,
	chipID ui.Handle,
	key tagKey,
	previous, next ui.Key,
	remove func(tagKey),
	focusNeighbor func(tagKey, int),
) {
	chipComposing := func() bool {
		return state.input.chipMarked && state.input.chipOwner == chipID
	}
	removeTag := func() { remove(key) }
	keyRemoveTag := func() {
		if !chipComposing() {
			remove(key)
		}
	}
	chip.OnClick(removeTag).OnShortcut(0, ui.KeyBackspace, keyRemoveTag).OnShortcut(0, ui.KeyDelete, keyRemoveTag)
	// Only Backspace/Delete remove an armed tag by keyboard;
	// Enter and Space must not trigger the chip's pointer removal.
	chip.OnShortcut(0, ui.KeyEnter, func() {}).OnShortcut(0, ui.KeySpace, func() {})
	chip.OnShortcut(0, ui.KeyEscape, func() {
		if !chipComposing() {
			state.editor.Focus(c)
		}
	})
	chip.OnShortcut(0, previous, func() {
		if !chipComposing() {
			focusNeighbor(key, -1)
		}
	})
	chip.OnShortcut(0, next, func() {
		if !chipComposing() {
			focusNeighbor(key, 1)
		}
	})
	chip.ObserveInput(func(ev ui.InputEvent) {
		if state.input.chipOwner != (ui.Handle{}) && state.input.chipOwner != chipID {
			state.input.clearChipIME()
		}
		switch ev.Kind {
		case ui.InputCompose:
			state.input.chipMarked = ev.Text != ""
			if state.input.chipMarked {
				state.input.chipOwner = chipID
				state.input.chipCandidate = awaitingText
			}
		case ui.InputKeyDown:
			if state.input.chipMarked && state.input.chipOwner == chipID {
				switch {
				case ev.Key == ui.KeyEnter && ev.Mods == 0:
					state.input.chipCandidate = confirmedByEnter
				case ev.Key == ui.KeyEscape && ev.Mods == 0:
					state.input.chipCandidate = noCandidate
				}
			} else {
				state.input.chipCandidate = noCandidate
			}
		case ui.InputCommand:
			if !state.input.chipMarked || state.input.chipOwner != chipID {
				state.input.chipCandidate = noCandidate
			}
		}
	})
	chip.TextCaret(ui.Rect{W: 1, H: 24}).HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputCompose:
			return true
		case ui.InputText:
			if state.input.chipOwner != (ui.Handle{}) && state.input.chipOwner != chipID {
				state.input.clearChipIME()
			}
			fromPreedit := state.input.chipMarked || state.input.chipCandidate != noCandidate
			state.input.clearChipIME()
			if typed := singleLineText(ev.Text); typed != "" {
				state.input.armedText += typed
				state.input.armedFromPreedit = fromPreedit
				state.editor.Focus(c)
				return true
			}
		}
		return false
	})
}

func renderTagDraftEditor(
	c *ui.Context,
	state *State,
	values *[]string,
	tok theme.Tokens,
	label ui.Element,
	o Options,
	tagHandle func(tagKey) *ui.Handle,
	completion, editable bool,
	previous ui.Key,
	armedText string,
	armedFromPreedit bool,
	submittedQuery *string,
	commit func(string, bool),
) (ui.ComboboxParts, bool) {
	c.Key(0)
	var cb ui.ComboboxParts
	var editor ui.Element
	if completion {
		cb = ui.ComboboxBase(c, &state.Draft)
		editor = cb.Input.AutoComplete(ui.AutoCompleteList)
	} else {
		editor = ui.TextInputBase(c, &state.Draft)
	}
	editor.Bind(&state.editor).Label(o.Label).Placeholder(o.Placeholder).
		ReadOnly(o.ReadOnly).DimDisabled(false).Invalid(o.Invalid).FocusRing(false).MinWidth(80).Grow(1).Height(24).Padding(0, 2).FontSize(tok.Typography.Body)
	if armedText != "" {
		end := utf8.RuneCountInString(state.Draft)
		editor.SetTextSelection(end, end)
		state.editor.Focus(c)
		if completion {
			cb.SetOpen(true)
		} else if o.Comma && !armedFromPreedit && strings.HasSuffix(state.Draft, ",") {
			editor.SetChanged()
		}
	}
	if label.Valid() {
		editor.LabelledBy(label)
	}
	composing := editor.Composing()
	var suppressComma bool
	if editable {
		suppressComma = state.input.bindKeys(editor, composing, state.Draft, completion, previous, func() bool {
			if len(*values) == 0 {
				return false
			}
			tagHandle(tagAt(*values, len(*values)-1)).Focus(c)
			return true
		})
	} else {
		state.input = editorInput{}
	}
	editor.OnChange(func() {
		state.duplicate = ""
		if completion {
			return
		}
		if o.Comma && !suppressComma && strings.HasSuffix(state.Draft, ",") {
			commit(strings.TrimSuffix(state.Draft, ","), true)
		} else if submittedQuery != nil && *submittedQuery == state.Draft && !composing {
			commit(state.Draft, true)
		}
	}).OnSubmit(func() {
		if !composing {
			commit(state.Draft, !completion)
		}
	})
	return cb, composing
}

func wireTagSuggestionPopup(
	c *ui.Context,
	state *State,
	values *[]string,
	cb ui.ComboboxParts,
	field ui.Element,
	o Options,
	editable, composing bool,
	submittedQuery *string,
	commit func(string, bool),
) {
	if !editable || composing {
		cb.SetOpen(false)
	}
	var popupGuard func() bool
	if cb.Open() {
		popupGuard = overlay.WatchAnchor(c, field, nil, func() {
			cb.SetOpen(false)
		})
		if popupGuard == nil && cb.Open() {
			cb.SetOpen(false)
		}
	}
	active := suggestionPopup(c, cb, field, *values, o.Suggestions, state.Draft)
	canChoose := func() bool { return editable && !composing && (popupGuard == nil || popupGuard()) }
	choose := func(choice string) {
		value, valid := suggestionChoice(choice, o.Suggestions, *values, state.Draft)
		if !valid {
			return
		}
		cb.SetOpen(false)
		commit(value, true)
		state.editor.Focus(c)
	}
	if choice, chosen := cb.Chosen(); chosen && canChoose() {
		choose(choice)
	} else if submittedQuery != nil && cb.Open() {
		cb.Input.OnChange(func() {
			if cb.Open() && *submittedQuery == state.Draft && canChoose() {
				if active == "" {
					commit(state.Draft, false)
					return
				}
				choose(active)
			}
		})
	}
}

// singleLineText filters control characters (including line breaks and tabs)
// while preserving printable characters, spaces, combining marks, variation
// selectors and ZWJ format characters used by compound emoji.
func singleLineText(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		if r == '\r' || r == '\n' || r == '\t' || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
