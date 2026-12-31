package dropzone

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rowSnap struct {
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
}

type listSnap struct {
	keys  []string
	keyID map[string]string
	byID  map[string]int
}

var (
	listContainerBase      s.Attr
	rowOuterBase           s.Attr
	rowCardBase            s.Attr
	rowThumbBoxBase        s.Attr
	rowIconBoxBase         s.Attr
	rowCopyBase            s.Attr
	rowNameBase            s.Attr
	rowMetaBase            s.Attr
	rowSizeBase            s.Attr
	rowDotBase             s.Attr
	rowUploadingBase       s.Attr
	rowUploadedBase        s.Attr
	rowFailedBase          s.Attr
	rowCaptionEllipsisBase s.Attr
	rowFailedReasonBase    s.Attr
	rowProgressWrapBase    s.Attr
	rowProgressTrackBase   s.Attr
	rowActionsBase         s.Attr
)

func initRowStyles() {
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
	rowDotBase = s.Of(s.NoShrink(true))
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
}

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
	v.errorLocale = ui.NewMemo(func() string {
		v.state.observe()
		return v.state.rules.Locale
	})
	generation := ui.NewMemo(func() uint64 {
		v.state.observe()
		return v.state.core.Gen()
	})
	v.listSnapMemo = ui.NewMemoFunc(func() *listSnap {
		_ = generation.Get()
		items := v.state.core.LiveItems()
		if len(items) == 0 {
			return &listSnap{}
		}
		keys := make([]string, len(items))
		keyID := make(map[string]string, len(items))
		byID := make(map[string]int, len(items))
		for i := range items {
			it := &items[i]
			key := keyutil.HashKey("dropzone-row-", it.ID)
			keys[i] = key
			keyID[key] = it.ID
			byID[it.ID] = i
		}
		return &listSnap{keys: keys, keyID: keyID, byID: byID}
	}, nil)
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
		ui.For[string, string](func() []string { return v.listSnapMemo.Get().keys }, func(k string) string { return k }, func(key string) {
			id := v.listSnapMemo.Peek().keyID[key]
			v.mountRow(id, inside, narrowRetry, hideLeading)
		})
	})
}

type progressWatchKey struct {
	status       dropzonecore.Status
	progressBits uint32
	attemptSeq   uint64
	reduced      bool
}

type progressPaintKey struct {
	tokenStamp uint64
	pctBits    uint32
	rtl        bool
}

func (v *dropzoneView) mountRow(itemID string, inside bool, narrowRetry, hideLeading *ui.Memo[bool]) {
	st := v.state
	if st.rowSignals == nil {
		st.rowSignals = make(map[string]*ui.Signal[uint64])
	}
	changed := ui.NewSignal(st.rev).OwnedWrite()
	st.rowSignals[itemID] = changed
	ui.OnCleanup(func() {
		if st.rowSignals[itemID] == changed {
			delete(st.rowSignals, itemID)
		}
	})
	rowMemo := ui.NewMemo(func() rowSnap {
		_ = changed.Get()
		i, ok := v.listSnapMemo.Get().byID[itemID]
		if !ok {
			return rowSnap{}
		}
		it := &st.core.LiveItems()[i]
		if it.ErrorKey != "" {
			_ = v.errorLocale.Get()
		}
		return rowSnap{
			name:       it.Name,
			size:       it.Size,
			category:   FileCategory(it.Category),
			status:     it.Status,
			progress:   it.Progress,
			errMsg:     it.Error,
			retryable:  it.Retryable,
			preview:    entryPreview(it.Preview),
			attemptSeq: it.AttemptSeq,
			shakeSeq:   it.ShakeSeq,
		}
	})
	initRow := rowMemo.Peek()
	entry := &st.core.LiveItems()[v.listSnapMemo.Peek().byID[itemID]]
	fresh := entry.Fresh
	entry.Fresh = false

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
	pendingEnter := fresh && !v.effReduced.Peek()
	pendingInitialShake := fresh && initRow.shakeSeq > 0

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

	// Progress smoothing & retry reset without remounting the row or losing focus,
	// gated by per-row visibility so offscreen progress updates jump silently.
	initPct := kernelbase.Clamp32(initRow.progress, 0, 100)
	progressAnim := ui.NewAnimated(initPct, smoothSpring)
	filled100 := ui.NewSignal(initRow.status != dropzonecore.StatusUploading).OwnedWrite()
	lastAttempt := initRow.attemptSeq
	progressInit := false

	var next, prev progressWatchKey
	readers.Watch(func() bool {
		r := rowMemo.Get()
		red := rowReduced.Get()
		next = progressWatchKey{
			status:       r.status,
			progressBits: math.Float32bits(r.progress),
			attemptSeq:   r.attemptSeq,
			reduced:      red,
		}
		return next == prev
	}, func() {
		prev = next
		pct := kernelbase.Clamp32(math.Float32frombits(next.progressBits), 0, 100)
		if !progressInit {
			progressInit = true
			lastAttempt = next.attemptSeq
			filled100.Set(next.status != dropzonecore.StatusUploading)
			progressAnim.Jump(pct)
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
			if next.reduced {
				progressAnim.Jump(pct)
			} else {
				progressAnim.Animate(pct, smoothSpring)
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
			progressAnim.Jump(pct)
		}
	})

	ui.Watch(func() bool {
		return rowMemo.Get().status == dropzonecore.StatusUploaded && progressAnim.Get() >= 99.5
	}, func(done, _ bool) {
		if done {
			filled100.Set(true)
		}
	})
	percent := ui.NewMemo(func() int { return int(math.Round(float64(kernelbase.Clamp32(progressAnim.Get(), 0, 100)))) })

	displayPhase := func() dropzonecore.Status {
		r := rowMemo.Get()
		f := filled100.Get()
		if r.status == dropzonecore.StatusUploaded && !f {
			return dropzonecore.StatusUploading
		}
		return r.status
	}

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
			return v.handleRowKey(itemID, ev)
		})

		card.Children(func() {
			// Leading thumbnail or semantic file category icon.
			ui.Show(func() bool { return !hideLeading.Get() }, func() {
				ui.Show(func() bool { return rowMemo.Get().preview != nil }, func() {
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
					readers.WatchUint64(func() uint64 {
						return paintutil.TokenStamp(v.tokReader.Get())
					}, func(_, _ uint64) {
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
							paintutil.SecondaryText(v.tokReader),
						).AccessHidden(true)
					})
				})
			})

			// File name, size, upload status, and pure-paint progress bar.
			ui.Column().BaseStyle(rowCopyBase).Children(func() {
				nameRead := func() string { return rowMemo.Get().name }
				ui.Text(nameRead).Style(
					rowNameBase,
					paintutil.BodySize(v.tokReader),
					paintutil.PrimaryText(v.tokReader),
				).Tooltip(nameRead)

				ui.Row().BaseStyle(rowMetaBase).Children(func() {
					ui.Text(func() string { return FormatFileSize(rowMemo.Get().size) }).Style(
						rowSizeBase,
						paintutil.Caption(v.tokReader),
					)

					ui.Show(func() bool { return displayPhase() != dropzonecore.StatusNone }, func() {
						ui.Text("\u00b7").Style(
							rowDotBase,
							paintutil.Caption(v.tokReader),
						).AccessHidden(true)

						ui.Show(func() bool { return displayPhase() == dropzonecore.StatusUploading }, func() {
							ui.Text(func() string {
								pctInt := percent.Get()
								return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneUploading", map[string]any{"percent": pctInt})
							}).Style(
								rowUploadingBase,
								paintutil.Caption(v.tokReader),
							)
						})

						ui.Show(func() bool { return displayPhase() == dropzonecore.StatusUploaded }, func() {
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
									paintutil.CaptionSize(v.tokReader),
									paintutil.SecondaryText(v.tokReader),
								)
							})
						})

						ui.Show(func() bool { return displayPhase() == dropzonecore.StatusFailed }, func() {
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
									paintutil.DangerText(v.tokReader),
								).AccessHidden(true)
								ui.Text(reasonRead).Style(
									rowFailedReasonBase,
									paintutil.DangerCaption(v.tokReader),
								).Tooltip(reasonRead).AccessHidden(true)
							})
						})
					})
				})

				ui.Show(func() bool { return displayPhase() == dropzonecore.StatusUploading }, func() {
					ui.Box().BaseStyle(rowProgressWrapBase).Children(func() {
						pctNow := func() float64 {
							return float64(percent.Get())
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
						var draw, prevDraw progressPaintKey
						readers.Watch(func() bool {
							draw = progressPaintKey{
								tokenStamp: paintutil.TokenStamp(v.tokReader.Get()),
								pctBits:    math.Float32bits(progressAnim.Get()),
								rtl:        v.rtlReader.Get(),
							}
							return draw == prevDraw
						}, func() {
							prevDraw = draw
							if !pInit {
								pInit = true
								return
							}
							track.Repaint()
						})

						track.Draw(func(pt *ui.Painter, r ui.Rect) {
							pct := kernelbase.Clamp32(progressAnim.Peek(), 0, 100)
							if pct <= 0 || r.W <= 0 || r.H <= 0 {
								return
							}
							tok := paintutil.PaintTokens(v.tokReader.Peek(), pt.Theme())
							fillCol := paintutil.Color(pt.Theme(), resolveAccentColor(v.options.Accent, tok))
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
			bindRowAction := func(btn ui.Element, retry bool) {
				clearFocus := func() {
					if st.focusedAction == btn {
						st.focusedAction = ui.Element{}
						st.focusedID = ""
					}
				}
				ui.OnCleanup(clearFocus)
				btn.OnFocus(func(focused bool) {
					if !focused {
						clearFocus()
						return
					}
					// A newly focused action supersedes any pending neighbor request.
					st.core.TakePendingFocus()
					v.pending.wantFocus = false
					st.focusedAction = btn
					st.focusedID = itemID
					st.focusedRetry = retry
				})

				blocked := mount.GuardTargetRelease(btn, func() func() bool {
					if v.state == nil {
						return readers.False
					}
					pressEpoch := v.state.core.Epoch()
					pressSeq := v.unavailableSeq
					return func() bool {
						return v.state != nil && v.state.core.Epoch() == pressEpoch && v.unavailableSeq == pressSeq
					}
				})
				activate := v.rowClicks.Guard(btn, rowAction{itemID, retry}, func() bool {
					return v.activateRow(itemID, retry)
				})
				btn.OnClick(func() {
					if !blocked() {
						activate()
					}
				})
			}

			ui.Row().BaseStyle(rowActionsBase).Children(func() {
				ui.Show(func() bool {
					r := rowMemo.Get()
					return r.status == dropzonecore.StatusFailed && v.options.OnUpload != nil && r.retryable
				}, func() {
					retryLabel := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRetry", nil)
					}
					retryAria := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRetryFile", map[string]any{"name": rowMemo.Get().name})
					}
					rb := button.Button(retryLabel, button.Options{
						Style: button.Style{Size: button.Small, Pill: true},
						Content: func() {
							size := button.Small.IconSize()
							ui.Icon(icons.RotateCw()).Style(s.Size(s.Px(size), s.Px(size)), s.NoShrink(true)).AccessHidden(true)
							ui.Text(retryLabel).Hidden(narrowRetry).Style(s.SingleLine(true), s.MinWidth(0))
						},
					}).Style(s.Height(30), s.When(narrowRetry, s.Width(30), s.Padding(0), s.Gap(0))).Label(retryAria).Tooltip(retryLabel)
					bindRowAction(rb, true)
					v.retrySlots.Bind(itemID, rb)
				})

				removeTip := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRemove", nil)
				}
				xb := button.IconButton(removeTip, icons.X(), button.Style{
					Size:    button.Small,
					Variant: button.Quiet,
					Pill:    true,
				}).Style(s.Size(32, 32)).Label(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzoneRemoveFile", map[string]any{"name": rowMemo.Get().name})
				})
				bindRowAction(xb, false)
				v.removeSlots.Bind(itemID, xb)
			})
		})
	})
}
