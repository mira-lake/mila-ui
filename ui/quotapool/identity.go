package quotapool

import "github.com/mira-lake/mila-ui/internal/uikernel/metercore"

func resolveRailPoolsInto(local *railLocal, pools []Pool) ([]metercore.ResolvedRailPool, []Pool) {
	local.poolBuf = append(local.poolBuf[:0], pools...)
	clear(local.poolBuf[len(pools):cap(local.poolBuf)])
	local.inputBuf = local.inputBuf[:0]
	for i := range local.poolBuf {
		local.inputBuf = append(local.inputBuf, metercore.RailPoolInput{
			ID:       local.poolBuf[i].ID,
			Disabled: local.poolBuf[i].Disabled,
		})
	}
	local.resolvedBuf, local.reservedMap = metercore.ResolveRailPools(local.resolvedBuf, local.reservedMap, local.inputBuf)
	return local.resolvedBuf, local.poolBuf
}

func (s *RailState) owns(key metercore.RailSource) bool {
	return s.sel.Owns(s.OpenID, key)
}

// reconcileOpen updates the public ID of a retained source, or closes the
// card if its source is unavailable. Retirement also drops the exit layer.
func (s *RailState) reconcileOpen(rows []metercore.ResolvedRailPool, o RailOptions, disabled bool) bool {
	res := s.sel.ReconcileOpen(&s.OpenID, &s.Pinned, rows, o.OpenOnHover, disabled)
	if res.ResetTimers {
		s.hoverDwell.Reset()
		s.leaveGrace.Reset()
	}
	if res.OpenChanged && o.OnOpenChange != nil {
		o.OnOpenChange(s.OpenID, s.Pinned)
	}
	return res.Retired
}
