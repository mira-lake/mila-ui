package messagenav

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	waveFollow  = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .08, Precision: .04}}
	waveRest    = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .04}}
	thickFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .05, Precision: .01}}
	thickRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .01}}
	alphaFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0, Precision: .005}}
	alphaRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0, Precision: .005}}
	pressAnim   = ui.Animation{Duration: theme.DurationPress, Ease: ui.EaseOut}
	inkAnim     = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, Oklab: true}
	previewAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: 0, Precision: .1}}

	previewGlideTransition = &ui.Transition{
		Animation: previewAnim,
		Position:  true,
		Size:      true,
		Opacity:   true,
		Pose:      true,
		Flip:      true,
	}
	previewExitAnim = ui.Animation{Duration: overlay.ExitDuration, Ease: ui.EaseIn}
)

const previewOpenDelay = 70 * time.Millisecond

type railVisibility struct {
	paused, canHover bool
}

func railPaused(a overlay.Availability) bool {
	return a.Hidden || a.Inactive || !a.InView || a.Disabled
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Ticks anchor to the outer (start) edge and taper around the active reading
// position at rest; hover extends nearby ticks inward toward the content without
// moving their hit areas. Native list keys inspect and navigate; Enter repeats a
// jump. Previews contain supplied text. Passing a nil state returns an empty element.
func Rail[V ui.ListValue[Entry]](s *State, entries V, o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return mountRail(s, listSource(entries), NavigatorOptions{Options: o}, nil, nil)
}

type railDimensions struct {
	width, height, pitch, inset float32
}

type railViewport struct {
	rows      *ui.Signal[*entrySnapshot]
	dims      ui.Reader[*railDimensions]
	scroll    *ui.ScrollState
	measuredH float32
}

func (v *railViewport) peekDims() railDimensions {
	if d := v.dims.Peek(); d != nil {
		return *d
	}
	return railDimensions{}
}

func mountRail(st *State, src entrySource, o NavigatorOptions, suppressPreview ui.Reader[bool], dismiss func() bool) ui.Element {
	c := ui.Current()
	reduced := motion.Reduced()
	// Available rows must be visible even when ActiveID awaits an Async.
	initial := readers.UntrackValue(src.readView)
	rows := ui.NewSignal(snapshotView(nil, &initial)).OwnedWrite()
	dimsMemo := ui.NewMemoFunc(func() *railDimensions {
		w, pitch, inset := messagenavcore.RailDimensions(c.Preferences().Pointer == ui.PointerCoarse)
		h := messagenavcore.RailHeight(o.Height, rows.Get().EntryCount(), pitch)
		if o.AvailableHeight != nil {
			h = messagenavcore.FitRailHeight(h, o.AvailableHeight(), pitch)
		}
		return &railDimensions{w, h, pitch, inset}
	}, func(a, b *railDimensions) bool {
		return a != nil && b != nil && *a == *b
	})
	view := &railViewport{
		rows:   rows,
		dims:   dimsMemo,
		scroll: st.ensureViewport(),
	}

	readLabel := func() string { return prop.ReadText(o.Label) }
	root := ui.Column().
		Role(ui.RoleNavigation).
		Style(
			s.NoShrink(true),
			s.Background(s.Transparent),
			s.Width(func() float32 {
				if d := view.dims.Get(); d != nil {
					return d.width
				}
				return 0
			}),
			s.Height(func() float32 {
				if d := view.dims.Get(); d != nil {
					return d.height
				}
				return 0
			}),
		)
	mount.BindLabel(root, o.Label)

	gate := overlay.TrackAvailability(root, nil, nil)
	tokens := paintutil.ObserveTheme(root)
	rootDis := paintutil.DisabledProbe(root)
	collapsed := func() bool {
		d := view.dims.Get()
		return d != nil && d.height <= 0
	}
	// An unresolved height still allows keyboard inspection.
	hideRows := ui.NewSignal(false).OwnedWrite()
	readers.WatchBool(collapsed, func(hidden, _ bool) { hideRows.Set(hidden) })
	isDisabledNow := func() bool { return ui.Untrack(collapsed) || paintutil.DisabledNow(root, rootDis) }
	rtlReader := mount.WatchRTL(c, root)
	visibility := ui.NewMemo(func() railVisibility {
		paused := railPaused(gate.Get())
		return railVisibility{paused: paused, canHover: !paused && c.Preferences().AnyHover()}
	})
	suppressed := func() bool { return suppressPreview != nil && suppressPreview.Get() }

	alive := true
	activeIDSig := mirrorOptionalText(o.ActiveID)
	pendingIDSig := mirrorOptionalText(o.PendingID)
	var activeSel, pendingSel *ui.Selector[string]
	if activeIDSig != nil {
		activeSel = ui.NewSelector(activeIDSig)
	}
	if pendingIDSig != nil {
		pendingSel = ui.NewSelector(pendingIDSig)
	}
	var list *entryList
	selection := newRailSelection(&st.core, src, view.rows, o.Options)
	keyboardActive := func() bool {
		return selection.keyboard.Get() && list != nil && list.Valid() && list.Focused()
	}
	pointer := newRailPointer()
	preview := newRailPreview(reduced)
	stepPreview := preview.bind(&st.core, view, func() railPreviewRequest {
		if railPaused(gate.Peek()) || isDisabledNow() {
			return railPreviewRequest{unavailable: true}
		}
		if ui.Untrack(suppressed) {
			return railPreviewRequest{suppressed: true}
		}
		if ui.Untrack(keyboardActive) {
			return railPreviewRequest{keyboard: true, key: selection.previewKey()}
		}
		if visibility.Peek().canHover && pointer.over.Peek() {
			return railPreviewRequest{key: pointer.hovered}
		}
		return railPreviewRequest{}
	})

	cancelPreview := func() bool {
		if !alive || (!preview.isOpen() && preview.cancel == nil && !selection.keyboard.Peek()) {
			return false
		}
		hasHover := pointer.over.Peek() && pointer.hovered.valid
		hovered := ""
		if hasHover {
			hovered = pointer.hovered.id
		}
		st.core.DismissRailPreview(hovered, hasHover)
		st.core.SyncHoverPresence(hasHover)
		selection.keyboard.Set(false)
		stepPreview()
		return true
	}

	selection.bindSource(activeIDSig, gate, func(idx int, cmd messagenavcore.ScrollCommand) {
		if !alive || list == nil || !list.Valid() {
			return
		}
		curRows := view.rows.Peek()
		if curRows.EntryCount() == 0 {
			pointer.clear()
		} else if pointer.hovered.valid {
			if hi, _ := curRows.lookup(pointer.hovered.id); hi < 0 {
				pointer.hovered = entryRowKey{}
			}
		}
		revealEntry(list, idx, cmd)
		stepPreview()
	})

	root.OnHover(func(in bool) {
		if !in {
			pointer.clear()
			st.core.SyncHoverPresence(false)
			stepPreview()
		}
	})

	wave := ui.NewMemoFunc(func() *railWave {
		vis := visibility.Get()
		d := railDimensions{}
		if dim := view.dims.Get(); dim != nil {
			d = *dim
		}
		w := railWave{
			active:    selection.active.Get(),
			cursor:    selection.cursor.Get(),
			activeID:  readMirroredText(activeIDSig),
			pendingID: readMirroredText(pendingIDSig),
			pitch:     d.pitch,
			keyboard:  keyboardActive(),
			reduced:   reduced.Get(),
			paused:    vis.paused,
			palette:   makeRailPalette(tokens.Get()),
		}
		if !w.keyboard && vis.canHover && pointer.over.Get() {
			w.over = true
			w.y, w.scrollY = pointer.y.Get(), view.scroll.Y()
		}
		return &w
	}, func(a, b *railWave) bool {
		return a != nil && b != nil && *a == *b
	})
	canHoverNow := func() bool {
		return alive && visibility.Peek().canHover && !railPaused(gate.Peek()) && !isDisabledNow()
	}
	hover := func(key entryRowKey, k uint64, y float32, move bool) {
		if !canHoverNow() {
			return
		}
		previous := pointer.hovered
		if !pointer.update(view, key, k, y, move) {
			return
		}
		st.core.NoteHoveredID(key.id)
		if !move || previous != key || !preview.isOpen() {
			stepPreview()
		}
	}

	var anchor ui.Element
	root.Children(func() {
		anchor = preview.mountAnchor()
		list = selection.list(view.scroll, readLabel, hideRows.Get, func(entry Entry, k uint64) {
			id := entry.ID
			key := makeRowKey(id)
			b := mountRailButton(entry, view, activeSel, pendingSel).Key(key.String())

			pressed := pointer.bindRow(b, key, func(y float32, move bool) {
				hover(key, k, y, move)
			}, stepPreview)
			selection.bindPress(b, func() bool {
				return alive && !gate.Peek().Disabled && !isDisabledNow()
			}, func() {
				selection.click(list, id, stepPreview)
			})
			mountRailTick(b, tokens, rtlReader, view.dims, func() tickDrive {
				i, _ := view.rows.Get().indexOfKey(k)
				return wave.Get().drive(i, entry.Kind, id, pressed.Get())
			})
		})

		list.Style(s.Height(s.Fill)).Disabled(func() bool {
			return hideRows.Get() && !list.Focused()
		})
		// OnPointer reports moves only during a press. Track free movement
		// once in viewport coordinates so rows can scroll under a still pointer.
		list.OnPointerMove(func(_, y float32) {
			if canHoverNow() && pointer.over.Peek() {
				pointer.y.Set(y)
			}
		})
		selection.bindFocus(list, tokens)
		ui.Watch(func() float32 {
			if d := view.dims.Get(); d != nil {
				return d.pitch
			}
			return 0
		}, func(pitch, _ float32) {
			if alive && list.Valid() && pitch > 0 {
				list.RowHeight(pitch)
			}
		})
		selection.bindKeys(list, isDisabledNow, stepPreview, func() bool {
			if cancelPreview() {
				return true
			}
			return dismiss != nil && dismiss()
		})
		if idx := selection.active.Peek(); idx >= 0 {
			list.ScrollTo(idx, 0)
		}
	})

	size := root.Size()
	ui.Watch(func() float32 { return size.Get().Height }, func(height, prev float32) {
		if !alive || height == prev {
			return
		}
		view.measuredH = height
		// A shorter rail can clip a previously visible reading tick.
		// Leave a reader inspecting a different region where they are.
		if o.AvailableHeight != nil && height > 0 && (prev == 0 || height < prev) {
			i, pitch := selection.active.Peek(), view.peekDims().pitch
			top := float32(i)*pitch - ui.Untrack(view.scroll.Y)
			if i >= 0 && pitch > 0 && (prev == 0 || (top >= 0 && top < prev && top+pitch > height)) {
				list.ScrollTo(i, 0)
			}
		}
		stepPreview()
	})

	type railEnvSnap struct {
		vis     railVisibility
		wBits   uint32
		hBits   uint32
		pBits   uint32
		iBits   uint32
		supp    bool
		scrollY uint32
	}
	readRailEnv := func() railEnvSnap {
		d := railDimensions{}
		if dim := view.dims.Get(); dim != nil {
			d = *dim
		}
		return railEnvSnap{
			vis:     visibility.Get(),
			wBits:   canonicalFloat32Bits(d.width),
			hBits:   canonicalFloat32Bits(d.height),
			pBits:   canonicalFloat32Bits(d.pitch),
			iBits:   canonicalFloat32Bits(d.inset),
			supp:    suppressed(),
			scrollY: canonicalFloat32Bits(view.scroll.Y()),
		}
	}
	prevEnv := readers.UntrackValue(readRailEnv)
	readers.WatchAny(func() any {
		return readRailEnv()
	}, func(nextRaw, _ any) {
		next := nextRaw.(railEnvSnap)
		if !alive || next == prevEnv {
			return
		}
		prevEnv = next
		if !next.vis.canHover {
			pointer.clear()
		}
		if next.vis.paused {
			selection.keyboard.Set(false)
		}
		stepPreview()
	})

	var previewActiveID prop.Text
	if activeIDSig != nil {
		previewActiveID = activeIDSig.Get
	}
	preview.mount(root, anchor, tokens, rtlReader, previewActiveID, o.TotalTurns, func() { cancelPreview() })

	ui.OnCleanup(func() {
		alive = false
		rootDis = ui.Element{}
		anchor = ui.Element{}
		list = nil
		preview.retire()
		view.rows.Set(&entrySnapshot{})
		st.retireRail()
	})
	return root
}
