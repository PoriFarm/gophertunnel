package packet

import (
	"bytes"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

func written(pk Packet) []byte {
	var b bytes.Buffer
	pk.Marshal(protocol.NewWriter(&b, 0))
	return b.Bytes()
}

func testBlocks() []protocol.BlockEntry {
	return []protocol.BlockEntry{
		{Name: "pori:a", Properties: map[string]any{"menu_category": map[string]any{"category": "none"}}},
		{Name: "pori:b", Properties: map[string]any{"molangVersion": int32(12)}},
	}
}

func testItems() []protocol.ItemEntry {
	return []protocol.ItemEntry{
		{Name: "minecraft:shield", RuntimeID: 380},
		{Name: "pori:hoe", RuntimeID: -20, ComponentBased: true, Version: 1, Data: map[string]any{"components": map[string]any{"a": int32(1)}}},
	}
}

// Players that join at once share the lists, but nothing else of the packet.
func TestPreparedStartGameKeepsWhatIsThePlayers(t *testing.T) {
	blocks := testBlocks()
	prepared := protocol.Prepare(&blocks)
	before := bytes.Clone(prepared)
	var wg sync.WaitGroup
	for n := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pk := &StartGame{
				EntityUniqueID: int64(n), EntityRuntimeID: uint64(n), PlayerPermissions: byte(n % 3), PlayerGameMode: int32(n % 2),
				Dimension: int32(n % 4), Yaw: float32(n), WorldName: fmt.Sprintf("world %d", n), MultiPlayerCorrelationID: fmt.Sprint("id", n),
				GameRules: []protocol.GameRule{{Name: "showCoordinates", Value: n%2 == 0}}, Blocks: blocks,
				PropertyData: map[string]any{"n": int32(n)},
			}
			plain := written(pk)
			pk.PreparedBlocks = prepared
			if !bytes.Equal(plain, written(pk)) {
				t.Errorf("player %d is sent something else", n)
			}
			got := &StartGame{}
			got.Marshal(protocol.NewReader(bytes.NewBuffer(written(pk)), 0, false))
			if got.PlayerPermissions != byte(n%3) || got.WorldName != pk.WorldName || got.MultiPlayerCorrelationID != pk.MultiPlayerCorrelationID || !reflect.DeepEqual(got.Blocks, blocks) || got.PreparedBlocks != nil {
				t.Errorf("player %d reads %+v", n, got)
			}
		}()
	}
	wg.Wait()
	if !bytes.Equal(before, prepared) {
		t.Error("the shared list was changed")
	}
}

func TestPreparedItemRegistry(t *testing.T) {
	items := testItems()
	pk := &ItemRegistry{Items: items}
	plain := written(pk)
	pk.PreparedItems = protocol.Prepare(&items)
	if !bytes.Equal(plain, written(pk)) {
		t.Fatal("the prepared list differs")
	}
	got := &ItemRegistry{}
	got.Marshal(protocol.NewReader(bytes.NewBuffer(written(pk)), 0, false))
	if len(got.Items) != 2 || got.Items[1].Name != "pori:hoe" || !reflect.DeepEqual(got.Items[1].Data, items[1].Data) {
		t.Fatalf("read %+v", got.Items)
	}
	empty := []protocol.ItemEntry{}
	if !bytes.Equal(written(&ItemRegistry{Items: empty}), written(&ItemRegistry{Items: empty, PreparedItems: protocol.Prepare(&empty)})) {
		t.Fatal("an empty list differs")
	}
}
