package schedule

import (
	"testing"
	"time"
)

func TestParseEveryAcceptsSeconds(t *testing.T) {
	got, err := ParseEvery("@every 10s")
	if err != nil {
		t.Fatalf("expected valid seconds rule, got error: %v", err)
	}

	if got != 10*time.Second {
		t.Fatalf("expected 10 seconds, got %v", got)
	}
}

func TestParseEveryAcceptsMinutes(t *testing.T) {
	got, err := ParseEvery("@every 1m")
	if err != nil {
		t.Fatalf("expected valid minutes rule, got error: %v", err)
	}

	if got != time.Minute {
		t.Fatalf("expected 1 minute, got %v", got)
	}
}

func TestParseEveryRejectsInvalidRules(t *testing.T) {
	tests := []string{
		"",
		"every 10s",
		"@every",
		"@every 0s",
		"@every -1s",
		"@every 1h",
		"@daily 10s",
		"@every abc",
	}

	for _, rule := range tests {
		t.Run(rule, func(t *testing.T) {
			if _, err := ParseEvery(rule); err == nil {
				t.Fatalf("expected rule %q to be rejected", rule)
			}
		})
	}
}

func TestNextRunAt(t *testing.T) {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)

	got := NextRunAt(now, 10*time.Second)
	want := time.Date(2026, 5, 23, 12, 0, 10, 0, time.UTC)

	if !got.Equal(want) {
		t.Fatalf("expected next run at %v, got %v", want, got)
	}
}
