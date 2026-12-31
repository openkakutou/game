// Package glcount counts what goes to the graphics card (backlog item 207). The calls that matter go through
// internal/gfx/gl, which adds up here; a check reads the counts, which do not move with the machine's speed.
// The window lives on one thread, so they are plain integers.
package glcount

// Counts are what the calls made so far sent.
type Counts struct {
	// Draws are the draw calls.
	Draws uint64
	// BufferBytes are the bytes of vertices and indices sent to buffers.
	BufferBytes uint64
	// Uploads are the whole textures sent (a texture's storage made or replaced), with their bytes.
	Uploads, UploadBytes uint64
	// Partials are the parts of textures sent, with their bytes.
	Partials, PartialBytes uint64
	// Made and deleted: textures and buffers, whose difference is what is alive.
	TexturesMade, TexturesDeleted, BuffersMade, BuffersDeleted uint64
}

// Sent is the counts of the process.
var Sent Counts

// Since is what was sent between the snapshot before and c.
func (c Counts) Since(before Counts) Counts {
	return Counts{
		Draws:           c.Draws - before.Draws,
		BufferBytes:     c.BufferBytes - before.BufferBytes,
		Uploads:         c.Uploads - before.Uploads,
		UploadBytes:     c.UploadBytes - before.UploadBytes,
		Partials:        c.Partials - before.Partials,
		PartialBytes:    c.PartialBytes - before.PartialBytes,
		TexturesMade:    c.TexturesMade - before.TexturesMade,
		TexturesDeleted: c.TexturesDeleted - before.TexturesDeleted,
		BuffersMade:     c.BuffersMade - before.BuffersMade,
		BuffersDeleted:  c.BuffersDeleted - before.BuffersDeleted,
	}
}

// TexturesAlive are the textures made and not deleted.
func (c Counts) TexturesAlive() uint64 { return c.TexturesMade - c.TexturesDeleted }

// BuffersAlive are the buffers made and not deleted.
func (c Counts) BuffersAlive() uint64 { return c.BuffersMade - c.BuffersDeleted }
