package treetable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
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
// Optional *Func fields override their static counterparts reactively when non-nil.
type CollectionOptions struct {
	// Title is the primary page heading at the top-left of the collection.
	Title     string
	TitleFunc func() string
	// Subtitle optionally renders subdued secondary context beside Title.
	Subtitle     string
	SubtitleFunc func() string
	// MaxWidth optionally caps the inner content measure in DIPs. Values <= 0
	// expand cleanly across the available workspace width with balanced side padding.
	MaxWidth     float32
	MaxWidthFunc func() float32
	// Boxed retains the outer bordered card frame around TreeTable. By default
	// CollectionView renders a borderless full-canvas directory table with no
	// vertical sort-column tint stripe.
	Boxed     bool
	BoxedFunc func() bool

	// Query optionally mounts a clearable SearchInput in the header.
	Query                 *ui.Signal[string]
	QueryFunc             func() *ui.Signal[string]
	SearchPlaceholder     string
	SearchPlaceholderFunc func() string
	SearchLabel           string
	SearchLabelFunc       func() string
	SearchWidth           float32
	OnSearchClear         func()

	// BatchMode optionally mounts a quiet "Batch manage" / "Done" header toggle
	// that turns TreeTable.Options.Selectable on demand and clears selections
	// automatically when leaving batch mode.
	BatchMode           *ui.Signal[bool]
	BatchEnterLabel     string
	BatchEnterLabelFunc func() string
	BatchExitLabel      string
	BatchExitLabelFunc  func() string
	// BatchDisabled disables entering batch mode (for example when empty).
	BatchDisabled     bool
	BatchDisabledFunc func() bool

	// HeaderActions optionally renders extra trailing actions in the header.
	HeaderActions func()

	// Tree forwards core TreeTable options. Selectable is combined with
	// BatchMode when BatchMode is non-nil.
	Tree Options

	// TotalLeaves reserves horizontal count width on the floating
	// selectionbar.Bar so bulk actions never shift as selection count changes.
	TotalLeaves     int
	TotalLeavesFunc func() int
	// BulkNoun and BulkNounPlural name the counted leaf items in the selection bar.
	BulkNoun           string
	BulkNounFunc       func() string
	BulkNounPlural     string
	BulkNounPluralFunc func() string
	// BulkActions defines the bulk actions rendered in the floating
	// selectionbar.Bar while CheckedLeafCount() > 0.
	BulkActions     []selectionbar.Action
	BulkActionsFunc func() []selectionbar.Action

	// Empty switches the table body to a centered empty/no-match state.
	Empty                bool
	EmptyFunc            func() bool
	EmptyIcon            *ui.SVG
	EmptyIconFunc        func() *ui.SVG
	EmptyTitle           string
	EmptyTitleFunc       func() string
	EmptyDetail          string
	EmptyDetailFunc      func() string
	EmptyActionLabel     string
	EmptyActionLabelFunc func() string
	OnEmptyAction        func()
}

// CollectionView composes a full-height hierarchical management view strictly
// from mila-ui primitives (input.SearchInput, button.Button, TreeTable, and
// floating selectionbar.Bar). Passing a nil state keeps the collection chrome
// and renders the empty state in place of the tree.
func CollectionView(st *State, columns []ui.TableColumn, cell func(id string, col int), o CollectionOptions) ui.Element {
	c := ui.Current()

	readTitle, titleDyn, initTitle := readers.InitialString(o.Title, o.TitleFunc)
	readSubtitle, subtitleDyn, initSubtitle := readers.InitialString(o.Subtitle, o.SubtitleFunc)
	readBoxed, boxedDyn, _ := readers.InitialBool(o.Boxed, o.BoxedFunc)
	readBatchDisabled, _, _ := readers.InitialBool(o.BatchDisabled, o.BatchDisabledFunc)
	readEmpty, emptyDyn, initEmpty := readers.InitialBool(o.Empty, o.EmptyFunc)
	readTreeDisabled, treeDisDyn, initTreeDis := readers.InitialBool(o.Tree.Disabled, o.Tree.DisabledFunc)
	readTreeSelectable, treeSelDyn, initTreeSel := readers.InitialBool(o.Tree.Selectable, o.Tree.SelectableFunc)
	readTreeReduce, treeReduceDyn, initTreeReduce := readers.InitialBool(o.Tree.ReduceMotion, o.Tree.ReduceMotionFunc)

	readTotalLeaves := func() int {
		if o.TotalLeavesFunc != nil {
			return o.TotalLeavesFunc()
		}
		return o.TotalLeaves
	}
	readBulkActions := func() []selectionbar.Action {
		if o.BulkActionsFunc != nil {
			return o.BulkActionsFunc()
		}
		return o.BulkActions
	}
	readBatchActive := func() bool {
		if o.BatchMode == nil {
			return false
		}
		return o.BatchMode.Get()
	}
	selectableDyn := treeSelDyn || o.BatchMode != nil
	readSelectable := func() bool {
		return readTreeSelectable() || readBatchActive()
	}
	readState := func() *State {
		if o.Tree.StateFunc != nil {
			return o.Tree.StateFunc()
		}
		return st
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

	// Keep the publicly returned root free of internal Disabled bindings so a
	// caller chaining root.Disabled(true) is never cleared when internal
	// DisabledFunc toggles back to false.
	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	root.Style(s.Dynamic(func() s.Attr {
		return s.Background(tokens.Get().Surface.Canvas)
	}))

	isDisabled := func() bool {
		return readTreeDisabled() || probe.Get()
	}
	isDisabledNow := func() bool {
		return ui.Untrack(readTreeDisabled) || probe.IsDisabledSync()
	}

	var returnFocus ui.Element

	root.Children(func() {
		colStyle := []s.Attr{
			s.Width(s.Fill),
			s.Grow(1),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Padding(28, 48, 24, 48),
			s.Gap(theme.SpaceControl),
		}
		if o.MaxWidthFunc != nil {
			colStyle = append(colStyle, s.Dynamic(func() s.Attr {
				if mw := o.MaxWidthFunc(); mw > 0 {
					return s.MaxWidth(mw)
				}
				return s.Attr{}
			}))
		} else if o.MaxWidth > 0 {
			colStyle = append(colStyle, s.MaxWidth(o.MaxWidth))
		}
		col := ui.Column().Style(colStyle...).DimDisabled(false)
		if treeDisDyn {
			col.Disabled(readTreeDisabled)
		} else if initTreeDis {
			col.Disabled(true)
		}
		col.Children(func() {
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
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Heading), s.TextColor(tok.Text.Primary))
						}),
					)
					if titleDyn {
						ui.Show(func() bool { return readTitle() != "" }, func() {
							ui.Text(readTitle).Style(titleStyle)
						})
					} else if initTitle != "" {
						ui.Text(initTitle).Style(titleStyle)
					}

					subStyle := s.Of(
						s.FontFeatures("tnum"),
						s.SingleLine(true),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					)
					if subtitleDyn {
						ui.Show(func() bool { return readSubtitle() != "" }, func() {
							ui.Text(readSubtitle).Style(subStyle)
						})
					} else if initSubtitle != "" {
						ui.Text(initSubtitle).Style(subStyle)
					}
				})

				ui.Row().Style(
					s.NoShrink(true),
					s.Align(s.Center),
					s.Gap(theme.SpaceInline),
				).Children(func() {
					if o.Query != nil || o.QueryFunc != nil {
						if o.QueryFunc != nil {
							type queryMount struct {
								gen uint64
								sig *ui.Signal[string]
							}
							var mountGen uint64
							var prevSig *ui.Signal[string]
							var hasPrev bool
							mount.Keyed(func() queryMount {
								live := o.QueryFunc()
								if !hasPrev || live != prevSig {
									hasPrev = true
									prevSig = live
									mountGen++
								}
								return queryMount{gen: mountGen, sig: live}
							}, func(m queryMount) {
								if m.sig == nil {
									return
								}
								// Mount a dedicated static SearchInput backed by an isolated
								// local buffer per signal identity (including A -> nil -> A) so
								// swapping QueryFunc never carries stale caret/selection state
								// or writes an old buffer into a newly selected document.
								buf := ui.NewSignal(m.sig.Peek()).OwnedWrite()
								mountAlive := true
								ui.OnCleanup(func() { mountAlive = false })
								isCurrentSource := func() bool {
									return mountAlive && ui.Untrack(o.QueryFunc) == m.sig
								}
								syncingFromHost := false
								ui.Watch(m.sig.Get, func(next, _ string) {
									if !isCurrentSource() {
										return
									}
									if buf.Peek() != next {
										syncingFromHost = true
										buf.Set(next)
										syncingFromHost = false
									}
								})
								ui.Watch(buf.Get, func(next, _ string) {
									if syncingFromHost || !isCurrentSource() {
										return
									}
									if m.sig.Peek() != next {
										m.sig.Set(next)
									}
								})
								ui.Box().Style(s.Width(searchW), s.NoShrink(true)).Children(func() {
									searchOpts := input.SearchOptions{
										Label:           o.SearchLabel,
										LabelFunc:       o.SearchLabelFunc,
										Placeholder:     o.SearchPlaceholder,
										PlaceholderFunc: o.SearchPlaceholderFunc,
										Size:            theme.ControlSmall,
										Appearance:      input.Filled,
										DisabledFunc:    isDisabled,
										ReduceMotion:    initTreeReduce,
									}
									if treeReduceDyn {
										searchOpts.ReduceMotionFunc = readTreeReduce
									}
									if o.OnSearchClear != nil {
										searchOpts.OnClear = func() {
											if !isCurrentSource() {
												return
											}
											o.OnSearchClear()
										}
									}
									input.SearchInput(buf, searchOpts)
								})
							})
						} else {
							ui.Box().Style(s.Width(searchW), s.NoShrink(true)).Children(func() {
								searchOpts := input.SearchOptions{
									Label:           o.SearchLabel,
									LabelFunc:       o.SearchLabelFunc,
									Placeholder:     o.SearchPlaceholder,
									PlaceholderFunc: o.SearchPlaceholderFunc,
									Size:            theme.ControlSmall,
									Appearance:      input.Filled,
									DisabledFunc:    isDisabled,
									ReduceMotion:    initTreeReduce,
									OnClear:         o.OnSearchClear,
								}
								if treeReduceDyn {
									searchOpts.ReduceMotionFunc = readTreeReduce
								}
								input.SearchInput(o.Query, searchOpts)
							})
						}
					}

					if o.BatchMode != nil {
						readEnter, _, _ := readers.InitialString(o.BatchEnterLabel, o.BatchEnterLabelFunc)
						readExit, _, _ := readers.InitialString(o.BatchExitLabel, o.BatchExitLabelFunc)
						batchStyle := button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							SelectedFunc: readBatchActive,
							DisabledFunc: func() bool { return isDisabled() || (readBatchDisabled() && !readBatchActive()) },
							ReduceMotion: initTreeReduce,
						}
						if treeReduceDyn {
							batchStyle.ReduceMotionFunc = readTreeReduce
						}
						batchBtn := button.Button(func() string {
							loc := i18n.ResolveLocaleIn(c)
							if readBatchActive() {
								if l := readExit(); l != "" {
									return l
								}
								return i18n.TextFor(loc, "collectionBatchDone", nil)
							}
							if l := readEnter(); l != "" {
								return l
							}
							return i18n.TextFor(loc, "collectionBatchManage", nil)
						}, button.Options{
							Icon:  icons.ListChecks(),
							Style: batchStyle,
						})
						batchBlocked := mount.GuardSelfRelease(batchBtn, probe)
						batchBtn.OnClick(func() {
							if batchBlocked() || isDisabledNow() {
								return
							}
							active := o.BatchMode.Peek()
							if !active && ui.Untrack(readBatchDisabled) {
								return
							}
							next := !active
							o.BatchMode.Set(next)
							if !next {
								if cur := ui.Untrack(readState); cur != nil {
									cur.SetAllChecked(false)
								}
							}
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
					if selectableDyn {
						treeOpts.SelectableFunc = readSelectable
					} else {
						treeOpts.Selectable = initTreeSel
						treeOpts.SelectableFunc = nil
					}
					treeOpts.DisabledFunc = isDisabled
					if boxedDyn {
						treeOpts.BorderlessFunc = func() bool {
							if !readBoxed() {
								return true
							}
							if o.Tree.BorderlessFunc != nil {
								return o.Tree.BorderlessFunc()
							}
							return o.Tree.Borderless
						}
						treeOpts.HideSortColumnSurfaceFunc = func() bool {
							if !readBoxed() {
								return true
							}
							if o.Tree.HideSortColumnSurfaceFunc != nil {
								return o.Tree.HideSortColumnSurfaceFunc()
							}
							return o.Tree.HideSortColumnSurface
						}
					} else if !o.Boxed {
						treeOpts.Borderless = true
						treeOpts.BorderlessFunc = nil
						treeOpts.HideSortColumnSurface = true
						treeOpts.HideSortColumnSurfaceFunc = nil
					}
					el := TreeTable(st, columns, cell, treeOpts).Style(s.Size(s.Fill, s.Fill), s.MinHeight(0))
					returnFocus = el
				}
				mountEmpty := func() {
					returnFocus = ui.Element{}
					renderCollectionEmpty(tokens, o, isDisabled, isDisabledNow, initTreeReduce, treeReduceDyn, readTreeReduce, probe)
				}

				if emptyDyn || o.Tree.StateFunc != nil {
					showEmpty := ui.NewMemo(func() bool {
						return readEmpty() || readState() == nil
					})
					ui.Show(showEmpty, mountEmpty)
					ui.Show(func() bool { return !showEmpty.Get() }, mountTree)
				} else if initEmpty || st == nil {
					mountEmpty()
				} else {
					mountTree()
				}

				mountBar := func() {
					checkedCount := func() int {
						cur := readState()
						// Always track probe so disabled state stays reactive even when cur is nil.
						_ = probe.Get()
						if cur == nil || !readSelectable() || readEmpty() {
							return 0
						}
						return cur.CheckedLeafCount()
					}
					barOpts := selectionbar.Options{
						CountFunc: checkedCount,
						TotalFunc: func() int {
							return max(checkedCount(), readTotalLeaves())
						},
						Noun:           o.BulkNoun,
						NounFunc:       o.BulkNounFunc,
						NounPlural:     o.BulkNounPlural,
						NounPluralFunc: o.BulkNounPluralFunc,
						ActionsFunc: func() []selectionbar.Action {
							src := readBulkActions()
							if !isDisabled() {
								return src
							}
							guarded := make([]selectionbar.Action, len(src))
							for i, act := range src {
								act.Disabled = true
								act.OnClick = nil
								guarded[i] = act
							}
							return guarded
						},
						Floating:        true,
						ReturnFocusFunc: func() ui.Element { return returnFocus },
						ReduceMotion:    initTreeReduce,
						OnClear: func() {
							if isDisabledNow() {
								return
							}
							if cur := ui.Untrack(readState); cur != nil {
								cur.SetAllChecked(false)
							}
						},
					}
					if treeReduceDyn {
						barOpts.ReduceMotionFunc = readTreeReduce
					}
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Left(0),
						s.Right(0),
						s.Bottom(12),
						s.Align(s.Center),
					).PassThrough(true).Children(func() {
						selectionbar.Bar(barOpts)
					})
				}

				if o.BulkActionsFunc != nil {
					hasBulk := ui.NewMemo(func() bool { return len(readBulkActions()) > 0 })
					ui.Show(hasBulk, mountBar)
				} else if len(o.BulkActions) > 0 && (st != nil || o.Tree.StateFunc != nil) {
					mountBar()
				}
			})
		})
	})

	return root
}

func renderCollectionEmpty(
	tokens ui.Reader[*theme.Tokens],
	o CollectionOptions,
	isDisabled func() bool,
	isDisabledNow func() bool,
	initReduce bool,
	reduceDyn bool,
	readReduce func() bool,
	probe *paintutil.HostProbe,
) {
	readTitle, titleDyn, initTitle := readers.InitialString(o.EmptyTitle, o.EmptyTitleFunc)
	readDetail, detailDyn, initDetail := readers.InitialString(o.EmptyDetail, o.EmptyDetailFunc)
	readActionLabel, actionDyn, initActionLabel := readers.InitialString(o.EmptyActionLabel, o.EmptyActionLabelFunc)

	ui.Column().Style(
		s.Size(s.Fill, s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(32, 24),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		iconStyle := s.Of(
			s.Size(s.Px(24), s.Px(24)),
			s.Dynamic(func() s.Attr {
				return s.TextColor(tokens.Get().Text.Muted)
			}),
		)
		if o.EmptyIconFunc != nil {
			ui.Show(func() bool { return o.EmptyIconFunc() != nil }, func() {
				ui.Icon(o.EmptyIconFunc).Style(iconStyle).AccessHidden(true)
			})
		} else if o.EmptyIcon != nil {
			ui.Icon(o.EmptyIcon).Style(iconStyle).AccessHidden(true)
		}

		titleStyle := s.Of(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Secondary))
			}),
		)
		if titleDyn {
			ui.Show(func() bool { return readTitle() != "" }, func() {
				ui.Text(readTitle).Style(titleStyle)
			})
		} else if initTitle != "" {
			ui.Text(initTitle).Style(titleStyle)
		}

		detailStyle := s.Of(
			s.TextAlign(s.Center),
			s.MaxWidth(360),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}),
		)
		if detailDyn {
			ui.Show(func() bool { return readDetail() != "" }, func() {
				ui.Text(readDetail).Style(detailStyle)
			})
		} else if initDetail != "" {
			ui.Text(initDetail).Style(detailStyle)
		}

		if o.OnEmptyAction != nil {
			mountAction := func(btn ui.Element) {
				blocked := mount.GuardSelfRelease(btn, probe)
				btn.OnClick(func() {
					if blocked() || isDisabledNow() {
						return
					}
					o.OnEmptyAction()
				})
			}
			btnStyle := button.Style{
				Variant:      button.Neutral,
				Size:         button.Small,
				DisabledFunc: isDisabled,
				ReduceMotion: initReduce,
			}
			if reduceDyn {
				btnStyle.ReduceMotionFunc = readReduce
			}
			if actionDyn {
				ui.Show(func() bool { return readActionLabel() != "" }, func() {
					ui.Box().Style(s.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
						mountAction(button.Button(readActionLabel, button.Options{Style: btnStyle}))
					})
				})
			} else if initActionLabel != "" {
				ui.Box().Style(s.Padding(theme.SpaceMicro, 0, 0, 0)).Children(func() {
					mountAction(button.Button(initActionLabel, button.Options{Style: btnStyle}))
				})
			}
		}
	})
}
