package minecraft

import (
	_ "embed"
	"encoding/json"
	"sort"
	"sync"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// voxelShapesData holds the vanilla voxel shape registry a Bedrock Dedicated Server of the
// supported protocol sends before StartGame (minecraft:empty, minecraft:unit_cube, the boxes of
// slabs, stairs and the like). Clients look block shapes up by these names: an empty registry
// makes every lookup fail with "Shape registry is full" and "minecraft:unit_cube doesn't exist"
// in the content log.
//
//go:embed voxel_shapes.json
var voxelShapesData []byte

var (
	vanillaVoxelShapesOnce sync.Once
	vanillaVoxelShapes     *packet.VoxelShapes
)

// defaultVoxelShapes returns the vanilla voxel shape registry. It returns an empty packet if the
// embedded data cannot be read.
func defaultVoxelShapes() *packet.VoxelShapes {
	vanillaVoxelShapesOnce.Do(func() {
		var data struct {
			NameMap map[string]uint16 `json:"nameMap"`
			Shapes  []struct {
				Cells struct {
					Storage []uint8 `json:"storage"`
					XSize   uint8   `json:"xSize"`
					YSize   uint8   `json:"ySize"`
					ZSize   uint8   `json:"zSize"`
				} `json:"cells"`
				X []float32 `json:"x"`
				Y []float32 `json:"y"`
				Z []float32 `json:"z"`
			} `json:"shapes"`
		}
		pk := &packet.VoxelShapes{}
		if err := json.Unmarshal(voxelShapesData, &data); err == nil {
			pk.Shapes = make([]protocol.VoxelShape, len(data.Shapes))
			for i, s := range data.Shapes {
				pk.Shapes[i] = protocol.VoxelShape{
					Cells:        protocol.VoxelCells{XSize: s.Cells.XSize, YSize: s.Cells.YSize, ZSize: s.Cells.ZSize, Storage: s.Cells.Storage},
					XCoordinates: s.X,
					YCoordinates: s.Y,
					ZCoordinates: s.Z,
				}
			}
			pk.NameMap = make([]protocol.VoxelShapeNameEntry, 0, len(data.NameMap))
			for name, id := range data.NameMap {
				pk.NameMap = append(pk.NameMap, protocol.VoxelShapeNameEntry{Name: name, ID: id})
			}
			sort.Slice(pk.NameMap, func(i, j int) bool { return pk.NameMap[i].ID < pk.NameMap[j].ID })
		}
		vanillaVoxelShapes = pk
	})
	return vanillaVoxelShapes
}
