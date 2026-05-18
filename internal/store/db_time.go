package store

import "time"

func FormatDBTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func ParseDBTime(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", value)
}
