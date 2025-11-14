package portkeyai

import (
	"math"
	"time"
)

// calculateBackoff calculates the backoff duration using exponential backoff with jitter.
func calculateBackoff(attempt int, baseDelay, maxDelay int64) time.Duration {
	// Exponential backoff: baseDelay * 2^attempt
	backoff := float64(baseDelay) * math.Pow(2, float64(attempt))

	// Cap at max delay
	if backoff > float64(maxDelay) {
		backoff = float64(maxDelay)
	}

	// Add jitter (±25% randomization)
	// This helps prevent thundering herd when multiple clients retry simultaneously
	jitter := backoff * 0.25
	backoffWithJitter := backoff - jitter + (jitter * 2 * float64(time.Now().UnixNano()%100) / 100.0)

	return time.Duration(backoffWithJitter) * time.Millisecond
}

// waitFor returns a channel that closes after the specified duration.
// This is a helper for select statements with context cancellation.
func waitFor(duration time.Duration) <-chan time.Time {
	return time.After(duration)
}
