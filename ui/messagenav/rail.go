package messagenav

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

type railViewSource struct {
	readView func() entryView
	dynamic  bool
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Ticks anchor to the outer (start) edge and taper around the active reading
// position at rest; hover extends nearby ticks inward toward the content without moving their hit
// areas. Native list keys inspect and navigate; Enter repeats a jump.
// Previews contain supplied text. Passing a nil state without StateFunc returns an empty element.
func Rail[V ui.ListValue[Entry]](s *State, entries V, o Options) ui.Element {
	if s == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readEntries, entriesDyn, _ := readers.InitialList[Entry](entries)
	src := railViewSource{
		readView: func() entryView {
			return entryView{entries: readEntries()}
		},
		dynamic: entriesDyn,
	}
	if o.StateFunc != nil {
		stateMemo := ui.NewMemo(o.StateFunc)
		host := ui.Column().Style(sAttrShrinkZero)
		host.Children(func() {
			ui.DynamicOn(stateMemo.Get, func(cur *State) {
				if cur == nil {
					return
				}
				mountRail(cur, src, o, nil, nil)
			})
		})
		return host
	}
	return mountRail(s, src, o, nil, nil)
}

var sAttrShrinkZero = s.NoShrink(true)

// The native list, inspection cursor and preview all read the same projection.
// Neither the host slice nor the navigator's reusable filter indices are retained.
type railSnapshot struct {
	items entryCatalog
	byID  map[string]int
}

func snapshotRail(v entryView) *railSnapshot {
	n := v.EntryCount()
	rows := &railSnapshot{items: make(entryCatalog, n), byID: make(map[string]int, n)}
	for i := range n {
		e := v.entryAt(i)
		rows.items[i] = e
		rows.byID[e.ID] = i
	}
	return rows
}

func (r *railSnapshot) matches(v entryView) bool {
	if len(r.items) != v.EntryCount() {
		return false
	}
	for i, e := range r.items {
		if e != v.entryAt(i) {
			return false
		}
	}
	return true
}

func (r *railSnapshot) lookup(id string) (int, Entry) {
	i, ok := r.byID[id]
	if !ok {
		return -1, Entry{}
	}
	return i, r.items[i]
}

type railDimensions struct {
	width, height, pitch, inset float32
}

type railViewport struct {
	rows   *ui.Signal[*railSnapshot]
	dims   *ui.Memo[railDimensions]
	scroll *ui.ScrollState
}

type railVisibility struct {
	hidden, active, inView, disabled, hover bool
}

func (v railVisibility) paused() bool {
	return v.hidden || !v.active || !v.inView || v.disabled
}

func (v railVisibility) canHover() bool {
	return v.hover && !v.paused()
}

func mountRail(st *State, src railViewSource, o Options, suppressPreview ui.Reader[bool], dismiss func()) ui.Element {
	c := ui.Current()
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readActiveID, activeDyn, _ := readers.InitialString(o.ActiveID, o.ActiveIDFunc)
	readPendingID, _, _ := readers.InitialString(o.PendingID, o.PendingIDFunc)
	readHeight, _, _ := readers.Initial(o.Height, o.HeightFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	reducedDyn := o.ReduceMotionFunc != nil || !o.ReduceMotion
	// Available rows must be visible even when ActiveIDFunc awaits an Async.
	rows := ui.NewSignal(snapshotRail(ui.Untrack(src.readView))).OwnedWrite()
	view := &railViewport{
		rows: rows,
		dims: ui.NewMemo(func() railDimensions {
			w, pitch, inset := messagenavcore.RailDimensions(c.Preferences().Pointer == ui.PointerCoarse)
			h := messagenavcore.RailHeight(readHeight(), len(rows.Get().items), pitch)
			return railDimensions{w, h, pitch, inset}
		}),
		scroll: st.ensureViewport(),
	}

	root := ui.Column().
		Role(ui.RoleNavigation).
		Label(readLabel).
		Style(
			s.NoShrink(true),
			s.Background(s.Transparent),
			s.Dynamic(func() s.Attr {
				d := view.dims.Get()
				return s.Of(s.Width(d.width), s.Height(d.height))
			}),
		)

	rootInView := root.InView(ui.InViewOptions{})
	probe := attachDisabledProbe(root, true, nil, nil)
	tokens := probe.Tokens()
	rtlReader := watchElementRTL(c, root)
	winHidden, winActive := c.WindowHidden(), c.WindowActive()
	visibility := ui.NewMemo(func() railVisibility {
		return railVisibility{
			hidden:   winHidden.Get(),
			active:   winActive.Get(),
			inView:   rootInView.Get(),
			disabled: probe.Get(),
			hover:    c.Preferences().AnyHover(),
		}
	})
	suppressed := func() bool { return suppressPreview != nil && suppressPreview.Get() }

	alive := true
	var list *railList
	selection := newRailSelection(&st.core, src, view.rows, o)
	keyboardActive := func() bool {
		return selection.keyboard.Get() && list != nil && list.Valid() && list.Focused()
	}
	pointer := newRailPointer()
	preview := newRailPreview(reduced, reducedDyn)
	stepPreview := preview.bind(&st.core, view, func() railPreviewRequest {
		vis := visibility.Peek()
		if vis.paused() || probe.DisabledNow() {
			return railPreviewRequest{unavailable: true}
		}
		if ui.Untrack(suppressed) {
			return railPreviewRequest{suppressed: true}
		}
		if ui.Untrack(keyboardActive) {
			return railPreviewRequest{keyboard: true, key: selection.key.Peek()}
		}
		if vis.canHover() && pointer.over.Peek() {
			return railPreviewRequest{key: pointer.hovered}
		}
		return railPreviewRequest{}
	})

	selection.bindSource(readActiveID, activeDyn, func(idx int, cmd messagenavcore.ScrollCommand) {
		if !alive || list == nil || !list.Valid() {
			return
		}
		switch cmd {
		case messagenavcore.ScrollCenter:
			list.ScrollTo(idx, s.Center)
		case messagenavcore.ScrollIntoView:
			list.ScrollTo(idx, 0)
		}
		stepPreview()
	})

	root.OnHover(func(in bool) {
		if !in {
			pointer.clear()
			st.core.SyncHoverPresence(false)
			stepPreview()
		}
	})

	wave := ui.NewMemo(func() railWave {
		vis := visibility.Get()
		w := railWave{
			active:    selection.active.Get(),
			cursor:    selection.cursor.Get(),
			activeID:  readActiveID(),
			pendingID: readPendingID(),
			pitch:     view.dims.Get().pitch,
			over:      vis.canHover() && pointer.over.Get(),
			keyboard:  keyboardActive(),
			reduced:   reduced.Get(),
			paused:    vis.paused(),
			palette:   makeRailPalette(tokens.Get()),
		}
		if w.over {
			w.y, w.scrollY = pointer.y.Get(), view.scroll.Y()
		}
		return w
	})
	hover := func(key entryRowKey, y float32, move bool) {
		if !visibility.Peek().canHover() || probe.DisabledNow() {
			return
		}
		previous := pointer.hovered
		if !pointer.update(view, key, y, move) {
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
		list = ui.List(func() []Entry { return view.rows.Get().items }, func(e Entry) entryRowKey {
			return makeRowKey(e.ID)
		}, func(e Entry, _ ui.ListRow) {
			id := e.ID
			b := mountRailButton(id, view, readActiveID, activeDyn, readPendingID)
			rowBlocked := attachSelfReleaseGuard(b, probe)
			pressed := pointer.bindRow(b, makeRowKey(id), hover, stepPreview)
			b.OnClick(func() {
				if alive && !rowBlocked() {
					selection.click(list, id, stepPreview)
				}
			})
			mountRailTick(b, tokens, rtlReader, view.dims, func() tickDrive {
				i, entry := view.rows.Get().lookup(id)
				return wave.Get().drive(i, entry.Kind, id, pressed.Get())
			})
		})

		list.Select(selection.key).
			SelectionColor(s.Transparent).
			SelectionTextColor(s.Palette.Text).
			RowStyle(s.Of(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))).
			RowLabel(func(e Entry) string {
				return messagenavcore.RowLabel(e.Meta, e.Label)
			}).
			TrackScroll(view.scroll).
			Label(readLabel).
			Style(
				s.Size(s.Fill, s.Fill),
				s.MinHeight(0),
				s.Background(s.Transparent),
			)
		selection.bindFocus(list, tokens)
		ui.Watch(func() float32 { return view.dims.Get().pitch }, func(pitch, _ float32) {
			if alive && list.Valid() {
				list.RowHeight(pitch)
			}
		})
		selection.bindKeys(list, probe, pointer, stepPreview, dismiss)
		if idx := selection.active.Peek(); idx >= 0 {
			list.ScrollTo(idx, 0)
		}
	})

	type previewEnvironment struct {
		railVisibility
		dims       railDimensions
		suppressed bool
		scrollY    uint32
	}
	firstEnv := true
	readers.WatchSnapshot(func() previewEnvironment {
		return previewEnvironment{visibility.Get(), view.dims.Get(), suppressed(), math.Float32bits(view.scroll.Y())}
	}, func(env, _ previewEnvironment) {
		if firstEnv || !alive {
			firstEnv = false
			return
		}
		if !env.canHover() {
			pointer.clear()
		}
		if env.paused() {
			selection.keyboard.Set(false)
		}
		stepPreview()
	})

	preview.mount(root, anchor, tokens, rtlReader, readActiveID, func() {
		if !alive || c.FocusTakesText() {
			return
		}
		st.core.DismissActivePreview(encodePreviewID(preview.entry.Peek().ID))
		selection.keyboard.Set(false)
		stepPreview()
	})

	ui.OnCleanup(func() {
		alive = false
		preview.retire()
		view.rows.Set(&railSnapshot{})
		st.retireRail()
	})
	return root
}
