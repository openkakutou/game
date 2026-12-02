package core

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	commonDir = "../../../common"
	// afterResults is how many frames are played once the results screen shows.
	afterResults = 120
	// maxFrames bounds the session: a scenario that never reaches the results fails.
	maxFrames = 40000
)

// equivalenceSession is what the Node driver replays: the files to mount
// (game name, absolute path), the flow's start request and the frame requests.
type equivalenceSession struct {
	Mounts   [][2]string `json:"mounts"`
	Start    string      `json:"start"`
	Requests []string    `json:"requests"`
}

// sessionMounts lists the files the session mounts: the test content, the
// reference Kung Fu Man and the common files (without them it fails to load).
func sessionMounts(t *testing.T) [][2]string {
	t.Helper()
	var mounts [][2]string
	add := func(root, prefix string) {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			abs, err := filepath.Abs(p)
			if err != nil {
				return err
			}
			mounts = append(mounts, [2]string{prefix + filepath.ToSlash(rel), abs})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	add(content, "")
	add(kfmDir, "chars/kfm/")
	for _, name := range []string{"common1.cns.zss", "common.snd", "fightfx.air", "fightfx.sff"} {
		abs, err := filepath.Abs(filepath.Join(commonDir, name))
		if err != nil {
			t.Fatal(err)
		}
		mounts = append(mounts, [2]string{"common/" + name, abs})
	}
	return mounts
}

// matchRequest is frame i of the match: held inputs for both players that walk
// towards each other and strike, at a frame time alternating 16.6 and 16.7 ms.
func matchRequest(i int) string {
	elapsed := "16.6"
	if i%2 == 1 {
		elapsed = "16.7"
	}
	p1 := fmt.Sprintf(`{"right":%t,"buttons":{"a":%t,"x":%t}}`, (i/90)%2 == 0, i%23 == 0, i%41 == 0)
	p2 := fmt.Sprintf(`{"left":%t,"buttons":{"b":%t}}`, (i/70)%3 == 0, i%31 == 0)
	return fmt.Sprintf(`{"elapsedMs":%s,"p1":%s,"p2":%s}`, elapsed, p1, p2)
}

// playNatively plays the scripted session on a core in this process. It
// returns the requests and the replies, and fails unless the session reached
// the match and the results screen and both fighters lost health.
func playNatively(t *testing.T, mounts [][2]string) (requests, replies []string) {
	t.Helper()
	c := New()
	for _, m := range mounts {
		data, err := os.ReadFile(m[1])
		if err != nil {
			t.Fatal(err)
		}
		if got := decode(t, c.Mount(m[0], data)); got["ok"] != true {
			t.Fatalf("mount %s: %v", m[0], got)
		}
	}
	if got := decode(t, c.StartFlow(kfmFlowReq)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	menu := func(inputs ...string) string { return `{"menu":{"` + strings.Join(inputs, `":true,"`) + `":true}}` }
	// Title, main menu, Versus, both fighters, the stage, the setup, then the VS screen.
	requests = []string{
		`{}`, menu("confirm"), menu("down"), menu("down"), menu("down"), menu("down"),
		menu("confirm"), menu("confirm"), menu("confirm"), menu("confirm"), menu("confirm"),
	}
	var reached struct{ match, results bool }
	lowest := [2]int{1 << 30, 1 << 30}
	resultsAt := 0
	for i := 0; ; i++ {
		if i >= len(requests) {
			if resultsAt > 0 && i-resultsAt >= afterResults {
				break
			}
			if i > maxFrames {
				t.Fatalf("no results screen after %d frames (match reached: %t)", i, reached.match)
			}
			requests = append(requests, matchRequest(i))
		}
		reply := c.Frame(requests[i])
		replies = append(replies, reply)
		var f struct {
			Screen string
			Match  *struct{ Fighters []struct{ Health int } }
		}
		if err := json.Unmarshal([]byte(reply), &f); err != nil {
			t.Fatalf("frame %d: not JSON: %v", i, err)
		}
		if f.Screen == "match" {
			reached.match = true
		}
		if f.Screen == "results" && !reached.results {
			reached.results = true
			resultsAt = i
		}
		if f.Match != nil && len(f.Match.Fighters) == 2 {
			for p := range lowest {
				lowest[p] = min(lowest[p], f.Match.Fighters[p].Health)
			}
		}
	}
	if !reached.match || !reached.results {
		t.Fatalf("session reached match %t, results %t; want both", reached.match, reached.results)
	}
	if lowest[0] >= 1000 || lowest[1] >= 1000 {
		t.Fatalf("lowest health %v; want both fighters hit", lowest)
	}
	return requests, replies
}

// around is s truncated to about 300 bytes around byte at.
func around(s string, at int) string {
	from := max(at-150, 0)
	to := min(at+150, len(s))
	return fmt.Sprintf("[%d..%d of %d] %s", from, to, len(s), s[from:to])
}

// firstDifference is the index of the first byte where a and b differ.
func firstDifference(a, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// TestEquivalence_WasmRepliesAsNative replays one scripted session (title to
// the results of a versus match) through the core in this process and through
// core.wasm under Node, and requires every frame reply to be identical.
func TestEquivalence_WasmRepliesAsNative(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("arm64 fuses multiply-adds natively and wasm does not, so their float results differ in the last digits; item 096 tracks making them identical")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("node is required in CI: %v", err)
		}
		t.Skip("node is not on PATH")
	}
	mounts := sessionMounts(t)
	requests, native := playNatively(t, mounts)

	dir := t.TempDir()
	session, err := json.Marshal(equivalenceSession{Mounts: mounts, Start: kfmFlowReq, Requests: requests})
	if err != nil {
		t.Fatal(err)
	}
	sessionFile := filepath.Join(dir, "session.json")
	if err := os.WriteFile(sessionFile, session, 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	wasm := filepath.Join(dir, "core.wasm")
	build := exec.CommandContext(ctx, "go", "build", "-o", wasm, "./cmd/core-wasm")
	build.Dir = "../.."
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build core.wasm: %v\n%s", err, out)
	}
	goroot, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}

	driver := exec.CommandContext(ctx, node, "../../cmd/core-wasm/replay.mjs", wasm, strings.TrimSpace(string(goroot)), sessionFile)
	var stderr strings.Builder
	driver.Stderr = &stderr
	stdout, err := driver.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.Start(); err != nil {
		t.Fatalf("start the driver: %v", err)
	}
	reader := bufio.NewReaderSize(stdout, 1<<20)
	compared := 0
	for ; compared < len(native); compared++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			cancel()
			_ = driver.Wait()
			t.Fatalf("the driver gave %d replies, want %d: %v\n%s", compared, len(native), err, stderr.String())
		}
		got := strings.TrimSuffix(line, "\n")
		if got != native[compared] {
			cancel()
			_ = driver.Wait()
			at := firstDifference(native[compared], got)
			t.Fatalf("frame %d differs at byte %d\nrequest: %s\nnative: %s\nwasm:   %s", compared, at, requests[compared], around(native[compared], at), around(got, at))
		}
	}
	if extra, _ := io.ReadAll(reader); len(extra) > 0 {
		t.Errorf("the driver gave more replies than the %d requests", len(native))
	}
	if err := driver.Wait(); err != nil {
		t.Fatalf("the driver failed: %v\n%s", err, stderr.String())
	}
	t.Logf("%d frames compared, identical", compared)
}
