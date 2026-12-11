package meter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextUsageOptions supplies optional budget and disclosure presentation.
// Buffer reserves capacity; it is never added to observed Used. Nil omits it;
// a non-nil unknown amount remains unknown. Expanded belongs to the original
// object/window; nil keeps the details visible. Reactive *Func overrides take
// precedence over their static counterparts and never fall back to static
// values when returning nil.
type ContextUsageOptions struct {
	Expanded         *ui.Signal[bool]
	ExpandedFunc     func() *ui.Signal[bool]
	Buffer           *ContextAmount
	BufferFunc       func() *ContextAmount
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// ContextUsage preserves the simple panel entry. Use ContextUsagePanel to also
// supply reserved capacity. A nil expanded keeps details visible; a non-nil
// signal belongs to the original object/window.
func ContextUsage[V ContextSnapshotSource](v V, expanded *ui.Signal[bool]) ui.Element {
	return ContextUsagePanel(v, ContextUsageOptions{Expanded: expanded})
}

// ContextUsagePanel builds a compact capacity panel with aligned category,
// amount and window-share columns and optional reserve. Its independently
// interactive summary strip stays visible while details fold. Data and updates
// belong to the caller. Inspection and disclosure perform no I/O, model
// request, compression or file read.
func ContextUsagePanel[V ContextSnapshotSource](v V, o ContextUsageOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readSnap, snapDyn := snapshotSource(v)
	readBuffer, _ := optContextAmountPtr(o.Buffer, o.BufferFunc)
	readOwnDisabled, disOptDyn := optBool(o.Disabled, o.DisabledFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	panel := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	if disOptDyn {
		panel.AccessDisabled(readOwnDisabled)
	} else if o.Disabled {
		panel.AccessDisabled(true)
	}

	probe := attachHostProbe(panel, nil)
	tokens := probe.Tokens()
	inView := panel.InView(ui.InViewOptions{})
	effectiveDisabled := boolReaderFunc{
		get: func() bool {
			own := readOwnDisabled()
			anc := probe.Disabled().Get()
			return own || anc
		},
		peek: func() bool { return ui.Untrack(readOwnDisabled) || probe.SyncDisabled() },
	}
	syncUnavailable := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.SyncDisabled() || winHidden.Peek()
	}
	instantMemo := boolReaderFunc{
		get: func() bool {
			red := reduced.Get()
			dis := effectiveDisabled.Get()
			wh := winHidden.Get()
			wa := winActive.Get()
			iv := inView.Get()
			return red || dis || wh || !wa || !iv
		},
		peek: func() bool {
			return reduced.Peek() || effectiveDisabled.Peek() || winHidden.Peek() || !winActive.Peek() || !inView.Peek()
		},
	}

	ic := newInspectionController()

	planMemo := ui.NewMemoFunc(func() contextUsagePlanResult {
		return computeContextUsagePlan(c, *tokens.Get(), readSnap(), readBuffer(), "", "usageContextMismatch", "usageContextOver")
	}, nil)

	ui.WatchFunc(func() []metercore.TrackItem {
		return planMemo.Get().plan.Items
	}, func(items, _ []metercore.TrackItem) {
		if alive {
			ic.Reconcile(items)
		}
	}, nil)

	activeIdxMemo := ui.NewMemo(func() int {
		return ic.ActiveIndex(planMemo.Get().plan.Items, effectiveDisabled.Get())
	})

	trackDataMemo := ui.NewMemoFunc(func() usageTrackData {
		res := planMemo.Get()
		snap := readSnap()
		loc := i18n.ResolveLocaleIn(c)
		title := i18n.TextFor(loc, "usageContext", nil)
		label := title + " · " + metercore.FormatContextPercent(toCoreAmount(snap.Used), toCoreAmount(snap.Window)) + " · " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		if snap.CategoriesEstimated {
			label = i18n.TextFor(loc, "usageReadableComposition", nil) + " · " + metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: res.plan.Used, Quality: "≈"}) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}
		return usageTrackData{
			items:       res.plan.Items,
			colors:      res.itemCols,
			denominator: res.plan.Limit,
			used:        res.plan.Used,
			limit:       snap.Window.Amount,
			label:       label,
			keyboard:    true,
			saturate:    false,
		}
	}, nil)

	// Escape clears pinned inspection first, letting enclosing ExpandableCard handle
	// Escape when nothing is pinned.
	panel.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})

	cardOpts := card.ExpandableCardOptions{
		TitleFunc:        func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageContext", nil) },
		Icon:             icons.CircleDot(),
		OverviewStyle:    card.OverviewStrip,
		ReduceMotionFunc: instantMemo.Get,
		Overview: func() {
			mountContextUsageSummary(c, &alive, probe, readSnap, snapDyn, tokens, instantMemo.Get)

			estCaption := ui.NewMemo(func() [2]string {
				snap := readSnap()
				if !snap.CategoriesEstimated {
					return [2]string{}
				}
				loc := i18n.ResolveLocaleIn(c)
				res := planMemo.Get()
				lbl := i18n.TextFor(loc, "usageReadableCompositionCaption", nil)
				val := i18n.TextFor(loc, "usageUnknownValue", nil)
				act := activeIdxMemo.Get()
				if act >= 0 && act < len(res.plan.Rows) {
					lbl, val = res.plan.Rows[act].Label, metercore.FormatContextUsageAmount(res.plan.Rows[act].Value)
				} else if res.plan.Known {
					share := metercore.FormatContextPercent(metercore.Amount{Known: true, Amount: res.plan.Used}, toCoreAmount(snap.Window))
					val = i18n.TextFor(loc, "usageReadableWindowShare", map[string]any{"percent": share})
				}
				return [2]string{lbl, val}
			})
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
			).Hidden(func() bool { return !readSnap().CategoriesEstimated }).Children(func() {
				ui.Text(func() string { return estCaption.Get()[0] }).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}),
				)
				ui.Text(func() string { return estCaption.Get()[1] }).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.FontFeatures("tnum"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}),
				)
			})

			knownMemo := ui.NewMemo(func() bool { return planMemo.Get().plan.Known })
			ui.Show(knownMemo.Get, func() {
				track := mountUsageTrack(c, &alive, trackDataMemo, ic, activeIdxMemo, tokens, effectiveDisabled, syncUnavailable, instantMemo, usageTrackConfig{
					height:  theme.CapacityTrackCompactHeight,
					gap:     1,
					dimFade: .45,
					probe:   probe,
				})
				track.Style(s.Dynamic(func() s.Attr {
					if !readSnap().CategoriesEstimated {
						return s.Attr{}
					}
					tok := tokens.Get()
					return s.Of(
						s.Background(meterEmptyTrackColor(*tok, false)),
						s.Radius(metercore.TrackRadius(theme.CapacityTrackCompactHeight, tok.Radius.Control)),
					)
				}))
			}, func() {
				capacityTrack(func() float32 { return theme.CapacityTrackCompactHeight }, tokens).Style(
					s.Background(func() s.Color { return meterEmptyTrackColor(*tokens.Get(), false) }),
				).Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUnknown", nil) })
			})

			mountContextUsageNotices(func() contextUsageNotices { return planMemo.Get().notices }, tokens)
		},
	}
	if o.ExpandedFunc != nil {
		cardOpts.ExpandedFunc = o.ExpandedFunc
	}

	budgetRowsMemo := ui.NewMemoFunc(func() struct {
		rows []metercore.ContextUsageRow
		cols []s.Color
	} {
		snap := readSnap()
		buf := readBuffer()
		if !snap.CategoriesEstimated || (!snap.Remaining.Known && buf == nil) {
			return struct {
				rows []metercore.ContextUsageRow
				cols []s.Color
			}{}
		}
		loc := i18n.ResolveLocaleIn(c)
		rows := metercore.AppendContextBudgetRows(nil, toCoreAmount(snap.Remaining), toCoreAmount(snap.Window), toCoreAmountPtr(buf), metercore.ContextUsageLabels{
			Free:    i18n.TextFor(loc, "usageFree", nil),
			Reserve: i18n.TextFor(loc, "usageBuffer", nil),
		})
		cols := resolveContextRowColors(nil, *tokens.Get(), snap.Categories, rows)
		return struct {
			rows []metercore.ContextUsageRow
			cols []s.Color
		}{rows: rows, cols: cols}
	}, nil)

	panel.Children(func() {
		inner := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
		)
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if o.Disabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			card.ExpandableCard(o.Expanded, cardOpts, func() {
				mountContextUsageTable(
					c, &alive, probe,
					func() []metercore.ContextUsageRow { return planMemo.Get().plan.Rows },
					func() []s.Color { return planMemo.Get().rowCols },
					ic, activeIdxMemo, tokens, syncUnavailable, instantMemo,
				)

				hasBudget := ui.NewMemo(func() bool { return len(budgetRowsMemo.Get().rows) > 0 })
				ui.Show(hasBudget.Get, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(theme.SpaceMicro),
						s.Padding(theme.SpaceInline, 0, 0),
					).Children(func() {
						ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageObservedBudget", nil) }).Style(
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
							}),
						)
						mountContextUsageTable(
							c, &alive, probe,
							func() []metercore.ContextUsageRow { return budgetRowsMemo.Get().rows },
							func() []s.Color { return budgetRowsMemo.Get().cols },
							ic, activeIdxMemo, tokens, syncUnavailable, instantMemo,
						)
					})
				})
			})

			metaMemo := ui.NewMemo(func() string {
				snap := readSnap()
				return metercore.JoinNonEmpty(" · ", snap.Scope, snap.Basis, snap.At, snap.SourceLabel, snap.Detail)
			})
			ui.Text(metaMemo.Get).Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
				}),
			).Selectable().Hidden(func() bool { return metaMemo.Get() == "" })
		})
	})

	return panel
}

func mountContextUsageNotices(readNotices func() contextUsageNotices, tokens ui.Reader[*theme.Tokens]) {
	ui.Text(func() string { return readNotices().overflow }).Style(
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
		}),
	).Role(ui.RoleStatus).Hidden(func() bool { return readNotices().overflow == "" })

	ui.Text(func() string { return readNotices().detail }).Style(
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
		}),
	).Role(ui.RoleStatus).Hidden(func() bool { return readNotices().detail == "" })
}

func mountContextUsageEstimateCaption(c *ui.Context, tokens ui.Reader[*theme.Tokens]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageReadableComposition", nil) }).Style(
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
		ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageWindowShare", nil) }).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.TextAlign(s.End),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
	})
}

func mountContextUsageSummary(c *ui.Context, alive *bool, probe *hostProbe, readSnap func() ContextSnapshot, snapDyn bool, tokens ui.Reader[*theme.Tokens], reduceFunc func() bool) {
	if snapDyn {
		var rollUntil time.Time
		disWatcher := newSyncDisableWatcher(probe, alive, func() bool {
			return !rollUntil.IsZero() && c.Now().Before(rollUntil) && !ui.Untrack(reduceFunc)
		}, func() {
			rollUntil = time.Time{}
		})
		ui.Watch(reduceFunc, func(red, _ bool) {
			if *alive && red {
				rollUntil = time.Time{}
				disWatcher.Stop()
			}
		})
		watchInit := false
		ui.Watch(func() [2]float64 {
			snap := readSnap()
			r, k := contextPercentRatio(snap)
			if !k {
				return [2]float64{0, 0}
			}
			return [2]float64{r, 1}
		}, func(_, _ [2]float64) {
			if !*alive {
				return
			}
			if !watchInit {
				watchInit = true
				return
			}
			if !ui.Untrack(reduceFunc) {
				rollUntil = c.Now().Add(motion.SpringNumericMetric.Duration + 400*time.Millisecond)
				disWatcher.Start()
			}
		})
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
	).Children(func() {
		buildContextPercent(c, readSnap, tokens, reduceFunc).Style(
			s.NoShrink(true),
			s.FontWeight(s.Semibold),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
		)
		ui.Text(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUsed", nil) }).Style(
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
		ui.Text(func() string {
			snap := readSnap()
			return metercore.FormatContextUsageAmount(toCoreAmount(snap.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(snap.Window))
		}).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
	})
}

func mountContextUsageNumbers(readValue func() metercore.Amount, readPercent func() string, tokens ui.Reader[*theme.Tokens]) {
	ui.Text(func() string { return metercore.FormatContextUsageAmount(readValue()) }).Style(
		s.Width(64),
		s.MinWidth(0),
		s.NoShrink(true),
		s.FontFeatures("tnum"),
		s.TextAlign(s.End),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
		}),
	)
	ui.Text(readPercent).Style(
		s.Width(50),
		s.MinWidth(0),
		s.NoShrink(true),
		s.FontFeatures("tnum"),
		s.TextAlign(s.End),
		s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
	)
}

type contextUsageTableEntry struct {
	row   metercore.ContextUsageRow
	color s.Color
}

func mountContextUsageTable(
	c *ui.Context,
	alive *bool,
	probe *hostProbe,
	readRows func() []metercore.ContextUsageRow,
	readColors func() []s.Color,
	ic *inspectionController,
	activeIdx ui.Reader[int],
	tokens ui.Reader[*theme.Tokens],
	syncUnavailable func() bool,
	instantMemo ui.Reader[bool],
) {
	type tableProj struct {
		keys  []string
		byKey map[string]contextUsageTableEntry
	}
	projMemo := ui.NewMemoFunc(func() tableProj {
		rows := readRows()
		cols := readColors()
		keys := make([]string, len(rows))
		byKey := make(map[string]contextUsageTableEntry, len(rows))
		for i, r := range rows {
			k := itemKeyString(r.Key)
			keys[i] = k
			var col s.Color
			if i < len(cols) {
				col = cols[i]
			}
			byKey[k] = contextUsageTableEntry{row: r, color: col}
		}
		return tableProj{keys: keys, byKey: byKey}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string { return projMemo.Get().keys }, func(a, b []string) bool {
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

	tableCol := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(2),
	).FocusGroup(ui.Vertical | ui.Horizontal)
	tableCol.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() || !ic.core.HasPinned() {
			return false
		}
		ic.ClearPinned()
		return true
	})
	tableCol.Children(func() {
		ui.For(keysMemo.Get, func(k string) string { return k }, func(k string) {
			entryMemo := ui.NewMemo(func() contextUsageTableEntry { return projMemo.Get().byKey[k] })

			rowAlive := true
			ui.OnCleanup(func() {
				rowAlive = false
				if e := entryMemo.Peek(); e.row.Key != (metercore.ItemKey{}) {
					ic.SetHovered(e.row.Key, false)
					ic.SetFocused(e.row.Key, false)
				}
			})

			markDimAnim := ui.NewAnimated(0, ui.Animation{Duration: usageHoverDuration})
			bgFadeAnim := ui.NewAnimated(1, ui.Animation{Duration: usageHoverDuration})
			rowDisWatcher := newSyncDisableWatcher(probe, &rowAlive, func() bool {
				return !ui.Untrack(markDimAnim.Settled) || !ui.Untrack(bgFadeAnim.Settled)
			}, func() {
				snapAnimated(markDimAnim, 0)
				snapAnimated(bgFadeAnim, 1)
			})
			ui.OnCleanup(func() {
				markDimAnim.Stop()
				bgFadeAnim.Stop()
			})

			type animIn struct {
				trackIdx int
				active   int
				instant  bool
			}
			animInit := false
			ui.Watch(func() animIn {
				return animIn{
					trackIdx: entryMemo.Get().row.TrackIndex,
					active:   activeIdx.Get(),
					instant:  instantMemo.Get(),
				}
			}, func(in, _ animIn) {
				if !rowAlive || !*alive {
					return
				}
				dimT := float32(0)
				if in.trackIdx >= 0 && in.active >= 0 && in.active != in.trackIdx {
					dimT = .45
				}
				bgT := float32(1)
				if in.trackIdx >= 0 && in.active == in.trackIdx {
					bgT = 0
				}
				instant := in.instant || syncUnavailable()
				if !animInit || instant {
					animInit = true
					snapAnimated(markDimAnim, dimT)
					snapAnimated(bgFadeAnim, bgT)
					return
				}
				moving := false
				if markDimAnim.Target() != dimT || (ui.Untrack(markDimAnim.Settled) && markDimAnim.Peek() != dimT) {
					markDimAnim.Animate(dimT, ui.Animation{Duration: usageHoverDuration})
					moving = true
				}
				if bgFadeAnim.Target() != bgT || (ui.Untrack(bgFadeAnim.Settled) && bgFadeAnim.Peek() != bgT) {
					bgFadeAnim.Animate(bgT, ui.Animation{Duration: usageHoverDuration})
					moving = true
				}
				if moving {
					rowDisWatcher.Start()
				}
			})

			isInteractive := ui.NewMemo(func() bool { return entryMemo.Get().row.TrackIndex >= 0 })
			ui.Show(isInteractive.Get, func() {
				rowBtn := ui.Row().Focusable().Role(ui.RoleToggleButton).
					Checked(func() bool { return ic.IsPinned(entryMemo.Get().row.Key) }).
					Label(func() string {
						r := entryMemo.Get().row
						return r.Label + ", " + metercore.FormatContextUsageAmount(r.Value) + ", " + r.Percent
					}).
					Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Padding(0),
						s.Cursor(s.CursorPointer),
						s.Radius(func() float32 { return tokens.Get().Radius.Control }),
					)
				rowBtn.OnHover(func(in bool) {
					if rowAlive && *alive {
						ic.SetHovered(entryMemo.Peek().row.Key, in)
					}
				})
				rowBtn.OnFocus(func(in bool) {
					if rowAlive && *alive {
						ic.SetFocused(entryMemo.Peek().row.Key, in)
					}
				})
				bindGuardedClick(
					c,
					rowBtn,
					&rowAlive,
					newVersionedOwner(func() metercore.ItemKey { return entryMemo.Get().row.Key }),
					func(_ metercore.ItemKey) bool { return entryMemo.Peek().row.TrackIndex >= 0 },
					syncUnavailable,
					func(key metercore.ItemKey) { ic.Toggle(key) },
				)
				rowBtn.Children(func() {
					mountContextUsageTableRowInner(entryMemo, markDimAnim, bgFadeAnim, tokens, &rowAlive)
				})
			}, func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
				).Children(func() {
					mountContextUsageTableRowInner(entryMemo, markDimAnim, bgFadeAnim, tokens, &rowAlive)
				})
			})
		})
	})
}

func mountContextUsageTableRowInner(
	entryMemo ui.Reader[contextUsageTableEntry],
	markDimAnim *ui.Animated,
	bgFadeAnim *ui.Animated,
	tokens ui.Reader[*theme.Tokens],
	alive *bool,
) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.Surface.Hover))
		}),
		ui.LiveOpacity(func() float32 { return 1 - bgFadeAnim.Get() }),
	).AccessHidden(true)

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(22),
		s.Gap(theme.SpaceInline),
		s.Align(s.Center),
		s.ZIndex(1),
	).Children(func() {
		mark := ui.Box().Style(
			s.Width(7),
			s.Height(7),
			s.NoShrink(true),
			s.Radius(func() float32 { return tokens.Get().Radius.Micro }),
			s.Background(func() s.Color {
				e := entryMemo.Get()
				if e.row.Key.Kind == metercore.ItemReserve {
					return s.Transparent
				}
				return e.color
			}),
			ui.LiveOpacity(func() float32 { return 1 - markDimAnim.Get() }),
		)
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			e := entryMemo.Peek()
			if e.row.Key.Kind != metercore.ItemReserve {
				return
			}
			tok := resolvePaintTokens(p.Theme(), tokens.Peek())
			usageReservePaint(p, r, resolvePainterColor(p, tok, e.color), resolvePainterColor(p, tok, tok.Surface.Subtle), 2)
		})
		ui.Watch(func() [2]any { return [2]any{entryMemo.Get().color, tokens.Get()} }, func(_, _ [2]any) {
			if *alive && mark.Valid() {
				mark.Repaint()
			}
		})

		ui.Text(func() string { return entryMemo.Get().row.Label }).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
			}),
		)
		mountContextUsageNumbers(
			func() metercore.Amount { return entryMemo.Get().row.Value },
			func() string { return entryMemo.Get().row.Percent },
			tokens,
		)
	})
}
