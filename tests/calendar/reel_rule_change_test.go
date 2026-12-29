package calendar_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

// Only the old rules switch back to UTC-4 the following March.
func reelRules(t *testing.T, old bool) *time.Location {
	b := make([]byte, 44)
	copy(b, "TZif")
	b[35], b[39], b[43] = 1, 2, 8

	push := func(n int64) {
		b = binary.BigEndian.AppendUint32(b, uint32(n))
	}

	push(time.Date(2024, 10, 6, 4, 0, 0, 0, time.UTC).Unix())

	if old {
		b[35] = 2
		push(time.Date(2025, 3, 23, 3, 0, 0, 0, time.UTC).Unix())
		b = append(b, 1, 0)
	} else {
		b = append(b, 1)
	}

	push(-4 * 3600)
	b = append(b, 0, 0)
	push(-3 * 3600)
	b = append(b, 0, 4)
	b = append(b, "-04\x00-03\x00"...)

	loc, err := time.LoadLocationFromTZData("Test/Seasonal", b)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestReelEscapeAfterRuleChange(t *testing.T) {
	old, next := reelRules(t, true), reelRules(t, false)
	val := ui.NewSignal(time.Date(2024, 6, 15, 10, 0, 0, 0, old))

	var st calendar.DateReelState
	var calls []time.Time

	h := testkit.New(t, func() {
		calendar.DateReel(&st, val, calendar.DateReelOptions{
			Layout: calendar.DateReelCalendar,
			Clock:  calendar.DateReelClock24,
			Today:  val.Get,
			OnConfirm: func(d time.Time) {
				if val.Peek() != d {
					t.Error("callback saw stale value")
				}
				calls = append(calls, d)
			},
		})
	}, testkit.WithSize(540, 520), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	h.Frame()

	if err := h.Focus("Year"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyDown)

	if d := st.Draft(); d.Year() != 2025 || d.Hour() != 10 {
		t.Fatal(d)
	}

	p := h.MustAccessByRole(ui.RoleStepper, "Year").Bounds.Center()
	h.Press(p, 0)
	h.MoveTo(ui.Point{X: p.X, Y: p.Y + 42})

	if d := st.Draft(); d.Year() != 2024 || d.Hour() != 10 {
		t.Fatal(d)
	}

	val.Set(val.Peek().In(next))
	h.Frame()

	h.Key(0, ui.KeyEscape)
	h.Release(ui.Point{X: p.X, Y: p.Y + 42})

	want := time.Date(2025, 6, 15, 10, 0, 0, 0, next)
	restored := st.Draft()

	if len(calls) != 0 || val.Peek().Year() != 2024 {
		t.Fatal("early commit")
	}

	h.Key(0, ui.KeyEnter)

	if !restored.Equal(want) ||
		!val.Peek().Equal(want) ||
		len(calls) != 1 ||
		!calls[0].Equal(want) {
		t.Fatalf("Escape=%v value=%v calls=%v want=%v",
			restored, val.Peek(), calls, want)
	}
}

func TestReelTypeaheadAfterRuleChange(t *testing.T) {
	old, next := reelRules(t, true), reelRules(t, false)
	val := ui.NewSignal(time.Date(2024, 6, 15, 10, 0, 0, 0, old))
	var st calendar.DateReelState
	h := testkit.New(t, func() {
		calendar.DateReel(&st, val, calendar.DateReelOptions{
			Layout: calendar.DateReelCalendar, Clock: calendar.DateReelClock24, Today: val.Get,
		})
	}, testkit.WithSize(540, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Year")
	h.Key(0, ui.KeyDown)
	h.Type("202")
	if d := st.Draft(); d.Year() != 2020 || d.Hour() != 10 {
		t.Fatalf("preview=%v", d)
	}
	val.Set(val.Peek().In(next))
	h.Frame()
	h.Type("5")
	h.Key(0, ui.KeyEnter)
	if d := val.Peek(); d != time.Date(2025, 6, 15, 10, 0, 0, 0, next) {
		t.Fatalf("committed %v", d)
	}
}
