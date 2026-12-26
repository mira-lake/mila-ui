package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

type tryOnDeferredRowSpec struct {
	label string
	role  func(*uitheme.Tokens) (style.Color, style.Color)
}

var tryOnDeferredRows = []tryOnDeferredRowSpec{
	{label: "Canvas", role: func(t *uitheme.Tokens) (style.Color, style.Color) { return t.Surface.Canvas, t.Accent.Blue.Mark }},
	{label: "Raised", role: func(t *uitheme.Tokens) (style.Color, style.Color) {
		return t.Surface.Raised, t.Accent.Purple.Mark
	}},
	{label: "Overlay", role: func(t *uitheme.Tokens) (style.Color, style.Color) {
		return t.Surface.Overlay, t.Accent.Teal.Mark
	}},
	{label: "Primary", role: func(t *uitheme.Tokens) (style.Color, style.Color) {
		return t.Action.Primary, t.Accent.Green.Mark
	}},
	{label: "Focus", role: func(t *uitheme.Tokens) (style.Color, style.Color) { return t.Focus.Ring, t.Accent.Amber.Mark }},
	{label: "Brand", role: func(t *uitheme.Tokens) (style.Color, style.Color) { return t.Brand.Primary, t.Accent.Brand.Mark }},
}

func renderTryOnDeferredList(state *foundationTryOnCardState, presetName func() string, compact func() bool) {
	c := ui.Current()
	tokens := uitheme.TokensOf()
	query := ui.NewMemo(func() string { return strings.ToLower(strings.TrimSpace(state.query.Get())) })
	// Role names stay unique and stable across filters.
	var curFiltered []string
	var hasFiltered bool
	filteredVer := memoVersion(func() bool {
		q := query.Get()
		matched := make([]string, 0, len(tryOnDeferredRows))
		for _, spec := range tryOnDeferredRows {
			if q != "" && !strings.Contains(strings.ToLower(spec.label), q) {
				color, _ := spec.role(tokens.Get())
				if !strings.Contains(strings.ToLower(uitheme.FormatHex(color)), q) {
					continue
				}
			}
			matched = append(matched, spec.label)
		}
		if !hasFiltered || !stringsEqual(curFiltered, matched) {
			curFiltered, hasFiltered = matched, true
			return true
		}
		return false
	})
	getFiltered := func() []string { filteredVer.Get(); return curFiltered }
	lastQuery := query.Peek()
	ui.Watch(query.Get, func(q, _ string) {
		if q == lastQuery {
			return
		}
		lastQuery = q
		state.scroll.ScrollTo(0, 0)
		first := ""
		filteredVer.Peek()
		if len(curFiltered) > 0 {
			first = curFiltered[0]
		}
		state.selectedRow.Set(first)
	})
	readers.WatchUint64(filteredVer.Get, func(_, _ uint64) {
		rows := curFiltered
		if len(rows) == 0 {
			state.selectedRow.Set("")
		} else if !stringContains(rows, state.selectedRow.Peek()) {
			state.selectedRow.Set(rows[0])
		}
	})

	visibleTitle := func() string {
		if compact != nil && compact() {
			return foundationCopy(c.Locale(), "TryOnDeferredListTitleCompact")
		}
		return foundationCopy(c.Locale(), "TryOnDeferredListTitle")
	}
	ui.Column().Key("deferred-list-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text(visibleTitle).Style(tryOnMicro(), style.FontWeight(style.Semibold), style.TextColor(uitheme.Color(foundationTertiary)), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
			ui.Show(textDiffers(query, ""), func() {
				foundationLiveText(func() string { return fmt.Sprintf("%d/%d", len(getFiltered()), len(tryOnDeferredRows)) }, uitheme.TextMono, foundationTertiary).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true))
			})
		})
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(78), style.Padding(3), style.Overflow(style.Clip), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Control), style.Background(t.Surface.Inset), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Hairline))
		})).Children(func() {
			ui.Show(func() bool { return len(getFiltered()) == 0 }, func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
					ui.Text(liveFoundation("TryOnListEmpty")).Style(tryOnMicro(), style.TextColor(uitheme.Color(foundationTertiary)))
				})
			}, func() {
				ui.List(getFiltered, stringKey, func(label string, r ui.ListRow) {
					for _, spec := range tryOnDeferredRows {
						if spec.label == label {
							renderTryOnRow(spec, r)
							return
						}
					}
				}).RowHeight(24).Select(state.selectedRow).SelectionColor(style.Transparent).
					RowLabel(stringKey).
					Label(func() string { return presetName() + " · " + foundationCopy(c.Locale(), "TryOnDeferredListTitle") }).
					Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
					TrackScroll(state.scroll)
			})
		})
	})
}

func renderTryOnRow(spec tryOnDeferredRowSpec, r ui.ListRow) {
	tokens := uitheme.TokensOf()
	r.Element().Group()
	row := ui.Row().Style(style.Width(style.Fill), style.Height(24), style.Padding(0, 8), style.PaddingStart(10), style.Gap(6), style.Align(style.Center), style.Justify(style.SpaceBetween),
		uitheme.Style(func(t *uitheme.Tokens) style.Attr {
			selected := r.Selected()
			return style.Of(t.InteractiveStyle(selected, false, false),
				style.GroupHover(style.Background(t.InteractiveSurface(selected, true, false))),
				style.GroupPressed(style.Background(t.InteractiveSurface(selected, false, true))))
		}))
	foundationMark(row, func() bool { return ui.Untrack(r.Selected) })
	row.Children(func() {
		ui.Row().Style(style.Gap(6), style.Align(style.Center), style.MinWidth(0)).Children(func() {
			ui.Box().Style(style.Width(7), style.Height(7), style.Radius(uitheme.RadiusPill), style.NoShrink(true), style.Background(uitheme.Color(func(t *uitheme.Tokens) style.Color {
				_, dot := spec.role(t)
				return t.TintColor(dot, t.Text.Tertiary, t.DefaultTint)
			}))).AccessHidden(true)
			ui.Text(spec.label).Style(tryOnMicro(), style.TextColor(uitheme.Color(foundationPrimary)))
		})
		foundationLiveText(func() string { col, _ := spec.role(tokens.Get()); return uitheme.FormatHex(col) }, uitheme.TextMono, foundationTertiary).Style(style.SingleLine(true))
	})
}
