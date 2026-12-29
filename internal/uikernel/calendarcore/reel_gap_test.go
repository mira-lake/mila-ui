package calendarcore

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestReelGapOnZeroInstantDay(t *testing.T) {
	// A TZif v2 table skips 01:00 to 02:00 on the first day of year one.
	header := make([]byte, 44)
	copy(header, "TZif2")
	header[39], header[43] = 1, 4
	data := append(header, make([]byte, 6)...)
	data = append(data, "UTC\x00"...)
	header[35], header[39], header[43] = 1, 2, 8
	data = append(data, header...)
	data = binary.BigEndian.AppendUint64(data, uint64(time.Time{}.Add(time.Hour).Unix()))
	data = append(data, 1, 0, 0, 0, 0, 0, 0, 0, 0, 14, 16, 1, 4)
	data = append(data, "UTC\x00DST\x00\n\n"...)
	loc, err := time.LoadLocationFromTZData("Gap", data)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Time{}.In(loc)
	got, ok := momentOnCivilDay(day, day, 1, 30, 5, loc)
	if !ok || got != time.Date(1, 1, 1, 2, 0, 0, 0, loc) {
		t.Fatalf("gap resolved to %v, ok=%v", got, ok)
	}
}
