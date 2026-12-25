package input

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	keys  []string
	byKey map[string]*indexedSegment
}

type segmentMountKey struct {
	val        *ui.Signal[string]
	ref        *ui.Element
	size       theme.ControlSize
	appearance Appearance
	password   bool
	reveal     *ui.Signal[bool]
	maxLength  int
}

func mountKeyForSegment(seg InputSegment) segmentMountKey {
	return segmentMountKey{
		val:        seg.Value,
		ref:        seg.Ref,
		size:       seg.Options.Size,
		appearance: seg.Options.Appearance,
		password:   seg.Options.Password,
		reveal:     seg.Options.Reveal,
		maxLength:  seg.Options.MaxLength,
	}
}

func prepareSegments(items []InputSegment) *preparedSegments {
	keys := make([]string, len(items))
	byKey := make(map[string]*indexedSegment, len(items))
	counts := make(keyutil.Occurrences, len(items))
	for i, seg := range items {
		id := seg.ID
		if id == "" {
			id = "#" + strconv.Itoa(i)
		}
		k := counts.Next(id).Label("input-segment-")
		keys[i] = k
		byKey[k] = &indexedSegment{seg: seg, index: i, total: len(items)}
	}
	return &preparedSegments{keys: keys, byKey: byKey}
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

func mountInputGroup(label groupLabel, segments readers.List[InputSegment]) ui.Element {
	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Role(ui.RoleGroup)
	label.bindLabel(root)
	if segments.Live == nil {
		initList := segments.Static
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
				var edDis ui.Reader[bool]
				cell.Children(func() {
					_, ed := inputControl(seg.Value, seg.Options, inputControlCfg{
						groupCorners: func() (bool, bool, bool) {
							return idx == 0, idx == total-1, idx > 0
						},
						onEditor: func(_ *ui.TextInputElement, ctx *inputSlotCtx) {
							edDis = ctx.Disabled
						},
					})
					if seg.Disabled != nil {
						ed.Element.Disabled(seg.Disabled)
					}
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

	entries := ui.NewMemoFunc(func() *preparedSegments {
		return prepareSegments(segments.Live())
	}, nil)
	winHidden := ui.Current().WindowHidden()

	root.Children(func() {
		ui.For[string, string](func() []string { return entries.Get().keys }, func(k string) string { return k }, func(k string) {
			rowAlive := true
			ui.OnCleanup(func() { rowAlive = false })

			lastEntry := entries.Peek().byKey[k]
			entryMemo := ui.NewMemoFunc(func() *indexedSegment {
				p := entries.Get()
				if e := p.byKey[k]; e != nil {
					lastEntry = e
					return e
				}
				return &indexedSegment{seg: lastEntry.seg, index: -1, total: len(p.keys)}
			}, nil)

			rowGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
			var curRowBox ui.Element
			readers.WatchAny(func() any {
				_ = winHidden.Get()
				return mountKeyForSegment(entryMemo.Get().seg)
			}, func(_, prev any) {
				if !rowAlive || prev == nil {
					return
				}
				mount.Blur(curRowBox)
				rowGenSig.Set(rowGenSig.Peek() + 1)
			})

			cell := ui.Column().Style(s.MinWidth(0), s.Dynamic(func() s.Attr {
				w := entryMemo.Get().seg.Width
				if w > 0 {
					return s.Of(s.Width(w), s.NoShrink(true))
				}
				return s.Grow(1)
			}))
			cell.Style(s.ZIndex(func() int {
				e := entryMemo.Get()
				if e.seg.Options.Appearance != Borderless && !prop.ReadBool(e.seg.Disabled) && cell.Valid() && cell.FocusWithin() {
					return 1
				}
				return 0
			}))
			cell.Children(func() {
				ui.DynamicOn(rowGenSig.Get, func(_ uint64) {
					seg := entryMemo.Peek().seg
					box := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
					curRowBox = box
					ui.OnCleanup(func() {
						if curRowBox == box {
							curRowBox = ui.Element{}
						}
					})
					box.Children(func() {
						liveOpts := liveSegmentOptions(entryMemo, seg.Options)
						_, ed := inputControl(seg.Value, liveOpts, inputControlCfg{
							groupCorners: func() (bool, bool, bool) {
								e := entryMemo.Get()
								return e.index == 0, e.index >= 0 && e.index == e.total-1, e.index > 0
							},
						})
						ed.Element.Disabled(func() bool {
							return prop.ReadBool(entryMemo.Get().seg.Disabled)
						})
						bindSegmentRef(seg.Ref, ed)
					})
				})
			})
		})
	})

	return root
}

// ActionInputOptions combines an editor with one real host-owned action.
// Busy disables repeated submission, not editing. OnSubmit receives current text
// at activation; it must own the actual request and subsequent outcome.
// Disable the field by chaining Disabled on the returned editor or an ancestor.
type ActionInputOptions struct {
	// Input configures the embedded single-line Input field.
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
// Use ActionInputOptions.OnSubmit for submission; OnChange and OnTextKey on
// the returned editor compose freely with ActionInput.
func ActionInput(value *ui.Signal[string], o ActionInputOptions) *ui.TextInputElement {
	hub := overlay.NewInputHub()
	var slotCtx *inputSlotCtx
	var activeKeys *overlay.PreeditTracker

	submitNow := func(fromKey bool) {
		if slotCtx == nil || o.OnSubmit == nil || readers.PeekBool(o.Busy) {
			return
		}
		if fromKey {
			if !mount.FocusedEnabled(slotCtx.editor.Element, slotCtx.Disabled) {
				return
			}
		} else if slotCtx.Disabled.Peek() || readers.PeekBool(o.Busy) {
			return
		}
		o.OnSubmit(slotCtx.value.Peek())
	}

	frame, editor := inputControl(value, o.Input, inputControlCfg{
		hub: hub,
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
			mount.BindGuardedClick(actionBtn, nil, func() {
				submitNow(false)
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
		if slotCtx.Disabled.Peek() || readers.PeekBool(o.Busy) || o.OnSubmit == nil {
			return false
		}
		submitNow(true)
		return true
	})

	return editor
}

// SelectInputOptions configures the independent choice preceding an editor.
type SelectInputOptions struct {
	// Input configures the trailing single-line Input field.
	Input Options
	// SelectLabel sets the accessible label for the leading native dropdown selector.
	SelectLabel prop.Text
	// Choices returns the selectable options for the leading dropdown selector.
	Choices func() []string
}

// SelectInput keeps the selection and typed value separate; choosing an option
// never clears, replaces or submits the text. Native Select owns its popup/keys.
// Passing a nil selected signal locks only the dropdown while keeping text editable.
func SelectInput(selected, value *ui.Signal[string], o SelectInputOptions) *ui.TextInputElement {
	nilSelected := selected == nil
	if selected == nil {
		selected = ui.NewSignal("")
	}

	const arrowWidth = 10 // Native Select drop arrow.
	pad, _ := inputframe.FieldPadding(o.Input.Size, inputframe.Outlined)
	chrome := pad + 2*theme.SpaceInline + arrowWidth + theme.BorderWidthBase
	var slot, choice ui.Element
	_, editor := inputControl(value, o.Input, inputControlCfg{
		before: func() {
			// Take at most 45% of the space left after affixes (editor Grow 1).
			// Clip from the label side to keep the arrow at the divider.
			slot = ui.Column().Style(s.Grow(45.0/55), s.MinWidth(0), s.Align(s.End), s.Overflow(s.ClipX))
			slot.Children(func() {
				if o.Choices != nil {
					choice = ui.Select(selected, o.Choices)
				} else {
					choice = ui.Select(selected, ([]string)(nil))
				}
				inputframe.BindTextLabel(choice, o.SelectLabel)
				choice.FocusRing(false).DimDisabled(false).Style(
					s.Width(s.Fill), s.MinWidth(chrome),
					s.Height(inputframe.FieldEditorHeight(o.Input.Size, inputframe.Appearance(o.Input.Appearance))),
					s.Padding(s.Pad(0, theme.SpaceInline, 0, pad).Logical()), s.Gap(theme.SpaceInline),
					s.Background(s.Transparent),
					s.Radius(0),
					s.BorderWidth(s.Pad(0, theme.BorderWidthBase, 0, 0).Logical()),
				)
			})
		},
		onEditor: func(_ *ui.TextInputElement, ctx *inputSlotCtx) {
			fontSize := func() float32 { return inputframe.FieldFontSize(ctx.Tokens.Get(), ctx.Size) }
			// Reserve six em for the label regardless of the selected value.
			slot.Style(s.MaxWidth(func() float32 { return chrome + 6*fontSize() }))
			choiceDis := ui.NewMemo(func() bool {
				return nilSelected || ctx.Disabled.Get() || ctx.ReadOnly.Get()
			})
			choice.Disabled(choiceDis).Style(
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
		},
	})
	return editor
}
