package minecraft

import (
	"bytes"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestDefaultVoxelShapes(t *testing.T) {
	pk := defaultVoxelShapes()
	if len(pk.Shapes) < 2 || len(pk.NameMap) < 2 {
		t.Fatalf("shapes %d names %d", len(pk.Shapes), len(pk.NameMap))
	}
	ids := map[string]uint16{}
	for _, e := range pk.NameMap {
		ids[e.Name] = e.ID
		if int(e.ID) >= len(pk.Shapes) {
			t.Fatalf("%s points past the shapes: %d", e.Name, e.ID)
		}
	}
	if id, ok := ids["minecraft:empty"]; !ok || id != 0 {
		t.Fatalf("minecraft:empty = %d, %v", id, ok)
	}
	if id, ok := ids["minecraft:unit_cube"]; !ok || len(pk.Shapes[id].Cells.Storage) != 1 {
		t.Fatalf("minecraft:unit_cube = %d, %v", id, ok)
	}
	// The packet encodes and decodes to the same shapes.
	buf := new(bytes.Buffer)
	pk.Marshal(protocol.NewWriter(buf, 0))
	var got packet.VoxelShapes
	got.Marshal(protocol.NewReader(bytes.NewReader(buf.Bytes()), 0, false))
	if len(got.Shapes) != len(pk.Shapes) || len(got.NameMap) != len(pk.NameMap) {
		t.Fatalf("round trip: %d/%d shapes, %d/%d names", len(got.Shapes), len(pk.Shapes), len(got.NameMap), len(pk.NameMap))
	}
}
