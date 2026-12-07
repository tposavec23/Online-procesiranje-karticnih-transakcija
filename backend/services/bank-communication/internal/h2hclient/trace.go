package h2hclient

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"sync"
)

const stanLimit = 1_000_000 // STAN (DE11) has 6 digits; 999999 rolls over to 000000

// trace numbers the sales of one service instance. It is safe for concurrent use.
type trace struct {
	mu   sync.Mutex
	stan int
}

// newTrace starts at a random STAN, so a restarted service is unlikely to repeat the STANs of its
// previous run, which the bank may still remember.
func newTrace() *trace {
	return &trace{stan: mathrand.IntN(stanLimit)}
}

// nextSTAN returns the next STAN (DE11). The specification requires it to grow by one for every
// sale on the link and not to repeat until it rolls over.
func (t *trace) nextSTAN() string {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.stan = (t.stan + 1) % stanLimit

	return fmt.Sprintf("%06d", t.stan)
}

// newRRN returns a retrieval reference number (DE37): twelve random characters of A-Z and 2-7, all
// allowed by the specification's "an" type, so practically unique for every sale.
func newRRN() string {
	return rand.Text()[:12]
}
