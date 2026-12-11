package messagenav

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	waveFollow  = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .08, Precision: .04}}
	waveRest    = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .04}}
	thickFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .05, Precision: .01}}
	thickRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .01}}
	alphaFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0, Precision: .005}}
	alphaRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0, Precision: .005}}
	pressAnim   = ui.Animation{Duration: theme.DurationPress, Ease: ui.EaseOut}
	inkAnim     = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, Oklab: true}
	previewAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: 0, Precision: .1}}
)

const (
	previewOpenDelay  = 70 * time.Millisecond
	previewCloseDelay = overlay.HoverPreviewCloseDelay
	previewWarmWindow = overlay.HoverWarmWindow
	previewExitTime   = overlay.ExitDuration
)

func quietTickColor(tok *theme.Tokens) ui.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	}
	return tok.Border.Control
}

type railPalette struct {
	quiet       ui.Color
	primary     ui.Color
	neighbor    ui.Color
	farNeighbor ui.Color
	chapter     ui.Color
	chapterNear ui.Color
	chapterMid  ui.Color
	chapterFar  ui.Color
	chapterPeak ui.Color
	pending     ui.Color
}

func makeRailPalette(tok *theme.Tokens) railPalette {
	quietInk := quietTickColor(tok)
	chapterInk := tok.Action.InlineText
	return railPalette{
		quiet:       quietInk,
		primary:     tok.Text.Primary,
		neighbor:    quietInk.Mix(tok.Text.Primary, .36),
		farNeighbor: quietInk.Mix(tok.Text.Primary, .16),
		chapter:     chapterInk,
		chapterNear: quietInk.Mix(chapterInk, .88),
		chapterMid:  quietInk.Mix(chapterInk, .78),
		chapterFar:  quietInk.Mix(chapterInk, .72),
		chapterPeak: tok.Action.InlineHover,
		pending:     tok.Selection.Mark,
	}
}

func (p *railPalette) colors(rest messagenavcore.TickRestTone, peak messagenavcore.TickPeakTone) (restInk, peakInk ui.Color) {
	switch rest {
	case messagenavcore.TickTonePrimary:
		restInk = p.primary
	case messagenavcore.TickToneNeighbor:
		restInk = p.neighbor
	case messagenavcore.TickToneFarNeighbor:
		restInk = p.farNeighbor
	case messagenavcore.TickToneChapter:
		restInk = p.chapter
	case messagenavcore.TickToneChapterNear:
		restInk = p.chapterNear
	case messagenavcore.TickToneChapterMid:
		restInk = p.chapterMid
	case messagenavcore.TickToneChapterFar:
		restInk = p.chapterFar
	case messagenavcore.TickTonePending:
		restInk = p.pending
	default:
		restInk = p.quiet
	}
	if peak == messagenavcore.TickPeakChapter {
		peakInk = p.chapterPeak
	} else {
		peakInk = p.primary
	}
	return restInk, peakInk
}

type railFrame struct {
	services   ui.Services
	s          *State
	view       entryView
	full       entryCatalog
	hoveredID  string
	onNavigate func(string)
	dismiss    func()
}

func (f *railFrame) restoreKeyboardFocus() {
	if f.s != nil && f.s.core.RestoreKeyboardFocus() {
		f.services.Invalidate()
	}
}

func (f *railFrame) chooseCursor() {
	if f.s == nil {
		return
	}
	if navID, ok := f.s.core.ChooseCursor(&f.view, &f.full, "", false, false, f.view.excludeReverted); ok && f.onNavigate != nil {
		f.onNavigate(navID)
	}
}

func (f *railFrame) clickEntryID(c *ui.Context, entryID string) {
	if f.s == nil {
		return
	}
	navID, ok := f.s.core.HandleRailClick(&f.full, entryID, f.view.excludeReverted)
	if ok && f.onNavigate != nil {
		f.onNavigate(navID)
	}
	f.s.list.Focus(c)
	f.services.Invalidate()
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Ticks anchor to the outer (start) edge and taper around the active reading
// position at rest; hover extends nearby ticks inward toward the content without moving their hit
// areas. Native list keys inspect and navigate; Enter repeats a jump.
// Previews contain supplied text. Passing a nil state returns an empty element.
func Rail(c *ui.Context, s *State, entries []Entry, o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return rail(c, s, entryView{entries: entries}, o, false, nil)
}

func rail(c *ui.Context, s *State, view entryView, o Options, suppressPreview bool, dismiss func()) ui.Element {
	prefs := c.Preferences()
	railWidth, pitch, inset := messagenavcore.RailDimensions(prefs.Pointer == ui.PointerCoarse)
	entryCount := view.EntryCount()
	height := messagenavcore.RailHeight(o.Height, entryCount, pitch)
	t := c.Theme()
	tok := theme.TokensOf(c)
	pal := makeRailPalette(&tok)
	reduced := motion.Reduced(c, o.ReduceMotion)
	rtl := c.Direction() == ui.RightToLeft
	hidden := c.WindowHidden()
	if hidden {
		s.core.ResetPreview()
	}
	canHover := prefs.AnyHover() && !hidden
	quiet := *t
	quiet.Accent, quiet.InactiveAccent = ui.Transparent, ui.Transparent
	quiet.Background = ui.Transparent
	quiet.SurfaceHover, quiet.SurfacePressed = ui.Transparent, ui.Transparent
	root := ui.Themed(c, &quiet).Column().Background(ui.Transparent).Width(railWidth).Height(height).Role(ui.RoleNavigation).Label(o.Label)
	frame := &railFrame{
		services:   c.Services(),
		s:          s,
		view:       view,
		full:       entryCatalog(view.entries),
		onNavigate: o.OnNavigate,
		dismiss:    dismiss,
	}
	mount.Bind(c, root, "rail-mount", s, func(s *State) {
		*frame = railFrame{}
		s.retireRail()
	})
	activeIndex := s.inspect(&frame.view, o.ActiveID)
	disabled := root.IsDisabled()
	if disabled {
		canHover = false
		s.core.ResetPreview()
	}
	var hoveredEntry, kbEntry, graceEntry Entry
	var hoveredAnchor, kbAnchor, graceAnchor ui.Element
	var over, keyboardActive bool
	root.Children(func() {
		list := ui.List(c.Key("ticks"), &s.list, entryCount).Background(ui.Transparent).Fill().MinHeight(0).ItemKey(func(i int) any { return frame.view.entryAt(i).ID }).Label(o.Label)
		s.core.SyncListFocus(list.Focused())
		tok.ConfigureFocusRing(list, false)
		list.FocusRing(s.core.ShouldShowNativeFocusRing(list.FocusVisible()))
		if s.core.ShouldApplyKeyboardFocusRing(list.Focused(), list.FocusVisible()) {
			tok.ApplyFocusRing(list, false)
		}
		list.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown {
				switch ev.Key {
				case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter, ui.KeySpace:
					frame.restoreKeyboardFocus()
				}
			}
		})
		list.OnChange(func() { frame.restoreKeyboardFocus(); s.core.Preview = true; frame.chooseCursor() }).
			OnSubmit(func() { frame.restoreKeyboardFocus(); frame.chooseCursor() }).
			OnShortcut(0, ui.KeyEscape, func() {
				s.core.DismissRailPreview(frame.hoveredID)
				if frame.dismiss != nil {
					frame.dismiss()
				}
			})
		if canHover {
			_, _, over = list.PointerPosition()
		}
		s.core.SyncHoverPresence(over)
		list.Rows(func(row ui.ListRow) {
			c := row.Context
			ui.Themed(c, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
				keyboard := s.core.Preview && row.ListFocused()
				if keyboard {
					keyboardActive = true
				}
				entry := frame.view.entryAt(row.Index)
				entryID := entry.ID
				b := ui.ButtonBase(row.Context.Key(entryID)).FillWidth().Height(pitch).TabStop(false).KeepFocus().Label(entry.Label).Description(entry.Meta + " · " + entry.Detail)
				current := o.ActiveID != "" && entryID == o.ActiveID
				pending := entryID == o.PendingID && o.PendingID != ""
				if current {
					b.Current(ui.CurrentLocation)
				}
				b.Busy(pending)
				b.OnClick(func() {
					frame.clickEntryID(c, entryID)
				})
				var y float32
				if over {
					var hovered bool
					_, y, hovered = b.PointerPosition()
					if hovered {
						hoveredEntry, hoveredAnchor = entry, b
						frame.hoveredID = entryID
						s.core.NoteHoveredID(entryID)
					}
				}
				if keyboard && row.Selected() {
					kbEntry = entry
					kbAnchor = b
				}
				if s.core.PreviewShowing && s.core.PreviewEntry.ID != "" && entryID == s.core.PreviewEntry.ID {
					graceEntry = entry
					graceAnchor = b
				}

				m := messagenavcore.ComputeTickMetrics(
					row.Index, activeIndex, s.core.Cursor,
					messagenavcore.Kind(entry.Kind),
					current, pending, over, keyboard, reduced,
					y, pitch,
				)
				restInk, peakInk := pal.colors(m.RestTone, m.PeakTone)

				var w, h float32
				var ink ui.Color
				if reduced {
					w = b.Jump("wave-w", m.BaseW)
					h = b.Jump("wave-h", m.BaseH)
					mix := b.Jump("wave-a", m.Glow)
					ink = restInk.Mix(peakInk, mix)
				} else {
					wAnim, hAnim, aAnim := waveRest, thickRest, alphaRest
					if m.ActiveWave {
						wAnim, hAnim, aAnim = waveFollow, thickFollow, alphaFollow
					}
					targetW := m.TargetW
					if b.Pressed() {
						targetW *= .92
						wAnim = pressAnim
					}
					w = b.AnimateTo("wave-w", targetW, wAnim)
					h = b.AnimateTo("wave-h", m.TargetH, hAnim)
					mix := b.AnimateTo("wave-a", m.Glow, aAnim)
					base := b.AnimateColor("wave-hue", restInk, inkAnim)
					ink = base.Mix(peakInk, min(1, max(0, mix)))
				}

				baseW := m.BaseW
				b.Draw(func(p *ui.Painter, r ui.Rect) {
					x, dy, drawW, drawH := messagenavcore.TickDrawRect(r.X, r.Y, r.W, r.H, baseW, w, h, inset, rtl)
					p.Fill(ui.Rect{X: x, Y: dy, W: drawW, H: drawH}, ink, drawH/2)
				})
			})
		})
	})
	if hidden || disabled {
		return root
	}
	decision := s.core.StepPreview(messagenavcore.PreviewInput{
		Now:            c.Now(),
		OpenDelay:      overlay.HoverDelay(c, previewOpenDelay, overlay.HoverPreviewFloor),
		CloseDelay:     previewCloseDelay,
		WarmWindow:     previewWarmWindow,
		Suppress:       suppressPreview,
		KeyboardActive: keyboardActive,
		HasKB:          kbAnchor.Valid(),
		KBEntry:        toCoreEntry(kbEntry),
		HasHover:       hoveredAnchor.Valid(),
		HoverEntry:     toCoreEntry(hoveredEntry),
		HasGrace:       graceAnchor.Valid(),
		GraceEntry:     toCoreEntry(graceEntry),
	})
	if decision.Wait > 0 {
		c.After(decision.Wait)
	}
	if suppressPreview {
		return root
	}
	var previewAnchor ui.Element
	switch decision.Mode {
	case messagenavcore.PreviewKeyboard:
		previewAnchor = kbAnchor
	case messagenavcore.PreviewHover:
		previewAnchor = hoveredAnchor
	case messagenavcore.PreviewGrace:
		previewAnchor = graceAnchor
	}
	previewEntry := fromCoreEntry(decision.Entry)
	motionFlag := "anim"
	if reduced {
		motionFlag = "reduced"
	}
	layerKey := "messagenav-preview-" + strconv.FormatUint(root.ID(), 10) + "-" + strconv.FormatUint(s.previewKeyToken(), 10) + "-" + motionFlag
	layer := overlay.Owner(c, layerKey)
	layer.AttachTo(root, ui.AnchorStart, ui.AnchorStart).AttachEdgeMargin(0)
	layer.Children(func() {
		if previewAnchor.Valid() && railPreview(c, previewAnchor, previewEntry, o.ActiveID, reduced) {
			s.core.DismissActivePreview(previewEntry.ID)
		}
	})
	return root
}

func railPreview(c *ui.Context, anchor ui.Element, entry Entry, activeID string, reduced bool) bool {
	const edge, gap = 12, 8
	tip := ui.Column(c.Key("preview")).Absolute().IgnoreInput(true).Role(ui.RoleTooltip)
	w, h := c.Size()
	bounds := anchor.Bounds()
	width, maxHeight, attachBeside := messagenavcore.PreviewGeometry(w, h, bounds.X, bounds.W, edge, gap)
	if attachBeside {
		tip.AttachTo(anchor, ui.AnchorEnd, ui.AnchorStart).MarginStart(gap)
	} else {
		tip.AttachTo(anchor, ui.AnchorStart, ui.AnchorStart)
	}
	tip.AttachEdgeMargin(edge).AttachedOrigin().Width(width).MaxHeight(maxHeight).
		Padding(10, 13).Gap(5).Clip()
	tok := theme.TokensOf(c)
	styleFloatingCard(tip, &tok, true)
	transition := ui.ElementTransition{
		Position:     true,
		Height:       true,
		Animation:    &previewAnim,
		ExitDuration: previewExitTime,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Opacity: 0, X: -6, Scale: .965, Flip: true},
		Exit:         &ui.Motion{Opacity: 0, X: -4, Scale: .985, Flip: true},
	}
	if reduced {
		transition = ui.ElementTransition{Duration: -1, ExitDuration: -1}
	}
	tip.Transition(transition)
	tip.Children(func() {
		if entry.Meta != "" {
			ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				metaColor := tok.Text.Muted
				metaWeight := 400
				if entry.Kind == Chapter {
					metaColor = tok.Action.InlineText
					ui.Box(c).Size(5, 5).Radius(tok.Radius.Micro).Background(metaColor).Shrink(0)
					metaWeight = 500
				} else if activeID != "" && entry.ID == activeID {
					ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Background(tok.Selection.Mark).Shrink(0)
				}
				ui.Text(c, entry.Meta).FontSize(tok.Typography.Micro).FontWeight(metaWeight).TextColor(metaColor).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			})
		}
		ui.Text(c, entry.Label).FontSize(tok.Typography.Label).FontWeight(600).LineHeight(1.38).TextColor(tok.Text.Primary).FillWidth().MinWidth(0).MaxLines(3).Ellipsis("…")
		if entry.Detail != "" {
			ui.Text(c, entry.Detail).FontSize(tok.Typography.Caption).LineHeight(1.5).TextColor(tok.Text.Muted).FillWidth().MinWidth(0).MaxLines(6).Ellipsis("…")
		}
	})
	return tip.OverlayShortcut(0, ui.KeyEscape)
}

func styleFloatingCard(panel ui.Element, tok *theme.Tokens, compact bool) {
	tok.ApplyFloating(panel)
	if compact && !tok.Traits.SuppressShadows {
		tok.Shadow.Card.Apply(panel)
	}
	if tok.HighContrast && !tok.Traits.StrokeElevation {
		panel.BorderColor(tok.Border.Control)
	}
}
