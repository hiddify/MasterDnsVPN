package client

import "time"

// mtuRescanAfterFailures is how many session inits in a row may fail before the resolvers are
// tested again from the start.
const mtuRescanAfterFailures = 3

// prepareMTURescan makes the next RunInitialMTUTests a full one. FastStart agrees on the MTU of
// the first few resolvers, and the background recheck accepts only resolvers that carry that MTU:
// once those few stopped working, the others were never used, however well they answered smaller
// packets. The session is down here, so a new MTU may be agreed on.
func (c *Client) prepareMTURescan() {
	c.successMTUChecks = false
	c.mtuRescan.Store(true)
	c.resetSessionInitState() // the init carries the MTU
	if c.pool != nil {
		c.pool.forgetQualification()
	}
}

// forgetQualification returns every resolver to untested and drops the session's MTU. A resolver
// under test keeps its lease: the test decides about it.
func (p *ResolverPool) forgetQualification() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.syncedUploadMTU, p.syncedDownloadMTU = 0, 0
	for idx := range p.candidates {
		cand := &p.candidates[idx]
		if cand.state == StateChecking {
			continue
		}
		cand.state = StateUntested
		cand.wasStandby = false
		cand.failStreak = 0
		cand.conn.LastHealthCheckAt = time.Time{}
		p.syncConnectionFlagsLocked(cand)
		p.removeActiveIndexLocked(idx)
		p.addInactiveIndexLocked(idx)
	}
}
