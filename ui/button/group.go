package button

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toggleGroupPad float32 = 3
	toggleGroupGap float32 = 2

	toggleEnterFadeDur  = 110 * time.Millisecond
	toggleEnterScaleDur = 135 * time.Millisecond
	toggleJoinDur       = 140 * time.Millisecond
	toggleExitFadeDur   = 95 * time.Millisecond
	toggleExitScaleDur  = 115 * time.Millisecond
	toggleSplitDur      = 120 * time.Millisecond
)

var (
	toggleItemBaseStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	toggleRingOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(2),
	)
)

// ToggleItem describes one independent on/off member of a ToggleGroup.
// IDs must be nonempty and unique within the group; Label is required,
// including for icon-only items. On holds caller-owned boolean state (pass a
// writable *ui.Signal[bool] to allow toggling, or a read-only ui.Reader[bool]
// or nil to leave the item read-only/unavailable).
type ToggleItem struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	On                     ui.Reader[bool]
	Disabled               bool
}

// ToggleGroupOptions configures a compact multiple-selection toggle strip.
// IconOnly renders square icon items with native tooltips while keeping Label
// as the accessible name. OnChange runs once after native input flips an item's
// caller-owned On value; rendering and external updates never invoke it.
type ToggleGroupOptions struct {
	Label            string
	LabelFunc        func() string
	Size             Size
	IconOnly         bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnChange         func(id string, on bool)
}

type toggleIndexedItem struct {
	item   ToggleItem
	prevID string
	prevOn ui.Reader[bool]
	nextID string
	nextOn ui.Reader[bool]
	nextOk bool
}

type toggleGroupIndex struct {
	keys  []string
	byKey map[string]toggleIndexedItem
}

func toggleItemWritable(r ui.Reader[bool]) bool {
	sig, ok := r.(*ui.Signal[bool])
	return ok && sig != nil
}

func buildToggleGroupIndex(items []ToggleItem) *toggleGroupIndex {
	keys := make([]string, len(items))
	byKey := make(map[string]toggleIndexedItem, len(items))
	seen := make(map[string]int, len(items))
	for i, it := range items {
		k := it.ID
		if k == "" {
			k = fmt.Sprintf("__mila-tg-empty-%d", i)
		}
		if cnt := seen[k]; cnt > 0 {
			k = fmt.Sprintf("%s#%d", k, cnt)
		}
		seen[it.ID]++
		keys[i] = k
	}
	for i, it := range items {
		entry := toggleIndexedItem{item: it}
		if i > 0 {
			entry.prevID = keys[i-1]
			entry.prevOn = items[i-1].On
		}
		if i+1 < len(items) {
			entry.nextID = keys[i+1]
			entry.nextOn = items[i+1].On
			entry.nextOk = !items[i+1].Disabled && toggleItemWritable(items[i+1].On)
		}
		byKey[keys[i]] = entry
	}
	return &toggleGroupIndex{keys: keys, byKey: byKey}
}

func readToggleReader(r ui.Reader[bool]) bool {
	if isNilReader(r) {
		return false
	}
	return r.Get()
}

func peekToggleReader(r ui.Reader[bool]) bool {
	if isNilReader(r) {
		return false
	}
	return r.Peek()
}

// ToggleGroup builds a single-row bordered multiple-selection toggle strip.
// Each enabled item binds to its caller-owned On signal through native toggle
// semantics, allowing zero or multiple active items simultaneously. Adjacent
// active items bridge their gap and square inner corners into one continuous
// fill via paint-driven motion, splitting cleanly when separated without
// layout passes. The strip is a single Tab stop using native FocusGroup
// navigation: entering at the last focused enabled item, the first enabled
// active item, or the first enabled item, in that order. Left/Right (mirrored
// in RTL) and Home/End move focus without toggling; Space, Enter, or Click
// toggles.
func ToggleGroup[V ui.ListValue[ToggleItem]](items V, o ToggleGroupOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceInteractive)
	readItems, itemsDyn, initItems := readers.LiveList[ToggleItem](items)

	readGroupDis := readers.False
	if o.DisabledFunc != nil {
		readGroupDis = o.DisabledFunc
	} else if o.Disabled {
		readGroupDis = readers.True
	}

	group := ui.Row().
		Role(ui.RoleGroup).
		Orientation(ui.Horizontal).
		FocusGroup(ui.Horizontal).
		DimDisabled(false)

	if o.LabelFunc != nil {
		group.Label(o.LabelFunc)
	} else {
		group.Label(o.Label)
	}
	if o.DisabledFunc != nil {
		group.Disabled(o.DisabledFunc)
	} else if o.Disabled {
		group.Disabled(true)
	}

	groupProbe := attachDisabledProbe(group, true, readGroupDis, nil)
	tokens = groupProbe.Tokens()
	rtlReader := mount.WatchRTL(c, group)

	group.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		innerRadius := buttonRadius(*tok, Style{Size: o.Size})
		return s.Of(
			s.AlignSelf(s.Start),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Padding(toggleGroupPad),
			s.Gap(toggleGroupGap),
			s.Radius(theme.OuterRadius(innerRadius, toggleGroupPad)),
			s.Background(tok.Surface.Inset),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(tok.Border.Control),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
			),
		)
	}))

	itemHeight := o.Size.Height()
	iconSize := o.Size.IconSize()
	if !o.IconOnly && iconSize > 18 {
		iconSize = 18
	}

	var indexMemo *ui.Memo[*toggleGroupIndex]
	var staticIndex *toggleGroupIndex
	if itemsDyn {
		indexMemo = ui.NewMemo(func() *toggleGroupIndex {
			return buildToggleGroupIndex(readItems())
		})
	} else {
		staticIndex = buildToggleGroupIndex(initItems)
	}
	lookupEntry := func(key string) toggleIndexedItem {
		if indexMemo != nil {
			return indexMemo.Get().byKey[key]
		}
		return staticIndex.byKey[key]
	}
	peekEntry := func(key string) toggleIndexedItem {
		if indexMemo != nil {
			return indexMemo.Peek().byKey[key]
		}
		return staticIndex.byKey[key]
	}

	renderItem := func(key string) {
		initEntry := peekEntry(key)
		readEntry := func() toggleIndexedItem { return lookupEntry(key) }

		readOn := func() bool {
			return readToggleReader(readEntry().item.On)
		}
		readItemDisabled := func() bool {
			it := readEntry().item
			return readGroupDis() || it.Disabled || !toggleItemWritable(it.On)
		}
		peekItemDisabled := func() bool {
			it := peekEntry(key).item
			return ui.Untrack(readGroupDis) || it.Disabled || !toggleItemWritable(it.On)
		}

		btn := ui.Row().
			BaseStyle(toggleItemBaseStyle).
			Focusable().
			Role(ui.RoleToggleButton).
			Group().
			DimDisabled(false).
			FocusRing(false)

		btn.Checked(readOn)
		btn.Disabled(readItemDisabled)

		if itemsDyn {
			btn.Label(func() string { return readEntry().item.Label }).
				Description(func() string { return readEntry().item.Description })
			if o.IconOnly {
				btn.Tooltip(func() string { return readEntry().item.Label })
			}
		} else {
			btn.Label(initEntry.item.Label).
				Description(initEntry.item.Description)
			if o.IconOnly {
				btn.Tooltip(initEntry.item.Label)
			}
		}

		itemProbe := attachDisabledProbe(btn, true, func() bool {
			return peekItemDisabled() || groupProbe.Peek()
		}, nil)
		releaseBlocked := attachSelfReleaseGuard(btn, itemProbe)

		btn.OnClick(func() {
			if peekItemDisabled() || itemProbe.Peek() || groupProbe.Peek() || releaseBlocked() {
				return
			}
			it := peekEntry(key).item
			sig, ok := it.On.(*ui.Signal[bool])
			if !ok || sig == nil {
				return
			}
			next := !sig.Peek()
			sig.Set(next)
			btn.SetChanged()
			if o.OnChange != nil {
				o.OnChange(it.ID, next)
			}
		})

		hoveredSig := ui.NewSignal(false).OwnedWrite()
		attachHoverProbe(btn, hoveredSig.Set, nil)

		btn.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			it := readEntry().item
			on := readToggleReader(it.On)
			innerRadius := buttonRadius(*tok, Style{Size: o.Size})
			padX, _, fontSize := toggleGroupMetrics(*tok, o.Size)
			strokeElevation := tok.Traits.StrokeElevation
			light := tok.Mode == theme.AppearanceLight
			trackBg := tok.Surface.Inset

			activeFill := toggleGroupActiveFill(*tok, tok.Native)
			ink := tok.Text.Muted
			if on {
				ink = tok.Text.Primary
				if light && !tok.HighContrast && theme.ContrastRatio(paintutil.Color(tok.Native, tok.Action.InlineHover), activeFill) >= theme.ContrastNormalText {
					ink = tok.Action.InlineHover
				}
			}

			var hoverAttr, focusVisAttr s.Attr
			if !on {
				if strokeElevation {
					hoverAttr = s.Hover(s.TextColor(tok.Text.Primary))
				} else if light {
					hoverBg := tok.Surface.Canvas
					if hoverBg == trackBg {
						hoverBg = tok.Surface.Raised
					}
					hoverAttr = s.Hover(s.Background(hoverBg), s.TextColor(tok.Text.Primary))
				} else {
					hoverAttr = s.Hover(s.Background(tok.Action.GhostHover), s.TextColor(tok.Text.Primary))
				}
				focusVisAttr = s.FocusVisible(s.TextColor(tok.Text.Primary))
			} else {
				hoverAttr = s.Hover(s.Background(s.Transparent))
			}

			sizeAttr := s.Of(s.MinWidth(itemHeight), s.Height(itemHeight), s.Padding(0, padX))
			if o.IconOnly && it.Icon != nil {
				sizeAttr = s.Of(s.Width(itemHeight), s.Height(itemHeight), s.Padding(0))
			}

			return s.Of(
				sizeAttr,
				s.NoShrink(true),
				s.Radius(innerRadius),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.Shadow(s.BoxShadow{}),
				s.FontSize(fontSize),
				s.FontWeight(s.Medium),
				s.TextColor(ink),
				s.Cursor(s.CursorPointer),
				hoverAttr,
				focusVisAttr,
				s.Disabled(
					s.Background(s.Transparent),
					s.TextColor(tok.Disabled.Text),
					s.Cursor(s.CursorDefault),
				),
			)
		}))

		inView := btn.InView(ui.InViewOptions{})
		faceMotion := &toggleFaceMotion{}

		computeTarget := func(trackDeps bool) toggleFaceTarget {
			var entry toggleIndexedItem
			var tok *theme.Tokens
			var rtl, gDis, on, prevOn, nextOn bool
			if trackDeps {
				entry = readEntry()
				tok = tokens.Get()
				rtl = rtlReader.Get()
				gDis = readGroupDis() || groupProbe.Get()
				on = readToggleReader(entry.item.On)
				prevOn = readToggleReader(entry.prevOn)
				nextOn = readToggleReader(entry.nextOn)
			} else {
				entry = peekEntry(key)
				tok = tokens.Peek()
				rtl = rtlReader.Peek()
				gDis = ui.Untrack(readGroupDis) || groupProbe.Peek()
				on = peekToggleReader(entry.item.On)
				prevOn = peekToggleReader(entry.prevOn)
				nextOn = peekToggleReader(entry.nextOn)
			}
			return toggleFaceTarget{
				prevID:      entry.prevID,
				nextID:      entry.nextID,
				on:          on,
				prevOn:      prevOn,
				nextOn:      nextOn,
				overlapNext: nextOn && (gDis || entry.nextOk),
				rtl:         rtl,
				radius:      buttonRadius(*tok, Style{Size: o.Size}),
			}
		}

		faceMotion.next = computeTarget(false)

		var fill, ringOverlay ui.Element
		btn.Children(func() {
			fill = ui.Box().
				Style(paintutil.UnderlayStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)

			paintutil.RepaintOnWindowState(fill)

			fill.Draw(func(p *ui.Painter, r ui.Rect) {
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				native := p.Theme()
				if native == nil {
					native = tok.Native
				}
				tgt := faceMotion.next
				tgt.radius = buttonRadius(*tok, Style{Size: o.Size})
				itemDis := p.Disabled() || peekItemDisabled() || ui.Untrack(readGroupDis) || groupProbe.Peek()
				settle := reduced.Peek() || !inView.Peek() || itemDis || faceMotion.needSettle
				faceMotion.needSettle = false
				now := p.Now()
				faceMotion.sync(now, tgt, settle)
				moving := faceMotion.advance(now)
				if faceMotion.curOpacity > .001 {
					box, radii := faceMotion.geometry(r)
					joinLeft := faceMotion.target.on && ((faceMotion.target.prevOn && !faceMotion.target.rtl) || (faceMotion.target.nextOn && faceMotion.target.rtl))
					joinRight := faceMotion.target.on && ((faceMotion.target.nextOn && !faceMotion.target.rtl) || (faceMotion.target.prevOn && faceMotion.target.rtl))

					strokeElevation := tok.Traits.StrokeElevation
					trackBg := paintutil.Color(native, tok.Surface.Inset)
					if p.Disabled() && (ui.Untrack(readGroupDis) || groupProbe.Peek()) {
						trackBg = paintutil.Color(native, tok.Disabled.Surface)
					}
					activeFill := toggleGroupActiveFill(*tok, native)
					activeEdge := paintutil.Color(native, tok.Selection.Border)
					if strokeElevation {
						activeEdge = paintutil.Color(native, tok.Text.Primary)
					}
					if p.Disabled() {
						activeFill, activeEdge = paintutil.Color(native, tok.Disabled.Border), paintutil.Color(native, tok.Disabled.Border)
						if strokeElevation {
							activeFill, activeEdge = paintutil.Color(native, tok.Disabled.Surface), paintutil.Color(native, tok.Disabled.Icon)
						}
					}
					paintToggleCapsule(p, box, radii, trackBg, activeFill, activeEdge, faceMotion.curOpacity, joinLeft, joinRight)
				}
				if moving && !itemDis && paintutil.PaintActive(c, r, p.Visible()) {
					motion.RequestFrame(p, pace.Peek())
				}
			})

			content := ui.Row().Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					_, contentGap, _ := toggleGroupMetrics(*tok, o.Size)
					it := readEntry().item
					var pressAttr s.Attr
					if !reduced.Get() && !readItemDisabled() && !itemProbe.Get() {
						pressScale := float32(.965)
						if o.IconOnly && it.Icon != nil {
							pressScale = .93
						}
						pressAttr = s.GroupPressed(s.Scale(pressScale))
					}
					return s.Of(
						s.ZIndex(1),
						s.Gap(contentGap),
						s.Align(s.Center),
						s.Justify(s.Center),
						pressAttr,
					)
				}),
			).AccessHidden(true)

			content.Children(func() {
				if itemsDyn {
					ui.Icon(func() *ui.SVG { return readEntry().item.Icon }).
						Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).
						AccessHidden(true).
						Hidden(func() bool { return readEntry().item.Icon == nil })
					ui.Text(func() string { return readEntry().item.Label }).
						Style(s.SingleLine(true)).
						AccessHidden(true).
						Hidden(func() bool { return o.IconOnly && readEntry().item.Icon != nil })
				} else {
					if initEntry.item.Icon != nil {
						ui.Icon(initEntry.item.Icon).
							Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).
							AccessHidden(true)
					}
					if !o.IconOnly || initEntry.item.Icon == nil {
						ui.Text(initEntry.item.Label).Style(s.SingleLine(true)).AccessHidden(true)
					}
				}
			})

			ringOverlay = ui.Box().
				Style(toggleRingOverlayStyle).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)

			ringOverlay.Draw(func(p *ui.Painter, r ui.Rect) {
				if p.Disabled() || !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				tgt := faceMotion.next
				on := tgt.on
				focusVisible := ui.Untrack(btn.FocusVisible)
				oledHoverBorder := tok.Traits.StrokeElevation && !on && hoveredSig.Peek()
				if !oledHoverBorder && !focusVisible {
					return
				}
				innerRadius := buttonRadius(*tok, Style{Size: o.Size})
				if oledHoverBorder {
					p.Border(r, tok.Action.GhostBorderHover, theme.BorderWidthBase, innerRadius)
				}
				if !focusVisible {
					return
				}
				joinedRun := on && (tgt.prevOn || tgt.nextOn)
				native := p.Theme()
				if native == nil {
					native = tok.Native
				}
				activeFill := toggleGroupActiveFill(*tok, native)
				focusColor := paintutil.Color(native, tok.Focus.Ring)
				textPrimary := paintutil.Color(native, tok.Text.Primary)
				if on && !tok.Traits.StrokeElevation && theme.ContrastRatio(focusColor, activeFill) < theme.ContrastNonText &&
					theme.ContrastRatio(textPrimary, activeFill) >= theme.ContrastNonText {
					focusColor = textPrimary
				}
				focusWidth := tok.Focus.Width
				if focusWidth <= 0 {
					focusWidth = theme.BorderWidthStrong
				}
				if joinedRun && !tok.Traits.StrokeElevation {
					barW := max(float32(12), min(r.W-12, 24))
					p.Fill(ui.Rect{
						X: r.X + (r.W-barW)/2,
						Y: r.Y + r.H - 3.5,
						W: barW,
						H: focusWidth,
					}, focusColor, 1)
					return
				}
				ringRadius := theme.NestedRadius(innerRadius, 1)
				p.Border(ui.Rect{
					X: r.X + 1.5,
					Y: r.Y + 1.5,
					W: max(float32(0), r.W-3),
					H: max(float32(0), r.H-3),
				}, focusColor, focusWidth, ringRadius)
			})
		})

		type itemWatchSnap struct {
			tok        *theme.Tokens
			tgt        toggleFaceTarget
			reduced    bool
			inView     bool
			hovered    bool
			focusVis   bool
			disabled   bool
			groupDis   bool
			strokeElev bool
		}
		watchInit := false
		readers.WatchSnapshot(func() itemWatchSnap {
			tok := tokens.Get()
			return itemWatchSnap{
				tok:        tok,
				tgt:        computeTarget(true),
				reduced:    reduced.Get(),
				inView:     inView.Get(),
				hovered:    hoveredSig.Get(),
				focusVis:   btn.FocusVisible(),
				disabled:   readItemDisabled() || itemProbe.Get(),
				groupDis:   readGroupDis() || groupProbe.Get(),
				strokeElev: tok.Traits.StrokeElevation,
			}
		}, func(next, prev itemWatchSnap) {
			faceMotion.next = next.tgt
			if !watchInit {
				watchInit = true
				return
			}
			if !next.inView || next.disabled || next.groupDis {
				faceMotion.needSettle = true
				faceMotion.moving = false
			}
			inViewNeedsRepaint := next.inView != prev.inView && (faceMotion.moving || faceMotion.needSettle || (faceMotion.inited && next.tgt != faceMotion.target))
			if fill.Valid() && (next.tok != prev.tok || next.tgt != prev.tgt || next.reduced != prev.reduced || inViewNeedsRepaint || next.disabled != prev.disabled || next.groupDis != prev.groupDis || next.strokeElev != prev.strokeElev) {
				fill.Repaint()
			}
			if ringOverlay.Valid() && (next.tok != prev.tok || next.hovered != prev.hovered || next.focusVis != prev.focusVis || next.tgt != prev.tgt || next.disabled != prev.disabled || next.strokeElev != prev.strokeElev) {
				ringOverlay.Repaint()
			}
		})
	}

	group.Children(func() {
		if itemsDyn {
			ui.For(func() []string { return indexMemo.Get().keys }, func(key string) string { return key }, func(key string) {
				renderItem(key)
			})
		} else {
			for _, key := range staticIndex.keys {
				renderItem(key)
			}
		}
	})

	return group
}

func toggleGroupActiveFill(tok theme.Tokens, native *ui.Theme) s.Color {
	if native == nil {
		native = tok.Native
	}
	if tok.Traits.StrokeElevation {
		return paintutil.Color(native, tok.Surface.Canvas)
	}
	if tok.Mode == theme.AppearanceLight {
		// Separate active items cleanly from the warm inset track and
		// keep hover on inactive items visually distinct from active.
		mix := float32(.24)
		if tok.HighContrast {
			mix = .30
		}
		return paintutil.Color(native, tok.Action.SecondaryPressed).Mix(paintutil.Color(native, tok.Selection.Mark), mix)
	}
	return theme.Composite(paintutil.Color(native, tok.Selection.Surface), paintutil.Color(native, tok.Surface.Base))
}

type toggleFaceTarget struct {
	prevID, nextID     string
	on, prevOn, nextOn bool
	overlapNext        bool
	rtl                bool
	radius             float32
}

type toggleFaceMotion struct {
	inited     bool
	moving     bool
	needSettle bool
	target     toggleFaceTarget
	next       toggleFaceTarget
	startAt    time.Time

	fromOpacity, curOpacity, toOpacity float32
	fromScaleX, curScaleX, toScaleX    float32
	fromScaleY, curScaleY, toScaleY    float32
	fromStartR, curStartR, toStartR    float32
	fromEndR, curEndR, toEndR          float32
	fromBridge, curBridge, toBridge    float32
	anchorX                            float32

	fadeDur, scaleDur, joinDur time.Duration
}

func (m *toggleFaceMotion) desired(tgt toggleFaceTarget) (opacity, scaleX, scaleY, startR, endR, bridge float32) {
	if !tgt.on {
		return 0, .95, .95, tgt.radius, tgt.radius, 0
	}
	startR = tgt.radius
	if tgt.prevOn {
		startR = 0
	}
	endR = tgt.radius
	if tgt.nextOn {
		endR = 0
		bridge = toggleGroupGap
		if tgt.overlapNext {
			bridge += .5
		}
	}
	return 1, 1, 1, startR, endR, bridge
}

func (m *toggleFaceMotion) sync(now time.Time, tgt toggleFaceTarget, settle bool) {
	// A bridge is only valid for the neighbors and direction it was
	// painted against. Reorder and direction changes settle the new edges.
	settle = settle || m.target.prevID != tgt.prevID || m.target.nextID != tgt.nextID || m.target.rtl != tgt.rtl
	if m.inited && !settle && m.target == tgt {
		return
	}
	wantOpacity, wantScaleX, wantScaleY, wantStartR, wantEndR, wantBridge := m.desired(tgt)
	if !m.inited || settle {
		m.inited = true
		m.moving = false
		m.target = tgt
		m.startAt = time.Time{}
		m.curOpacity, m.toOpacity = wantOpacity, wantOpacity
		m.curScaleX, m.toScaleX = wantScaleX, wantScaleX
		m.curScaleY, m.toScaleY = wantScaleY, wantScaleY
		m.curStartR, m.toStartR = wantStartR, wantStartR
		m.curEndR, m.toEndR = wantEndR, wantEndR
		m.curBridge, m.toBridge = wantBridge, wantBridge
		m.anchorX = .5
		return
	}
	if m.moving && !m.startAt.IsZero() && !now.IsZero() {
		m.advance(now)
	}

	// Entering from completely hidden seeds clean starting geometry anchored to any active neighbor.
	if tgt.on && !m.target.on && m.curOpacity <= .002 {
		m.curOpacity = 0
		m.curStartR = wantStartR
		m.curEndR = wantEndR
		m.curBridge = wantBridge
		switch {
		case tgt.prevOn && !tgt.nextOn:
			m.curScaleX, m.curScaleY = .92, 1
			m.anchorX = 0
			if tgt.rtl {
				m.anchorX = 1
			}
		case tgt.nextOn && !tgt.prevOn:
			m.curScaleX, m.curScaleY = .92, 1
			m.anchorX = 1
			if tgt.rtl {
				m.anchorX = 0
			}
		case tgt.prevOn && tgt.nextOn:
			m.curScaleX, m.curScaleY = .94, 1
			m.anchorX = .5
		default:
			m.curScaleX, m.curScaleY = .92, .92
			m.anchorX = .5
		}
	} else {
		m.anchorX = .5
	}

	m.fromOpacity, m.toOpacity = m.curOpacity, wantOpacity
	m.fromScaleX, m.toScaleX = m.curScaleX, wantScaleX
	m.fromScaleY, m.toScaleY = m.curScaleY, wantScaleY
	m.fromStartR, m.toStartR = m.curStartR, wantStartR
	m.fromEndR, m.toEndR = m.curEndR, wantEndR
	m.fromBridge, m.toBridge = m.curBridge, wantBridge

	if tgt.on {
		m.fadeDur = toggleEnterFadeDur
		m.scaleDur = toggleEnterScaleDur
		m.joinDur = toggleJoinDur
	} else {
		m.fadeDur = toggleExitFadeDur
		m.scaleDur = toggleExitScaleDur
		m.joinDur = toggleSplitDur
	}
	m.target = tgt
	m.startAt = now
	m.moving = m.hasDelta()
}

func (m *toggleFaceMotion) advance(now time.Time) bool {
	if !m.moving {
		return false
	}
	if m.startAt.IsZero() {
		m.startAt = now
	}
	elapsed := now.Sub(m.startAt)
	if elapsed < 0 {
		elapsed = 0
	}
	tf := toggleEaseProgress(elapsed, m.fadeDur)
	ts := toggleEaseProgress(elapsed, m.scaleDur)
	tj := toggleEaseProgress(elapsed, m.joinDur)

	m.curOpacity = toggleLerp(m.fromOpacity, m.toOpacity, tf)
	m.curScaleX = toggleLerp(m.fromScaleX, m.toScaleX, ts)
	m.curScaleY = toggleLerp(m.fromScaleY, m.toScaleY, ts)
	m.curStartR = toggleLerp(m.fromStartR, m.toStartR, tj)
	m.curEndR = toggleLerp(m.fromEndR, m.toEndR, tj)
	m.curBridge = toggleLerp(m.fromBridge, m.toBridge, tj)

	if tf >= 1 && ts >= 1 && tj >= 1 {
		m.curOpacity = m.toOpacity
		m.curScaleX = m.toScaleX
		m.curScaleY = m.toScaleY
		m.curStartR = m.toStartR
		m.curEndR = m.toEndR
		m.curBridge = m.toBridge
		m.moving = false
		return false
	}
	return true
}

func (m *toggleFaceMotion) hasDelta() bool {
	return toggleAbs(m.fromOpacity-m.toOpacity) > .001 ||
		toggleAbs(m.fromScaleX-m.toScaleX) > .001 ||
		toggleAbs(m.fromScaleY-m.toScaleY) > .001 ||
		toggleAbs(m.fromStartR-m.toStartR) > .01 ||
		toggleAbs(m.fromEndR-m.toEndR) > .01 ||
		toggleAbs(m.fromBridge-m.toBridge) > .01
}

func (m *toggleFaceMotion) geometry(r ui.Rect) (ui.Rect, [4]float32) {
	baseX := r.X
	if m.target.rtl {
		baseX -= m.curBridge
	}
	baseW := r.W + m.curBridge
	w := baseW * m.curScaleX
	h := r.H * m.curScaleY
	box := ui.Rect{
		X: baseX + (baseW-w)*m.anchorX,
		Y: r.Y + (r.H-h)*.5,
		W: w,
		H: h,
	}
	tl, tr, br, bl := m.curStartR, m.curEndR, m.curEndR, m.curStartR
	if m.target.rtl {
		tl, tr, br, bl = m.curEndR, m.curStartR, m.curStartR, m.curEndR
	}
	return box, [4]float32{tl, tr, br, bl}
}

func toggleEaseProgress(elapsed, dur time.Duration) float32 {
	if dur <= 0 || elapsed >= dur {
		return 1
	}
	u := float32(elapsed) / float32(dur)
	inv := 1 - u
	return 1 - inv*inv*inv
}

func toggleLerp(a, b, t float32) float32 { return a + (b-a)*t }

func toggleAbs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func toggleGroupMetrics(tok theme.Tokens, size Size) (padX, gap, fontSize float32) {
	switch size {
	case Mini:
		return 5, 3, tok.Typography.Caption
	case Compact:
		return 6, 4, tok.Typography.Caption
	case Small:
		return 8, 5, tok.Typography.Caption
	case Large:
		return 14, 8, tok.Typography.Body
	default:
		return 10, theme.SpaceInline, tok.Typography.Body
	}
}

func paintToggleCapsule(p *ui.Painter, box ui.Rect, radii [4]float32, trackBg, fill, edge s.Color, opacity float32, joinLeft, joinRight bool) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	edgeColor := edge.Alpha(opacity)
	p.FillRadii(box, radii, edgeColor)
	inner := ui.Rect{
		X: box.X,
		Y: box.Y + theme.BorderWidthBase,
		W: box.W,
		H: max(float32(0), box.H-2*theme.BorderWidthBase),
	}
	if !joinLeft {
		inner.X += theme.BorderWidthBase
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if !joinRight {
		inner.W = max(float32(0), inner.W-theme.BorderWidthBase)
	}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	innerRadii := [4]float32{
		max(float32(0), radii[0]-theme.BorderWidthBase),
		max(float32(0), radii[1]-theme.BorderWidthBase),
		max(float32(0), radii[2]-theme.BorderWidthBase),
		max(float32(0), radii[3]-theme.BorderWidthBase),
	}
	interior := trackBg.Mix(fill, opacity)
	p.FillRadii(inner, innerRadii, interior)
}
