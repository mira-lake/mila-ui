package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBindViewportClipAsymmetricLTRAndRTL(t *testing.T) {
	for _, tc := range []struct {
		name            string
		rtl             bool
		wantBeforeLeft  bool // true = focusable, false = clipped
		wantBeforeRight bool
		wantAfterLeft   bool
		wantAfterRight  bool
	}{
		// At shown=0.25 on width=400:
		// LTR: divider at X=100; Before=[0,100] (only left [10,90] visible), After=[100,400] (only right [310,390] visible).
		{"ltr-0.25", false, true, false, false, true},
		// RTL: divider at X=300; Before=[300,400] (only right [310,390] visible), After=[0,300] (only left [10,90] visible).
		{"rtl-0.25", true, false, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := ui.NewSignal[float32](0.25)
			rtlSig := ui.NewSignal(tc.rtl)
			focusLost := 0

			ui.TakeTurn(t)
			tt := ui.NewTester(func() {
				root := ui.Box().Style(s.Size(400, 200))
				rootSize := root.Size()
				root.Children(func() {
					WithViewportClip(&ViewportClipRegion{
						Root:        root,
						RootSize:    rootSize,
						ReadShown:   shown.Get,
						RTL:         rtlSig,
						Leading:     true,
						OnFocusLost: func() { focusLost++ },
					}, func() {
						bL := ui.Button("Before Left").Style(s.Position(s.Absolute), s.Left(10), s.Top(10), s.Size(80, 32))
						BindViewportClip(bL)
						bR := ui.Button("Before Right").Style(s.Position(s.Absolute), s.Left(310), s.Top(10), s.Size(80, 32))
						BindViewportClip(bR)
					})
					WithViewportClip(&ViewportClipRegion{
						Root:        root,
						RootSize:    rootSize,
						ReadShown:   shown.Get,
						RTL:         rtlSig,
						Leading:     false,
						OnFocusLost: func() { focusLost++ },
					}, func() {
						aL := ui.Button("After Left").Style(s.Position(s.Absolute), s.Left(10), s.Top(80), s.Size(80, 32))
						BindViewportClip(aL)
						aR := ui.Button("After Right").Style(s.Position(s.Absolute), s.Left(310), s.Top(80), s.Size(80, 32))
						BindViewportClip(aR)
					})
				})
			}, 400, 200)
			t.Cleanup(func() {
				if got := tt.Untracked(); len(got) > 0 {
					t.Errorf("untracked signal reads: %v", got)
				}
				tt.Close()
			})

			focused := map[string]bool{}
			for range 6 {
				tt.Key(0, ui.KeyTab)
				for _, label := range []string{"Before Left", "Before Right", "After Left", "After Right"} {
					if tt.Focused(label) {
						focused[label] = true
					}
				}
			}
			if focused["Before Left"] != tc.wantBeforeLeft ||
				focused["Before Right"] != tc.wantBeforeRight ||
				focused["After Left"] != tc.wantAfterLeft ||
				focused["After Right"] != tc.wantAfterRight {
				t.Fatalf("focusable set = %v, want BL=%v BR=%v AL=%v AR=%v",
					focused, tc.wantBeforeLeft, tc.wantBeforeRight, tc.wantAfterLeft, tc.wantAfterRight)
			}

			// Focus an exposed button, then clip it out by sliding shown to the opposite extreme.
			target := "Before Left"
			if tc.rtl {
				target = "Before Right"
			}
			for range 6 {
				if tt.Focused(target) {
					break
				}
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused(target) {
				t.Fatalf("could not focus %q", target)
			}
			shown.Set(0)
			tt.Frame()
			if tt.Focused(target) {
				t.Fatalf("%q kept focus after being clipped out", target)
			}
			if focusLost == 0 {
				t.Fatal("OnFocusLost was not invoked when focused control became clipped")
			}
		})
	}
}
