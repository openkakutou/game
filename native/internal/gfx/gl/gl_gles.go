//go:build gles || android

package gl

import (
	gl "github.com/go-gl/gl/v3.1/gles2"
	"github.com/veandco/go-sdl2/sdl"
)

// The symbols the renderer uses, re-exported under one name so the call sites
// read gl.X in both dialects.
const (
	ARRAY_BUFFER          = gl.ARRAY_BUFFER
	BLEND                 = gl.BLEND
	CLAMP_TO_EDGE         = gl.CLAMP_TO_EDGE
	COLOR_BUFFER_BIT      = gl.COLOR_BUFFER_BIT
	COMPILE_STATUS        = gl.COMPILE_STATUS
	DEPTH_BUFFER_BIT      = gl.DEPTH_BUFFER_BIT
	DEPTH_TEST            = gl.DEPTH_TEST
	ELEMENT_ARRAY_BUFFER  = gl.ELEMENT_ARRAY_BUFFER
	FALSE                 = gl.FALSE
	FLOAT                 = gl.FLOAT
	FRAGMENT_SHADER       = gl.FRAGMENT_SHADER
	FRAMEBUFFER           = gl.FRAMEBUFFER
	FRAMEBUFFER_COMPLETE  = gl.FRAMEBUFFER_COMPLETE
	RENDERBUFFER          = gl.RENDERBUFFER
	COLOR_ATTACHMENT0     = gl.COLOR_ATTACHMENT0
	DEPTH_ATTACHMENT      = gl.DEPTH_ATTACHMENT
	DEPTH_COMPONENT24     = gl.DEPTH_COMPONENT24
	FUNC_ADD              = gl.FUNC_ADD
	FUNC_REVERSE_SUBTRACT = gl.FUNC_REVERSE_SUBTRACT
	INFO_LOG_LENGTH       = gl.INFO_LOG_LENGTH
	LESS                  = gl.LESS
	LINEAR                = gl.LINEAR
	MAX_TEXTURE_SIZE      = gl.MAX_TEXTURE_SIZE
	MIRRORED_REPEAT       = gl.MIRRORED_REPEAT
	LINK_STATUS           = gl.LINK_STATUS
	NEAREST               = gl.NEAREST
	ZERO                  = gl.ZERO
	ONE                   = gl.ONE
	ONE_MINUS_SRC_ALPHA   = gl.ONE_MINUS_SRC_ALPHA
	PACK_ALIGNMENT        = gl.PACK_ALIGNMENT
	R8                    = gl.R8
	RED                   = gl.RED
	RENDERER              = gl.RENDERER
	REPEAT                = gl.REPEAT
	RGBA                  = gl.RGBA
	RGBA32F               = gl.RGBA32F
	RASTERIZER_DISCARD    = gl.RASTERIZER_DISCARD
	SCISSOR_TEST          = gl.SCISSOR_TEST
	SRC_ALPHA             = gl.SRC_ALPHA
	STATIC_DRAW           = gl.STATIC_DRAW
	STREAM_DRAW           = gl.STREAM_DRAW
	TEXTURE0              = gl.TEXTURE0
	TEXTURE1              = gl.TEXTURE1
	TEXTURE_2D            = gl.TEXTURE_2D
	TEXTURE_MAG_FILTER    = gl.TEXTURE_MAG_FILTER
	TEXTURE_MIN_FILTER    = gl.TEXTURE_MIN_FILTER
	TEXTURE_WRAP_S        = gl.TEXTURE_WRAP_S
	TEXTURE_WRAP_T        = gl.TEXTURE_WRAP_T
	TRIANGLES             = gl.TRIANGLES
	UNPACK_ALIGNMENT      = gl.UNPACK_ALIGNMENT
	UNSIGNED_BYTE         = gl.UNSIGNED_BYTE
	UNSIGNED_INT          = gl.UNSIGNED_INT
	VERSION               = gl.VERSION
	VERTEX_SHADER         = gl.VERTEX_SHADER
)

var (
	ActiveTexture                 = gl.ActiveTexture
	AttachShader                  = gl.AttachShader
	BindBuffer                    = gl.BindBuffer
	BindFramebuffer               = gl.BindFramebuffer
	BindRenderbuffer              = gl.BindRenderbuffer
	CheckFramebufferStatus        = gl.CheckFramebufferStatus
	FramebufferRenderbuffer       = gl.FramebufferRenderbuffer
	FramebufferTexture2D          = gl.FramebufferTexture2D
	GenFramebuffers               = gl.GenFramebuffers
	GenRenderbuffers              = gl.GenRenderbuffers
	RenderbufferStorage           = gl.RenderbufferStorage
	BindTexture                   = gl.BindTexture
	BindVertexArray               = gl.BindVertexArray
	BlendEquation                 = gl.BlendEquation
	BlendFuncSeparate             = gl.BlendFuncSeparate
	bufferData                    = gl.BufferData
	bufferSubData                 = gl.BufferSubData
	Clear                         = gl.Clear
	ClearColor                    = gl.ClearColor
	CompileShader                 = gl.CompileShader
	CreateProgram                 = gl.CreateProgram
	CreateShader                  = gl.CreateShader
	deleteBuffers                 = gl.DeleteBuffers
	DeleteShader                  = gl.DeleteShader
	deleteTextures                = gl.DeleteTextures
	DeleteVertexArrays            = gl.DeleteVertexArrays
	Disable                       = gl.Disable
	DepthFunc                     = gl.DepthFunc
	DepthMask                     = gl.DepthMask
	drawArrays                    = gl.DrawArrays
	drawElementsWithOffset        = gl.DrawElementsWithOffset
	Enable                        = gl.Enable
	Finish                        = gl.Finish
	EnableVertexAttribArray       = gl.EnableVertexAttribArray
	genBuffers                    = gl.GenBuffers
	GenerateMipmap                = gl.GenerateMipmap
	genTextures                   = gl.GenTextures
	GenVertexArrays               = gl.GenVertexArrays
	GetIntegerv                   = gl.GetIntegerv
	GetProgramInfoLog             = gl.GetProgramInfoLog
	GetProgramiv                  = gl.GetProgramiv
	GetShaderInfoLog              = gl.GetShaderInfoLog
	GetShaderiv                   = gl.GetShaderiv
	GetString                     = gl.GetString
	GetUniformLocation            = gl.GetUniformLocation
	GoStr                         = gl.GoStr
	Init                          = gl.Init
	LinkProgram                   = gl.LinkProgram
	PixelStorei                   = gl.PixelStorei
	ReadPixels                    = gl.ReadPixels
	Scissor                       = gl.Scissor
	ShaderSource                  = gl.ShaderSource
	Str                           = gl.Str
	Strs                          = gl.Strs
	texImage2D                    = gl.TexImage2D
	TexParameteri                 = gl.TexParameteri
	texSubImage2D                 = gl.TexSubImage2D
	Uniform1f                     = gl.Uniform1f
	Uniform1i                     = gl.Uniform1i
	Uniform3f                     = gl.Uniform3f
	Uniform4f                     = gl.Uniform4f
	Uniform4fv                    = gl.Uniform4fv
	UniformMatrix4fv              = gl.UniformMatrix4fv
	UseProgram                    = gl.UseProgram
	VertexAttribPointerWithOffset = gl.VertexAttribPointerWithOffset
	Viewport                      = gl.Viewport
)

// StageTextureCap is the largest side a 3D stage's texture is uploaded at,
// below the context's own GL_MAX_TEXTURE_SIZE: a phone's memory is the limit, not its context.
const StageTextureCap = 2048

// Dialect is what the renderer calls this OpenGL flavour in messages.
const Dialect = "OpenGL ES 3.0"

// VersionPrefix precedes GL_VERSION when the renderer is logged: an ES
// version string already starts with "OpenGL ES".
const VersionPrefix = ""

// ShaderHeader opens every shader source: GLSL ES 3.00 has no default float
// precision in the fragment shader. Ikemen GO does the same
// (render_gles32.go, `#version 320 es` + `precision highp float;` @ 54d4148a).
const ShaderHeader = "#version 300 es\nprecision highp float;\n"

// ConfigureContext asks SDL for an OpenGL ES 3.0 context, before the window is created.
func ConfigureContext() {
	sdl.GLSetAttribute(sdl.GL_DEPTH_SIZE, 24) // 3D bodies are depth tested
	sdl.GLSetAttribute(sdl.GL_CONTEXT_MAJOR_VERSION, 3)
	sdl.GLSetAttribute(sdl.GL_CONTEXT_MINOR_VERSION, 0)
	sdl.GLSetAttribute(sdl.GL_CONTEXT_PROFILE_MASK, sdl.GL_CONTEXT_PROFILE_ES)
}
