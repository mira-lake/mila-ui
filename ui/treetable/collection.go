package treetable

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCollectionSearchWidth float32 = 240
)

type collectionReturnFocusKey struct{}

// CollectionOptions configures a full-height hierarchical directory page built
// around TreeTable: a centered header with title, optional clearable search
// box, optional on-demand batch-selection toggle, bounded empty/no-match state,
// and a floating selectionbar.Bar for bulk actions whenever CheckedLeafCount() > 0.
type CollectionOptions struct {
	// Title is the primary page heading at the top-left of the collection.
	Title string
	// Subtitle optionally renders subdued secondary context beside Title.
	Subtitle string
	// MaxWidth optionally caps the inner content measure in DIPs (for example
	// when matching a host-selected reading width mode). Values <= 0 expand
	// cleanly across the available workspace width with balanced side padding.
	MaxWidth float32
	// Boxed retains the outer bordered card frame around TreeTable. By default
	// CollectionView renders a borderless full-canvas directory table with no
	// vertical sort-column tint stripe.
	Boxed bool

	// Query optionally mounts a clearable SearchInput in the header.
	Query             *string
	SearchPlaceholder string
	SearchLabel       string
	SearchWidth       float32
	OnSearchClear     func()

	// BatchMode optionally mounts a quiet "Batch manage" / "Done" header toggle
	// that turns TreeTable.Options.Selectable on demand and clears selections
	// automatically when leaving batch mode.
	BatchMode       *bool
	BatchEnterLabel string
	BatchExitLabel  string
	// BatchDisabled disables entering batch mode (for example when empty).
	BatchDisabled bool

	// HeaderActions optionally renders extra trailing actions in the header.
	HeaderActions func()

	// Tree forwards core TreeTable options. Selectable is combined with
	// BatchMode when BatchMode is non-nil.
	Tree Options

	// TotalLeaves reserves horizontal count width on the floating
	// selectionbar.Bar so bulk actions never shift as selection count changes.
	TotalLeaves int
	// BulkNoun and BulkNounPlural name the counted leaf items in the selection bar.
	BulkNoun       string
	BulkNounPlural string
	// BulkActions defines the bulk actions rendered in the floating
	// selectionbar.Bar while CheckedLeafCount() > 0.
	BulkActions []selectionbar.Action

	// Empty switches the table body to a centered empty/no-match state.
	Empty            bool
	EmptyIcon        *ui.SVG
	EmptyTitle       string
	EmptyDetail      string
	EmptyActionLabel string
	OnEmptyAction    func()
}

// CollectionView composes a full-height hierarchical management view strictly
// from mila-ui primitives (input.SearchInput, button.Button, TreeTable, and
// floating selectionbar.Bar). Key before calling when switching views. Passing
// a nil state keeps the collection chrome and renders the empty state in place
// of the tree.
func CollectionView(c *ui.Context, s *State, columns []ui.TableColumn, cell func(id string, col int), o CollectionOptions) ui.Element {
	tok := theme.TokensOf(c)
	searchW := o.SearchWidth
	if searchW <= 0 {
		searchW = defaultCollectionSearchWidth
	}

	batchActive := o.BatchMode != nil && *o.BatchMode
	treeOpts := o.Tree
	treeOpts.Selectable = treeOpts.Selectable || batchActive
	if !o.Boxed {
		treeOpts.Borderless = true
		treeOpts.HideSortColumnSurface = true
	}

	checkedCount := 0
	if s != nil && treeOpts.Selectable && !o.Empty {
		checkedCount = s.CheckedLeafCount()
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).
		Background(tok.Surface.Canvas).AlignItems(ui.Center).
		Disabled(o.Tree.Disabled).DimDisabled(false)
	disabled := o.Tree.Disabled || root.IsDisabled()
	treeOpts.Disabled = disabled
	returnFocus := ui.Local(root, collectionReturnFocusKey{}, func() ui.Handle { return ui.Handle{} })

	root.Children(func() {
		col := ui.Column(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).
			Padding(28, 48, 24, 48).Gap(theme.SpaceControl)
		if o.MaxWidth > 0 {
			col.MaxWidth(o.MaxWidth)
		}
		col.Children(func() {
			// Header: Title + Subtitle on left; Search + Batch toggle + trailing actions on right.
			ui.Row(c).FillWidth().MinWidth(0).Shrink(0).
				AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
					if o.Title != "" {
						ui.Text(c, o.Title).
							FontSize(tok.Typography.Heading).FontWeight(600).
							TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
					}
					if o.Subtitle != "" {
						ui.Text(c, o.Subtitle).
							FontSize(tok.Typography.Caption).FontFeatures("tnum").
							TextColor(tok.Text.Muted).SingleLine().Shrink(0)
					}
				})

				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
					if o.Query != nil {
						c.Key("collection-search")
						ui.Box(c).Width(searchW).Shrink(0).Children(func() {
							input.SearchInput(c, o.Query, input.SearchOptions{
								Label:        o.SearchLabel,
								Placeholder:  o.SearchPlaceholder,
								Size:         button.Small,
								Appearance:   input.Filled,
								Disabled:     disabled,
								ReduceMotion: o.Tree.ReduceMotion,
								OnClear:      o.OnSearchClear,
							})
						})
					}

					if o.BatchMode != nil {
						enterLabel := o.BatchEnterLabel
						if enterLabel == "" {
							enterLabel = i18n.Text(c, "collectionBatchManage", nil)
						}
						exitLabel := o.BatchExitLabel
						if exitLabel == "" {
							exitLabel = i18n.Text(c, "collectionBatchDone", nil)
						}
						btnLabel := enterLabel
						if batchActive {
							btnLabel = exitLabel
						}
						c.Key("collection-batch-toggle")
						button.Button(c, btnLabel, button.Options{
							Icon: icons.ListChecks(),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								Selected:     batchActive,
								Disabled:     disabled || (o.BatchDisabled && !batchActive),
								ReduceMotion: o.Tree.ReduceMotion,
							},
						}).OnClick(func() {
							next := !*o.BatchMode
							*o.BatchMode = next
							if !next && s != nil {
								s.SetAllChecked(false)
							}
						})
					}

					if o.HeaderActions != nil {
						o.HeaderActions()
					}
				})
			})

			// Body container: TreeTable (or centered empty state) + bounded floating SelectionBar.
			ui.Box(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
				if o.Empty || s == nil {
					renderCollectionEmpty(c, tok, o, disabled)
				} else {
					c.Key("collection-tree")
					TreeTable(c, s, columns, cell, treeOpts).Fill().MinHeight(0).Bind(returnFocus)
				}

				if len(o.BulkActions) > 0 {
					actions := o.BulkActions
					var onClear func()
					if disabled {
						guarded := make([]selectionbar.Action, len(o.BulkActions))
						for i, act := range o.BulkActions {
							act.Disabled = true
							act.OnClick = nil
							guarded[i] = act
						}
						actions = guarded
					} else {
						onClear = func() {
							if s != nil {
								s.SetAllChecked(false)
							}
						}
					}
					ui.Box(c).Absolute().Left(0).Right(0).Bottom(12).
						AlignItems(ui.Center).PassThrough().Children(func() {
						c.Key("collection-selection-bar")
						selectionbar.Bar(c, selectionbar.Options{
							Count:        checkedCount,
							Total:        max(checkedCount, o.TotalLeaves),
							Noun:         o.BulkNoun,
							NounPlural:   o.BulkNounPlural,
							Actions:      actions,
							Floating:     true,
							ReturnFocus:  returnFocus,
							ReduceMotion: o.Tree.ReduceMotion,
							OnClear:      onClear,
						})
					})
				}
			})
		})
	})
	return root
}

func renderCollectionEmpty(c *ui.Context, tok theme.Tokens, o CollectionOptions, disabled bool) {
	ui.Column(c).Fill().Center().Padding(32, 24).Gap(theme.SpaceInline).Children(func() {
		if o.EmptyIcon != nil {
			ui.Icon(c, o.EmptyIcon).Size(24, 24).TextColor(tok.Text.Muted).AccessHidden(true)
		}
		if o.EmptyTitle != "" {
			ui.Text(c, o.EmptyTitle).
				FontSize(tok.Typography.Body).FontWeight(500).
				TextColor(tok.Text.Secondary).SingleLine()
		}
		if o.EmptyDetail != "" {
			ui.Text(c, o.EmptyDetail).
				FontSize(tok.Typography.Caption).
				TextColor(tok.Text.Muted).TextAlign(ui.Center).MaxWidth(360)
		}
		if o.EmptyActionLabel != "" && o.OnEmptyAction != nil {
			c.Key("collection-empty-action")
			ui.Box(c).Padding(theme.SpaceMicro, 0, 0, 0).Children(func() {
				btn := button.Button(c, o.EmptyActionLabel, button.Options{
					Style: button.Style{
						Variant:      button.Neutral,
						Size:         button.Small,
						Disabled:     disabled,
						ReduceMotion: o.Tree.ReduceMotion,
					},
				})
				if !disabled {
					btn.OnClick(o.OnEmptyAction)
				}
			})
		}
	})
}
