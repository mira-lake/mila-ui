package dropzone

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PickerRequest describes a native file-selection dialog request initiated from the drop target.
type PickerRequest struct {
	// Title is the suggested dialog title.
	Title string
	// Accept is the raw accept string configured on the dropzone.
	Accept string
	// Filter holds parsed extensions and MIME patterns from Accept.
	Filter FilterSpec
	// Multiple reports whether selecting multiple files is allowed.
	Multiple bool
}

// PickerFunc opens a platform file picker for req.
// Selected local file paths should be prepared via PreparePaths off the UI thread
// (or delivered via State.AddPaths on the UI thread).
type PickerFunc func(req PickerRequest)

// Options configures the visual presentation, constraints, and host hooks of a FileDropzone.
type Options struct {
	// Label overrides the primary prompt heading.
	Label string
	// Description overrides the secondary prompt guidance line.
	Description string
	// Note overrides the tertiary constraints caption shown when expanded.
	Note string
	// DropLabel overrides the primary prompt heading while a file hovers over the target.
	DropLabel string
	// Accept restricts accepted extensions and media types (for example, ".pdf,image/*").
	Accept string
	// SingleFile restricts selection to one file and replaces any prior file on a new selection.
	SingleFile bool
	// MaxFiles caps the maximum number of files in multi-file mode; zero defaults to 5.
	MaxFiles int
	// MaxSize caps individual file size in bytes; files above this limit appear as StatusFailed.
	MaxSize int64
	// ListPlacement places selected rows below or inside the drop target border.
	ListPlacement ListPlacement
	// CompactAt folds the prompt into a slim horizontal strip once at least CompactAt files are present (when > 0).
	CompactAt int
	// Accent overrides the active drag/progress emphasis color; zero uses the window action tokens.
	Accent ui.Color
	// Disabled blocks click, drag-drop, paste, retry, and remove interactions.
	Disabled bool
	// ReduceMotion disables spring travel, shake cues, and progress smoothing in addition to system preferences.
	ReduceMotion bool
	// OnPickFiles opens a native file dialog when the user activates the prompt button.
	// When nil, activating the prompt surfaces PickerUnavailableMessage instead of faking selection.
	OnPickFiles PickerFunc
	// PickerUnavailableMessage overrides the boundary message shown when OnPickFiles is nil.
	PickerUnavailableMessage string
	// OnUpload starts host-owned upload execution for newly added or retried files.
	// When nil, added files remain plain local selections (StatusNone).
	OnUpload UploadHandler
	// OnChange runs when the selection list changes or an upload attempt starts, completes, or fails.
	// Intermediate SetProgress ticks do not re-clone the items slice.
	OnChange func([]Item)
	// OnRemove runs when an item is explicitly removed from the current selection.
	OnRemove func(Item)
}

type rowHandles struct {
	retry        ui.Handle
	remove       ui.Handle
	hasRetry     bool
	entered      bool
	skippedShake uint64
	filled100    bool
	seenPhase    Status
	attempt      uint64
}

type fileRowKey struct {
	owner *State
	id    string
}

type fileCopyKey struct{ attempt uint64 }

type viewLocal struct {
	pool            *handlepool.Pool
	owner           *State
	fallback        *State
	trigger         ui.Handle
	rows            map[string]*rowHandles
	itemsGen        uint64
	dashPath        ui.Path
	hovered         bool
	focusInside     bool
	pointerNorm     [2]float32
	seenAnnounceSeq uint64
	skippedShake    uint64
}

// Close returns view and row handles when the dropzone unmounts.
func (l *viewLocal) Close() error {
	l.resetRows()
	l.pool.Put(l.trigger)
	if l.fallback != nil {
		l.fallback.Close()
	}
	return nil
}

func (l *viewLocal) resetRows() {
	for _, row := range l.rows {
		l.pool.Put(row.retry)
		l.pool.Put(row.remove)
	}
	clear(l.rows)
}

func (l *viewLocal) syncRows(s *State) {
	if l.owner != s {
		l.resetRows()
		l.owner = s
		l.seenAnnounceSeq = 0
		l.skippedShake = 0
	}
	if l.itemsGen == s.itemsGen {
		return
	}
	l.itemsGen = s.itemsGen
	if len(l.rows) == 0 {
		return
	}
	active := make(map[string]struct{}, len(s.items))
	for _, item := range s.items {
		active[item.ID] = struct{}{}
	}
	for id, row := range l.rows {
		if _, ok := active[id]; !ok {
			l.pool.Put(row.retry)
			l.pool.Put(row.remove)
			delete(l.rows, id)
		}
	}
}

const (
	dashPeriodDIP = 7.0
	circleKappa   = 0.55228475
)

var (
	smoothSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.04},
	}
	snappySpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: 0.08},
	}
	shakeKeyframes = []ui.Keyframe{
		{At: 0, Value: 0},
		{At: 60 * time.Millisecond, Value: -7, Ease: ui.EaseOut},
		{At: 125 * time.Millisecond, Value: 6, Ease: ui.EaseInOut},
		{At: 190 * time.Millisecond, Value: -4, Ease: ui.EaseInOut},
		{At: 255 * time.Millisecond, Value: 3, Ease: ui.EaseInOut},
		{At: 330 * time.Millisecond, Value: -1.5, Ease: ui.EaseInOut},
		{At: 420 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
	}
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

// View renders a FileDropzone bound to s with options o.
// Set c.Key before calling when multiple dropzones can appear under the same parent.
// If s is nil, the view owns its state for the lifetime of the mounted element.
func View(c *ui.Context, s *State, o Options) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleGroup)
	local := ui.Local(root, "dropzone-local", func() viewLocal {
		p := handlepool.For(c)
		return viewLocal{
			pool:        p,
			trigger:     p.Take(),
			rows:        make(map[string]*rowHandles),
			pointerNorm: [2]float32{0.5, 0.35},
		}
	})
	if s == nil {
		if local.fallback == nil {
			local.fallback = NewState()
		}
		s = local.fallback
	} else if local.fallback != nil {
		local.fallback.Close()
		local.fallback = nil
	}
	s.Sync(c, o)
	o.Disabled = o.Disabled || s.closed

	tok := theme.TokensFor(c.Theme())
	accent := o.Accent
	if accent.A == 0 {
		accent = tok.Action.Primary
		if tok.Mode != theme.AppearanceLight {
			accent = tok.Action.InlineText
		}
	}
	rtl := c.Direction() == ui.RightToLeft

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "dropzoneLabel", nil)
	}
	desc := o.Description
	if desc == "" {
		desc = i18n.Text(c, "dropzoneDescription", nil)
	}
	dropCopy := o.DropLabel
	if dropCopy == "" {
		switch {
		case o.OnUpload != nil:
			dropCopy = i18n.Text(c, "dropzoneDropUpload", nil)
		case o.SingleFile:
			dropCopy = i18n.Text(c, "dropzoneDropSingle", nil)
		default:
			dropCopy = i18n.Text(c, "dropzoneDropMultiple", nil)
		}
	}
	maxFiles := s.effectiveMaxFiles()
	noteCopy := o.Note
	if noteCopy == "" {
		switch {
		case o.Accept != "":
			noteCopy = i18n.Text(c, "dropzoneAccepted", map[string]any{"accept": o.Accept})
		case maxFiles == 1:
			noteCopy = i18n.Text(c, "dropzoneUpToSingle", nil)
		default:
			noteCopy = i18n.Text(c, "dropzoneUpToCount", map[string]any{"count": maxFiles})
		}
	}

	root.Label(label).Disabled(o.Disabled).DimDisabled(false)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || root.IsDisabled() || c.WindowHidden() ||
		!root.InView()

	wasFocusInside := local.focusInside || root.FocusWithin()
	wasHovered := local.hovered

	// Paste works while hovered or focused inside the dropzone, and never intercepts
	// editable text fields (c.FocusTakesText()).
	if !o.Disabled && (wasHovered || wasFocusInside) && !c.FocusTakesText() {
		tryClipboardPaste(c, s)
	}

	inside := o.ListPlacement == ListInside
	compact := o.CompactAt > 0 && len(s.items) >= o.CompactAt
	rowsInside := inside && len(s.items) > 0

	local.syncRows(s)

	var zoneHoveredNow bool

	root.Children(func() {
		c.Key("zone")
		zone := ui.Column(c).FillWidth().MinWidth(0)

		dragging := !o.Disabled && zone.FileDragOver()
		zoneHoveredNow = zone.Hovered()

		if !o.Disabled {
			if dropped := zone.DroppedFiles(); len(dropped) > 0 {
				s.EnqueuePaths(c.Services(), dropped)
			}
		}

		targetRadius := float32(18)
		if compact {
			targetRadius = theme.RadiusPanel
		}
		zoneRadius := dropzoneMotion(zone, "zone-radius", targetRadius, smoothSpring, reduced)
		zone.Radius(zoneRadius)

		if reduced {
			local.skippedShake = s.shakeSeq
		} else if s.shakeSeq != local.skippedShake && s.shakeSeq > 0 {
			dx := zone.Keyframes("zone-shake", shakeKeyframes, ui.KeyframeOptions{Run: s.shakeSeq})
			if rtl {
				dx = -dx
			}
			if dx != 0 {
				zone.Translate(dx, 0)
			}
		}

		if px, py, ok := zone.PointerPosition(); ok {
			zb := zone.Bounds()
			if zb.W > 0 && zb.H > 0 {
				local.pointerNorm = [2]float32{
					clamp01(px / zb.W),
					clamp01(py / zb.H),
				}
			}
		}

		dragGlowTarget := float32(0)
		if dragging {
			dragGlowTarget = 1
		}
		dragGlow := dropzoneMotion(zone, "drag-glow", dragGlowTarget, smoothSpring, reduced)
		glowX := dropzoneMotion(zone, "glow-x", local.pointerNorm[0], smoothSpring, reduced)
		glowY := dropzoneMotion(zone, "glow-y", local.pointerNorm[1], smoothSpring, reduced)

		var promptHover bool
		zone.Children(func() {
			c.Key("trigger")
			padTopTarget := float32(26)
			padBotTarget := float32(34)
			if rowsInside {
				padBotTarget = 24
			}
			if compact {
				padTopTarget = 16
				padBotTarget = 16
				if rowsInside {
					padBotTarget = 10
				}
			}

			btn := ui.ButtonBase(c).Column().FillWidth().MinWidth(0).
				AlignItems(ui.Center).Justify(ui.Center).
				Radius(zoneRadius).Background(ui.Transparent).
				Cursor(ui.CursorPointer).Disabled(o.Disabled).DimDisabled(false)
			tok.ConfigureFocusRing(btn, false)
			if dragging {
				btn.Cursor(ui.CursorCopy)
			}
			btn.Bind(&local.trigger)

			padTop := dropzoneMotion(btn, "pad-top", padTopTarget, smoothSpring, reduced)
			padBot := dropzoneMotion(btn, "pad-bot", padBotTarget, smoothSpring, reduced)
			btn.Padding(padTop, 20, padBot, 20)

			promptHover = !o.Disabled && btn.Hovered()
			heading := label
			if dragging {
				heading = dropCopy
			}
			btn.Label(heading)

			btn.OnClick(func() {
				if s.closed {
					return
				}
				if o.OnPickFiles != nil {
					o.OnPickFiles(PickerRequest{
						Title:    label,
						Accept:   o.Accept,
						Filter:   ParseAccept(o.Accept),
						Multiple: !o.SingleFile,
					})
					return
				}
				msg := o.PickerUnavailableMessage
				if msg == "" {
					msg = i18n.Text(c, "dropzonePickerUnavailable", nil)
				}
				s.SetError(msg)
			})

			var descElem, noteElem ui.Element
			btn.Children(func() {
				showIllustration := !compact || dragging
				renderPromptIllustration(c, showIllustration, promptHover, dragging, reduced, rtl, &tok, accent)

				headingInk, descriptionInk, noteInk := tok.Text.Primary, tok.Text.Secondary, tok.Text.Muted
				if btn.IsDisabled() {
					headingInk, descriptionInk, noteInk = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Text
				}
				c.Key("heading")
				ui.Text(c, heading).FontSize(theme.FontBody).FontWeight(500).
					TextColor(headingInk).TextAlign(ui.Center).
					MaxWidthPercent(100).SingleLine().Ellipsis("\u2026")

				c.Key("description")
				ui.Column(c).Padding(6, 0, 0, 0).AlignItems(ui.Center).MaxWidthPercent(100).Children(func() {
					descElem = ui.Text(c, desc).FontSize(theme.FontBody).LineHeight(1.45).
						TextColor(descriptionInk).TextAlign(ui.Center)
				})

				noteOpenTarget := float32(1)
				if compact {
					noteOpenTarget = 0
				}
				c.Key("note-slot")
				noteSlot := ui.Column(c).AlignItems(ui.Center).MaxWidthPercent(100).Clip()
				noteOpen := dropzoneMotion(noteSlot, "note-open", noteOpenTarget, smoothSpring, reduced)
				if noteOpen > 0.01 {
					noteSlot.Height(22 * noteOpen).Opacity(clamp01(noteOpen * 1.25)).AccessHidden(compact)
					noteSlot.Children(func() {
						ui.Box(c).Height(6)
						noteElem = ui.Text(c, noteCopy).FontSize(theme.FontCaption).LineHeight(1.35).
							TextColor(noteInk).TextAlign(ui.Center).SingleLine().Ellipsis("\u2026")
					})
				}
			})
			if descElem != (ui.Element{}) {
				btn.DescribedBy(descElem)
			}
			if !compact && noteElem != (ui.Element{}) {
				btn.DescribedBy(noteElem)
			}

			if inside && len(s.items) > 0 {
				c.Key("list-inside")
				renderFileList(c, s, o, local, true, reduced, rtl, &tok, accent)
			}
		})

		surfaceFill, edgeColor := tok.Surface.Base, tok.Border.Control
		if promptHover {
			surfaceFill, edgeColor = tok.Action.SecondaryHover, tok.Border.Strong
		}
		if dragging {
			surfaceFill = tok.Selection.Surface
		}
		if o.Disabled {
			surfaceFill, edgeColor = tok.Disabled.Surface, tok.Disabled.Border
		}
		zone.Background(surfaceFill)
		solidEdgeColor := accent

		zone.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			if r.W <= 2 || r.H <= 2 {
				return
			}
			rad := min(zoneRadius, min(r.W, r.H)/2)
			if dragGlow > 0.01 {
				washAlpha := float32(0.085) * dragGlow
				if tok.Mode == theme.AppearanceLight {
					washAlpha = float32(0.065) * dragGlow
				}
				pt.FillRadialGradient(r, ui.RadialGradient{
					Center: ui.Point{X: glowX, Y: glowY},
					Radius: 260,
					Oklab:  true,
					Stops: []ui.GradientStop{
						{Color: accent.Alpha(washAlpha), At: 0},
						{Color: ui.Transparent, At: 0.72},
					},
				}, rad)
			}
			inset := ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}
			strokeRad := max(0, min(rad-0.5, min(inset.W, inset.H)/2))
			if dragging || dragGlow >= 0.99 {
				pt.Stroke(inset, solidEdgeColor, strokeRad, 1.2)
				return
			}
			strokeCol := edgeColor
			if dragGlow > 0.01 {
				strokeCol = edgeColor.Mix(solidEdgeColor, dragGlow)
			}
			strokePerimeterDashed(pt, &local.dashPath, inset, strokeRad, dragGlow, strokeCol)
		})

		if errMsg := s.Error(); errMsg != "" && !s.closed {
			c.Key("error-row")
			ui.Row(c).FillWidth().MinWidth(0).Padding(10, 2, 0, 2).Gap(6).
				AlignItems(ui.Start).Role(ui.RoleAlert).Children(func() {
				ui.Box(c).Padding(2, 0, 0, 0).Shrink(0).Children(func() {
					ui.Icon(c, icons.CircleAlert()).Size(14, 14).TextColor(tok.Status.Danger.Text).AccessHidden(true)
				})
				ui.Text(c, errMsg).Grow(1).MinWidth(0).
					FontSize(theme.FontBody).LineHeight(1.45).TextColor(tok.Status.Danger.Text)
			})
		}

		if !inside && len(s.items) > 0 {
			c.Key("list-below")
			renderFileList(c, s, o, local, false, reduced, rtl, &tok, accent)
		}

		if ann := s.Announcement(); ann != "" && !s.closed {
			c.Key("live-status")
			ui.Box(c).Size(1, 1).Clip().Opacity(0).Role(ui.RoleStatus).Label(ann)
		}
	})

	if !s.closed && s.announceSeq > local.seenAnnounceSeq {
		local.seenAnnounceSeq = s.announceSeq
		if ann := s.Announcement(); ann != "" {
			c.Announce(ann)
		}
	}

	local.hovered = zoneHoveredNow || root.Hovered()
	nowFocusInside := root.FocusWithin()

	// Restore keyboard focus deterministically after user-triggered Remove or Retry
	// when focus was already inside the dropzone.
	if s.pendingFocusID != "" || s.pendingFocusPrompt {
		targetID := s.pendingFocusID
		toPrompt := s.pendingFocusPrompt
		s.pendingFocusID = ""
		s.pendingFocusPrompt = false
		if !o.Disabled && (wasFocusInside || nowFocusInside) {
			if toPrompt {
				local.trigger.Focus(c)
			} else if rh, ok := local.rows[targetID]; ok {
				rh.remove.Focus(c)
			} else {
				local.trigger.Focus(c)
			}
			nowFocusInside = true
		}
	}
	local.focusInside = nowFocusInside

	return root
}

// strokePerimeterDashed fits uniform ~3.5px dashes around the exact measured rounded-rect
// perimeter so corners and seams never produce runt or double dashes, and smoothly closes
// the gaps into a solid line as dragGlow approaches 1.
func strokePerimeterDashed(pt *ui.Painter, path *ui.Path, r ui.Rect, rad, dragGlow float32, color ui.Color) {
	w, h := r.W, r.H
	rad = max(0, min(rad, min(w, h)/2))
	perim := float64(2*(w+h)-8*rad) + 2*math.Pi*float64(rad)
	if perim <= 0 {
		return
	}
	periods := math.Max(8, math.Round(perim/dashPeriodDIP))
	seg := float32(perim / (2.0 * periods))

	path.Reset().Cap(ui.ButtCap).Join(ui.RoundJoin)
	x, y := r.X, r.Y
	c := rad * circleKappa
	path.MoveTo(x+rad, y)
	path.LineTo(x+w-rad, y)
	if rad > 0 {
		path.CubeTo(x+w-rad+c, y, x+w, y+rad-c, x+w, y+rad)
	}
	path.LineTo(x+w, y+h-rad)
	if rad > 0 {
		path.CubeTo(x+w, y+h-rad+c, x+w-rad+c, y+h, x+w-rad, y+h)
	}
	path.LineTo(x+rad, y+h)
	if rad > 0 {
		path.CubeTo(x+rad-c, y+h, x, y+h-rad+c, x, y+h-rad)
	}
	path.LineTo(x, y+rad)
	if rad > 0 {
		path.CubeTo(x, y+rad-c, x+rad-c, y, x+rad, y)
	}
	path.Close()

	glow := clamp01(dragGlow)
	onLen := seg * (1 + glow)
	offLen := max(0.01, seg*(1-glow))
	offset := seg * 0.5 * glow
	path.Dash(offset, onLen, offLen)
	pt.StrokePath(path, 1+0.2*glow, color)
}

func renderPromptIllustration(
	c *ui.Context,
	visible, hovered, dragging, reduced, rtl bool,
	tok *theme.Tokens,
	accent ui.Color,
) {
	openTarget := float32(0)
	if visible {
		openTarget = 1
	}
	c.Key("illustration-slot")
	slot := ui.Column(c).AlignItems(ui.Center).Clip()
	open := dropzoneMotion(slot, "ill-open", openTarget, smoothSpring, reduced)
	if open <= 0.01 {
		return
	}
	slot.Height(68 * open).Opacity(clamp01(open * 1.2)).AccessHidden(true)
	slot.Children(func() {
		ui.Box(c).Height(10)
		stage := ui.Box(c).Size(76, 44)

		dirSign := float32(1)
		if rtl {
			dirSign = -1
		}

		backAngle, backX, backY := float32(-10), float32(-9), float32(2)
		sideAngle, sideX, sideY := float32(10), float32(9), float32(2)
		frontY, arrowLift := float32(0), float32(0)
		switch {
		case dragging:
			backAngle, backX, backY = -22, -20, -2
			sideAngle, sideX, sideY = 22, 20, -2
			frontY, arrowLift = -8, -3
		case hovered:
			backAngle, backX, backY = -15, -13, 2
			sideAngle, sideX, sideY = 15, 13, 2
			frontY = -2
		}

		sheetFill, sheetEdge, sheetInk := tok.Surface.Raised, tok.Border.Subtle, tok.Text.Muted
		if dragging {
			sheetEdge, sheetInk = accent, tok.Text.Secondary
		}

		stage.Children(func() {
			drawSheet := func(key string, targetRot, targetX, targetY float32, withArrow bool) {
				c.Key(key)
				card := ui.Box(c).Absolute().Left(20).Top(0).Size(36, 44).
					Radius(7).Background(sheetFill).Border(1, sheetEdge).
					TransformOrigin(0.5, 1.0)
				tok.Shadow.Subtle.Apply(card)
				rot := dropzoneMotion(card, "rot", targetRot, snappySpring, reduced)
				tx := dropzoneMotion(card, "tx", targetX, snappySpring, reduced)
				ty := dropzoneMotion(card, "ty", targetY, snappySpring, reduced)
				card.Translate(tx*dirSign, ty).Rotate(rot * dirSign)
				ruleColor := tok.Border.Control
				card.Draw(func(pt *ui.Painter, r ui.Rect) {
					if r.W < 24 || r.H < 20 {
						return
					}
					rx := r.X + 7
					if rtl {
						rx = r.X + r.W - 7 - 16
					}
					pt.Fill(ui.Rect{X: rx, Y: r.Y + 8, W: 16, H: 2}, ruleColor, 1)
					rx2 := r.X + 7
					if rtl {
						rx2 = r.X + r.W - 7 - 11
					}
					pt.Fill(ui.Rect{X: rx2, Y: r.Y + 13, W: 11, H: 2}, ruleColor, 1)
				})
				if withArrow {
					card.AlignItems(ui.Center).Justify(ui.End).Padding(0, 0, 6, 0).Children(func() {
						c.Key("arrow")
						arrowBox := ui.Box(c).Size(14, 14).Center()
						ay := dropzoneMotion(arrowBox, "ay", arrowLift, snappySpring, reduced)
						if ay != 0 {
							arrowBox.Translate(0, ay)
						}
						arrowColor := sheetInk
						if dragging {
							arrowColor = accent
						}
						arrowBox.Children(func() {
							ui.Icon(c, icons.ArrowUp()).Size(14, 14).TextColor(arrowColor).AccessHidden(true)
						})
					})
				}
			}

			drawSheet("sheet-back", backAngle, backX, backY, false)
			drawSheet("sheet-side", sideAngle, sideX, sideY, false)
			drawSheet("sheet-front", 0, 0, frontY, true)
		})
	})
}

func renderFileList(
	c *ui.Context,
	s *State,
	o Options,
	local *viewLocal,
	inside, reduced, rtl bool,
	tok *theme.Tokens,
	accent ui.Color,
) {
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

	var (
		pendingRemoveID string
		pendingFocusRow = -1
		preferRetry     bool
	)

	list.Children(func() {
		for i := range s.items {
			item := &s.items[i]
			itemID := item.ID
			rowIdx := i
			rh := local.rows[itemID]
			if rh == nil {
				rh = &rowHandles{
					filled100: item.Status != StatusUploading,
					seenPhase: item.Status,
				}
				local.rows[itemID] = rh
			}
			if rh.seenPhase != item.Status || rh.attempt != item.attemptSeq {
				rh.seenPhase = item.Status
				rh.attempt = item.attemptSeq
				if item.Status == StatusUploading {
					rh.filled100 = false
				}
			}

			c.Key(fileRowKey{s, itemID})
			renderFileRow(
				c, s, o, item, rh, rowIdx, len(s.items),
				&pendingRemoveID, &pendingFocusRow, &preferRetry,
				inside, narrowRetry, hideLeading, reduced, rtl,
				tok, accent,
			)
		}
	})

	if pendingRemoveID != "" {
		s.Remove(pendingRemoveID)
		c.After(0)
	} else if pendingFocusRow >= 0 && pendingFocusRow < len(s.items) {
		if targetHandles := local.rows[s.items[pendingFocusRow].ID]; targetHandles != nil {
			if preferRetry && targetHandles.hasRetry {
				targetHandles.retry.Focus(c)
			} else {
				targetHandles.remove.Focus(c)
			}
			c.After(0)
		}
	}
}

func renderFileRow(
	c *ui.Context,
	s *State,
	o Options,
	item *Item,
	rh *rowHandles,
	rowIdx int,
	totalRows int,
	pendingRemoveID *string,
	pendingFocusRow *int,
	preferRetry *bool,
	inside, narrowRetry, hideLeading, reduced, rtl bool,
	tok *theme.Tokens,
	accent ui.Color,
) {
	itemID := item.ID
	itemName := item.Name
	failed := item.Status == StatusFailed
	canRetry := failed && o.OnUpload != nil && item.Retryable
	rh.hasRetry = canRetry

	outer := ui.Column(c).FillWidth().MinWidth(0).Padding(8, 0, 0, 0).Role(ui.RoleListItem).Label(itemName)
	if item.fresh && !reduced {
		target := float32(1)
		if !rh.entered {
			target = 0
			rh.entered = true
			c.After(0)
		}
		enterAmt := outer.AnimateTo("row-enter", target, smoothSpring)
		if enterAmt < 0.999 {
			outer.Opacity(clamp01(enterAmt)).Translate(0, (1-enterAmt)*-12)
		} else if rh.entered {
			item.fresh = false
		}
	} else {
		if reduced {
			outer.Jump("row-enter", 1)
		}
		item.fresh = false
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
			Radius(theme.RadiusCard).Background(rowFill).Border(1, rowEdge)

		if reduced {
			rh.skippedShake = item.shakeSeq
		} else if item.shakeSeq != rh.skippedShake && item.shakeSeq > 0 {
			dx := card.Keyframes("row-shake", shakeKeyframes, ui.KeyframeOptions{Run: item.shakeSeq})
			if rtl {
				dx = -dx
			}
			if dx != 0 {
				card.Translate(dx, 0)
			}
		}

		doRemove := func() {
			if !o.Disabled {
				s.Remove(itemID)
			}
		}
		doRetry := func() {
			if !o.Disabled {
				s.Retry(itemID)
			}
		}

		card.Children(func() {
			if !hideLeading {
				c.Key("leading")
				if item.Thumbnail != nil {
					thumbBox := ui.Box(c).Size(40, 40).Shrink(0).Radius(theme.RadiusCard).Clip().Background(tok.Surface.Inset)
					thumbBox.Children(func() {
						ui.Image(c, item.Thumbnail).Size(40, 40).Fit(ui.Cover).AccessHidden(true)
					})
					thumbBox.DrawOver(func(pt *ui.Painter, r ui.Rect) {
						pt.Stroke(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, tok.Border.Hairline, theme.NestedRadius(theme.RadiusCard, 0.5), 1)
					})
				} else {
					ui.Box(c).Size(40, 40).Shrink(0).Center().Children(func() {
						ui.Icon(c, categoryIcon(item.category)).Size(20, 20).TextColor(tok.Text.Secondary).AccessHidden(true)
					})
				}
			}

			// Upload retries get a fresh motion channel without remounting
			// the row or its focusable actions.
			fileCopy := ui.Column(c.Key(fileCopyKey{item.attemptSeq})).Grow(1).MinWidth(0).Gap(2)
			phase := item.Status
			shownPct := clampPercent(item.Progress)
			if phase == StatusUploading {
				shownPct = dropzoneMotion(fileCopy, "progress", shownPct, smoothSpring, reduced)
			}
			if phase == StatusUploaded && !rh.filled100 {
				shownPct = dropzoneMotion(fileCopy, "progress", 100, smoothSpring, reduced)
				rh.filled100 = shownPct >= 99.5
				if !rh.filled100 {
					phase = StatusUploading
				}
			}

			fileCopy.Children(func() {
				ui.Text(c, itemName).FontSize(theme.FontBody).FontWeight(500).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("\u2026").Tooltip(itemName)

				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, FormatFileSize(item.Size)).FontSize(theme.FontCaption).
						FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0).SingleLine()

					if phase != StatusNone {
						ui.Text(c, "\u00b7").FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
						switch phase {
						case StatusUploading:
							pctInt := int(math.Round(float64(clampPercent(shownPct))))
							ui.Text(c, i18n.Text(c, "dropzoneUploading", map[string]any{"percent": pctInt})).
								FontSize(theme.FontCaption).FontFeatures("tnum").
								TextColor(tok.Text.Muted).SingleLine().Ellipsis("\u2026")
						case StatusUploaded:
							ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
								ui.Icon(c, icons.CircleCheck()).Size(14, 14).TextColor(tok.Status.Success.Mark).Shrink(0).AccessHidden(true)
								ui.Text(c, i18n.Text(c, "dropzoneUploaded", nil)).
									FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).SingleLine().Ellipsis("\u2026")
							})
						case StatusFailed:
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
									FontSize(theme.FontCaption).TextColor(tok.Status.Danger.Text).
									SingleLine().Ellipsis("\u2026").Tooltip(reason).AccessHidden(true)
							})
						}
					}
				})

				if phase == StatusUploading {
					pctInt := int(math.Round(float64(clampPercent(shownPct))))
					barLabel := i18n.Text(c, "dropzoneUploadingFile", map[string]any{"name": itemName})
					c.Key("progress-bar")
					ui.Box(c).FillWidth().Padding(5, 0, 2, 0).Children(func() {
						ui.Row(c).FillWidth().Height(4).Radius(999).Clip().
							Background(tok.Border.Control).
							Role(ui.RoleProgress).Label(barLabel).
							Range(0, 100, float64(pctInt)).Value(fmt.Sprintf("%d%%", pctInt)).
							Children(func() {
								if shownPct > 0 {
									ui.Box(c).WidthPercent(clampPercent(shownPct)).Height(4).Radius(999).Background(accent)
								}
							})
					})
				}
			})

			c.Key("actions")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
				if canRetry {
					retryLabel := i18n.Text(c, "dropzoneRetry", nil)
					retryAria := i18n.Text(c, "dropzoneRetryFile", map[string]any{"name": itemName})
					c.Key("retry")
					rb := ui.ButtonBase(c).Row().Height(30).Radius(15).
						AlignItems(ui.Center).Justify(ui.Center).
						Border(1, tok.Border.Control).Background(tok.Surface.Base).
						Cursor(ui.CursorPointer).Disabled(o.Disabled).DimDisabled(false).
						Label(retryAria).Tooltip(retryLabel)
					tok.ConfigureFocusRing(rb, false)
					if narrowRetry {
						rb.Width(30).Padding(0)
					} else {
						rb.Padding(0).PaddingStart(10).PaddingEnd(12).Gap(5)
					}
					retryInk := tok.Text.Primary
					if rb.IsDisabled() {
						rb.Background(tok.Disabled.Surface).BorderColor(tok.Disabled.Border)
						retryInk = tok.Disabled.Text
					} else if rb.Pressed() {
						rb.Background(tok.Action.SecondaryPressed).BorderColor(tok.Action.SecondaryBorderPressed)
					} else if rb.Hovered() {
						rb.Background(tok.Action.SecondaryHover).BorderColor(tok.Action.SecondaryBorderHover)
					}
					if rh.retry == (ui.Handle{}) {
						rh.retry = handlepool.For(c).Take()
					}
					rb.Bind(&rh.retry).OnClick(doRetry)
					rb.Children(func() {
						ui.Icon(c, icons.RotateCw()).Size(14, 14).TextColor(retryInk).Shrink(0).AccessHidden(true)
						if !narrowRetry {
							ui.Text(c, retryLabel).FontSize(theme.FontCaption).FontWeight(500).
								TextColor(retryInk).SingleLine().AccessHidden(true)
						}
					})
				}

				removeTip := i18n.Text(c, "dropzoneRemove", nil)
				removeAria := i18n.Text(c, "dropzoneRemoveFile", map[string]any{"name": itemName})
				c.Key("remove")
				xb := ui.ButtonBase(c).Row().Size(32, 32).Radius(16).
					AlignItems(ui.Center).Justify(ui.Center).
					Background(ui.Transparent).Cursor(ui.CursorPointer).Disabled(o.Disabled).DimDisabled(false).
					Label(removeAria).Tooltip(removeTip)
				tok.ConfigureFocusRing(xb, false)
				xColor := tok.Text.Secondary
				switch {
				case xb.IsDisabled():
					xColor = tok.Disabled.Icon
				case xb.Pressed():
					xb.Background(tok.Action.GhostPressed)
					xColor = tok.Action.OnGhost
				case xb.Hovered():
					xb.Background(tok.Action.GhostHover)
					xColor = tok.Action.OnGhost
				}
				if rh.remove == (ui.Handle{}) {
					rh.remove = handlepool.For(c).Take()
				}
				xb.Bind(&rh.remove).OnClick(doRemove)
				xb.Children(func() {
					ui.Icon(c, icons.X()).Size(16, 16).TextColor(xColor).AccessHidden(true)
				})
			})
		})
		if !o.Disabled && *pendingRemoveID == "" && *pendingFocusRow < 0 {
			switch {
			case card.Shortcut(0, ui.KeyDelete), card.Shortcut(0, ui.KeyBackspace):
				*pendingRemoveID = itemID
			case card.Shortcut(0, ui.KeyUp) && rowIdx > 0:
				*pendingFocusRow = rowIdx - 1
			case card.Shortcut(0, ui.KeyDown) && rowIdx+1 < totalRows:
				*pendingFocusRow = rowIdx + 1
			}
			if *pendingFocusRow >= 0 {
				*preferRetry = rh.retry.Focused(c)
			}
		}
	})
}

func tryClipboardPaste(c *ui.Context, s *State) {
	if !c.Shortcut(ui.Cmd, ui.KeyV) || c.ShortcutRepeated() {
		return
	}
	s.PasteClipboard(c.Services(), true)
}

func dropzoneMotion(e ui.Element, key string, target float32, animation ui.Animation, reduced bool) float32 {
	if reduced {
		return e.Jump(key, target)
	}
	return e.AnimateTo(key, target, animation)
}

func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
