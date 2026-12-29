package types

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestPlayerOverviewEmblemFlags(t *testing.T) {
	for _, c := range []struct {
		logo, voice bool
		want        uint32
	}{
		{false, false, 0x00000},
		{true, false, 0x10000},
		{false, true, 0x20000},
		{true, true, 0x30000},
	} {
		var o PlayerOverview
		o.FillEmblem(c.logo, []byte("Staff"))
		o.FillKojimaVoice(c.voice)

		var buf bytes.Buffer
		if err := binary.Write(&buf, binary.BigEndian, o); err != nil {
			t.Fatal(err)
		}
		// UserID (4), DisplayName (16), then the flags
		if got := binary.BigEndian.Uint32(buf.Bytes()[20:]); got != c.want {
			t.Errorf("logo %v, voice %v: flags %#x, want %#x", c.logo, c.voice, got, c.want)
		}
		if hasText := o.EmblemText[0] != 0; hasText != c.logo {
			t.Errorf("logo %v, voice %v: text sent: %v", c.logo, c.voice, hasText)
		}
	}
}
