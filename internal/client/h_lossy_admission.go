package client

import (
	"sort"
)

// admitLossy admits up to limit resolvers whose micro-burst lost more than allowed, the ones that
// lost least first. It is for a network where no resolver passes the burst: they did pass the MTU
// test, and the tunnel's own retransmission copes with loss, while rejecting them all left the
// client in a loop of full MTU scans without ever opening a session. A resolver that answered
// nothing in the burst is not taken.
func (e *DiscoveryEngine) admitLossy(lossy []QualifiedResolver, limit int) {
	answered := make([]QualifiedResolver, 0, len(lossy))
	for _, result := range lossy {
		if result.BurstResult.ReceivedCount > 0 {
			answered = append(answered, result)
		}
	}
	sort.SliceStable(answered, func(i, j int) bool {
		a, b := answered[i].BurstResult, answered[j].BurstResult
		if a.LossRatio != b.LossRatio {
			return a.LossRatio < b.LossRatio
		}
		return a.AverageRTT < b.AverageRTT
	})
	if limit > 0 && len(answered) > limit {
		answered = answered[:limit]
	}
	for _, result := range answered {
		if e.pool.admitRejected(result) && e.log != nil {
			e.log.Warnf("<yellow>No resolver passed the burst test, using <cyan>%s</cyan> with %.0f%% loss</yellow>",
				result.Connection.ResolverLabel, result.BurstResult.LossRatio*100)
		}
	}
}

// admitRejected puts a resolver that only failed its burst among the active ones.
func (p *ResolverPool) admitRejected(result QualifiedResolver) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	idx, ok := p.indexByKey[result.Connection.Key]
	if !ok {
		return false
	}
	cand := &p.candidates[idx]
	if cand.state != StateRejected || !p.supportsSessionMTULocked(cand.conn) {
		return false
	}
	burst := result.BurstResult
	cand.stats.seedBurst(burst.SentCount, burst.ReceivedCount, burst.AverageRTT)
	cand.failStreak = 0
	p.moveConnectionStateLocked(idx, true)
	return cand.state == StateActive
}
