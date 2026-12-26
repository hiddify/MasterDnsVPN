package security

import (
	"strings"

	baseCodec "masterdnsvpn-go/internal/basecodec"
)

// SetBase32Names has the codec write names in base32 (a-z, 2-7) in place of base36. A server reads
// both, whatever is set here, so clients of either kind share it.
func (c *Codec) SetBase32Names(enabled bool) {
	c.base32Names = enabled
}

func (c *Codec) encodeName(data []byte) string {
	if c.base32Names {
		return baseCodec.EncodeLowerBase32(data)
	}
	return baseCodec.Encode(data)
}

// DecodeBase32AndDecrypt reads a name as base32. ok is false for one that is not: a base36 name has
// a 0, 1, 8 or 9 in nearly every case. The few that have none are told apart by the check byte of the
// packet inside, for which the caller looks.
func (c *Codec) DecodeBase32AndDecrypt(name string) (raw []byte, ok bool) {
	if c == nil || strings.ContainsAny(name, "0189") {
		return nil, false
	}
	decoded, err := baseCodec.DecodeLowerBase32String(name)
	if err != nil {
		return nil, false
	}
	if c.method != 0 {
		if decoded, err = c.decrypt(nil, decoded); err != nil {
			return nil, false
		}
	}
	return decoded, true
}
