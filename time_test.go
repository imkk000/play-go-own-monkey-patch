package patcher

import (
	"testing"
	"time"
)

func TestTimeNow(t *testing.T) {
	t.Error(GetTimeNow())

	hook(time.Now, func() time.Time {
		return time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	})
	t.Error(GetTimeNow())

	hook(time.Now, func() time.Time {
		return time.Date(2027, time.January, 1, 0, 0, 0, 0, time.Local)
	})
	t.Error(GetTimeNow())
}
