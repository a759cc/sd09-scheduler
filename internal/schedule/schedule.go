package schedule

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const EveryPrefix = "@every"

func ParseEvery(rule string) (time.Duration, error) {
	fields := strings.Fields(rule)
	if len(fields) != 2 || fields[0] != EveryPrefix {
		return 0, fmt.Errorf("schedule rule must use %q format", EveryPrefix)
	}

	value := fields[1]
	if !strings.HasSuffix(value, "s") && !strings.HasSuffix(value, "m") {
		return 0, errors.New("schedule duration must use seconds or minutes")
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid schedule duration: %w", err)
	}

	if duration <= 0 {
		return 0, errors.New("schedule duration must be greater than zero")
	}

	return duration, nil
}

func NextRunAt(now time.Time, interval time.Duration) time.Time {
	return now.Add(interval)
}
