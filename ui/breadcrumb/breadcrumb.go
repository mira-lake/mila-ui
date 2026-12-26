package breadcrumb

import (
	"net/url"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is a host-provided location with a stable, nonempty, unique ID. Children
// turn an ancestor into a menu of destinations instead of a link to URL. The
// final item is always the noninteractive current page, regardless of its URL.
// IDs in a destination menu must be unique throughout that menu.
type Item struct {
	// ID is a stable, nonempty identifier unique within the path or menu.
	ID string
	// Label is the caller-localized display text for the location.
	Label string
	// URL is the navigation destination when Children is empty and the item is not current.
	URL string
	// Icon optionally renders a leading vector icon beside Label.
	Icon *ui.SVG
	// Disabled prevents activating this item's link or destination menu.
	Disabled bool
	// Children turns an ancestor into a destination menu instead of a link to URL.
	Children []Item
}

// Options configures a path, not browsing history. Separator defaults to a
// directional chevron; nonempty text (for example "/" or "·") replaces it.
// MaxItems >= 3 folds middle ancestors into one menu when the path exceeds that
// count, preserving its first item and final MaxItems-2 items. Zero shows all.
// Label names the navigation landmark; a nil or empty label uses a localized
// default.
//
// Router optionally routes relative path destinations to that *ui.Router while
// non-path URLs continue opening through Context.OpenURL. When Router is nil,
// inline relative links still route automatically inside an enclosing
// Router.View via native ui.Link, whereas destination menu popups render in an
// overlay layer outside Router.View and require Router to push relative paths
// instead of calling Context.OpenURL.
//
// Chain .Disabled(...) directly on the returned Element to disable the entire
// breadcrumb navigation.
type Options struct {
	// Label names the navigation landmark; nil or empty uses a localized default.
	Label prop.Text
	// Separator replaces the default directional chevron when nonempty.
	Separator string
	// MaxItems folds middle ancestors when >= 3 and the path exceeds that count; zero shows all.
	MaxItems int
	// Router routes relative path destinations instead of opening them via Context.OpenURL.
	Router *ui.Router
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
	item    Item
	fold    bool
	current bool
	index   int
}

type visibleSnapshot struct {
	keys  []string
	byKey map[string]visibleEntry
}

type itemKind int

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
	return mountBreadcrumb(readers.ListOf[Item](items).Getter(), o)
}

func mountBreadcrumb(readItems func() []Item, o Options) ui.Element {
	c := ui.Current()
	alive := true

	var readLabel prop.Text
	if o.Label != nil {
		readLabel = func() string {
			if l := o.Label(); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "breadcrumbLabel", nil)
		}
	} else {
		readLabel = i18n.Live(c, "breadcrumbLabel")
	}

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
	).Role(ui.RoleNavigation).Label(readLabel)

	tokens := paintutil.ObserveTheme(root)
	rootDisabled := paintutil.EffectiveDisabled(root)
	rootSentinel := paintutil.DisabledProbe(root)
	isRootDisabledSync := func() bool {
		return paintutil.DisabledNow(root, rootSentinel)
	}
	dirReader := mount.WatchDirection(c, root)
	winHidden := c.WindowHidden()

	// Build only the visible path positions (bounded by MaxItems when folding)
	// so closed/collapsed branches do not allocate proportional to hidden depth.
	maxItems := o.MaxItems
	snapMemo := ui.NewMemoFunc(func() *visibleSnapshot {
		raw := readItems()
		if len(raw) == 0 {
			return &visibleSnapshot{}
		}
		capEst := len(raw)
		if maxItems >= 3 && capEst > maxItems {
			capEst = maxItems
		}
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
				item:    item,
				fold:    fold,
				current: i == len(raw)-1,
				index:   len(keys),
			}
			keys = append(keys, ks)
			byKey[ks] = ve
		}
		return &visibleSnapshot{keys: keys, byKey: byKey}
	}, nil)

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
	readers.WatchBool(winHidden.Get, func(hid, _ bool) {
		if hid {
			closeAll()
		}
	})
	readers.WatchBool(rootDisabled.Get, func(dis, _ bool) {
		if dis && isRootDisabledSync() {
			closeAll()
		}
	})
	ui.OnCleanup(func() {
		alive = false
		closeAll()
		clear(openMenus)
		rootSentinel = ui.Element{}
	})

	root.Children(func() {
		mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
			readEntry := ui.NewMemoFunc(func() *visibleEntry {
				value := snapMemo.Get().byKey[rowKey]
				return &value
			}, nil)

			readKind := func() int {
				ve := readEntry.Get()
				switch {
				case ve.current:
					return int(itemKindCurrent)
				case len(ve.item.Children) > 0:
					return int(itemKindMenu)
				case ve.item.URL != "":
					if o.Router == nil && isPathURL(ve.item.URL) {
						return int(itemKindNativeLink)
					}
					return int(itemKindRowLink)
				default:
					return int(itemKindText)
				}
			}

			slotRow := ui.Row().Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Align(s.Center),
			)
			slotRow.Children(func() {
				ui.Show(func() bool { return readEntry.Get().index > 0 }, func() {
					breadcrumbSeparator(o.Separator, tokens, dirReader)
				})

				mount.KeyedInt(readKind, func(kind int) {
					switch itemKind(kind) {
					case itemKindCurrent:
						breadcrumbText(readEntry, true, tokens)
					case itemKindMenu:
						breadcrumbMenuSlot(
							c,
							rowKey,
							readEntry,
							rootDisabled,
							isRootDisabledSync,
							o.Router,
							tokens,
							winHidden,
							openMenus,
							closeOthers,
							&alive,
						)
					case itemKindNativeLink:
						breadcrumbNativeLink(c, readEntry, isRootDisabledSync, tokens, dirReader, &alive)
					case itemKindRowLink:
						breadcrumbRowLink(c, readEntry, isRootDisabledSync, o.Router, tokens, &alive)
					default:
						breadcrumbText(readEntry, false, tokens)
					}
				})
			})
		})
	})

	return root
}

func breadcrumbIcon(entry *ui.Memo[*visibleEntry], attrs ...s.Attr) {
	ui.DynamicOn(func() *ui.SVG { return entry.Get().item.Icon }, func(svg *ui.SVG) {
		if svg != nil {
			ui.Icon(svg).Style(s.Size(theme.IconSmall), s.NoShrink(true), s.Of(attrs...)).AccessHidden(true)
		}
	})
}

func applyBreadcrumbFace(el ui.Element, open ui.Reader[bool], disabled ui.Reader[bool], tokens ui.Reader[*theme.Tokens]) {
	el.DimDisabled(false).Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		dis := disabled != nil && disabled.Get()
		isOpen := open != nil && open.Get() && !dis

		bg := s.Transparent
		fg := tok.Text.Secondary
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
	readEntry *ui.Memo[*visibleEntry],
	isRootDisabledSync func() bool,
	router *ui.Router,
	tokens ui.Reader[*theme.Tokens],
	alive *bool,
) {
	readItemLabel := func() string { return readEntry.Get().item.Label }
	itemDisabled := ui.NewMemo(func() bool { return readEntry.Get().item.Disabled })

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

	blocked := mount.GuardTargetRelease(el, func() func() bool {
		ui.Flush()
		if !*alive || isRootDisabledSync() || itemDisabled.Peek() {
			return func() bool { return false }
		}
		startURL := readEntry.Peek().item.URL
		return func() bool {
			ui.Flush()
			return *alive && !isRootDisabledSync() && !itemDisabled.Peek() && readEntry.Peek().item.URL == startURL
		}
	})
	el.OnClick(func() {
		if blocked() {
			return
		}
		ui.Flush()
		if !*alive || isRootDisabledSync() || itemDisabled.Peek() {
			return
		}
		target := readEntry.Peek().item.URL
		if target == "" {
			return
		}
		breadcrumbOpenURL(c, router, target)
	})

	el.Children(func() {
		breadcrumbIcon(readEntry)
		ui.Text(readItemLabel).Style(s.MinWidth(0))
	})
}

func breadcrumbNativeLink(
	c *ui.Context,
	readEntry *ui.Memo[*visibleEntry],
	isRootDisabledSync func() bool,
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	alive *bool,
) {
	readURL := ui.NewMemo(func() string { return readEntry.Get().item.URL })
	readItemLabel := func() string { return readEntry.Get().item.Label }
	itemDisabled := ui.NewMemo(func() bool { return readEntry.Get().item.Disabled })

	var (
		lastEl      ui.Element
		prevFocused bool
	)
	ui.OnCleanup(func() { lastEl = ui.Element{} })
	readers.WatchString(readURL.Get, func(_, _ string) {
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
				if readEntry.Get().item.Icon != nil {
					padStart += theme.IconSmall + theme.SpaceInline
				}
				padV := max(float32(0), (button.Small.Height()-tok.Typography.Body*1.4)/2)
				return s.Of(
					s.PaddingTop(padV),
					s.PaddingBottom(padV),
					s.PaddingStart(padStart),
					s.PaddingEnd(theme.SpaceInline),
					s.Background(s.Transparent),
					s.TextColor(tok.Text.Secondary),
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

		hovered := ui.NewSignal(false).OwnedWrite()
		pressed := ui.NewSignal(false).OwnedWrite()
		el.OnHover(hovered.Set)
		mount.ObservePress(el, pressed.Set)

		var (
			primaryDown bool
			suppressSeq uint64
		)
		ui.Watch(itemDisabled.Get, func(dis, _ bool) {
			if dis {
				primaryDown = false
			}
		})
		el.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				primaryDown = ev.Button == 0 && !isRootDisabledSync() && !itemDisabled.Peek()
			case ui.PointerRelease:
				if ev.Button == 0 {
					stale := !primaryDown || isRootDisabledSync() || itemDisabled.Peek()
					primaryDown = false
					if stale {
						suppressSeq++
						seq := suppressSeq
						suppressRelease.Set(true)
						c.Post(func() {
							if *alive && suppressSeq == seq {
								suppressRelease.Set(false)
							}
						})
					}
				}
			case ui.PointerCancel:
				primaryDown = false
			}
		})

		type nativeLinkIconKey struct {
			stamp   uint64
			dir     ui.Direction
			icon    *ui.SVG
			hovered bool
			pressed bool
			focus   bool
			dis     bool
		}
		paintutil.RepaintOn(func() any {
			return nativeLinkIconKey{
				stamp:   paintutil.TokenStamp(tokens.Get()),
				dir:     dirReader.Get(),
				icon:    readEntry.Get().item.Icon,
				hovered: hovered.Get(),
				pressed: pressed.Get(),
				focus:   el.FocusVisible(),
				dis:     itemDisabled.Get(),
			}
		}, el)

		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			svg := readEntry.Peek().item.Icon
			if svg == nil || r.W <= 0 || r.H <= 0 {
				return
			}
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			ink := tok.Text.Secondary
			if p.Disabled() {
				ink = tok.Disabled.Text
			} else if hovered.Peek() || pressed.Peek() || ui.Untrack(el.FocusVisible) {
				ink = tok.Text.Primary
			}
			x := r.X + theme.SpaceInline
			if dirReader.Peek() == ui.RightToLeft {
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

func breadcrumbText(readEntry *ui.Memo[*visibleEntry], current bool, tokens ui.Reader[*theme.Tokens]) {
	readItemLabel := func() string { return readEntry.Get().item.Label }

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
		if current {
			breadcrumbIcon(readEntry, paintutil.PrimaryText(tokens))
			ui.Text(readItemLabel).Style(
				s.MinWidth(0),
				s.FontWeight(500),
				paintutil.PrimaryBody(tokens),
			)
		} else {
			breadcrumbIcon(readEntry, paintutil.SecondaryText(tokens))
			ui.Text(readItemLabel).Style(
				s.MinWidth(0),
				s.FontWeight(400),
				paintutil.SecondaryBody(tokens),
			)
		}
	})
}

func breadcrumbSeparator(sep string, tokens ui.Reader[*theme.Tokens], dirReader ui.Reader[ui.Direction]) {
	// Put spacing inside the separator slot so it yields width before pushing
	// controls out of a narrow breadcrumb row while keeping focus rings clear
	// of adjacent separators at normal widths.
	ui.Row().Style(
		s.MinWidth(0),
		s.Shrink(1),
		s.Overflow(s.Clip),
	).AccessHidden(true).Children(func() {
		if sep != "" {
			ui.Text(sep).Style(
				s.NoShrink(true),
				s.MarginStart(theme.SpaceMicro),
				s.MarginEnd(theme.SpaceTight),
				paintutil.MutedText(tokens),
			)
			return
		}
		ui.DynamicOn(dirReader.Get, func(dir ui.Direction) {
			icon := icons.ChevronRight()
			if dir == ui.RightToLeft {
				icon = icons.ChevronLeft()
			}
			ui.Icon(icon).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
				s.MarginStart(theme.SpaceMicro),
				s.MarginEnd(theme.SpaceTight),
				paintutil.MutedText(tokens),
			)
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
