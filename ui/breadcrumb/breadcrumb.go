package breadcrumb

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is a host-provided location with a stable, nonempty, unique ID. Children
// turn an ancestor into a menu of destinations instead of a link to URL. The
// final item is always the noninteractive current page, regardless of its URL.
// IDs in a destination menu must be unique throughout that menu.
type Item struct {
	ID, Label, URL string
	Icon           *ui.SVG
	Disabled       bool
	Children       []Item
}

// Options configures a path, not browsing history. Separator (or SeparatorFunc)
// defaults to a directional chevron; nonempty text (for example "/" or "·")
// replaces it. MaxItems >= 3 folds middle ancestors into one menu when the path
// exceeds that count, preserving its first item and final MaxItems-2 items.
// Zero shows all. Label names the navigation landmark; an empty label uses a
// localized default.
//
// Router (or RouterFunc) optionally routes relative path destinations to that
// *ui.Router while non-path URLs continue opening through Context.OpenURL.
// When Router is nil, inline relative links still route automatically inside an
// enclosing Router.View via native ui.Link, whereas destination menu popups
// render in an overlay layer outside Router.View and require Router (or
// RouterFunc) to push relative paths instead of calling Context.OpenURL.
type Options struct {
	Label         string
	LabelFunc     func() string
	Separator     string
	SeparatorFunc func() string
	MaxItems      int
	MaxItemsFunc  func() int
	Disabled      bool
	DisabledFunc  func() bool
	Router        *ui.Router
	RouterFunc    func() *ui.Router
}

type breadcrumbKey struct {
	ID   string
	Fold bool
	Occ  int
}

func (k breadcrumbKey) keyString() string {
	prefix := "bc:item:"
	if k.Fold {
		prefix = "bc:fold:"
	}
	if k.Occ > 0 {
		return prefix + k.ID + "\x00" + strconv.Itoa(k.Occ)
	}
	return prefix + k.ID
}

type visibleEntry struct {
	key     breadcrumbKey
	item    Item
	fold    bool
	current bool
	index   int
}

type visibleSnapshot struct {
	entries []visibleEntry
	keys    []string
	byKey   map[string]visibleEntry
}

type itemKind uint8

const (
	itemKindCurrent itemKind = iota
	itemKindMenu
	itemKindNativeLink
	itemKindRowLink
	itemKindText
)

// Breadcrumb renders native links, current-page text and optional native menus.
// Paths wrap within the host; each separator stays with the following location.
// Only the active open menu state is retained locally, never host data.
func Breadcrumb[V ui.ListValue[Item]](items V, o Options) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readItems := readers.ListOf[Item](items).Snapshot()
	readLabelRaw, _ := readers.Option(o.Label, o.LabelFunc)
	readSep, _ := readers.Option(o.Separator, o.SeparatorFunc)
	readMaxItems, _ := readers.Option(o.MaxItems, o.MaxItemsFunc)
	readDisOpt, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readRouter, _ := readers.Option(o.Router, o.RouterFunc)

	readLabel := ui.NewMemo(func() string {
		if l := readLabelRaw(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "breadcrumbLabel", nil)
	})

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
	).Role(ui.RoleNavigation).Label(readLabel.Get)
	if disOptDyn {
		root.AccessDisabled(readDisOpt)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	rootProbe := paintutil.ObserveHost(root)
	tokens := rootProbe.Tokens()
	dirReader := mount.WatchDirection(c, root)
	effectiveDisabled := ui.NewMemo(func() bool {
		return readDisOpt() || rootProbe.Get()
	})
	winHidden := c.WindowHidden()

	// Build only the visible path positions (bounded by MaxItems when folding)
	// so closed/collapsed branches do not allocate proportional to hidden depth.
	snapMemo := ui.NewMemoFunc(func() visibleSnapshot {
		raw := readItems()
		if len(raw) == 0 {
			return visibleSnapshot{}
		}
		maxItems := readMaxItems()
		capEst := len(raw)
		if maxItems >= 3 && capEst > maxItems {
			capEst = maxItems
		}
		entries := make([]visibleEntry, 0, capEst)
		keys := make([]string, 0, capEst)
		byKey := make(map[string]visibleEntry, capEst)
		counts := make(map[breadcrumbKey]int, capEst)

		loc := i18n.ResolveLocaleIn(c)
		for i := 0; i < len(raw); i++ {
			item := raw[i]
			fold := i == 1 && maxItems >= 3 && len(raw) > maxItems
			if fold {
				end := len(raw) - maxItems + 2
				item = Item{
					ID:       "folded",
					Label:    i18n.TextFor(loc, "breadcrumbMore", nil),
					Children: slices.Clone(raw[1:end]),
				}
				i = end - 1
			}
			baseKey := breadcrumbKey{ID: item.ID, Fold: fold}
			occ := counts[baseKey]
			counts[baseKey] = occ + 1
			key := breadcrumbKey{ID: item.ID, Fold: fold, Occ: occ}
			ks := key.keyString()
			ve := visibleEntry{
				key:     key,
				item:    item,
				fold:    fold,
				current: i == len(raw)-1,
				index:   len(entries),
			}
			entries = append(entries, ve)
			keys = append(keys, ks)
			byKey[ks] = ve
		}
		return visibleSnapshot{entries: entries, keys: keys, byKey: byKey}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string {
		return snapMemo.Get().keys
	}, func(a, b []string) bool {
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

	// Track mounted menu open signals so opening one ancestor menu closes any
	// other open menu and hiding or disabling the path retires open popups.
	openMenus := map[string]*ui.Signal[bool]{}
	closeOthers := func(keep string) {
		for k, sig := range openMenus {
			if k != keep && sig.Peek() {
				sig.Set(false)
			}
		}
	}
	closeAll := func() {
		for _, sig := range openMenus {
			if sig.Peek() {
				sig.Set(false)
			}
		}
	}
	ui.Watch(winHidden.Get, func(hid, _ bool) {
		if hid {
			closeAll()
		}
	})
	ui.Watch(effectiveDisabled.Get, func(dis, _ bool) {
		if dis && (ui.Untrack(readDisOpt) || rootProbe.IsDisabledSync()) {
			closeAll()
		}
	})
	ui.OnCleanup(func() {
		closeAll()
		clear(openMenus)
	})

	root.Children(func() {
		ui.For(keysMemo, func(k string) string { return k }, func(rowKey string) {
			readEntry := ui.NewMemoFunc(func() visibleEntry {
				return snapMemo.Get().byKey[rowKey]
			}, nil)
			showSep := ui.NewMemo(func() bool { return readEntry.Get().index > 0 })
			readKind := func() itemKind {
				ve := readEntry.Get()
				switch {
				case ve.current:
					return itemKindCurrent
				case len(ve.item.Children) > 0:
					return itemKindMenu
				case ve.item.URL != "":
					if readRouter() == nil && isPathURL(ve.item.URL) {
						return itemKindNativeLink
					}
					return itemKindRowLink
				default:
					return itemKindText
				}
			}

			slotRow := ui.Row().Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Align(s.Center),
			)
			if disOptDyn {
				slotRow.Disabled(readDisOpt)
			} else if o.Disabled {
				slotRow.Disabled(true)
			}
			slotRow.Children(func() {
				ui.Show(showSep, func() {
					breadcrumbSeparator(readSep, tokens, dirReader)
				})

				mount.Keyed(readKind, func(kind itemKind) {
					switch kind {
					case itemKindCurrent:
						breadcrumbText(readEntry, true, tokens)
					case itemKindMenu:
						breadcrumbMenuSlot(
							c,
							rowKey,
							readEntry,
							readDisOpt,
							effectiveDisabled,
							rootProbe,
							readRouter,
							tokens,
							winHidden,
							openMenus,
							closeOthers,
							&alive,
						)
					case itemKindNativeLink:
						breadcrumbNativeLink(c, readEntry, readDisOpt, rootProbe, tokens, &alive)
					case itemKindRowLink:
						breadcrumbRowLink(c, readEntry, readDisOpt, rootProbe, readRouter, tokens, &alive)
					default:
						breadcrumbText(readEntry, false, tokens)
					}
				})
			})
		})
	})

	return root
}

func breadcrumbMenuSlot(
	c *ui.Context,
	rowKey string,
	readEntry *ui.Memo[visibleEntry],
	readDisOpt func() bool,
	effectiveDisabled ui.Reader[bool],
	rootProbe *paintutil.HostProbe,
	readRouter func() *ui.Router,
	tokens ui.Reader[*theme.Tokens],
	winHidden ui.Reader[bool],
	openMenus map[string]*ui.Signal[bool],
	closeOthers func(keep string),
	alive *bool,
) {
	openSig := ui.NewSignal(false).OwnedWrite()
	openMenus[rowKey] = openSig
	ui.OnCleanup(func() {
		if openMenus[rowKey] == openSig {
			delete(openMenus, rowKey)
		}
		if openSig.Peek() {
			openSig.Set(false)
		}
	})

	fold := ui.Untrack(readEntry.Get).fold

	itemDisabled := ui.NewMemo(func() bool {
		return readEntry.Get().item.Disabled
	})
	slotDisabled := ui.NewMemo(func() bool {
		return effectiveDisabled.Get() || itemDisabled.Get()
	})

	ui.Watch(slotDisabled.Get, func(dis, _ bool) {
		if dis && openSig.Peek() && (ui.Untrack(readDisOpt) || itemDisabled.Peek() || rootProbe.IsDisabledSync()) {
			openSig.Set(false)
		}
	})
	ui.Watch(openSig.Get, func(open, _ bool) {
		if !open {
			return
		}
		if winHidden.Peek() || ui.Untrack(readDisOpt) || itemDisabled.Peek() || rootProbe.IsDisabledSync() {
			openSig.Set(false)
			return
		}
		closeOthers(rowKey)
	})

	readItemLabel := func() string { return readEntry.Get().item.Label }
	readItemIcon := ui.NewMemo(func() *ui.SVG { return readEntry.Get().item.Icon })
	hasIcon := ui.NewMemo(func() bool { return readItemIcon.Get() != nil })

	var parts *ui.MenuParts
	if fold {
		parts = button.MenuButton(openSig, readItemLabel, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				DisabledFunc: itemDisabled.Get,
				IconOnly:     true,
				ReduceMotion: true,
			},
			Icon: icons.Ellipsis(),
		})
		parts.Trigger.Style(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.NoShrink(true),
			s.Overflow(s.Clip),
		)
	} else {
		// Keep insets inside clipped content so a narrow host never overflows.
		parts = button.MenuButton(openSig, readItemLabel, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				DisabledFunc: itemDisabled.Get,
				ReduceMotion: true,
			},
			Content: func() {
				ui.Show(hasIcon, func() {
					ui.DynamicOn(readItemIcon.Get, func(svg *ui.SVG) {
						if svg == nil {
							return
						}
						ui.Icon(svg).Style(
							s.Width(theme.IconSmall),
							s.Height(theme.IconSmall),
							s.NoShrink(true),
							s.MarginStart(theme.SpaceInline),
						).AccessHidden(true)
					})
				})
				ui.Text(readItemLabel).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Shrink(1),
					s.Dynamic(func() s.Attr {
						if hasIcon.Get() {
							return s.MarginStart(0)
						}
						return s.MarginStart(theme.SpaceInline)
					}),
				)
				ui.Icon(icons.ChevronDown()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.MarginEnd(theme.SpaceInline),
				).AccessHidden(true)
			},
		})
		parts.Trigger.Style(
			s.Padding(0),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Shrink(1),
			s.Overflow(s.Clip),
		)
		parts.Trigger.Tooltip(readItemLabel)
	}

	applyBreadcrumbFace(parts.Trigger, openSig, slotDisabled, tokens)

	// Guard trigger pointer activation against secondary-button capture and
	// zero-frame ancestor disable.
	var trigPrim bool
	parts.Trigger.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				if rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) || itemDisabled.Peek() {
					trigPrim = false
					return
				}
				trigPrim = true
			} else {
				trigPrim = false
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				trigPrim = false
			}
		case ui.PointerCancel:
			trigPrim = false
		}
	})
	_ = trigPrim

	// Dynamic destination projection: project only the visible level, track
	// active slice ancestors to reject back-edges without breaking shared DAG
	// subtrees, and encode each entry's stable path for O(depth) iterative
	// resolution with zero recursion on dispatch.
	rootGroups := func() []menupkg.MenuGroup {
		ve := readEntry.Get()
		if len(ve.item.Children) == 0 {
			return nil
		}
		dis := effectiveDisabled.Get() || ve.item.Disabled
		rootAnc := pushItemAncestor(nil, ve.item.Children)
		entries := projectLevelEntries(ve.item.Children, dis, nil, rootAnc)
		return []menupkg.MenuGroup{{ID: "destinations", Items: entries}}
	}

	var (
		openBranchID   string
		secondarySteal bool
		blockAction    bool
	)
	var rootSubmenu overlay.SubmenuSource[menupkg.MenuGroup]
	rootSubmenu = func(_, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		ve := ui.Untrack(readEntry.Get)
		if row < 0 || row >= len(ve.item.Children) {
			return nil, nil
		}
		baseDis := ui.Untrack(effectiveDisabled.Get) || ve.item.Disabled
		parent := ve.item.Children[row]
		rootAnc := pushItemAncestor(nil, ve.item.Children)
		if len(parent.Children) == 0 || hasItemAncestor(rootAnc, parent.Children) {
			return nil, nil
		}
		occ := occurrenceBefore(ve.item.Children, row, parent.ID)
		openBranchID = parent.ID
		prefix := []destStep{{id: parent.ID, occ: occ}}
		return projectBranch(parent.Children, baseDis || parent.Disabled, prefix, rootAnc)
	}

	overlay.WithSubmenuSource(parts.Trigger, rootSubmenu, func() {
		menupkg.BuildPopupNavigation(parts, rootGroups, menupkg.Options{
			LabelFunc: readItemLabel,
			Width:     240,
			OnAction: func(encodedPath string) {
				if blockAction {
					blockAction = false
					return
				}
				if !*alive || rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) {
					return
				}
				ve := ui.Untrack(readEntry.Get)
				if ve.item.Disabled {
					return
				}
				if target, ok := resolveBreadcrumbDestination(ve.item.Children, encodedPath); ok && target != "" {
					breadcrumbOpenURL(c, ui.Untrack(readRouter), target)
				}
			},
		}, true, func(panel ui.Element, _ bool) {
			panel.ObserveInput(func(ev ui.InputEvent) {
				if !*alive {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					blockAction = false
					secondarySteal = ev.Button != 0
				case ui.InputPointerUp:
					if ev.Button == 0 && secondarySteal {
						secondarySteal = false
						blockAction = true
						c.Post(func() {
							if *alive {
								blockAction = false
							}
						})
					}
				case ui.InputKeyDown:
					secondarySteal = false
					blockAction = false
				}
			})

			// When a host update removes the currently open expandable branch
			// while this root panel stays open, restore keyboard focus to the
			// surviving root panel so keyboard navigation continues cleanly.
			hasBranch := func(items []Item, id string) bool {
				for _, it := range items {
					if it.ID == id && len(it.Children) > 0 && !it.Disabled {
						return true
					}
				}
				return false
			}
			ui.OnCleanup(func() {
				openBranchID = ""
				secondarySteal = false
				blockAction = false
			})
			ui.Effect(func() {
				next := readEntry.Get()
				if openBranchID != "" && !hasBranch(next.item.Children, openBranchID) {
					openBranchID = ""
					if openSig.Peek() && panel.Valid() && !ui.Untrack(panel.FocusWithin) {
						panel.Focus(ui.FocusOptions{PreventScroll: true})
					}
				}
			})
		})
	})
}

func applyBreadcrumbFace(el ui.Element, open ui.Reader[bool], disabled ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) {
	el.DimDisabled(false).Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		dis := disabled != nil && disabled.Get()
		isOpen := open != nil && open.Get() && !dis

		bg := s.Transparent
		fg := tok.Text.Muted
		if isOpen {
			bg = tok.Surface.Hover
			fg = tok.Text.Primary
		}
		cursor := s.CursorPointer
		if dis {
			cursor = s.CursorDefault
		}
		return s.Of(
			s.Background(bg),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.TextColor(fg),
			s.FontSize(tok.Typography.Body),
			s.FontWeight(400),
			s.Radius(tok.Radius.Control),
			s.Cursor(cursor),
			s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
			s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
			s.FocusVisible(s.Background(tok.Surface.Hover), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
			s.Disabled(
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
			),
		)
	}))
}

func breadcrumbRowLink(
	c *ui.Context,
	readEntry *ui.Memo[visibleEntry],
	readDisOpt func() bool,
	rootProbe *paintutil.HostProbe,
	readRouter func() *ui.Router,
	tokens ui.Reader[*theme.Tokens],
	alive *bool,
) {
	readItemLabel := func() string { return readEntry.Get().item.Label }
	itemDisabled := ui.NewMemo(func() bool { return readEntry.Get().item.Disabled })
	readItemIcon := ui.NewMemo(func() *ui.SVG { return readEntry.Get().item.Icon })
	hasIcon := ui.NewMemo(func() bool { return readItemIcon.Get() != nil })

	// Native row with RoleLink retains Enter activation and Space scrolling
	// while sharing the exact pill face and wrapped multi-line target geometry.
	el := ui.Row().
		Role(ui.RoleLink).
		Label(readItemLabel).
		Focusable().
		Disabled(itemDisabled.Get).
		Style(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(button.Small.Height()),
			s.PaddingX(theme.SpaceInline),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		)
	applyBreadcrumbFace(el, nil, itemDisabled, tokens)

	var (
		primaryDown    bool
		releaseBlocked bool
	)
	el.OnKey(func(ui.KeyEvent) bool {
		releaseBlocked = false
		return false
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				primaryDown = true
				releaseBlocked = false
			} else {
				primaryDown = false
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				stale := !primaryDown || rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) || itemDisabled.Peek()
				primaryDown = false
				if stale {
					releaseBlocked = true
					c.Post(func() {
						if *alive {
							releaseBlocked = false
						}
					})
				}
			}
		case ui.PointerCancel:
			primaryDown = false
			releaseBlocked = false
		}
	})
	el.OnClick(func() {
		if releaseBlocked {
			releaseBlocked = false
			return
		}
		if rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) || itemDisabled.Peek() {
			return
		}
		target := ui.Untrack(readEntry.Get).item.URL
		if target == "" {
			return
		}
		breadcrumbOpenURL(c, ui.Untrack(readRouter), target)
	})

	el.Children(func() {
		ui.Show(hasIcon, func() {
			ui.DynamicOn(readItemIcon.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
				).AccessHidden(true)
			})
		})
		ui.Text(readItemLabel).Style(s.MinWidth(0))
	})
}

func breadcrumbNativeLink(
	c *ui.Context,
	readEntry *ui.Memo[visibleEntry],
	readDisOpt func() bool,
	rootProbe *paintutil.HostProbe,
	tokens ui.Reader[*theme.Tokens],
	alive *bool,
) {
	readURL := ui.NewMemo(func() string { return readEntry.Get().item.URL })
	readItemLabel := func() string { return readEntry.Get().item.Label }
	itemDisabled := ui.NewMemo(func() bool { return readEntry.Get().item.Disabled })
	readItemIcon := ui.NewMemo(func() *ui.SVG { return readEntry.Get().item.Icon })

	var (
		lastEl      ui.Element
		prevFocused bool
	)
	ui.Watch(readURL.Get, func(_, _ string) {
		if lastEl.Valid() {
			prevFocused = ui.Untrack(lastEl.Focused)
		}
	})
	ui.DynamicOn(readURL.Get, func(target string) {
		restoreFocus := prevFocused
		prevFocused = false
		suppressRelease := ui.NewSignal(false).OwnedWrite()
		el := ui.Link(readItemLabel, target).
			Label(readItemLabel).
			Disabled(func() bool { return itemDisabled.Get() || suppressRelease.Get() }).
			DimDisabled(false)
		lastEl = el

		el.Style(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(button.Small.Height()),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				padStart := theme.SpaceInline
				if readItemIcon.Get() != nil {
					padStart += theme.IconSmall + theme.SpaceInline
				}
				padV := max(float32(0), (button.Small.Height()-tok.Typography.Body*1.4)/2)
				return s.Of(
					s.PaddingTop(padV),
					s.PaddingBottom(padV),
					s.PaddingStart(padStart),
					s.PaddingEnd(theme.SpaceInline),
					s.Background(s.Transparent),
					s.TextColor(tok.Text.Muted),
					s.FontSize(tok.Typography.Body),
					s.FontWeight(400),
					s.Radius(tok.Radius.Control),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Underline(false), s.Background(tok.Surface.Hover), s.TextColor(tok.Text.Primary)),
					s.Pressed(s.Background(tok.Surface.Pressed), s.TextColor(tok.Text.Primary)),
					s.FocusVisible(s.Background(tok.Surface.Hover), s.TextColor(tok.Text.Primary)),
					s.Disabled(
						s.Underline(false),
						s.Background(s.Transparent),
						s.TextColor(tok.Disabled.Text),
						s.Cursor(s.CursorDefault),
					),
				)
			}),
		)

		var primaryDown bool
		el.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					primaryDown = true
				} else {
					primaryDown = false
				}
			case ui.PointerRelease:
				if ev.Button == 0 {
					stale := !primaryDown || rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) || itemDisabled.Peek()
					primaryDown = false
					if stale {
						suppressRelease.Set(true)
						c.Post(func() {
							if *alive {
								suppressRelease.Set(false)
							}
						})
					}
				}
			case ui.PointerCancel:
				primaryDown = false
			}
		})

		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			svg := readItemIcon.Peek()
			if svg == nil || r.W <= 0 || r.H <= 0 {
				return
			}
			tok := tokens.Peek()
			if nt := p.Theme(); nt != nil && !paintutil.MatchesNativeTheme(nt, tok) {
				tok = theme.TokensPtrFor(nt)
			}
			ink := tok.Text.Muted
			if p.Disabled() {
				ink = tok.Disabled.Text
			}
			x := r.X + theme.SpaceInline
			if mount.Direction(c, el) == ui.RightToLeft {
				x = r.X + r.W - theme.SpaceInline - theme.IconSmall
			}
			y := r.Y + (r.H-theme.IconSmall)/2
			p.Icon(svg, ui.Rect{X: x, Y: y, W: theme.IconSmall, H: theme.IconSmall}, ink)
		})

		if restoreFocus {
			el.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}

func breadcrumbText(readEntry *ui.Memo[visibleEntry], current bool, tokens ui.Reader[*theme.Tokens]) {
	readItemLabel := func() string { return readEntry.Get().item.Label }
	readItemIcon := ui.NewMemo(func() *ui.SVG { return readEntry.Get().item.Icon })
	hasIcon := ui.NewMemo(func() bool { return readItemIcon.Get() != nil })

	row := ui.Row().Style(
		s.MinWidth(0),
		s.MinHeight(button.Small.Height()),
		s.PaddingX(theme.SpaceInline),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
		s.Overflow(s.Clip),
	).Role(ui.RoleGroup).Label(readItemLabel)
	if current {
		row.Current(ui.CurrentPage)
	}
	row.Children(func() {
		ui.Show(hasIcon, func() {
			ui.DynamicOn(readItemIcon.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						col := tok.Text.Muted
						if current {
							col = tok.Text.Primary
						}
						return s.TextColor(col)
					}),
				).AccessHidden(true)
			})
		})
		ui.Text(readItemLabel).Style(
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				col, weight := tok.Text.Muted, s.Weight(400)
				if current {
					col, weight = tok.Text.Primary, s.Weight(500)
				}
				return s.Of(
					s.FontSize(tok.Typography.Body),
					s.FontWeight(weight),
					s.TextColor(col),
				)
			}),
		)
	})
}

func breadcrumbSeparator(readSep func() string, tokens ui.Reader[*theme.Tokens], dirReader ui.Reader[ui.Direction]) {
	hasText := ui.NewMemo(func() bool { return readSep() != "" })
	noText := ui.NewMemo(func() bool { return readSep() == "" })

	// Put spacing inside the separator slot so it yields width before pushing
	// controls out of a narrow breadcrumb row.
	ui.Row().Style(
		s.MinWidth(0),
		s.Shrink(1),
		s.Overflow(s.Clip),
	).AccessHidden(true).Children(func() {
		ui.Show(hasText, func() {
			ui.Text(readSep).Style(
				s.NoShrink(true),
				s.MarginEnd(theme.SpaceMicro),
				s.Dynamic(func() s.Attr { return s.TextColor(tokens.Get().Text.Muted) }),
			)
		})
		ui.Show(noText, func() {
			ui.DynamicOn(dirReader.Get, func(dir ui.Direction) {
				icon := icons.ChevronRight()
				if dir == ui.RightToLeft {
					icon = icons.ChevronLeft()
				}
				ui.Icon(icon).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.MarginEnd(theme.SpaceMicro),
					s.Dynamic(func() s.Attr { return s.TextColor(tokens.Get().Text.Muted) }),
				)
			})
		})
	})
}

func isPathURL(target string) bool {
	u, err := url.Parse(target)
	return err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == ""
}

func breadcrumbOpenURL(c *ui.Context, router *ui.Router, target string) {
	if router != nil && isPathURL(target) {
		router.Push(target)
	} else {
		c.OpenURL(target)
	}
}

// A nonempty placeholder group marks an expandable row; its live entries are
// projected lazily by the SubmenuSource only while that submenu is open.
var destinationSubmenu = []menupkg.MenuGroup{{ID: "destinations"}}

type itemAncestor struct {
	ptr  *Item
	prev *itemAncestor
}

func pushItemAncestor(prev *itemAncestor, items []Item) *itemAncestor {
	if len(items) == 0 {
		return prev
	}
	return &itemAncestor{ptr: &items[0], prev: prev}
}

func hasItemAncestor(anc *itemAncestor, items []Item) bool {
	if len(items) == 0 {
		return false
	}
	target := &items[0]
	for a := anc; a != nil; a = a.prev {
		if a.ptr == target {
			return true
		}
	}
	return false
}

type destStep struct {
	id  string
	occ int
}

func occurrenceBefore(items []Item, idx int, id string) int {
	occ := 0
	for i := 0; i < idx && i < len(items); i++ {
		if items[i].ID == id {
			occ++
		}
	}
	return occ
}

func encodeDestPath(prefix []destStep, step destStep) string {
	var b strings.Builder
	for _, st := range prefix {
		b.WriteString(strconv.Itoa(st.occ))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(len(st.id)))
		b.WriteByte(':')
		b.WriteString(st.id)
		b.WriteByte(';')
	}
	b.WriteString(strconv.Itoa(step.occ))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(len(step.id)))
	b.WriteByte(':')
	b.WriteString(step.id)
	b.WriteByte(';')
	return b.String()
}

func decodeDestPath(encoded string) ([]destStep, bool) {
	if encoded == "" {
		return nil, false
	}
	var steps []destStep
	pos := 0
	for pos < len(encoded) {
		c1 := strings.IndexByte(encoded[pos:], ':')
		if c1 <= 0 {
			return nil, false
		}
		occ, err := strconv.Atoi(encoded[pos : pos+c1])
		if err != nil || occ < 0 {
			return nil, false
		}
		pos += c1 + 1

		c2 := strings.IndexByte(encoded[pos:], ':')
		if c2 <= 0 {
			return nil, false
		}
		n, err := strconv.Atoi(encoded[pos : pos+c2])
		if err != nil || n < 0 {
			return nil, false
		}
		pos += c2 + 1

		if pos+n >= len(encoded) || encoded[pos+n] != ';' {
			return nil, false
		}
		id := encoded[pos : pos+n]
		pos += n + 1
		steps = append(steps, destStep{id: id, occ: occ})
	}
	return steps, len(steps) > 0
}

func projectLevelEntries(items []Item, disabled bool, prefix []destStep, curAnc *itemAncestor) []menupkg.Entry {
	entries := make([]menupkg.Entry, len(items))
	counts := make(map[string]int, len(items))
	for i, item := range items {
		occ := counts[item.ID]
		counts[item.ID] = occ + 1
		hasChildren := len(item.Children) > 0
		isCycle := hasChildren && hasItemAncestor(curAnc, item.Children)
		entries[i] = menupkg.Entry{
			ID:       encodeDestPath(prefix, destStep{id: item.ID, occ: occ}),
			Label:    item.Label,
			Icon:     item.Icon,
			Disabled: disabled || item.Disabled || isCycle || (item.URL == "" && !hasChildren),
		}
		if hasChildren && !isCycle {
			entries[i].Children = destinationSubmenu
		}
	}
	return entries
}

func projectBranch(items []Item, disabled bool, prefix []destStep, prevAnc *itemAncestor) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
	curAnc := pushItemAncestor(prevAnc, items)
	entries := projectLevelEntries(items, disabled, prefix, curAnc)
	nested := false
	for _, item := range items {
		if len(item.Children) > 0 && !hasItemAncestor(curAnc, item.Children) {
			nested = true
			break
		}
	}
	groups := []menupkg.MenuGroup{{ID: "destinations", Items: entries}}
	if !nested {
		return groups, nil
	}
	return groups, func(_, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		if row < 0 || row >= len(items) {
			return nil, nil
		}
		parent := items[row]
		if len(parent.Children) == 0 || hasItemAncestor(curAnc, parent.Children) {
			return nil, nil
		}
		occ := occurrenceBefore(items, row, parent.ID)
		nextPrefix := make([]destStep, len(prefix)+1)
		copy(nextPrefix, prefix)
		nextPrefix[len(prefix)] = destStep{id: parent.ID, occ: occ}
		return projectBranch(parent.Children, disabled || parent.Disabled, nextPrefix, curAnc)
	}
}

// resolveBreadcrumbDestination walks the live destination tree iteratively
// along an encoded step path, rejecting cycles, disabled ancestors, and
// non-leaf items in O(depth) time and O(1) stack space.
func resolveBreadcrumbDestination(items []Item, encodedPath string) (string, bool) {
	steps, ok := decodeDestPath(encodedPath)
	if !ok {
		return "", false
	}
	cur := items
	anc := pushItemAncestor(nil, cur)
	for i, st := range steps {
		seen := 0
		foundIdx := -1
		for idx := range cur {
			if cur[idx].ID == st.id {
				if seen == st.occ {
					foundIdx = idx
					break
				}
				seen++
			}
		}
		if foundIdx < 0 {
			return "", false
		}
		item := cur[foundIdx]
		if item.Disabled {
			return "", false
		}
		if i == len(steps)-1 {
			if len(item.Children) > 0 {
				return "", false
			}
			return item.URL, true
		}
		if len(item.Children) == 0 || hasItemAncestor(anc, item.Children) {
			return "", false
		}
		cur = item.Children
		anc = pushItemAncestor(anc, cur)
	}
	return "", false
}
