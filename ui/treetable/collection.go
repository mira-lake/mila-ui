package treetable

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCollectionSearchWidth float32 = 240
)

// CollectionOptions configures a full-height hierarchical directory page built
// around TreeTable: a centered header with title, optional clearable search
// box, optional on-demand batch-selection toggle, bounded empty/no-match state,
// and a floating selectionbar.Bar for bulk actions whenever CheckedLeafCount() > 0.
type CollectionOptions struct {
	// Title is the primary page heading at the top-left of the collection.
	Title prop.Text
	// Subtitle optionally renders subdued secondary context beside Title.
	Subtitle prop.Text
	// MaxWidth optionally caps the inner content measure in DIPs. Values <= 0
	// expand cleanly across the available workspace width with balanced side padding.
	MaxWidth float32
	// Boxed retains the outer bordered card frame around TreeTable. By default
	// CollectionView renders a borderless full-canvas directory table with no
	// vertical sort-column tint stripe.
	Boxed bool

	// Query optionally mounts a clearable SearchInput in the header.
	Query *ui.Signal[string]
	// SearchPlaceholder sets the placeholder text for the optional SearchInput.
	SearchPlaceholder prop.Text
	// SearchLabel sets the accessible label for the optional SearchInput.
	SearchLabel prop.Text
	// SearchWidth sets the width in DIPs of the optional SearchInput.
	SearchWidth float32
	// OnSearchClear runs when the SearchInput clear action triggers.
	OnSearchClear func()

	// BatchMode optionally mounts a quiet "Batch manage" / "Done" header toggle
	// that turns TreeTable.Options.Selectable on demand and clears selections
	// automatically when leaving batch mode.
	BatchMode *ui.Signal[bool]
	// BatchEnterLabel overrides the localized label when entering batch mode.
	BatchEnterLabel prop.Text
	// BatchExitLabel overrides the localized label when exiting batch mode.
	BatchExitLabel prop.Text
	// BatchDisabled disables entering batch mode (for example when empty).
	BatchDisabled prop.Bool

	// HeaderActions optionally renders extra trailing actions in the header.
	HeaderActions func()

	// Tree forwards core TreeTable options. Selectable is combined with
	// BatchMode when BatchMode is non-nil.
	Tree Options

	// TotalLeaves optionally supplies a live total leaf count to reserve
	// horizontal count width on the floating selectionbar.Bar.
	TotalLeaves prop.Int
	// BulkNoun names the singular counted leaf item in the selection bar.
	BulkNoun prop.Text
	// BulkNounPlural names the plural counted leaf items in the selection bar.
	BulkNounPlural prop.Text
	// BulkActions defines the bulk actions rendered in the floating
	// selectionbar.Bar while CheckedLeafCount() > 0.
	BulkActions func() []selectionbar.Action

	// Empty switches the table body to a centered empty/no-match state.
	Empty prop.Bool
	// EmptyIcon supplies an optional icon for the centered empty state.
	EmptyIcon func() *ui.SVG
	// EmptyTitle sets the heading text for the centered empty state.
	EmptyTitle prop.Text
	// EmptyDetail sets the supporting copy for the centered empty state.
	EmptyDetail prop.Text
	// EmptyActionLabel sets the optional CTA button text in the empty state.
	EmptyActionLabel prop.Text
	// OnEmptyAction runs when the empty-state CTA button is activated.
	OnEmptyAction func()
}

// CollectionView composes a full-height hierarchical management view strictly
// from mila-ui primitives (input.SearchInput, button.Button, TreeTable, and
// floating selectionbar.Bar). Passing a nil state keeps the collection chrome
// and renders the empty state in place of the tree. Passing a closed state
// returns an empty element.
func CollectionView[V ui.ListValue[ui.TableColumn]](st *State, columns V, cell func(id string, col int), o CollectionOptions) ui.Element {
	if st != nil && st.tree.Closed() {
		return ui.Element{}
	}
	cols := treeColumns(readers.SplitList[ui.TableColumn](columns))
	return mountCollectionView(st, cols, cell, o)
}

func mountCollectionView(
	st *State,
	cols *columnSource,
	cell func(id string, col int),
	o CollectionOptions,
) ui.Element {
	if st != nil && st.tree.Closed() {
		return ui.Element{}
	}
	c := ui.Current()

	readBatchActive := func() bool {
		return o.BatchMode != nil && o.BatchMode.Get()
	}
	var readSelectable prop.Bool
	switch {
	case o.Tree.Selectable != nil && o.BatchMode != nil:
		readSelectable = func() bool { return o.Tree.Selectable() || o.BatchMode.Get() }
	case o.BatchMode != nil:
		readSelectable = o.BatchMode.Get
	default:
		readSelectable = o.Tree.Selectable
	}

	searchW := o.SearchWidth
	if searchW <= 0 {
		searchW = defaultCollectionSearchWidth
	}

	root := ui.Column().Style(
		s.Size(s.Fill, s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Align(s.Center),
	).DimDisabled(false)

	effDis := paintutil.EffectiveDisabled(root)
	tokens := paintutil.ObserveTheme(root)
	root.Style(s.Background(func() s.Color { return tokens.Get().Surface.Canvas }))

	var closedSig *ui.Signal[bool]
	if st != nil {
		closedSig = st.closedSignal()
	}
	isClosed := func() bool {
		return closedSig != nil && closedSig.Get()
	}
	isClosedNow := func() bool {
		return st != nil && st.tree.Closed()
	}
	isDisabledNow := func() bool {
		return isClosedNow() || effDis.Peek()
	}
	clearSelection := func(notifyUser bool) {
		if st == nil || st.tree.Closed() {
			return
		}
		if st.setAllChecked(false) && notifyUser && o.Tree.OnSelectionChange != nil {
			o.Tree.OnSelectionChange()
		}
	}

	var userBatchExit bool
	if o.BatchMode != nil && st != nil {
		// The host can remove the view on exit before its watcher runs.
		ui.OnCleanup(func() {
			if userBatchExit && !o.BatchMode.Peek() {
				clearSelection(true)
			}
		})
		// A host may veto the exit in the same batch. Consume the request
		// even when the final mode matches the previous value.
		readers.WatchFunc(o.BatchMode.Get, func(active, prev bool) {
			notify := userBatchExit
			userBatchExit = false
			if prev && !active {
				clearSelection(notify)
			}
		}, nil)
	}

	var bulkFocus *mount.HandoffOnRemoval
	if o.BulkActions != nil {
		bulkFocus = new(mount.HandoffOnRemoval)
	}

	root.Children(func() {
		colStyle := []s.Attr{
			s.Width(s.Fill),
			s.Grow(1),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Padding(28, 48, 24, 48),
			s.Gap(theme.SpaceControl),
		}
		if o.MaxWidth > 0 {
			colStyle = append(colStyle, s.MaxWidth(o.MaxWidth))
		}
		ui.Column().Style(colStyle...).DimDisabled(false).Disabled(isClosed).Children(func() {
			// Header: Title + Subtitle on left; Search + Batch toggle + trailing actions on right.
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(theme.SpaceControl),
			).Children(func() {
				ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(theme.SpaceInline),
				).Children(func() {
					titleStyle := s.Of(
						s.FontWeight(s.Semibold),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.FontSize(func() float32 { return tokens.Get().Typography.Heading }),
						paintutil.PrimaryText(tokens),
					)
					mount.OptionalText(o.Title, titleStyle)

					subStyle := s.Of(
						s.FontFeatures("tnum"),
						s.SingleLine(true),
						s.NoShrink(true),
						paintutil.Caption(tokens),
					)
					mount.OptionalText(o.Subtitle, subStyle)
				})

				ui.Row().Style(
					s.NoShrink(true),
					s.Align(s.Center),
					s.Gap(theme.SpaceInline),
				).Children(func() {
					if o.Query != nil {
						ui.Box().Style(s.Width(searchW), s.NoShrink(true)).Children(func() {
							input.SearchInput(o.Query, input.SearchOptions{
								Label:       o.SearchLabel,
								Placeholder: o.SearchPlaceholder,
								Size:        theme.ControlSmall,
								Appearance:  input.Filled,
								OnClear:     o.OnSearchClear,
							})
						})
					}

					if o.BatchMode != nil {
						batchBtn := button.Button(func() string {
							loc := i18n.ResolveLocaleIn(c)
							if readBatchActive() {
								if l := prop.ReadText(o.BatchExitLabel); l != "" {
									return l
								}
								return i18n.TextFor(loc, "collectionBatchDone", nil)
							}
							if l := prop.ReadText(o.BatchEnterLabel); l != "" {
								return l
							}
							return i18n.TextFor(loc, "collectionBatchManage", nil)
						}, button.Options{
							Icon: icons.ListChecks,
							Style: button.Style{
								Variant:  button.Quiet,
								Size:     button.Small,
								Selected: readBatchActive,
							},
						})
						batchBtn.Disabled(func() bool {
							if isClosed() {
								return true
							}
							return o.BatchDisabled != nil && o.BatchDisabled() && !readBatchActive()
						})
						blockedBatchClick := mount.GuardTargetRelease(batchBtn, func() func() bool {
							if !o.BatchMode.Peek() {
								return func() bool { return !o.BatchMode.Peek() }
							}
							target := st.bulkTarget()
							return func() bool { return o.BatchMode.Peek() && target.valid(st) }
						})
						batchBtn.OnClick(func() {
							if blockedBatchClick() || isDisabledNow() {
								return
							}
							active := o.BatchMode.Peek()
							if !active && readers.PeekBool(o.BatchDisabled) {
								return
							}
							next := !active
							if !next {
								userBatchExit = true
								o.BatchMode.Set(false)
								return
							}
							o.BatchMode.Set(true)
						})
					}

					if o.HeaderActions != nil {
						o.HeaderActions()
					}
				})
			})

			// Body container: TreeTable (or centered empty state) + bounded floating SelectionBar.
			ui.Box().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(0),
			).Children(func() {
				mountTree := func() {
					treeOpts := o.Tree
					treeOpts.Selectable = readSelectable
					if !o.Boxed {
						treeOpts.Borderless = true
						treeOpts.HideSortColumnSurface = true
					}
					el := mountTreeTable(st, cols, cell, treeOpts, bulkFocus)
					if el.Valid() {
						el.Style(s.Size(s.Fill, s.Fill), s.MinHeight(0))
					}
				}
				mountEmpty := func() {
					renderCollectionEmpty(tokens, o, isDisabledNow)
				}

				switch {
				case st == nil:
					mountEmpty()
				case o.Empty != nil:
					showEmpty := ui.NewMemo(func() bool { return o.Empty() })
					ui.Show(showEmpty.Get, mountEmpty)
					ui.Show(func() bool { return !showEmpty.Get() }, mountTree)
				default:
					mountTree()
				}

				if o.BulkActions != nil && st != nil {
					mountBar := func() {
						checkedCount := func() int {
							// Keep reactive dependency on availability, close state, and empty state.
							_ = effDis.Get()
							if closedSig.Get() || !prop.ReadBool(readSelectable) || prop.ReadBool(o.Empty) {
								return 0
							}
							return st.CheckedLeafCount()
						}
						countSig := ui.NewSignal(readers.UntrackValue(checkedCount)).OwnedWrite()
						readers.WatchInt(checkedCount, func(next, _ int) {
							countSig.Set(next)
						})
						var press bulkSelectionPress
						actionsFn := func() []selectionbar.Action {
							src := o.BulkActions()
							blocked := effDis.Get() || closedSig.Get()
							guarded := make([]selectionbar.Action, len(src))
							for i, act := range src {
								if blocked {
									act.Disabled = true
									act.OnClick = nil
								} else if act.OnClick != nil {
									orig := act.OnClick
									act.OnClick = func() {
										if isDisabledNow() || !press.valid(st) {
											return
										}
										orig()
									}
								}
								guarded[i] = act
							}
							return guarded
						}
						barOpts := selectionbar.Options{
							Total: func() int {
								total := 0
								if o.TotalLeaves != nil {
									total = o.TotalLeaves()
								}
								return max(checkedCount(), total)
							},
							Noun:        o.BulkNoun,
							NounPlural:  o.BulkNounPlural,
							Floating:    true,
							ReturnFocus: &bulkFocus.Target,
							OnClear: func() {
								if isDisabledNow() || !press.valid(st) {
									return
								}
								clearSelection(true)
							},
						}
						wrapper := ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(0),
							s.Right(0),
							s.Bottom(12),
							s.Align(s.Center),
						).PassThrough(true)
						bulkFocus.WatchWithin(wrapper)
						wrapper.Children(func() {
							bar := selectionbar.Bar(countSig, actionsFn, barOpts).Disabled(closedSig.Get)
							press.observe(bar, st)
						})
					}
					ui.Show(func() bool { return len(o.BulkActions()) > 0 }, mountBar)
				}
			})
		})
	})

	return root
}

func renderCollectionEmpty(
	tokens ui.Reader[*theme.Tokens],
	o CollectionOptions,
	isDisabledNow func() bool,
) {
	ui.Column().Style(
		s.Size(s.Fill, s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(32, 24),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		if o.EmptyIcon != nil {
			iconStyle := s.Of(
				s.Size(s.Px(24), s.Px(24)),
				paintutil.MutedText(tokens),
			)
			ui.Show(func() bool { return o.EmptyIcon() != nil }, func() {
				ui.Icon(o.EmptyIcon).Style(iconStyle).AccessHidden(true)
			})
		}

		titleStyle := s.Of(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			paintutil.SecondaryBody(tokens),
		)
		mount.OptionalText(o.EmptyTitle, titleStyle)

		detailStyle := s.Of(
			s.TextAlign(s.Center),
			s.MaxWidth(360),
			paintutil.Caption(tokens),
		)
		mount.OptionalText(o.EmptyDetail, detailStyle)

		if o.OnEmptyAction != nil && o.EmptyActionLabel != nil {
			hasLabel := ui.NewMemo(func() bool { return o.EmptyActionLabel() != "" })
			ui.Show(hasLabel, func() {
				ui.Box().Style(s.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
					btn := button.Button(o.EmptyActionLabel, button.Options{
						Style: button.Style{
							Variant: button.Neutral,
							Size:    button.Small,
						},
					})
					blockedClick := mount.GuardSelfRelease(btn)
					btn.OnClick(func() {
						if blockedClick() || isDisabledNow() {
							return
						}
						o.OnEmptyAction()
					})
				})
			})
		}
	})
}

// Keep action IDs stable while a selection changes. Only a held gesture needs
// a copy of its target, and an unrelated snapshot may keep the same leaves.
type bulkSelectionPress struct {
	pointer, space, releasing *bulkTarget
}

type bulkTarget struct {
	ids, pending []string
	changed      bool
}

func (st *State) bulkTarget() *bulkTarget {
	return &bulkTarget{ids: st.CheckedLeafIDs(), pending: st.PendingBranchIDs()}
}

func (t *bulkTarget) valid(st *State) bool {
	return !t.changed && slices.Equal(t.ids, st.CheckedLeafIDs()) && slices.Equal(t.pending, st.PendingBranchIDs())
}

func (p *bulkSelectionPress) observe(bar ui.Element, st *State) {
	c := ui.Current()
	readers.WatchUint64(st.checkSignal().Get, func(_, _ uint64) {
		for _, target := range []*bulkTarget{p.pointer, p.space} {
			if target != nil && !target.valid(st) {
				*target = bulkTarget{changed: true}
			}
		}
	})
	mount.ObserveInput(bar, func(ev ui.InputEvent) {
		switch {
		case ev.Kind == ui.InputPointerDown && ev.Button == 0:
			p.pointer = st.bulkTarget()
		case ev.Kind == ui.InputKeyDown && ev.Key == ui.KeySpace && !ev.Repeat:
			p.space = st.bulkTarget()
		case ev.Kind == ui.InputPointerUp && ev.Button == 0:
			p.releasing, p.pointer = p.pointer, nil
		case ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace:
			p.releasing, p.space = p.space, nil
		default:
			return
		}
		if target := p.releasing; target != nil {
			c.Post(func() {
				if p.releasing == target {
					p.releasing = nil
				}
			})
		}
	})
}

func (p *bulkSelectionPress) valid(st *State) bool {
	target := p.releasing
	p.releasing = nil
	return target == nil || target.valid(st)
}
