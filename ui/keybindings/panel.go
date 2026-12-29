package keybindings

import (
	"slices"
	"strconv"
	"strings"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	rows          map[string]*rowEntry
	rowKeys       []string
	whenChoices   []picker.SelectOption
	hasEmptyScope bool
	groupChoices  []picker.SelectOption
	bindingIndex  *shortcut.BindingIndex
	modifiedCount int
}

type rowEntry struct {
	item    *Item
	slotKey rowSlotKey
	invalid bool
}

type filteredSnapshot struct {
	groupOrder   []string
	groupMap     map[string]Group
	groupRowKeys map[string][]string
	first        map[string]bool
	matchedTotal int
}

type panelEnv struct {
	c           *ui.Context
	root        ui.Element
	tokens      ui.Reader[*theme.Tokens]
	effDisabled ui.Reader[bool]
	disSentinel ui.Element
	disGen      uint64
	o           Options
	data        *ui.Memo[*Data]
	meta        *ui.Memo[*dataMeta]
	isNarrow    *ui.Memo[bool]
}

func (env *panelEnv) disabledNow() bool {
	if !env.root.Valid() {
		return true
	}
	if env.disSentinel.Valid() {
		return paintutil.DisabledNow(env.root, env.disSentinel)
	}
	return env.effDisabled.Peek()
}

func bindButtonClick(btn ui.Element, env *panelEnv, blocked func() bool, run func()) {
	bindPanelAction(btn, env, blocked, nil, run)
}

func sameResetTargets(before, after *dataMeta) bool {
	if before == after {
		return true
	}
	if before.modifiedCount != after.modifiedCount {
		return false
	}
	for key, row := range before.rows {
		prev := row.item
		if !prev.IsModified() {
			continue
		}
		current := after.rows[key]
		if current == nil {
			return false
		}
		next := current.item
		if prev.ID != next.ID || prev.Custom != next.Custom ||
			prev.Scope != next.Scope || !prev.Chord.Equal(next.Chord) {
			return false
		}
		// Custom bindings are deleted, so their defaults have no effect.
		if !prev.Custom && (prev.DefaultScope != next.DefaultScope || !prev.Default.Equal(next.Default)) {
			return false
		}
	}
	return true
}

func bindResetAll(btn ui.Element, env *panelEnv, st *State, returnFocus *ui.Element) {
	bindPanelAction(btn, env, nil, func() func() bool {
		before := env.meta.Peek()
		return func() bool { return sameResetTargets(before, env.meta.Peek()) }
	}, func() {
		if env.o.OnResetAll == nil {
			return
		}
		st.CancelAll()
		env.o.OnResetAll()
		if returnFocus.Valid() {
			returnFocus.Focus()
		}
	})
}

func bindPanelAction(btn ui.Element, env *panelEnv, blocked func() bool, capture func() func() bool, run func()) {
	isBlocked := func() bool {
		if !btn.Valid() || env.disabledNow() {
			return true
		}
		return blocked != nil && blocked()
	}
	rejected := mount.GuardTargetRelease(btn, func() func() bool {
		atDisGen := env.disGen
		atBlocked := isBlocked()
		var valid func() bool
		if capture != nil {
			valid = capture()
		}
		return func() bool {
			return !atBlocked && !isBlocked() && env.disGen == atDisGen && (valid == nil || valid())
		}
	})
	btn.OnClick(func() {
		if rejected() || isBlocked() {
			return
		}
		run()
	})
}

func packChord(ch shortcut.Chord) uint64 {
	return uint64(uint32(ch.Modifiers))<<32 | uint64(uint32(ch.Key))
}

func unpackChord(v uint64) shortcut.Chord {
	return shortcut.Chord{
		Modifiers: ui.Modifiers(v >> 32),
		Key:       ui.Key(v & 0xffffffff),
	}
}

// Panel renders a complete searchable keybindings settings panel with header summary,
// toolbar, grouped scrollable binding rows, inline "When" selectors, conflict banners,
// and modal dialogs for adding custom bindings and inspecting JSON overrides.
//
// Retain state across frames and call state.Reset when clearing or retiring the panel. A nil state
// uses component-local fallback state scoped to the mounted panel lifetime.
func Panel[V DataSource](state *State, data V, o Options) ui.Element {
	return mountPanel(state, data, o)
}

func mountPanel(state *State, data any, o Options) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = NewState()
		ui.OnCleanup(func() {
			st.Reset()
		})
	}
	st.ensureSignals()

	read, _ := readers.CloneSource(data, cloneData)
	dataMemo := ui.NewMemoFunc(func() *Data {
		d := read()
		return &d
	}, nil)

	metaMemo := ui.NewMemoFunc(func() *dataMeta {
		d := dataMemo.Get()
		slotKeys, invalidRow := resolveRowSlots(d.Items)
		bindings := make([]shortcut.Binding, len(d.Items))
		rows := make(map[string]*rowEntry, len(d.Items))
		keys := make([]string, len(d.Items))
		entries := make([]rowEntry, len(d.Items))
		for i := range d.Items {
			it := d.Items[i]
			keys[i] = rowKeyFor(it, i, invalidRow[i])
			entries[i] = rowEntry{item: &d.Items[i], invalid: invalidRow[i], slotKey: slotKeys[i]}
			rows[keys[i]] = &entries[i]
			bindings[i] = shortcut.Binding{
				ID:    it.ID,
				Label: it.Title,
				Scope: it.Scope,
				Chord: it.Chord,
			}
		}
		whenChoices, hasEmptyScope := buildScopeOptions(d.Scopes)
		return &dataMeta{
			data:     *d,
			slotKeys: slotKeys,
			rows:     rows, rowKeys: keys,
			whenChoices:   whenChoices,
			hasEmptyScope: hasEmptyScope,
			groupChoices:  buildGroupOptions(d.Groups),
			bindingIndex:  shortcut.IndexBindings(bindings, o.ScopesOverlap),
			modifiedCount: ModifiedCount(d.Items),
		}
	}, nil)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(16),
	)
	tokens := paintutil.ObserveTheme(root)
	effDisabled := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)

	rootSize := root.Size()
	winSize := c.Size()
	isNarrowMemo := ui.NewMemo(func() bool {
		w := o.NarrowWidth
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
		c:           c,
		root:        root,
		tokens:      tokens,
		effDisabled: effDisabled,
		disSentinel: disSentinel,
		o:           o,
		data:        dataMemo,
		meta:        metaMemo,
		isNarrow:    isNarrowMemo,
	}

	st.mountGen++
	gen := st.mountGen
	myCtx := weak.Make(c)
	st.boundCtx = myCtx
	st.releaseOnDetach = false
	ui.OnCleanup(func() {
		env.root = ui.Element{}
		env.disSentinel = ui.Element{}
		if st.mountGen == gen {
			if st.boundCtx == myCtx {
				st.boundCtx = weak.Pointer[ui.Context]{}
			}
			if st.releaseOnDetach {
				st.releaseRecorders()
			}
			st.searchEl = ui.Element{}
			st.jsonCloseEl = ui.Element{}
		}
	})

	// Prune recorders for removed items whenever the item slot list changes.
	var (
		lastSlots []rowSlotKey
		slotRev   uint64
	)
	readers.WatchUint64(func() uint64 {
		keys := metaMemo.Get().slotKeys
		if !slices.Equal(lastSlots, keys) {
			lastSlots = keys
			slotRev++
		}
		return slotRev
	}, func(_, _ uint64) {
		st.pruneRecorders(lastSlots)
	})

	// Track disabled transitions and cancel active capture when disabled.
	readers.WatchBool(effDisabled.Get, func(dis, _ bool) {
		env.disGen++
		if dis {
			st.CancelAll()
		}
	})

	query := ui.NewMemo(func() string { return strings.ToLower(strings.TrimSpace(st.Query())) })
	filteredMemo := ui.NewMemoFunc(func() *filteredSnapshot {
		meta := env.meta.Get()
		d := meta.data
		q, compactQ := keybindingscore.NormalizeQuery(query.Get())
		groupHits := make(map[string]bool)

		groupOrder, groupIndex, matchedTotal := st.grouped.GroupFiltered(
			len(d.Groups),
			func(i int) (string, string, []string) {
				g := d.Groups[i]
				return g.ID, g.Title, g.SearchTerms
			},
			len(d.Items),
			func(i int) string { return d.Items[i].Group },
			func(i int, groupTitle string, groupTerms []string) bool {
				if q == "" {
					return true
				}
				gid := d.Items[i].Group
				hit, ok := groupHits[gid]
				if !ok {
					hit = keybindingscore.MatchesQueryNormalized("", "", "", groupTitle, nil, groupTerms, nil, q, compactQ)
					groupHits[gid] = hit
				}
				return hit || matchesQueryNormalized(d.Items[i], "", nil, o.Platform, q, compactQ)
			},
		)
		groupMap := make(map[string]Group, len(groupIndex))
		for id, idx := range groupIndex {
			groupMap[id] = d.Groups[idx]
		}

		groupRowKeys := make(map[string][]string, len(groupOrder))
		first := make(map[string]bool, len(groupOrder))
		nonEmptyOrder := make([]string, 0, len(groupOrder))
		for _, gid := range groupOrder {
			indices := st.grouped.Indices(gid)
			if len(indices) == 0 {
				continue
			}
			nonEmptyOrder = append(nonEmptyOrder, gid)
			keys := make([]string, len(indices))
			for pos, idx := range indices {
				keys[pos] = meta.rowKeys[idx]
			}
			first[keys[0]] = true
			groupRowKeys[gid] = keys
		}

		return &filteredSnapshot{
			groupOrder:   nonEmptyOrder,
			groupMap:     groupMap,
			groupRowKeys: groupRowKeys,
			first:        first,
			matchedTotal: matchedTotal,
		}
	}, nil)

	root.Children(func() {
		renderHeaderAndToolbar(env, st, filteredMemo)
		renderList(env, st, filteredMemo)
		renderAddDialog(env, st)
		renderJSONDialog(env, st)
	})
	return root
}

func rowKeyFor(item Item, idx int, invalid bool) string {
	if invalid {
		return "anon:" + strconv.Itoa(idx)
	}
	return "id:" + item.ID
}

// An offered empty expression needs a nonempty ID. Escape only the
// reserved prefix so ordinary out-of-catalog values display as supplied.
func scopePickerID(scope string) string {
	if scope == "" || strings.HasPrefix(scope, ":") {
		return ":" + scope
	}
	return scope
}

func (m *dataMeta) selectedScope(scope string) string {
	if scope == "" && !m.hasEmptyScope {
		return ""
	}
	return scopePickerID(scope)
}

func pickerScope(id string) string { return strings.TrimPrefix(id, ":") }

func missingScopeLabels(selected *ui.Signal[string]) func() map[string]string {
	return func() map[string]string {
		id := selected.Get()
		if !strings.HasPrefix(id, "::") {
			return nil
		}
		return map[string]string{id: pickerScope(id)}
	}
}

func buildScopeOptions(scopes []ScopeOption) ([]picker.SelectOption, bool) {
	out := make([]picker.SelectOption, len(scopes))
	hasEmpty := false
	for i, sc := range scopes {
		hasEmpty = hasEmpty || sc.ID == ""
		label := sc.Label
		if label == "" {
			label = sc.ID
			if label == "" {
				label = "*"
			}
		}
		out[i] = picker.SelectOption{
			ID:          scopePickerID(sc.ID),
			Label:       label,
			Description: sc.Description,
		}
	}
	return out, hasEmpty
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

func kbText(c *ui.Context, key string) prop.Text {
	return i18n.Live(c, "keybindings"+key)
}

func kbTextIn(c *ui.Context, key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "keybindings"+key, nil)
}

func kbCardSurface(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(
		paintutil.PanelRadius(tokens),
		paintutil.SurfaceBase(tokens),
		paintutil.HairlineBorder(tokens),
	)
}

func kbPillSurface(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(
		s.Radius(func() float32 { return tokens.Get().Radius.Small }),
		paintutil.SurfaceInset(tokens),
		s.BorderWidth(theme.BorderWidthBase),
		paintutil.BorderHairline(tokens),
	)
}

func kbMutedActionStyle() s.Attr {
	return theme.Style(func(tok *theme.Tokens) s.Attr {
		return tok.Recipes.MutedAction
	})
}

func maxListHeightAttr(mh float32) s.Attr {
	if mh == 0 {
		return s.MaxHeight(defaultListHeight)
	}
	if mh > 0 {
		return s.MaxHeight(mh)
	}
	return s.MaxHeight(s.Auto)
}

func renderList(env *panelEnv, st *State, filteredMemo *ui.Memo[*filteredSnapshot]) {
	c := env.c

	ui.Show(func() bool {
		return filteredMemo.Get().matchedTotal == 0
	}, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Gap(10),
			s.Padding(36, 20),
			kbCardSurface(env.tokens),
		).Children(func() {
			ui.Icon(icons.Keyboard()).AccessHidden(true).Style(
				s.Width(24),
				s.Height(24),
				paintutil.MutedText(env.tokens),
			)
			ui.Text(kbText(c, "EmptyTitle")).Style(
				s.FontWeight(500),
				paintutil.PrimaryBody(env.tokens),
			)
			ui.Text(kbText(c, "EmptyHint")).Style(
				paintutil.Caption(env.tokens),
			)
			ui.Show(func() bool {
				return st.Query() != ""
			}, func() {
				clearBtn := button.Button(kbText(c, "ClearSearch"), button.Options{
					Style: button.Style{
						Variant: button.Neutral,
						Size:    button.Small,
					},
				})
				bindButtonClick(clearBtn, env, nil, func() {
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
				maxListHeightAttr(env.o.MaxListHeight),
			)
		scroll.Children(func() {
			mount.ForStrings(func() []string { return filteredMemo.Get().groupOrder }, func(groupID string) {
				renderGroup(env, st, filteredMemo, groupID)
			})
		})
	})
}

func renderGroup(env *panelEnv, st *State, filteredMemo *ui.Memo[*filteredSnapshot], groupID string) {
	groupTitleMemo := ui.NewMemo(func() string {
		g := filteredMemo.Get().groupMap[groupID]
		if g.Title != "" {
			return g.Title
		}
		return groupID
	})

	countTextMemo := ui.NewMemo(func() string {
		return strconv.Itoa(len(filteredMemo.Get().groupRowKeys[groupID]))
	})

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(8),
	).Children(func() {
		ui.Show(func() bool {
			return groupTitleMemo.Get() != ""
		}, func() {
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
					s.FontSize(func() float32 { return env.tokens.Get().Typography.ReadingSize }),
					s.FontWeight(600),
					paintutil.PrimaryText(env.tokens),
				)
				ui.Text(countTextMemo).Style(
					paintutil.Caption(env.tokens),
				)
			})
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Overflow(s.Clip),
			kbCardSurface(env.tokens),
		).Children(func() {
			mount.ForStrings(func() []string { return filteredMemo.Get().groupRowKeys[groupID] }, func(rowKey string) {
				renderRow(env, st, filteredMemo, rowKey)
			})
		})
	})
}
