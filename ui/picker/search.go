package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SearchOption is a local directory entry. ID must be nonempty and unique;
// labels may repeat. Contiguous Group values get a nonselectable heading.
type SearchOption struct{ ID, Label, Group string }

// SearchOptions describes availability independently from the current value.
// Loading and Error suppress candidates unless RetainOptions is explicit;
// neither changes the selection.
type SearchOptions struct {
	Label             string
	Disabled, Loading bool
	Error             string
	// Empty copy fields use the current locale's built-in messages.
	Placeholder, LoadingText, ErrorPrefix, EmptyText string
	// RetainOptions allows a known catalog during background refresh. The
	// caller remains responsible for authoritative availability.
	RetainOptions bool
	// Detail and BlockedReason are keyed by original ID. Blocked rows are
	// readable but cannot be confirmed, including with the keyboard.
	Detail, BlockedReason map[string]string
}

type searchEditorOwner struct {
	query *string
	key   string
}

type searchOptionCatalog struct {
	options []SearchOption
	detail  map[string]string
	blocked map[string]string
}

// OptionCount returns the number of search options in the slice.
func (c searchOptionCatalog) OptionCount() int { return len(c.options) }

// OptionAt returns the pure option metadata for search option i.
func (c searchOptionCatalog) OptionAt(i int) pickercore.Option {
	opt := &c.options[i]
	return pickercore.Option{
		ID:          opt.ID,
		Label:       opt.Label,
		Group:       opt.Group,
		Description: c.detail[opt.ID],
		Disabled:    c.blocked[opt.ID] != "",
	}
}

type searchScratch struct {
	scratch    pickercore.IndexScratch
	catalog    searchOptionCatalog
	queryCache pickercore.QueryCache
}

func (s *searchScratch) releasePopup() {
	s.scratch.ReleasePopup()
	s.queryCache.Clear()
}

// Close releases retained scratch storage and query tables when MyGo retires the field.
func (s *searchScratch) Close() error {
	s.scratch.Reset()
	s.queryCache.Clear()
	s.catalog = searchOptionCatalog{}
	return nil
}

// SearchSelect builds a native combobox editing query, returning an ID only on
// explicit confirmation. The caller owns the selected ID and its display label,
// even if absent from options. Escape/blur close candidates without committing;
// query remains available until the caller clears it. Native parts own candidate
// highlight, keyboard navigation and focus. Key the control before calling.
func SearchSelect(c *ui.Context, query *string, selectedID string, options []SearchOption, o SearchOptions) (ui.Element, string, bool) {
	copyOr := func(s, key string) string {
		if s != "" {
			return s
		}
		return i18n.Text(c, key, nil)
	}
	owner := ui.Box(c).Absolute().Size(0, 0).PassThrough().AccessHidden(true)
	editorOwner := ui.Local(owner, "search-editor-owner", func() searchEditorOwner { return searchEditorOwner{} })
	ss := ui.Local(owner, "search-scratch", func() searchScratch { return searchScratch{} })
	if editorOwner.query != query || editorOwner.key == "" {
		editorOwner.query = query
		editorOwner.key = nextPickerKey("search-select-")
		ss.queryCache.Clear()
	}
	ss.catalog = searchOptionCatalog{options: options, detail: o.Detail, blocked: o.BlockedReason}
	var catalog pickercore.OptionCatalog = &ss.catalog
	cb := ui.ComboboxBase(c.Key(editorOwner.key), query)
	in := input.StyleInput(c, cb.Input).Label(o.Label).Placeholder(copyOr(o.Placeholder, "searchSelectPlaceholder")).AutoComplete(ui.AutoCompleteList).Disabled(o.Disabled).Busy(o.Loading)
	composition := ui.Local(in, "search-composition", func() comboComposition { return comboComposition{} })
	decision := composition.prepare(c, cb, *query, false)
	watchNativePopup(c, in, cb.Open(), cb.SetOpen)
	tok := theme.TokensOf(c)
	width, height := c.Size()
	highlighted, firstEnabled := "", ""
	cb.Popup(func(panel ui.Element) {
		theme.TokensOf(c).ApplyFloating(panel).Width(min(480, max(0, width-40))).Padding(4)
		ui.Scroll(c).MaxHeight(min(280, max(0, height-24))).Children(func() {
			if o.Loading {
				ui.Text(c, copyOr(o.LoadingText, "searchSelectLoading")).Padding(8, 12).TextColor(tok.Text.Muted)
				if !o.RetainOptions {
					return
				}
			}
			if o.Error != "" {
				message := o.ErrorPrefix + o.Error
				if o.ErrorPrefix == "" {
					message = i18n.Text(c, "searchSelectError", map[string]any{"error": o.Error})
				}
				ui.Text(c, message).Padding(8, 12).TextColor(tok.Status.Danger.Text)
				if !o.RetainOptions {
					return
				}
			}
			var coreQuery pickercore.Query
			if decision.FilterActive {
				coreQuery = ss.queryCache.Compile(*query)
			} else {
				ss.queryCache.Clear()
			}
			unique := pickercore.UniqueIndices(catalog, &ss.scratch)
			filtered := pickercore.FilterOptions(catalog, unique, coreQuery, &ss.scratch)
			var groups pickercore.GroupTracker
			for _, optIdx := range filtered {
				option := &options[optIdx]
				if heading, ok := groups.Heading(option.Group); ok {
					ui.Text(c, heading).Padding(6, 12).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
				}
				detail := o.Detail[option.ID]
				c.Key(pickerSafeKey("", option.ID))
				if reason := o.BlockedReason[option.ID]; reason != "" {
					ui.Column(c).Padding(8, 12).Gap(theme.SpaceMicro).Children(func() {
						pickerMatchText(c, tok, option.Label, coreQuery, tok.Typography.Body, tok.Text.Muted, tok.Text.Primary, true, true, 0)
						if detail != "" {
							pickerMatchText(c, tok, detail, coreQuery, tok.Typography.Caption, tok.Text.Muted, tok.Text.Primary, true, true, 0)
						}
						ui.Text(c, reason).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
					})
					continue
				}
				item := cb.Item(option.ID).Padding(8, 12).Radius(tok.Radius.Control).Label(option.Label)
				if firstEnabled == "" {
					firstEnabled = option.ID
				}
				isHL := item.Highlighted()
				if isHL {
					highlighted = option.ID
				}
				selected := option.ID == selectedID
				fill := styleSelectRow(tok, item, selected, isHL, false, tok.Radius.Control)
				supporting := selectRowSupportingInk(tok, fill)
				weightOnly := selected || isHL
				item.Children(func() {
					ui.Column(c).MinWidth(0).Grow(1).Gap(theme.SpaceMicro).Children(func() {
						pickerMatchText(c, tok, option.Label, coreQuery, tok.Typography.Body, tok.Text.Primary, tok.Text.Primary, weightOnly, true, 0)
						if detail != "" {
							pickerMatchText(c, tok, detail, coreQuery, tok.Typography.Caption, supporting, tok.Text.Primary, weightOnly, true, 0)
						}
					})
					if selected {
						ui.Text(c, "✓").TextColor(tok.Selection.Mark).Shrink(0)
					}
				})
			}
			if len(filtered) == 0 {
				ui.Text(c, copyOr(o.EmptyText, "searchSelectEmpty")).Padding(8, 12).TextColor(tok.Text.Muted)
			}
		})
	})
	if !cb.Open() {
		ss.releasePopup()
	}
	id, chosen := resolveComboChoice(decision.Mode, cb, highlighted, firstEnabled, false)
	id, chosen = composition.confirmed(c, owner, in, id, chosen)
	if chosen {
		_, valid := pickercore.ValidateEnabledChoice(catalog, id)
		chosen = valid && !selectUnavailable(c, in) && in.InView() && (!o.Loading && o.Error == "" || o.RetainOptions)
	}
	return in, id, chosen
}
