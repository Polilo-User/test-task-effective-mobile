package utils

import (
	"time"
)

func ToTimestamp(t string) (timestamp time.Time, err error) {
	timestamp, err = time.Parse("01-2006", t)
	return timestamp, err
}
