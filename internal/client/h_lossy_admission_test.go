package client

import (
	"context"
	"errors"
	"testing"
	"time"
)

func hLossyBurst(received int, rtt time.Duration) BurstProbeResult {
	return BurstProbeResult{SentCount: 6, ReceivedCount: received, LossRatio: float64(6-received) / 6, AverageRTT: rtt, DownloadMTUBytes: 500, ThroughputKBps: 20}
}

// On a network where every resolver loses more than the burst test allows, the one that loses
// least is used; rejecting them all never opened a session.
func TestH_LossyNetworkUsesTheBestResolver(t *testing.T) {
	conns, pool, cfg := createTestDiscoverySetup(3)
	cfg.TargetResolvers = 1
	prober := NewFakeResolverProber()
	prober.SetBurstResponse(conns[0].Key, hLossyBurst(2, 10*time.Millisecond))
	prober.SetBurstResponse(conns[1].Key, hLossyBurst(4, 50*time.Millisecond))
	prober.SetBurstResponse(conns[2].Key, hLossyBurst(0, 0))
	if err := NewDiscoveryEngine(cfg, prober, pool, nil).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	active := pool.ActiveResolvers()
	if len(active) != 1 || active[0].Key != conns[1].Key {
		t.Fatalf("active resolvers: %+v", active)
	}
}

// A resolver that passes the burst keeps the lossy ones out, and one that answered nothing in the
// burst is never taken.
func TestH_LossyResolversOnlyWithoutAGoodOne(t *testing.T) {
	conns, pool, cfg := createTestDiscoverySetup(2)
	prober := NewFakeResolverProber()
	prober.SetBurstResponse(conns[0].Key, hLossyBurst(4, 10*time.Millisecond))
	if err := NewDiscoveryEngine(cfg, prober, pool, nil).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if active := pool.ActiveResolvers(); len(active) != 1 || active[0].Key != conns[1].Key {
		t.Fatalf("active resolvers: %+v", active)
	}

	conns, pool, cfg = createTestDiscoverySetup(1)
	prober = NewFakeResolverProber()
	prober.SetBurstResponse(conns[0].Key, hLossyBurst(0, 0))
	if err := NewDiscoveryEngine(cfg, prober, pool, nil).Run(context.Background()); !errors.Is(err, ErrNoValidConnections) {
		t.Fatalf("a silent resolver was accepted: %v", err)
	}
}
