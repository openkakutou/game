package gl

import (
	"unsafe"

	"github.com/openkakutou/game/native/internal/glcount"
)

// The calls that send something to the graphics card or make what it holds, in both dialects (whose files hold
// the raw calls under lowercase names), each adding to glcount.Sent what it sends: every call of the renderer
// goes through here, so no call site can be forgotten.

func DrawArrays(mode uint32, first, count int32) {
	glcount.Sent.Draws++
	drawArrays(mode, first, count)
}

func DrawElementsWithOffset(mode uint32, count int32, xtype uint32, offset uintptr) {
	glcount.Sent.Draws++
	drawElementsWithOffset(mode, count, xtype, offset)
}

func BufferData(target uint32, size int, data unsafe.Pointer, usage uint32) {
	glcount.Sent.BufferBytes += uint64(size)
	bufferData(target, size, data, usage)
}

func BufferSubData(target uint32, offset, size int, data unsafe.Pointer) {
	glcount.Sent.BufferBytes += uint64(size)
	bufferSubData(target, offset, size, data)
}

func TexImage2D(target uint32, level, internalformat, width, height, border int32, format, xtype uint32, pixels unsafe.Pointer) {
	glcount.Sent.Uploads++
	glcount.Sent.UploadBytes += pixelBytes(width, height, format, xtype)
	texImage2D(target, level, internalformat, width, height, border, format, xtype, pixels)
}

func TexSubImage2D(target uint32, level, xoffset, yoffset, width, height int32, format, xtype uint32, pixels unsafe.Pointer) {
	glcount.Sent.Partials++
	glcount.Sent.PartialBytes += pixelBytes(width, height, format, xtype)
	texSubImage2D(target, level, xoffset, yoffset, width, height, format, xtype, pixels)
}

func GenTextures(n int32, textures *uint32) {
	glcount.Sent.TexturesMade += uint64(n)
	genTextures(n, textures)
}

func DeleteTextures(n int32, textures *uint32) {
	glcount.Sent.TexturesDeleted += uint64(n)
	deleteTextures(n, textures)
}

func GenBuffers(n int32, buffers *uint32) {
	glcount.Sent.BuffersMade += uint64(n)
	genBuffers(n, buffers)
}

func DeleteBuffers(n int32, buffers *uint32) {
	glcount.Sent.BuffersDeleted += uint64(n)
	deleteBuffers(n, buffers)
}

// pixelBytes are the bytes of a width x height picture of the formats the renderer sends: one channel (RED) or
// four (RGBA), each a byte or a float.
func pixelBytes(width, height int32, format, xtype uint32) uint64 {
	channels := uint64(4)
	if format == RED {
		channels = 1
	}
	size := uint64(1)
	if xtype == FLOAT {
		size = 4
	}
	return uint64(width) * uint64(height) * channels * size
}
