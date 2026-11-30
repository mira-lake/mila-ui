package calendar

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type localReelHandles struct {
	handles *[maxReelColumns]ui.Handle
	pool    *handlepool.Pool
}

func bindLocalReelHandles(c *ui.Context, root ui.Element, state *DateReelState) {
	handles := &state.handles
	ui.Local(root, handles, func() localReelHandles {
		pool := handlepool.For(c)
		for i := range handles {
			handles[i] = pool.Take()
		}
		return localReelHandles{handles: handles, pool: pool}
	})
}

// Close relinquishes the handles before a later state retirement can use them.
func (r *localReelHandles) Close() error {
	for i, handle := range r.handles {
		r.pool.Put(handle)
		r.handles[i] = ui.Handle{}
	}
	return nil
}

type reelCard struct {
	reelDomain
	state       *DateReelState
	binding     *time.Time
	options     DateReelOptions
	now         time.Time
	popupAction func() bool
	reduced     bool
	canConfirm  bool

	headline, detail        string
	confirmText, cancelText string
}

func dateReelCard(c *ui.Context, s *DateReelState, binding *time.Time, o DateReelOptions, fixedWidth float32, popupAction func() bool) ui.Element {
	root := ui.Column(c).Disabled(o.Disabled)
	watch := paintutil.BindDisabledWatch(c, root)
	if s == nil {
		s = ui.Local(root, "date-reel-state", func() DateReelState { return DateReelState{} })
		bindLocalReelHandles(c, root, s)
	}

	mount.Bind(c, root, "date-reel-owner", s, (*DateReelState).detach)
	bounds := root.LayoutBounds()
	knownDisabled := root.IsDisabled()
	// A chained modifier is visible to the draw pass after the card is built.
	lateDisabled := ui.Local(root, "date-reel-late-disabled", func() bool { return false })
	if knownDisabled {
		*lateDisabled = false
	}
	services := c.Services()
	root.Draw(func(_ *ui.Painter, r ui.Rect) {
		if !knownDisabled {
			watch.Sample(c, lateDisabled)
		}
		if math.Abs(float64(r.W-bounds.W)) > 0.25 {
			services.Invalidate()
		}
	})
	o.Disabled = knownDisabled || *lateDisabled
	inactive := c.WindowHidden() || !c.WindowActive()
	unavailable := o.Disabled || inactive || !root.InView()
	var value time.Time
	if binding != nil {
		value = *binding
	}
	now := reelReferenceNow(c, value, o.Today)
	card := reelCard{
		reelDomain:  newReelDomain(c, now, o),
		state:       s,
		binding:     binding,
		options:     o,
		now:         now,
		popupAction: popupAction,
		reduced:     motion.Reduced(c, o.ReduceMotion) || unavailable,
	}
	valid := s.update(c, value, now, card.reelDomain, unavailable, o.ReadOnly, card.reduced)
	if o.Disabled || inactive {
		s.requestFocus = false
	}
	card.canConfirm = valid && !o.ReadOnly && !o.Disabled
	card.labels(c)
	card.render(c, root, bounds.W, fixedWidth, unavailable)
	return root
}

func (v *reelCard) render(c *ui.Context, root ui.Element, width, fixedWidth float32, unavailable bool) {
	o := v.options
	tok := theme.TokensOf(c)

	vw, vh := c.Size()
	cardMaxW := float32(520)
	if o.Layout == DateReelTime {
		cardMaxW = 320
	}
	if fixedWidth > 0 {
		cardMaxW = fixedWidth
	}
	estW := min(cardMaxW, max(1, vw-24))
	if width > 0 {
		estW = min(cardMaxW, width)
	}

	compact := estW < 440
	shortViewport := vh > 0 && vh < 480

	pad := float32(20)
	if compact {
		pad = 14
	}
	if shortViewport {
		pad = min(pad, 12)
	}

	groupLabel := o.Label
	if groupLabel == "" {
		groupLabel = reelModeText(c, o.Layout, "Label")
	}
	focusInk := tok.Selection.Mark
	presetTone := theme.Tone{
		Surface: tok.Selection.Surface, SurfaceHover: tok.Selection.SurfaceHover,
		SurfacePressed: tok.Selection.SurfacePressed, Border: tok.Selection.Border, Text: tok.Selection.Text,
	}
	if o.Accent != (ui.Color{}) {
		presetTone = theme.ToneFromSeed(o.Accent, tok.Mode, tok.HighContrast)
		focusInk = presetTone.Text
	}

	root.Role(ui.RoleGroup).
		Label(groupLabel).
		FillWidth().
		MaxWidth(cardMaxW).
		MinWidth(0).
		Padding(pad).
		Gap(14)
	if shortViewport {
		root.Gap(10)
	}
	if v.popupAction == nil {
		root.Radius(tok.Radius.Panel).Background(tok.Surface.Base).Border(1, tok.Border.Subtle)
	}

	root.Children(func() {
		v.header(c.Key("header"), compact, &tok)
		contentW := max(1, estW-2*pad)
		stage := reelStage{reelCard: v, focusInk: focusInk, unavailable: unavailable}
		if !stage.render(c.Key("stage"), contentW, compact, shortViewport, &tok) {
			v.announce(c)
		}
		v.footer(c.Key("footer"), contentW, compact, presetTone, &tok)
	})
}

func (v *reelCard) summary(c *ui.Context, moment time.Time) string {
	if v.layout == DateReelTime {
		return formatReelTime(c, moment, v.twentyFour)
	}
	return formatReelHeadline(c, moment, v.today, v.twentyFour)
}

func (v *reelCard) labels(c *ui.Context) {
	v.headline = v.summary(c, v.state.draft)
	if v.layout != DateReelTime {
		v.detail = formatReelDetail(c, v.state.draft)
	}
	v.confirmText = v.options.ConfirmLabel
	if v.confirmText == "" {
		v.confirmText = reelText(c, "Confirm", nil)
	}
	v.cancelText = v.options.CancelLabel
	if v.cancelText == "" {
		v.cancelText = reelText(c, "Reset", nil)
	}
}

type reelKeyCommit struct {
	binding *time.Time
	draft   time.Time
}

func (v *reelCard) queueConfirm() {
	if v.canConfirm {
		s := v.state
		s.keyCommits = append(s.keyCommits, reelKeyCommit{binding: v.binding, draft: s.draft})
	}
}

func (v *reelCard) commit(c *ui.Context, confirmed time.Time) {
	if !v.canConfirm || v.popupAction != nil && !v.popupAction() {
		return
	}
	s := v.state
	s.retireInput()
	s.announced = ""
	if sameWallMoment(s.draft, confirmed) {
		s.pendingSpeak = false
	}
	s.syncColumns(v.reelDomain, true)
	if v.binding != nil {
		*v.binding = confirmed
	}
	s.observed = confirmed
	c.Announce(fmt.Sprintf("%s — %s", v.confirmText, v.summary(c, confirmed)))
	if v.options.OnConfirm != nil {
		v.options.OnConfirm(confirmed)
	}
}

func (v *reelCard) reset() {
	if v.options.Disabled || v.popupAction != nil && !v.popupAction() {
		return
	}
	s := v.state
	s.halt()
	var value time.Time
	if v.binding != nil {
		value = *v.binding
	}
	s.seedFrom(value, v.now, v.reelDomain)
	s.syncColumns(v.reelDomain, v.reduced)
	if v.options.OnCancel != nil {
		v.options.OnCancel()
	}
}

func (v *reelCard) announce(c *ui.Context) {
	s := v.state
	if !s.pendingSpeak {
		return
	}
	s.pendingSpeak = false
	spoken := v.headline
	if v.detail != "" {
		spoken += ", " + v.detail
	}
	if spoken != s.announced {
		s.announced = spoken
		c.Announce(spoken)
	}
}

func (v *reelCard) header(c *ui.Context, compact bool, tok *theme.Tokens) {
	styleTokens := theme.TokensOf(c)
	ui.Column(c).FillWidth().MinWidth(0).Gap(3).Children(func() {
		if v.options.Title != "" {
			ui.Text(c, v.options.Title).
				FontSize(styleTokens.Typography.Label).
				FontWeight(400).
				TextColor(tok.Text.Secondary).
				SingleLine()
		}
		summary := ui.Column(c).FillWidth().MinWidth(0).Gap(2).AccessHidden(true)
		summary.Children(func() {
			headlineSize := float32(20)
			if compact {
				headlineSize = 17
			}
			ui.Text(c, v.headline).
				FontSize(headlineSize).
				FontWeight(500).
				FontFeatures("tnum").
				TextColor(tok.Text.Primary).
				SingleLine()
			if v.detail != "" {
				ui.Text(c, v.detail).
					FontSize(styleTokens.Typography.Label).
					FontWeight(400).
					TextColor(tok.Text.Secondary).
					SingleLine()
			}
		})
	})
}
