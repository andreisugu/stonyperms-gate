package command

import (
	"testing"
	"time"
)

func TestVerboseChatLimiterThrottlesFloodAndReportsSuppressed(t *testing.T) {
	limiter := newVerboseChatLimiter(3)
	t0 := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

	for i := 0; i < 3; i++ {
		emit, suppressed := limiter.allow(t0.Add(time.Duration(i) * 10 * time.Millisecond))
		if !emit || suppressed != 0 {
			t.Fatalf("call %d: got emit=%v suppressed=%d, want true, 0", i, emit, suppressed)
		}
	}
	for i := 0; i < 5; i++ {
		emit, suppressed := limiter.allow(t0.Add(200 * time.Millisecond))
		if emit || suppressed != 0 {
			t.Fatalf("flood call %d: got emit=%v suppressed=%d, want false, 0", i, emit, suppressed)
		}
	}

	// Next window emits and reports the 5 suppressed checks.
	emit, suppressed := limiter.allow(t0.Add(time.Second))
	if !emit || suppressed != 5 {
		t.Fatalf("next window: got emit=%v suppressed=%d, want true, 5", emit, suppressed)
	}
}
