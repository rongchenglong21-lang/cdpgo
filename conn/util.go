package conn

import "time"

func deadlineFromDuration(d time.Duration) time.Time {
	return time.Now().Add(d)
}
