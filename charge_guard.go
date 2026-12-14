package shop

import "sync"

type ChargeGuard struct {
	mu      sync.Mutex
	charged bool
}

func (g *ChargeGuard) Charge() bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.charged {
		return false
	}

	g.charged = true
	return true
}
