package picker

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type selectOptionCatalog []SelectOption

// OptionCount returns the number of options in the slice.
func (c selectOptionCatalog) OptionCount() int { return len(c) }

// OptionAt returns the pure option metadata at index i.
func (c selectOptionCatalog) OptionAt(i int) pickercore.Option {
	return selectOptionToCore(&c[i])
}

func selectOptionToCore(choice *SelectOption) pickercore.Option {
	return pickercore.Option{
		ID:          choice.ID,
		Label:       choice.Label,
		Group:       choice.Group,
		Description: choice.Description,
		Meta:        choice.Meta,
		Disabled:    choice.Disabled,
		HasIcon:     choice.Icon != nil,
	}
}

const (
	selectPopupPadding        float32 = 4
	selectMinimalPopupPadding float32 = 6
	selectPopupBorder         float32 = 1
	selectPopupEdge           float32 = 12
	selectPopupGap            float32 = 4
	selectPopupMaxHeight      float32 = 280
	selectRowMinHeight        float32 = 36
)

// SelectOption is a finite caller-owned choice. IDs are unique and nonempty;
// labels may repeat. Contiguous groups receive nonselectable headings. Meta
// optionally renders quiet trailing text on popup rows.
// Icons are read-only; business/provider identity remains with the host.
type SelectOption struct {
	// ID uniquely identifies this option and is stored in the bound selection signal.
	ID string
	// Label is the primary visible text of the option.
	Label string
	// Group optionally assigns a section heading shared by contiguous options with the same value.
	Group string
	// Description optionally renders secondary text beneath Label inside the popup.
	Description string
	// Meta optionally renders quiet trailing text at the end of the popup row.
	Meta string
	// Icon optionally renders a read-only leading SVG glyph for the option.
	Icon *ui.SVG
	// Disabled keeps the option readable while preventing selection and keyboard confirmation.
	Disabled bool
}

// SelectVariant chooses the trigger surface without replacing native selection.
type SelectVariant uint8

const (
	// SelectDefault uses the standard inset field.
	SelectDefault SelectVariant = iota
	// SelectMinimal uses a compact, transparent trigger for inline rich values.
	// Hover, focus and invalid states remain visible; native popup behavior stays shared.
	SelectMinimal
)

// SelectPlacement selects the preferred side and alignment of the select popup.
// The zero value is SelectAuto, which opens below the leading edge and flips when needed.
type SelectPlacement = surface.Placement

const (
	// SelectAuto opens below the trigger's leading edge and flips when space is short.
	SelectAuto = surface.PlacementAuto
	// SelectBelowStart anchors below the trigger, aligned to its leading edge.
	SelectBelowStart = surface.PlacementBelowStart
	// SelectBelowEnd anchors below the trigger, aligned to its trailing edge.
	SelectBelowEnd = surface.PlacementBelowEnd
	// SelectAboveStart anchors above the trigger, aligned to its leading edge.
	SelectAboveStart = surface.PlacementAboveStart
	// SelectAboveEnd anchors above the trigger, aligned to its trailing edge.
	SelectAboveEnd = surface.PlacementAboveEnd
)

func selectPlacementToCore(p SelectPlacement) pickercore.Placement {
	switch p {
	case SelectBelowStart:
		return pickercore.PlacementBelowStart
	case SelectBelowEnd:
		return pickercore.PlacementBelowEnd
	case SelectAboveStart:
		return pickercore.PlacementAboveStart
	case SelectAboveEnd:
		return pickercore.PlacementAboveEnd
	default:
		return pickercore.PlacementAuto
	}
}

func selectPlacementToUI(p SelectPlacement) ui.Placement {
	pl := ui.Placement{
		Side:       ui.SideBottom,
		Align:      s.Start,
		Offset:     selectPopupGap,
		EdgeMargin: selectPopupEdge,
	}
	switch p {
	case SelectBelowEnd:
		pl.Side, pl.Align = ui.SideBottom, s.End
	case SelectAboveStart:
		pl.Side, pl.Align = ui.SideTop, s.Start
	case SelectAboveEnd:
		pl.Side, pl.Align = ui.SideTop, s.End
	}
	return pl
}

// SelectOptions configures single and multiple choice fields. Query enables
// search when non-nil; retain the signal outside the view. With PopupSearch
// false, Query uses an inline combobox editor; with PopupSearch true, the
// trigger stays non-editable and hosts a compact search input inside the popup
// header. Closing the popup clears the query. Typing is not selection and never
// creates a new option. Clearable enables an explicit clear action.
// FlushLeading removes the leading trigger inset when Variant is SelectMinimal.
// MissingLabels retains host-known names of out-of-catalog IDs. Loading/Error
// suppress candidates without changing existing selections. Disable a picker by
// chaining Disabled on the returned element or an ancestor, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
type SelectOptions struct {
	// Variant chooses the trigger surface style; zero defaults to SelectDefault.
	Variant SelectVariant
	// Placement selects the preferred popup side and alignment; zero defaults to SelectAuto.
	Placement SelectPlacement
	// FlushLeading removes leading trigger inset padding when Variant is SelectMinimal.
	FlushLeading bool
	// PopupWidth sets an explicit popup width in DIP when positive; zero matches the trigger or content width.
	PopupWidth float32
	// PopupMaxHeight caps popup scroll height in DIP when positive; zero defaults to 280 DIP clamped to viewport.
	PopupMaxHeight float32
	// PopupSearch moves the search input inside the popup header when Query is non-nil while keeping the trigger non-editable.
	PopupSearch bool
	// SearchPlaceholder sets the hint for popup search and for inline multi-select
	// search with a visible selection count. An empty value uses a localized default.
	SearchPlaceholder prop.Text
	// OnChange runs after explicit user confirmation or clear mutates the selection signal.
	OnChange func()
	// Label sets the accessible name of the trigger control and popup list.
	Label prop.Text
	// Placeholder sets the empty-selection copy displayed inside the trigger.
	Placeholder prop.Text
	// Query enables option filtering when non-nil and holds the live search text cleared on popup close.
	Query *ui.Signal[string]
	// Clearable shows an explicit clear control when a selection is present.
	Clearable bool
	// Invalid applies invalid-input visual and accessibility styling to the trigger.
	Invalid prop.Bool
	// Loading replaces popup candidates with a loading indicator without modifying the current selection.
	Loading prop.Bool
	// Error replaces popup candidates with error copy when non-empty without modifying the current selection.
	Error prop.Text
	// MissingLabels resolves display names for selected IDs that are currently absent from choices.
	MissingLabels func() map[string]string
}

// MultiSelectOptions adds compact selected chips to the shared trigger field
// when Removable is true. Without it, the field shows a comma-separated
// summary, replaced by a count while inline search is open.
// Individual item toggling takes place in the popup while Clearable
// provides the single trigger-level clear-all action. The caller retains the
// ordered unique IDs; unavailable choices are preserved.
type MultiSelectOptions struct {
	SelectOptions
	// Removable shows compact chips in the trigger. Add or remove individual choices in the popup.
	Removable bool
}

type resolvedSelectOpts struct {
	variant           SelectVariant
	placement         SelectPlacement
	flushLeading      bool
	popupWidth        float32
	popupMaxHeight    float32
	popupSearch       bool
	searchPlaceholder prop.Text
	label             prop.Text
	placeholder       prop.Text
	query             *ui.Signal[string]
	clearable         bool
	invalid           prop.Bool
	loading           prop.Bool
	errText           prop.Text
	readMissing       func() map[string]string
	reduced           ui.Reader[bool]
	onChange          func()

	// Searchable MultiSelect shares the unfiltered count between the inline
	// editor and the trigger's clear button.
	selectedCount *ui.Memo[int]
	clearClicks   *mount.RowClicks[bool]

	// Supplied only by MultiSelect. Direct calls from the shared popup code
	// would link the virtual list and chips into single-select applications.
	virtualList      *virtualListHooks
	mountUnavailable func(*popupListHost)
	mountChips       func(*ui.Memo[*selectSummary], *ui.Memo[*selectSnapshot], *resolvedSelectOpts, ui.Reader[*theme.Tokens], *popupSearchCtrl)
}

func resolveSelectOpts(o SelectOptions) resolvedSelectOpts {
	maxH := o.PopupMaxHeight
	if !(maxH > 0 && maxH <= math.MaxFloat32) {
		maxH = 0
	}
	return resolvedSelectOpts{
		variant:           o.Variant,
		placement:         o.Placement,
		flushLeading:      o.FlushLeading,
		popupWidth:        o.PopupWidth,
		popupMaxHeight:    maxH,
		popupSearch:       o.PopupSearch,
		searchPlaceholder: o.SearchPlaceholder,
		label:             o.Label,
		placeholder:       o.Placeholder,
		query:             o.Query,
		clearable:         o.Clearable,
		invalid:           o.Invalid,
		loading:           o.Loading,
		errText:           o.Error,
		readMissing:       mapOpt(o.MissingLabels),
		reduced:           motion.Reduced(),
		onChange:          o.OnChange,
	}
}

func (r *resolvedSelectOpts) isInvalid() bool {
	return prop.ReadBool(r.invalid) || prop.ReadText(r.errText) != ""
}

func (r *resolvedSelectOpts) isLoading() bool {
	return prop.ReadBool(r.loading)
}

func (r *resolvedSelectOpts) errorText() string {
	return prop.ReadText(r.errText)
}

func (r *resolvedSelectOpts) hasStatus() bool {
	return r.isLoading() || r.errorText() != ""
}

func (r *resolvedSelectOpts) hasStatusPeek() bool {
	return readers.PeekBool(r.loading) || readers.PeekText(r.errText) != ""
}

func (r *resolvedSelectOpts) placeholderText(c *ui.Context) string {
	if ph := prop.ReadText(r.placeholder); ph != "" {
		return ph
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectPlaceholder", nil)
}

func (r *resolvedSelectOpts) searchPlaceholderText(c *ui.Context) string {
	if ph := prop.ReadText(r.searchPlaceholder); ph != "" {
		return ph
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "searchResultsSearch", nil)
}

func (r *resolvedSelectOpts) notifyChange() {
	if r.onChange != nil {
		r.onChange()
	}
}
