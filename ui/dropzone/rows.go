package dropzone

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rowKey struct {
	ownerGen uint64
	id       string
}

// String returns the compact key shown in the automation tree.
func (k rowKey) String() string {
	return keyutil.HashKey("dropzone-row-", k.id, strconv.FormatUint(k.ownerGen, 10))
}

type rowSnap struct {
	id         string
	name       string
	size       int64
	category   FileCategory
	status     dropzonecore.Status
	progress   float32
	errMsg     string
	retryable  bool
	preview    *ui.Bitmap
	attemptSeq uint64
	shakeSeq   uint64
	fresh      bool
}

type listSnap struct {
	ownerGen uint64
	keys     []rowKey
	byID     map[string]rowSnap
}

var (
	listContainerBase = s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	rowOuterBase = s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(8, 0, 0, 0),
	)
	rowCardBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(58),
		s.PaddingTop(8),
		s.PaddingBottom(8),
		s.PaddingEnd(8),
		s.Gap(12),
		s.Align(s.Center),
		s.BorderWidth(1),
	)
	rowThumbBoxBase = s.Of(
		s.Size(40, 40),
		s.NoShrink(true),
		s.Overflow(s.Clip),
	)
	rowIconBoxBase = s.Of(
		s.Size(40, 40),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	rowCopyBase = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(2),
	)
	rowNameBase = s.Of(
		s.FontWeight(500),
		s.SingleLine(true),
		s.Ellipsis("\u2026"),
	)
	rowMetaBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(6),
	)
	rowSizeBase = s.Of(
		s.FontFeatures("tnum"),
		s.NoShrink(true),
		s.SingleLine(true),
	)
	rowDotBase       = s.Of(s.NoShrink(true))
	rowUploadingBase = s.Of(
		s.FontFeatures("tnum"),
		s.SingleLine(true),
		s.Ellipsis("\u2026"),
	)
	rowUploadedBase = s.Of(
		s.Direction(s.Horizontal),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(5),
	)
	rowFailedBase = s.Of(
		s.Direction(s.Horizontal),
		s.Grow(1),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(5),
	)
	rowCaptionEllipsisBase = s.Of(
		s.SingleLine(true),
		s.Ellipsis("\u2026"),
	)
	rowFailedReasonBase = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.SingleLine(true),
		s.Ellipsis("\u2026"),
	)
	rowProgressWrapBase = s.Of(
		s.Width(s.Fill),
		s.Padding(5, 0, 2, 0),
	)
	rowProgressTrackBase = s.Of(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.Height(4),
		s.Radius(theme.RadiusPill),
		s.Overflow(s.Clip),
	)
	rowActionsBase = s.Of(
		s.Direction(s.Horizontal),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceTight),
	)
)

// FileIcon returns the semantic icon SVG corresponding to name and mimeType.
func FileIcon(name, mimeType string) *ui.SVG {
	return categoryIcon(ClassifyFile(name, mimeType))
}

func categoryIcon(category FileCategory) *ui.SVG {
	switch category {
	case CategoryImage:
		return icons.FileImage()
	case CategoryVideo:
		return icons.FilePlay()
	case CategoryArchive:
		return icons.FileArchive()
	case CategoryDocument:
		return icons.FileText()
	case CategoryCode:
		return icons.FileCode()
	default:
		return icons.File()
	}
}

func (v *dropzoneView) initListSnap() {
	var trackedOwner *State
	var trackedGen uint64
	v.listSnapMemo = ui.NewMemoFunc(func() listSnap {
		st := v.activeState.Get()
		_ = st.version()
		if st != trackedOwner {
			trackedOwner = st
			trackedGen++
		}
		items := st.core.LiveItems()
		if len(items) == 0 {
			return listSnap{ownerGen: trackedGen}
		}
		keys := make([]rowKey, len(items))
		byID := make(map[string]rowSnap, len(items))
		for i := range items {
			it := &items[i]
			keys[i] = rowKey{ownerGen: trackedGen, id: it.ID}
			byID[it.ID] = rowSnap{
				id:         it.ID,
				name:       it.Name,
				size:       it.Size,
				category:   FileCategory(it.Category),
				status:     it.Status,
				progress:   it.Progress,
				errMsg:     it.Error,
				retryable:  it.Retryable,
				preview:    it.Preview,
				attemptSeq: it.AttemptSeq,
				shakeSeq:   it.ShakeSeq,
				fresh:      it.Fresh,
			}
		}
		return listSnap{ownerGen: trackedGen, keys: keys, byID: byID}
	}, nil)

	v.rowKeysMemo = ui.NewMemoFunc(func() []rowKey {
		return v.listSnapMemo.Get().keys
	}, slices.Equal)
}

func (v *dropzoneView) mountList(inside bool) {
	padTop, padHoriz, padBot := float32(4), float32(0), float32(0)
	if inside {
		padTop, padHoriz, padBot = 0, 12, 12
	}
	list := ui.Column().BaseStyle(listContainerBase).
		Style(s.Padding(padTop, padHoriz, padBot, padHoriz)).
		Role(ui.RoleList).
		Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneFilesList", nil)
		})

	listSize := list.Size()
	winSize := v.c.Size()
	listWidth := ui.NewMemo(func() float32 {
		ls := listSize.Get().Width
		ws := winSize.Get().Width
		if ls > 0 {
			return ls
		}
		return ws
	})
	narrowRetry := ui.NewMemo(func() bool {
		w := listWidth.Get()
		return w > 0 && w <= 440
	})
	hideLeading := ui.NewMemo(func() bool {
		w := listWidth.Get()
		return w > 0 && w <= 300
	})

	list.Children(func() {
		ui.For(v.rowKeysMemo, func(k rowKey) rowKey { return k }, func(k rowKey) {
			v.mountRow(k, inside, narrowRetry, hideLeading)
		})
	})
}

type progressWatchState struct {
	status     dropzonecore.Status
	progress   float32
	attemptSeq uint64
	reduced    bool
}

type progressPaintKey struct {
	tok    *theme.Tokens
	accent s.Color
	pct    float32
	rtl    bool
}

type thumbBorderKey struct {
	tok *theme.Tokens
}

func (v *dropzoneView) mountRow(k rowKey, inside bool, narrowRetry, hideLeading *ui.Memo[bool]) {
	rowMemo := ui.NewMemo(func() rowSnap {
		snap := v.listSnapMemo.Get()
		return snap.byID[k.id]
	})
	initRow := ui.Untrack(rowMemo.Get)

	// Clear Fresh flag in the backing entry so a later list placement switch
	// does not replay entrance motion.
	clearFresh := func() {
		st := v.activeState.Peek()
		if st == nil {
			return
		}
		items := st.core.LiveItems()
		for i := range items {
			if items[i].ID == k.id {
				items[i].Fresh = false
				return
			}
		}
	}

	outer := ui.Column().BaseStyle(rowOuterBase).
		Role(ui.RoleListItem).
		Label(func() string { return rowMemo.Get().name })

	rowInView := outer.InView(ui.InViewOptions{})
	rowReduced := ui.NewMemo(func() bool {
		red := v.effReduced.Get()
		vis := rowInView.Get()
		return red || !vis
	})

	// Pure-paint row entrance (LiveOpacity + LivePose), gated by per-row InView
	// so rows added offscreen in a long list emit zero idle frames or timers.
	mountedPaintSeq := v.paintSeq
	pendingEnter := initRow.fresh && !ui.Untrack(v.effReduced.Get)
	pendingInitialShake := initRow.fresh && initRow.shakeSeq > 0
	clearFresh()

	if pendingEnter {
		enterOp := ui.NewAnimated(1, smoothSpring)
		enterY := ui.NewAnimated(0, smoothSpring)
		ui.Watch(rowReduced.Get, func(red, _ bool) {
			if !red && pendingEnter {
				pendingEnter = false
				if v.paintSeq <= mountedPaintSeq+1 {
					enterOp.Jump(0)
					enterY.Jump(-12)
					enterOp.Animate(1, smoothSpring)
					enterY.Animate(0, smoothSpring)
				}
				return
			}
			if red {
				enterOp.Jump(1)
				enterY.Jump(0)
			}
		})
		outer.Style(
			ui.LiveOpacity(enterOp),
			ui.LivePose(ui.AnimatedPose{Y: enterY}),
		)
	}

	canRetry := ui.NewMemo(func() bool {
		r := rowMemo.Get()
		return r.status == dropzonecore.StatusFailed && v.options.OnUpload != nil && r.retryable
	})

	// Progress smoothing & retry reset without remounting the row or losing focus,
	// gated by per-row visibility so offscreen progress updates jump silently.
	initPct := dropzonecore.ClampPercent(initRow.progress)
	progressAnim := ui.NewAnimated(initPct, smoothSpring)
	filled100 := ui.NewSignal(initRow.status != dropzonecore.StatusUploading).OwnedWrite()
	lastAttempt := initRow.attemptSeq
	progressInit := false

	readers.WatchSnapshot(func() progressWatchState {
		r := rowMemo.Get()
		red := rowReduced.Get()
		return progressWatchState{
			status:     r.status,
			progress:   r.progress,
			attemptSeq: r.attemptSeq,
			reduced:    red,
		}
	}, func(next, _ progressWatchState) {
		if !progressInit {
			progressInit = true
			lastAttempt = next.attemptSeq
			if next.status == dropzonecore.StatusUploading {
				filled100.Set(false)
				progressAnim.Jump(dropzonecore.ClampPercent(next.progress))
			} else {
				filled100.Set(true)
				progressAnim.Jump(dropzonecore.ClampPercent(next.progress))
			}
			return
		}
		if next.attemptSeq != lastAttempt {
			lastAttempt = next.attemptSeq
			progressAnim.Jump(0)
			if next.status == dropzonecore.StatusUploading {
				filled100.Set(false)
			}
		}
		switch next.status {
		case dropzonecore.StatusUploading:
			filled100.Set(false)
			target := dropzonecore.ClampPercent(next.progress)
			if next.reduced {
				progressAnim.Jump(target)
			} else {
				progressAnim.Animate(target, smoothSpring)
			}
		case dropzonecore.StatusUploaded:
			if !filled100.Peek() {
				if next.reduced {
					progressAnim.Jump(100)
					filled100.Set(true)
				} else {
					progressAnim.Animate(100, smoothSpring)
				}
			}
		default:
			filled100.Set(true)
			progressAnim.Jump(dropzonecore.ClampPercent(next.progress))
		}
	})

	ui.Watch(func() float32 {
		return progressAnim.Get()
	}, func(val, _ float32) {
		if !filled100.Peek() && ui.Untrack(rowMemo.Get).status == dropzonecore.StatusUploaded && val >= 99.5 {
			filled100.Set(true)
		}
	})

	displayPhase := ui.NewMemo(func() dropzonecore.Status {
		r := rowMemo.Get()
		f := filled100.Get()
		if r.status == dropzonecore.StatusUploaded && !f {
			return dropzonecore.StatusUploading
		}
		return r.status
	})

	cardNudge := newRefusalNudge(
		func() uint64 { return rowMemo.Get().shakeSeq },
		rowReduced.Get,
		v.rtlReader.Get,
		false,
	)
	if pendingInitialShake {
		ui.Watch(rowReduced.Get, func(red, _ bool) {
			if !red && pendingInitialShake {
				pendingInitialShake = false
				if v.paintSeq <= mountedPaintSeq+1 {
					if v.rtlReader.Peek() {
						cardNudge.Play(refusalNudgeRTL)
					} else {
						cardNudge.Play(refusalNudgeLTR)
					}
				}
			}
		})
	}

	outer.Children(func() {
		card := ui.Row().BaseStyle(rowCardBase).Style(
			s.PaddingStart(func() float32 {
				if hideLeading.Get() {
					return 14
				}
				return 9
			}),
			s.Radius(func() float32 { return v.tokReader.Get().Radius.Card }),
			s.Background(func() s.Color {
				tok := v.tokReader.Get()
				if inside {
					return tok.Surface.Raised
				}
				return tok.Surface.Base
			}),
			s.BorderColor(func() s.Color {
				tok := v.tokReader.Get()
				if rowMemo.Get().status == dropzonecore.StatusFailed {
					return tok.Status.Danger.Border
				}
				return tok.Border.Subtle
			}),
			ui.LivePose(ui.AnimatedPose{X: cardNudge}),
		)

		card.OnKey(func(ev ui.KeyEvent) bool {
			return v.handleRowKey(k.id, ev)
		})

		card.Children(func() {
			// Leading thumbnail or semantic file category icon.
			ui.Show(func() bool { return !hideLeading.Get() }, func() {
				hasPreview := ui.NewMemo(func() bool { return rowMemo.Get().preview != nil })
				ui.Show(hasPreview, func() {
					thumbBox := ui.Box().BaseStyle(rowThumbBoxBase).Style(
						s.Radius(func() float32 { return v.tokReader.Get().Radius.Card }),
						s.Background(func() s.Color { return v.tokReader.Get().Surface.Inset }),
					)
					thumbBox.Children(func() {
						ui.Image(func() ui.ImageSource { return rowMemo.Get().preview }).
							Fit(ui.Cover).
							Style(s.Size(40, 40)).
							AccessHidden(true)
					})
					tbInit := false
					readers.WatchSnapshot(func() thumbBorderKey {
						return thumbBorderKey{tok: v.tokReader.Get()}
					}, func(_, _ thumbBorderKey) {
						if !tbInit {
							tbInit = true
							return
						}
						thumbBox.Repaint()
					})
					thumbBox.DrawOver(func(pt *ui.Painter, r ui.Rect) {
						tok := paintutil.PaintTokens(v.tokReader.Peek(), pt.Theme())
						borderCol := paintutil.Color(pt.Theme(), tok.Border.Hairline)
						thumbRad := theme.NestedRadius(tok.Radius.Card, 0.5)
						pt.Border(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, borderCol, 1, thumbRad)
					})
				}, func() {
					ui.Box().BaseStyle(rowIconBoxBase).Children(func() {
						ui.Icon(func() *ui.SVG { return categoryIcon(rowMemo.Get().category) }).Style(
							s.Size(20, 20),
							s.TextColor(func() s.Color { return v.tokReader.Get().Text.Secondary }),
						).AccessHidden(true)
					})
				})
			})

			// File name, size, upload status, and pure-paint progress bar.
			ui.Column().BaseStyle(rowCopyBase).Children(func() {
				nameRead := func() string { return rowMemo.Get().name }
				ui.Text(nameRead).Style(
					rowNameBase,
					s.FontSize(func() float32 { return v.tokReader.Get().Typography.Body }),
					s.TextColor(func() s.Color { return v.tokReader.Get().Text.Primary }),
				).Tooltip(nameRead)

				ui.Row().BaseStyle(rowMetaBase).Children(func() {
					ui.Text(func() string { return FormatFileSize(rowMemo.Get().size) }).Style(
						rowSizeBase,
						s.FontSize(func() float32 { return v.tokReader.Get().Typography.Caption }),
						s.TextColor(func() s.Color { return v.tokReader.Get().Text.Muted }),
					)

					ui.Show(func() bool { return displayPhase.Get() != dropzonecore.StatusNone }, func() {
						ui.Text("\u00b7").Style(
							rowDotBase,
							s.FontSize(func() float32 { return v.tokReader.Get().Typography.Caption }),
							s.TextColor(func() s.Color { return v.tokReader.Get().Text.Muted }),
						).AccessHidden(true)

						ui.Show(func() bool { return displayPhase.Get() == dropzonecore.StatusUploading }, func() {
							ui.Text(func() string {
								pctInt := int(math.Round(float64(dropzonecore.ClampPercent(progressAnim.Get()))))
								return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneUploading", map[string]any{"percent": pctInt})
							}).Style(
								rowUploadingBase,
								s.FontSize(func() float32 { return v.tokReader.Get().Typography.Caption }),
								s.TextColor(func() s.Color { return v.tokReader.Get().Text.Muted }),
							)
						})

						ui.Show(func() bool { return displayPhase.Get() == dropzonecore.StatusUploaded }, func() {
							ui.Row().BaseStyle(rowUploadedBase).Children(func() {
								ui.Icon(icons.CircleCheck()).Style(
									s.Size(14, 14),
									s.NoShrink(true),
									s.TextColor(func() s.Color { return v.tokReader.Get().Status.Success.Mark }),
								).AccessHidden(true)
								ui.Text(func() string {
									return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneUploaded", nil)
								}).Style(
									rowCaptionEllipsisBase,
									s.FontSize(func() float32 { return v.tokReader.Get().Typography.Caption }),
									s.TextColor(func() s.Color { return v.tokReader.Get().Text.Secondary }),
								)
							})
						})

						ui.Show(func() bool { return displayPhase.Get() == dropzonecore.StatusFailed }, func() {
							reasonRead := ui.NewMemo(func() string {
								r := rowMemo.Get().errMsg
								if r == "" {
									return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneFailedDefault", nil)
								}
								return r
							})
							ui.Row().BaseStyle(rowFailedBase).Label(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneFailedPrefix", map[string]any{"reason": reasonRead.Get()})
							}).Children(func() {
								ui.Icon(icons.CircleAlert()).Style(
									s.Size(14, 14),
									s.NoShrink(true),
									s.TextColor(func() s.Color { return v.tokReader.Get().Status.Danger.Text }),
								).AccessHidden(true)
								ui.Text(reasonRead).Style(
									rowFailedReasonBase,
									s.FontSize(func() float32 { return v.tokReader.Get().Typography.Caption }),
									s.TextColor(func() s.Color { return v.tokReader.Get().Status.Danger.Text }),
								).Tooltip(reasonRead).AccessHidden(true)
							})
						})
					})
				})

				ui.Show(func() bool { return displayPhase.Get() == dropzonecore.StatusUploading }, func() {
					ui.Box().BaseStyle(rowProgressWrapBase).Children(func() {
						pctNow := func() float64 {
							return math.Round(float64(dropzonecore.ClampPercent(progressAnim.Get())))
						}
						track := ui.Row().BaseStyle(rowProgressTrackBase).
							Style(s.Background(func() s.Color { return v.tokReader.Get().Border.Control })).
							Role(ui.RoleProgress).
							Label(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneUploadingFile", map[string]any{"name": rowMemo.Get().name})
							}).
							Range(0, 100, pctNow).
							Value(func() string { return fmt.Sprintf("%d%%", int(pctNow())) })

						pInit := false
						readers.WatchSnapshot(func() progressPaintKey {
							return progressPaintKey{
								tok:    v.tokReader.Get(),
								accent: v.accentRead(),
								pct:    progressAnim.Get(),
								rtl:    v.rtlReader.Get(),
							}
						}, func(_, _ progressPaintKey) {
							if !pInit {
								pInit = true
								return
							}
							track.Repaint()
						})

						track.Draw(func(pt *ui.Painter, r ui.Rect) {
							pct := dropzonecore.ClampPercent(progressAnim.Peek())
							if pct <= 0 || r.W <= 0 || r.H <= 0 {
								return
							}
							tok := paintutil.PaintTokens(v.tokReader.Peek(), pt.Theme())
							fillCol := paintutil.Color(pt.Theme(), resolveAccentColor(ui.Untrack(v.accentRead), tok))
							fillW := r.W * (pct / 100)
							fillX := r.X
							if v.rtlReader.Peek() {
								fillX = r.X + r.W - fillW
							}
							pt.Fill(ui.Rect{X: fillX, Y: r.Y, W: fillW, H: r.H}, fillCol, r.H/2)
						})
					})
				})
			})

			// Row actions: optional Retry + Remove.
			ui.Row().BaseStyle(rowActionsBase).Children(func() {
				ui.Show(canRetry, func() {
					retryLabel := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRetry", nil)
					}
					retryAria := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRetryFile", map[string]any{"name": rowMemo.Get().name})
					}
					ui.Show(narrowRetry, func() {
						rb := button.Button(retryLabel, button.Options{
							Style: button.Style{
								Size:             button.Small,
								Pill:             true,
								IconOnly:         true,
								DisabledFunc:     v.ownDisabled.Get,
								ReduceMotionFunc: rowReduced.Get,
							},
							Icon: icons.RotateCw(),
						}).Style(s.Size(30, 30)).Label(retryAria)
						mount.BindGuardedClick(rb, nil, func() {
							v.retryItem(k.id)
						})
						v.retrySlots.Bind(k.id, rb)
					}, func() {
						rb := button.Button(retryLabel, button.Options{
							Style: button.Style{
								Size:             button.Small,
								Pill:             true,
								DisabledFunc:     v.ownDisabled.Get,
								ReduceMotionFunc: rowReduced.Get,
							},
							Icon: icons.RotateCw(),
						}).Style(s.Height(30)).Label(retryAria).Tooltip(retryLabel)
						mount.BindGuardedClick(rb, nil, func() {
							v.retryItem(k.id)
						})
						v.retrySlots.Bind(k.id, rb)
					})
				})

				removeTip := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRemove", nil)
				}
				xb := button.IconButton(removeTip, icons.X(), button.Style{
					Size:             button.Small,
					Variant:          button.Quiet,
					Pill:             true,
					DisabledFunc:     v.ownDisabled.Get,
					ReduceMotionFunc: rowReduced.Get,
				}).Style(s.Size(32, 32)).Label(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRemoveFile", map[string]any{"name": rowMemo.Get().name})
				})
				mount.BindGuardedClick(xb, nil, func() {
					v.removeItem(k.id)
				})
				v.removeSlots.Bind(k.id, xb)
			})
		})
	})
}
