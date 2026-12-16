package internaltest_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

type captureTB struct {
	testing.TB
	errors []string
	fatals []string
}

type fatalAbort struct{}

func (c *captureTB) Helper() {}

func (c *captureTB) Errorf(format string, args ...any) {
	c.errors = append(c.errors, fmt.Sprintf(format, args...))
}

func (c *captureTB) Fatal(args ...any) {
	c.fatals = append(c.fatals, fmt.Sprint(args...))
	panic(fatalAbort{})
}

func TestAssertCleanPassesAndReportsViolations(t *testing.T) {
	ui.TakeTurn(t)
	val := ui.NewSignal("ok")
	clean := ui.NewTester(func() {
		ui.Text(val)
	}, 80, 40)
	defer clean.Close()
	internaltest.AssertClean(t, clean)

	capTB := &captureTB{TB: t}
	dirtySig := ui.NewSignal("x")
	show := ui.NewSignal(true)
	var leaked *ui.Memo[int]
	dirty := ui.NewTester(func() {
		_ = dirtySig.Get()
		ui.Effect(func() {})
		ui.Show(show, func() {
			leaked = ui.NewMemo(func() int { return len(dirtySig.Get()) })
			ui.Text("inner")
		})
	}, 80, 40)
	defer dirty.Close()
	show.Set(false)
	dirty.Frame()
	_ = leaked.Peek()

	internaltest.AssertClean(capTB, dirty)
	joined := strings.Join(capTB.errors, "\n")
	for _, want := range []string{"untracked signal reads", "static effects", "disposed memos"} {
		if !strings.Contains(joined, want) {
			t.Errorf("AssertClean errors missing %q:\n%s", want, joined)
		}
	}

	nilTB := &captureTB{TB: t}
	aborted := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(fatalAbort); ok {
					aborted = true
					return
				}
				panic(r)
			}
		}()
		internaltest.AssertClean(nilTB, nil)
	}()
	if !aborted {
		t.Fatal("AssertClean(nil) did not fail")
	}
}

func TestGeometryClickAndSnapshotHelpers(t *testing.T) {
	ui.TakeTurn(t)
	center := internaltest.RectCenter(ui.Rect{X: 10, Y: 20, W: 30, H: 40})
	if center != (ui.Point{X: 25, Y: 40}) {
		t.Fatalf("RectCenter = %+v, want (25, 40)", center)
	}

	bg := ui.NewSignal(s.Hex("#112233"))
	clicks := 0
	var btn ui.Element
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(bg)).Children(func() {
			btn = ui.Button("Tap").Style(s.Size(60, 24)).OnClick(func() { clicks++ })
		})
	}, 100, 60)
	defer tt.Close()

	internaltest.ClickRect(tt, btn.Bounds())
	if clicks != 1 {
		t.Fatalf("ClickRect clicks = %d, want 1", clicks)
	}

	snap1 := internaltest.SnapshotRGBA(tt)
	bg.Set(s.Hex("#aa4422"))
	tt.Frame()
	snap2 := internaltest.SnapshotRGBA(tt)
	if snap1.RGBAAt(90, 50) == snap2.RGBAAt(90, 50) {
		t.Fatal("SnapshotRGBA did not isolate frames across background change")
	}

	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	cp := internaltest.CloneRGBA(src)
	cp.SetRGBA(0, 0, color.RGBA{R: 9, G: 9, B: 9, A: 255})
	if src.RGBAAt(0, 0).R != 1 {
		t.Fatal("CloneRGBA mutated source backing slice")
	}
	if internaltest.CloneRGBA(nil) != nil || internaltest.SnapshotRGBA(nil) != nil {
		t.Fatal("nil image/tester helpers did not return nil")
	}
	internaltest.AssertClean(t, tt)
}
