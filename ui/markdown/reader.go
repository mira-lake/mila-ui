package markdown

import (
	"math"
	"reflect"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FileLinks lets a host recognize local destinations without rewriting the
// source. FileLabel and CodeTarget run during layout and must not perform I/O.
type FileLinks struct {
	// FileLabel returns the full display path for a destination, or an empty
	// string to keep the reader's ordinary link behavior.
	FileLabel func(dest string) string
	// CodeTarget optionally maps an inline code span to a candidate destination.
	// Empty or unrecognized destinations leave the span alone.
	CodeTarget func(code string) string
	// OnOpen handles a recognized destination. The host checks access here.
	OnOpen func(dest string)
}

// ReaderOptions controls presentation, not transport or persistence.
// Streaming means more source may arrive; State.Revealed never confirms host
// completion. Paused flushes available text without reveal animation while
// preserving streaming syntax. Set it while a retained reader is hidden; it
// does not cancel host work.
//
// Disable the reader using native .Disabled(...) on the returned ui.Element,
// configure reduced motion via ui/motion, and update Style, ColorMode, or
// FocusRail live through State methods without remounting.
type ReaderOptions struct {
	// Title sets an optional header title displayed above the document.
	Title prop.Text
	// Label sets an accessible name on the native Markdown view.
	Label prop.Text
	// Height sets the scroll viewport height in DIPs. At zero, the content
	// determines the height and the rail does not track an outer scroll view.
	Height float32
	// BodySize overrides the base prose reading size in DIPs. Zero uses theme ReadingSize.
	BodySize float32
	// Style selects the initial code fence syntax style (update live via State.SetStyle).
	Style codeblock.CodeStyle
	// ColorMode overrides the initial code fence color mode (update live via State.SetColorMode).
	ColorMode codeblock.CodeColorMode
	// Theme supplies an optional mount-time native theme snapshot; zero fields use defaults.
	Theme *nativemd.Theme
	// Streaming reports whether additional source content is still arriving.
	Streaming prop.Bool
	// Paused flushes available text without reveal animation while preserving streaming syntax.
	Paused prop.Bool
	// Controls enables the header code-wrap toggle button.
	Controls bool
	// CopySource enables the header button that copies the exact original Markdown source.
	CopySource bool
	// CopyCode enables per-fence copy actions on rendered code blocks.
	CopyCode bool
	// FileLinks opts into neutral file links with a full-path tooltip.
	// Both FileLabel and OnOpen are required.
	FileLinks *FileLinks
	// HideHeader suppresses the header bar while leaving Find shortcuts available.
	HideHeader bool
	// Flow retains section heights across mounts and lets long, mixed
	// documents build just the sections around the viewport. Use one per
	// reply with nil State, HideHeader and no height limit. A retained
	// State, Find, TrackHeadings, FocusRail or a custom Theme keeps the
	// single native view for the whole document.
	Flow *FlowLayout
	// TrackHeadings enables live heading outline measurement via State.Headings.
	TrackHeadings bool
	// FocusRail draws a quiet vertical indicator in the leading margin that
	// tracks the active top-level reading block as the document scrolls.
	// Update live via State.SetFocusRail.
	FocusRail bool
	// Find enables literal visible-text search across rendered content.
	Find bool
	// Actions renders optional caller-provided header controls.
	Actions func()
}

// Reader composes the native MyGo Markdown view and its code Body,
// keeping selection continuous across prose, lists, tables, and code. Source is
// preserved verbatim for CopySource. Documents with at most 32768 nestable
// inline delimiters (*, _, ~, and ![, including inside inline code spans) pass
// straight to the native parser with progressive streaming reveal intact; above
// that total, updates appear at once and any paragraph, heading, or table cell
// exceeding 32768 delimiters renders verbatim as plain text. Host callbacks
// remain on state.Native; this component owns state.Native.Theme and installs a
// fence face only when state.Native.CodeBlock is nil.
//
// Passing a nil state uses an element-local fallback State. Inspect State.View,
// State.Revealed, State.Scroll, State.Headings, State.FocusRailBlock, and
// State.FindCount for reactive reader telemetry.
func Reader[S ui.StringValue](state *State, source S, o ReaderOptions) ui.Element {
	return mountMarkdownReader(state, readers.StringGetter(source), dynamicSource(source), o)
}

func scrollOverflow(scroll *ui.ScrollState) func() bool {
	return func() bool { return scroll.MaxY() > 0.5 || scroll.MaxX() > 0.5 }
}

func dynamicSource(value any) bool {
	switch v := value.(type) {
	case func() string:
		return v != nil
	case ui.Reader[string]:
		return !readers.IsNil(v)
	}
	return false
}

func mountMarkdownReader(state *State, readSource func() string, sourceDyn bool, o ReaderOptions) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = &State{}
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	parentTokens := paintutil.ObserveTheme(root)
	dis := watchDisabled(root)
	var flow *FlowLayout
	if state == nil && o.HideHeader && o.Height == 0 && !o.Find && !o.TrackHeadings && !o.FocusRail && o.Theme == nil {
		flow = o.Flow
	}
	width := readerWidth(root, flow)
	dirReader := mount.WatchDirection(c, root)
	availability := overlay.TrackAvailability(root, dis.eff, nil)
	inView := root.InView(ui.InViewOptions{})
	reducedMotion := motion.Reduced()

	var (
		activeKeyID uint64
		activeKeyFn func(ui.KeyEvent) bool
	)
	bindKey := func(id uint64, fn func(ui.KeyEvent) bool) func() {
		activeKeyID, activeKeyFn = id, fn
		return func() {
			if activeKeyID == id {
				activeKeyFn = nil
			}
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if fn := activeKeyFn; fn != nil {
			return fn(k)
		}
		return false
	})

	d := readerBodyDeps{
		c:            c,
		st:           st,
		o:            o,
		bindKey:      bindKey,
		width:        width,
		parentTokens: parentTokens,
		dirReader:    dirReader,
		inView:       inView, availability: availability, retained: state != nil,
		dis:           dis,
		reducedMotion: reducedMotion,
		readSource:    readSource,
		sourceDyn:     sourceDyn,
		boundedH:      uimath.FiniteNonNegative(o.Height),
		inline:        flow != nil,
	}

	root.Children(func() {
		// For may revive a row without calling its builder again. Rebuild
		// just the body when a displaced host is shown again.
		resume := ui.NewSignal[*readerHandoff](nil).OwnedWrite()
		revive := ui.NewSignal[uint64](0)
		ui.OnCleanup(func() {
			if h := resume.Peek(); h != nil {
				h.visible = nil
			}
		})
		readers.WatchFunc(func() *readerHandoff {
			h := resume.Get()
			if h != nil && h.successor == nil {
				if !inView.Get() {
					h.visible = inView
				} else if h.waiting() && st.activeCleanup == nil {
					return h
				}
				return nil
			}
			if h.waiting() && h.visible.Get() && !h.successor.Get() {
				return h
			}
			return nil
		}, func(h, _ *readerHandoff) {
			if h == nil {
				return
			}
			resume.Set(nil)
			if h.reopen {
				st.SetFindOpen(true)
			}
			revive.Set(revive.Peek() + 1)
		}, func(a, b *readerHandoff) bool { return a == b })
		var bodyGen uint64
		ui.DynamicOn(revive.Get, func(_ uint64) {
			bodyGen++
			d.mountGen = bodyGen
			mountReaderBody(d, resume)
		})
	})
	return root
}

type readerBodyDeps struct {
	c             *ui.Context
	st            *State
	o             ReaderOptions
	mountGen      uint64
	bindKey       func(id uint64, fn func(ui.KeyEvent) bool) func()
	width         ui.Reader[float32]
	parentTokens  ui.Reader[*theme.Tokens]
	dirReader     ui.Reader[ui.Direction]
	inView        ui.Reader[bool]
	availability  *overlay.AvailabilityGate
	retained      bool
	dis           *disabledMonitor
	reducedMotion ui.Reader[bool]
	readSource    func() string
	sourceDyn     bool
	boundedH      float32
	inline        bool
}

type readerMountKey struct {
	ext parser.Extensions

	themeEpoch       uint64
	revealStopEpoch  uint64
	nativeRev        uint64
	hasCustomCode    bool
	frontmatterBuilt bool
}

func (v *readerViewState) joinSelectedTexts(parts []ui.SelectedText) string {
	if v.flow != nil {
		text, _ := nativemd.CopyData(parts).Read(transfer.Text)
		return string(text)
	}
	// A single native view owns its own copy handler. Its fence body can
	// span several selected text nodes, each ending before a line break.
	var previous ui.Element
	var b strings.Builder
	for _, pt := range parts {
		runes := []rune(pt.Text)
		lo := max(0, min(pt.Start, pt.End))
		hi := min(len(runes), max(pt.Start, pt.End))
		if hi <= lo {
			continue
		}
		var body ui.Element
		if len(parts) > 1 {
			y := pt.Element.LayoutBounds().Center().Y
			for el := range v.codeBodies {
				if r := el.LayoutBounds(); y >= r.Y && y < r.Y+r.H {
					body = el
					break
				}
			}
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
			if body == (ui.Element{}) || body != previous {
				b.WriteByte('\n')
			}
		}
		previous = body
		b.WriteString(string(runes[lo:hi]))
	}
	return b.String()
}

type readerHandoff struct {
	visible, successor ui.Reader[bool]
	reopen             bool
}

func (h *readerHandoff) waiting() bool {
	return h != nil && h.visible != nil
}

// hasNativeFrontmatterBuilder reports whether EnableFrontmatter has been called
// on src. Native markdown.Options exposes EnableFrontmatter only as a mutator
// while keeping its renderer callback unexported, and parser.ExtFrontmatter can
// be enabled independently without installing the native frontmatter block.
func hasNativeFrontmatterBuilder(src *nativemd.Options) bool {
	if src == nil {
		return false
	}
	f := reflect.ValueOf(src).Elem().FieldByName("frontmatter")
	return f.IsValid() && f.Kind() == reflect.Func && !f.IsNil()
}

func cloneNativeOptions(src *nativemd.Options) *nativemd.Options {
	if src == nil {
		return &nativemd.Options{}
	}
	// Options holds a private concurrent cache that must not be copied.
	dst := &nativemd.Options{
		Menu:               src.Menu,
		PreserveLineBreaks: src.PreserveLineBreaks,
		Theme:              src.Theme,
		Extensions:         src.Extensions,
		OnLink:             src.OnLink,
		LinkMenu:           src.LinkMenu,
		Preview:            src.Preview,
		LinkIcon:           src.LinkIcon,
		LinkColor:          src.LinkColor,
		OnTask:             src.OnTask,
		Resolve:            src.Resolve,
		CodeLink:           src.CodeLink,
		Anchor:             src.Anchor,
		AnchorBlock:        src.AnchorBlock,
		LoadImage:          src.LoadImage,
		CodeBlock:          src.CodeBlock,
		Code:               src.Code,
		WrapCode:           src.WrapCode,
		Math:               src.Math,
		InlineMath:         src.InlineMath,
		HTML:               src.HTML,
		Block:              src.Block,
		Reveal:             src.Reveal,
		ShareSelection:     src.ShareSelection,
	}
	if hasNativeFrontmatterBuilder(src) {
		dst.EnableFrontmatter()
		dst.Extensions = src.Extensions
	}
	return dst
}

// A pane can paint several widths before the posted update runs.
// Keep any movement across the batch, even if its last paint comes
// back to the width measured in the preceding batch.
type readerWidthSample struct {
	previous, latest float32
	moving           bool
}

func (s *readerWidthSample) observe(w float32, pending bool) {
	if !pending {
		s.previous, s.moving = s.latest, false
	}
	s.latest = w
	s.moving = s.moving || math.Abs(float64(w-s.previous)) > 0.5
}

// readerWidth publishes root's painted width after layout so the first pass
// uses the window estimate while preserving the last usable width across
// hidden frames.
func readerWidth(root ui.Element, flow *FlowLayout) ui.Reader[float32] {
	c := ui.Current()
	width := ui.NewSignal(float32(0)).OwnedWrite()
	probe, ok := paintutil.PassiveLeaf(root, paintutil.ProbeStyle)
	if !ok {
		return width
	}
	var sample readerWidthSample
	queued := false
	changed := func() bool {
		return sample.latest > 0 && math.Abs(float64(sample.latest-width.Peek())) > 0.5
	}
	publish := func() {
		queued = false
		if !root.Valid() || !changed() {
			return
		}
		// Changing the column limit remounts every visible section.
		// Fit immediately on first layout, then wait for matching widths
		// across frames so a moving pane doesn't keep rebuilding tables.
		if flow != nil && flow.sizes != nil && width.Peek() > 0 && sample.moving {
			probe.Repaint()
			return
		}
		width.Set(sample.latest)
	}
	probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
		if !root.Valid() {
			return
		}
		sample.observe(root.Bounds().W, queued)
		if !queued && changed() {
			queued = true
			c.Post(publish)
		}
	})
	return width
}

func selectedTexts(el ui.Element) (parts []ui.SelectedText) {
	readers.Untrack(func() { parts = el.SelectedTexts() })
	return parts
}
