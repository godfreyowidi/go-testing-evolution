package shop

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestChargeGuardAllowsOnlyOneCharge(t *testing.T) {
	guard := &ChargeGuard{}

	const workers = 100

	var ready sync.WaitGroup
	var finished sync.WaitGroup
	var successfulCharges atomic.Int32

	start := make(chan struct{})

	ready.Add(workers)
	finished.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer finished.Done()

			ready.Done()
			<-start

			if guard.Charge() {
				successfulCharges.Add(1)
			}
		}()
	}

	// Wait until every goroutine is ready.
	ready.Wait()

	// Release all goroutines together.
	close(start)

	finished.Wait()

	got := successfulCharges.Load()

	if got != 1 {
		t.Fatalf(
			"expected exactly 1 successful charge, got %d",
			got,
		)
	}
}
