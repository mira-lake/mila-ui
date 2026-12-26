package modelpicker

import (
	"strconv"
)

// key names an execution control for the State mounted in this build.
func (s *State) key(name string) string {
	return "exec" + strconv.FormatUint(max(s.keyGen, 1), 10) + "-" + name
}
