package tag

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AnimatedItem describes one transferable tag with a stable host-owned ID.
// Items with empty or duplicate IDs are ignored after their first occurrence.
type AnimatedItem struct {
	// ID uniquely identifies this transferable tag across renders and updates.
	ID string
	// Label supplies the visible text and accessible name. Provide a nonempty label.
	Label string
	// Icon supplies an optional decorative leading SVG glyph.
	Icon *ui.SVG
	// Tone selects an item-specific semantic color role when Color is unset.
	Tone Tone
	// Color optionally overrides Tone with a custom seed color when alpha is nonzero.
	Color s.Color
	// Disabled locks this item against user transfer or clear operations.
	Disabled bool
}

// AnimatedTagsOptions configures dual-zone transferable tags with soft-focus
// entrance/exit motion and continuous multi-line flex-wrap sibling reflow.
// The host owns both the catalog items and the selected ID slice. When OnChange
// is provided, it receives an independent snapshot of selected IDs after each
// user-initiated transfer or clear. Disable the control by chaining
// Element.Disabled on the returned element or an ancestor container, and
// configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type AnimatedTagsOptions struct {
	// SelectedTitle overrides the Selected zone heading.
	SelectedTitle prop.Text
	// AvailableTitle overrides the Available zone heading.
	AvailableTitle prop.Text
	// SelectedEmpty overrides the placeholder shown when Selected is empty.
	SelectedEmpty prop.Text
	// AvailableEmpty overrides the placeholder shown when Available is empty.
	AvailableEmpty prop.Text
	// ClearLabel overrides the optional Clear action button text.
	ClearLabel prop.Text
	// ShowClear displays an optional Clear button in the Selected header when
	// the current catalog contains a selected tag, even with a custom OnClear.
	ShowClear bool
	// OnClear runs when the Clear button is activated. When nil, Clear removes
	// only unlocked items currently present in the catalog, retaining locked
	// items and IDs absent from the catalog, and notifies OnChange.
	OnClear func()
	// OnChange receives a cloned snapshot of selected IDs after a transfer or clear.
	OnChange func([]string)
	// Tone selects the default semantic tone for selected tags when an item
	// leaves Tone and Color unset. Neutral keeps the neutral face.
	Tone func() Tone
	// Variant selects the surface treatment for selected tags (default Subtle).
	Variant Variant
}

type animatedTagsRuntime struct {
	c        *ui.Context
	tokens   ui.Reader[*theme.Tokens]
	root     ui.Element
	disProbe ui.Element
	alive    bool
	body     ui.Element
	flow     ui.Element
	heading  ui.Element
	buttons  map[string]ui.Element
	reflows  map[ui.Element]animatedReflow
	part     *ui.Memo[*animatedPartition]
	order    *ui.Memo[[]string]

	lastTap    animatedTap
	multiPress bool
	removedBy  ui.Key

	selected     *ui.Signal[[]string]
	readDisabled func() bool
	readReduced  func() bool
	labels       animatedZoneLabels
	opts         AnimatedTagsOptions
}

type animatedZoneLabels struct {
	selTitle   func() string
	availTitle func() string
	selEmpty   func() string
	availEmpty func() string
	clearLabel func() string
}

func resolveAnimatedZoneLabels(c *ui.Context, o AnimatedTagsOptions) animatedZoneLabels {
	withFallback := func(read prop.Text, key string) func() string {
		return func() string {
			if txt := prop.ReadText(read); txt != "" {
				return txt
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		}
	}
	return animatedZoneLabels{
		selTitle:   withFallback(o.SelectedTitle, "animatedTagsSelected"),
		availTitle: withFallback(o.AvailableTitle, "animatedTagsAvailable"),
		selEmpty:   withFallback(o.SelectedEmpty, "animatedTagsSelectedEmpty"),
		availEmpty: withFallback(o.AvailableEmpty, "animatedTagsAvailableEmpty"),
		clearLabel: withFallback(o.ClearLabel, "animatedTagsClear"),
	}
}

// AnimatedTags renders dual Selected and Available zones where clicking any
// tag transfers it smoothly between zones with soft-focus blur/opacity/offset
// transitions and continuous sibling reflow across multi-line flex wrap.
// Keep selected as a host-owned signal of item IDs; a nil signal renders
// disabled safely without panicking.
func AnimatedTags[V ui.ListValue[AnimatedItem]](selected *ui.Signal[[]string], items V, o AnimatedTagsOptions) ui.Element {
	return mountAnimatedTags(selected, readers.SplitList[AnimatedItem](items), o)
}

func mountAnimatedTags(selected *ui.Signal[[]string], items readers.List[AnimatedItem], o AnimatedTagsOptions) ui.Element {
	c := ui.Current()
	readItems := items.Getter()
	var catalog *animatedCatalog
	catalogVer := readers.VersionMemo(func() bool {
		raw := readItems()
		if catalog == nil || !slices.Equal(catalog.raw, raw) {
			catalog = indexAnimatedItems(raw)
			return true
		}
		return false
	})
	baseReduced := motion.Reduced()

	readSelected := func() []string {
		if selected == nil {
			return nil
		}
		return selected.Get()
	}

	// Keep the host's Disabled binding on root independent of internal nil-signal lockout.
	// Mount host probes before body so the passive disabled leaf sits behind interactive pills.
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	tokens := paintutil.ObserveTheme(root)
	effDisabled := paintutil.EffectiveDisabled(root)
	disProbe := paintutil.DisabledProbe(root)
	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).
			DimDisabled(false)
		if selected == nil {
			body.Disabled(true)
		}
	})
	disabled := ui.NewMemo(func() bool { return selected == nil || effDisabled.Get() })

	gate := overlay.TrackAvailability(root, disabled, nil)
	effReduced := ui.NewMemo(func() bool {
		a := gate.Get()
		return baseReduced.Get() || disabled.Get() || a.Hidden || (!a.InView && !a.BeforeLayout)
	})
	part := ui.NewMemo(func() *animatedPartition {
		catalogVer.Get()
		return catalog.partition(readSelected())
	})
	rt := &animatedTagsRuntime{
		c:        c,
		tokens:   tokens,
		root:     root,
		disProbe: disProbe,
		alive:    true,
		body:     body,
		buttons:  make(map[string]ui.Element),

		part:         part,
		order:        ui.NewMemoFunc(func() []string { return part.Get().order }, slices.Equal),
		selected:     selected,
		readDisabled: disabled.Get,
		readReduced:  effReduced.Get,
		labels:       resolveAnimatedZoneLabels(c, o),
		opts:         o,
	}

	// Track held keys before any button can receive a Space press.
	ui.Untrack(c.KeysDown)
	ui.OnCleanup(func() { rt.alive = false })
	rt.watchReflow()
	// PointerEvent restarts the click count when a different button
	// moves under the pointer. Capture the system count before retargeting.
	mount.ObserveInput(body, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			rt.multiPress = ev.Clicks > 1
		}
		if ev.Key == rt.removedBy && (ev.Kind == ui.InputKeyUp || ev.Kind == ui.InputKeyDown && !ev.Repeat) {
			rt.removedBy = ui.KeyUnknown
		}
	})
	body.OnFocusLeave(func() { rt.removedBy = ui.KeyUnknown })
	ui.Watch(part.Get, func(p, _ *animatedPartition) { rt.keepFocus(p) })
	rt.snapExits()
	body.Children(func() {
		renderAnimatedSelectedHeader(rt)
		renderAnimatedFlow(rt)
	})
	return root
}
