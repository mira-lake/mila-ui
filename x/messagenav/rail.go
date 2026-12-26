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

const (
	visHidden = 1 << iota
	visActive
	visInView
	visDisabled
	visHover
)

func visPaused(bits int) bool {
	return bits&visHidden != 0 || bits&visActive == 0 || bits&visInView == 0 || bits&visDisabled != 0
}

func visCanHover(bits int) bool {
	return bits&visHover != 0 && !visPaused(bits)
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

func mountRail(st *State, src entrySource, o NavigatorOptions, suppressPreview ui.Reader[bool], dismiss func()) ui.Element {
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
			s.Width(func() float32 { return view.dims.Get().width }),
			s.Height(func() float32 { return view.dims.Get().height }),
		)
	mount.BindLabel(root, o.Label)

	rootInView := root.InView(ui.InViewOptions{})
	tokens := paintutil.ObserveTheme(root)
	effDis := paintutil.EffectiveDisabled(root)
	rootDis := paintutil.DisabledProbe(root)
	isDisabledNow := func() bool { return paintutil.DisabledNow(root, rootDis) }
	rtlReader := mount.WatchRTL(c, root)
	winHidden, winActive := c.WindowHidden(), c.WindowActive()
	visibility := ui.NewMemo(func() int {
		bits := 0
		if winHidden.Get() {
			bits |= visHidden
		}
		if winActive.Get() {
			bits |= visActive
		}
		if rootInView.Get() {
			bits |= visInView
		}
		if effDis.Get() {
			bits |= visDisabled
		}
		if c.Preferences().AnyHover() {
			bits |= visHover
		}
		return bits
	})
	suppressed := func() bool { return suppressPreview != nil && suppressPreview.Get() }

	alive := true
	var list *entryList
	selection := newRailSelection(&st.core, src, view.rows, o.Options)
	keyboardActive := func() bool {
		return selection.keyboard.Get() && list != nil && list.Valid() && list.Focused()
	}
	pointer := newRailPointer()
	preview := newRailPreview(reduced)
	stepPreview := preview.bind(&st.core, view, func() railPreviewRequest {
		vis := visibility.Peek()
		if visPaused(vis) || isDisabledNow() {
			return railPreviewRequest{unavailable: true}
		}
		if ui.Untrack(suppressed) {
			return railPreviewRequest{suppressed: true}
		}
		if ui.Untrack(keyboardActive) {
			return railPreviewRequest{keyboard: true, key: selection.previewKey()}
		}
		if visCanHover(vis) && pointer.over.Peek() {
			return railPreviewRequest{key: pointer.hovered}
		}
		return railPreviewRequest{}
	})

	selection.bindSource(o.ActiveID, winHidden, func(idx int, cmd messagenavcore.ScrollCommand) {
		if !alive || list == nil || !list.Valid() {
			return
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
		w := railWave{
			active:    selection.active.Get(),
			cursor:    selection.cursor.Get(),
			activeID:  prop.ReadText(o.ActiveID),
			pendingID: prop.ReadText(o.PendingID),
			pitch:     view.dims.Get().pitch,
			keyboard:  keyboardActive(),
			reduced:   reduced.Get(),
			paused:    visPaused(vis),
			palette:   makeRailPalette(tokens.Get()),
		}
		if !w.keyboard && visCanHover(vis) && pointer.over.Get() {
			w.over = true
			w.y, w.scrollY = pointer.y.Get(), view.scroll.Y()
		}
		return &w
	}, func(a, b *railWave) bool {
		return a != nil && b != nil && *a == *b
	})
	canHoverNow := func() bool {
		return alive && visCanHover(visibility.Peek()) && !isDisabledNow()
	}
	hover := func(key entryRowKey, k uint64, y float32, move bool) {
		if !canHoverNow() {
			return
		}
		previous := pointer.hovered
		if !pointer.update(view, key, k, y, move) {
			return
		}
		st.core.NoteHoveredID(encodePreviewID(key.id))
		if !move || previous != key || !preview.isOpen() {
			stepPreview()
		}
	}

	var anchor ui.Element
	root.Children(func() {
		anchor = preview.mountAnchor()
		list = selection.list(view.scroll, readLabel, func(entry Entry, k uint64) {
			id := entry.ID
			key := makeRowKey(id)
			b := mountRailButton(entry, view, o.ActiveID, o.PendingID).Key(key.String())
			hijacked := selection.bindPress(b)
			pressed := pointer.bindRow(b, key, func(y float32, move bool) {
				hover(key, k, y, move)
			}, stepPreview)
			mount.BindGuardedClick(b, func() bool {
				return alive && !hijacked() && !effDis.Peek() && !isDisabledNow()
			}, func() {
				selection.click(list, id, stepPreview)
			})
			mountRailTick(b, tokens, rtlReader, view.dims, func() tickDrive {
				i, _ := view.rows.Get().indexOfKey(k)
				return wave.Get().drive(i, entry.Kind, id, pressed.Get())
			})
		})

		list.Style(s.Height(s.Fill))
		// OnPointer reports moves only during a press. Track free movement
		// once in viewport coordinates so rows can scroll under a still pointer.
		list.OnPointerMove(func(_, y float32) {
			if canHoverNow() && pointer.over.Peek() {
				pointer.y.Set(y)
			}
		})
		selection.bindFocus(list, tokens)
		ui.Watch(func() float32 { return view.dims.Get().pitch }, func(pitch, _ float32) {
			if alive && list.Valid() {
				list.RowHeight(pitch)
			}
		})
		selection.bindKeys(list, isDisabledNow, pointer, stepPreview, dismiss)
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
			i, pitch := selection.active.Peek(), view.dims.Peek().pitch
			top := float32(i)*pitch - ui.Untrack(view.scroll.Y)
			if i >= 0 && (prev == 0 || (top >= 0 && top < prev && top+pitch > height)) {
				list.ScrollTo(i, 0)
			}
		}
		stepPreview()
	})

	type railEnvSnap struct {
		vis     int
		wBits   uint32
		hBits   uint32
		pBits   uint32
		iBits   uint32
		supp    bool
		scrollY uint32
	}
	readers.WatchAny(func() any {
		d := *view.dims.Get()
		return railEnvSnap{
			vis:     visibility.Get(),
			wBits:   canonicalFloat32Bits(d.width),
			hBits:   canonicalFloat32Bits(d.height),
			pBits:   canonicalFloat32Bits(d.pitch),
			iBits:   canonicalFloat32Bits(d.inset),
			supp:    suppressed(),
			scrollY: canonicalFloat32Bits(view.scroll.Y()),
		}
	}, func(nextRaw, prevRaw any) {
		if !alive || prevRaw == nil {
			return
		}
		vis := nextRaw.(railEnvSnap).vis
		if !visCanHover(vis) {
			pointer.clear()
		}
		if visPaused(vis) {
			selection.keyboard.Set(false)
		}
		stepPreview()
	})

	preview.mount(root, anchor, tokens, rtlReader, o.ActiveID, o.TotalTurns, func() {
		if !alive || c.FocusTakesText() {
			return
		}
		st.core.DismissActivePreview(encodePreviewID(preview.entry.Peek().ID))
		selection.keyboard.Set(false)
		stepPreview()
	})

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
