package game

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/game/native/internal/mode"
)

// versusWith is the built-in Versus mode file with its time limit set to secs,
// so a test can tell a mode read from modes/ from the built-in one (99 s).
func versusWith(t *testing.T, secs string) []byte {
	t.Helper()
	versusFile, err := os.ReadFile("../mode/versus.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(string(versusFile), `"timeLimitSeconds": 99`, `"timeLimitSeconds": `+secs, 1)
	if !strings.Contains(src, `"timeLimitSeconds": `+secs) {
		t.Fatal("test setup: time limit not found in versus.jsonc")
	}
	return []byte(src)
}

// watchFile is the built-in Watch mode file, so a modes/ folder in a test
// can hold it and give no fallback notice.
func watchFile(t *testing.T) *fstest.MapFile {
	t.Helper()
	src, err := os.ReadFile("../mode/watch.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: src}
}

// arcadeFile is the built-in Arcade mode file, for the same purpose.
func arcadeFile(t *testing.T) *fstest.MapFile {
	t.Helper()
	src, err := os.ReadFile("../mode/arcade.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: src}
}

// trainingFile is the built-in Training mode file, for the same purpose.
func trainingFile(t *testing.T) *fstest.MapFile {
	t.Helper()
	src, err := os.ReadFile("../mode/training.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: src}
}

// survivalFile is the built-in Survival mode file, for the same purpose.
func survivalFile(t *testing.T) *fstest.MapFile {
	t.Helper()
	src, err := os.ReadFile("../mode/survival.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: src}
}

// timeAttackFile is the built-in Time Attack mode file, for the same purpose.
func timeAttackFile(t *testing.T) *fstest.MapFile {
	t.Helper()
	src, err := os.ReadFile("../mode/timeattack.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: src}
}

// teamModes adds the built-in team and co-op mode files to a modes
// folder, so it gives no fallback notice for them.
func teamModes(t *testing.T, fsys fstest.MapFS) fstest.MapFS {
	t.Helper()
	for _, name := range []string{"bonusgames.jsonc", "freebattle.jsonc", "teamarcade.jsonc", "teamversus.jsonc", "survivalcoop.jsonc", "teamcoop.jsonc", "versuscoop.jsonc"} {
		src, err := os.ReadFile("../mode/" + name)
		if err != nil {
			t.Fatal(err)
		}
		fsys["modes/"+name] = &fstest.MapFile{Data: src}
	}
	return fsys
}

// modeWithID is the Versus mode file under another id and name.
func modeWithID(t *testing.T, id, name string) []byte {
	t.Helper()
	src := strings.Replace(string(versusWith(t, "99")), `"id": "versus"`, `"id": "`+id+`"`, 1)
	src = strings.Replace(src, `"name": "Versus"`, `"name": "`+name+`"`, 1)
	if !strings.Contains(src, `"id": "`+id+`"`) || !strings.Contains(src, `"name": "`+name+`"`) {
		t.Fatal("test setup: id or name not found in versus.jsonc")
	}
	return []byte(src)
}

// allIDs are the built-in modes' ids, in file-name order.
var allIDs = []string{"arcade", "bonusgames", "freebattle", "survival", "survivalcoop", "teamarcade", "teamcoop", "teamversus", "timeattack", "training", "versus", "versuscoop", "watch"}

// versusTime is the time limit of the Versus mode of modes.
func versusTime(modes []mode.Mode) int {
	i := slices.IndexFunc(modes, func(m mode.Mode) bool { return m.ID == "versus" })
	return modes[i].Rules.TimeLimitSeconds
}

func modeIDs(ms []mode.Mode) []string {
	var ids []string
	for _, m := range ms {
		ids = append(ids, m.ID)
	}
	return ids
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestDiscoverModes_ListsEveryFileByNameIgnoringCase(t *testing.T) {
	fsys := teamModes(t, fstest.MapFS{
		"modes/versus.jsonc":     {Data: versusWith(t, "45")},
		"modes/Arcade.jsonc":     {Data: modeWithID(t, "arcade", "Arcade")},
		"modes/training.json":    {Data: modeWithID(t, "training", "Training")},
		"modes/survival.jsonc":   survivalFile(t),
		"modes/timeattack.jsonc": timeAttackFile(t),
		"modes/watch.jsonc":      watchFile(t),
	})
	modes, notices := DiscoverModes(fsys)
	if want := allIDs; !sameStrings(modeIDs(modes), want) {
		t.Fatalf("ids = %v, want %v", modeIDs(modes), want)
	}
	if versusTime(modes) != 45 || len(notices) != 0 {
		t.Fatalf("versus time = %d, notices = %v; want 45 from modes/ and no notice", versusTime(modes), notices)
	}
}

func TestDiscoverModes_FindsTheFolderAndExtensionWhateverTheirCase(t *testing.T) {
	fsys := fstest.MapFS{"Modes/Arcade.JSONC": arcadeFile(t), "Modes/Versus.JSONC": {Data: versusWith(t, "30")}, "Modes/Watch.JSONC": watchFile(t), "Modes/Training.JSONC": trainingFile(t), "Modes/Survival.JSONC": survivalFile(t), "Modes/TimeAttack.JSONC": timeAttackFile(t)}
	for _, name := range []string{"bonusgames", "freebattle", "teamarcade", "teamversus", "survivalcoop", "teamcoop", "versuscoop"} {
		src, err := os.ReadFile("../mode/" + name + ".jsonc")
		if err != nil {
			t.Fatal(err)
		}
		fsys["Modes/"+strings.ToUpper(name)+".JSONC"] = &fstest.MapFile{Data: src}
	}
	modes, notices := DiscoverModes(fsys)
	if len(modes) != len(allIDs) || versusTime(modes) != 30 || len(notices) != 0 {
		t.Fatalf("modes = %v, notices = %v; want the versus file read (30 s) and no notice", modeIDs(modes), notices)
	}
}

func TestDiscoverModes_MissingFolderGivesTheBuiltInModesWithNotices(t *testing.T) {
	modes, notices := DiscoverModes(fstest.MapFS{"chars/.keep": {}})
	if want := allIDs; !sameStrings(modeIDs(modes), want) {
		t.Fatalf("ids = %v, want %v", modeIDs(modes), want)
	}
	if versusTime(modes) != 99 {
		t.Fatalf("modes = %+v, want the built-in versus seventh", modes)
	}
	want := []string{
		"modes/arcade.jsonc not found or invalid, using the built-in Arcade mode",
		"modes/bonusgames.jsonc not found or invalid, using the built-in Bonus Games mode",
		"modes/freebattle.jsonc not found or invalid, using the built-in Free Battle mode",
		"modes/survival.jsonc not found or invalid, using the built-in Survival mode",
		"modes/survivalcoop.jsonc not found or invalid, using the built-in Survival Co-op mode",
		"modes/teamarcade.jsonc not found or invalid, using the built-in Team Arcade mode",
		"modes/teamcoop.jsonc not found or invalid, using the built-in Team Co-op mode",
		"modes/teamversus.jsonc not found or invalid, using the built-in Team Versus mode",
		"modes/timeattack.jsonc not found or invalid, using the built-in Time Attack mode",
		"modes/training.jsonc not found or invalid, using the built-in Training mode",
		"modes/versus.jsonc not found or invalid, using the built-in Versus mode",
		"modes/versuscoop.jsonc not found or invalid, using the built-in Versus Co-op mode",
		"modes/watch.jsonc not found or invalid, using the built-in Watch mode",
	}
	if !sameStrings(notices, want) {
		t.Fatalf("notices = %q, want %q", notices, want)
	}
}

func TestDiscoverModes_InvalidWatchFileFallsBackToTheBuiltInWithANotice(t *testing.T) {
	watch, err := os.ReadFile("../mode/watch.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(watch), `"rounds": 3`, `"rounds": 2`, 1)
	fsys := fstest.MapFS{
		"modes/arcade.jsonc":     arcadeFile(t),
		"modes/versus.jsonc":     {Data: versusWith(t, "99")},
		"modes/watch.jsonc":      {Data: []byte(broken)},
		"modes/training.jsonc":   trainingFile(t),
		"modes/survival.jsonc":   survivalFile(t),
		"modes/timeattack.jsonc": timeAttackFile(t),
	}
	teamModes(t, fsys)
	modes, notices := DiscoverModes(fsys)
	if want := allIDs; !sameStrings(modeIDs(modes), want) {
		t.Fatalf("ids = %v, want %v", modeIDs(modes), want)
	}
	if len(notices) != 2 || !strings.Contains(notices[0], "rules.rounds") || notices[1] != "modes/watch.jsonc not found or invalid, using the built-in Watch mode" {
		t.Fatalf("notices = %q, want the field error then the Watch fallback notice", notices)
	}
}

func TestDiscoverModes_LeavesOutAnInvalidFileWithANoticeNamingItsField(t *testing.T) {
	broken := strings.Replace(string(versusWith(t, "60")), `"rounds": 3`, `"rounds": 2`, 1)
	fsys := fstest.MapFS{
		"modes/versus.jsonc":     {Data: versusWith(t, "60")},
		"modes/broken.jsonc":     {Data: []byte(broken)},
		"modes/arcade.jsonc":     {Data: modeWithID(t, "arcade", "Arcade")},
		"modes/watch.jsonc":      watchFile(t),
		"modes/training.jsonc":   trainingFile(t),
		"modes/survival.jsonc":   survivalFile(t),
		"modes/timeattack.jsonc": timeAttackFile(t),
	}
	teamModes(t, fsys)
	modes, notices := DiscoverModes(fsys)
	if want := allIDs; !sameStrings(modeIDs(modes), want) {
		t.Fatalf("ids = %v, want %v", modeIDs(modes), want)
	}
	if len(notices) != 1 || !strings.Contains(notices[0], "rules.rounds") || !strings.Contains(notices[0], "broken.jsonc") {
		t.Fatalf("notices = %q, want one naming broken.jsonc and rules.rounds", notices)
	}
}

func TestDiscoverModes_InvalidVersusFileFallsBackToTheBuiltInWithANotice(t *testing.T) {
	broken := strings.Replace(string(versusWith(t, "60")), `"rounds": 3`, `"rounds": 2`, 1)
	modes, notices := DiscoverModes(fstest.MapFS{"modes/versus.jsonc": {Data: []byte(broken)}})
	if want := allIDs; !sameStrings(modeIDs(modes), want) || versusTime(modes) != 99 {
		t.Fatalf("modes = %+v, want the built-in modes", modes)
	}
	wantNotices := []string{"rules.rounds"}
	for _, name := range []string{"Arcade", "Bonus Games", "Free Battle", "Survival", "Survival Co-op", "Team Arcade", "Team Co-op", "Team Versus", "Time Attack", "Training", "Versus", "Versus Co-op", "Watch"} {
		wantNotices = append(wantNotices, "using the built-in "+name+" mode")
	}
	if len(notices) != len(wantNotices) || !strings.Contains(notices[0], wantNotices[0]) || !slices.EqualFunc(notices[1:], wantNotices[1:], func(n, w string) bool { return strings.HasSuffix(n, w) }) {
		t.Fatalf("notices = %q, want the field error then the fallback notices ending %q", notices, wantNotices)
	}
}

func TestDiscoverModes_KeepsTheFirstOfTwoFilesWithTheSameID(t *testing.T) {
	fsys := fstest.MapFS{
		"modes/a-versus.jsonc":   {Data: versusWith(t, "10")},
		"modes/arcade.jsonc":     arcadeFile(t),
		"modes/versus.jsonc":     {Data: versusWith(t, "20")},
		"modes/watch.jsonc":      watchFile(t),
		"modes/training.jsonc":   trainingFile(t),
		"modes/survival.jsonc":   survivalFile(t),
		"modes/timeattack.jsonc": timeAttackFile(t),
	}
	teamModes(t, fsys)
	modes, notices := DiscoverModes(fsys)
	if len(modes) != len(allIDs) || modes[0].Rules.TimeLimitSeconds != 10 {
		t.Fatalf("modes = %+v, want only the first file (10 s)", modes)
	}
	if len(notices) != 1 || !strings.Contains(notices[0], "versus.jsonc") || !strings.Contains(notices[0], `"versus"`) {
		t.Fatalf("notices = %q, want one naming the second file and the id", notices)
	}
}

func TestDiscoverModes_IgnoresOtherFilesAndFolders(t *testing.T) {
	fsys := fstest.MapFS{
		"modes/arcade.jsonc":         arcadeFile(t),
		"modes/versus.jsonc":         {Data: versusWith(t, "99")},
		"modes/watch.jsonc":          watchFile(t),
		"modes/training.jsonc":       trainingFile(t),
		"modes/survival.jsonc":       survivalFile(t),
		"modes/timeattack.jsonc":     timeAttackFile(t),
		"modes/readme.txt":           {Data: []byte("not a mode")},
		"modes/old.jsonc/inner.json": {Data: []byte("{")},
	}
	teamModes(t, fsys)
	modes, notices := DiscoverModes(fsys)
	if len(modes) != len(allIDs) || len(notices) != 0 {
		t.Fatalf("ids = %v, notices = %q; want the built-in modes and no notice", modeIDs(modes), notices)
	}
}

func TestDiscoverModes_TheFixtureGameFolderShipsEveryBuiltInFile(t *testing.T) {
	builtIns, err := mode.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range builtIns {
		name := m.ID + ".jsonc"
		shipped, err := os.ReadFile(content + "/modes/" + name)
		if err != nil {
			t.Fatal(err)
		}
		builtin, err := os.ReadFile("../mode/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if string(shipped) != string(builtin) {
			t.Errorf("testdata/content/modes/%s differs from internal/mode/%s: copy it again", name, name)
		}
	}
}
