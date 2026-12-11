package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	inPlaceTransition  = theme.DurationNormal
	inPlacePulsePeriod = 1500 * time.Millisecond
)

type inPlaceStateKey struct{}

type inPlaceState struct {
	core         recordercore.InPlaceState
	lateDisabled bool
	recordercore.ActionSlots
	inputFn func(ui.InputEvent) bool
}

// handleInput remembers the action presented at pointer-down and consumes
// key auto-repeat on Enter/Space so holding a key never crosses phases.
func (s *inPlaceState) handleInput(ev ui.InputEvent) bool {
	if ev.Kind == ui.InputKeyDown {
		return s.core.ObserveKeyDown(ev.Mods == 0, ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace, ev.Repeat)
	}
	s.core.ObservePointer(ev.Button == 0, ev.Kind == ui.InputPointerDown, ev.Kind == ui.InputPointerUp, ev.Canceled)
	return false
}

func (s *inPlaceState) inputHandler() func(ui.InputEvent) bool {
	if s.inputFn == nil {
		s.inputFn = s.handleInput
	}
	return s.inputFn
}

func (s *inPlaceState) actionCallback(action recordercore.InPlaceAction) func() {
	switch action {
	case recordercore.InPlaceStart:
		if s.CanDispatch(recordercore.ActionStart) {
			return s.StartAction()
		}
	case recordercore.InPlaceConfirm:
		if s.CanDispatch(recordercore.ActionConfirm) {
			return s.ConfirmAction()
		}
	}
	return nil
}

func inPlaceRecorder(c *ui.Context, o Options, phase Phase, metrics recorderMetrics, reduced, paused bool) ui.Element {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	corePhase := recordercore.Phase(phase)
	active := corePhase != recordercore.PhaseIdle
	signal := recordercore.RecentInPlaceSamples(o.Samples)

	root := ui.Row(c).Size(metrics.Slot, metrics.Slot).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleGroup).
		Label(recorderLabel(c, o.Label, "recorderLabel")).
		Disabled(o.Disabled).Busy(phase == Processing)
	watch := paintutil.BindDisabledWatch(c, root)

	tok := theme.TokensOf(c)
	root.Children(func() {
		plan := recordercore.ResolveInPlaceAction(corePhase, o.Disabled, o.OnStart != nil, o.OnConfirm != nil)
		action := plan.Action
		interactive := plan.Interactive

		c.Key("inplace-action")
		b := button.StyleButton(c, ui.ButtonBase(c), button.Style{
			Variant:      button.Quiet,
			Size:         metrics.buttonSize,
			IconOnly:     true,
			Disabled:     plan.NativeDisabled,
			ReduceMotion: reduced || !interactive,
		}).Size(metrics.Slot, metrics.Slot).Radius(metrics.Slot / 2).Padding(0).Center().
			Busy(phase == Processing).DimDisabled(false)
		tok.ConfigureFocusRing(b, false)

		s := ui.Local(b, inPlaceStateKey{}, func() inPlaceState { return inPlaceState{} })
		root.Draw(func(*ui.Painter, ui.Rect) { watch.Sample(c, &s.lateDisabled) })

		var reading string
		if active {
			reading = s.core.FormatElapsed(o.Elapsed)
			root.Value(reading)
			b.Value(reading)
		}
		label, tip := inPlaceLabels(c, o, corePhase, reading)
		b.Label(label).Description(tip)

		// Respect ancestor Disabled(true) containers in addition to o.Disabled.
		effectiveDisabled := o.Disabled || b.IsDisabled() || s.lateDisabled
		controlDisabled := o.Disabled || root.IsDisabled() || s.lateDisabled
		if controlDisabled {
			action = recordercore.InPlaceNoAction
			interactive = false
		}
		if !effectiveDisabled && action == recordercore.InPlaceNoAction {
			// Keep focus on the button during Processing (or confirm-less Recording)
			// so Escape continues to cancel and assistive tech sees it as unavailable.
			b.AccessDisabled(true).Scale(1, 1)
		}

		s.Refresh(recordercore.ActionAvailability{
			Phase:       corePhase,
			Unavailable: controlDisabled || c.WindowHidden(),
			HasStart:    o.OnStart != nil,
			HasConfirm:  o.OnConfirm != nil,
			HasCancel:   o.OnCancel != nil,
		}, o.OnStart, o.OnConfirm, o.OnCancel)

		animPaused := paused || effectiveDisabled
		snap := s.core.SyncPhase(corePhase, action, c.Now(), reduced, animPaused)

		// Suppress the visual tooltip when the phase changes under a stationary pointer;
		// restore it after the pointer leaves and returns. Accessible description remains.
		_, _, over := b.PointerPosition()
		if s.core.SyncTooltip(snap.PhaseChanged, b.Bounds().W > 0, over) {
			b.Tooltip(tip)
		}

		if s.CanDispatch(recordercore.ActionCancel) {
			b.OnShortcut(0, ui.KeyEscape, func() {
				if !c.ShortcutRepeated() {
					s.TriggerCancel()
				}
			})
		}

		hovered := interactive && b.Hovered()
		pressed := interactive && b.Pressed()
		focused := !effectiveDisabled && b.Focused()
		bg, edge, ink := inPlaceFaceColors(tok, o.Appearance, phase, effectiveDisabled, hovered, pressed, focused)
		b.Background(bg).Border(theme.BorderWidthBase, edge).TextColor(ink)

		// Paint a restrained inner acoustic breath strictly inside the fixed circle.
		if phase == Recording && !effectiveDisabled && !reduced {
			blueMark := tok.Accent.Blue.Mark
			strokeElevation := tok.Traits.StrokeElevation
			started := snap.RecordingAt
			snapSignal := signal
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if !rectVisible(p, r) {
					return
				}
				pf := recordercore.SampleInPlacePulse(toCoreRect(r), p.Now(), started, inPlacePulsePeriod, snapSignal, animPaused || watch.Disabled(c), strokeElevation)
				if !pf.Visible {
					return
				}
				if pf.NeedsFrame {
					motion.RequestFrame(p, ambientPace)
				}
				p.Stroke(fromCoreRect(pf.Ring), blueMark.Alpha(pf.Alpha), pf.Ring.H/2, 2.0)
			})
		}

		inPlaceGlyphs(
			c, b, tok, corePhase, snap,
			ink, effectiveDisabled, reduced, animPaused, watch,
			signal, metrics,
		)

		b.HandleInput(s.inputHandler())
		_, held := b.PressedButton()
		allow := s.core.AllowClick(action, held)
		if cb := s.actionCallback(action); cb != nil && (allow || !b.Clicked()) {
			b.OnClick(cb)
		}
	})

	return root
}

func inPlaceLabels(c *ui.Context, o Options, phase recordercore.Phase, reading string) (label, tip string) {
	switch phase {
	case recordercore.PhaseRecording:
		label = recorderLabel(c, o.ConfirmLabel, "recorderConfirm")
	case recordercore.PhaseProcessing:
		label = recorderLabel(c, o.BusyLabel, "recorderBusy")
	default:
		label = recorderLabel(c, o.StartLabel, "recorderStart")
	}
	switch recordercore.ResolveInPlaceHint(phase, o.OnCancel != nil) {
	case recordercore.InPlaceHintRecordingWithCancel:
		tip = i18n.Text(c, "recorderInPlaceRecordingHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
	case recordercore.InPlaceHintRecordingNoCancel:
		tip = i18n.Text(c, "recorderInPlaceRecordingNoCancelHint", map[string]any{
			"label":   label,
			"elapsed": reading,
		})
	case recordercore.InPlaceHintBusyWithCancel:
		tip = i18n.Text(c, "recorderInPlaceBusyCancelHint", map[string]any{
			"label": label,
		})
	default:
		tip = label
	}
	return label, tip
}
