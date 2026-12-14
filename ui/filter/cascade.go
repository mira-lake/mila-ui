package filter

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

// mountCascadingPopup delegates hover, pointer ownership, menu dismissal, and
// submenu keyboard navigation to native MenuBase while keeping fields and
// values reactively synchronized with live host sources.
func mountCascadingPopup(env *filterEnv, m *ui.MenuParts) {
	c := env.c
	winSize := c.Size()

	stylePanel := func(panel ui.Element, width float32, submenu bool) {
		surface.StylePopover(panel).
			FocusRing(false).
			Disabled(func() bool { return env.isDisabled() })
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
		panel.Label(func() string { return env.label(env.labels.Add, "filterAddCondition") })

		facetMenuHeader(env.tokens, func() string { return env.label(env.labels.Add, "filterAddCondition") })

		fieldIDs := func() []string {
			_ = env.dataVer.Get()
			if len(env.fieldsSnap) == 0 {
				return nil
			}
			out := make([]string, len(env.fieldsSnap))
			for i := range env.fieldsSnap {
				out[i] = env.fieldsSnap[i].ID
			}
			return out
		}

		ui.For(fieldIDs, func(fieldID string) string {
			return "field:" + fieldID
		}, func(fieldID string) {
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
				var (
					initRow    bool
					curLabel   string
					curHint    string
					curIcon    *ui.SVG
					curDis     bool
					rowContent uint64
				)
				mount.KeyedUint64(func() uint64 {
					l, h, ic, d, _ := readFieldInfo()
					if !initRow || l != curLabel || h != curHint || ic != curIcon || d != curDis {
						initRow = true
						curLabel, curHint, curIcon, curDis = l, h, ic, d
						rowContent++
					}
					return rowContent
				}, func(_ uint64) {
					facetRowChildren(env.tokens, env.rtl, curLabel, curHint, curIcon, true, false, curDis)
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

				optionIDs := readers.MemoFunc(func() []string {
					_ = env.dataVer.Get()
					fc := fieldCatalog(env.fieldsSnap)
					fi := filtercore.FindFieldIndex(&fc, fieldID)
					if fi < 0 || len(env.fieldsSnap[fi].Options) == 0 {
						return nil
					}
					opts := env.fieldsSnap[fi].Options
					out := make([]string, len(opts))
					for i := range opts {
						out[i] = opts[i].ID
					}
					return out
				}, slices.Equal)

				ui.Show(func() bool { return len(optionIDs.Get()) == 0 }, func() {
					ui.Text(func() string {
						return i18n.TextFor(env.locale(), "filterNoValues", nil)
					}).Style(
						s.Padding(8),
						paintutil.LabelSize(env.tokens),
						paintutil.MutedText(env.tokens),
					)
				})

				ui.For(optionIDs.Get, func(optionID string) string {
					return "choice:" + fieldID + ":" + optionID
				}, func(optionID string) {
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
						var (
							initLeaf  bool
							curLabel  string
							curHint   string
							curIcon   *ui.SVG
							curSel    bool
							curDis    bool
							leafState uint64
						)
						mount.KeyedUint64(func() uint64 {
							r, ic, _ := readOpt()
							if !initLeaf || r.Label != curLabel || r.Hint != curHint || ic != curIcon || r.Selected != curSel || r.Disabled != curDis {
								initLeaf = true
								curLabel, curHint, curIcon, curSel, curDis = r.Label, r.Hint, ic, r.Selected, r.Disabled
								leafState++
							}
							return leafState
						}, func(_ uint64) {
							facetRowChildren(env.tokens, env.rtl, curLabel, curHint, curIcon, false, curSel, curDis)
						})
					})

					leafBlocked := mount.GuardTargetRelease(leaf, nil, func() func() bool { return env.captureConditions() })
					leaf.OnClick(func() {
						if leafBlocked() || !env.addSlot.Peek().Valid() || env.isDisabledNow() || ui.Untrack(env.readHidden) || !env.canChange() {
							return
						}
						env.chooseValueByID(fieldID, optionID, env.menuOpenStamp)
					})
				})
			}, subPlace)
		})
	}, parentPlace)
}
