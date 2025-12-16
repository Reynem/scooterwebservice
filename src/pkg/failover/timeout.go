package failover

import (
	"fmt"
	"time"
)

// https://go-patterns.dev/stability/timeout
func Timeout(operation func() error, timeout time.Duration) error {
	resultCh := make(chan error)

	go func() {
		resultCh <- operation()
	}()

	select {
	case err := <-resultCh:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("operation timeout: %dms", timeout.Milliseconds())
	}
}
