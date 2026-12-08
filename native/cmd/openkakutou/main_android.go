//go:build android

package main

/*
#cgo LDFLAGS: -llog
#include <stdlib.h>
#include <android/log.h>

static void logLine(const char *line) {
	__android_log_write(ANDROID_LOG_INFO, "openkakutou", line);
}
*/
import "C"

import (
	"bufio"
	"fmt"
	"os"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

// SDL_main is the entry point SDL's Java activity calls on Android: the game
// is built as libmain.so (-buildmode=c-shared), so main never runs. argv comes
// from GameActivity.getArguments, after SDL's own argv[0]. As in Ikemen GO's
// Android build (src/util_android.go @ 54d4148a), what the game prints goes
// to the system log, which is where an Android program's output is read.
//
//export SDL_main
func SDL_main(argc C.int, argv **C.char) C.int {
	if err := logOutput(); err != nil {
		logLine("openkakutou: " + err.Error())
	}
	// A fighting game is played in landscape: SDL otherwise follows the
	// sensor, the window being resizable.
	sdl.SetHint(sdl.HINT_ORIENTATIONS, "LandscapeLeft LandscapeRight")
	args := unsafe.Slice(argv, int(argc))
	os.Args = make([]string, len(args))
	for i, a := range args {
		os.Args[i] = C.GoString(a)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "openkakutou:", err)
		return 1
	}
	return 0
}

// logOutput sends the program's standard output and error, line by line, to
// the system log (logcat, tag openkakutou).
func logOutput() error {
	r, w, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("logging to logcat: %w", err)
	}
	os.Stdout, os.Stderr = w, w
	go func() {
		lines := bufio.NewScanner(r)
		for lines.Scan() {
			logLine(lines.Text())
		}
	}()
	return nil
}

// logLine writes one line to the system log.
func logLine(text string) {
	line := C.CString(text)
	C.logLine(line)
	C.free(unsafe.Pointer(line))
}
