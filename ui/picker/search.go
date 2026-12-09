package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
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

func matchSearchOption(option SearchOption, detail string, q searchmatch.Query) bool {
	if q.Empty() {
		return true
	}
	return q.MatchAll(option.ID + " " + option.Label + " " + option.Group + " " + detail)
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
	if editorOwner.query != query || editorOwner.key == "" {
		editorOwner.query = query
		editorOwner.key = nextPickerKey("search-select-")
	}
	cb := ui.ComboboxBase(c.Key(editorOwner.key), query)
	in := input.StyleInput(c, cb.Input).Label(o.Label).Placeholder(copyOr(o.Placeholder, "searchSelectPlaceholder")).AutoComplete(ui.AutoCompleteList).Disabled(o.Disabled).Busy(o.Loading)
	composition := ui.Local(in, "search-composition", func() comboComposition { return comboComposition{} })
	submit := composition.prepare(c, cb, *query, false)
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
			count, group := 0, ""
			filtering := cb.Filtering() || composition.filterOnReopen
			var matchQuery searchmatch.Query
			if filtering {
				matchQuery = searchmatch.Compile(*query, searchmatch.ModeSubstring)
			}
			for _, option := range uniqueChoices(options, func(o SearchOption) string { return o.ID }) {
				detail := o.Detail[option.ID]
				if filtering && !matchSearchOption(option, detail, matchQuery) {
					continue
				}
				if option.Group != group {
					group = option.Group
					if group != "" {
						ui.Text(c, group).Padding(6, 12).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
					}
				}
				c.Key(pickerSafeKey("", option.ID))
				if reason := o.BlockedReason[option.ID]; reason != "" {
					ui.Column(c).Padding(8, 12).Gap(theme.SpaceMicro).Children(func() {
						searchmatch.TextWithQuery(c, option.Label, matchQuery, searchmatch.Options{
							Mode:       searchmatch.ModeSubstring,
							Size:       tok.Typography.Body,
							Color:      tok.Text.Muted,
							MatchColor: tok.Text.Primary,
							Style:      searchmatch.HighlightWeightOnly,
							Wrap:       true,
						})
						if detail != "" {
							searchmatch.TextWithQuery(c, detail, matchQuery, searchmatch.Options{
								Mode:       searchmatch.ModeSubstring,
								Size:       tok.Typography.Caption,
								Color:      tok.Text.Muted,
								MatchColor: tok.Text.Primary,
								Style:      searchmatch.HighlightWeightOnly,
								Wrap:       true,
							})
						}
						ui.Text(c, reason).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
					})
					count++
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
				hlStyle := searchmatch.HighlightDefault
				if selected || isHL {
					hlStyle = searchmatch.HighlightWeightOnly
				}
				item.Children(func() {
					ui.Column(c).MinWidth(0).Grow(1).Gap(theme.SpaceMicro).Children(func() {
						searchmatch.TextWithQuery(c, option.Label, matchQuery, searchmatch.Options{
							Mode:       searchmatch.ModeSubstring,
							Size:       tok.Typography.Body,
							Color:      tok.Text.Primary,
							MatchColor: tok.Text.Primary,
							Style:      hlStyle,
							Wrap:       true,
						})
						if detail != "" {
							searchmatch.TextWithQuery(c, detail, matchQuery, searchmatch.Options{
								Mode:       searchmatch.ModeSubstring,
								Size:       tok.Typography.Caption,
								Color:      supporting,
								MatchColor: tok.Text.Primary,
								Style:      hlStyle,
								Wrap:       true,
							})
						}
					})
					if selected {
						ui.Text(c, "✓").TextColor(tok.Selection.Mark).Shrink(0)
					}
				})
				count++
			}
			if count == 0 {
				ui.Text(c, copyOr(o.EmptyText, "searchSelectEmpty")).Padding(8, 12).TextColor(tok.Text.Muted)
			}
		})
	})
	id, chosen := submit.chosen(cb, highlighted, firstEnabled, false)
	id, chosen = composition.confirmed(c, owner, in, id, chosen)
	if chosen {
		valid := false
		for _, option := range options {
			if option.ID == id {
				valid = true
				break
			}
		}
		chosen = valid && !selectUnavailable(c, in) && in.InView() && (!o.Loading && o.Error == "" || o.RetainOptions) && o.BlockedReason[id] == ""
	}
	return in, id, chosen
}
