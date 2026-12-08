package game

import (
	"io/fs"
	"log"
	"path"

	"github.com/openkakutou/character"
)

// The intro and ending screens play a storyboard of the character that side 1
// picked first, as Ikemen GO's default.lua does (default.lua:7-8 and 22-25 @
// 54d4148a): the intro before the first fight of a run, the ending after the
// last. A character without a storyboard, or whose storyboard could not be
// read, skips the screen; Ikemen GO then falls back to the motif's default
// ending (default.lua:23-24), which the screenpack format does not have.

// introOfSide1 is the intro storyboard of the character side 1 picked first.
// It loads the character once more than the fights do; one that cannot be
// loaded has no intro here, and the fight reports the failure.
func (f *Flow) introOfSide1() *character.StoryboardFile {
	fighter, err := f.Loader.Fighter(f.Chars[f.Picks[0]].DefPath)
	if err != nil || fighter.Char == nil {
		return nil
	}
	return fighter.Char.Intro
}

// endingOfSide1 is the ending storyboard of the character side 1 fought the
// last fight with.
func (f *Flow) endingOfSide1() *character.StoryboardFile {
	if f.Fighters[0] == nil || f.Fighters[0].Char == nil {
		return nil
	}
	return f.Fighters[0].Char.Ending
}

// storyboardSearchDirs are the folders, after the storyboard's own, where its
// sprite, sound and music files are looked for: the content root, then data/
// (SearchFile, common.go:646-740 @ 54d4148a).
var storyboardSearchDirs = []string{".", "data"}

// LoadStoryboardAssets reads the sprite and sound files of file from fsys,
// looking where the player looks for the rest of its files.
func LoadStoryboardAssets(fsys fs.FS, file *character.StoryboardFile) (character.StoryboardFiles, error) {
	return character.LoadStoryboardFiles(fsys, file, storyboardSearchDirs...)
}

// storyboardRoots are the folders a storyboard's files are looked for in: its
// own, then the content root and data/.
func storyboardRoots(file *character.StoryboardFile) []string {
	return append([]string{file.Dir}, storyboardSearchDirs...)
}

// StoryboardMusicNames are the names, in the order the player looks for them,
// of the files the music of a storyboard's scenes may be: each folder of
// storyboardRoots, itself then its sound/ folder (SearchFile, common.go:
// 646-740 @ 54d4148a). The web asks for them to mount what exists
// (decision 037).
func StoryboardMusicNames(file *character.StoryboardFile) []string {
	if file.Dir == "" {
		return nil
	}
	var names []string
	for _, scene := range file.Storyboard.Scenes {
		for _, track := range scene.Music {
			names = append(names, storyboardNames(file, track.File, "", "sound")...)
		}
	}
	return names
}

// storyboardNames are the names file may have in the folders of
// storyboardRoots, each looked in at the subfolders in order ("" for the
// folder itself).
func storyboardNames(file *character.StoryboardFile, name string, subfolders ...string) []string {
	var names []string
	for _, root := range storyboardRoots(file) {
		for _, sub := range subfolders {
			names = append(names, path.Join(root, sub, name))
		}
	}
	return names
}

// enterStoryboard shows the storyboard file, or goes on when there is none to
// play. Its sprite and sound files are read now: the character library leaves
// them out of Load. One that fails is logged and played without, as Ikemen GO
// does (storyboard.go:561-647 @ 54d4148a).
func (f *Flow) enterStoryboard(file *character.StoryboardFile) {
	if !StoryboardPlayable(file) {
		f.afterStoryboard()
		return
	}
	files, err := LoadStoryboardAssets(f.FS, file)
	if err != nil {
		log.Printf("storyboard %s: %v", file.File, err)
	}
	f.Storyboard = NewStoryboardPlayer(file, files, f.FS, f.Rand)
	f.Screen = ScreenStoryboard
}

// tickStoryboard plays one tick of the storyboard and goes on when it ends.
func (f *Flow) tickStoryboard() {
	f.Storyboard.Tick()
	if f.Storyboard.Active() {
		return
	}
	f.Storyboard = nil
	f.afterStoryboard()
}

// afterStoryboard shows the step after the intro or ending, the main menu when
// it was the last.
func (f *Flow) afterStoryboard() {
	if f.Step+1 >= len(f.Mode.Flow) {
		f.toMenu()
		return
	}
	f.enter(f.Step+1, false)
}
