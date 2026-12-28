package meter

import (
	"hash/fnv"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarStripItem describes one selectable vertical-bar tile in a BarStrip.
// Give each item a unique, non-empty ID that remains stable across updates;
// only the first occurrence of a non-empty ID can be selected. Later
// occurrences and items with empty IDs render as disabled tiles.
type BarStripItem struct {
	// ID uniquely identifies the tile for selection and reactive reconciliation.
	ID string
	// Label is the short bottom caption displayed below the bar, such as a
	// bucket name, date, or period label.
	Label string
	// ValueText is the short host-formatted reading displayed above the bar.
	// Unknown observations or empty text fall back to an em dash.
	ValueText string
	// Value is the observed magnitude used to scale the solid vertical fill.
	Value float64
	// Projection is an optional forecast total in the same unit as Value.
	// Values above Value paint a translucent cap extending the bar upward.
	Projection float64
	// Unknown marks a missing observation separately from an actual zero.
	Unknown bool
	// Tooltip provides optional expanded hover text; defaults to AccessibleLabel
	// or the combined label and reading.
	Tooltip string
	// AccessibleLabel overrides the tile's accessible name when non-empty.
	AccessibleLabel string
	// Color optionally overrides the observed bar ink. Unset or transparent
	// uses primary text ink when selected and muted text ink when resting.
	Color s.Color
	// Disabled marks this individual tile as unavailable for selection.
	Disabled bool
}

// BarStripOptions configures selection, shared scale, and tile sizing for BarStrip.
// Disable the entire strip with native Element.Disabled on the returned element
// or an ancestor container.
type BarStripOptions struct {
	// Label is the accessible group name for the strip.
	Label prop.Text
	// SelectedID returns the currently selected item ID.
	SelectedID prop.Text
	// OnSelect is invoked with an item's ID when an enabled tile is activated.
	OnSelect func(id string)
	// Scale optionally fixes the shared maximum across all tiles. Zero,
	// negative, or non-finite values auto-scale from the visible items.
	Scale prop.Float64
	// BarHeight sets the vertical bar track height in DIPs (defaults to 38).
	BarHeight float32
	// MinTileWidth sets the minimum width of each tile in DIPs (defaults to 52).
	MinTileWidth float32
	// MaxTileWidth sets the maximum width of each tile in DIPs (defaults to 96).
	MaxTileWidth float32
}

type barStripRow struct {
	item        BarStripItem
	selectable  bool
	targetToken uint64
	topText     string
	a11yName    string
	tooltip     string
}

type barStripRowsPlan struct {
	keys      []string
	byKey     map[string]barStripRow
	autoScale float64
}

func equalBarStripItems(a, b []BarStripItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !sameBarStripItem(a[i], b[i]) {
			return false
		}
	}
	return true
}

func sameBarStripItem(x, y BarStripItem) bool {
	if !metertrack.SameFloat64(x.Value, y.Value) || !metertrack.SameFloat64(x.Projection, y.Projection) {
		return false
	}
	x.Value, y.Value, x.Projection, y.Projection = 0, 0, 0, 0
	return x == y
}

func barStripTargetToken(id string, selectable, disabled bool) uint64 {
	if !selectable || disabled || id == "" {
		return 0
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return h.Sum64() | 1
}

// Encode row kind ("e" empty, "u" first occurrence, "d" duplicate), index/occurrence,
// and the sanitized ID part so distinct items can never collide on a shared key.
func uniqueBarStripRowKey(id string, index int, seenID map[string]int, usedKey map[string]int) (rowKey string, selectable bool) {
	var base string
	if id == "" {
		base = "bar:e:" + strconv.Itoa(index)
	} else {
		occ := seenID[id]
		seenID[id] = occ + 1
		part := keyutil.KeyPart(id)
		if occ == 0 {
			selectable = true
			base = "bar:u:0:" + part
		} else {
			base = "bar:d:" + strconv.Itoa(occ) + ":" + part
		}
	}
	col := usedKey[base]
	usedKey[base] = col + 1
	if col == 0 {
		return base, selectable
	}
	return base + "#" + strconv.Itoa(col), selectable
}

func resolveBarStripRow(item BarStripItem, selectable bool) barStripRow {
	known := !item.Unknown && metercore.IsFinite(item.Value) && item.Value >= 0
	reading := ""
	if known {
		reading = item.ValueText
	}
	top := reading
	if top == "" {
		top = "—"
	}
	a11y := item.AccessibleLabel
	if a11y == "" {
		if item.Label != "" || reading != "" {
			a11y = metercore.JoinNonEmpty(" · ", item.Label, top)
		} else if item.ID != "" {
			a11y = item.ID
		} else {
			a11y = top
		}
	}
	tip := item.Tooltip
	if tip == "" {
		tip = a11y
	}
	return barStripRow{
		item:        item,
		selectable:  selectable,
		targetToken: barStripTargetToken(item.ID, selectable, item.Disabled),
		topText:     top,
		a11yName:    a11y,
		tooltip:     tip,
	}
}

// BarStrip displays a horizontal row of selectable vertical-bar tiles that
// share a common magnitude scale. Each tile pairs a short top reading, a
// vertical bar with an optional forecast cap, and a compact bottom caption.
func BarStrip[V ui.ListValue[BarStripItem]](items V, o BarStripOptions) ui.Element {
	readItems := readers.ListOf[BarStripItem](items).Snapshot()
	return mountBarStrip(readItems, o)
}

func mountBarStrip(readItems func() []BarStripItem, o BarStripOptions) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	dims := metercore.ResolveBarStripDimensions(o.BarHeight, o.MinTileWidth, o.MaxTileWidth)

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
		s.Align(s.Stretch),
	)
	if o.Label != nil {
		root.Role(ui.RoleGroup).Label(o.Label)
	}
	tokens := paintutil.ObserveTheme(root)
	tokenStamp := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })
	avail := metertrack.ObserveAvailability(root)

	var curItems []BarStripItem
	var hasItems bool
	itemsVer := readers.VersionMemo(func() bool {
		next := readItems()
		if !hasItems || !equalBarStripItems(curItems, next) {
			curItems = next
			hasItems = true
			return true
		}
		return false
	})

	rowsMemo := readers.MemoFunc(func() *barStripRowsPlan {
		itemsVer.Get()
		src := curItems
		samples := make([]metercore.BarStripSample, len(src))
		keys := make([]string, 0, len(src))
		byKey := make(map[string]barStripRow, len(src))
		seenID := make(map[string]int, len(src))
		usedKey := make(map[string]int, len(src))
		for i, it := range src {
			samples[i] = metercore.BarStripSample{
				Value:      it.Value,
				Projection: it.Projection,
				Unknown:    it.Unknown,
			}
			rk, selectable := uniqueBarStripRowKey(it.ID, i, seenID, usedKey)
			keys = append(keys, rk)
			byKey[rk] = resolveBarStripRow(it, selectable)
		}
		return &barStripRowsPlan{
			keys:      keys,
			byKey:     byKey,
			autoScale: metercore.BarStripScale(samples, 0),
		}
	}, nil)

	scaleMemo := ui.NewMemo(func() float64 {
		explicit := readFloatOrZero(o.Scale)
		if metercore.FinitePositive(explicit) {
			return explicit
		}
		return rowsMemo.Get().autoScale
	})

	root.Children(func() {
		metertrack.ForRows(func() []string { return rowsMemo.Get().keys }, func(rowKey string) {
			mountBarStripTile(rowKey, &alive, dims, rowsMemo, scaleMemo, tokenStamp, o.SelectedID, o.OnSelect, tokens, avail)
		})
	})

	return root
}

func mountBarStripTile(
	rowKey string,
	alive *bool,
	dims metercore.BarStripDimensions,
	rowsMemo ui.Reader[*barStripRowsPlan],
	scaleMemo *ui.Memo[float64],
	tokenStamp ui.Reader[uint64],
	selectedID prop.Text,
	onSelect func(string),
	tokens ui.Reader[*theme.Tokens],
	avail metertrack.HostAvailability,
) {
	var curRow barStripRow
	var hasRow bool
	rowVer := readers.VersionMemo(func() bool {
		next := rowsMemo.Get().byKey[rowKey]
		if !hasRow || next.selectable != curRow.selectable || !sameBarStripItem(next.item, curRow.item) {
			curRow = next
			hasRow = true
			return true
		}
		return false
	})
	readRow := func() barStripRow { rowVer.Get(); return curRow }
	peekRow := func() barStripRow { rowVer.Peek(); return curRow }

	var curShare metercore.BarStripShare
	shareVer := readers.VersionMemo(func() bool {
		it := readRow().item
		next := metercore.ComputeBarStripShare(metercore.BarStripSample{
			Value:      it.Value,
			Projection: it.Projection,
			Unknown:    it.Unknown,
		}, scaleMemo.Get())
		return updateReading(&curShare, next)
	})
	readShare := func() metercore.BarStripShare { shareVer.Get(); return curShare }
	peekShare := func() metercore.BarStripShare { shareVer.Peek(); return curShare }

	isSelected := ui.NewMemo(func() bool {
		row := readRow()
		return row.selectable && prop.ReadText(selectedID) == row.item.ID
	})
	itemDisabled := ui.NewMemo(func() bool {
		row := readRow()
		return !row.selectable || row.item.Disabled
	})
	tileDisabled := ui.NewMemo(func() bool {
		return avail.Disabled.Get() || itemDisabled.Get()
	})

	tile := button.Button(
		func() string { return readRow().a11yName },
		button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Selected: isSelected.Get,
			},
			Content: func() {
				ui.Text(func() string { return readRow().topText }).Style(
					paintutil.MicroSize(tokens),
					s.FontWeight(s.Semibold),
					s.FontFeatures("tnum"),
					s.LineHeight(theme.LineHeightCompact),
					s.SingleLine(true),
					s.MinWidth(0),
					s.MaxWidth(s.Fill),
					s.TextAlign(s.Center),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						if tileDisabled.Get() {
							return tok.Disabled.Text
						}
						if isSelected.Get() {
							return tok.Text.Primary
						}
						return tok.Text.Secondary
					}),
				)

				bar := ui.Box().Style(
					s.Width(dims.BarWidth),
					s.Height(dims.BarHeight),
					s.NoShrink(true),
				).IgnoreInput(true).AccessHidden(true)

				bar.Draw(func(p *ui.Painter, r ui.Rect) {
					if r.W <= 0 || r.H <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
						return
					}
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					row := peekRow()
					share := peekShare()
					active := isSelected.Peek()
					disabled := tileDisabled.Peek()

					railColor := paintutil.PainterColor(p, tok, tok.Surface.Well)
					railRad := metercore.TrackRadius(r.W, tok.Radius.Control)
					p.Fill(r, railColor, railRad)

					obsH, projH := metercore.BarStripFillHeights(share, r.H)
					fillRad := metercore.TrackRadius(r.W, tok.Radius.Small)

					custom := metertrack.Ink(p, tok, row.item.Color, s.Color{})
					hasCustom := custom.IsSet()

					if projH > obsH {
						capBase := tok.Text.Secondary
						if disabled {
							capBase = tok.Disabled.Icon
						} else if hasCustom {
							capBase = custom
						}
						capRect := ui.Rect{X: r.X, Y: r.Y + r.H - projH, W: r.W, H: projH}
						p.Fill(capRect, projectionTint(tok, paintutil.PainterColor(p, tok, capBase), railColor), fillRad)
					}
					if obsH > 0 {
						fillInk := tok.Text.Muted
						if disabled {
							fillInk = tok.Disabled.Icon
						} else if hasCustom {
							fillInk = custom
						} else if active {
							fillInk = tok.Text.Primary
						}
						barRect := ui.Rect{X: r.X, Y: r.Y + r.H - obsH, W: r.W, H: obsH}
						p.Fill(barRect, paintutil.PainterColor(p, tok, fillInk), fillRad)
					}
				})

				type barPaintSnap struct {
					share    metercore.BarStripShare
					selected bool
					disabled bool
					color    s.Color
					stamp    uint64
				}
				paintutil.RepaintOn(func() any {
					return barPaintSnap{
						share:    readShare(),
						selected: isSelected.Get(),
						disabled: tileDisabled.Get(),
						color:    readRow().item.Color,
						stamp:    tokenStamp.Get(),
					}
				}, bar)

				ui.Text(func() string { return readRow().item.Label }).Style(
					paintutil.MicroSize(tokens),
					s.FontFeatures("tnum"),
					s.LineHeight(theme.LineHeightCompact),
					s.SingleLine(true),
					s.MinWidth(0),
					s.MaxWidth(s.Fill),
					s.TextAlign(s.Center),
					s.FontWeight(func() s.Weight {
						if isSelected.Get() {
							return s.Semibold
						}
						return s.Regular
					}),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						if tileDisabled.Get() {
							return tok.Disabled.Text
						}
						if isSelected.Get() {
							return tok.Text.Primary
						}
						return tok.Text.Tertiary
					}),
				)
			},
		},
	).Key(rowKey).Tooltip(func() string { return readRow().tooltip }).
		Disabled(itemDisabled.Get).
		Style(
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(dims.MinTileWidth),
			s.MaxWidth(dims.MaxTileWidth),
			s.Height(s.Auto),
			s.Direction(s.Vertical),
			s.Align(s.Center),
			s.Gap(theme.SpaceMicro),
			s.PaddingY(theme.SpaceTight),
			s.PaddingX(theme.SpaceMicro),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				selected := isSelected.Get()
				restBorder := tok.Border.Frame
				hoverBorder := tok.Border.FrameHover
				pressBorder := tok.Border.Control
				if selected {
					restBorder = tok.Selection.Border
					hoverBorder = tok.Selection.Border
					pressBorder = tok.Selection.Border
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(tok.Surface.Card),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(restBorder),
					s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(hoverBorder)),
					s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(pressBorder), s.Scale(1)),
					s.Disabled(s.Background(tok.Disabled.Surface), s.BorderColor(tok.Disabled.Border), s.Scale(1)),
				)
			}),
		)

	if onSelect != nil {
		metertrack.BindAction(tile, alive, metertrack.ActionOptions{
			Unavailable: avail.InputUnavailable,
			Token: func() uint64 {
				return peekRow().targetToken
			},
		}, func() {
			row := peekRow()
			if row.targetToken == 0 {
				return
			}
			onSelect(row.item.ID)
		})
	}
}
