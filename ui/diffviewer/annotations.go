package diffviewer

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// In a read-only split comparison, the empty side of a file has no
// addressable text row. Keep its line-zero notes below the native viewport
// without adding a line to either buffer or changing the comparison.
func (v *viewer) fileNotes(input ui.Element) {
	d := v.d
	notes := ui.NewMemoFunc(func() *[]editor.DiffAnnotation {
		cfg := v.config.Get()
		if d.RenderAnnotation == nil || cfg.editable || cfg.layout != editor.DiffSplit || len(d.Annotations) == 0 {
			return new([]editor.DiffAnnotation)
		}
		ob := v.observed.Get()
		if ob.empty || ob.comparing {
			return new([]editor.DiffAnnotation)
		}
		var out []editor.DiffAnnotation
		for _, a := range d.Annotations {
			if a.Line == 0 && a.Height > 0 && (a.Side == editor.DiffOld && ob.old.Len() == 0 || a.Side == editor.DiffNew && ob.new.Len() == 0) {
				out = append(out, a)
			}
		}
		return &out
	}, func(a, b *[]editor.DiffAnnotation) bool { return sameDiffAnnotations(*a, *b) })
	ui.Dynamic(func() {
		items := *notes.Get()
		if len(items) == 0 {
			v.notes = ui.Element{}
			return
		}
		// Only one side can be empty in a non-empty comparison.
		p := &fileNoteLayout{viewer: v, input: input, side: items[0].Side}
		for _, a := range items {
			p.height += a.Height
		}
		host := ui.Box().Style(s.Width(s.Fill), s.Height(p.height), s.Shrink(0)).Placer(p)
		v.notes = host
		host.Children(func() {
			p.column = ui.Column()
			p.column.Children(func() {
				for _, a := range items {
					ui.Column().Style(s.Width(s.Fill), s.Height(a.Height), s.Shrink(0), s.Overflow(s.Clip)).Children(func() { d.RenderAnnotation(a) })
				}
			})
		})
		var (
			lastCfgGen uint64
			lastAppGen uint64
			lastDigits int
			watchGen   uint64
		)
		readers.WatchUint64(func() uint64 {
			cfgGen := v.config.Get().gen
			appGen := v.app.Get().gen
			ob := v.observed.Get()
			digits := diffviewercore.GutterDigits(max(ob.old.LineCount(), ob.new.LineCount()))
			if cfgGen != lastCfgGen || appGen != lastAppGen || digits != lastDigits {
				lastCfgGen, lastAppGen, lastDigits = cfgGen, appGen, digits
				watchGen++
			}
			return watchGen
		}, func(_, _ uint64) { host.Relayout() })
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
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	switch ak := a.(type) {
	case string:
		bk, ok := b.(string)
		return ok && ak == bk
	case int:
		bk, ok := b.(int)
		return ok && ak == bk
	case int64:
		bk, ok := b.(int64)
		return ok && ak == bk
	case uint64:
		bk, ok := b.(uint64)
		return ok && ak == bk
	case uint:
		bk, ok := b.(uint)
		return ok && ak == bk
	case int32:
		bk, ok := b.(int32)
		return ok && ak == bk
	case uint32:
		bk, ok := b.(uint32)
		return ok && ak == bk
	case bool:
		bk, ok := b.(bool)
		return ok && ak == bk
	default:
		return reflect.DeepEqual(a, b)
	}
}

// Native panes have physical positions even inside an RTL container.
// Place the existing note column without changing its reading direction.
type fileNoteLayout struct {
	*viewer
	input, column ui.Element
	side          editor.DiffSide
	height        float32
}

// ContentSize reserves the note height and lets the split view supply the width.
func (p *fileNoteLayout) ContentSize() (float32, float32) { return 0, p.height }

// Place aligns the note column with the physical pane of its editor.
func (p *fileNoteLayout) Place(w, h float32) {
	d := p.d
	char := p.c.ShapeText("0", codechrome.EditorFontAttr(d.Font), 0).Width
	pane := p.splitPanes(w, char, d.SplitPercent, p.app.Peek().face.Theme.ScrollbarStyle.TrackWidth)
	// The native split is computed before its editors measure the gutter.
	// If the minimum applies, let them share the width once more with the
	// measured text inset during this same layout.
	if d.SplitPercent > 0 && pane.OldW != min(d.SplitPercent, 100)/100*max(w-1, 0) {
		p.input.Relayout()
	}
	if p.side == editor.DiffOld {
		p.column.Place(pane.OldX, 0, pane.OldW, h)
	} else {
		p.column.Place(pane.NewX, 0, pane.NewW, h)
	}
}
