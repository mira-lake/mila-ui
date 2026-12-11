package button

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func resolveSlideLabels(loc string, o SlideConfirmOptions, keyMode bool) (armedLabel, confirmedLabel, busyLabel string) {
	if keyMode {
		if o.KeyArmedLabelFunc != nil {
			armedLabel = o.KeyArmedLabelFunc()
		} else {
			armedLabel = o.KeyArmedLabel
		}
		if armedLabel == "" {
			armedLabel = i18n.TextFor(loc, "slideConfirmKeyArmed", nil)
		}
	} else {
		if o.ArmedLabelFunc != nil {
			armedLabel = o.ArmedLabelFunc()
		} else {
			armedLabel = o.ArmedLabel
		}
		if armedLabel == "" {
			armedLabel = i18n.TextFor(loc, "slideConfirmArmed", nil)
		}
	}
	if o.ConfirmedLabelFunc != nil {
		confirmedLabel = o.ConfirmedLabelFunc()
	} else {
		confirmedLabel = o.ConfirmedLabel
	}
	if confirmedLabel == "" {
		confirmedLabel = i18n.TextFor(loc, "slideConfirmConfirmed", nil)
	}
	if o.BusyLabelFunc != nil {
		busyLabel = o.BusyLabelFunc()
	} else {
		busyLabel = o.BusyLabel
	}
	if busyLabel == "" {
		busyLabel = i18n.TextFor(loc, "slideConfirmBusy", nil)
	}
	return armedLabel, confirmedLabel, busyLabel
}

func configureSlideAccessAndLabels(ctrl *slideController, readLabel func() string) {
	c := ctrl.c
	o := ctrl.o
	track := ctrl.track
	st := ctrl.st

	labelsMemo := ui.NewMemo(func() [3]string {
		loc := i18n.ResolveLocaleIn(c)
		a, cf, b := resolveSlideLabels(loc, o, st.keyModeSig.Get())
		return [3]string{a, cf, b}
	})

	accessLabel := func() string {
		lbls := labelsMemo.Get()
		if ctrl.readBusy() {
			return lbls[2]
		}
		if ctrl.readDone() {
			return lbls[1]
		}
		return readLabel()
	}

	track.Range(0, 100, func() float64 {
		return math.Round(float64(ctrl.rawProgress()) * 100)
	}).Step(float64(slideKeyboardStep * 100)).
		Label(accessLabel).
		Description(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "slideConfirmHint", nil)
		})

	// Text corridor padding keeps resting text optically centered between the
	// home puck and destination lock receiver, and active/confirmed text cleanly
	// centered in the filled wake without colliding with the docked puck.
	_, nominalThumbW, _, _ := slideThumbMetrics(slideDefaultWidth, ctrl.h)
	corridorPad := slideTrackPad + nominalThumbW + 12
	restEndPad := float32(46)
	activeStartPad := float32(18)

	restAlpha := func() float32 {
		if ctrl.readDone() || ctrl.readBusy() {
			return 0
		}
		if ctrl.reduced.Get() {
			if st.armedSig.Get() {
				return 0
			}
			return 1
		}
		fade := min(max((st.visualAnim.Get()-0.02)/0.22, 0), 1)
		return 1 - fade*fade*(3-2*fade)
	}

	restPose := func() s.Transform {
		if ctrl.readDone() || ctrl.readBusy() || ctrl.reduced.Get() {
			return s.Transform{}
		}
		fade := min(max((st.visualAnim.Get()-0.02)/0.22, 0), 1)
		if fade == 0 {
			return s.Transform{}
		}
		dir := float32(1)
		if ctrl.rtlReader.Get() {
			dir = -1
		}
		return s.Transform{X: dir * fade * 8}
	}

	activeAlpha := func() float32 {
		if ctrl.readBusy() || ctrl.readDone() {
			return 1
		}
		if !st.armedSig.Get() {
			return 0
		}
		if ctrl.reduced.Get() {
			return 1
		}
		clearT := min(max((st.visualAnim.Get()-0.78)/0.18, 0), 1)
		return max(st.armedAnim.Get()*clearT, 0.01)
	}

	activeText := func() string {
		lbls := labelsMemo.Get()
		if ctrl.readBusy() {
			return lbls[2]
		}
		if ctrl.readDone() {
			return lbls[1]
		}
		return lbls[0]
	}

	readFontSize := func() float32 {
		tok := ctrl.tokens.Get()
		if o.Size == Small || o.Size == Compact || o.Size == Mini {
			return tok.Typography.Label
		}
		return tok.Typography.Body
	}

	readPalette := func() slidePalette {
		tok := ctrl.tokens.Get()
		dis := ctrl.readDisabled()
		done := ctrl.readDone() && !ctrl.readBusy()
		return resolveSlidePalette(*tok, tok.Native, ctrl.readVariant(), dis, done)
	}

	track.Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.ZIndex(0),
			s.MinWidth(0),
		).PassThrough(true).IgnoreInput(true).Unselectable().AccessHidden(true).Children(func() {
			ui.Row().Style(
				s.Position(s.Absolute),
				s.Insets(0),
				s.MinWidth(0),
				s.PaddingStart(corridorPad),
				s.PaddingEnd(restEndPad),
				s.Align(s.Center),
				s.Justify(s.Center),
				ui.LiveOpacity(restAlpha),
				ui.LivePose(restPose),
			).Hidden(func() bool {
				return ctrl.readDone() || ctrl.readBusy()
			}).Children(func() {
				ui.Text(readLabel).Style(
					s.FontSize(readFontSize),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color { return readPalette().restText }),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
				).AccessHidden(true)
			})

			ui.Row().Style(
				s.Position(s.Absolute),
				s.Insets(0),
				s.MinWidth(0),
				s.PaddingStart(activeStartPad),
				s.PaddingEnd(corridorPad),
				s.Align(s.Center),
				s.Justify(s.Center),
				ui.LiveOpacity(activeAlpha),
			).Hidden(func() bool {
				return !ctrl.readBusy() && !ctrl.readDone() && !st.armedSig.Get()
			}).Children(func() {
				ui.Text(activeText).Style(
					s.FontSize(readFontSize),
					s.FontWeight(s.Semibold),
					s.TextColor(func() s.Color { return readPalette().activeText }),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
				).AccessHidden(true)
			})
		})
	})
}
