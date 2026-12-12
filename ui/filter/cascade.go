package filter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// cascadeSubmenuInset bridges the parent popover's inner padding and border.
	cascadeSubmenuInset = filterPopoverPad + theme.BorderWidthBase
	// cascadeSubmenuLeadGap separates the child popover from the parent card.
	cascadeSubmenuLeadGap = cascadeSubmenuInset + theme.SpaceMicro
)

var cascadeEnterTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut},
	Opacity:   true,
	Pose:      true,
	Flip:      true,
}

type cascadeFieldItem struct {
	id string
}

type cascadeOptionItem struct {
	id string
}

// mountCascadingPopup delegates hover, pointer ownership, menu dismissal, and
// submenu keyboard navigation to native MenuBase while keeping fields and
// values reactively synchronized with live host sources.
func mountCascadingPopup(env *filterEnv, m *ui.MenuParts) {
	c := env.c
	winSize := c.Size()

	stylePanel := func(panel ui.Element, width float32, submenu bool) {
		surface.StylePopover(panel).
			FocusRing(false).
			Disabled(env.isDisabled)
		panel.Style(s.Dynamic(func() s.Attr {
			tok := env.tokens.Get()
			sz := winSize.Get()
			attrs := []s.Attr{
				s.Width(width),
				s.MaxHeight(min(float32(320), max(0, sz.Height*.55))),
				s.Padding(filterPopoverPad),
				s.Gap(2),
				s.Radius(tok.Radius.Panel),
				s.Overflow(s.Clip),
			}
			if submenu {
				attrs = append(attrs, s.Pose(s.Transform{Y: -cascadeSubmenuInset}))
			}
			if !env.reduced.Get() {
				attrs = append(attrs,
					ui.Animate(cascadeEnterTransition),
					s.Enter(s.Opacity(0), s.Scale(0.98)),
				)
			}
			return s.Of(attrs...)
		}))
	}

	parentAlign := s.End
	if ui.Untrack(env.readNarrow) {
		parentAlign = s.Start
	}
	parentPlace := ui.Placement{
		Side:       ui.SideBottom,
		Align:      parentAlign,
		Offset:     4,
		EdgeMargin: 12,
	}

	m.Popup(func(panel ui.Element) {
		stylePanel(panel, 248, false)
		panel.Label(func() string { return env.resolvedLabels().Add })

		facetMenuHeader(env.tokens, func() string { return env.resolvedLabels().Add })

		fieldItemsMemo := ui.NewMemoFunc(func() []cascadeFieldItem {
			_ = env.dataVer.Get()
			if len(env.fieldsSnap) == 0 {
				return nil
			}
			out := make([]cascadeFieldItem, len(env.fieldsSnap))
			for i := range env.fieldsSnap {
				out[i] = cascadeFieldItem{id: env.fieldsSnap[i].ID}
			}
			return out
		}, func(a, b []cascadeFieldItem) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i] != b[i] {
					return false
				}
			}
			return true
		})

		ui.For(fieldItemsMemo, func(it cascadeFieldItem) string {
			return "field:" + it.id
		}, func(it cascadeFieldItem) {
			fieldID := it.id
			// Registered before Submenu so LIFO cleanup runs AFTER both the
			// submenu popup and trigger node are removed, restoring keyboard
			// focus to the still-open parent menu panel.
			ui.OnCleanup(func() {
				if panel.Valid() && env.alive && env.openSig.Peek() && !ui.Untrack(panel.FocusWithin) {
					panel.Focus()
				}
			})
			sub := m.Submenu()

			readFieldInfo := func() (label, hint string, icon *ui.SVG, disabled bool, fieldIdx int) {
				_ = env.dataVer.Get()
				fc := fieldCatalog(env.fieldsSnap)
				cc := conditionCatalog(env.condsSnap)
				fieldIdx = filtercore.FindFieldIndex(&fc, fieldID)
				if fieldIdx < 0 {
					return fieldID, "", nil, true, -1
				}
				f := &env.fieldsSnap[fieldIdx]
				loc := env.locale()
				var scratch filtercore.Scratch
				hintInfo := filtercore.ComputeFieldHint(&fc, fieldIdx, &cc, localizedIssue(loc, filtercore.IssueUnavailableValue), &scratch)
				return f.Label, fieldHintText(loc, hintInfo), f.Icon, env.isDisabled() || hintInfo.Disabled, fieldIdx
			}

			itemDisabledMemo := ui.NewMemo(func() bool {
				_, _, _, dis, _ := readFieldInfo()
				return dis
			})

			sub.Trigger.
				Disabled(itemDisabledMemo.Get).
				Label(func() string {
					lbl, _, _, _, _ := readFieldInfo()
					return lbl
				}).
				Description(fieldID).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Height(filterRowHeight),
					s.Padding(0, 8),
					s.Gap(8),
					s.Align(s.Center),
				)

			styleFilterRow(sub.Trigger, env.tokens, readers.False, nil, itemDisabledMemo.Get, true)

			sub.Trigger.Children(func() {
				type rowSnap struct {
					label    string
					hint     string
					icon     *ui.SVG
					disabled bool
				}
				mount.Keyed(func() rowSnap {
					l, h, ic, d, _ := readFieldInfo()
					return rowSnap{label: l, hint: h, icon: ic, disabled: d}
				}, func(rs rowSnap) {
					facetRowChildren(env.tokens, env.rtl, rs.label, rs.hint, rs.icon, true, false, rs.disabled)
				})
			})

			subSide := ui.SideRight
			if env.rtl.Peek() {
				subSide = ui.SideLeft
			}
			subPlace := ui.Placement{
				Side:       subSide,
				Align:      s.Start,
				Offset:     cascadeSubmenuLeadGap,
				EdgeMargin: 12,
			}

			sub.Popup(func(child ui.Element) {
				stylePanel(child, 220, true)
				child.Label(func() string {
					lbl, _, _, _, _ := readFieldInfo()
					return lbl
				})

				optItemsMemo := ui.NewMemoFunc(func() []cascadeOptionItem {
					_ = env.dataVer.Get()
					fc := fieldCatalog(env.fieldsSnap)
					fi := filtercore.FindFieldIndex(&fc, fieldID)
					if fi < 0 || len(env.fieldsSnap[fi].Options) == 0 {
						return nil
					}
					opts := env.fieldsSnap[fi].Options
					out := make([]cascadeOptionItem, len(opts))
					for i := range opts {
						out[i] = cascadeOptionItem{id: opts[i].ID}
					}
					return out
				}, func(a, b []cascadeOptionItem) bool {
					if len(a) != len(b) {
						return false
					}
					for i := range a {
						if a[i] != b[i] {
							return false
						}
					}
					return true
				})

				ui.Show(func() bool { return len(optItemsMemo.Get()) == 0 }, func() {
					ui.Text(func() string {
						return i18n.TextFor(env.locale(), "filterNoValues", nil)
					}).Style(
						s.Padding(8),
						s.Dynamic(func() s.Attr {
							tok := env.tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
						}),
					)
				})

				ui.For(optItemsMemo, func(opt cascadeOptionItem) string {
					return "choice:" + fieldID + ":" + opt.id
				}, func(opt cascadeOptionItem) {
					optionID := opt.id

					readOpt := func() (filtercore.Row, *ui.SVG, bool) {
						_ = env.dataVer.Get()
						fc := fieldCatalog(env.fieldsSnap)
						cc := conditionCatalog(env.condsSnap)
						fi := filtercore.FindFieldIndex(&fc, fieldID)
						if fi < 0 {
							return filtercore.Row{ID: optionID, Disabled: true}, nil, false
						}
						f := &env.fieldsSnap[fi]
						oi := -1
						for i := range f.Options {
							if f.Options[i].ID == optionID {
								oi = i
								break
							}
						}
						if oi < 0 {
							return filtercore.Row{ID: optionID, Disabled: true}, nil, false
						}
						loc := env.locale()
						var scratch filtercore.Scratch
						hintInfo := filtercore.ComputeFieldHint(&fc, fi, &cc, localizedIssue(loc, filtercore.IssueUnavailableValue), &scratch)
						current, _ := filtercore.FieldCondition(&cc, fieldID)
						row := filtercore.BuildValueRow(fc.OptionAt(fi, oi), oi, current, env.isDisabled() || hintInfo.Disabled || !env.canChange())
						return row, f.Options[oi].Icon, true
					}

					optDisabled := ui.NewMemo(func() bool {
						r, _, ok := readOpt()
						return !ok || r.Disabled
					})
					optSelected := ui.NewMemo(func() bool {
						r, _, ok := readOpt()
						return ok && r.Selected
					})

					leaf := sub.Item().
						Role(ui.RoleMenuItemRadio).
						Checked(optSelected.Get).
						Disabled(optDisabled.Get).
						Label(func() string {
							r, _, _ := readOpt()
							return r.Label
						}).
						Description(optionID).
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Height(filterRowHeight),
							s.Padding(0, 8),
							s.Gap(8),
							s.Align(s.Center),
						)

					styleFilterRow(leaf, env.tokens, optSelected.Get, nil, optDisabled.Get, true)

					leaf.Children(func() {
						type leafSnap struct {
							label    string
							hint     string
							icon     *ui.SVG
							selected bool
							disabled bool
						}
						mount.Keyed(func() leafSnap {
							r, ic, _ := readOpt()
							return leafSnap{
								label:    r.Label,
								hint:     r.Hint,
								icon:     ic,
								selected: r.Selected,
								disabled: r.Disabled,
							}
						}, func(ls leafSnap) {
							facetRowChildren(env.tokens, env.rtl, ls.label, ls.hint, ls.icon, false, ls.selected, ls.disabled)
						})
					})

					leafBlocked := attachSelfReleaseGuard(leaf, env.probe)
					leafAlive := true
					ui.OnCleanup(func() { leafAlive = false })
					var pressStamp sourceStamp
					var pressConds []Condition
					var pressByPointer bool
					var clearSeq uint64
					leaf.OnPointer(func(ev ui.PointerEvent) {
						switch ev.Kind {
						case ui.PointerPress:
							clearSeq++
							if ev.Button == 0 {
								pressByPointer = true
								pressStamp = env.captureSource()
								pressConds = cloneConditions(ui.Untrack(env.readConditions))
							} else {
								pressByPointer = false
							}
						case ui.PointerRelease:
							if ev.Button != 0 {
								pressByPointer = false
								return
							}
							clearSeq++
							seq := clearSeq
							env.c.Post(func() {
								if leafAlive && clearSeq == seq {
									pressByPointer = false
								}
							})
						case ui.PointerCancel:
							clearSeq++
							pressByPointer = false
						}
					})
					leaf.OnKey(func(ui.KeyEvent) bool {
						clearSeq++
						pressByPointer = false
						return false
					})
					leaf.OnClick(func() {
						byPtr := pressByPointer
						stamp := pressStamp
						wantConds := pressConds
						pressByPointer = false
						clearSeq++
						addEl := env.addSlot.Peek()
						if leafBlocked() || !addEl.Valid() || env.isDisabledNow() || ui.Untrack(env.readHidden) || !ui.Untrack(env.canChange) {
							return
						}
						if byPtr {
							if !env.sourceMatches(stamp) || !conditionsEqual(ui.Untrack(env.readConditions), wantConds) {
								return
							}
						} else {
							stamp = env.captureSource()
							if !env.sourceMatches(env.menuOpenStamp) {
								return
							}
						}
						env.chooseValueByID(fieldID, optionID, stamp)
					})
				})
			}, subPlace)
		})
	}, parentPlace)
}
