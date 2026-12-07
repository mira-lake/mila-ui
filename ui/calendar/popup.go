package calendar

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

var calendarPopupKeyGen atomic.Uint64

type calendarPopupOwner struct {
	owner any
	key   string
}

func datePopupKey(host ui.Element, prefix string, anchorID uint64, owner any) string {
	track := ui.Local(host, "date-popup-owner", func() calendarPopupOwner { return calendarPopupOwner{} })
	if track.owner != owner || track.key == "" {
		track.owner = owner
		track.key = prefix + strconv.FormatUint(calendarPopupKeyGen.Add(1), 10)
	}
	return track.key + "-" + strconv.FormatUint(anchorID, 10)
}
