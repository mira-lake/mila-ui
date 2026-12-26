package recordercore

import (
	"strconv"
	"time"
)

func elapsedSeconds(elapsed time.Duration) int64 {
	if elapsed <= 0 {
		return 0
	}
	return int64(elapsed / time.Second)
}

// appendElapsed appends a "M:SS" elapsed-time reading to dst.
// It allocates only if dst lacks capacity. Negative durations clamp to "0:00".
func appendElapsed(dst []byte, elapsed time.Duration) []byte {
	secs := elapsedSeconds(elapsed)
	mins := secs / 60
	rem := secs % 60
	dst = strconv.AppendInt(dst, mins, 10)
	dst = append(dst, ':', byte('0'+rem/10), byte('0'+rem%10))
	return dst
}

// elapsedCache caches the formatted "M:SS" string for the most recent whole
// second so repeated frames within the same second allocate zero strings.
type elapsedCache struct {
	valid   bool
	seconds int64
	text    string
}

func (e *elapsedCache) format(elapsed time.Duration) string {
	secs := elapsedSeconds(elapsed)
	if e.valid && e.seconds == secs {
		return e.text
	}
	var buf [32]byte
	out := appendElapsed(buf[:0], elapsed)
	e.seconds = secs
	e.valid = true
	e.text = string(out)
	return e.text
}

func (e *elapsedCache) reset() {
	e.valid = false
	e.seconds = 0
	e.text = ""
}
