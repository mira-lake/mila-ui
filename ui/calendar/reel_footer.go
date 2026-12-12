package calendar

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelPresetIndex struct {
	keys  []string
	byKey map[string]DateReelPreset
}

type reelFooterLayoutKind uint8

const (
	reelFooterDefault reelFooterLayoutKind = iota
	reelFooterStackedPresets
	reelFooterCompactOnly
)

func (ctrl *reelCardCtrl) footerFits(sn *reelCardSnap, tok *theme.Tokens, showReset bool) bool {
	font := ""
	if tok != nil {
		if tok.Native != nil && tok.Native.Font != "" {
			font = tok.Native.Font
		} else {
			font = tok.Typography.UIFont
		}
	}
	confirmW := measureReelTextWidth(ctrl.c, font, sn.confirmText, tok.Typography.Body, s.Medium, false)
	var cancelW float32
	if showReset {
		cancelW = measureReelTextWidth(ctrl.c, font, sn.cancelText, tok.Typography.Body, s.Medium, false)
	}
	remaining := calendarcore.ReelFooterRemainingWidth(sn.contentW, confirmW, cancelW, showReset, len(sn.presets))
	for _, preset := range sn.presets {
		if remaining < 0 {
			return false
		}
		remaining -= measureReelTextWidth(ctrl.c, font, preset.Label, tok.Typography.Caption, s.Medium, false)
	}
	return remaining >= 0
}

func (ctrl *reelCardCtrl) renderFooter() {
	type footerSpec struct {
		kind       reelFooterLayoutKind
		hasPresets bool
		showReset  bool
		stretch    bool
	}
	footerMemo := ui.NewMemo(func() footerSpec {
		sn := ctrl.snapMemo.Get()
		tok := ctrl.tokens.Get()
		if sn == nil {
			return footerSpec{}
		}
		inPopover := ctrl.popupAction != nil
		hasPresets := len(sn.presets) > 0
		_, showReset, stretch := calendarcore.ReelFooterFlags(
			sn.draft,
			sn.value,
			sn.valueSig != nil,
			inPopover,
			sn.showCancel,
			ctrl.onCancel != nil,
			sn.readOnly,
			sn.compact,
			sn.domain.Layout,
			sn.domain.MinuteStep,
		)
		kind := reelFooterDefault
		switch {
		case hasPresets && (sn.compact || !ctrl.footerFits(sn, tok, showReset)):
			kind = reelFooterStackedPresets
		case sn.compact:
			kind = reelFooterCompactOnly
		}
		return footerSpec{
			kind:       kind,
			hasPresets: hasPresets,
			showReset:  showReset,
			stretch:    stretch,
		}
	})

	presetIdxMemo := ui.NewMemoFunc(func() reelPresetIndex {
		sn := ctrl.snapMemo.Get()
		if sn == nil || len(sn.presets) == 0 {
			return reelPresetIndex{}
		}
		seen := make(presetOccurrences, len(sn.presets))
		keys := make([]string, len(sn.presets))
		byKey := make(map[string]DateReelPreset, len(sn.presets))
		for i, p := range sn.presets {
			k := seen.key(p.ID, i)
			keys[i] = k
			byKey[k] = p
		}
		return reelPresetIndex{keys: keys, byKey: byKey}
	}, nil)

	presetKeysMemo := ui.NewMemoFunc(func() []string {
		return presetIdxMemo.Get().keys
	}, slices.Equal)

	renderPresets := func() {
		group := ui.Row().
			Role(ui.RoleGroup).
			Label(func() string { return reelText(ctrl.c, "Presets", nil) }).
			Style(s.Dynamic(func() s.Attr {
				base := s.Of(s.MinWidth(0), s.Gap(6), s.Align(s.Center))
				if footerMemo.Get().kind == reelFooterStackedPresets {
					return s.Of(base, s.Wrap(true), s.Width(s.Fill))
				}
				return s.Of(base, s.Grow(1))
			}))
		group.Children(func() {
			ui.For(presetKeysMemo, func(k string) string { return k }, func(k string) {
				key := k
				type chipSnap struct {
					label    string
					target   time.Time
					allowed  bool
					active   bool
					disabled bool
					accent   s.Color
				}
				chipMemo := ui.NewMemo(func() chipSnap {
					sn := ctrl.snapMemo.Get()
					p, ok := presetIdxMemo.Get().byKey[key]
					if sn == nil || !ok {
						return chipSnap{disabled: true}
					}
					target := calendarcore.ReelPresetTarget(p.Time, sn.now, sn.draft, sn.domain.Layout, sn.domain.MinuteStep)
					allowed := sn.domain.Allowed(target)
					active := calendarcore.SameWallMoment(sn.draft, target)
					return chipSnap{
						label:    p.Label,
						target:   target,
						allowed:  allowed,
						active:   active,
						disabled: sn.disabled || sn.readOnly || !allowed,
						accent:   sn.accent,
					}
				})

				chip := button.Button(
					func() string { return chipMemo.Get().label },
					button.Options{
						Style: button.Style{
							Variant:      button.Neutral,
							Size:         button.Small,
							DisabledFunc: func() bool { return chipMemo.Get().disabled },
						},
						Content: func() {
							ui.Text(func() string { return chipMemo.Get().label }).Style(s.Dynamic(func() s.Attr {
								tok := ctrl.tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Caption),
									s.FontWeight(s.Medium),
									s.SingleLine(true),
								)
							}))
						},
					},
				).AccessSelected(func() bool { return chipMemo.Get().active })

				chip.Style(s.Dynamic(func() s.Attr {
					cm := chipMemo.Get()
					if cm.disabled || !cm.active {
						return s.Attr{}
					}
					tok := ctrl.tokens.Get()
					tone := theme.Tone{
						Surface:        tok.Selection.Surface,
						SurfaceHover:   tok.Selection.SurfaceHover,
						SurfacePressed: tok.Selection.SurfacePressed,
						Border:         tok.Selection.Border,
						Text:           tok.Selection.Text,
					}
					if cm.accent != (s.Color{}) {
						tone = tok.ToneFromSeed(paintutil.Color(tok.Native, cm.accent))
					}
					return s.Of(
						s.Background(tone.Surface),
						s.TextColor(tone.Text),
						s.BorderWidth(1),
						s.BorderColor(tone.Border),
						s.Hover(s.Background(tone.SurfaceHover), s.BorderColor(tone.Border)),
						s.Pressed(s.Background(tone.SurfacePressed), s.BorderColor(tone.Border)),
					)
				}))

				type reelBtnSession struct {
					has bool
					gen uint64
					st  *DateReelState
					val *ui.Signal[time.Time]
				}
				var pressSess reelBtnSession
				chip.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							pressSess = reelBtnSession{
								has: true,
								gen: ctrl.sessionSig.Peek(),
								st:  ctrl.stateMemo.Peek(),
								val: ui.Untrack(ctrl.valSigRead),
							}
						}
					case ui.PointerCancel:
						pressSess = reelBtnSession{}
					}
				})
				mount.BindGuardedClick(chip, nil, func() {
					ps := pressSess
					pressSess = reelBtnSession{}
					sn := ctrl.snapMemo.Peek()
					cm := chipMemo.Peek()
					if sn == nil || sn.state == nil || cm.disabled || !cm.allowed || ui.Untrack(ctrl.readOwnDis) || ctrl.probe.Peek() {
						return
					}
					if ps.has && (ps.gen != ctrl.sessionSig.Peek() || ps.st != sn.state || ps.val != ui.Untrack(ctrl.valSigRead)) {
						return
					}
					if ctrl.popupAction != nil && !ctrl.popupAction() {
						return
					}
					sn.state.core.ApplyPreset(cm.target, sn.domain, sn.reduced)
					sn.state.bump()
				})
			})
		})
	}

	renderActions := func() {
		inPopover := ctrl.popupAction != nil
		showResetMemo := ui.NewMemo(func() bool { return footerMemo.Get().showReset })
		row := ui.Row().Style(s.Dynamic(func() s.Attr {
			base := s.Of(s.NoShrink(true), s.Gap(8), s.Align(s.Center))
			kind := footerMemo.Get().kind
			if kind == reelFooterStackedPresets || kind == reelFooterCompactOnly {
				return s.Of(base, s.Width(s.Fill), s.Justify(s.End))
			}
			return base
		}))
		row.Children(func() {
			ui.Show(showResetMemo, func() {
				cancelBtn := button.Button(
					func() string {
						if sn := ctrl.snapMemo.Get(); sn != nil {
							return sn.cancelText
						}
						return ""
					},
					button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
							DisabledFunc: func() bool {
								sn := ctrl.snapMemo.Get()
								return sn == nil || sn.disabled || (!inPopover && sn.readOnly && ctrl.onCancel == nil)
							},
						},
					},
				)
				cancelBtn.Style(s.Dynamic(func() s.Attr {
					if footerMemo.Get().stretch && !inPopover {
						return s.Height(36)
					}
					return s.Attr{}
				}))
				var cancelPressGen uint64
				var cancelPressSt *DateReelState
				var cancelPressVal *ui.Signal[time.Time]
				cancelBtn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							cancelPressGen = ctrl.sessionSig.Peek()
							cancelPressSt = ctrl.stateMemo.Peek()
							cancelPressVal = ui.Untrack(ctrl.valSigRead)
						}
					case ui.PointerCancel:
						cancelPressGen, cancelPressSt, cancelPressVal = 0, nil, nil
					}
				})
				mount.BindGuardedClick(cancelBtn, nil, func() {
					pg, ps, pv := cancelPressGen, cancelPressSt, cancelPressVal
					cancelPressGen, cancelPressSt, cancelPressVal = 0, nil, nil
					ctrl.resetSession(pg, ps, pv)
				})
			})

			confirmBtn := button.Button(
				func() string {
					if sn := ctrl.snapMemo.Get(); sn != nil {
						return sn.confirmText
					}
					return ""
				},
				button.Options{
					Style: button.Style{
						Variant:      button.Primary,
						Size:         button.Small,
						DisabledFunc: func() bool { sn := ctrl.snapMemo.Get(); return sn == nil || !sn.canConfirm },
					},
				},
			)
			confirmBtn.Style(s.Dynamic(func() s.Attr {
				if footerMemo.Get().stretch {
					return s.Of(s.Grow(1), s.Height(38))
				}
				return s.MinWidth(88)
			}))
			var confirmPressGen uint64
			var confirmPressSt *DateReelState
			var confirmPressVal *ui.Signal[time.Time]
			confirmBtn.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						confirmPressGen = ctrl.sessionSig.Peek()
						confirmPressSt = ctrl.stateMemo.Peek()
						confirmPressVal = ui.Untrack(ctrl.valSigRead)
					}
				case ui.PointerCancel:
					confirmPressGen, confirmPressSt, confirmPressVal = 0, nil, nil
				}
			})
			mount.BindGuardedClick(confirmBtn, nil, func() {
				pg, ps, pv := confirmPressGen, confirmPressSt, confirmPressVal
				confirmPressGen, confirmPressSt, confirmPressVal = 0, nil, nil
				if sn := ctrl.snapMemo.Peek(); sn != nil && sn.state != nil {
					ctrl.commit(pg, ps, pv, sn.state.core.Draft)
				}
			})
		})
	}

	hasPresetsMemo := ui.NewMemo(func() bool { return footerMemo.Get().hasPresets })
	showSpacerMemo := ui.NewMemo(func() bool {
		fs := footerMemo.Get()
		return !fs.hasPresets && fs.kind == reelFooterDefault
	})

	ui.Box().Style(s.Dynamic(func() s.Attr {
		kind := footerMemo.Get().kind
		if kind == reelFooterStackedPresets {
			return s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(10))
		}
		if kind == reelFooterCompactOnly {
			return s.Of(s.Direction(s.Vertical), s.Width(s.Fill))
		}
		return s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Center), s.Gap(12))
	})).Children(func() {
		ui.Show(hasPresetsMemo, renderPresets)
		ui.Show(showSpacerMemo, func() {
			ui.Box().Style(s.Grow(1))
		})
		renderActions()
	})
}
