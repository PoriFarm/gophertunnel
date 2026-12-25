package packet

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

// maxSubChunkRequestOffsets is the maximum number of offsets read from a single SubChunkRequest. After moving to
// another world, the client may request every sub-chunk in view at once: a chunk radius of 16 (the maximum the server
// allows) spans 33x33 chunks, and the overworld (-64 to 319) holds 24 sub-chunks per chunk.
const maxSubChunkRequestOffsets = (2*16 + 1) * (2*16 + 1) * 24

// SubChunkRequest requests specific sub-chunks from the server using a center point.
type SubChunkRequest struct {
	// Dimension is the dimension of the sub-chunk.
	Dimension int32
	// Offsets contains all requested offsets around the center point.
	Offsets []protocol.SubChunkOffset
	// Position is an absolute sub-chunk center point used as a base point for all sub-chunks requested. The X and Z
	// coordinates represent the chunk coordinates, while the Y coordinate is the absolute sub-chunk index.
	Position protocol.SubChunkPos
}

// ID ...
func (*SubChunkRequest) ID() uint32 {
	return IDSubChunkRequest
}

func (pk *SubChunkRequest) Marshal(io protocol.IO) {
	io.Varint32(&pk.Dimension)
	protocol.SliceLimit(io, &pk.Offsets, maxSubChunkRequestOffsets)
	io.SubChunkPos(&pk.Position)
}
