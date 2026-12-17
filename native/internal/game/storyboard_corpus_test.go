package game

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/def"
	"github.com/openkakutou/character/storyboard"
)

// corpusTickLimit is ten minutes of ticks: no storyboard of the corpus runs
// longer without input.
const corpusTickLimit = 10 * 60 * TickRateHz

// reachableScenes is the scenes a storyboard plays when nobody presses a key:
// from its start scene, a scene's jump or else the next one, until the end. It
// reports false when the chain comes back to a scene (the storyboard never
// ends by itself).
func reachableScenes(sb *storyboard.Storyboard) (scenes []int, ends bool) {
	for i := sb.SceneDef.StartScene; i >= 0 && i < len(sb.Scenes); {
		if slices.Contains(scenes, i) {
			return scenes, false
		}
		scenes = append(scenes, i)
		scene := sb.Scenes[i]
		if scene.Jump != nil && *scene.Jump != i {
			i = *scene.Jump
		} else {
			i++
		}
	}
	return scenes, true
}

// TestCorpus_Storyboards_EveryPlayableOnePlaysToItsEnd plays the intro and
// ending of every character of the ikemen-quick-versus corpus whose storyboard
// the library reads, with no input: it must end within ten minutes and visit
// every scene it reaches.
func TestCorpus_Storyboards_EveryPlayableOnePlaysToItsEnd(t *testing.T) {
	root := filepath.Join(os.Getenv("HOME"), "workspace", "ikemen-quick-versus", "chars")
	if _, err := os.Stat(root); err != nil {
		t.Skip("ikemen-quick-versus corpus not found")
	}
	fsys := os.DirFS(root)
	played, unreadable, looping, noReference, musicStarts := 0, 0, 0, 0, 0
	_ = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(name), ".def") {
			return nil
		}
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil
		}
		info, err := def.Parse(strings.NewReader(string(raw)))
		if err != nil || (info.IntroStoryboard == "" && info.EndingStoryboard == "") {
			noReference++
			return nil
		}
		c, err := character.LoadFS(fsys, name)
		if err != nil {
			return nil
		}
		for kind, file := range map[string]*character.StoryboardFile{"intro": c.Intro, "ending": c.Ending} {
			if file == nil {
				continue
			}
			if !StoryboardPlayable(file) {
				unreadable++
				continue
			}
			want, ends := reachableScenes(&file.Storyboard)
			if !ends {
				looping++
				continue
			}
			visited, endedAt, music := playToEnd(file, fsys)
			musicStarts += music
			label := name + " " + kind
			if endedAt == 0 {
				t.Errorf("%s: still playing after %d ticks", label, corpusTickLimit)
				continue
			}
			if !slices.Equal(visited, want) {
				t.Errorf("%s: scenes visited %v, want %v", label, visited, want)
			}
			played++
		}
		return nil
	})
	t.Logf("storyboards played to their end: %d (%d music files found and started), unreadable or without a start scene: %d, jumping back for ever: %d, characters without one: %d", played, musicStarts, unreadable, looping, noReference)
	if played == 0 {
		t.Error("no storyboard of the corpus was played")
	}
}

// playToEnd plays file, read from fsys, with no input and returns
// the scenes it visited in order, the tick it ended at (0 when it did not end)
// and how many music files it started.
func playToEnd(file *character.StoryboardFile, fsys fs.FS) (visited []int, endedAt, musicStarts int) {
	files, _ := character.LoadStoryboardFiles(fsys, file, storyboardSearchDirs...) // a missing file plays without
	p := NewStoryboardPlayer(file, files, fsys, func(int) int { return 0 })
	var cues []StoryboardMusic
	for tick := 1; tick <= corpusTickLimit; tick++ {
		p.Tick()
		cues = p.DrainMusic(cues)
		for _, c := range cues {
			if !c.Stop {
				musicStarts++
			}
		}
		if !p.Active() {
			return visited, tick, musicStarts
		}
		if len(visited) == 0 || visited[len(visited)-1] != p.scene {
			visited = append(visited, p.scene)
		}
	}
	return visited, 0, musicStarts
}

// The ending of Scarlet Witch has a text layer in a TrueType font: once the
// scene starts, its first character shows after the scene's fade-in, and the
// dialogue types on at one character every textdelay ticks.
func TestCorpus_Storyboards_ScarletWitchEndingTypesItsDialogueInItsTrueTypeFont(t *testing.T) {
	root := filepath.Join(os.Getenv("HOME"), "workspace", "ikemen-quick-versus", "chars")
	if _, err := os.Stat(root); err != nil {
		t.Skip("ikemen-quick-versus corpus not found")
	}
	fsys := os.DirFS(root)
	c, err := character.LoadFS(fsys, "Marvel/Scarlet Witch/Scarlet Witch.def")
	if err != nil || c.Ending == nil {
		t.Skipf("the character or its ending is not readable: %v", err)
	}
	files, _ := character.LoadStoryboardFiles(fsys, c.Ending, storyboardSearchDirs...)
	p := NewStoryboardPlayer(c.Ending, files, fsys, func(int) int { return 0 })
	if len(p.fonts.fonts) != 1 || p.fonts.fonts[0].ttf == nil {
		t.Fatalf("fonts = %+v, want the one TrueType font", p.fonts.fonts)
	}
	counts := map[int]int{}
	for tick := 1; tick <= 400 && p.Active(); tick++ {
		p.Tick()
		if texts := p.View().Texts; len(texts) > 0 {
			counts[tick] = len(texts[0].Glyphs)
		}
	}
	first, last := 0, 0
	for tick, n := range counts {
		if first == 0 || tick < first {
			first = tick
		}
		last = max(last, n)
	}
	if first == 0 || counts[first] != 1 {
		t.Fatalf("text first shown at tick %d with %d glyphs, want 1", first, counts[first])
	}
	// textdelay 5: the second glyph comes five ticks after the first.
	if counts[first+4] != 1 || counts[first+5] != 2 {
		t.Errorf("glyphs %d, %d, %d at ticks %d+4, +5; want 1 then 2", counts[first+4], counts[first+5], counts[first+6], first)
	}
	if last < 20 {
		t.Errorf("at most %d glyphs typed in 400 ticks, want a sentence", last)
	}
}
