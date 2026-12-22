// Package core is the API the web build exposes to JavaScript (see
// cmd/core-wasm): content mounted as bytes into an in-memory file system, the
// game's screen flow played one frame at a time (StartFlow, Frame), and the
// drawing data. Calls take and return JSON strings (or plain values) and never
// panic or return an error: a failure is the envelope
// {"ok":false,"error":{"reason"}}. The exceptions are ResolveSprites, PackFile,
// PackSound and Portrait, whose results are bytes, with an error string.
// It has no syscall/js dependency, so it is testable natively.
package core

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/stage"
)

// Core holds the mounted content and the screen flow.
type Core struct {
	files fstest.MapFS
	flow  *flowSession // nil until StartFlow
	// pose is FighterPose's reply: a placement matrix and the skin of a
	// model of at most model3d.MaxJoints joints.
	pose [16 + 12*model3d.MaxJoints]float32
}

// session is the flow's match as the frame's snapshot reads it.
type session struct {
	match *game.Match
	// stage is the match's stage; its elements give the layers.
	stage *stage.Stage
	// layers places the stage's elements for the snapshot's tick; nil before a
	// match.
	layers *game.StageLayers
	// The fit of the match in the native 320x240 view, by the native
	// renderer's own functions: the stage scale, the shift that bottom-aligns
	// the stage, the row of the ground, and the camera in view pixels (its height before the zoom) and its zoom.
	scale, shift, ground, camX, camY, zoom float64
	// paused is the flow's pause: the sound holds while it is set.
	paused bool
	// demo is set while the match is the title's demo: it plays no stage music.
	demo bool
	// barsHidden is set while the match shows no life or power bars (a demo's
	// without a lifebar): the web hides its own too.
	barsHidden bool
	// gen counts the matches shown: it changes when the flow's match is another
	// one (a rematch, a restart), as the native player's MusicChange sees it.
	gen  int
	cues []game.Cue
	// casts is the buffer of the shadows and reflections of the snapshot.
	casts []game.Cast
	// drawn is the buffer of what the snapshot says to draw, in order.
	drawn []game.Drawn
	// roundTimerTicks and roundsToWin (by side) are what the HUD needs once per
	// match.
	roundTimerTicks int
	roundsToWin     [2]int
}

// New returns a Core with no content and no flow.
func New() *Core {
	return &Core{files: fstest.MapFS{}}
}

func fail(format string, args ...any) string {
	b, err := json.Marshal(map[string]any{"ok": false, "error": map[string]string{"reason": fmt.Sprintf(format, args...)}})
	if err != nil {
		return `{"ok":false,"error":{"reason":"cannot encode the error"}}`
	}
	return string(b)
}

const okReply = `{"ok":true}`

// validName tells a slash-separated path under the game root.
func validName(name string) bool {
	return fs.ValidPath(name) && name != "." && !strings.Contains(name, `\`)
}

// Mount adds a file to the content, under name, a slash-separated path
// relative to the game root ("chars/kfm/kfm.def"); mounting a name again
// replaces the file. data is kept, not copied.
func (c *Core) Mount(name string, data []byte) string {
	if !validName(name) {
		return fail("invalid file name %q: want a slash-separated path under the game root", name)
	}
	c.files[name] = &fstest.MapFile{Data: data}
	return okReply
}

// Failure is the error envelope for a call the JavaScript glue rejected
// before reaching the core (wrong argument types).
func Failure(reason string) string { return fail("%s", reason) }
