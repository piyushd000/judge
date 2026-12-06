package benchmarks

import (
	"context"
	"time"
)

// verifierTimeout is the wall-clock limit for one verification run
// (larger than the old 6*6=36s accidental value, and explicit).
const verifierTimeout = 30 * time.Second

// timeoutContext returns a context that expires after the given duration.
func timeoutContext(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}
