package filter

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

type chipSnapshot struct {
	keys  []string
	byKey map[string]filtercore.Chip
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

	var chipScratch filtercore.Scratch
	type rememberedValue struct {
		condition Condition
		label     string
	}
	var previous map[filtercore.ConditionKey]rememberedValue
	var source uint64
	ui.OnCleanup(func() { chipScratch = filtercore.Scratch{} })

	empty := &chipSnapshot{}
	projected := ui.NewMemo(func() *chipSnapshot {
		_ = env.dataVer.Get()
		if source != env.s.dismissGen || len(env.condsSnap) == 0 {
			previous = nil
			source = env.s.dismissGen
		}
		if len(env.condsSnap) == 0 {
			chipScratch = filtercore.Scratch{}
			return empty
		}
		loc := env.locale()
		unavailableText := localizedIssue(loc, filtercore.IssueUnavailableValue)
		fc := fieldCatalog(env.fieldsSnap)
		cc := conditionCatalog(env.condsSnap)
		items := filtercore.ProjectChips(&fc, &cc, unavailableText, &chipScratch)
		snap := &chipSnapshot{keys: make([]string, len(items)), byKey: make(map[string]filtercore.Chip, len(items))}
		next := make(map[filtercore.ConditionKey]rememberedValue, len(items))
		for i, chip := range items {
			cond := env.condsSnap[i]
			if chip.Issue == nil {
				next[chip.Key] = rememberedValue{cond, chip.DisplaySummary}
			} else if chip.Issue == filtercore.IssueUnavailableValue {
				last, ok := previous[chip.Key]
				if chip.RawSummary == chip.DisplaySummary && chip.DisplaySummary != "" {
					last = rememberedValue{cond, chip.DisplaySummary}
					ok = true
				}
				chip.DisplaySummary = unavailableText
				if ok && conditionEqual(last.condition, cond) && last.label != "" {
					chip.DisplaySummary = last.label + " · " + unavailableText
					next[chip.Key] = last
				}
			}
			k := "cond:" + chip.Key.ID + ":" + strconv.Itoa(chip.Key.Occurrence)
			snap.keys[i], snap.byKey[k] = k, chip
		}
		previous = next
		return snap
	})
	keys := func() []string { return projected.Get().keys }
	chips.Children(func() {
		ui.Show(func() bool { return len(keys()) == 0 }, func() {
			ui.Row().Style(
				s.MinHeight(filterControlHeight),
				s.Align(s.Center),
				s.Gap(6),
				s.Padding(0, 4),
			).Children(func() {
				ui.Icon(icons.ListFilter()).Style(
					s.Size(s.Px(13), s.Px(13)),
					s.NoShrink(true),
					paintutil.MutedText(env.tokens),
				).AccessHidden(true)
				ui.Text(func() string {
					return env.label(env.labels.Empty, "filterNoConditions")
				}).Style(
					paintutil.LabelSize(env.tokens),
					paintutil.MutedText(env.tokens),
				)
			})
		})

		mount.ForStrings(keys, func(k string) {
			key := projected.Peek().byKey[k].Key
			// Keep the last rendered content while For animates a removed chip.
			var current filtercore.Chip
			var icon *ui.SVG
			version := readers.VersionMemo(func() bool {
				next, ok := projected.Get().byKey[k]
				if !ok {
					return false
				}
				var nextIcon *ui.SVG
				if i := next.FieldIndex; i >= 0 && i < len(env.fieldsSnap) {
					nextIcon = env.fieldsSnap[i].Icon
				}
				if next == current && nextIcon == icon {
					return false
				}
				current, icon = next, nextIcon
				return true
			})
			readChip := func() filtercore.Chip {
				_ = version.Get()
				return current
			}

			chipDescription := func() string {
				cd := readChip()
				desc := cd.FieldLabel + " · " + cd.DisplaySummary
				if cd.Issue != nil && cd.Issue != filtercore.IssueUnavailableValue {
					prefix := env.label(env.labels.Invalid, "filterNeedsAttention")
					issue := localizedIssue(env.locale(), cd.Issue)
					if prefix != "" && prefix != issue {
						desc = prefix + " · " + issue + ": " + desc
					} else {
						desc = issue + ": " + desc
					}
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
					cd := readChip()
					invalid := cd.Issue != nil
					padStart := float32(10)
					if invalid || icon != nil {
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
				ui.Show(func() bool {
					cd := readChip()
					return cd.Issue != nil
				}, func() {
					ui.Icon(icons.CircleAlert()).Style(
						s.Size(s.Px(13), s.Px(13)),
						s.NoShrink(true),
						s.TextColor(func() s.Color { return env.tokens.Get().Status.Danger.Mark }),
					).AccessHidden(true)
				}, func() {
					ui.DynamicOn(func() *ui.SVG {
						cd := readChip()
						if cd.Issue != nil {
							return nil
						}
						return icon
					}, func(ic *ui.SVG) {
						if ic == nil {
							return
						}
						ui.Icon(ic).Style(
							s.Size(s.Px(13), s.Px(13)),
							s.NoShrink(true),
							paintutil.MutedText(env.tokens),
						).AccessHidden(true)
					})
				})

				ui.Spans(func() []ui.Span {
					tok := env.tokens.Get()
					cd := readChip()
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
					s.SingleLine(true),
					s.LineHeight(1.3),
					paintutil.LabelSize(env.tokens),
				)

				removeLabel := func() string {
					cd := readChip()
					rm := env.label(env.labels.Remove, "filterRemove")
					return rm + " " + cd.FieldLabel + ": " + cd.DisplaySummary
				}
				removeBtn := button.IconButton(removeLabel, icons.X(), button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				}).Description(chipDescription).Style(s.NoShrink(true))
				removeBtn.Disabled(func() bool { return !env.canChange() || env.condsPending.Get() })

				env.registerRemoveButton(key, removeBtn)
				ui.OnCleanup(func() {
					env.unregisterRemoveButton(key, removeBtn)
				})

				removeBtn.OnKey(repeatActivation)
				releaseBlocked := mount.GuardTargetRelease(removeBtn, func() func() bool {
					stamp := env.captureSource()
					cur := readers.UntrackValue(env.readConditions)
					condsNil := cur == nil
					want, found := conditionByKey(cur, key)
					// In-place reorders or value edits within the same source epoch keep
					// this chip removable; nil/empty slice transitions or synchronized
					// snapshot updates cancel the held release.
					field := want.Field
					valuesNil := want.Values == nil
					return func() bool {
						if !found || !env.sourceMatches(stamp) {
							return false
						}
						liveConds := readers.UntrackValue(env.readConditions)
						if (liveConds == nil) != condsNil {
							return false
						}
						live, ok := conditionByKey(liveConds, key)
						return ok && live.Field == field && (live.Values == nil) == valuesNil
					}
				})
				removeBtn.OnClick(func() {
					if releaseBlocked() || !env.canChange() {
						return
					}
					stamp := env.captureSource()
					cd := projected.Peek().byKey[k]
					env.removeCondition(key, cd.FieldLabel, stamp)
				})
			})
		})
	})
}
