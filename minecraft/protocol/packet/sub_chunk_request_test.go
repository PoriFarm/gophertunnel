package packet

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

// readPacket encodes pk and decodes it into got the way a server does, returning the error of a refused packet.
func readPacket(pk, got Packet) (err error) {
	buf := bytes.NewBuffer(nil)
	pk.Marshal(protocol.NewWriter(buf, 0))
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	got.Marshal(protocol.NewReader(buf, 0, true))
	if buf.Len() != 0 {
		return fmt.Errorf("%v unread bytes", buf.Len())
	}
	return nil
}

func TestSubChunkRequestOffsetLimit(t *testing.T) {
	if maxSubChunkRequestOffsets != 26136 {
		t.Fatalf("limit = %v, want 26136", maxSubChunkRequestOffsets)
	}
	for _, tc := range []struct {
		n  int
		ok bool
	}{{0, true}, {1024, true}, {1055, true}, {maxSubChunkRequestOffsets, true}, {maxSubChunkRequestOffsets + 1, false}} {
		pk := &SubChunkRequest{Position: protocol.SubChunkPos{3, -4, 5}, Offsets: make([]protocol.SubChunkOffset, tc.n)}
		for i := range pk.Offsets {
			pk.Offsets[i] = protocol.SubChunkOffset{int8(i%33 - 16), int8(i / 1089), int8(i/33%33 - 16)}
		}
		got := &SubChunkRequest{}
		err := readPacket(pk, got)
		if !tc.ok {
			if err == nil || !strings.Contains(err.Error(), "slice length was too long") {
				t.Errorf("%v offsets: err = %v, want a refused slice length", tc.n, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v offsets: %v", tc.n, err)
			continue
		}
		if len(got.Offsets) != tc.n || got.Position != pk.Position {
			t.Errorf("%v offsets: got %v offsets at %v", tc.n, len(got.Offsets), got.Position)
			continue
		}
		for i := range got.Offsets {
			if got.Offsets[i] != pk.Offsets[i] {
				t.Errorf("%v offsets: offset %v = %v, want %v", tc.n, i, got.Offsets[i], pk.Offsets[i])
				break
			}
		}
	}
}

// TestDefaultSliceLimit checks that slices of other packets keep the default limit, for both slice functions.
func TestDefaultSliceLimit(t *testing.T) {
	for _, n := range []int{1024, 1025} {
		for name, err := range map[string]error{
			"Slice":     readPacket(&UpdateSubChunkBlocks{Blocks: make([]protocol.BlockChangeEntry, n)}, &UpdateSubChunkBlocks{}),
			"FuncSlice": readPacket(&ClientCacheBlobStatus{MissHashes: make([]uint64, n)}, &ClientCacheBlobStatus{}),
		} {
			if refused := err != nil && strings.Contains(err.Error(), "max 1024"); refused != (n > 1024) || (err != nil) != (n > 1024) {
				t.Errorf("%v with %v elements: err = %v", name, n, err)
			}
		}
	}
}
