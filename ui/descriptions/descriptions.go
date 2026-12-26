package descriptions

import (
	"flag"
	"reflect"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DescriptionItem is one read-only field. ID must be stable, non-empty, and
// unique within reactive lists (static lists may omit IDs). Under go test,
// empty or duplicate IDs in reactive lists panic explicitly; in production
// builds they fall back deterministically to collision-free internal keys so no
// rows are silently dropped. Value is caller-formatted,
// including units or missing-value wording; an empty string stays empty.
// Content, when set, replaces Value and builds immediately in the current
// scope. Detail is optional supporting text. FullWidth starts a separate full
// row in a flowing multicolumn list. Icon decorates the label; lists
// containing any non-nil icon reserve that slot for every label. SingleLine
// ellipsizes the label and plain value while retaining their original text for
// selection, accessibility and tooltips. It does not constrain Content or
// Detail.
//
// Label, Value, Detail, and Icon accept reactive getters (or prop.Str for
// static text) and update a mounted field in place without remounting Content
// or losing focus.
//
// In reactive item lists, switching a row with the same ID between Content and
// plain Value—or replacing Content with a different function—updates the value
// slot automatically. When replacing a closure created by the same factory
// function with different captured state or behavior, set a distinct
// ContentKey to remount that value slot while preserving sibling rows and
// keeping reorder focus intact when ContentKey stays unchanged.
type DescriptionItem struct {
	// ID is a stable, non-empty, unique identifier within reactive item lists (optional for static lists).
	// Under go test, empty or duplicate reactive IDs panic; in production builds
	// deterministic internal disambiguation preserves all rows without dropping data.
	ID string
	// Label is the field name shown beside or above the value.
	Label prop.Text
	// Value is the caller-formatted plain value text when Content is nil.
	Value prop.Text
	// Detail is optional supporting text rendered beneath the value.
	Detail prop.Text
	// Icon optionally decorates the label with a leading glyph.
	Icon func() *ui.SVG
	// Content replaces Value with custom child elements built synchronously in the current scope.
	Content func()
	// ContentKey forces the Content slot to remount when its value changes for an existing ID.
	ContentKey string
	// FullWidth places this item on its own full-width row in flowing multicolumn layouts.
	FullWidth bool
	// SingleLine ellipsizes plain Label and Value text onto one line while preserving full tooltips.
	SingleLine bool
}

// Options controls one read-only field list. Label optionally supplies the
// accessible name for the list. Compact reduces row spacing; Bordered adds a
// frame, row dividers and a shaded label column. Vertical places labels above
// values. Inline packs plain horizontal pairs at their natural widths and
// wraps whole fields as needed. ValueEnd aligns plain values to the trailing
// edge. LabelWidth defaults to 112 DIPs and is capped at 42 percent of
// each field's width. MinColumnWidth > 0 enables native flex
// wrapping: fields prefer this width, share the available row and shrink to
// one column in a narrow container.
type Options struct {
	// Label supplies an optional accessible name for the field list.
	Label prop.Text
	// Compact reduces row padding and uses compact label typography.
	Compact bool
	// Bordered frames the list with an outer border, row dividers, and a shaded label column.
	Bordered bool
	// Vertical stacks labels above values instead of placing them side by side.
	Vertical bool
	// Inline packs horizontal pairs without row padding and ignores LabelWidth
	// and MinColumnWidth. Bordered or Vertical disables Inline.
	Inline bool
	// ValueEnd aligns plain values to the trailing horizontal edge.
	ValueEnd bool
	// LabelWidth sets the label column width in DIPs (defaults to 112, capped at 42% of field width).
	LabelWidth float32
	// MinColumnWidth enables flowing multicolumn wrapping when positive, setting each column's preferred width in DIPs.
	MinColumnWidth float32
}

const maxLayoutWidthDIP float32 = 16384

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
	return min(w, maxLayoutWidthDIP)
}

func normalizedMinColumnWidth(w float32) float32 {
	if !uimath.FinitePositive(w) {
		return 0
	}
	return min(w, maxLayoutWidthDIP)
}

func buildReactiveSnapshot(raw []DescriptionItem) *itemsSnapshot {
	items := slices.Clone(raw)
	ids := make([]string, len(items))
	byID := make(map[string]int, len(items))
	strict := flag.Lookup("test.v") != nil
	needsDisambig := false
	for i, item := range items {
		if item.ID == "" {
			if strict {
				panic("descriptions: reactive DescriptionItem.ID must be non-empty at index " + strconv.Itoa(i))
			}
			needsDisambig = true
			continue
		}
		if _, dup := byID[item.ID]; dup {
			if strict {
				panic("descriptions: duplicate reactive DescriptionItem.ID " + strconv.Quote(item.ID) + " at index " + strconv.Itoa(i))
			}
			needsDisambig = true
			continue
		}
		ids[i] = item.ID
		byID[item.ID] = i
	}
	if !needsDisambig {
		return &itemsSnapshot{items: items, ids: ids, byID: byID}
	}
	clear(byID)
	counts := make(map[string]int, len(items))
	emptyCount := 0
	for i, item := range items {
		var key string
		if item.ID == "" {
			key = "empty:" + strconv.Itoa(emptyCount)
			emptyCount++
		} else {
			counts[item.ID]++
			if counts[item.ID] == 1 {
				key = "id:" + item.ID
			} else {
				key = "dup:" + strconv.Itoa(counts[item.ID]) + ":" + item.ID
			}
		}
		ids[i] = key
		byID[key] = i
	}
	return &itemsSnapshot{items: items, ids: ids, byID: byID}
}

type itemsSnapshot struct {
	ids   []string
	items []DescriptionItem
	byID  map[string]int
}

type rowSnapshot struct {
	item   DescriptionItem
	isLast bool
}

func makeContentSlotKey(item DescriptionItem) string {
	if item.Content == nil {
		return ""
	}
	return strconv.FormatUint(uint64(reflect.ValueOf(item.Content).Pointer()), 16) + "\x00" + item.ContentKey
}

func anyLiveIcon(items []DescriptionItem) bool {
	for _, item := range items {
		if item.Icon != nil && item.Icon() != nil {
			return true
		}
	}
	return false
}

// Descriptions presents related fields through native text and list semantics,
// following theme.TokensOf() reactively across Light, Dark, Pure Black OLED,
// and HighContrast switches. It owns no data, selection model, clock or
// actions. Text remains selectable; optional Content retains the native
// behavior of its supplied controls. Reactive item lists require stable,
// non-empty, unique DescriptionItem.ID values so reordering or updates preserve
// Content identity and keyboard focus; under go test empty or duplicate
// reactive IDs panic, while production builds assign deterministic
// collision-free internal keys so no rows are dropped.
func Descriptions[V ui.ListValue[DescriptionItem]](items V, o Options) ui.Element {
	list := readers.ListOf[DescriptionItem](items)
	return mountDescriptions(list.Static, list.Live, o)
}

func mountDescriptions(staticItems []DescriptionItem, liveItems func() []DescriptionItem, o Options) ui.Element {
	tokens := theme.TokensOf()
	o.Inline = o.Inline && !o.Vertical && !o.Bordered
	minColWidth := normalizedMinColumnWidth(o.MinColumnWidth)
	labelWidth := normalizedLabelWidth(o.LabelWidth)

	var root ui.Element
	if o.Inline {
		root = ui.Row().Style(
			s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Start),
			s.GapX(theme.SpaceSection), s.GapY(theme.SpaceMicro),
		)
	} else if minColWidth > 0 {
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
	if o.Label != nil {
		root.Label(o.Label)
	}
	if o.Bordered {
		if minColWidth > 0 {
			root.Style(
				s.Overflow(s.Clip),
				theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(tok.Recipes.Panel, s.Background(tok.Border.Quiet))
				}),
			)
		} else {
			root.Style(
				s.Overflow(s.Clip),
				paintutil.Panel(tokens),
			)
		}
	}

	if liveItems != nil {
		snapMemo := ui.NewMemoFunc(func() *itemsSnapshot {
			return buildReactiveSnapshot(liveItems())
		}, nil)

		withIconsMemo := ui.NewMemo(func() bool {
			return anyLiveIcon(snapMemo.Get().items)
		})

		return root.Children(func() {
			mount.ForStrings(func() []string { return snapMemo.Get().ids }, func(id string) {
				snap := snapMemo.Peek()
				var initial DescriptionItem
				if idx, ok := snap.byID[id]; ok && idx >= 0 && idx < len(snap.items) {
					initial = snap.items[idx]
				} else {
					initial = DescriptionItem{ID: id}
				}
				lastItem := initial
				rowMemo := ui.NewMemoFunc(func() *rowSnapshot {
					snap := snapMemo.Get()
					idx, ok := snap.byID[id]
					if !ok || idx < 0 || idx >= len(snap.items) {
						return &rowSnapshot{item: lastItem, isLast: true}
					}
					lastItem = snap.items[idx]
					return &rowSnapshot{
						item:   lastItem,
						isLast: idx == len(snap.items)-1,
					}
				}, nil)
				buildReactiveField(rowMemo, id, initial, withIconsMemo.Get, o, minColWidth, labelWidth, tokens)
			})
		})
	}

	hasIconSlot := false
	for _, item := range staticItems {
		if item.Icon != nil {
			hasIconSlot = true
			break
		}
	}
	readWithIcons := func() bool { return false }
	if hasIconSlot {
		withIconsMemo := ui.NewMemo(func() bool {
			return anyLiveIcon(staticItems)
		})
		readWithIcons = withIconsMemo.Get
	}
	return root.Children(func() {
		for i, item := range staticItems {
			buildStaticField(item, i == len(staticItems)-1, readWithIcons, hasIconSlot, o, minColWidth, labelWidth, tokens)
		}
	})
}

func buildStaticField(item DescriptionItem, isLast bool, readWithIcons func() bool, reactiveWithIcons bool, o Options, minColWidth, labelWidth float32, tokens ui.Reader[*theme.Tokens]) {
	hasLabel := item.Label != nil
	hasValue := item.Value != nil
	hasDetail := item.Detail != nil
	hasIcon := item.Icon != nil

	readLabel := func() string { return prop.ReadText(item.Label) }
	readValue := func() string { return prop.ReadText(item.Value) }
	readDetail := func() string { return prop.ReadText(item.Detail) }
	readIcon := func() *ui.SVG {
		if item.Icon != nil {
			return item.Icon()
		}
		return nil
	}

	field := newFieldContainer(item.ID, o, minColWidth, item.FullWidth, nil, func() bool { return isLast }, tokens)
	if hasLabel {
		field.Label(item.Label)
	} else {
		field.Label("")
	}

	field.Children(func() {
		buildLabelColumn(o, labelWidth, tokens,
			readWithIcons, reactiveWithIcons,
			func() bool { return item.SingleLine },
			readLabel, hasLabel,
			readDetail, hasDetail,
			readIcon, hasIcon,
		)
		if o.Bordered && !o.Vertical {
			buildOLEDColumnDivider(tokens)
		}
		buildValueColumn(o, tokens,
			item.Content, nil,
			func() bool { return item.SingleLine },
			readValue, hasValue,
			readDetail, hasDetail,
		)
	})
}

func buildReactiveField(rowMemo *ui.Memo[*rowSnapshot], rowKey string, initial DescriptionItem, readWithIcons func() bool, o Options, minColWidth, labelWidth float32, tokens ui.Reader[*theme.Tokens]) {
	readLabel := func() string { return prop.ReadText(rowMemo.Get().item.Label) }
	readValue := func() string { return prop.ReadText(rowMemo.Get().item.Value) }
	readDetail := func() string { return prop.ReadText(rowMemo.Get().item.Detail) }
	readIcon := func() *ui.SVG {
		if fn := rowMemo.Get().item.Icon; fn != nil {
			return fn()
		}
		return nil
	}
	readSingleLine := func() bool { return rowMemo.Get().item.SingleLine }

	field := newFieldContainer(rowKey, o, minColWidth, initial.FullWidth, func() bool { return rowMemo.Get().item.FullWidth }, func() bool { return rowMemo.Get().isLast }, tokens)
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
			nil, rowMemo,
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

	if o.Inline || minColWidth > 0 {
		basis := s.Px(minColWidth)
		if o.Inline {
			basis = s.Auto
			field.Style(s.MaxWidth(s.Fill))
		} else {
			field.Style(s.Grow(1))
		}
		if readFullWidth != nil {
			field.Style(s.Basis(func() s.Length {
				if readFullWidth() {
					return s.Percent(100)
				}
				return basis
			}))
		} else if staticFullWidth {
			field.Style(s.Basis(s.Percent(100)))
		} else {
			field.Style(s.Basis(basis))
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
					s.BorderColor(tok.Border.Quiet),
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
	ui.Show(func() bool {
		tok := tokens.Get()
		return tok.Surface.Base == tok.Surface.Canvas
	}, func() {
		ui.Box().Style(
			s.Width(theme.BorderWidthBase),
			s.AlignSelf(s.Stretch),
			s.NoShrink(true),
			s.Background(func() s.Color { return tokens.Get().Border.Quiet }),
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
					paintutil.MutedText(tokens),
				).AccessHidden(true)
			})
		} else if icon := readIcon(); icon != nil {
			ui.Icon(icon).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				paintutil.MutedText(tokens),
			).AccessHidden(true)
		}
	})
}

func labelColumn(o Options, labelWidth float32, tokens ui.Reader[*theme.Tokens], readSingleLine func() bool, readDetail func() string) ui.Element {
	label := ui.Column().Style(s.MinWidth(0))
	if o.Inline {
		return label.Style(s.PaddingEnd(theme.SpaceInline))
	}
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
	return label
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
	label := labelColumn(o, labelWidth, tokens, readSingleLine, readDetail)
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

func valueColumn(o Options, tokens ui.Reader[*theme.Tokens], readSingleLine func() bool, readDetail func() string) ui.Element {
	value := ui.Column().Style(s.Gap(theme.SpaceMicro))
	if !o.Vertical {
		value.Style(s.Grow(1))
	}
	if o.Inline {
		// Reserve space for a short value or ellipsis even if the label
		// alone could consume the whole row.
		return value.Style(s.MinWidth(theme.SpaceSection))
	}
	value.Style(s.MinWidth(0), s.Dynamic(func() s.Attr {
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
	return value
}

func buildValueColumn(
	o Options,
	tokens ui.Reader[*theme.Tokens],
	content func(),
	rowMemo *ui.Memo[*rowSnapshot],
	readSingleLine func() bool,
	readValue func() string,
	reactiveValue bool,
	readDetail func() string,
	reactiveDetail bool,
) {
	value := valueColumn(o, tokens, readSingleLine, readDetail)
	value.Children(func() {
		if rowMemo != nil {
			mount.KeyedString(func() string {
				return makeContentSlotKey(rowMemo.Get().item)
			}, func(k string) {
				if k != "" {
					if fn := rowMemo.Peek().item.Content; fn != nil {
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
					paintutil.Caption(tokens),
				).Selectable()
			})
		} else if d := readDetail(); d != "" {
			ui.Text(d).Style(
				s.MinWidth(0),
				s.LineHeight(1.5),
				paintutil.Caption(tokens),
			).Selectable()
		}
	})
}
