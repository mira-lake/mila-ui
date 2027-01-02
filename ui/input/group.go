package input

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// InputSegment is one independently edited member of a compact input group.
// Width <= 0 shares remaining space. Supply stable IDs and retained value signals.
type InputSegment struct {
	// ID uniquely identifies the segment so reordering preserves native focus and undo state.
	ID string
	// Value binds the segment's editable text; nil creates a local fallback draft.
	Value *ui.Signal[string]
	// Options configures the segment's underlying Input control.
	Options Options
	// Width sets a fixed segment width in DIP when positive; nonpositive shares remaining space.
	Width float32
	// Ref optionally receives the segment's underlying native editor Element while mounted.
	Ref *ui.Element
	// Disabled optionally disables this segment's editor reactively.
	Disabled prop.Bool
}

type indexedSegment struct {
	seg   InputSegment
	index int
	total int
}

type preparedSegments struct {
	ids      []string
	keys     []string
	keyIndex map[string]int
	slots    []indexedSegment
}

func (p *preparedSegments) lookup(k string) *indexedSegment {
	if idx, ok := p.keyIndex[k]; ok {
		return &p.slots[idx]
	}
	return nil
}

type segmentMountKey struct {
	val      *ui.Signal[string]
	size     theme.ControlSize
	password bool
	reveal   *ui.Signal[bool]
}

func mountKeyForSegment(seg InputSegment) segmentMountKey {
	return segmentMountKey{
		val:      seg.Value,
		size:     seg.Options.Size,
		password: seg.Options.Password,
		reveal:   seg.Options.Reveal,
	}
}

func segmentID(seg InputSegment, i int) string {
	if seg.ID != "" {
		return seg.ID
	}
	return "#" + strconv.Itoa(i)
}

func prepareSegments(items []InputSegment, prevList ...*preparedSegments) *preparedSegments {
	var prev *preparedSegments
	if len(prevList) > 0 {
		prev = prevList[0]
	}
	n := len(items)
	slots := make([]indexedSegment, n)
	if prev != nil && len(prev.ids) == n {
		same := true
		for i, seg := range items {
			if segmentID(seg, i) != prev.ids[i] {
				same = false
				break
			}
		}
		if same {
			for i, seg := range items {
				slots[i] = indexedSegment{seg: seg, index: i, total: n}
			}
			return &preparedSegments{
				ids:      prev.ids,
				keys:     prev.keys,
				keyIndex: prev.keyIndex,
				slots:    slots,
			}
		}
	}

	ids := make([]string, n)
	keys := make([]string, n)
	keyIndex := make(map[string]int, n)
	counts := make(keyutil.Occurrences, n)
	for i, seg := range items {
		id := segmentID(seg, i)
		ids[i] = id
		k := counts.Next(id).Label("input-segment-")
		keys[i] = k
		keyIndex[k] = i
		slots[i] = indexedSegment{seg: seg, index: i, total: n}
	}
	return &preparedSegments{
		ids:      ids,
		keys:     keys,
		keyIndex: keyIndex,
		slots:    slots,
	}
}

func bindSegmentRef(ref *ui.Element, ed *ui.TextInputElement) {
	if ref == nil || ed == nil {
		return
	}
	el := ed.Element
	*ref = el
	ui.OnCleanup(func() {
		if *ref == el {
			*ref = ui.Element{}
		}
	})
}

func liveSegmentOptions(entryMemo *ui.Memo[*indexedSegment], base Options) Options {
	return Options{
		Label:       func() string { return prop.ReadText(entryMemo.Get().seg.Options.Label) },
		Placeholder: func() string { return prop.ReadText(entryMemo.Get().seg.Options.Placeholder) },
		Prefix:      func() string { return prop.ReadText(entryMemo.Get().seg.Options.Prefix) },
		Suffix:      func() string { return prop.ReadText(entryMemo.Get().seg.Options.Suffix) },
		Icon: func() *ui.SVG {
			if fn := entryMemo.Get().seg.Options.Icon; fn != nil {
				return fn()
			}
			return nil
		},
		EndIcon: func() *ui.SVG {
			if fn := entryMemo.Get().seg.Options.EndIcon; fn != nil {
				return fn()
			}
			return nil
		},
		BorderColor: func() s.Color {
			if fn := entryMemo.Get().seg.Options.BorderColor; fn != nil {
				return fn()
			}
			return s.Color{}
		},
		ReadOnly:   func() bool { return prop.ReadBool(entryMemo.Get().seg.Options.ReadOnly) },
		Invalid:    func() bool { return prop.ReadBool(entryMemo.Get().seg.Options.Invalid) },
		Size:       base.Size,
		Appearance: base.Appearance,
		Password:   base.Password,
		Reveal:     base.Reveal,
		MaxLength:  base.MaxLength,
	}
}

// Group joins fields without mixing their values, labels or editing state.
// This is for independent fields (area code/phone), not OTP or segmented choice.
// Reordering segments by stable ID preserves native focus and independent undo.
func Group[S ui.StringValue, V ui.ListValue[InputSegment]](label S, segments V) ui.Element {
	return mountInputGroup(groupLabelFor(label), readers.ListOf[InputSegment](segments))
}

// Wait for disabled bindings and keyed replacements to settle. A host focus
// change takes priority, and an exiting owner must not read disposed memos.
func afterInputFocusLoss() func(ui.Element, func()) {
	c := ui.Current()
	alive := mount.Alive()
	return func(holder ui.Element, restore func()) {
		// Keep focus within a surviving slot so a host Blur cancels the handoff.
		holder.Focus(ui.FocusOptions{PreventScroll: true, NoRing: true})
		c.Post(func() {
			if !*alive || !holder.Focused() {
				return
			}
			if c.WindowActive().Peek() && !c.WindowHidden().Peek() {
				restore()
			}
			if holder.Focused() {
				c.Blur()
			}
		})
	}
}

type segmentTarget struct {
	box      ui.Element
	editor   *ui.TextInputElement
	disabled ui.Reader[bool]
}

func (t segmentTarget) focused() bool {
	return t.box.Valid() && ui.Untrack(t.box.FocusWithin)
}

func (t segmentTarget) focus(holder ui.Element) bool {
	if t.editor == nil || !t.editor.Valid() || (t.disabled != nil && t.disabled.Peek()) {
		return false
	}
	// A focus handler can redirect to another field or overlay.
	t.editor.Focus(ui.FocusOptions{PreventScroll: true})
	return !holder.Focused()
}

func mountInputGroup(label groupLabel, segments readers.List[InputSegment]) ui.Element {
	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Role(ui.RoleGroup)
	label.bindLabel(root)
	afterLoss := afterInputFocusLoss()
	var current func() *preparedSegments
	targets := make(map[string]segmentTarget)
	restore := func(k string, index int, holder ui.Element) {
		afterLoss(holder, func() {
			list := current()
			next := min(index, len(list.keys))
			prev := next - 1
			if i, ok := list.keyIndex[k]; ok {
				if targets[k].focus(holder) {
					return
				}
				next, prev = i+1, i-1
			}
			for ; next < len(list.keys) || prev >= 0; next, prev = next+1, prev-1 {
				if next < len(list.keys) && targets[list.keys[next]].focus(holder) {
					return
				}
				if prev >= 0 && targets[list.keys[prev]].focus(holder) {
					return
				}
			}
		})
	}
	bind := func(k string, box ui.Element, ed *ui.TextInputElement, disabled ui.Reader[bool]) {
		target := segmentTarget{box, ed, disabled}
		targets[k] = target
		// An inherited repeat must not delete the new editor's selection.
		var pressed ui.Key
		ed.OnFocus(func(bool) { pressed = 0 })
		ed.OnKey(func(ev ui.KeyEvent) bool {
			if !ev.Repeat {
				pressed = ev.Key
			}
			return ev.Repeat && ev.Key != pressed && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete)
		})
		ui.OnCleanup(func() {
			if targets[k].editor == ed {
				delete(targets, k)
			}
		})
		if disabled != nil {
			readers.WatchBool(disabled.Get, func(dis, _ bool) {
				if dis && target.focused() {
					restore(k, current().keyIndex[k], box)
				}
				ed.Disabled(dis)
			})
		}
	}
	if segments.Live == nil {
		initList := segments.Static
		list := prepareSegments(initList)
		current = func() *preparedSegments { return list }
		root.Children(func() {
			total := len(initList)
			for i, seg := range initList {
				idx := i
				cell := ui.Column().Style(s.MinWidth(0))
				if seg.Width > 0 {
					cell.Style(s.Width(seg.Width), s.NoShrink(true))
				} else {
					cell.Style(s.Grow(1))
				}
				var disabled ui.Reader[bool]
				if seg.Disabled != nil {
					// Sample once for preedit cancellation, native Disabled and stacking.
					disabled = ui.NewMemo(seg.Disabled)
					seg.Disabled = disabled.Get
				}
				var edDis ui.Reader[bool]
				cell.Children(func() {
					_, ed := inputControl(seg.Value, seg.Options, inputControlCfg{
						segmentDisabled: seg.Disabled,
						groupCorners: func() (bool, bool, bool) {
							return idx == 0, idx == total-1, idx > 0
						},
						onEditor: func(_ *ui.TextInputElement, ctx *inputSlotCtx) {
							edDis = ctx.Disabled
						},
					})
					bind(list.keys[i], cell, ed, disabled)
					bindSegmentRef(seg.Ref, ed)
				})
				if seg.Options.Appearance != Borderless {
					cell.Style(s.ZIndex(func() int {
						if cell.Valid() && cell.FocusWithin() && (edDis == nil || !edDis.Get()) && !prop.ReadBool(seg.Disabled) {
							return 1
						}
						return 0
					}))
				}
			}
		})
		return root
	}

	var prevPrepared *preparedSegments
	entries := ui.NewMemoFunc(func() *preparedSegments {
		prevPrepared = prepareSegments(segments.Live(), prevPrepared)
		return prevPrepared
	}, nil)
	var cachedKeys []string
	var hasKeys bool
	keysVer := readers.VersionMemo(func() bool {
		next := entries.Get().keys
		if !hasKeys || !slices.Equal(cachedKeys, next) {
			cachedKeys, hasKeys = next, true
			return true
		}
		return false
	})
	keysFn := func() []string {
		keysVer.Get()
		return cachedKeys
	}
	current = entries.Peek
	winHidden := ui.Current().WindowHidden()
	// Observe removals before For disposes the focused editor.
	var prior []string
	readers.WatchUint64(keysVer.Get, func(_, _ uint64) {
		next := entries.Peek()
		if ui.Untrack(root.FocusWithin) {
			for i, k := range prior {
				if next.lookup(k) == nil && targets[k].focused() {
					// Retiring a segment must not commit marked text on blur.
					targets[k].editor.InputMethod(false)
					restore(k, i, root)
					break
				}
			}
		}
		prior = next.keys
	})

	root.Children(func() {
		ui.For[string, string](keysFn, func(k string) string { return k }, func(k string) {
			rowAlive := true
			var (
				localDraft *ui.Signal[string]
				cell       ui.Element
				curEd      *ui.TextInputElement
				boundRef   *ui.Element
				boundEl    ui.Element
			)
			syncRef := func(nextRef *ui.Element, el ui.Element) {
				if boundRef != nil && boundRef != nextRef && *boundRef == boundEl {
					*boundRef = ui.Element{}
				}
				boundRef = nextRef
				boundEl = el
				if boundRef != nil && el.Valid() {
					*boundRef = el
				}
			}
			ui.OnCleanup(func() {
				rowAlive = false
				if boundRef != nil && *boundRef == boundEl {
					*boundRef = ui.Element{}
				}
				boundRef = nil
				boundEl = ui.Element{}
				curEd = nil
			})

			lastEntry := entries.Peek().lookup(k)
			entryMemo := ui.NewMemoFunc(func() *indexedSegment {
				p := entries.Get()
				if e := p.lookup(k); e != nil {
					lastEntry = e
					return e
				}
				return &indexedSegment{seg: lastEntry.seg, index: -1, total: len(p.keys)}
			}, nil)

			var curWidth float32
			var hasWidth bool
			widthVer := readers.VersionMemo(func() bool {
				next := entryMemo.Get().seg.Width
				if !hasWidth || next != curWidth {
					curWidth, hasWidth = next, true
					return true
				}
				return false
			})
			var curMask int
			var hasMask bool
			cornerVer := readers.VersionMemo(func() bool {
				e := entryMemo.Get()
				var m int
				if e.index == 0 {
					m |= 1
				}
				if e.index >= 0 && e.index == e.total-1 {
					m |= 2
				}
				if e.index > 0 {
					m |= 4
				}
				if !hasMask || m != curMask {
					curMask, hasMask = m, true
					return true
				}
				return false
			})
			disabledMemo := ui.NewMemo(func() bool { return prop.ReadBool(entryMemo.Get().seg.Disabled) })
			appearance := ui.NewMemo(func() inputframe.Appearance { return inputframe.Appearance(entryMemo.Get().seg.Options.Appearance) })

			rowGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
			readers.WatchAny(func() any {
				_ = winHidden.Get()
				return mountKeyForSegment(entryMemo.Get().seg)
			}, func(_, prev any) {
				if !rowAlive || prev == nil {
					return
				}
				if curEd != nil && curEd.Valid() {
					curEd.InputMethod(false)
					if targets[k].focused() {
						restore(k, entryMemo.Peek().index, cell)
					}
				}
				rowGenSig.Set(rowGenSig.Peek() + 1)
			})
			readers.WatchAny(func() any {
				_ = winHidden.Get()
				return entryMemo.Get().seg.Ref
			}, func(next, prev any) {
				if !rowAlive || prev == nil || curEd == nil || !curEd.Valid() {
					return
				}
				ref, _ := next.(*ui.Element)
				syncRef(ref, curEd.Element)
			})
			readers.WatchAny(func() any {
				_ = winHidden.Get()
				return entryMemo.Get().seg.Options.MaxLength
			}, func(next, prev any) {
				if !rowAlive || prev == nil || curEd == nil || !curEd.Valid() {
					return
				}
				n := next.(int)
				if n < 0 {
					n = 0
				}
				curEd.MaxLength(n)
			})

			cell = ui.Column().Style(s.MinWidth(0), s.Dynamic(func() s.Attr {
				widthVer.Get()
				if curWidth > 0 {
					return s.Of(s.Width(curWidth), s.NoShrink(true))
				}
				return s.Grow(1)
			}))
			cell.Style(s.ZIndex(func() int {
				if appearance.Get() != inputframe.Borderless && !disabledMemo.Get() && cell.Valid() && cell.FocusWithin() {
					return 1
				}
				return 0
			}))
			cell.Children(func() {
				ui.DynamicOn(rowGenSig.Get, func(_ uint64) {
					seg := entryMemo.Peek().seg
					val := seg.Value
					if val != nil {
						localDraft = nil
					} else {
						if localDraft == nil {
							localDraft = ui.NewSignal("")
						}
						val = localDraft
					}
					box := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
					box.Children(func() {
						liveOpts := liveSegmentOptions(entryMemo, seg.Options)
						_, ed := inputControl(val, liveOpts, inputControlCfg{
							segmentDisabled: disabledMemo.Get,
							liveAppearance:  appearance.Get,
							groupCorners: func() (bool, bool, bool) {
								cornerVer.Get()
								return curMask&1 != 0, curMask&2 != 0, curMask&4 != 0
							},
						})
						curEd = ed
						ui.OnCleanup(func() {
							if curEd == ed {
								curEd = nil
							}
						})
						bind(k, box, ed, disabledMemo)
						syncRef(seg.Ref, ed.Element)
					})
				})
			})
		})
	})

	return root
}

// ActionInputOptions combines an editor with one real host-owned action.
// Busy disables repeated submission, not editing; held Enter key-repeats are
// ignored so one physical press submits at most once.
// OnSubmit receives current text at activation; it must own the actual request
// and subsequent outcome. Disable the field by chaining Disabled on the
// returned editor or an ancestor.
type ActionInputOptions struct {
	// Input configures the embedded single-line Input field.
	// Use Input.ReadOnly rather than chaining ReadOnly on the returned editor so Shift+Enter handling and frame chrome stay in sync.
	Input Options
	// Action sets the visible text or accessible label of the attached submit button.
	Action prop.Text
	// Icon renders an optional icon inside the attached submit button.
	Icon func() *ui.SVG
	// IconOnly renders the attached submit button as a compact square icon button inside the field frame.
	IconOnly bool
	// Busy indicates an in-flight host action, disabling repeated submissions while keeping text editable.
	Busy prop.Bool
	// Progress shows an indeterminate progress indicator on the submit button while Busy is true.
	Progress bool
	// Variant selects the visual emphasis of the attached submit button; zero defaults to button.Neutral.
	Variant buttonpkg.Variant
	// OnSubmit runs with the current draft text when Enter or the attached button activates; nil disables the action button.
	OnSubmit func(string)
}

// ActionInput routes Enter and the attached button to the same explicit action.
// It preserves the draft and never clears or submits from rendering/OnChange.
// Register only ActionInputOptions.OnSubmit for ordinary submission: chaining
// native TextInputElement.OnSubmit on the returned editor intercepts Enter and
// Shift+Enter before ActionInput's handler and is not gated by Busy, while the
// attached button still invokes ActionInputOptions.OnSubmit. OnChange and
// OnTextKey on the returned editor compose freely with ActionInput. Chaining
// ReadOnly on the returned editor affects only the native editor; pass
// ActionInputOptions.Input.ReadOnly to keep Shift+Enter and frame chrome aligned.
func ActionInput(value *ui.Signal[string], o ActionInputOptions) *ui.TextInputElement {
	hub := overlay.NewInputHub()
	var slotCtx *inputSlotCtx
	var activeKeys *overlay.PreeditTracker

	trySubmit := func(fromKey bool) bool {
		if slotCtx == nil || o.OnSubmit == nil {
			return false
		}
		if fromKey {
			if !mount.FocusedEnabled(slotCtx.editor.Element, slotCtx.Disabled) {
				return false
			}
		}
		if slotCtx.disabledNow() || readers.PeekBool(o.Busy) {
			return false
		}
		o.OnSubmit(slotCtx.value.Peek())
		return true
	}

	frame, editor := inputControl(value, o.Input, inputControlCfg{
		hub:              hub,
		needRTL:          !o.IconOnly,
		needDisabledSync: true,
		onEditor: func(ed *ui.TextInputElement, ctx *inputSlotCtx) {
			slotCtx = ctx
			keys := overlay.TrackPreedit(ed, hub)
			activeKeys = keys
			// Suppress candidate Enter and Shift+Enter while IME preedit is active,
			// even if the caller replaces OnTextKey or ObserveInput on the returned editor.
			ed.Element.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEnter && (ed.Composing() || keys.Composing(ui.TextKey{Key: k.Key, Mods: k.Mods})) {
					return true
				}
				return false
			})
		},
		after: func(ctx *inputSlotCtx) {
			btnStyle := buttonpkg.Style{
				Size:     o.Input.Size,
				Variant:  o.Variant,
				Busy:     o.Busy,
				IconOnly: o.IconOnly,
			}
			btnOpts := buttonpkg.Options{
				Style:    btnStyle,
				Icon:     o.Icon,
				Progress: o.Progress,
			}

			var actionBtn ui.Element
			if o.Action != nil {
				actionBtn = buttonpkg.Button(o.Action, btnOpts)
			} else {
				actionBtn = buttonpkg.Button("", btnOpts)
			}
			actionBtn.Disabled(func() bool { return ctx.Disabled.Get() || o.OnSubmit == nil })
			actionBtn.Style(
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				// Keep the joined edge fixed without freezing busy progress.
				s.Pressed(s.Scale(1)),
			)
			if o.IconOnly {
				side, margin := inputframe.FieldActionGeometry(o.Input.Size)
				actionBtn.Style(
					s.Width(side),
					s.Height(side),
					s.Margin(margin),
					s.Radius(func() float32 {
						return theme.NestedRadius(ctx.Tokens.Get().Radius.Control, 2)
					}),
				)
			} else {
				actionBtn.Style(
					s.Height(o.Input.Size.Height()-2),
					s.Dynamic(func() s.Attr {
						inner := theme.NestedRadius(ctx.Tokens.Get().Radius.Control, theme.BorderWidthBase)
						if ctx.rtl.Get() {
							return s.Radius(inner, 0, 0, inner)
						}
						return s.Radius(0, inner, inner, 0)
					}),
				)
			}
			actionBtn.OnKey(func(k ui.KeyEvent) bool {
				return k.Repeat && k.Key == ui.KeyEnter
			})
			mount.BindGuardedClick(actionBtn, nil, func() {
				trySubmit(false)
			})
		},
	})

	// Route Enter (and Shift+Enter while editable) that reaches the frame after
	// any caller OnTextKey on the editor declines it.
	frame.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEnter || slotCtx == nil {
			return false
		}
		ed := slotCtx.editor
		if ed == nil || !ed.Valid() || !ui.Untrack(ed.Focused) {
			return false
		}
		if ui.Untrack(ed.Composing) || (activeKeys != nil && activeKeys.Composing(ui.TextKey{Key: k.Key, Mods: k.Mods})) {
			return true
		}
		if slotCtx.ReadOnly.Peek() {
			if k.Mods != 0 {
				return false
			}
		} else if k.Mods&^ui.Shift != 0 {
			return false
		}
		if k.Repeat {
			return true
		}
		return trySubmit(true)
	})

	return editor
}

// SelectInputOptions configures the independent choice preceding an editor.
type SelectInputOptions struct {
	// Input configures the trailing single-line Input field.
	// Use Input.ReadOnly rather than chaining ReadOnly on the returned editor so the leading dropdown stays locked in sync.
	Input Options
	// SelectLabel sets the accessible label for the leading native dropdown selector.
	SelectLabel prop.Text
	// Choices returns the selectable options for the leading dropdown selector.
	Choices func() []string
}

// SelectInput keeps the selection and typed value separate; choosing an option
// never clears, replaces or submits the text. Passing a nil selected signal
// locks only the dropdown while keeping text editable. Chaining ReadOnly on
// the returned editor affects only the native editor; pass
// SelectInputOptions.Input.ReadOnly to lock the dropdown selector together.
func SelectInput(selected, value *ui.Signal[string], o SelectInputOptions) *ui.TextInputElement {
	c := ui.Current()
	nilSelected := selected == nil
	if selected == nil {
		selected = ui.NewSignal("")
	}

	const arrowWidth = 10 // Drop arrow glyph width.
	pad, _ := inputframe.FieldPadding(o.Input.Size, inputframe.Outlined)
	chrome := pad + 2*theme.SpaceInline + arrowWidth + theme.BorderWidthBase

	pending := ui.NewSignal(selected.Peek()).OwnedWrite()
	open := ui.NewSignal(false).OwnedWrite()
	var (
		slot      ui.Element
		choice    ui.Element
		panelEl   ui.Element
		sel       *ui.SelectParts[string]
		slotCtx   *inputSlotCtx
		choiceDis *ui.Memo[bool]
		escape    mount.EscapePress
	)

	_, editor := inputControl(value, o.Input, inputControlCfg{
		needDisabledSync: true,
		before: func() {
			// Take at most 45% of the space left after affixes (editor Grow 1).
			// Clip from the label side to keep the arrow at the divider.
			slot = ui.Column().Style(s.Grow(45.0/55), s.MinWidth(0), s.Align(s.End), s.Overflow(s.ClipX))
			slot.Children(func() {
				sel = ui.SelectBaseOpen(pending, open)
				choice = sel.Trigger
				escape.Trigger(choice, open.Peek)
				choice.Value(selected.Get)
				inputframe.BindTextLabel(choice, o.SelectLabel)
				choice.FocusRing(false).DimDisabled(false).Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
					s.Width(s.Fill), s.MinWidth(chrome),
					s.Height(inputframe.FieldEditorHeight(o.Input.Size, inputframe.Appearance(o.Input.Appearance))),
					s.Padding(s.Pad(0, theme.SpaceInline, 0, pad).Logical()), s.Gap(theme.SpaceInline),
					s.Background(s.Transparent),
					s.Radius(0),
					s.BorderWidth(s.Pad(0, theme.BorderWidthBase, 0, 0).Logical()),
				).Children(func() {
					ui.Text(selected).Style(s.SingleLine(true))
					arrow := ui.Box().Style(
						s.Width(arrowWidth), s.Height(arrowWidth),
						s.NoShrink(true), s.AlignSelf(s.Center),
					).AccessHidden(true)
					arrow.Draw(func(p *ui.Painter, r ui.Rect) {
						var tok *theme.Tokens
						if slotCtx != nil {
							tok = slotCtx.Tokens.Peek()
						}
						tok = paintutil.PaintTokens(tok, p.Theme())
						ink := tok.Text.Muted
						if p.Disabled() || (choiceDis != nil && choiceDis.Peek()) {
							ink = tok.Disabled.Icon
						}
						var path ui.Path
						path.MoveTo(r.X+r.W*0.1, r.Y+r.H*0.3).
							LineTo(r.X+r.W*0.5, r.Y+r.H*0.7).
							LineTo(r.X+r.W*0.9, r.Y+r.H*0.3)
						p.StrokePath(&path, 1.5, paintutil.PainterColor(p, tok, ink))
					})
				})
			})
		},
		onEditor: func(_ *ui.TextInputElement, ctx *inputSlotCtx) {
			slotCtx = ctx
			fontSize := func() float32 { return inputframe.FieldFontSize(ctx.Tokens.Get(), ctx.Size) }
			// Reserve six em for the label regardless of the selected value.
			slot.Style(s.MaxWidth(func() float32 { return chrome + 6*fontSize() }))
			choiceDis = ui.NewMemo(func() bool {
				return nilSelected || ctx.Disabled.Get() || ctx.ReadOnly.Get()
			})
			afterLoss := afterInputFocusLoss()
			readers.WatchBool(choiceDis.Get, func(dis, _ bool) {
				inPopup := open.Peek() && panelEl.Valid() && ui.Untrack(panelEl.FocusWithin)
				if dis && (ui.Untrack(choice.Focused) || inPopup) && ctx.ReadOnly.Peek() {
					if inPopup {
						sel.Close()
					}
					afterLoss(slot, func() {
						if !ctx.disabledNow() && ctx.ReadOnly.Peek() {
							ctx.editor.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
				}
				choice.Disabled(dis)
			})
			choice.Style(
				s.FontSize(fontSize),
				s.TextColor(func() s.Color {
					tok := ctx.Tokens.Get()
					if choiceDis.Get() {
						return tok.Disabled.Text
					}
					return tok.Text.Primary
				}),
				s.BorderColor(func() s.Color {
					tok := ctx.Tokens.Get()
					if choiceDis.Get() {
						return tok.Disabled.Border
					}
					return tok.Border.Control
				}),
			)

			// Keep trigger value in sync with every host publication (including
			// synchronous rejections that restore the prior value), and validate
			// every user selection against the live enabled state and current choices.
			var hostSelected string
			readers.Watch(func() bool {
				hostSelected = selected.Get()
				return false
			}, func() {
				pending.Set(hostSelected)
			})
			readers.WatchString(pending.Get, func(next, _ string) {
				cur := selected.Peek()
				if next == cur {
					return
				}
				if nilSelected || ctx.disabledNow() || ctx.ReadOnly.Peek() || o.Choices == nil || !slices.Contains(ui.Untrack(o.Choices), next) {
					pending.Set(cur)
					return
				}
				selected.Set(next)
				if actual := selected.Peek(); actual != next {
					pending.Set(actual)
				}
			})

			sel.Popup(func(panel ui.Element) {
				escape.Panel(panel)
				panelEl = panel
				ui.OnCleanup(func() {
					if panelEl == panel {
						panelEl = ui.Element{}
					}
				})
				if nilSelected || ctx.disabledNow() || ctx.ReadOnly.Peek() {
					c.Post(sel.Close)
					return
				}
				var items []string
				if o.Choices != nil {
					items = slices.Clone(ui.Untrack(o.Choices))
				}
				if len(items) == 0 {
					c.Post(sel.Close)
					return
				}
				readers.WatchBool(func() bool {
					return open.Get() && (o.Choices == nil || !slices.Equal(o.Choices(), items))
				}, func(stale, _ bool) {
					if stale {
						sel.Close()
					}
				})
				readers.WatchBool(choiceDis.Get, func(dis, _ bool) {
					if dis {
						sel.Close()
					}
				})

				panel.Style(
					s.Padding(4),
					s.MinWidth(160),
					s.MaxHeight(280),
					s.Overflow(s.Scroll),
					s.Radius(func() float32 { return ctx.Tokens.Get().Radius.Panel }),
					s.Background(func() s.Color { return ctx.Tokens.Get().Surface.OverlayOpaque }),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(func() s.Color { return ctx.Tokens.Get().Border.Floating }),
					s.Shadow(func() s.BoxShadow { return ctx.Tokens.Get().Shadow.Floating.BoxShadow() }),
				)
				for _, opt := range items {
					opt := opt
					var item ui.Element
					item = sel.Item(opt).Label(opt)
					item.Style(
						s.Direction(s.Horizontal),
						s.Align(s.Center),
						s.Gap(8),
						s.Padding(4, 8),
						s.MinHeight(24),
						s.Radius(func() float32 { return ctx.Tokens.Get().Radius.Small }),
						s.Background(func() s.Color {
							if item.Valid() && item.Focused() {
								return ctx.Tokens.Get().Selection.Surface
							}
							return s.Transparent
						}),
						s.TextColor(func() s.Color {
							tok := ctx.Tokens.Get()
							if item.Valid() && item.Focused() {
								return tok.Selection.Text
							}
							return tok.Text.Primary
						}),
					)
					item.Children(func() {
						ui.Text(func() string {
							if selected.Get() == opt {
								return "✓"
							}
							return ""
						}).Style(s.Width(12), s.NoShrink(true))
						ui.Text(opt)
					})
				}
			})
		},
	})
	return editor
}
