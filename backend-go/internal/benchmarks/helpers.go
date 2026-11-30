package benchmarks

import (
	"context"
	"time"
)

// timeoutContext returns a context that expires after the given seconds.
func timeoutContext(seconds time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), seconds)
}

// timeSecondsConst is a convenience for 6-second verifier timeouts.
func timeSecondsConst() time.Duration {
	return 6 * time.Second
}
