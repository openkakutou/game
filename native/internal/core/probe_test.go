package core

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"
)

// actionFileNames are the files LoadFighter reads beside a character's own.
var actionFileNames = []string{"functions.zss", "action.zss", "dizzy.zss", "guardbreak.zss", "score.zss", "tag.zss", "common.const"}

// probeChar mounts the fixture fighter's animations, sprites, commands and
// states under chars/x/ and a def made of the given [Files] lines, and the
// common commands every character's loader reads (data/common.cmd, found first
// in the character's folder).
func probeChar(t *testing.T, c *Core, files string) {
	t.Helper()
	c.Mount("chars/x/common.cmd", []byte(""))
	for _, name := range actionFileNames {
		c.Mount("chars/x/"+name, []byte(""))
	}
	for _, ext := range []string{"air", "sff", "cmd", "cns"} {
		data, err := os.ReadFile(filepath.Join(content, "chars", "fighter", "fighter."+ext))
		if err != nil {
			t.Fatal(err)
		}
		c.Mount("chars/x/x."+ext, data)
	}
	c.Mount("chars/x/x.def", []byte("[Info]\nname = \"x\"\n\n[Files]\nsprite = x.sff\nanim = x.air\n"+files))
}

func missingOf(t *testing.T, c *Core, def string) []string {
	t.Helper()
	got := decode(t, c.MissingFiles(def))
	if got["ok"] != true {
		t.Fatalf("MissingFiles(%q) = %v, want ok", def, got)
	}
	raw, isList := got["files"].([]any)
	if !isList {
		t.Fatalf("files = %#v, want a JSON array", got["files"])
	}
	out := []string{}
	for _, f := range raw {
		out = append(out, f.(string))
	}
	return out
}

func TestMissingFiles_ListsTheStcommonCandidatesOfACnsCharacter(t *testing.T) {
	c := New()
	probeChar(t, c, "cmd = x.cmd\ncns = x.cns\nst = x.cns\nstcommon = common1.cns\n")
	want := []string{"chars/x/common1.cns", "chars/x/common1.cns.zss", "common/common1.cns", "common/common1.cns.zss"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

// The loader reads the common commands of every character (the names of
// data/common.cmd), so the web fetches the file with the others.
func TestMissingFiles_ListsTheCommonCommandsWhenTheyAreNotMounted(t *testing.T) {
	c := New()
	probeChar(t, c, "cmd = x.cmd\ncns = x.cns\nst = x.cns\n")
	delete(c.files, "chars/x/common.cmd")
	want := []string{"chars/x/common.cmd", "common/common.cmd"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

// The loader also reads the files of the lifebar's action messages, of the points and of a dizziness and a broken guard, so the web
// fetches them with the others.
func TestMissingFiles_ListsTheActionFilesWhenTheyAreNotMounted(t *testing.T) {
	c := New()
	probeChar(t, c, "cmd = x.cmd\ncns = x.cns\nst = x.cns\n")
	for _, name := range actionFileNames {
		delete(c.files, "chars/x/"+name)
	}
	want := []string{
		"chars/x/action.zss", "chars/x/common.const", "chars/x/dizzy.zss", "chars/x/functions.zss", "chars/x/guardbreak.zss", "chars/x/score.zss", "chars/x/tag.zss",
		"common/action.zss", "common/common.const", "common/dizzy.zss", "common/functions.zss", "common/guardbreak.zss", "common/score.zss", "common/tag.zss",
	}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_StopsListingAFileOnceMounted(t *testing.T) {
	c := New()
	probeChar(t, c, "cmd = x.cmd\ncns = x.cns\nst = x.cns\nstcommon = common1.cns\n")
	c.Mount("common/common1.cns.zss", []byte(""))
	want := []string{"chars/x/common1.cns", "chars/x/common1.cns.zss", "common/common1.cns"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_ListsNothingWhenEveryFileIsMounted(t *testing.T) {
	c := New()
	probeChar(t, c, "cmd = x.cmd\ncns = x.cns\nst = x.cns\n")
	if got := missingOf(t, c, "chars/x/x.def"); len(got) != 0 {
		t.Errorf("files = %v, want none", got)
	}
}

func TestMissingFiles_ListsTheMissingZssStateFileAndItsCommonProbes(t *testing.T) {
	c := New()
	probeChar(t, c, "st = a.zss\nst2 = b.zss\n")
	c.Mount("chars/x/a.zss", []byte(""))
	want := []string{"chars/x/b.zss", "common/b.zss"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_ListsTheDefItselfWhenItIsNotMounted(t *testing.T) {
	c := New()
	want := []string{"chars/x/x.def"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_IgnoresReferencesTheLoaderRejects(t *testing.T) {
	for name, files := range map[string]string{
		"a palette outside the game": "cmd = x.cmd\ncns = x.cns\nst = x.cns\npal1 = ../x.act\n",
		"a cmd outside the game":     "cmd = ../y.cmd\ncns = x.cns\nst = x.cns\n",
	} {
		c := New()
		probeChar(t, c, files)
		for _, f := range missingOf(t, c, "chars/x/x.def") {
			if !validName(f) {
				t.Errorf("%s: files lists the invalid name %q", name, f)
			}
		}
	}
}

func TestMissingFiles_RejectsInvalidNames(t *testing.T) {
	c := New()
	for _, name := range []string{"../x.def", `a\b.def`, ""} {
		if got := decode(t, c.MissingFiles(name)); got["ok"] != false {
			t.Errorf("MissingFiles(%q) = %v, want ok:false", name, got)
		}
	}
}

func TestProbeFS_AnswersAsTheBareMapFS(t *testing.T) {
	bare := fstest.MapFS{
		"chars/x/a.txt": {Data: []byte("hello")},
		"chars/x/b.txt": {Data: []byte("b")},
	}
	probe := &probeFS{files: bare, missed: map[string]bool{}}
	for _, name := range []string{"chars/x/a.txt", "chars/x/none.txt", "chars", "nodir"} {
		wf, werr := bare.Open(name)
		gf, gerr := probe.Open(name)
		if (werr == nil) != (gerr == nil) || (werr != nil && werr.Error() != gerr.Error()) {
			t.Errorf("Open(%q) error = %v, want %v", name, gerr, werr)
		}
		if werr == nil {
			wi, _ := wf.Stat()
			gi, _ := gf.Stat()
			if wi.Name() != gi.Name() || wi.Size() != gi.Size() || wi.IsDir() != gi.IsDir() {
				t.Errorf("Open(%q) info differs", name)
			}
		}
		wd, werr := fs.ReadDir(bare, name)
		gd, gerr := fs.ReadDir(probe, name)
		if (werr == nil) != (gerr == nil) || len(wd) != len(gd) {
			t.Errorf("ReadDir(%q) = %d entries, %v; want %d, %v", name, len(gd), gerr, len(wd), werr)
		}
	}
	if !probe.missed["nodir"] || !probe.missed["chars/x/none.txt"] || len(probe.missed) != 2 {
		t.Errorf("missed = %v, want only the misses of chars/x/none.txt and nodir", probe.missed)
	}
}

const subStateDef = "cmd = x.cmd\ncns = x.cns\n"

func TestMissingFiles_ListsAStateFileInAFolderNothingIsMountedIn(t *testing.T) {
	c := New()
	probeChar(t, c, subStateDef+"st = sub/a.cns\n")
	want := []string{"chars/x/sub/a.cns", "chars/x/sub/a.cns.zss", "common/sub/a.cns", "common/sub/a.cns.zss"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_ListsAStateFileTwoFoldersDeep(t *testing.T) {
	c := New()
	probeChar(t, c, subStateDef+"st = a\\b/c.cns\n")
	want := []string{"chars/x/a/b/c.cns", "chars/x/a/b/c.cns.zss", "common/a/b/c.cns", "common/a/b/c.cns.zss"}
	if got := missingOf(t, c, "chars/x/x.def"); !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_StopsListingTheCandidatesOnceTheFileIsMounted(t *testing.T) {
	c := New()
	probeChar(t, c, subStateDef+"st = sub/a.cns\n")
	c.Mount("chars/x/sub/a.cns", []byte(""))
	if got := missingOf(t, c, "chars/x/x.def"); len(got) != 0 {
		t.Errorf("files = %v, want none", got)
	}
}

func TestMissingFiles_LeavesTheMountedFilesUnchanged(t *testing.T) {
	c := New()
	probeChar(t, c, subStateDef+"st = a/b/c.cns\n")
	before := map[string]bool{}
	for name := range c.files {
		before[name] = true
	}
	missingOf(t, c, "chars/x/x.def")
	if len(c.files) != len(before) {
		t.Fatalf("mounted %d files after the call, want %d", len(c.files), len(before))
	}
	for name := range c.files {
		if !before[name] {
			t.Errorf("the call mounted %q", name)
		}
	}
}

func TestMissingFiles_SearchesAFolderMountedUnderAnotherCase(t *testing.T) {
	c := New()
	probeChar(t, c, subStateDef+"st = Sub/a.cns\n")
	c.Mount("chars/x/sub/other.cns", []byte(""))
	want := []string{"chars/x/sub/a.cns", "chars/x/sub/a.cns.zss", "common/Sub/a.cns", "common/Sub/a.cns.zss"}
	got := missingOf(t, c, "chars/x/x.def")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestMissingFiles_VirtualizesASubfolderOfAFolderMountedUnderAnotherCase(t *testing.T) {
	c := New()
	probeChar(t, c, subStateDef+"st = Data/AI/x.cns\n")
	c.Mount("chars/x/data/other.cns", []byte(""))
	want := []string{"chars/x/data/AI/x.cns", "chars/x/data/AI/x.cns.zss", "common/Data/AI/x.cns", "common/Data/AI/x.cns.zss"}
	got := missingOf(t, c, "chars/x/x.def")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

// probeStoryboardChar mounts the probe character with an intro storyboard
// story/intro.def naming a sprite file, a sound file and a scene's music.
func probeStoryboardChar(t *testing.T, c *Core) {
	t.Helper()
	probeChar(t, c, "\n[Arcade]\nintro.storyboard = story/intro.def\n")
	c.Mount("chars/x/story/intro.def", []byte("[SceneDef]\nspr = intro.sff\nsnd = intro.snd\n\n[Scene 1]\nend.time = 30\nbgm = intro.mp3\n"))
}

func TestMissingFiles_ListsTheFilesOfAnIntroStoryboardOnceItsDefIsMounted(t *testing.T) {
	c := New()
	probeChar(t, c, "\n[Arcade]\nintro.storyboard = story/intro.def\n")
	got := missingOf(t, c, "chars/x/x.def")
	if !slices.Contains(got, "chars/x/story/intro.def") {
		t.Fatalf("files = %v, want the storyboard's def listed", got)
	}
	probeStoryboardChar(t, c)
	got = missingOf(t, c, "chars/x/x.def")
	for _, want := range []string{"chars/x/story/intro.sff", "chars/x/story/intro.snd", "chars/x/story/intro.mp3", "chars/x/story/sound/intro.mp3", "intro.mp3", "data/intro.mp3", "data/sound/intro.mp3"} {
		if !slices.Contains(got, want) {
			t.Errorf("files = %v, want %q listed", got, want)
		}
	}
}

func TestMissingFiles_StopsListingAStoryboardFileOnceMountedAndKeepsTheOthers(t *testing.T) {
	c := New()
	probeStoryboardChar(t, c)
	c.Mount("chars/x/story/intro.sff", []byte("x"))
	c.Mount("chars/x/story/intro.mp3", []byte("x"))
	got := missingOf(t, c, "chars/x/x.def")
	for _, name := range []string{"chars/x/story/intro.sff", "chars/x/story/intro.mp3"} {
		if slices.Contains(got, name) {
			t.Errorf("files = %v, mounted %q listed", got, name)
		}
	}
	if !slices.Contains(got, "chars/x/story/intro.snd") {
		t.Errorf("files = %v, want the sound file still listed", got)
	}
}

// A font the storyboard declares is asked for as its .def, then, once that is
// mounted, for the file the .def names (decision 037).
func TestMissingFiles_ListsTheFontOfAStoryboardAndTheFileItsDefNames(t *testing.T) {
	c := New()
	probeChar(t, c, "\n[Arcade]\nintro.storyboard = story/intro.def\n")
	c.Mount("chars/x/story/intro.def", []byte("[SceneDef]\nfont0 = Font.def\n\n[Scene 1]\nend.time = 30\n"))
	got := missingOf(t, c, "chars/x/x.def")
	for _, want := range []string{"chars/x/story/Font.def", "chars/x/story/font/Font.def", "font/Font.def", "data/font/Font.def"} {
		if !slices.Contains(got, want) {
			t.Errorf("files = %v, want %q listed", got, want)
		}
	}
	c.Mount("chars/x/story/Font.def", []byte("[Def]\nType = truetype\nSize = 20,20\nFile = Font.ttf\n"))
	got = missingOf(t, c, "chars/x/x.def")
	if !slices.Contains(got, "chars/x/story/Font.ttf") || slices.Contains(got, "chars/x/story/Font.def") {
		t.Errorf("files = %v, want the .ttf listed and the mounted .def not", got)
	}
}

// A palette file the .def names (pal1 = Colors/a.act) is looked for by the
// loader, so the web fetches it with the other files: without it a character
// is drawn in its sheet's own palette, whatever palette a replay or the
// select screen chose.
func TestMissingFiles_ListsThePaletteFilesTheDefNames(t *testing.T) {
	c := New()
	probeChar(t, c, "cmd = x.cmd\ncns = x.cns\nst = x.cns\npal1 = Colors/a.act\npal2 = Colors/b.act\n")
	got := missingOf(t, c, "chars/x/x.def")
	for _, want := range []string{"chars/x/Colors/a.act", "chars/x/Colors/b.act"} {
		if !slices.Contains(got, want) {
			t.Errorf("files = %v, want %q among them", got, want)
		}
	}
}
