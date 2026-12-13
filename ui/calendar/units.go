package calendar

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type calendarUnitSnap struct {
	visible  bool
	label    string
	date     time.Time
	selected bool
	current  bool
	disabled bool
	readOnly bool
	keyNav   bool
	stop     bool
	columns  int
	zoom     bool
}

func buildCalendarUnits(
	tokens ui.Reader[*theme.Tokens],
	calMemo ui.Reader[*calendarViewSnap],
	unitSlots *[calendarcore.MaxUnitCells]handlepool.Slot,
	pick func(time.Time),
	anchorPointer func(*State),
) {
	isQuarter := ui.NewMemo(func() bool {
		sn := calMemo.Get()
		return !sn.dayGrid && sn.unitGrid.Columns == 2
	})

	renderGrid := func(cols, rows int) {
		count := cols * rows
		cellW := (calendarMonthWidth - float32(cols-1)*theme.SpaceMicro) / float32(cols)
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Children(func() {
			for row := range rows {
				ui.Row().Style(s.Gap(theme.SpaceMicro)).Children(func() {
					for col := range cols {
						n := row*cols + col
						if n >= count {
							break
						}
						idx := n
						unitSnap := ui.NewMemoFunc(func() *calendarUnitSnap {
							sn := calMemo.Get()
							if sn.dayGrid || idx >= sn.unitGrid.Count {
								return &calendarUnitSnap{columns: cols}
							}
							d := sn.unitGrid.Dates[idx]
							label := sn.monthNames[idx]
							if sn.mode == CalendarYear {
								label = fmt.Sprint(d.Year())
							} else if sn.mode == CalendarQuarter {
								label = fmt.Sprintf("Q%d", idx+1)
							}
							return &calendarUnitSnap{
								visible:  true,
								label:    label,
								date:     d,
								selected: sn.unitGrid.Selected[idx],
								current:  sn.unitGrid.Current[idx],
								disabled: sn.disabled || !sn.unitGrid.Enabled[idx],
								readOnly: sn.readOnly && !sn.zoom,
								keyNav:   sn.keyNav,
								stop:     idx == sn.unitCursor,
								columns:  sn.unitGrid.Columns,
								zoom:     sn.zoom,
							}
						}, func(a, b *calendarUnitSnap) bool { return *a == *b })

						b := button.Button(
							func() string { return unitSnap.Get().label },
							button.Options{
								Style: button.Style{
									Variant:      button.Quiet,
									DisabledFunc: func() bool { return unitSnap.Get().disabled },
								},
							},
						).
							AccessSelected(func() bool { return unitSnap.Get().selected }).
							ReadOnly(func() bool { return unitSnap.Get().readOnly }).
							FocusRing(false)

						ui.Watch(func() bool { return unitSnap.Get().stop }, func(stop, _ bool) {
							if b.Valid() {
								b.TabStop(stop)
							}
						})

						unitSlots[idx].Bind(b)

						b.Style(s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							un := unitSnap.Get()
							base := s.Of(
								s.Width(cellW),
								s.MinWidth(0),
								s.Shrink(1),
								s.Height(calendarUnitRowHeight),
							)
							if un.disabled {
								return base
							}
							var face s.Attr
							if un.selected {
								bg := tok.Action.Primary
								var hov, prs s.Attr
								if !un.readOnly {
									if !un.keyNav {
										hov = s.Hover(s.Background(tok.Action.PrimaryHover), s.BorderColor(tok.Action.PrimaryHover))
									}
									prs = s.Pressed(s.Background(tok.Action.PrimaryPressed), s.BorderColor(tok.Action.PrimaryPressed))
								}
								face = s.Of(
									s.Background(bg),
									s.TextColor(tok.Action.OnPrimary),
									s.FontWeight(s.Semibold),
									s.BorderWidth(theme.BorderWidthBase),
									s.BorderColor(bg),
									hov,
									prs,
								)
							} else {
								var hov, prs s.Attr
								if un.readOnly {
									hov = s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent))
									prs = s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent))
								} else if un.keyNav {
									hov = s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent))
								}
								var curAttr s.Attr
								if un.current {
									curAttr = s.Of(s.TextColor(tok.Action.InlineText), s.FontWeight(s.Semibold))
								}
								face = s.Of(hov, prs, curAttr)
							}
							return s.Of(base, face)
						}))

						b.Draw(func(p *ui.Painter, rect ui.Rect) {
							un := unitSnap.Peek()
							if !un.visible || !un.current {
								return
							}
							tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
							var dot s.Color
							if un.disabled || p.Disabled() {
								dot = tok.Disabled.Icon
							} else if un.selected {
								dot = tok.Action.OnPrimary
							} else {
								dot = tok.Action.InlineText
							}
							paintCalendarTodayDot(p, rect, dot)
						})

						b.DrawOver(func(p *ui.Painter, rect ui.Rect) {
							un := unitSnap.Peek()
							if !un.visible || un.disabled || p.Disabled() {
								return
							}
							focused := ui.Untrack(b.Focused)
							focusVis := ui.Untrack(b.FocusVisible)
							if !focused || (!focusVis && !un.keyNav) {
								return
							}
							tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
							paintCalendarFocusRing(p, resolveCalendarFocusRingStyle(*tok), rect, tok.Radius.Control, un.selected)
						})

						type unitPaintWatch struct {
							tok      *theme.Tokens
							un       calendarUnitSnap
							focused  bool
							focusVis bool
						}
						readers.WatchSnapshot(func() unitPaintWatch {
							return unitPaintWatch{
								tok:      tokens.Get(),
								un:       *unitSnap.Get(),
								focused:  b.Focused(),
								focusVis: b.FocusVisible(),
							}
						}, func(_, _ unitPaintWatch) {
							if b.Valid() {
								b.FocusRing(false)
								b.Repaint()
							}
						})

						b.OnKey(func(ev ui.KeyEvent) bool {
							if ev.Mods != 0 {
								return false
							}
							sn := calMemo.Peek()
							if sn == nil || sn.state == nil || sn.disabled {
								return false
							}
							right := 1
							if sn.rtl {
								right = -1
							}
							switch ev.Key {
							case ui.KeyLeft:
								if at, ok := calendarcore.StepUnitCursor(idx, -right, sn.unitGrid.Count, &sn.unitGrid.Enabled); ok {
									sn.state.nav.FocusUnit(at)
									if anchorPointer != nil {
										anchorPointer(sn.state)
									}
									sn.state.bump()
								}
								return true
							case ui.KeyRight:
								if at, ok := calendarcore.StepUnitCursor(idx, right, sn.unitGrid.Count, &sn.unitGrid.Enabled); ok {
									sn.state.nav.FocusUnit(at)
									if anchorPointer != nil {
										anchorPointer(sn.state)
									}
									sn.state.bump()
								}
								return true
							case ui.KeyUp:
								if at, ok := calendarcore.StepUnitCursor(idx, -sn.unitGrid.Columns, sn.unitGrid.Count, &sn.unitGrid.Enabled); ok {
									sn.state.nav.FocusUnit(at)
									if anchorPointer != nil {
										anchorPointer(sn.state)
									}
									sn.state.bump()
								}
								return true
							case ui.KeyDown:
								if at, ok := calendarcore.StepUnitCursor(idx, sn.unitGrid.Columns, sn.unitGrid.Count, &sn.unitGrid.Enabled); ok {
									sn.state.nav.FocusUnit(at)
									if anchorPointer != nil {
										anchorPointer(sn.state)
									}
									sn.state.bump()
								}
								return true
							case ui.KeyPageUp:
								if sn.state.nav.StepUnitPage(calendarcore.Mode(sn.mode), sn.cons, -1) {
									if anchorPointer != nil {
										anchorPointer(sn.state)
									}
									sn.state.bump()
								}
								return true
							case ui.KeyPageDown:
								if sn.state.nav.StepUnitPage(calendarcore.Mode(sn.mode), sn.cons, 1) {
									if anchorPointer != nil {
										anchorPointer(sn.state)
									}
									sn.state.bump()
								}
								return true
							}
							return false
						})

						mount.BindGuardedClick(b, nil, func() {
							sn := calMemo.Peek()
							if sn == nil || sn.state == nil || sn.disabled || idx >= sn.unitGrid.Count || !sn.unitGrid.Enabled[idx] {
								return
							}
							d := sn.unitGrid.Dates[idx]
							if sn.zoom {
								sn.state.nav.SelectZoomMonth(idx, d)
								sn.state.bump()
							} else {
								sn.state.nav.SelectUnit(idx)
								sn.state.bump()
								pick(d)
							}
						})
					}
				})
			}
		})
	}

	ui.Show(isQuarter, func() {
		renderGrid(2, 2)
	}, func() {
		renderGrid(3, 4)
	})
}
