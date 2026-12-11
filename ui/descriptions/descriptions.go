package descriptions

import (
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DescriptionItem is one read-only field. ID must be stable and unique within
// the list. Value is caller-formatted, including units or missing-value wording;
// an empty string stays empty. Content, when set, replaces Value and builds
// immediately in the current scope. Detail is optional supporting text.
// FullWidth starts a separate full row in a flowing multicolumn list.
// Icon decorates the label; lists containing any icon reserve that slot for
// every label. SingleLine ellipsizes the label and plain value while retaining
// their original text for selection, accessibility and tooltips. It does not
// constrain Content or Detail.
//
// Optional LabelReader, ValueReader, DetailReader, and IconReader update a
// mounted field in place without remounting Content or losing focus.
//
// In reactive ItemsReader lists, switching a row with the same ID between
// Content and plain Value—or replacing Content with a different function—
// updates the value slot automatically. When replacing a closure created by
// the same factory function with different captured state or behavior, set a
// distinct ContentKey to remount that value slot while preserving sibling rows
// and keeping reorder focus intact when ContentKey stays unchanged.
type DescriptionItem struct {
	ID, Label, Value, Detail string
	LabelReader              ui.Reader[string]
	ValueReader              ui.Reader[string]
	DetailReader             ui.Reader[string]
	Icon                     *ui.SVG
	IconReader               ui.Reader[*ui.SVG]
	Content                  func()
	ContentKey               string
	FullWidth, SingleLine    bool
}

// Options controls one read-only field list. Compact reduces row
// spacing; Bordered adds a frame, row dividers and a shaded label column.
// Vertical places labels above values. ValueEnd aligns plain values to the
// trailing edge, useful for numeric readings. LabelWidth defaults to 112 DIPs
// and is capped at 42 percent of each field's width.
// MinColumnWidth > 0 enables native flex wrapping: fields prefer this width,
// share the available row and shrink to one column in a narrow container.
// ItemsReader optionally supplies a reactive item list keyed by
// DescriptionItem.ID so reordering or updating fields preserves mounted
// Content identity and keyboard focus.
type Options struct {
	Label                                 string
	Items                                 []DescriptionItem
	ItemsReader                           ui.Reader[[]DescriptionItem]
	Compact, Bordered, Vertical, ValueEnd bool
	LabelWidth, MinColumnWidth            float32
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func dividerColor(tok *theme.Tokens) s.Color {
	if tok.HighContrast {
		return tok.Border.Base
	}
	return tok.Border.Subtle
}

func fieldTypography(tok *theme.Tokens, compact bool) (padding, font float32) {
	if compact {
		return 5, tok.Typography.Label
	}
	return 10, tok.Typography.Body
}

func normalizedLabelWidth(w float32) float32 {
	if !uimath.FinitePositive(w) {
		return 112
	}
	return w
}

type itemsSnapshot struct {
	items []DescriptionItem
	byID  map[string]int
}

type rowSnapshot struct {
	item   DescriptionItem
	isLast bool
}

type contentSlotKey struct {
	hasContent bool
	contentKey string
	funcPtr    uintptr
}

func makeContentSlotKey(item DescriptionItem) contentSlotKey {
	if item.Content == nil {
		return contentSlotKey{}
	}
	return contentSlotKey{
		hasContent: true,
		contentKey: item.ContentKey,
		funcPtr:    reflect.ValueOf(item.Content).Pointer(),
	}
}

func anyLiveIcon(items []DescriptionItem) bool {
	for _, item := range items {
		if item.Icon != nil {
			return true
		}
		if !isNilReader(item.IconReader) && item.IconReader.Get() != nil {
			return true
		}
	}
	return false
}

// Descriptions presents related fields through native text and list semantics,
// following theme.TokensOf() reactively across Light, Dark, Pure Black OLED,
// and HighContrast switches. It owns no data, selection model, clock or
// actions. Text remains selectable; optional Content retains the native
// behavior of its supplied controls.
func Descriptions(o Options) ui.Element {
	tokens := theme.TokensOf()
	minColWidth := o.MinColumnWidth
	if !uimath.FinitePositive(minColWidth) {
		minColWidth = 0
	}
	labelWidth := normalizedLabelWidth(o.LabelWidth)

	var root ui.Element
	if minColWidth > 0 {
		gap := float32(20)
		if o.Bordered {
			gap = 1
		}
		root = ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Align(s.Stretch),
			s.Gap(gap),
		)
	} else {
		root = ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
		)
	}
	root.Role(ui.RoleList)
	if o.Label != "" {
		root.Label(o.Label)
	}
	if o.Bordered {
		root.Style(
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				if minColWidth > 0 {
					return s.Of(tok.Recipes.Panel, s.Background(dividerColor(tok)))
				}
				return tok.Recipes.Panel
			}),
		)
	}

	if !isNilReader(o.ItemsReader) {
		snapMemo := ui.NewMemoFunc(func() itemsSnapshot {
			items := o.ItemsReader.Get()
			byID := make(map[string]int, len(items))
			for i, item := range items {
				byID[item.ID] = i
			}
			return itemsSnapshot{items: items, byID: byID}
		}, nil)

		withIconsMemo := ui.NewMemo(func() bool {
			return anyLiveIcon(snapMemo.Get().items)
		})

		idsMemo := ui.NewMemoFunc(func() []string {
			items := snapMemo.Get().items
			ids := make([]string, len(items))
			for i, item := range items {
				ids[i] = item.ID
			}
			return ids
		}, slices.Equal)

		return root.Children(func() {
			ui.For(idsMemo, func(id string) string { return id }, func(id string) {
				snap := snapMemo.Peek()
				var initial DescriptionItem
				if idx, ok := snap.byID[id]; ok && idx >= 0 && idx < len(snap.items) {
					initial = snap.items[idx]
				} else {
					initial = DescriptionItem{ID: id}
				}
				lastItem := initial
				rowMemo := ui.NewMemoFunc(func() rowSnapshot {
					snap := snapMemo.Get()
					idx, ok := snap.byID[id]
					if !ok || idx < 0 || idx >= len(snap.items) {
						return rowSnapshot{item: lastItem, isLast: true}
					}
					lastItem = snap.items[idx]
					return rowSnapshot{
						item:   lastItem,
						isLast: idx == len(snap.items)-1,
					}
				}, nil)
				buildReactiveField(rowMemo, initial, withIconsMemo.Get, o, minColWidth, labelWidth, tokens)
			})
		})
	}

	hasStaticIcon := false
	hasIconReader := false
	for _, item := range o.Items {
		if item.Icon != nil {
			hasStaticIcon = true
			break
		}
		if !isNilReader(item.IconReader) {
			hasIconReader = true
		}
	}
	reactiveWithIcons := !hasStaticIcon && hasIconReader
	readWithIcons := func() bool { return hasStaticIcon }
	if reactiveWithIcons {
		items := o.Items
		withIconsMemo := ui.NewMemo(func() bool {
			return anyLiveIcon(items)
		})
		readWithIcons = withIconsMemo.Get
	}
	return root.Children(func() {
		for i, item := range o.Items {
			buildStaticField(item, i == len(o.Items)-1, readWithIcons, reactiveWithIcons, o, minColWidth, labelWidth, tokens)
		}
	})
}

func buildStaticField(item DescriptionItem, isLast bool, readWithIcons func() bool, reactiveWithIcons bool, o Options, minColWidth, labelWidth float32, tokens ui.Reader[*theme.Tokens]) {
	hasLabelReader := !isNilReader(item.LabelReader)
	hasValueReader := !isNilReader(item.ValueReader)
	hasDetailReader := !isNilReader(item.DetailReader)
	hasIconReader := !isNilReader(item.IconReader)

	readLabel := func() string {
		if hasLabelReader {
			return item.LabelReader.Get()
		}
		return item.Label
	}
	readValue := func() string {
		if hasValueReader {
			return item.ValueReader.Get()
		}
		return item.Value
	}
	readDetail := func() string {
		if hasDetailReader {
			return item.DetailReader.Get()
		}
		return item.Detail
	}
	readIcon := func() *ui.SVG {
		if hasIconReader {
			return item.IconReader.Get()
		}
		return item.Icon
	}

	field := newFieldContainer(item.ID, o, minColWidth, item.FullWidth, nil, func() bool { return isLast }, tokens)
	if hasLabelReader {
		field.Label(readLabel)
	} else {
		field.Label(item.Label)
	}

	field.Children(func() {
		buildLabelColumn(o, labelWidth, tokens,
			readWithIcons, reactiveWithIcons,
			func() bool { return item.SingleLine },
			readLabel, hasLabelReader,
			readDetail, hasDetailReader,
			readIcon, hasIconReader,
		)
		if o.Bordered && !o.Vertical {
			buildOLEDColumnDivider(tokens)
		}
		buildValueColumn(o, tokens,
			item.Content, nil, nil,
			func() bool { return item.SingleLine },
			readValue, hasValueReader,
			readDetail, hasDetailReader,
		)
	})
}

func buildReactiveField(rowMemo *ui.Memo[rowSnapshot], initial DescriptionItem, readWithIcons func() bool, o Options, minColWidth, labelWidth float32, tokens ui.Reader[*theme.Tokens]) {
	readLabel := func() string {
		cur := rowMemo.Get().item
		if !isNilReader(cur.LabelReader) {
			return cur.LabelReader.Get()
		}
		return cur.Label
	}
	readValue := func() string {
		cur := rowMemo.Get().item
		if !isNilReader(cur.ValueReader) {
			return cur.ValueReader.Get()
		}
		return cur.Value
	}
	readDetail := func() string {
		cur := rowMemo.Get().item
		if !isNilReader(cur.DetailReader) {
			return cur.DetailReader.Get()
		}
		return cur.Detail
	}
	readIcon := func() *ui.SVG {
		cur := rowMemo.Get().item
		if !isNilReader(cur.IconReader) {
			return cur.IconReader.Get()
		}
		return cur.Icon
	}
	readSingleLine := func() bool { return rowMemo.Get().item.SingleLine }
	readContentKey := func() contentSlotKey { return makeContentSlotKey(rowMemo.Get().item) }
	peekContent := func() func() { return rowMemo.Peek().item.Content }

	field := newFieldContainer(initial.ID, o, minColWidth, initial.FullWidth, func() bool { return rowMemo.Get().item.FullWidth }, func() bool { return rowMemo.Get().isLast }, tokens)
	field.Label(readLabel)

	field.Children(func() {
		buildLabelColumn(o, labelWidth, tokens,
			readWithIcons, true,
			readSingleLine,
			readLabel, true,
			readDetail, true,
			readIcon, true,
		)
		if o.Bordered && !o.Vertical {
			buildOLEDColumnDivider(tokens)
		}
		buildValueColumn(o, tokens,
			nil, readContentKey, peekContent,
			readSingleLine,
			readValue, true,
			readDetail, true,
		)
	})
}

func newFieldContainer(id string, o Options, minColWidth float32, staticFullWidth bool, readFullWidth func() bool, readIsLast func() bool, tokens ui.Reader[*theme.Tokens]) ui.Element {
	var field ui.Element
	if o.Vertical {
		field = ui.Column().Style(
			s.MinWidth(0),
			s.Align(s.Stretch),
			s.Gap(theme.SpaceMicro),
		)
	} else {
		field = ui.Row().Style(
			s.MinWidth(0),
			s.Align(s.Stretch),
		)
	}
	if id != "" {
		field.Key(id)
	}
	field.Role(ui.RoleListItem)

	if minColWidth > 0 {
		if readFullWidth != nil {
			field.Style(s.Grow(1), s.Basis(func() s.Length {
				if readFullWidth() {
					return s.Percent(100)
				}
				return s.Px(minColWidth)
			}))
		} else {
			basis := s.Px(minColWidth)
			if staticFullWidth {
				basis = s.Percent(100)
			}
			field.Style(s.Basis(basis), s.Grow(1))
		}
	} else {
		field.Style(s.Width(s.Fill))
	}

	if o.Bordered {
		field.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			if minColWidth <= 0 && !readIsLast() {
				return s.Of(
					s.Background(tok.Surface.Canvas),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(dividerColor(tok)),
				)
			}
			return s.Of(
				s.Background(tok.Surface.Canvas),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
			)
		}))
	}
	return field
}

func buildOLEDColumnDivider(tokens ui.Reader[*theme.Tokens]) {
	ui.Show(func() bool { return tokens.Get().Traits.StrokeElevation }, func() {
		ui.Box().Style(
			s.Width(theme.BorderWidthBase),
			s.AlignSelf(s.Stretch),
			s.NoShrink(true),
			s.Background(func() s.Color { return dividerColor(tokens.Get()) }),
		).AccessHidden(true)
	})
}

func buildIconSlot(o Options, tokens ui.Reader[*theme.Tokens], readIcon func() *ui.SVG, reactiveIcon bool) {
	ui.Box().Style(
		s.Width(theme.IconSmall),
		s.Height(func() s.Length {
			_, font := fieldTypography(tokens.Get(), o.Compact)
			return s.Px(font * 1.5)
		}),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	).AccessHidden(true).Children(func() {
		if reactiveIcon {
			ui.Show(func() bool { return readIcon() != nil }, func() {
				ui.Icon(readIcon).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
				).AccessHidden(true)
			})
		} else if icon := readIcon(); icon != nil {
			ui.Icon(icon).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
			).AccessHidden(true)
		}
	})
}

func buildLabelColumn(
	o Options,
	labelWidth float32,
	tokens ui.Reader[*theme.Tokens],
	readWithIcons func() bool,
	reactiveWithIcons bool,
	readSingleLine func() bool,
	readLabel func() string,
	reactiveLabel bool,
	readDetail func() string,
	reactiveDetail bool,
	readIcon func() *ui.SVG,
	reactiveIcon bool,
) {
	label := ui.Column().Style(s.MinWidth(0))
	if !o.Vertical {
		label.Style(
			s.Width(labelWidth),
			s.MaxWidth(s.Percent(42)),
			s.NoShrink(true),
		)
	}
	label.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		padding, _ := fieldTypography(tok, o.Compact)
		single := readSingleLine()
		noDetail := readDetail() == ""
		compactLine := o.Compact && single && noDetail && !o.Vertical
		if compactLine {
			padding = 4
		}
		var attrs [7]s.Attr
		n := 0
		if o.Bordered {
			attrs[n] = s.Padding(padding, theme.SpaceControl)
			n++
			attrs[n] = s.Background(tok.Surface.Base)
			n++
		} else if !o.Vertical {
			attrs[n] = s.PaddingY(padding)
			n++
			attrs[n] = s.PaddingStart(0)
			n++
			attrs[n] = s.PaddingEnd(theme.SpaceControl)
			n++
		} else {
			attrs[n] = s.Padding(padding, 0)
			n++
		}
		if !o.Vertical && single && noDetail {
			attrs[n] = s.Justify(s.Center)
			n++
		} else {
			attrs[n] = s.Justify(s.Start)
			n++
		}
		if compactLine {
			attrs[n] = s.MinHeight(32)
			n++
		} else {
			attrs[n] = s.MinHeight(0)
			n++
		}
		return s.Of(attrs[:n]...)
	}))

	label.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
			s.Align(s.Start),
		).Children(func() {
			if reactiveWithIcons {
				ui.Show(readWithIcons, func() {
					buildIconSlot(o, tokens, readIcon, reactiveIcon)
				})
			} else if readWithIcons() {
				buildIconSlot(o, tokens, readIcon, reactiveIcon)
			}
			var txt ui.Element
			if reactiveLabel {
				txt = ui.Text(readLabel)
			} else {
				txt = ui.Text(readLabel())
			}
			txt.Style(
				s.Grow(1),
				s.MinWidth(0),
				s.LineHeight(1.5),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					_, font := fieldTypography(tok, o.Compact)
					if readSingleLine() {
						return s.Of(
							s.FontSize(font),
							s.TextColor(tok.Text.Muted),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					}
					return s.Of(
						s.FontSize(font),
						s.TextColor(tok.Text.Muted),
						s.SingleLine(false),
					)
				}),
			).Selectable()
			if reactiveLabel || reactiveDetail {
				txt.Tooltip(func() string {
					if readSingleLine() {
						return readLabel()
					}
					return ""
				})
			} else if readSingleLine() {
				txt.Tooltip(readLabel())
			}
		})
	})
}

func buildPlainValueText(
	o Options,
	tokens ui.Reader[*theme.Tokens],
	readSingleLine func() bool,
	readValue func() string,
	reactiveValue bool,
	reactiveDetail bool,
) {
	var txt ui.Element
	if reactiveValue {
		txt = ui.Text(readValue)
	} else {
		txt = ui.Text(readValue())
	}
	txt.Style(
		s.MinWidth(0),
		s.LineHeight(1.5),
		s.FontFeatures("tnum"),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			_, font := fieldTypography(tok, o.Compact)
			var attrs [5]s.Attr
			n := 0
			attrs[n] = s.FontSize(font)
			n++
			attrs[n] = s.TextColor(tok.Text.Primary)
			n++
			if readSingleLine() {
				attrs[n] = s.SingleLine(true)
				n++
				attrs[n] = s.Ellipsis("…")
				n++
			} else {
				attrs[n] = s.SingleLine(false)
				n++
			}
			if o.ValueEnd {
				attrs[n] = s.TextAlign(s.End)
				n++
			}
			return s.Of(attrs[:n]...)
		}),
	).Selectable()
	if reactiveValue || reactiveDetail {
		txt.Tooltip(func() string {
			if readSingleLine() {
				return readValue()
			}
			return ""
		})
	} else if readSingleLine() {
		txt.Tooltip(readValue())
	}
}

func buildValueColumn(
	o Options,
	tokens ui.Reader[*theme.Tokens],
	content func(),
	readContentKey func() contentSlotKey,
	peekContent func() func(),
	readSingleLine func() bool,
	readValue func() string,
	reactiveValue bool,
	readDetail func() string,
	reactiveDetail bool,
) {
	value := ui.Column().Style(
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
	)
	if !o.Vertical {
		value.Style(s.Grow(1))
	}
	value.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		padding, _ := fieldTypography(tok, o.Compact)
		single := readSingleLine()
		noDetail := readDetail() == ""
		compactLine := o.Compact && single && noDetail && !o.Vertical
		if compactLine {
			padding = 4
		}
		var padAttr s.Attr
		switch {
		case o.Bordered:
			padAttr = s.Padding(padding, theme.SpaceControl)
		case o.Vertical:
			padAttr = s.Padding(0, 0, padding, 0)
		default:
			padAttr = s.Padding(padding, 0)
		}
		if compactLine {
			return s.Of(padAttr, s.MinHeight(32), s.Justify(s.Center))
		}
		return s.Of(padAttr, s.MinHeight(0), s.Justify(s.Start))
	}))

	value.Children(func() {
		if readContentKey != nil {
			ui.DynamicOn(readContentKey, func(k contentSlotKey) {
				if k.hasContent {
					if fn := peekContent(); fn != nil {
						fn()
					}
					return
				}
				buildPlainValueText(o, tokens, readSingleLine, readValue, reactiveValue, reactiveDetail)
			})
		} else if content != nil {
			content()
		} else {
			buildPlainValueText(o, tokens, readSingleLine, readValue, reactiveValue, reactiveDetail)
		}

		if reactiveDetail {
			ui.Show(func() bool { return readDetail() != "" }, func() {
				ui.Text(readDetail).Style(
					s.MinWidth(0),
					s.LineHeight(1.5),
					s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
					s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
				).Selectable()
			})
		} else if d := readDetail(); d != "" {
			ui.Text(d).Style(
				s.MinWidth(0),
				s.LineHeight(1.5),
				s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
				s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
			).Selectable()
		}
	})
}
