package core

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/openkakutou/game/native/internal/game"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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
	for _, name := range []string{"common1.cns.zss", "common.snd", "fightfx.air", "fightfx.sff", "functions.zss", "action.zss", "dizzy.zss", "guardbreak.zss", "score.zss", "common.cmd", "common.const"} {
		abs, err := filepath.Abs(filepath.Join(commonDir, name))
		if err != nil {
			t.Fatal(err)
		}
		mounts = append(mounts, [2]string{"common/" + name, abs})
	}
	return mounts
}

// The frames the scripted fights start at: the lengths of the sessions'
// openings when the main menu had eight modes.
const (
	versusFightFrom = 13
	teamFightFrom   = 18
)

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

// mountedCore is a core with every file of mounts mounted and the flow started.
func mountedCore(t *testing.T, mounts [][2]string, start string) *Core {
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
	if got := decode(t, c.StartFlow(start)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	return c
}

func menuRequest(inputs ...string) string {
	return `{"menu":{"` + strings.Join(inputs, `":true,"`) + `":true}}`
}

// playUntilResults plays the opening requests, then match frames until the
// results screen has shown for afterResults frames. It returns the requests
// and the replies, and fails when no results screen shows. observe sees every
// reply, decoded, with the frame index. The scripted fight is timed from
// frame fightFrom of its script, whatever the length of the opening: the main
// menu's number of entries must not change how a session plays out.
func playUntilResults(t *testing.T, c *Core, opening []string, fightFrom int, fight func(i int) string, observe func(i int, f sessionFrame)) (requests, replies []string) {
	t.Helper()
	requests = opening
	reachedMatch := false
	resultsAt := 0
	for i := 0; ; i++ {
		if i >= len(requests) {
			if resultsAt > 0 && i-resultsAt >= afterResults {
				break
			}
			if i > maxFrames {
				t.Fatalf("no results screen after %d frames (match reached: %t)", i, reachedMatch)
			}
			requests = append(requests, fight(i-len(opening)+fightFrom))
		}
		reply := c.Frame(requests[i])
		replies = append(replies, reply)
		var f sessionFrame
		if err := json.Unmarshal([]byte(reply), &f); err != nil {
			t.Fatalf("frame %d: not JSON: %v", i, err)
		}
		if f.Screen == "match" {
			reachedMatch = true
		}
		if f.Screen == "results" && resultsAt == 0 {
			resultsAt = i
		}
		observe(i, f)
	}
	if !reachedMatch || resultsAt == 0 {
		t.Fatalf("session reached match %t, results %t; want both", reachedMatch, resultsAt > 0)
	}
	return requests, replies
}

// sessionFrame is what the sessions read of a frame reply.
type sessionFrame struct {
	Screen string
	Match  *struct {
		Fighters []struct{ Slot, Side, Sheet, Health int }
	}
	Lifebar *struct{ Ops [][]float64 }
}

// playNatively plays the scripted versus session on a core in this process.
// It returns the requests and the replies, and fails unless the session
// reached the match and the results screen and both fighters lost health.
func playNatively(t *testing.T, mounts [][2]string) (requests, replies []string) {
	t.Helper()
	c := mountedCore(t, mounts, kfmFlowReq)
	// Title, main menu, Versus, both fighters, the stage, the setup, then the VS screen.
	opening := []string{`{}`, menuRequest("confirm")}
	for _, nav := range menuDowns(t, "versus") {
		opening = append(opening, menuRequest(nav))
	}
	opening = append(opening, menuRequest("confirm"), menuRequest("confirm"), menuRequest("confirm"), menuRequest("confirm"), menuRequest("confirm"))
	lowest := [2]int{1 << 30, 1 << 30}
	requests, replies = playUntilResults(t, c, opening, versusFightFrom, matchRequest, func(_ int, f sessionFrame) {
		if f.Match == nil || len(f.Match.Fighters) != 2 {
			return
		}
		for p := range lowest {
			lowest[p] = min(lowest[p], f.Match.Fighters[p].Health)
		}
	})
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

// requireNodeOnAmd64 skips the test where the wasm replies cannot match.
func requireNodeOnAmd64(t *testing.T) string {
	t.Helper()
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
	return node
}

// TestEquivalence_WasmRepliesAsNative replays one scripted session (title to
// the results of a versus match under the full test lifebar) through the core in
// this process and through core.wasm under Node, and requires every frame reply,
// the win call's included, to be identical.
func TestEquivalence_WasmRepliesAsNative(t *testing.T) {
	node := requireNodeOnAmd64(t)
	mounts := append(sessionMounts(t), fullLifebarMount(t))
	requests, native := playNatively(t, mounts)
	requireWinCall(t, native, "Kung Fu Man wins")
	replayThroughWasm(t, node, mounts, kfmFlowReq, requests, native)
}

// replayThroughWasm replays requests through core.wasm under Node and
// requires its replies to be the native ones, byte for byte.
func replayThroughWasm(t *testing.T, node string, mounts [][2]string, start string, requests, native []string) {
	t.Helper()
	var err error
	dir := t.TempDir()
	session, err := json.Marshal(equivalenceSession{Mounts: mounts, Start: start, Requests: requests})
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

// teamFlowReq is kfmFlowReq with a fixed seed: the Simul partner is a CPU, and
// its draws must be the same in the two processes.
const teamFlowReq = `{"characters":[{"id":"kfm","files":{"def":"chars/kfm/kfm.def"}}],
"stages":[{"id":"arena","files":{"def":"stages/arena.def"}}],"viewWidth":640,"viewHeight":480,"randSeed":7,"nowMs":1796484612000}`

// teamSessionMounts is the versus session's files with the full test lifebar
// chosen as the appearance setting does, and the engine's Tag and Turns common
// data. The session plays the built-in Team Versus mode.
func teamSessionMounts(t *testing.T) [][2]string {
	t.Helper()
	mounts := sessionMounts(t)
	abs := func(parts ...string) string {
		p, err := filepath.Abs(filepath.Join(parts...))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, name := range []string{"system.zss", "tag.zss", "common.cmd", "common.const"} {
		mounts = append(mounts, [2]string{"common/" + name, abs(commonDir, name)})
	}
	return append(mounts, fullLifebarMount(t))
}

// fullLifebarMount chooses the full test lifebar, as the appearance setting does.
func fullLifebarMount(t *testing.T) [2]string {
	t.Helper()
	appearance := filepath.Join(t.TempDir(), "appearance.json")
	if err := os.WriteFile(appearance, []byte(`{"screenpack":"default","lifebar":"full"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return [2]string{"config/appearance.json", appearance}
}

// requireWinCall fails unless a reply holds call, the win call of the full lifebar,
// and what it says of the way the round was won.
func requireWinCall(t *testing.T, replies []string, call string) {
	t.Helper()
	for _, reply := range replies {
		var f struct{ Lifebar *struct{ Texts []string } }
		if err := json.Unmarshal([]byte(reply), &f); err != nil {
			t.Fatal(err)
		}
		if f.Lifebar != nil && slices.Contains(f.Lifebar.Texts, call) && slices.ContainsFunc(f.Lifebar.Texts, isWinKind) {
			return
		}
	}
	t.Errorf("no frame of the session shows %q and the kind of the win", call)
}

// isWinKind reports a text of the full lifebar for the way a round was won.
func isWinKind(text string) bool {
	return slices.Contains([]string{"normal", "special", "hyper", "throw", "cheese", "time", "suicide", "teammate"}, text)
}

// teamOpening is the title, Team Versus (menuDowns), then player 1's team menu (Simul, of the
// 2 it starts at) and two picks, player 2's (Turns of 2) and two picks, the
// stage, the setup and the VS screen. The menu order is Single, Simul, Turns, Tag.
func teamOpening(t *testing.T) []string {
	t.Helper()
	m := menuRequest
	opening := []string{`{}`, m("confirm")}
	for _, nav := range menuDowns(t, "teamversus") {
		opening = append(opening, m(nav))
	}
	return append(opening, []string{m("confirm"),
		m("down"), m("confirm"), m("confirm"), m("confirm"),
		m("down"), m("down"), m("confirm"), m("confirm"), m("confirm"),
		m("confirm"), m("confirm"), m("confirm"),
	}...)
}

// bgSimulSecondBar is the op of the second bar's background of a Simul side
// of two in lifebars/full: sprite 1,0 at 8,28, 132x12 (the library's view).
var bgSimulSecondBar = []float64{0, 1, 0, 8, 28, 132, 12, 0}

// playTeamNatively plays the team session and fails unless it reached the
// team menu, three fighters on the field (Simul of 2 against the Turns member
// out first), the Turns side's second member, and the Simul lifebar layout.
func playTeamNatively(t *testing.T, mounts [][2]string) (requests, replies []string) {
	t.Helper()
	c := mountedCore(t, mounts, teamFlowReq)
	var sawMenu, sawSimulBar bool
	maxFighters := 0
	turnsSheets := map[int]bool{}
	requests, replies = playUntilResults(t, c, teamOpening(t), teamFightFrom, matchRequest, func(_ int, f sessionFrame) {
		if c.flow.flow.TeamMenuOpen() {
			sawMenu = true
		}
		if f.Match == nil {
			return
		}
		maxFighters = max(maxFighters, len(f.Match.Fighters))
		for _, fighter := range f.Match.Fighters {
			if fighter.Side == 1 {
				turnsSheets[fighter.Sheet] = true
			}
		}
		if f.Lifebar != nil && slices.ContainsFunc(f.Lifebar.Ops, func(op []float64) bool { return slices.Equal(op, bgSimulSecondBar) }) {
			sawSimulBar = true
		}
	})
	if !sawMenu {
		t.Error("the team menu never opened")
	}
	if maxFighters != 3 {
		t.Errorf("most fighters on the field = %d, want 3 (Simul of 2 and one Turns member)", maxFighters)
	}
	if len(turnsSheets) != 2 {
		t.Errorf("sheets the Turns side fought with = %v, want its two members", turnsSheets)
	}
	if !sawSimulBar {
		t.Errorf("no Simul layout bar %v among the lifebar ops", bgSimulSecondBar)
	}
	return requests, replies
}

// TestEquivalence_TeamSessionWasmRepliesAsNative replays a session of a Simul
// team of 2 against a Turns team of 2, from the team menus to the results,
// natively and through core.wasm, with identical replies.
func TestEquivalence_TeamSessionWasmRepliesAsNative(t *testing.T) {
	node := requireNodeOnAmd64(t)
	mounts := teamSessionMounts(t)
	requests, native := playTeamNatively(t, mounts)
	requireWinCall(t, native, "Kung Fu Man and Kung Fu Man win")
	replayThroughWasm(t, node, mounts, teamFlowReq, requests, native)
}

// TestEquivalence_ReplayWasmRepliesAsNative saves the replay of the versus
// session's match, then plays that file from the Replays menu through the
// core in this process and through core.wasm under Node, and requires every
// frame reply to be identical.
func TestEquivalence_ReplayWasmRepliesAsNative(t *testing.T) {
	node := requireNodeOnAmd64(t)
	mounts := sessionMounts(t)
	_, session := playNatively(t, mounts)
	name, text := "", ""
	for _, reply := range session {
		var f struct{ Saves [][2]string }
		if err := json.Unmarshal([]byte(reply), &f); err != nil {
			t.Fatal(err)
		}
		for _, save := range f.Saves {
			if strings.HasPrefix(save[0], game.ReplaysFolder+"/") {
				name, text = save[0], save[1]
			}
		}
	}
	if name == "" {
		t.Fatal("the versus session's match left no replay in the frames' saves")
	}
	file := filepath.Join(t.TempDir(), "match.replay")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	mounts = append(mounts, [2]string{name, file})
	c := mountedCore(t, mounts, kfmFlowReq)
	requests := []string{`{}`, menuRequest("confirm")}
	for _, nav := range menuDowns(t, "replays") {
		requests = append(requests, menuRequest(nav))
	}
	requests = append(requests, menuRequest("confirm"), menuRequest("confirm"))
	for i := range 600 {
		requests = append(requests, fmt.Sprintf(`{"elapsedMs":16.6,"p1":{"left":%t}}`, i%2 == 0)) // the players' input is ignored
	}
	var replies []string
	for _, req := range requests {
		replies = append(replies, c.Frame(req))
	}
	var last sessionFrame
	if err := json.Unmarshal([]byte(replies[len(replies)-1]), &last); err != nil {
		t.Fatal(err)
	}
	if last.Screen != "match" || last.Match == nil || len(last.Match.Fighters) != 2 {
		t.Fatalf("last screen = %q, want the replayed match", last.Screen)
	}
	replayThroughWasm(t, node, mounts, kfmFlowReq, requests, replies)
}

// idleFrame is frame i of a session with no input, at a frame time
// alternating 16.6 and 16.7 ms.
func idleFrame(i int) string {
	if i%2 == 1 {
		return `{"elapsedMs":16.7}`
	}
	return `{"elapsedMs":16.6}`
}

// playDemoNatively plays the title left alone until the demo starts, the demo
// for a while, a key back to the title and the title idle again. It records
// the screen of each frame.
func playDemoNatively(t *testing.T, mounts [][2]string) (requests, replies, screens []string) {
	t.Helper()
	c := mountedCore(t, mounts, teamFlowReq)
	for i := range 560 {
		requests = append(requests, idleFrame(i)) // 9.3 s: still the title
	}
	for i := range 220 {
		requests = append(requests, idleFrame(i)) // past 10 s: the demo, then 3 s of it
	}
	requests = append(requests, menuRequest("confirm"))
	for i := range 20 {
		requests = append(requests, idleFrame(i))
	}
	for _, req := range requests {
		reply := c.Frame(req)
		var f sessionFrame
		if err := json.Unmarshal([]byte(reply), &f); err != nil {
			t.Fatal(err)
		}
		replies = append(replies, reply)
		screens = append(screens, f.Screen)
	}
	return requests, replies, screens
}

// TestEquivalence_DemoSessionWasmRepliesAsNative replays a session where the
// title is left alone until its demo starts, then a key returns to the title,
// natively and through core.wasm, with identical replies.
func TestEquivalence_DemoSessionWasmRepliesAsNative(t *testing.T) {
	node := requireNodeOnAmd64(t)
	mounts := sessionMounts(t)
	requests, native, screens := playDemoNatively(t, mounts)
	// Ikemen GO's demo starts after 600 frames of the title (title.waittime):
	// the title for the first 560 frames, the demo from about the 601st to the
	// key at frame 780, the title again from it.
	for i, screen := range screens {
		want := "title"
		if i >= 610 && i < 780 {
			want = "match"
		}
		ambiguous := i >= 560 && i < 610
		if screen != want && !ambiguous {
			t.Fatalf("frame %d shows %q, want %q", i, screen, want)
		}
	}
	replayThroughWasm(t, node, mounts, teamFlowReq, requests, native)
}
