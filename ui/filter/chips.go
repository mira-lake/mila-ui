package filter

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var chipTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut},
	Opacity:   true,
	Position:  true,
	Pose:      true,
}

type chipRowItem struct {
	key filtercore.ConditionKey
}

func renderFilterChips(env *filterEnv) {
	chips := ui.Row().Style(
		s.Wrap(true),
		s.MinWidth(0),
		s.Gap(6),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			if env.readNarrow() {
				return s.Width(s.Fill)
			}
			return s.Of(s.Grow(1), s.Basis(0))
		}),
	)

	projectedMemo := ui.NewMemoFunc(func() []filtercore.Chip {
		_ = env.dataVer.Get()
		loc := env.locale()
		unavailableText := localizedIssue(loc, filtercore.IssueUnavailableValue)
		fc := fieldCatalog(env.fieldsSnap)
		cc := conditionCatalog(env.condsSnap)
		var scratch filtercore.Scratch
		return filtercore.ProjectChips(&fc, &cc, unavailableText, &scratch)
	}, nil)

	chipItemsMemo := ui.NewMemoFunc(func() []chipRowItem {
		proj := projectedMemo.Get()
		if len(proj) == 0 {
			return nil
		}
		out := make([]chipRowItem, len(proj))
		for i := range proj {
			out[i] = chipRowItem{key: proj[i].Key}
		}
		return out
	}, func(a, b []chipRowItem) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})

	isEmptyMemo := ui.NewMemo(func() bool {
		return len(chipItemsMemo.Get()) == 0
	})

	chips.Children(func() {
		ui.Show(isEmptyMemo, func() {
			ui.Row().Style(
				s.MinHeight(filterControlHeight),
				s.Align(s.Center),
				s.Gap(6),
				s.Padding(0, 4),
			).Children(func() {
				ui.Icon(icons.ListFilter()).Style(
					s.Size(s.Px(13), s.Px(13)),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						return s.TextColor(env.tokens.Get().Text.Muted)
					}),
				).AccessHidden(true)
				ui.Text(func() string {
					return env.resolvedLabels().Empty
				}).Style(s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
				}))
			})
		})

		ui.For(chipItemsMemo, func(it chipRowItem) string {
			return "cond:" + it.key.ID + ":" + strconv.Itoa(it.key.Occurrence)
		}, func(it chipRowItem) {
			key := it.key

			readChip := func() (filtercore.Chip, *ui.SVG, bool) {
				proj := projectedMemo.Get()
				for i := range proj {
					if proj[i].Key == key {
						var icon *ui.SVG
						if proj[i].FieldIndex >= 0 && proj[i].FieldIndex < len(env.fieldsSnap) {
							icon = env.fieldsSnap[proj[i].FieldIndex].Icon
						}
						return proj[i], icon, true
					}
				}
				return filtercore.Chip{}, nil, false
			}

			chipDescription := func() string {
				cd, _, ok := readChip()
				if !ok {
					return ""
				}
				desc := cd.FieldLabel + " · " + cd.RawSummary
				if cd.Issue != nil {
					desc = localizedIssue(env.locale(), cd.Issue) + ": " + desc
				}
				return desc
			}

			chip := ui.Row().Style(
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.MinHeight(filterControlHeight),
				s.Align(s.Center),
				s.Gap(5),
				s.Padding(2, 4),
				s.BorderWidth(theme.BorderWidthBase),
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					cd, fieldIcon, _ := readChip()
					invalid := cd.Issue != nil
					padStart := float32(10)
					if invalid || fieldIcon != nil {
						padStart = 8
					}
					attrs := []s.Attr{
						s.PaddingStart(padStart),
						s.Radius(tok.Radius.Small),
					}
					if invalid {
						attrs = append(attrs,
							s.Background(tok.Status.Danger.Surface),
							s.BorderColor(tok.Status.Danger.Border),
						)
					} else {
						attrs = append(attrs,
							s.Background(tok.Surface.Raised),
							s.BorderColor(tok.Border.Subtle),
							tok.Shadow.Subtle.Attr(),
						)
						if !env.isDisabled() {
							attrs = append(attrs, s.Hover(s.BorderColor(tok.Border.Control)))
						}
					}
					if !env.reduced.Get() {
						attrs = append(attrs,
							ui.Animate(chipTransition),
							s.Enter(s.Opacity(0), s.Scale(0.96)),
							s.Exit(s.Opacity(0), s.Scale(0.96)),
						)
					}
					return s.Of(attrs...)
				}),
			).Tooltip(chipDescription)

			chip.Children(func() {
				type leadingGlyph struct {
					invalid bool
					icon    *ui.SVG
				}
				mount.Keyed(func() leadingGlyph {
					cd, icon, ok := readChip()
					if !ok {
						return leadingGlyph{}
					}
					return leadingGlyph{invalid: cd.Issue != nil, icon: icon}
				}, func(g leadingGlyph) {
					if g.invalid {
						ui.Icon(icons.CircleAlert()).Style(
							s.Size(s.Px(13), s.Px(13)),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								return s.TextColor(env.tokens.Get().Status.Danger.Mark)
							}),
						).AccessHidden(true)
					} else if g.icon != nil {
						ui.Icon(g.icon).Style(
							s.Size(s.Px(13), s.Px(13)),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								return s.TextColor(env.tokens.Get().Text.Muted)
							}),
						).AccessHidden(true)
					}
				})

				ui.Spans(func() []ui.Span {
					tok := env.tokens.Get()
					cd, _, ok := readChip()
					if !ok {
						return nil
					}
					return []ui.Span{
						{
							Text:  cd.FieldLabel + " · ",
							Style: s.Of(s.TextColor(tok.Text.Muted), s.FontWeight(s.Regular)),
						},
						{
							Text:  cd.DisplaySummary,
							Style: s.Of(s.TextColor(tok.Text.Primary), s.FontWeight(s.Medium)),
						},
					}
				}).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.LineHeight(1.3),
					s.Dynamic(func() s.Attr {
						return s.FontSize(env.tokens.Get().Typography.Label)
					}),
				)

				removeLabel := func() string {
					cd, _, ok := readChip()
					if !ok {
						return env.resolvedLabels().Remove
					}
					return env.resolvedLabels().Remove + " " + cd.FieldLabel + ": " + cd.DisplaySummary
				}
				removeBtn := button.IconButton(removeLabel, icons.X(), button.Style{
					Variant:          button.Quiet,
					Size:             button.Mini,
					DisabledFunc:     func() bool { return env.isDisabled() || !env.canChange() },
					ReduceMotionFunc: env.reduced.Get,
				}).Description(chipDescription)

				env.registerRemoveButton(key, removeBtn)
				ui.OnCleanup(func() {
					env.unregisterRemoveButton(key, removeBtn)
				})

				releaseBlocked := attachSelfReleaseGuard(removeBtn, env.probe)
				btnAlive := true
				ui.OnCleanup(func() { btnAlive = false })
				var pressStamp sourceStamp
				var pressCond Condition
				var pressCondOK bool
				var pressByPointer bool
				var clearSeq uint64
				removeBtn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						clearSeq++
						if ev.Button == 0 {
							pressByPointer = true
							pressStamp = env.captureSource()
							pressCond, pressCondOK = conditionByKey(ui.Untrack(env.readConditions), key)
						} else {
							pressByPointer = false
						}
					case ui.PointerRelease:
						if ev.Button != 0 {
							pressByPointer = false
							return
						}
						clearSeq++
						seq := clearSeq
						env.c.Post(func() {
							if btnAlive && clearSeq == seq {
								pressByPointer = false
							}
						})
					case ui.PointerCancel:
						clearSeq++
						pressByPointer = false
					}
				})
				removeBtn.OnKey(func(ui.KeyEvent) bool {
					clearSeq++
					pressByPointer = false
					return false
				})
				removeBtn.OnClick(func() {
					byPtr := pressByPointer
					stamp := pressStamp
					wantCond := pressCond
					wantOK := pressCondOK
					pressByPointer = false
					clearSeq++
					if releaseBlocked() || env.isDisabledNow() || !ui.Untrack(env.canChange) {
						return
					}
					if byPtr {
						if !env.sourceMatches(stamp) || !wantOK {
							return
						}
						liveCond, ok := conditionByKey(ui.Untrack(env.readConditions), key)
						if !ok || liveCond.ID != wantCond.ID || liveCond.Field != wantCond.Field {
							return
						}
					} else {
						stamp = env.captureSource()
					}
					cd := ui.Untrack(func() filtercore.Chip {
						c, _, _ := readChip()
						return c
					})
					env.removeCondition(key, cd.FieldLabel, stamp)
				})
			})
		})
	})
}
