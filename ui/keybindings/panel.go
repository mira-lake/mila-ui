package keybindings

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	narrowBreakpoint  float32 = 560
	defaultListHeight float32 = 520
)

type dataMeta struct {
	data          Data
	slotKeys      []rowSlotKey
	invalidRow    []bool
	whenChoices   []picker.SelectOption
	groupChoices  []picker.SelectOption
	bindingIndex  *shortcut.BindingIndex
	modifiedCount int
}

type rowEntry struct {
	item    Item
	slotKey rowSlotKey
	invalid bool
	itemIdx int
	pos     int
}

type filteredSnapshot struct {
	groupOrder   []string
	groupMap     map[string]Group
	groupRowKeys map[string][]string
	byRowKey     map[string]rowEntry
	matchedTotal int
}

type panelEnv struct {
	c                 *ui.Context
	probe             *hostProbe
	tokens            ui.Reader[*theme.Tokens]
	o                 Options
	data              *ui.Memo[Data]
	meta              *ui.Memo[dataMeta]
	activeState       *ui.Memo[*State]
	readStateOwner    func() any
	readHeading       func() string
	readPlatform      func() shortcut.Platform
	readMaxListHeight func() float32
	readNarrowWidth   func() float32
	readReplace       func() bool
	readHideAdd       func() bool
	readHideJSON      func() bool
	ownDisabled       *ui.Memo[bool]
	hostDisabled      *ui.Memo[bool]
	reduced           *ui.Memo[bool]
	isNarrow          *ui.Memo[bool]
}

// Panel renders a complete searchable keybindings settings panel with header summary,
// toolbar, grouped scrollable binding rows, inline "When" selectors, conflict banners,
// and modal dialogs for adding custom bindings and inspecting JSON overrides.
//
// Retain state across frames and call state.Close when retiring the panel. A nil state
// uses component-local fallback state scoped to the mounted panel lifetime.
func Panel[V DataSource](state *State, data V, o Options) ui.Element {
	c := ui.Current()
	dataMemo := dataReader(data)

	readHeading := optString(o.Heading, o.HeadingFunc)
	readPlatform := optPlatform(o.Platform, o.PlatformFunc)
	readMaxListHeight := optFloat32(o.MaxListHeight, o.MaxListHeightFunc)
	readNarrowWidth := optFloat32(o.NarrowWidth, o.NarrowWidthFunc)
	readReplace := optBool(o.ReplaceOnConflict, o.ReplaceOnConflictFunc)
	readHideAdd := optBool(o.HideAddButton, o.HideAddButtonFunc)
	readHideJSON := optBool(o.HideJSONButton, o.HideJSONButtonFunc)
	readOwnDisabled := optBool(o.Disabled, o.DisabledFunc)
	readReduce := optBool(o.ReduceMotion, o.ReduceMotionFunc)

	ownDisabledMemo := ui.NewMemo(readOwnDisabled)
	reducedMemo := combineReduce(readReduce)

	localState := NewState()
	ui.OnCleanup(func() {
		localState.Close()
	})
	activeStateMemo := ui.NewMemo(func() *State {
		if o.StateFunc != nil {
			if st := o.StateFunc(); st != nil {
				return st
			}
			return localState
		}
		if state != nil {
			return state
		}
		return localState
	})

	type stateOwnerIdentity struct {
		st  *State
		gen uint64
	}
	var lastOwnerSt *State
	var stateOwnerGen uint64
	stateOwnerMemo := ui.NewMemo(func() stateOwnerIdentity {
		cur := activeStateMemo.Get()
		if stateOwnerGen == 0 || cur != lastOwnerSt {
			lastOwnerSt = cur
			stateOwnerGen++
		}
		return stateOwnerIdentity{st: cur, gen: stateOwnerGen}
	})
	ui.Watch(stateOwnerMemo.Get, func(_, _ stateOwnerIdentity) {})
	readStateOwner := func() any { return ui.Untrack(stateOwnerMemo.Get) }

	metaMemo := ui.NewMemoFunc(func() dataMeta {
		d := dataMemo.Get()
		slotKeys, invalidRow := resolveRowSlots(d.Items)
		bindings := make([]shortcut.Binding, len(d.Items))
		for i := range d.Items {
			it := d.Items[i]
			bindings[i] = shortcut.Binding{
				ID:    it.ID,
				Label: it.Title,
				Scope: it.Scope,
				Chord: it.Chord,
			}
		}
		return dataMeta{
			data:          d,
			slotKeys:      slotKeys,
			invalidRow:    invalidRow,
			whenChoices:   buildScopeOptions(d.Scopes),
			groupChoices:  buildGroupOptions(d.Groups),
			bindingIndex:  shortcut.IndexBindings(bindings, o.ScopesOverlap),
			modifiedCount: ModifiedCount(d.Items),
		}
	}, nil)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	probe := newHostProbe(c, root, ownDisabledMemo.Get)
	hostDisabledMemo := ui.NewMemo(func() bool {
		return ownDisabledMemo.Get() || probe.AncestorDisabled().Get()
	})
	root.AccessDisabled(hostDisabledMemo)

	rootSize := root.Size()
	winSize := c.Size()
	isNarrowMemo := ui.NewMemo(func() bool {
		w := readNarrowWidth()
		if w <= 0 {
			if sz := rootSize.Get(); sz.Width > 0 {
				w = sz.Width
			} else {
				w = winSize.Get().Width
			}
		}
		return w > 0 && w < narrowBreakpoint
	})

	env := &panelEnv{
		c:                 c,
		probe:             probe,
		tokens:            probe.Tokens(),
		o:                 o,
		data:              dataMemo,
		meta:              metaMemo,
		activeState:       activeStateMemo,
		readStateOwner:    readStateOwner,
		readHeading:       readHeading,
		readPlatform:      readPlatform,
		readMaxListHeight: readMaxListHeight,
		readNarrowWidth:   readNarrowWidth,
		readReplace:       readReplace,
		readHideAdd:       readHideAdd,
		readHideJSON:      readHideJSON,
		ownDisabled:       ownDisabledMemo,
		hostDisabled:      hostDisabledMemo,
		reduced:           reducedMemo,
		isNarrow:          isNarrowMemo,
	}

	root.Children(func() {
		body := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(16),
		).Disabled(ownDisabledMemo)
		body.Children(func() {
			ui.DynamicOn(activeStateMemo.Get, func(st *State) {
				mountStatePanel(env, st)
			})
		})
	})
	return root
}

func mountStatePanel(env *panelEnv, st *State) {
	st.ensureSignals()
	st.boundCtx = env.c
	ui.OnCleanup(func() {
		if st.boundCtx == env.c {
			st.boundCtx = nil
		}
		st.searchEl = ui.Element{}
		st.jsonCloseEl = ui.Element{}
	})

	// Prune recorders for removed items whenever the item slot list changes.
	ui.WatchFunc(func() []rowSlotKey {
		return env.meta.Get().slotKeys
	}, func(keys, _ []rowSlotKey) {
		st.pruneRecorders(keys)
	}, slices.Equal)

	// Cancel active capture when the panel becomes disabled.
	ui.Watch(env.hostDisabled.Get, func(dis, _ bool) {
		if dis {
			st.CancelAll()
		}
	})

	filteredMemo := ui.NewMemoFunc(func() filteredSnapshot {
		meta := env.meta.Get()
		d := meta.data
		q, compactQ := keybindingscore.NormalizeQuery(st.Query())
		plat := env.readPlatform()

		var grouped keybindingscore.GroupIndex
		groupOrder, groupMap, matchedTotal := keybindingscore.GroupFilteredFunc(
			&grouped,
			d.Groups,
			func(g Group) (string, string, []string) { return g.ID, g.Title, g.SearchTerms },
			len(d.Items),
			func(i int) string { return d.Items[i].Group },
			func(i int, groupTitle string, groupTerms []string) bool {
				return matchesQueryNormalized(d.Items[i], groupTitle, groupTerms, plat, q, compactQ)
			},
		)

		groupRowKeys := make(map[string][]string, len(groupOrder))
		byRowKey := make(map[string]rowEntry, matchedTotal)
		nonEmptyOrder := make([]string, 0, len(groupOrder))
		for _, gid := range groupOrder {
			indices := grouped.Indices(gid)
			if len(indices) == 0 {
				continue
			}
			nonEmptyOrder = append(nonEmptyOrder, gid)
			keys := make([]string, len(indices))
			for pos, idx := range indices {
				item := d.Items[idx]
				invalid := meta.invalidRow[idx]
				rk := rowKeyFor(item, idx, invalid)
				keys[pos] = rk
				byRowKey[rk] = rowEntry{
					item:    item,
					slotKey: meta.slotKeys[idx],
					invalid: invalid,
					itemIdx: idx,
					pos:     pos,
				}
			}
			groupRowKeys[gid] = keys
		}

		return filteredSnapshot{
			groupOrder:   nonEmptyOrder,
			groupMap:     groupMap,
			groupRowKeys: groupRowKeys,
			byRowKey:     byRowKey,
			matchedTotal: matchedTotal,
		}
	}, nil)

	renderHeaderAndToolbar(env, st, filteredMemo)
	renderList(env, st, filteredMemo)
	renderAddDialog(env, st)
	renderJSONDialog(env, st)
}

func rowKeyFor(item Item, idx int, invalid bool) string {
	if invalid {
		return fmt.Sprintf("anon:%d", idx)
	}
	return "id:" + item.ID
}

func buildScopeOptions(scopes []ScopeOption) []picker.SelectOption {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]picker.SelectOption, len(scopes))
	for i, sc := range scopes {
		label := sc.Label
		if label == "" {
			label = sc.ID
		}
		out[i] = picker.SelectOption{
			ID:          sc.ID,
			Label:       label,
			Description: sc.Description,
		}
	}
	return out
}

func buildGroupOptions(groups []Group) []picker.SelectOption {
	if len(groups) == 0 {
		return nil
	}
	out := make([]picker.SelectOption, len(groups))
	for i, g := range groups {
		label := g.Title
		if label == "" {
			label = g.ID
		}
		out[i] = picker.SelectOption{
			ID:    g.ID,
			Label: label,
		}
	}
	return out
}

func kbTextIn(c *ui.Context, key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "keybindings"+key, nil)
}

func renderHeaderAndToolbar(env *panelEnv, st *State, filteredMemo *ui.Memo[filteredSnapshot]) {
	c := env.c
	ownerCheck := func() any { return env.activeState.Peek() }

	headingMemo := ui.NewMemo(func() string {
		if h := env.readHeading(); h != "" {
			return h
		}
		return kbTextIn(c, "PageHeading")
	})

	summaryMemo := ui.NewMemo(func() string {
		meta := env.meta.Get()
		f := filteredMemo.Get()
		loc := i18n.ResolveLocaleIn(c)
		var summary string
		if strings.TrimSpace(st.Query()) != "" {
			summary = i18n.TextFor(loc, "keybindingsFilteredCount", map[string]any{
				"matched": f.matchedTotal,
				"total":   len(meta.data.Items),
			})
		} else {
			summary = i18n.TextFor(loc, "keybindingsTotalCount", map[string]any{
				"count": len(meta.data.Items),
			})
		}
		if meta.modifiedCount > 0 {
			summary += " · " + i18n.TextFor(loc, "keybindingsModifiedCount", map[string]any{
				"count": meta.modifiedCount,
			})
		}
		return summary
	})

	showResetMemo := ui.NewMemo(func() bool {
		return env.o.OnResetAll != nil && env.meta.Get().modifiedCount > 0
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
		s.Gap(8),
	).Children(func() {
		ui.Text(headingMemo).Style(
			s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Section), s.FontWeight(600), s.TextColor(tok.Text.Primary))
			}),
		)
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(summaryMemo).Style(
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
			ui.Show(showResetMemo, func() {
				ui.DynamicOn(env.isNarrow.Get, func(narrow bool) {
					resetLabel := func() string { return kbTextIn(c, "ResetModified") }
					resetBtn := button.Button(resetLabel, button.Options{
						Icon: icons.RotateCcw(),
						Style: button.Style{
							Variant:          button.Quiet,
							Size:             button.Small,
							IconOnly:         narrow,
							DisabledFunc:     env.hostDisabled.Get,
							ReduceMotionFunc: env.reduced.Get,
						},
					})
					if narrow {
						resetBtn.Style(s.Width(28), s.Height(28)).Tooltip(resetLabel)
					}
					guard := attachPressReleaseGuard(resetBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
					resetBtn.OnClick(func() {
						if !guard.AllowClick() || env.activeState.Peek() != st || env.o.OnResetAll == nil {
							return
						}
						st.CancelAll()
						env.o.OnResetAll()
						if st.searchEl.Valid() {
							st.searchEl.Focus()
						}
					})
				})
			})
		})
	})

	showAddMemo := ui.NewMemo(func() bool {
		return env.o.OnAdd != nil && !env.readHideAdd()
	})
	showJSONMemo := ui.NewMemo(func() bool {
		return !env.readHideJSON()
	})
	showActionsMemo := ui.NewMemo(func() bool {
		return showAddMemo.Get() || showJSONMemo.Get()
	})

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(10, 12),
		s.Gap(8),
		s.Dynamic(func() s.Attr {
			tok := env.tokens.Get()
			return s.Of(
				s.Radius(tok.Radius.Panel),
				s.Background(tok.Surface.Base),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(tok.Border.Base),
			)
		}),
	).Children(func() {
		// Keep a single flex container that flips axis at narrowBreakpoint so
		// SearchInput never remounts or loses focus/IME state across resizes.
		ui.Box().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(8),
			s.Dynamic(func() s.Attr {
				if env.isNarrow.Get() {
					return s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))
				}
				return s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
			}),
		).Children(func() {
			ui.Row().Style(
				s.MinWidth(0),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					if env.isNarrow.Get() {
						return s.Of(s.Width(s.Fill), s.Grow(0))
					}
					return s.Of(s.Width(s.Auto), s.Grow(1))
				}),
			).Children(func() {
				ed := input.SearchInput(st.QuerySignal(), input.SearchOptions{
					LabelFunc:        func() string { return kbTextIn(c, "SearchLabel") },
					PlaceholderFunc:  func() string { return kbTextIn(c, "SearchPlaceholder") },
					ClearLabelFunc:   func() string { return kbTextIn(c, "ClearSearch") },
					DisabledFunc:     env.hostDisabled.Get,
					ReduceMotionFunc: env.reduced.Get,
				})
				st.searchEl = ed.Element
			})

			ui.Show(showActionsMemo, func() {
				ui.Row().Style(
					s.NoShrink(true),
					s.Wrap(true),
					s.Align(s.Center),
					s.Gap(8),
					s.Dynamic(func() s.Attr {
						if env.isNarrow.Get() {
							return s.Of(s.Width(s.Fill), s.Justify(s.SpaceBetween))
						}
						return s.Of(s.Width(s.Auto), s.Justify(s.Start))
					}),
				).Children(func() {
					ui.Show(showAddMemo, func() {
						addBtn := button.Button(func() string { return kbTextIn(c, "AddKeybinding") }, button.Options{
							Icon: icons.Plus(),
							Style: button.Style{
								Variant:          button.Neutral,
								DisabledFunc:     env.hostDisabled.Get,
								ReduceMotionFunc: env.reduced.Get,
							},
						})
						guard := attachPressReleaseGuard(addBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
						addBtn.OnClick(func() {
							if !guard.AllowClick() || env.activeState.Peek() != st {
								return
							}
							d := env.data.Peek()
							st.OpenAddDialog(effectiveAddGroup("", d.Groups), effectiveAddScope("", d.Scopes))
						})
					})

					ui.Show(showJSONMemo, func() {
						jsonLabel := func() string { return kbTextIn(c, "OpenJSON") }
						jsonBtn := button.Button(jsonLabel, button.Options{
							Icon: icons.Braces(),
							Style: button.Style{
								Variant:          button.Neutral,
								IconOnly:         true,
								DisabledFunc:     env.hostDisabled.Get,
								ReduceMotionFunc: env.reduced.Get,
							},
						}).Tooltip(jsonLabel)
						jsonBtn.Style(
							s.Dynamic(func() s.Attr {
								tok := env.tokens.Get()
								return s.Of(
									s.Background(tok.Surface.Base),
									s.BorderColor(tok.Border.Base),
									s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Border.Base)),
									s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Border.Base)),
									s.Focused(s.Background(tok.Surface.Hover), s.BorderColor(tok.Border.Base)),
								)
							}),
						)
						guard := attachPressReleaseGuard(jsonBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
						jsonBtn.OnClick(func() {
							if !guard.AllowClick() || env.activeState.Peek() != st {
								return
							}
							st.OpenJSONDialog()
						})
					})
				})
			})
		})
	})
}

func renderList(env *panelEnv, st *State, filteredMemo *ui.Memo[filteredSnapshot]) {
	c := env.c
	ownerCheck := func() any { return env.activeState.Peek() }

	emptyMemo := ui.NewMemo(func() bool {
		return filteredMemo.Get().matchedTotal == 0
	})
	hasQueryMemo := ui.NewMemo(func() bool {
		return st.Query() != ""
	})
	groupOrderMemo := ui.NewMemoFunc(func() []string {
		return filteredMemo.Get().groupOrder
	}, slices.Equal)

	ui.Show(emptyMemo, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(10),
			s.Padding(36, 20),
			s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				return s.Of(
					s.Radius(tok.Radius.Panel),
					s.Background(tok.Surface.Base),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(tok.Border.Base),
				)
			}),
		).Children(func() {
			ui.Icon(icons.Keyboard()).AccessHidden(true).Style(
				s.Width(24),
				s.Height(24),
				s.Dynamic(func() s.Attr {
					return s.TextColor(env.tokens.Get().Text.Muted)
				}),
			)
			ui.Text(func() string { return kbTextIn(c, "EmptyTitle") }).Style(
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.TextColor(tok.Text.Primary))
				}),
			)
			ui.Text(func() string { return kbTextIn(c, "EmptyHint") }).Style(
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
			ui.Show(hasQueryMemo, func() {
				clearBtn := button.Button(func() string { return kbTextIn(c, "ClearSearch") }, button.Options{
					Style: button.Style{
						Variant:          button.Neutral,
						Size:             button.Small,
						DisabledFunc:     env.hostDisabled.Get,
						ReduceMotionFunc: env.reduced.Get,
					},
				})
				guard := attachPressReleaseGuard(clearBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
				clearBtn.OnClick(func() {
					if !guard.AllowClick() || env.activeState.Peek() != st {
						return
					}
					st.SetQuery("")
					if st.searchEl.Valid() {
						st.searchEl.Focus()
					}
				})
			})
		})
	}, func() {
		scroll := ui.ScrollView().
			TrackScroll(st.Scroll()).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(0, 0, 4, 0),
				s.Gap(20),
				s.Dynamic(func() s.Attr {
					mh := env.readMaxListHeight()
					if mh == 0 {
						return s.MaxHeight(defaultListHeight)
					}
					if mh > 0 {
						return s.MaxHeight(mh)
					}
					return s.MaxHeight(s.Auto)
				}),
			)
		scroll.Children(func() {
			ui.For(groupOrderMemo, func(gid string) string { return gid }, func(groupID string) {
				renderGroup(env, st, filteredMemo, groupID)
			})
		})
	})
}

func renderGroup(env *panelEnv, st *State, filteredMemo *ui.Memo[filteredSnapshot], groupID string) {
	rowKeysMemo := ui.NewMemoFunc(func() []string {
		return filteredMemo.Get().groupRowKeys[groupID]
	}, slices.Equal)
	groupTitleMemo := ui.NewMemo(func() string {
		g := filteredMemo.Get().groupMap[groupID]
		if g.Title != "" {
			return g.Title
		}
		return groupID
	})
	hasGroupTitleMemo := ui.NewMemo(func() bool {
		return groupTitleMemo.Get() != ""
	})
	countTextMemo := ui.NewMemo(func() string {
		return fmt.Sprint(len(rowKeysMemo.Get()))
	})

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(8),
	).Children(func() {
		ui.Show(hasGroupTitleMemo, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					padX := float32(18)
					if env.isNarrow.Get() {
						padX = 14
					}
					return s.Padding(0, padX)
				}),
			).Children(func() {
				ui.Text(groupTitleMemo).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.ReadingSize), s.FontWeight(600), s.TextColor(tok.Text.Primary))
					}),
				)
				ui.Text(countTextMemo).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			})
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				return s.Of(
					s.Radius(tok.Radius.Panel),
					s.Background(tok.Surface.Base),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(tok.Border.Base),
				)
			}),
		).Children(func() {
			ui.For(rowKeysMemo, func(rk string) string { return rk }, func(rowKey string) {
				renderRow(env, st, filteredMemo, rowKey)
			})
		})
	})
}

type staleConflictKey struct {
	active       bool
	stale        bool
	cand         shortcut.Chord
	pendingID    string
	pendingScope string
}

func renderRow(env *panelEnv, st *State, filteredMemo *ui.Memo[filteredSnapshot], rowKey string) {
	c := env.c
	ownerCheck := func() any { return env.activeState.Peek() }

	entryMemo := ui.NewMemoFunc(func() rowEntry {
		return filteredMemo.Get().byRowKey[rowKey]
	}, nil)

	initEntry := ui.Untrack(entryMemo.Get)
	rec := st.rowRecorder(initEntry.slotKey)
	scopeSig := ui.NewSignal(initEntry.item.Scope)

	// Keep per-row chord and scope signals synced when host data changes.
	ui.Watch(func() shortcut.Chord {
		return entryMemo.Get().item.Chord
	}, func(next, _ shortcut.Chord) {
		rec.chordSig.Set(next)
	})
	ui.Watch(func() string {
		return entryMemo.Get().item.Scope
	}, func(next, _ string) {
		scopeSig.Set(next)
	})

	chordReadOnlyMemo := ui.NewMemo(func() bool {
		return env.hostDisabled.Get() || entryMemo.Get().invalid || env.o.OnChordChange == nil
	})
	scopeDisabledMemo := ui.NewMemo(func() bool {
		return env.hostDisabled.Get() || entryMemo.Get().invalid || env.o.OnScopeChange == nil
	})

	// Cancel stale pending conflicts if the host removed or changed the conflicting item.
	ui.Watch(func() staleConflictKey {
		e := entryMemo.Get()
		bi := env.meta.Get().bindingIndex
		pending, ok := rec.state.Conflict()
		cand := rec.state.Candidate()
		ro := chordReadOnlyMemo.Get()
		if !ok {
			return staleConflictKey{}
		}
		cur := bi.FirstConflict(cand, e.item.ID, e.item.Scope)
		stale := ro || cur == nil || cur.ID != pending.ID || cur.Scope != pending.Scope
		return staleConflictKey{
			active:       true,
			stale:        stale,
			cand:         cand,
			pendingID:    pending.ID,
			pendingScope: pending.Scope,
		}
	}, func(k, _ staleConflictKey) {
		if k.active && k.stale {
			rec.state.Cancel()
		}
	})

	handleChordChange := func(detail shortcut.ChangeDetail) {
		if env.probe.SyncDisabled() || chordReadOnlyMemo.Peek() || env.activeState.Peek() != st {
			rec.chordSig.Set(entryMemo.Peek().item.Chord)
			return
		}
		curItem := entryMemo.Peek().item
		if detail.Reason == shortcut.ChangeReset && !env.readReplace() {
			if conflicts := FindConflicts(env.data.Peek().Items, curItem.ID, curItem.Scope, detail.Current, env.o.ScopesOverlap); len(conflicts) > 0 {
				rec.chordSig.Set(curItem.Chord)
				if env.o.OnConflict != nil {
					env.o.OnConflict(curItem.ID, conflicts[0])
				}
				return
			}
		}
		env.o.OnChordChange(curItem.ID, detail)
	}

	handleScopeChange := func(nextScope string) {
		curItem := entryMemo.Peek().item
		if env.probe.SyncDisabled() || scopeDisabledMemo.Peek() || env.activeState.Peek() != st {
			scopeSig.Set(curItem.Scope)
			return
		}
		if nextScope == curItem.Scope {
			return
		}
		items := env.data.Peek().Items
		if idx := keybindingscore.FindNewScopeConflict(len(items), curItem.ID, curItem.Scope, nextScope, toCoreChord(curItem.Chord), env.o.ScopesOverlap, func(i int) (string, string, keybindingscore.Chord) {
			other := items[i]
			return other.ID, other.Scope, toCoreChord(other.Chord)
		}); idx >= 0 {
			scopeSig.Set(curItem.Scope)
			if env.o.OnConflict != nil {
				env.o.OnConflict(curItem.ID, items[idx])
			}
			return
		}
		rec.state.Cancel()
		env.o.OnScopeChange(curItem.ID, nextScope)
	}

	recOpts := shortcut.RecorderOptions{
		BindingIDFunc: func() string {
			e := entryMemo.Get()
			if e.invalid {
				return ""
			}
			return e.item.ID
		},
		ScopeFunc:          func() string { return entryMemo.Get().item.Scope },
		LabelFunc:          func() string { return entryMemo.Get().item.Title },
		PlatformFunc:       env.readPlatform,
		Compact:            true,
		AutoHideActions:    true,
		HideConflictBanner: true,
		HideActionButtons:  true,
		DisabledFunc: func() bool {
			return chordReadOnlyMemo.Get() || env.probe.SyncDisabled()
		},
		Clearable:        true,
		HasResetFunc:     func() bool { return !entryMemo.Get().item.Custom },
		ResetValueFunc:   func() shortcut.Chord { return entryMemo.Get().item.Default },
		ReduceMotionFunc: env.reduced.Get,
		BindingIndexFunc: func() *shortcut.BindingIndex { return env.meta.Get().bindingIndex },
		ScopesOverlap:    env.o.ScopesOverlap,
		OnChange:         handleChordChange,
	}

	whenChoicesMemo := ui.NewMemoFunc(func() []picker.SelectOption {
		return env.meta.Get().whenChoices
	}, nil)
	hasWhenChoicesMemo := ui.NewMemo(func() bool {
		return len(whenChoicesMemo.Get()) > 0
	})
	hasScopeTextMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().item.Scope != ""
	})
	isCustomMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().item.Custom
	})

	row := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			tok := env.tokens.Get()
			narrow := env.isNarrow.Get()
			padX, padY, rowGap := float32(18), float32(7), float32(6)
			if narrow {
				padX, padY, rowGap = 14, 9, 7
			}
			attrs := []s.Attr{
				s.Padding(padY, padX),
				s.Gap(rowGap),
			}
			if entryMemo.Get().pos > 0 {
				attrs = append(attrs,
					s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
					s.BorderColor(tok.Border.Hairline),
				)
			} else {
				attrs = append(attrs, s.BorderWidth(0, 0, 0, 0))
			}
			if !narrow && !rec.state.HasConflict() {
				attrs = append(attrs, s.Background(s.Color{}), s.Hover(s.Background(tok.Surface.Hover)))
			} else {
				attrs = append(attrs, s.Background(s.Color{}))
			}
			return s.Of(attrs...)
		}),
	)

	renderTitleContent := func() {
		ui.Text(func() string { return entryMemo.Get().item.Title }).Style(
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.TextColor(tok.Text.Primary))
			}),
		)
		ui.Show(isCustomMemo, func() {
			ui.Box().Style(
				s.NoShrink(true),
				s.Padding(1, 6),
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(
						s.Radius(tok.Radius.Small),
						s.Background(tok.Surface.Inset),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Hairline),
					)
				}),
			).Children(func() {
				ui.Text(func() string { return kbTextIn(c, "CustomBadge") }).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
					}),
				)
			})
		})
	}

	renderWhenSelect := func() {
		ui.Show(hasWhenChoicesMemo, func() {
			sel := picker.Select(scopeSig, whenChoicesMemo, picker.SelectOptions{
				Variant:          picker.SelectMinimal,
				LabelFunc:        func() string { return entryMemo.Get().item.Title + " " + kbTextIn(c, "WhenLabel") },
				DisabledFunc:     scopeDisabledMemo.Get,
				ReduceMotionFunc: env.reduced.Get,
				OnChange: func() {
					handleScopeChange(scopeSig.Peek())
				},
			})
			sel.Tooltip(func() string {
				return kbTextIn(c, "WhenLabel") + ": " + entryMemo.Get().item.Scope
			}).Style(
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(
						s.Font(tok.Typography.MonoFont),
						s.FontSize(tok.Typography.Micro),
						s.Radius(tok.Radius.Small),
						s.Background(tok.Surface.Inset),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Hairline),
						s.TextColor(tok.Text.Muted),
						s.Hover(
							s.Background(tok.Surface.Hover),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Control),
							s.TextColor(tok.Text.Primary),
						),
						s.FocusWithin(
							s.Background(tok.Surface.Hover),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Control),
							s.TextColor(tok.Text.Primary),
						),
					)
				}),
			)
		}, func() {
			ui.Show(hasScopeTextMemo, func() {
				ui.Box().Tooltip(func() string {
					return kbTextIn(c, "WhenLabel") + ": " + entryMemo.Get().item.Scope
				}).Style(
					s.NoShrink(true),
					s.Padding(1, 5),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.Radius(tok.Radius.Small),
							s.Background(tok.Surface.Inset),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Hairline),
						)
					}),
				).Children(func() {
					ui.Text(func() string { return entryMemo.Get().item.Scope }).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := env.tokens.Get()
							return s.Of(
								s.Font(tok.Typography.MonoFont),
								s.FontSize(tok.Typography.Micro),
								s.TextColor(tok.Text.Muted),
							)
						}),
					)
				})
			})
		})
	}

	rowHovered := ui.NewSignal(false)
	row.OnHover(func(in bool) { rowHovered.Set(in) })

	renderControl := func() {
		shortcut.Recorder(rec.chordSig, &rec.state, recOpts)
	}

	showDesktopResetMemo := ui.NewMemo(func() bool {
		if chordReadOnlyMemo.Get() || rec.state.Recording() {
			return false
		}
		it := entryMemo.Get().item
		return !it.Custom && !it.Chord.Equal(it.Default)
	})
	showDesktopClearMemo := ui.NewMemo(func() bool {
		if chordReadOnlyMemo.Get() || rec.state.Recording() {
			return false
		}
		if entryMemo.Get().item.Chord.IsZero() {
			return false
		}
		return rowHovered.Get() || row.FocusWithin()
	})

	renderDesktopControl := func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Show(showDesktopResetMemo, func() {
				resetLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutReset", nil) }
				btn := button.Button(resetLabel, button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						IconOnly:         true,
						DisabledFunc:     chordReadOnlyMemo.Get,
						ReduceMotionFunc: env.reduced.Get,
					},
				}).Tooltip(resetLabel).Style(
					s.NoShrink(true),
					s.Width(26),
					s.Height(26),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.TextColor(tok.Text.Muted),
							s.Hover(s.TextColor(tok.Text.Primary)),
							s.Focused(s.TextColor(tok.Text.Primary)),
						)
					}),
				)
				guard := attachPressReleaseGuard(btn, env.probe, chordReadOnlyMemo.Peek, env.readStateOwner)
				btn.OnClick(func() {
					if !guard.AllowClick() || ui.Untrack(env.activeState.Get) != st {
						return
					}
					curItem := entryMemo.Peek().item
					rec.state.Cancel()
					handleChordChange(shortcut.ChangeDetail{
						ID:       curItem.ID,
						Scope:    curItem.Scope,
						Previous: curItem.Chord,
						Current:  curItem.Default,
						Reason:   shortcut.ChangeReset,
					})
				})
			})
			ui.Show(showDesktopClearMemo, func() {
				clearLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutClear", nil) }
				btn := button.Button(clearLabel, button.Options{
					Icon: icons.X(),
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						IconOnly:         true,
						DisabledFunc:     chordReadOnlyMemo.Get,
						ReduceMotionFunc: env.reduced.Get,
					},
				}).Tooltip(clearLabel).Style(
					s.NoShrink(true),
					s.Width(26),
					s.Height(26),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.TextColor(tok.Text.Muted),
							s.Hover(s.TextColor(tok.Text.Primary)),
							s.Focused(s.TextColor(tok.Text.Primary)),
						)
					}),
				)
				guard := attachPressReleaseGuard(btn, env.probe, chordReadOnlyMemo.Peek, env.readStateOwner)
				btn.OnClick(func() {
					if !guard.AllowClick() || ui.Untrack(env.activeState.Get) != st {
						return
					}
					curItem := entryMemo.Peek().item
					rec.state.Cancel()
					handleChordChange(shortcut.ChangeDetail{
						ID:       curItem.ID,
						Scope:    curItem.Scope,
						Previous: curItem.Chord,
						Reason:   shortcut.ChangeCleared,
					})
				})
			})
			renderControl()
		})
	}

	showNarrowActionsMemo := ui.NewMemo(func() bool {
		if chordReadOnlyMemo.Get() || rec.state.Recording() {
			return false
		}
		it := entryMemo.Get().item
		return (!it.Custom && !it.Chord.Equal(it.Default)) || !it.Chord.IsZero()
	})
	showNarrowResetMemo := ui.NewMemo(func() bool {
		it := entryMemo.Get().item
		return !it.Custom && !it.Chord.Equal(it.Default)
	})
	showNarrowClearMemo := ui.NewMemo(func() bool {
		return !entryMemo.Get().item.Chord.IsZero()
	})
	hasConflictMemo := ui.NewMemo(rec.state.HasConflict)

	row.Children(func() {
		ui.DynamicOn(env.isNarrow.Get, func(narrow bool) {
			if narrow {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.Gap(8),
				).Children(func() {
					ui.Row().Style(
						s.Grow(1),
						s.MinWidth(0),
						s.Wrap(true),
						s.Align(s.Center),
						s.Gap(6),
					).Children(renderTitleContent)
					renderControl()
				})

				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.Gap(8),
				).Children(func() {
					ui.Row().Style(
						s.Grow(1),
						s.MinWidth(0),
						s.Wrap(true),
						s.Align(s.Center),
						s.Gap(6),
					).Children(renderWhenSelect)

					ui.Show(showNarrowActionsMemo, func() {
						ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(2)).Children(func() {
							ui.Show(showNarrowResetMemo, func() {
								resetLabel := func() string { return kbTextIn(c, "ResetModified") }
								btn := button.Button(resetLabel, button.Options{
									Icon: icons.RotateCcw(),
									Style: button.Style{
										Variant:          button.Quiet,
										Size:             button.Small,
										IconOnly:         true,
										DisabledFunc:     chordReadOnlyMemo.Get,
										ReduceMotionFunc: env.reduced.Get,
									},
								}).Tooltip(resetLabel).Style(
									s.Width(28),
									s.Height(28),
									s.Dynamic(func() s.Attr {
										tok := env.tokens.Get()
										return s.Of(
											s.TextColor(tok.Text.Muted),
											s.Hover(s.TextColor(tok.Text.Primary)),
											s.Focused(s.TextColor(tok.Text.Primary)),
										)
									}),
								)
								guard := attachPressReleaseGuard(btn, env.probe, chordReadOnlyMemo.Peek, ownerCheck)
								btn.OnClick(func() {
									if !guard.AllowClick() || env.activeState.Peek() != st {
										return
									}
									curItem := entryMemo.Peek().item
									rec.state.Cancel()
									handleChordChange(shortcut.ChangeDetail{
										ID:       curItem.ID,
										Scope:    curItem.Scope,
										Previous: curItem.Chord,
										Current:  curItem.Default,
										Reason:   shortcut.ChangeReset,
									})
								})
							})
							ui.Show(showNarrowClearMemo, func() {
								clearLabel := func() string { return kbTextIn(c, "ClearBinding") }
								btn := button.Button(clearLabel, button.Options{
									Icon: icons.X(),
									Style: button.Style{
										Variant:          button.Quiet,
										Size:             button.Small,
										IconOnly:         true,
										DisabledFunc:     chordReadOnlyMemo.Get,
										ReduceMotionFunc: env.reduced.Get,
									},
								}).Tooltip(clearLabel).Style(
									s.Width(28),
									s.Height(28),
									s.Dynamic(func() s.Attr {
										tok := env.tokens.Get()
										return s.Of(
											s.TextColor(tok.Text.Muted),
											s.Hover(s.TextColor(tok.Text.Primary)),
											s.Focused(s.TextColor(tok.Text.Primary)),
										)
									}),
								)
								guard := attachPressReleaseGuard(btn, env.probe, chordReadOnlyMemo.Peek, ownerCheck)
								btn.OnClick(func() {
									if !guard.AllowClick() || env.activeState.Peek() != st {
										return
									}
									curItem := entryMemo.Peek().item
									rec.state.Cancel()
									handleChordChange(shortcut.ChangeDetail{
										ID:       curItem.ID,
										Scope:    curItem.Scope,
										Previous: curItem.Chord,
										Reason:   shortcut.ChangeCleared,
									})
								})
							})
						})
					})
				})
			} else {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.Gap(12),
				).Children(func() {
					ui.Row().Style(
						s.Grow(1),
						s.Basis(0),
						s.MinWidth(0),
						s.Wrap(true),
						s.Align(s.Center),
						s.Gap(8),
					).Children(func() {
						ui.Row().Style(s.MinWidth(176), s.Align(s.Center), s.Gap(6)).Children(renderTitleContent)
						renderWhenSelect()
					})
					renderDesktopControl()
				})
			}
		})

		ui.Show(hasConflictMemo, func() {
			shortcut.ConflictBanner(rec.chordSig, &rec.state, recOpts)
		})
	})
}
