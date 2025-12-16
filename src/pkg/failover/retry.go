package failover

import (
	"math"
	"time"
)

// https://go-patterns.dev/stability/retry
func Retry(operation func() error, maxRetries int, baseDelay time.Duration) error {
	var err error

	for try := 0; try <= maxRetries; try++ {
		if err = operation(); err == nil {
			return nil
		}

		if try == maxRetries {
			break
		}

		delay := time.Duration(float64(baseDelay) * math.Pow(2, float64(try)))

		<-time.After(delay)
	}

	return err
}
