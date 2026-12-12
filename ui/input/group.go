package input

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// InputSegment is one independently edited member of a compact input group.
// Width <= 0 shares remaining space. Supply stable IDs and retained value signals.
type InputSegment struct {
	ID      string
	Value   *ui.Signal[string]
	Options Options
	Width   float32
	// Ref optionally receives the segment's underlying native editor Element while mounted.
	Ref *ui.Element
}

type segmentKey struct {
	id  string
	occ int
}

// String returns the compact key shown in the automation tree.
func (k segmentKey) String() string {
	return keyutil.HashKey("input-segment-", k.id) + "-" + strconv.Itoa(k.occ)
}

type indexedSegment struct {
	seg     InputSegment
	index   int
	total   int
	version uint64
}

type preparedSegments struct {
	keys    []segmentKey
	byKey   map[segmentKey]indexedSegment
	version uint64
}

func prepareSegments(items []InputSegment, version uint64) preparedSegments {
	keys := make([]segmentKey, len(items))
	byKey := make(map[segmentKey]indexedSegment, len(items))
	counts := make(map[string]int, len(items))
	for i, seg := range items {
		id := seg.ID
		if id == "" {
			id = "#" + strconv.Itoa(i)
		}
		occ := counts[id]
		counts[id] = occ + 1
		k := segmentKey{id: id, occ: occ}
		keys[i] = k
		byKey[k] = indexedSegment{seg: seg, index: i, total: len(items), version: version}
	}
	return preparedSegments{keys: keys, byKey: byKey, version: version}
}

func liveSegmentOptions(entryMemo *ui.Memo[indexedSegment], withValueFunc bool) Options {
	opts := Options{
		LabelFunc: func() string {
			o := entryMemo.Get().seg.Options
			if o.LabelFunc != nil {
				return o.LabelFunc()
			}
			return o.Label
		},
		PlaceholderFunc: func() string {
			o := entryMemo.Get().seg.Options
			if o.PlaceholderFunc != nil {
				return o.PlaceholderFunc()
			}
			return o.Placeholder
		},
		PrefixFunc: func() string {
			o := entryMemo.Get().seg.Options
			if o.PrefixFunc != nil {
				return o.PrefixFunc()
			}
			return o.Prefix
		},
		SuffixFunc: func() string {
			o := entryMemo.Get().seg.Options
			if o.SuffixFunc != nil {
				return o.SuffixFunc()
			}
			return o.Suffix
		},
		IconFunc: func() *ui.SVG {
			o := entryMemo.Get().seg.Options
			if o.IconFunc != nil {
				return o.IconFunc()
			}
			return o.Icon
		},
		EndIconFunc: func() *ui.SVG {
			o := entryMemo.Get().seg.Options
			if o.EndIconFunc != nil {
				return o.EndIconFunc()
			}
			return o.EndIcon
		},
		SizeFunc: func() theme.ControlSize {
			o := entryMemo.Get().seg.Options
			if o.SizeFunc != nil {
				return o.SizeFunc()
			}
			return o.Size
		},
		AppearanceFunc: func() Appearance {
			o := entryMemo.Get().seg.Options
			if o.AppearanceFunc != nil {
				return o.AppearanceFunc()
			}
			return o.Appearance
		},
		BorderColorFunc: func() s.Color {
			o := entryMemo.Get().seg.Options
			if o.BorderColorFunc != nil {
				return o.BorderColorFunc()
			}
			return o.BorderColor
		},
		DisabledFunc: func() bool {
			o := entryMemo.Get().seg.Options
			if o.DisabledFunc != nil {
				return o.DisabledFunc()
			}
			return o.Disabled
		},
		ReadOnlyFunc: func() bool {
			o := entryMemo.Get().seg.Options
			if o.ReadOnlyFunc != nil {
				return o.ReadOnlyFunc()
			}
			return o.ReadOnly
		},
		InvalidFunc: func() bool {
			o := entryMemo.Get().seg.Options
			if o.InvalidFunc != nil {
				return o.InvalidFunc()
			}
			return o.Invalid
		},
		PasswordFunc: func() bool {
			o := entryMemo.Get().seg.Options
			if o.PasswordFunc != nil {
				return o.PasswordFunc()
			}
			return o.Password
		},
		RevealFunc: func() *ui.Signal[bool] {
			o := entryMemo.Get().seg.Options
			if o.RevealFunc != nil {
				return o.RevealFunc()
			}
			return o.Reveal
		},
		MaxLengthFunc: func() int {
			o := entryMemo.Get().seg.Options
			if o.MaxLengthFunc != nil {
				return o.MaxLengthFunc()
			}
			return o.MaxLength
		},
	}
	if withValueFunc {
		opts.ValueFunc = func() *ui.Signal[string] {
			e := entryMemo.Get()
			if e.seg.Options.ValueFunc != nil {
				return e.seg.Options.ValueFunc()
			}
			return e.seg.Value
		}
	}
	return opts
}

// InputGroup joins fields without mixing their values, labels or editing state.
// This is for independent fields (area code/phone), not OTP or segmented choice.
// Reordering segments by stable ID preserves native focus and independent undo.
func InputGroup[S ui.StringValue, V ui.ListValue[InputSegment]](label S, segments V) ui.Element {
	readLabel, labelDyn, initLabel := readers.MemoString(label)
	readList, listDyn, initList := readers.LiveList[InputSegment](segments)

	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Role(ui.RoleGroup)
	if labelDyn {
		root.Label(readLabel)
	} else if initLabel != "" {
		root.Label(initLabel)
	}

	if !listDyn {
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
				cell.Children(func() {
					_, ed := inputControl(seg.Value, seg.Options, inputControlCfg{
						groupCorners: func() (bool, bool, bool) {
							return idx == 0, idx == total-1, idx > 0
						},
					})
					if seg.Ref != nil && ed != nil {
						*seg.Ref = ed.Element
						ref := seg.Ref
						el := ed.Element
						ui.OnCleanup(func() {
							if *ref == el {
								*ref = ui.Element{}
							}
						})
					}
				})
			}
		})
		return root
	}

	var prepVer uint64
	prepMemo := ui.NewMemoFunc(func() preparedSegments {
		prepVer++
		return prepareSegments(readList(), prepVer)
	}, func(a, b preparedSegments) bool { return a.version == b.version })
	keysMemo := ui.NewMemoFunc(func() []segmentKey {
		return prepMemo.Get().keys
	}, slices.Equal)

	type segLayout struct {
		index int
		total int
		width float32
	}
	type segOwnerState struct {
		val        *ui.Signal[string]
		ref        *ui.Element
		hasValFunc bool
	}
	winHidden := ui.Current().WindowHidden()

	root.Children(func() {
		ui.For(keysMemo, func(k segmentKey) segmentKey { return k }, func(k segmentKey) {
			rowAlive := true
			ui.OnCleanup(func() { rowAlive = false })

			lastEntry := prepMemo.Peek().byKey[k]
			entryMemo := ui.NewMemoFunc(func() indexedSegment {
				p := prepMemo.Get()
				if e, ok := p.byKey[k]; ok {
					lastEntry = e
					return e
				}
				return indexedSegment{seg: lastEntry.seg, index: -1, total: len(p.keys), version: p.version}
			}, func(a, b indexedSegment) bool {
				return a.version == b.version
			})
			layoutMemo := ui.NewMemo(func() segLayout {
				e := entryMemo.Get()
				return segLayout{index: e.index, total: e.total, width: e.seg.Width}
			})

			curOwner := segOwnerState{
				val:        lastEntry.seg.Value,
				ref:        lastEntry.seg.Ref,
				hasValFunc: lastEntry.seg.Options.ValueFunc != nil,
			}
			rowGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
			var curRowBox ui.Element
			readers.WatchSnapshot(func() segOwnerState {
				_ = winHidden.Get()
				e := entryMemo.Get()
				return segOwnerState{
					val:        e.seg.Value,
					ref:        e.seg.Ref,
					hasValFunc: e.seg.Options.ValueFunc != nil,
				}
			}, func(next, _ segOwnerState) {
				if !rowAlive || next == curOwner {
					return
				}
				curOwner = next
				evictFocusBeforeSwap(curRowBox)
				rowGenSig.Set(rowGenSig.Peek() + 1)
			})

			cell := ui.Column().Style(s.MinWidth(0), s.Dynamic(func() s.Attr {
				w := layoutMemo.Get().width
				if w > 0 {
					return s.Of(s.Width(w), s.NoShrink(true))
				}
				return s.Grow(1)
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
						liveOpts := liveSegmentOptions(entryMemo, seg.Options.ValueFunc != nil)
						_, ed := inputControl(seg.Value, liveOpts, inputControlCfg{
							groupCorners: func() (bool, bool, bool) {
								e := layoutMemo.Get()
								return e.index == 0, e.index >= 0 && e.index == e.total-1, e.index > 0
							},
						})
						if seg.Ref != nil && ed != nil {
							*seg.Ref = ed.Element
							ref := seg.Ref
							el := ed.Element
							ui.OnCleanup(func() {
								if *ref == el {
									*ref = ui.Element{}
								}
							})
						}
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
// Optional *Func fields override their static counterparts reactively when non-nil.
type ActionInputOptions struct {
	Input        Options
	Action       string
	ActionFunc   func() string
	Icon         *ui.SVG
	IconFunc     func() *ui.SVG
	IconOnly     bool
	IconOnlyFunc func() bool
	Busy         bool
	BusyFunc     func() bool
	Progress     bool
	Variant      buttonpkg.Variant
	VariantFunc  func() buttonpkg.Variant
	OnSubmit     func(string)
	// OnSubmitFunc optionally overrides OnSubmit reactively (returning nil disables submission).
	OnSubmitFunc func() func(string)
}

// ActionInput routes Enter and the attached button to the same explicit action.
// It preserves the draft and never clears or submits from rendering/OnChange.
// Use ActionInputOptions.OnSubmit (or OnSubmitFunc) for submission; OnChange
// and OnTextKey on the returned editor compose freely with ActionInput.
func ActionInput(value *ui.Signal[string], o ActionInputOptions) *ui.TextInputElement {
	readAction, actionDyn := readers.Option(o.Action, o.ActionFunc)
	readIcon, iconDyn := readers.Option(o.Icon, o.IconFunc)
	readIconOnly, iconOnlyDyn := readers.Option(o.IconOnly, o.IconOnlyFunc)
	readBusy, busyDyn := readers.Option(o.Busy, o.BusyFunc)
	var readVariant func() buttonpkg.Variant
	if o.VariantFunc != nil {
		m := ui.NewMemo(o.VariantFunc)
		readVariant = m.Get
	} else {
		readVariant = func() buttonpkg.Variant { return o.Variant }
	}
	var readOnSubmit func() func(string)
	if o.OnSubmitFunc != nil {
		// Functions are not comparable, so read directly (callers read a signal inside).
		readOnSubmit = o.OnSubmitFunc
	} else {
		readOnSubmit = func() func(string) { return o.OnSubmit }
	}

	hub := overlay.NewInputHub()
	var ctxRef *inputSlotCtx
	var activeKeys *overlay.PreeditTracker

	submitNow := func(expectedGen uint64, fromKey bool) {
		if ctxRef == nil {
			return
		}
		if expectedGen != 0 && ctxRef.ownerGen.Peek() != expectedGen {
			return
		}
		if ctxRef.disabled.Peek() || ctxRef.probe.Peek() || ui.Untrack(readBusy) {
			return
		}
		if fromKey {
			ed := ctxRef.editorRef()
			if ed == nil || !mount.FocusedEnabled(ed.Element, ctxRef.probe) {
				return
			}
		} else {
			ui.Flush()
			if ctxRef.disabled.Peek() || ctxRef.probe.Peek() || ui.Untrack(readBusy) {
				return
			}
		}
		fn := ui.Untrack(readOnSubmit)
		if fn == nil {
			return
		}
		sig := ui.Untrack(ctxRef.readValue)
		if sig == nil {
			return
		}
		fn(sig.Peek())
	}

	frame, editor := inputControl(value, o.Input, inputControlCfg{
		hub: hub,
		before: func(ctx *inputSlotCtx) {
			ctxRef = ctx
		},
		onEditor: func(ed *ui.TextInputElement) {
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
			ctxRef = ctx
			btnDisabled := ui.NewMemo(func() bool {
				return ctx.ownDisabled() || readOnSubmit() == nil
			})
			renderActionBtn := func(only bool) {
				style := buttonpkg.Style{
					Size:         ui.Untrack(ctx.size),
					Variant:      o.Variant,
					VariantFunc:  o.VariantFunc,
					Busy:         o.Busy,
					BusyFunc:     o.BusyFunc,
					DisabledFunc: btnDisabled.Get,
					IconOnly:     only,
				}
				if busyDyn {
					style.Busy = false
					style.BusyFunc = readBusy
				}
				if o.VariantFunc != nil {
					style.VariantFunc = readVariant
				}

				btnOpts := buttonpkg.Options{
					Style:    style,
					Progress: o.Progress,
				}
				if iconDyn {
					btnOpts.IconFunc = readIcon
				} else {
					btnOpts.Icon = o.Icon
				}

				var actionBtn ui.Element
				if actionDyn {
					actionBtn = buttonpkg.Button(readAction, btnOpts)
				} else {
					actionBtn = buttonpkg.Button(o.Action, btnOpts)
				}
				actionBtn.Style(
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					// Keep the joined edge fixed without freezing busy progress.
					s.Pressed(s.Scale(1)),
					s.Dynamic(func() s.Attr {
						tok := ctx.tokens.Get()
						sz := ctx.size()
						ctrlRadius := tok.Radius.Control
						inner := theme.NestedRadius(ctrlRadius, theme.BorderWidthBase)
						if only {
							side := max(float32(16), sz.Height()-8)
							margin := float32(3)
							if sz.Height() < theme.ControlHeightSmall {
								side = max(float32(16), sz.Height()-4)
								margin = 1
							}
							return s.Of(
								s.Width(side),
								s.Height(side),
								s.Margin(margin),
								s.Radius(theme.NestedRadius(ctrlRadius, 2)),
							)
						}
						radAttr := s.Radius(0, inner, inner, 0)
						if ctx.rtl.Get() {
							radAttr = s.Radius(inner, 0, 0, inner)
						}
						return s.Of(
							s.Height(sz.Height()-2),
							radAttr,
						)
					}),
				)

				guard := attachPressReleaseGuard(actionBtn, ctx.ownerGen.Peek, ctx.probe, func() bool {
					return ui.Untrack(ctx.ownDisabled) || ctx.probe.Peek() || ui.Untrack(readBusy) || ui.Untrack(readOnSubmit) == nil
				})
				ui.Watch(ctx.ownerGen.Get, func(_, _ uint64) {
					guard.Invalidate()
				})
				actionBtn.OnClick(func() {
					if !guard.AllowClick() {
						return
					}
					submitNow(ctx.ownerGen.Peek(), false)
				})
			}

			if iconOnlyDyn {
				ui.DynamicOn(readIconOnly, renderActionBtn)
			} else {
				renderActionBtn(o.IconOnly)
			}
		},
	})

	// Route Enter (and Shift+Enter while editable) that reaches the frame after
	// any caller OnTextKey on the editor declines it.
	frame.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEnter || ctxRef == nil {
			return false
		}
		ed := ctxRef.editorRef()
		if ed == nil || !ed.Valid() || !ui.Untrack(ed.Focused) {
			return false
		}
		if ui.Untrack(ed.Composing) || (activeKeys != nil && activeKeys.Composing(ui.TextKey{Key: k.Key, Mods: k.Mods})) {
			return true
		}
		if ctxRef.readOnly.Peek() {
			if k.Mods != 0 {
				return false
			}
		} else if k.Mods&^ui.Shift != 0 {
			return false
		}
		if ctxRef.disabled.Peek() || ui.Untrack(readBusy) || ui.Untrack(readOnSubmit) == nil {
			return false
		}
		submitNow(ctxRef.ownerGen.Peek(), true)
		return true
	})

	return editor
}

// SelectInputOptions configures the independent choice preceding an editor.
// Optional *Func fields override their static counterparts reactively when non-nil.
type SelectInputOptions struct {
	Input           Options
	SelectLabel     string
	SelectLabelFunc func() string
}

// SelectInput keeps the selection and typed value separate; choosing an option
// never clears, replaces or submits the text. Native Select owns its popup/keys.
func SelectInput[V ui.ListValue[string]](selected *ui.Signal[string], choices V, value *ui.Signal[string], o SelectInputOptions) *ui.TextInputElement {
	readSelectLabel, selectLabelDyn := readers.Option(o.SelectLabel, o.SelectLabelFunc)
	readChoices, choicesDyn, initChoices := readers.LiveList[string](choices)

	nilSelected := selected == nil
	if selected == nil {
		selected = ui.NewSignal("")
	}

	_, editor := inputControl(value, o.Input, inputControlCfg{
		before: func(ctx *inputSlotCtx) {
			var choice ui.Element
			if choicesDyn {
				choice = ui.Select(selected, readChoices)
			} else {
				choice = ui.Select(selected, initChoices)
			}
			if selectLabelDyn {
				choice.Label(readSelectLabel)
			} else if o.SelectLabel != "" {
				choice.Label(o.SelectLabel)
			}
			choiceDis := ui.NewMemo(func() bool {
				return nilSelected || ctx.ownDisabled() || ctx.readOnly.Get()
			})
			choice.FocusRing(false).Disabled(choiceDis).DimDisabled(false).Style(
				s.Width(104),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Background(s.Transparent),
				s.Radius(0),
				s.BorderWidth(s.Pad(0, theme.BorderWidthBase, 0, 0).Logical()),
				s.Dynamic(func() s.Attr {
					tok := ctx.tokens.Get()
					sz := ctx.size()
					dis := choiceDis.Get()
					ink, edge := tok.Text.Primary, tok.Border.Control
					if dis {
						ink, edge = tok.Disabled.Text, tok.Disabled.Border
					}
					return s.Of(
						s.Height(sz.Height()-2),
						s.TextColor(ink),
						s.BorderColor(edge),
						s.Disabled(
							s.TextColor(tok.Disabled.Text),
							s.BorderColor(tok.Disabled.Border),
						),
					)
				}),
			)
		},
	})
	return editor
}
