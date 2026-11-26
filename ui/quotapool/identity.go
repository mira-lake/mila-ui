package quotapool

import "strconv"

type poolItemKey struct {
	explicit bool
	id       string
	occ      int
}

// The native key of the first anonymous pool is itself zero. Keep its
// presence explicit wherever a source may be absent between builds.
type railSource struct {
	native  poolItemKey
	present bool
}

type resolvedRailPool struct {
	key    railSource
	openID string
	pool   Pool
}

func resolveRailPools(pools []Pool) []resolvedRailPool {
	// Reserve all explicit IDs before assigning aliases. The count also
	// distinguishes successive occurrences of the same explicit ID.
	reserved := make(map[string]int, len(pools))
	for i := range pools {
		if id := pools[i].ID; id != "" {
			reserved[id] = 0
		}
	}
	rows := make([]resolvedRailPool, len(pools))
	for i, pool := range pools {
		id := pool.ID
		key := poolItemKey{explicit: id != "", id: id}
		if id == "" {
			key.occ = i
			id = reserveRailAlias(reserved, "pool-"+strconv.Itoa(i))
		} else {
			key.occ = reserved[id]
			reserved[id]++
			if key.occ > 0 {
				id = reserveRailAlias(reserved, id+"#"+strconv.Itoa(key.occ))
			}
		}
		rows[i] = resolvedRailPool{key: railSource{native: key, present: true}, openID: id, pool: pool}
	}
	return rows
}

func reserveRailAlias(reserved map[string]int, base string) string {
	id := base
	for n := 1; ; n++ {
		if _, used := reserved[id]; !used {
			reserved[id] = 0
			return id
		}
		id = base + "#" + strconv.Itoa(n)
	}
}

func (s *RailState) bindOpen(row *resolvedRailPool) {
	s.openKey, s.boundID, s.OpenID = row.key, row.openID, row.openID
}

func (s *RailState) owns(key railSource) bool {
	return s.openKey == key && s.boundID != "" && s.boundID == s.OpenID
}

func (s *RailState) resolveOpen(rows []resolvedRailPool) *resolvedRailPool {
	if s.OpenID != s.boundID {
		// Open or a direct field edit requests a lookup in this frame's
		// public IDs and retires work belonging to the previous selection.
		id, pinned := s.OpenID, s.Pinned
		s.Close()
		s.OpenID, s.Pinned = id, id != "" && pinned
		for i := range rows {
			if rows[i].openID == id {
				return &rows[i]
			}
		}
	} else if s.OpenID != "" {
		for i := range rows {
			if rows[i].key == s.openKey {
				return &rows[i]
			}
		}
	}
	return nil
}

// reconcileOpen updates the public ID of a retained source, or closes the
// card if its source is unavailable. Retirement also drops the exit layer.
func (s *RailState) reconcileOpen(rows []resolvedRailPool, o RailOptions, disabled bool) bool {
	row := s.resolveOpen(rows)
	prevID := s.OpenID
	switch {
	case disabled:
		s.Close()
	case prevID == "":
		return false
	case row == nil || row.pool.Disabled || !s.Pinned && !o.OpenOnHover:
		s.Close()
	default:
		s.bindOpen(row)
	}
	retired := s.OpenID == ""
	if s.OpenID != prevID && o.OnOpenChange != nil {
		o.OnOpenChange(s.OpenID, s.Pinned)
	}
	return retired
}
