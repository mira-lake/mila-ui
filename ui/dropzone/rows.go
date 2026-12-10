package dropzone

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rowHandles struct {
	retry        ui.Handle
	remove       ui.Handle
	hasRetry     bool
	entered      bool
	skippedShake uint64
	filled100    bool
	seenPhase    dropzonecore.Status
	attempt      uint64
}

func dzRowKey(ownerGen uint64, itemID string) string {
	return keyutil.SafeKey("dz-row-"+strconv.FormatUint(ownerGen, 10)+"-", itemID)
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

func (v *view) renderList(c *ui.Context, tok theme.Tokens) {
	s, local := v.state, v.local
	inside := v.inside
	padTop, padHoriz, padBot := float32(4), float32(0), float32(0)
	if inside {
		padTop, padHoriz, padBot = 0, 12, 12
	}
	list := ui.Column(c).FillWidth().MinWidth(0).
		Padding(padTop, padHoriz, padBot, padHoriz).
		Role(ui.RoleList).Label(i18n.Text(c, "dropzoneFilesList", nil))
	listW := list.Bounds().W
	if listW <= 0 {
		winW, _ := c.Size()
		listW = winW
	}
	narrowRetry := listW > 0 && listW <= 440
	hideLeading := listW > 0 && listW <= 300

	list.Children(func() {
		items := s.core.LiveItems()
		for i := range items {
			item := &items[i]
			itemID := item.ID
			rh := local.rows[itemID]
			if rh == nil {
				rh = &rowHandles{
					filled100: item.Status != dropzonecore.StatusUploading,
					seenPhase: item.Status,
				}
				local.rows[itemID] = rh
			}
			if rh.seenPhase != item.Status || rh.attempt != item.AttemptSeq {
				rh.seenPhase = item.Status
				rh.attempt = item.AttemptSeq
				if item.Status == dropzonecore.StatusUploading {
					rh.filled100 = false
				}
			}

			c.Key(dzRowKey(local.ownerGen, itemID))
			v.renderRow(c, item, rh, i, narrowRetry, hideLeading, tok)
		}
	})
}

func (v *view) renderRow(c *ui.Context, item *dropzonecore.Entry[*ui.Bitmap], rh *rowHandles, rowIdx int, narrowRetry, hideLeading bool, tok theme.Tokens) {
	o := &v.options
	inside, reduced, rtl := v.inside, v.reduced, v.rtl
	accent := v.accent
	itemID := item.ID
	itemName := item.Name
	failed := item.Status == dropzonecore.StatusFailed
	canRetry := failed && o.OnUpload != nil && item.Retryable
	rh.hasRetry = canRetry

	outer := ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).Role(ui.RoleListItem).Label(itemName)
	if item.Fresh && !reduced {
		target := float32(1)
		if !rh.entered {
			target = 0
			rh.entered = true
			c.After(0)
		}
		enterAmt := outer.AnimateTo("row-enter", target, smoothSpring)
		if enterAmt < 0.999 {
			outer.Opacity(uimath.Clamp[float32](enterAmt, 0, 1)).Translate(0, (1-enterAmt)*-12)
		} else if rh.entered {
			item.Fresh = false
		}
	} else {
		if reduced {
			outer.Jump("row-enter", 1)
		}
		item.Fresh = false
		rh.entered = true
	}

	rowFill := tok.Surface.Base
	if inside {
		rowFill = tok.Surface.Raised
	}
	rowEdge := tok.Border.Subtle
	if failed {
		rowEdge = tok.Status.Danger.Border
	}

	padStart := float32(9)
	if hideLeading {
		padStart = 14
	}

	outer.Children(func() {
		c.Key("card")
		card := ui.Row(c).FillWidth().MinWidth(0).MinHeight(58).
			Padding(8).PaddingStart(padStart).PaddingEnd(8).Gap(12).AlignItems(ui.Center).
			Radius(tok.Radius.Card).Background(rowFill).Border(1, rowEdge)

		applyRefusalNudge(card, item.ShakeSeq, &rh.skippedShake, reduced, rtl)

		card.Children(func() {
			if !hideLeading {
				c.Key("leading")
				if item.Preview != nil {
					thumbBox := ui.Box(c).Size(40, 40).Shrink(0).Radius(tok.Radius.Card).Clip().Background(tok.Surface.Inset)
					thumbBox.Children(func() {
						ui.Image(c, item.Preview).Size(40, 40).Fit(ui.Cover).AccessHidden(true)
					})
					thumbBorder, thumbRadius := tok.Border.Hairline, theme.NestedRadius(tok.Radius.Card, 0.5)
					thumbBox.DrawOver(func(pt *ui.Painter, r ui.Rect) {
						pt.Stroke(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, thumbBorder, thumbRadius, 1)
					})
				} else {
					ui.Box(c).Size(40, 40).Shrink(0).Center().Children(func() {
						ui.Icon(c, categoryIcon(FileCategory(item.Category))).Size(20, 20).TextColor(tok.Text.Secondary).AccessHidden(true)
					})
				}
			}

			// Upload retries get a fresh motion channel without remounting
			// the row or its focusable actions.
			fileCopy := ui.Column(c.Key("dz-copy-" + strconv.FormatUint(item.AttemptSeq, 10))).Grow(1).MinWidth(0).Gap(2)
			phase := item.Status
			shownPct := dropzonecore.ClampPercent(item.Progress)
			if phase == dropzonecore.StatusUploading {
				shownPct = dropzoneMotion(fileCopy, "progress", shownPct, smoothSpring, reduced)
			}
			if phase == dropzonecore.StatusUploaded && !rh.filled100 {
				shownPct = dropzoneMotion(fileCopy, "progress", 100, smoothSpring, reduced)
				rh.filled100 = shownPct >= 99.5
				if !rh.filled100 {
					phase = dropzonecore.StatusUploading
				}
			}

			fileCopy.Children(func() {
				ui.Text(c, itemName).FontSize(tok.Typography.Body).FontWeight(500).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("\u2026").Tooltip(itemName)

				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, FormatFileSize(item.Size)).FontSize(tok.Typography.Caption).
						FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0).SingleLine()

					if phase != dropzonecore.StatusNone {
						ui.Text(c, "\u00b7").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
						switch phase {
						case dropzonecore.StatusUploading:
							pctInt := int(math.Round(float64(dropzonecore.ClampPercent(shownPct))))
							ui.Text(c, i18n.Text(c, "dropzoneUploading", map[string]any{"percent": pctInt})).
								FontSize(tok.Typography.Caption).FontFeatures("tnum").
								TextColor(tok.Text.Muted).SingleLine().Ellipsis("\u2026")
						case dropzonecore.StatusUploaded:
							ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
								ui.Icon(c, icons.CircleCheck()).Size(14, 14).TextColor(tok.Status.Success.Mark).Shrink(0).AccessHidden(true)
								ui.Text(c, i18n.Text(c, "dropzoneUploaded", nil)).
									FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).SingleLine().Ellipsis("\u2026")
							})
						case dropzonecore.StatusFailed:
							reason := item.Error
							if reason == "" {
								reason = i18n.Text(c, "dropzoneFailedDefault", nil)
							}
							failedText := i18n.Text(c, "dropzoneFailedPrefix", map[string]any{"reason": reason})
							// Show the concise error reason beside the alert icon visually,
							// while exposing the full "Failed: <reason>" phrase to assistive technology.
							ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(5).Label(failedText).Children(func() {
								ui.Icon(c, icons.CircleAlert()).Size(14, 14).TextColor(tok.Status.Danger.Text).Shrink(0).AccessHidden(true)
								ui.Text(c, reason).Grow(1).MinWidth(0).
									FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).
									SingleLine().Ellipsis("\u2026").Tooltip(reason).AccessHidden(true)
							})
						}
					}
				})

				if phase == dropzonecore.StatusUploading {
					pctInt := int(math.Round(float64(dropzonecore.ClampPercent(shownPct))))
					barLabel := i18n.Text(c, "dropzoneUploadingFile", map[string]any{"name": itemName})
					c.Key("progress-bar")
					ui.Box(c).FillWidth().Padding(5, 0, 2, 0).Children(func() {
						ui.Row(c).FillWidth().Height(4).Radius(theme.RadiusPill).Clip().
							Background(tok.Border.Control).
							Role(ui.RoleProgress).Label(barLabel).
							Range(0, 100, float64(pctInt)).Value(fmt.Sprintf("%d%%", pctInt)).
							Children(func() {
								if shownPct > 0 {
									ui.Box(c).WidthPercent(dropzonecore.ClampPercent(shownPct)).Height(4).Radius(theme.RadiusPill).Background(accent)
								}
							})
					})
				}
			})

			c.Key("actions")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				if canRetry {
					retryLabel := i18n.Text(c, "dropzoneRetry", nil)
					retryAria := i18n.Text(c, "dropzoneRetryFile", map[string]any{"name": itemName})
					c.Key("retry")
					rb := button.Button(c, retryLabel, button.Options{
						Style: button.Style{
							Size: button.Small, Pill: true, IconOnly: narrowRetry,
							Disabled: o.Disabled, ReduceMotion: v.reduced,
						},
						Icon: icons.RotateCw(),
					}).Height(30).Label(retryAria).Cursor(ui.CursorPointer)
					if narrowRetry {
						rb.Width(30)
					} else {
						rb.Tooltip(retryLabel)
					}
					if rh.retry == (ui.Handle{}) {
						rh.retry = handlepool.For(c).Take()
					}
					rb.Bind(&rh.retry)
					if v.available && rb.Clicked() {
						v.queue(viewAction{kind: retryFile, itemID: itemID})
					}
				}

				removeTip := i18n.Text(c, "dropzoneRemove", nil)
				removeAria := i18n.Text(c, "dropzoneRemoveFile", map[string]any{"name": itemName})
				c.Key("remove")
				xb := button.IconButton(c, removeTip, icons.X(), button.Style{
					Size: button.Small, Variant: button.Quiet, Pill: true,
					Disabled: o.Disabled, ReduceMotion: v.reduced,
				}).Size(32, 32).Label(removeAria).Cursor(ui.CursorPointer)
				if rh.remove == (ui.Handle{}) {
					rh.remove = handlepool.For(c).Take()
				}
				xb.Bind(&rh.remove)
				if v.available && xb.Clicked() {
					v.queue(viewAction{kind: removeFile, itemID: itemID})
				}
			})
		})
		if v.available {
			v.rowShortcut(c, card, rowIdx, rh)
		}
	})
}

func (v *view) rowShortcut(c *ui.Context, card ui.Element, idx int, rh *rowHandles) {
	items := v.state.core.LiveItems()
	switch {
	case card.Shortcut(0, ui.KeyDelete), card.Shortcut(0, ui.KeyBackspace):
		v.queue(viewAction{kind: removeFile, itemID: items[idx].ID})
		return
	case card.Shortcut(0, ui.KeyUp) && idx > 0:
		idx--
	case card.Shortcut(0, ui.KeyDown) && idx+1 < len(items):
		idx++
	default:
		return
	}
	v.queue(viewAction{kind: focusRow, itemID: items[idx].ID, preferRetry: rh.retry.Focused(c)})
}
