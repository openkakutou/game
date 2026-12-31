package gfx

import (
	"bufio"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

// needDisplay makes sure the test has a display to open a window on, which testWindow needs: DISPLAY, else an
// Xvfb the test starts. Where there is neither it skips, except in CI, where it fails: a check that could not
// run must not look like a pass. A test with subtests calls it before them, so that the test skips as a whole.
func needDisplay(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("the drawing is checked on Linux only")
	}
	if os.Getenv("DISPLAY") == "" {
		startXvfb(t)
	}
}

// testWindow opens a window the test may draw into, on the test's own thread (the context belongs to the thread
// that made it), with Mesa's software renderer. Once there is a display, a window that cannot open is a failure
// everywhere.
func testWindow(t *testing.T) *Window {
	t.Helper()
	needDisplay(t)
	t.Setenv("LIBGL_ALWAYS_SOFTWARE", "1")
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	w, err := NewWindow("framecheck", 960, 720)
	if err != nil {
		t.Fatalf("cannot open a window on DISPLAY %s: %v", os.Getenv("DISPLAY"), err)
	}
	t.Cleanup(w.Close)
	return w
}

// unavailable skips the test, or fails it in CI.
func unavailable(t *testing.T, format string, args ...any) {
	t.Helper()
	if os.Getenv("CI") != "" {
		t.Fatalf("CI is set and the drawing could not be checked: "+format, args...)
	}
	t.Skipf("no window: "+format+" (run it with native/scripts/docker.sh, which has Xvfb)", args...)
}

// startXvfb starts an X server on a free display, which the test stops, and points DISPLAY at it.
func startXvfb(t *testing.T) {
	t.Helper()
	path, err := exec.LookPath("Xvfb")
	if err != nil {
		unavailable(t, "DISPLAY is not set and there is no Xvfb")
	}
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	cmd := exec.Command(path, "-displayfd", "3", "-screen", "0", "1280x800x24")
	cmd.ExtraFiles = []*os.File{write}
	err = cmd.Start()
	write.Close()
	if err != nil {
		t.Fatalf("cannot start Xvfb: %v", err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	number, err := bufio.NewReader(read).ReadString('\n') // Xvfb tells the display it took once it is ready
	if err != nil {
		t.Fatalf("Xvfb did not tell its display: %v", err)
	}
	t.Setenv("DISPLAY", ":"+number[:len(number)-1])
}
