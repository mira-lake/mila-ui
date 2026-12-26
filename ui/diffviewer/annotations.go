package diffviewer

import (
	"math"
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// maxSafeAnnotationHeight keeps individual and cumulative layout heights well
// within float32 range so HiDPI scaling and flex arithmetic never overflow to
// infinity or NaN.
const maxSafeAnnotationHeight float32 = 1 << 20

func isValidAnnotationHeight(h float32) bool {
	return h > 0 && h <= math.MaxFloat32
}

// In a read-only split comparison, the empty side of a file has no
// addressable text row. Keep its line-zero notes below the native viewport
// without adding a line to either buffer or changing the comparison.
func (v *viewer) fileNotes(input ui.Element) {
	d := v.d
	fitMode := ui.NewMemo(func() bool { return v.config.Get().fit })
	notes := ui.NewMemoFunc(func() *[]editor.DiffAnnotation {
		cfg := v.config.Get()
		hasRender := d.RenderAnnotation != nil
		if v.preview != nil {
			hasRender = v.preview.renderers.annotation != nil
		}
		if !hasRender || cfg.editable || cfg.layout != editor.DiffSplit || len(d.Annotations) == 0 {
			return new([]editor.DiffAnnotation)
		}
		ob := v.observed.Get()
		if ob.empty || ob.comparing {
			return new([]editor.DiffAnnotation)
		}
		var out []editor.DiffAnnotation
		for _, a := range d.Annotations {
			if a.Line == 0 && isValidAnnotationHeight(a.Height) &&
				(a.Side == editor.DiffOld && ob.old.Len() == 0 || a.Side == editor.DiffNew && ob.new.Len() == 0) {
				if a.Height > maxSafeAnnotationHeight {
					a.Height = maxSafeAnnotationHeight
				}
				out = append(out, a)
			}
		}
		return &out
	}, func(a, b *[]editor.DiffAnnotation) bool { return sameDiffAnnotations(*a, *b) })
	ui.Dynamic(func() {
		items := *notes.Get()
		fit := fitMode.Get()
		if len(items) == 0 {
			v.notes = ui.Element{}
			return
		}
		var total float64
		for _, a := range items {
			total += float64(a.Height)
		}
		if math.IsNaN(total) || math.IsInf(total, 0) || total <= 0 {
			v.notes = ui.Element{}
			return
		}
		var hostH float32
		var scrollNotes bool
		if fit {
			hostH = float32(min(total, float64(maxSafeAnnotationHeight)))
		} else {
			stageH := v.height()
			minCode := min(stageH*0.5, max(float32(72), 3*v.panelLineHeight()))
			maxNotes := max(float32(0), stageH-minCode)
			if !(maxNotes > 0) {
				v.notes = ui.Element{}
				return
			}
			if total > float64(maxNotes) {
				hostH = maxNotes
				scrollNotes = true
			} else {
				hostH = float32(total)
			}
		}
		// Only one side can be empty in a non-empty comparison.
		p := &fileNoteLayout{viewer: v, input: input, side: items[0].Side, height: hostH}
		host := ui.Box().Style(s.Width(s.Fill), s.Height(p.height), s.Shrink(0), s.Overflow(s.Clip)).Placer(p)
		v.notes = host
		host.Children(func() {
			renderItems := func() {
				for _, a := range items {
					ui.Column().Style(s.Width(s.Fill), s.Height(a.Height), s.Shrink(0), s.Overflow(s.Clip)).Children(func() { d.RenderAnnotation(a) })
				}
			}
			if scrollNotes {
				p.column = ui.ScrollView().Style(s.Overflow(s.Clip)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(renderItems)
				})
			} else {
				p.column = ui.Column()
				p.column.Children(renderItems)
			}
		})
		type relayoutKey struct {
			cfgGen uint64
			appGen uint64
			digits int
		}
		readers.WatchChange(func() any {
			ob := v.observed.Get()
			return relayoutKey{
				cfgGen: v.config.Get().gen,
				appGen: v.app.Get().gen,
				digits: diffviewercore.GutterDigits(max(ob.old.LineCount(), ob.new.LineCount())),
			}
		}, func() { host.Relayout() })
	})
}

func sameDiffAnnotations(a, b []editor.DiffAnnotation) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Side != b[i].Side || a[i].Line != b[i].Line || a[i].Height != b[i].Height || !sameAnnotationKey(a[i].Key, b[i].Key) {
			return false
		}
	}
	return true
}

func sameAnnotationKey(a, b any) bool {
	switch a.(type) {
	case nil, string, int, int64, uint64, uint, int32, uint32, bool:
		return a == b
	default:
		return reflect.DeepEqual(a, b)
	}
}

// Native panes have physical positions even inside an RTL container.
// Place the existing note column without changing its reading direction.
type fileNoteLayout struct {
	*viewer
	input, column           ui.Element
	side                    editor.DiffSide
	height                  float32
	relayoutW, relayoutOldW float32
}

// ContentSize reserves the note height and lets the split view supply the width.
func (p *fileNoteLayout) ContentSize() (float32, float32) { return 0, p.height }

// Place aligns the note column with the physical pane of its editor.
func (p *fileNoteLayout) Place(w, h float32) {
	if !p.column.Valid() {
		return
	}
	d := p.d
	char := p.c.ShapeText("0", codechrome.EditorFontAttr(d.Font), 0).Width
	pane := p.splitPanes(w, char, d.SplitPercent, p.app.Peek().face.Theme.ScrollbarStyle.TrackWidth)
	// The native split is computed before its editors measure the gutter.
	// If the minimum applies, let them share the width once more with the
	// measured text inset during this same layout.
	if d.SplitPercent > 0 && pane.OldW != min(d.SplitPercent, 100)/100*max(w-1, 0) &&
		(p.relayoutW != w || p.relayoutOldW != pane.OldW) {
		p.relayoutW, p.relayoutOldW = w, pane.OldW
		p.input.Relayout()
	}
	if p.side == editor.DiffOld {
		p.column.Place(pane.OldX, 0, pane.OldW, h)
	} else {
		p.column.Place(pane.NewX, 0, pane.NewW, h)
	}
}
