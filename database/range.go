package database

import (
	"math"
	"time"
)

type TimeRange [2]time.Time

func AllTimeRange() [2]time.Time {
	return [2]time.Time{
		time.UnixMilli(0),
		time.UnixMilli(math.MaxInt64),
	}
}
