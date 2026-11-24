package radiocard_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The ring occupies the existing top edge; dots and focus outlines are outside
// this narrow band. Read the actual software rendering, not an animation model.
func radioRingCenter(t *testing.T, tt *ui.Tester, card ui.Rect) float64 {
	t.Helper()
	img := tt.Image()
	sum, count := 0.0, 0
	for y := int(card.Y); y < int(card.Y)+5; y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if int(p.B) > int(p.R)+45 && int(p.B) > int(p.G)+30 {
				sum += float64(x)
				count++
			}
		}
	}
	if count == 0 {
		t.Fatal("no selection ring on the card's top edge")
	}
	return sum / float64(count)
}

func radioMotionBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleRadio, label)
	if !ok {
		t.Fatalf("missing radio %s", label)
	}
	return info.Bounds
}

func saveRadioMotionFrame(t *testing.T, name string, img image.Image) {
	t.Helper()
	dir := os.Getenv("MILA_RADIO_MOTION_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, img)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestRadioCardsSharedRingTravelInterruptionResizeAndRest(t *testing.T) {
	selected := "a"
	reduced, hidden := false, false
	options := []radiocard.RadioCardOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma", Description: "A taller option with a useful explanation."}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("cards")
			ui.Column(c).FillWidth().Hidden(hidden).Children(func() {
				radiocard.RadioCards(c, &selected, options, radiocard.RadioCardsOptions{Label: "Motion", ReduceMotion: reduced})
			})
		})
	}, 720, 350)
	a, b, c := radioMotionBounds(t, tt, "Alpha"), radioMotionBounds(t, tt, "Beta"), radioMotionBounds(t, tt, "Gamma")
	start := radioRingCenter(t, tt, a)
	if math.Abs(start-float64(a.X+a.W/2)) > 2 {
		t.Fatalf("settled ring is not on the accepted edge: %.1f %+v", start, a)
	}
	if tt.FramePending() {
		t.Fatal("initial selection animates on mount")
	}
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if selected != "b" {
		t.Fatal("decoration intercepted selection")
	}
	atZero := radioRingCenter(t, tt, a)
	if math.Abs(atZero-start) > 2 {
		t.Fatalf("ring jumped to new card instead of starting at the old: %.1f -> %.1f", start, atZero)
	}
	saveRadioMotionFrame(t, "ring-000ms", tt.Image())
	tt.Advance(80 * time.Millisecond)
	tt.Frame() // sample the current clock, not the last 60 Hz refresh before it
	middle := radioRingCenter(t, tt, a)
	if middle <= start+5 || middle >= float64(b.X+b.W/2)-5 {
		t.Fatalf("no visible in-between ring: start %.1f middle %.1f target %+v", start, middle, b)
	}
	saveRadioMotionFrame(t, "ring-080ms", tt.Image())
	if err := tt.Click("Gamma"); err != nil {
		t.Fatal(err)
	}
	redirected := radioRingCenter(t, tt, a)
	saveRadioMotionFrame(t, "ring-retarget-000ms", tt.Image())
	if math.Abs(redirected-middle) > 3 {
		t.Fatalf("rapid retarget jumps: %.1f -> %.1f", middle, redirected)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame() // sample the current clock, not the last 60 Hz refresh before it
	saveRadioMotionFrame(t, "ring-retarget-080ms", tt.Image())
	tt.Advance(2 * time.Second)
	end := radioRingCenter(t, tt, c)
	if math.Abs(end-float64(c.X+c.W/2)) > 2 || tt.FramePending() {
		t.Fatalf("spring failed to settle: %.1f target %+v pending %v", end, c, tt.FramePending())
	}
	saveRadioMotionFrame(t, "ring-settled", tt.Image())
	// Traveling back to an earlier sibling must remain over later siblings.
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame() // sample the current clock, not the last 60 Hz refresh before it
	back := radioRingCenter(t, tt, a)
	if back <= start+5 || back >= end-5 {
		t.Fatalf("reverse ring is occluded or jumped: %.1f", back)
	}
	tt.Advance(2 * time.Second)
	if err := tt.Click("Gamma"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)

	tt.SetSize(390, 350)
	c = radioMotionBounds(t, tt, "Gamma")
	if math.Abs(radioRingCenter(t, tt, c)-float64(c.X+c.W/2)) > 2 || tt.FramePending() {
		t.Fatal("window resize replays selection motion")
	}
	// Explicit reduction jumps, retaining native input and checked semantics.
	reduced = true
	tt.Frame()
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	a = radioMotionBounds(t, tt, "Alpha")
	if math.Abs(radioRingCenter(t, tt, a)-float64(a.X+a.W/2)) > 2 || tt.FramePending() {
		t.Fatal("explicit reduced motion did not jump to the target")
	}
	reduced = false
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	b = radioMotionBounds(t, tt, "Beta")
	if math.Abs(radioRingCenter(t, tt, b)-float64(b.X+b.W/2)) > 2 || tt.FramePending() {
		t.Fatal("system reduced motion did not jump")
	}
	hidden = true
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("hidden cards keep requesting frames")
	}
}

func TestRadioCardsRingIsScopedPerNativeGroup(t *testing.T) {
	selected := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Gap(24).Children(func() {
			for i := range 2 {
				c.Key(i)
				radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{{ID: "a", Label: fmt.Sprintf("Alpha %d", i)}, {ID: "b", Label: fmt.Sprintf("Beta %d", i)}}, radiocard.RadioCardsOptions{Label: fmt.Sprintf("Group %d", i)})
			}
		})
	}, 600, 350)
	if err := tt.Click("Beta 0"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame() // sample the current clock, not the last 60 Hz refresh before it
	a := radioMotionBounds(t, tt, "Alpha 0")
	b := radioMotionBounds(t, tt, "Alpha 1")
	if math.Abs(radioRingCenter(t, tt, a)-radioRingCenter(t, tt, b)) > 2 {
		t.Fatal("groups binding the same value shared one ring identity")
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("two-group animation failed to rest")
	}
}

func TestRadioCardsListRingInterpolatesUnequalHeights(t *testing.T) {
	selected := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
				{ID: "a", Label: "Short"},
				{ID: "b", Label: "Tall", Description: "First line\nSecond line\nThird line"},
			}, radiocard.RadioCardsOptions{Label: "List", Layout: radiocard.RadioCardsList})
		})
	}, 450, 400)
	a, b := radioMotionBounds(t, tt, "Short"), radioMotionBounds(t, tt, "Tall")
	span := func() (int, int) {
		t.Helper()
		img := tt.Image()
		lo, hi := img.Bounds().Dy(), -1
		for x := int(a.X+a.W) - 3; x < int(a.X+a.W); x++ {
			for y := 0; y < img.Bounds().Dy(); y++ {
				p := img.RGBAAt(x, y)
				if int(p.B) > int(p.R)+45 && int(p.B) > int(p.G)+30 {
					lo = min(lo, y)
					hi = max(hi, y)
				}
			}
		}
		if hi < lo {
			t.Fatal("list ring is missing")
		}
		return lo, hi
	}
	firstLo, firstHi := span()
	if err := tt.Click("Tall"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	middleLo, middleHi := span()
	saveRadioMotionFrame(t, "list-ring-080ms", tt.Image())
	tt.Advance(2 * time.Second)
	finalLo, finalHi := span()
	if !(firstLo < middleLo && middleLo < finalLo && firstHi-firstLo < middleHi-middleLo && middleHi-middleLo < finalHi-finalLo) {
		t.Fatalf("ring did not move and resize between unequal list cards: %d..%d -> %d..%d -> %d..%d; cards %+v %+v", firstLo, firstHi, middleLo, middleHi, finalLo, finalHi, a, b)
	}
	if tt.FramePending() {
		t.Fatal("list motion never settles")
	}
}

func TestRadioCardsSettledSelectionRingMatchesCardRadius(t *testing.T) {
	selected := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("cards")
			radiocard.RadioCards(c, &selected, []radiocard.RadioCardOption{
				{ID: "a", Label: "Alpha", Description: "First"},
				{ID: "b", Label: "Beta", Description: "Second"},
			}, radiocard.RadioCardsOptions{Label: "Radius check"})
		})
	}, 480, 200)
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("selection ring failed to settle")
	}
	card := radioMotionBounds(t, tt, "Beta")
	img := tt.Image()
	isRing := func(x, y int) bool {
		p := img.RGBAAt(x, y)
		return int(p.B) > int(p.R)+40 && int(p.B) > int(p.G)+25
	}
	// Verify all four sides carry the settled ring at card bounds.
	midX, midY := int(card.X+card.W/2), int(card.Y+card.H/2)
	for _, pt := range [][2]int{
		{midX, int(card.Y)},
		{midX, int(card.Y+card.H) - 1},
		{int(card.X), midY},
		{int(card.X+card.W) - 1, midY},
	} {
		if !isRing(pt[0], pt[1]) {
			t.Fatalf("missing settled ring on card perimeter at (%d,%d): %v (card=%+v)", pt[0], pt[1], img.RGBAAt(pt[0], pt[1]), card)
		}
	}
	// With RadiusCard (5 DIP) matched between card and moving ring, the stroke
	// reaches (dx=4, dy=0) at each corner, whereas an unmigrated RadiusPanel (8)
	// ring bends away before dx=4 and leaves the outer corner unpainted.
	x0, y0 := int(card.X), int(card.Y)
	x1, y1 := int(card.X+card.W)-1, int(card.Y+card.H)-1
	for _, pt := range [][2]int{
		{x0 + 4, y0},
		{x1 - 4, y0},
		{x0 + 4, y1},
		{x1 - 4, y1},
	} {
		if !isRing(pt[0], pt[1]) {
			t.Errorf("corner (%d,%d) misses RadiusCard ring alignment: got %v (card=%+v)", pt[0], pt[1], img.RGBAAt(pt[0], pt[1]), card)
		}
	}
}
