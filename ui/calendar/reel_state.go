package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
)

func (st *DateReelState) ensureSignals() {
	if st.rev == nil {
		st.rev = ui.NewSignal(uint64(0)).OwnedWrite()
		st.draftSig = ui.NewSignal(st.core.Draft).OwnedWrite()
	}
}

func (st *DateReelState) publishDraft() {
	if st == nil {
		return
	}
	st.ensureSignals()
	if st.draftSig.Peek() != st.core.Draft {
		st.draftSig.Set(st.core.Draft)
	}
}

func (st *DateReelState) bump() {
	if st == nil {
		return
	}
	st.ensureSignals()
	st.publishDraft()
	st.rev.Set(st.rev.Peek() + 1)
}

func (st *DateReelState) version() uint64 {
	if st == nil {
		return 0
	}
	st.ensureSignals()
	return st.rev.Get()
}

func newReelDomain(c *ui.Context, now time.Time, layout DateReelLayout, clock DateReelClock, constraints DateConstraints, minuteStep int) calendarcore.ReelDomain {
	return calendarcore.NewReelDomain(
		now,
		calendarcore.ReelLayout(layout),
		toCoreConstraints(constraints),
		resolveTwentyFourHour(c, clock),
		isReelYMDLocale(reelLocale(c)),
		minuteStep,
	)
}

func (st *DateReelState) update(value, now time.Time, p calendarcore.ReelDomain, unavailable, readOnly, reduced bool, focusedCol func() int) bool {
	valid, _, _ := st.core.Update(value, now, p, unavailable, readOnly, reduced, focusedCol)
	st.publishDraft()
	return valid
}

func (st *DateReelState) reset(value, now time.Time, p calendarcore.ReelDomain, reduced bool) {
	st.core.Reset(value, now, p, reduced)
	st.bump()
}

func (st *DateReelState) detach() {
	if st == nil {
		return
	}
	st.core.Detach()
	st.bump()
}
