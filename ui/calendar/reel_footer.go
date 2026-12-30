package calendar

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

func (ctrl *reelCardCtrl) footerFits(contentW float32, presets []DateReelPreset, tok *theme.Tokens, showReset bool) bool {
	c := ctrl.ctx.Value()
	if c == nil || tok == nil {
		return true
	}
	font := reelFontFamily(tok)
	confirmW := measureReelTextWidth(c, &ctrl.footerTextCache, font, ctrl.confirmTextMemo.Get(), tok.Typography.Body, s.Medium, false)
	var cancelW float32
	if showReset {
		cancelW = measureReelTextWidth(c, &ctrl.footerTextCache, font, ctrl.cancelTextMemo.Get(), tok.Typography.Body, s.Medium, false)
	}
	remaining := calendarcore.ReelFooterRemainingWidth(contentW, confirmW, cancelW, showReset, len(presets))
	for _, preset := range presets {
		if remaining < 0 {
			return false
		}
		remaining -= measureReelTextWidth(c, &ctrl.footerTextCache, font, preset.Label, tok.Typography.Caption, s.Medium, false)
	}
	return remaining >= 0
}

func (ctrl *reelCardCtrl) renderFooter() {
	inPopover := ctrl.popupAction != nil

	type footerBaseSpec struct {
		contentW  float32
		compact   bool
		showReset bool
		stretch   bool
	}
	footerBaseMemo := readers.MemoFunc(func() footerBaseSpec {
		sn := ctrl.snapMemo.Get()
		if sn == nil {
			return footerBaseSpec{}
		}
		_, showReset, stretch := calendarcore.ReelFooterFlags(
			sn.draft,
			sn.value,
			true,
			inPopover,
			sn.showCancel,
			ctrl.onCancel != nil,
			sn.readOnly,
			sn.compact,
			sn.domain.Layout,
			sn.domain.MinuteStep,
		)
		return footerBaseSpec{
			contentW:  sn.contentW,
			compact:   sn.compact,
			showReset: showReset,
			stretch:   stretch,
		}
	}, func(a, b footerBaseSpec) bool { return a == b })

	presetIdxMemo := ui.NewMemoFunc(func() *reelPresetIndex {
		if ctrl.presetsSource == nil {
			return &reelPresetIndex{}
		}
		ps := *ctrl.presetsSource.Get()
		if len(ps) == 0 {
			return &reelPresetIndex{}
		}
		seen := make(presetOccurrences, len(ps))
		keys := make([]string, len(ps))
		byKey := make(map[string]DateReelPreset, len(ps))
		for i, p := range ps {
			k := seen.key(p.ID, i)
			keys[i] = k
			byKey[k] = p
		}
		return &reelPresetIndex{keys: keys, byKey: byKey}
	}, nil)

	type footerSpec struct {
		kind       reelFooterLayoutKind
		hasPresets bool
		showReset  bool
		stretch    bool
	}
	footerMemo := readers.MemoFunc(func() footerSpec {
		base := footerBaseMemo.Get()
		var presets []DateReelPreset
		if ctrl.presetsSource != nil {
			presets = *ctrl.presetsSource.Get()
		}
		hasPresets := len(presets) > 0
		kind := reelFooterDefault
		switch {
		case hasPresets && (base.compact || !ctrl.footerFits(base.contentW, presets, ctrl.tokens.Get(), base.showReset)):
			kind = reelFooterStackedPresets
		case base.compact:
			kind = reelFooterCompactOnly
		}
		return footerSpec{
			kind:       kind,
			hasPresets: hasPresets,
			showReset:  base.showReset,
			stretch:    base.stretch,
		}
	}, func(a, b footerSpec) bool { return a == b })

	renderPresets := func() {
		group := ui.Row().
			Role(ui.RoleGroup).
			Label(func() string {
				if c := ctrl.ctx.Value(); c != nil {
					return reelText(c, "Presets", nil)
				}
				return ""
			}).
			Style(s.Dynamic(func() s.Attr {
				base := s.Of(s.MinWidth(0), s.Gap(6), s.Align(s.Center))
				if footerMemo.Get().kind == reelFooterStackedPresets {
					return s.Of(base, s.Wrap(true), s.Width(s.Fill))
				}
				return s.Of(base, s.Grow(1))
			}))
		group.Children(func() {
			mount.ForStrings(func() []string { return presetIdxMemo.Get().keys }, func(k string) {
				key := k
				type chipSnap struct {
					label    string
					target   time.Time
					allowed  bool
					active   bool
					disabled bool
					accent   s.Color
				}
				chipMemo := readers.MemoFunc(func() chipSnap {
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
				}, func(a, b chipSnap) bool { return a == b })

				chip := button.Button(
					func() string { return chipMemo.Get().label },
					button.Options{
						Style: button.Style{
							Variant: button.Neutral,
							Size:    button.Small,
						},
						Content: func() {
							ui.Text(func() string { return chipMemo.Get().label }).Style(
								paintutil.CaptionSize(ctrl.tokens),
								s.FontWeight(s.Medium),
								s.SingleLine(true),
							)
						},
					},
				).Disabled(func() bool { return chipMemo.Get().disabled }).AccessSelected(func() bool { return chipMemo.Get().active })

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
					if accent, ok := resolveReelAccent(tok.Native, cm.accent); ok {
						tone = tok.ToneFromSeed(accent)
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

				ctrl.bindGuardedFooterClick(chip, func() func() bool {
					sn := ctrl.snapMemo.Peek()
					cm := chipMemo.Peek()
					if sn == nil || sn.state != ctrl.state || cm.disabled || !cm.allowed || sn.readOnly || readers.PeekBool(ctrl.readOnlyProp) {
						return func() bool { return false }
					}
					if ctrl.popupAction != nil && !ctrl.popupAction() {
						return func() bool { return false }
					}
					label := cm.label
					epoch := ctrl.readOnlyEpoch
					return func() bool {
						curSn := ctrl.snapMemo.Peek()
						curCm := chipMemo.Peek()
						if curSn == nil || curSn.state != ctrl.state || curCm.disabled || !curCm.allowed {
							return false
						}
						if curSn.readOnly || readers.PeekBool(ctrl.readOnlyProp) || ctrl.readOnlyEpoch != epoch {
							return false
						}
						if ctrl.popupAction != nil && !ctrl.popupAction() {
							return false
						}
						return curCm.label == label
					}
				}, func(sn *reelCardSnap) {
					cm := chipMemo.Peek()
					if sn == nil || sn.state == nil || cm.disabled || !cm.allowed || ctrl.effDis.Peek() {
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
		if !inPopover {
			ctrl.resetFocus.Candidates = func() []ui.Element {
				if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() || readers.PeekBool(ctrl.readOnlyProp) {
					return nil
				}
				sn := ctrl.snapMemo.Peek()
				if sn == nil || sn.unavailable {
					return nil
				}
				drums := make([]ui.Element, 0, len(sn.specs))
				add := func(key string) {
					if el, ok := ctrl.colSlots.Get(key); ok && !slices.Contains(drums, el) {
						drums = append(drums, el)
					}
				}
				add(ctrl.lastEdited)
				if i := ctrl.state.core.FocusCol; i >= 0 && i < len(sn.specs) {
					add(sn.specs[i].Key)
				}
				for _, spec := range sn.specs {
					add(spec.Key)
				}
				return drums
			}
		}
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
					ctrl.cancelTextMemo.Get,
					button.Options{
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
					},
				).Disabled(func() bool {
					sn := ctrl.snapMemo.Get()
					return sn == nil || sn.disabled || (!inPopover && sn.readOnly)
				})
				if !inPopover {
					ctrl.resetFocus.Watch(cancelBtn)
				}
				cancelBtn.Style(s.Dynamic(func() s.Attr {
					if footerMemo.Get().stretch && !inPopover {
						return s.Height(36)
					}
					return s.Attr{}
				}))
				ctrl.bindGuardedFooterClick(cancelBtn, func() func() bool {
					sn := ctrl.snapMemo.Peek()
					if sn == nil || sn.state != ctrl.state || sn.disabled {
						return func() bool { return false }
					}
					if inPopover {
						if !ctrl.popupAction() {
							return func() bool { return false }
						}
						return func() bool { return ctrl.popupAction() }
					}
					if sn.readOnly || readers.PeekBool(ctrl.readOnlyProp) {
						return func() bool { return false }
					}
					epoch := ctrl.readOnlyEpoch
					return func() bool {
						curSn := ctrl.snapMemo.Peek()
						return curSn != nil && curSn.state == ctrl.state && !curSn.disabled &&
							!curSn.readOnly && !readers.PeekBool(ctrl.readOnlyProp) && ctrl.readOnlyEpoch == epoch
					}
				}, func(_ *reelCardSnap) {
					ctrl.cancelOrReset()
				})
			})

			confirmBtn := button.Button(
				ctrl.confirmTextMemo.Get,
				button.Options{
					Style: button.Style{
						Variant: button.Primary,
						Size:    button.Small,
					},
				},
			).Disabled(func() bool { sn := ctrl.snapMemo.Get(); return sn == nil || !sn.canConfirm })
			confirmBtn.Style(s.Dynamic(func() s.Attr {
				if footerMemo.Get().stretch {
					return s.Of(s.Grow(1), s.Height(38))
				}
				return s.MinWidth(88)
			}))
			ctrl.bindGuardedFooterClick(confirmBtn, func() func() bool {
				sn := ctrl.snapMemo.Peek()
				if sn == nil || sn.state != ctrl.state || !sn.canConfirm || sn.readOnly || readers.PeekBool(ctrl.readOnlyProp) {
					return func() bool { return false }
				}
				if ctrl.popupAction != nil && !ctrl.popupAction() {
					return func() bool { return false }
				}
				boundVal := ctrl.valueSig.Peek()
				draft := sn.state.core.Draft
				epoch := ctrl.readOnlyEpoch
				return func() bool {
					curSn := ctrl.snapMemo.Peek()
					if curSn == nil || curSn.state != ctrl.state || !curSn.canConfirm {
						return false
					}
					if curSn.readOnly || readers.PeekBool(ctrl.readOnlyProp) || ctrl.readOnlyEpoch != epoch {
						return false
					}
					if ctrl.popupAction != nil && !ctrl.popupAction() {
						return false
					}
					return ctrl.valueSig.Peek() == boundVal &&
						curSn.state.core.Draft == draft
				}
			}, func(sn *reelCardSnap) {
				ctrl.commit(sn.state.core.Draft)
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

func (ctrl *reelCardCtrl) bindGuardedFooterClick(btn ui.Element, capture func() func() bool, run func(*reelCardSnap)) {
	btn.OnKey(mount.RepeatActivation)
	blocked := mount.GuardTargetRelease(btn, func() func() bool {
		if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() {
			return func() bool { return false }
		}
		var check func() bool
		if capture != nil {
			check = capture()
		}
		return func() bool {
			if !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() {
				return false
			}
			return check == nil || check()
		}
	})
	btn.OnClick(func() {
		if blocked() || !*ctrl.alive || ctrl.state.owner != ctrl || ctrl.effDis.Peek() {
			return
		}
		sn := ctrl.snapMemo.Peek()
		if sn != nil && sn.state == ctrl.state {
			run(sn)
		}
	})
}
