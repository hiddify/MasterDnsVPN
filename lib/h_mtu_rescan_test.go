package lib

import (
	"context"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"masterdnsvpn-go/internal/config"
)

// startSizeLimitedRelay forwards UDP queries to server and passes only answers up to maxAnswer
// bytes back, as a resolver with a small answer limit does. It passes nothing while blocked is set.
func startSizeLimitedRelay(t *testing.T, server string, maxAnswer int, blocked *atomic.Bool) *net.UDPAddr {
	t.Helper()
	relay, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = relay.Close() })
	go func() {
		buf := make([]byte, 4096)
		for {
			n, client, err := relay.ReadFrom(buf)
			if err != nil {
				return
			}
			query := append([]byte(nil), buf[:n]...)
			go func() {
				if blocked.Load() {
					return
				}
				if answer, err := exchangeUDP(server, query); err == nil && len(answer) <= maxAnswer {
					_, _ = relay.WriteTo(answer, client)
				}
			}()
		}
	}()
	return relay.LocalAddr().(*net.UDPAddr)
}

// FastStart agrees on the MTU of the first resolver, which then stops answering. The other one
// carries smaller answers only, so it was rejected at that MTU for ever and the client never
// opened a session; now the resolvers are tested again and the session opens at the smaller MTU.
func TestH_SessionMovesToResolverWithSmallerMTU(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	port, key := startTestServer(t, ctx, "t.example", "")
	server := (&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}).String()

	var largeBlocked, smallBlocked atomic.Bool
	large := startSizeLimitedRelay(t, server, 4096, &largeBlocked)
	small := startSizeLimitedRelay(t, server, 800, &smallBlocked)
	smallBlocked.Store(true) // until the MTU is agreed on with the other one

	var firstMTU atomic.Int64
	var c *Client
	c, err := New(Options{
		Domains:          []string{"t.example"},
		Resolvers:        []string{large.String(), small.String()},
		EncryptionMethod: EncryptionXOR,
		EncryptionKey:    key,
		LogLevel:         "info",
		Log: func(level int, message string) {
			// logged by Run between the MTU test and the session init
			if strings.Contains(message, "MTU Testing Completed") && firstMTU.Load() == 0 {
				_, down := c.MTU()
				firstMTU.Store(int64(down))
				largeBlocked.Store(true)
				smallBlocked.Store(false)
			}
		},
		Tune: func(cfg *config.ClientConfig) {
			fastTune(cfg)
			cfg.MTUTestRetries = 1
			cfg.MinDownloadMTU = 100
			cfg.RX_TX_Workers = 1 // FastStart is content with one resolver
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	readyCtx, readyCancel := context.WithTimeout(ctx, 80*time.Second)
	defer readyCancel()
	if err := c.WaitReady(readyCtx); err != nil {
		t.Fatalf("no session through the working resolver (first MTU %d): %v", firstMTU.Load(), err)
	}
	if _, down := c.MTU(); int64(down) >= firstMTU.Load() || down <= 0 {
		t.Fatalf("download MTU %d, was %d with the first resolver", down, firstMTU.Load())
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}
