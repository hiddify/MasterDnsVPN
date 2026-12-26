package vpnproto

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"

	Enums "masterdnsvpn-go/internal/enums"
	"masterdnsvpn-go/internal/security"
)

// A server reads the names of base36 and base32 clients alike.
func TestH_NamesInBothAlphabets(t *testing.T) {
	for method := range 6 {
		server, err := security.NewCodec(method, "0123456789abcdef")
		if err != nil {
			t.Fatal(err)
		}
		for _, base32 := range []bool{false, true} {
			client, _ := security.NewCodec(method, "0123456789abcdef")
			client.SetBase32Names(base32)
			for range 20000 {
				payload := make([]byte, 1+rand.Intn(40))
				rand.Read(payload)
				name, err := BuildEncoded(BuildOptions{SessionID: 7, SessionCookie: 9, PacketType: Enums.PACKET_MTU_UP_REQ, StreamID: 1, SequenceNum: 2, TotalFragments: 1, Payload: payload}, client)
				if err != nil {
					t.Fatal(err)
				}
				if base32 && strings.ContainsAny(name, "0189") {
					t.Fatalf("not base32: %s", name)
				}
				packet, err := ParseFromLabels(name, server)
				if err != nil || !bytes.Equal(packet.Payload, payload) || packet.SessionID != 7 {
					t.Fatalf("method %d base32 %v: %v", method, base32, err)
				}
			}
		}
	}
}
