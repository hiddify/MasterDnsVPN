package lib

import (
	"testing"

	"masterdnsvpn-go/internal/config"
)

// A library client writes no file: upstream's ranked-resolver autosave (on by default) would
// rewrite client_resolvers.txt in the working directory of the app.
func TestLibraryClientWritesNoResolversFile(t *testing.T) {
	var got config.ClientConfig
	_, err := New(Options{
		Domains:          []string{"example.com"},
		EncryptionMethod: EncryptionXOR,
		EncryptionKey:    "key",
		Resolvers:        []string{"127.0.0.1:5353"},
		Tune:             func(cfg *config.ClientConfig) { got = *cfg },
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.AutoSaveRankedResolvers || got.SaveMTUServersToFile || got.LocalDNSCachePersist {
		t.Fatalf("a library client persists files: ranked=%v mtu=%v dns-cache=%v", got.AutoSaveRankedResolvers, got.SaveMTUServersToFile, got.LocalDNSCachePersist)
	}
}
