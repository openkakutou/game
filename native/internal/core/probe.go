package core

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/game/native/internal/game"
)

// probeFS is the mounted content as the character loader reads it, recording
// every name the loader asked for and did not find. It changes no answer.
type probeFS struct {
	files  fstest.MapFS
	missed map[string]bool
}

func (p *probeFS) recordMiss(name string, err error) {
	// The loader reads "" for a reference it rejects (../, absolute): not a file.
	if errors.Is(err, fs.ErrNotExist) && validName(name) {
		p.missed[name] = true
	}
}

func (p *probeFS) Open(name string) (fs.File, error) {
	f, err := p.files.Open(name)
	p.recordMiss(name, err)
	return f, err
}

// ReadDir is not recorded: a folder that is missing is not a file to fetch.
func (p *probeFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(p.files, name)
}

// maxProbePasses bounds the loader reruns: one pass per folder level of a
// state file path, and no real .def nests that deep.
const maxProbePasses = 8

// MissingFiles replies {"ok":true,"files":[...]}: the files the loader of the
// character def looked for under their exact path and found nowhere in the
// content, sorted. The web build fetches them and mounts them, then asks
// again.
func (c *Core) MissingFiles(def string) string {
	if !validName(def) {
		return fail("invalid file name %q: want a slash-separated path under the game root", def)
	}
	// The loader stops at the first missing folder of a path. Each missing
	// folder on the way to a missing state file is added to this copy as an
	// empty one, so the next pass looks for the file inside it.
	overlay := make(fstest.MapFS, len(c.files))
	for name, file := range c.files {
		overlay[name] = file
	}
	virtual := map[string]bool{}
	var probe *probeFS
	for pass := 0; pass < maxProbePasses; pass++ {
		probe = &probeFS{files: overlay, missed: map[string]bool{}}
		// The loader's error is not the reply: the misses it recorded are what
		// the caller asks for, and a missing one may be its cause.
		fighter, _ := matchLoader(probe).Fighter(def)
		if fighter == nil {
			break
		}
		probeStoryboards(probe, fighter)
		added := false
		for _, folder := range missingFolders(overlay, probe.missed, fighter.Missing) {
			if !virtual[folder] {
				virtual[folder] = true
				overlay[folder] = &fstest.MapFile{Mode: fs.ModeDir | 0o555}
				added = true
			}
		}
		if !added {
			break
		}
	}
	files := make([]string, 0, len(probe.missed))
	for name := range probe.missed {
		if !virtual[name] && !foundUnderAnotherCase(overlay, name) {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	b, err := json.Marshal(map[string]any{"ok": true, "files": files})
	if err != nil {
		return fail("cannot encode the missing files")
	}
	return string(b)
}

// probeStoryboards makes the probe ask for the sprite, sound, music and font files of
// the character's intro and ending storyboards, which the loader leaves to the
// game to read when the storyboard plays (game.LoadStoryboardAssets). A
// storyboard whose own file is not mounted yet has none to name: its next
// pass does.
func probeStoryboards(probe fs.FS, fighter *game.Fighter) {
	if fighter.Char == nil {
		return
	}
	for _, file := range []*character.StoryboardFile{fighter.Char.Intro, fighter.Char.Ending} {
		if file == nil {
			continue
		}
		// The misses are what the probe records; what loaded is not used.
		_, _ = game.LoadStoryboardAssets(probe, file)
		for _, name := range game.StoryboardMusicNames(file) {
			_, _ = fs.Stat(probe, name)
		}
		// The font files are named by the .def of each font, once it is mounted.
		for _, name := range game.StoryboardFontFiles(probe, file) {
			_, _ = fs.Stat(probe, name)
		}
	}
}

// missingFolders returns the misses that are a folder on the way to one of the
// entries: a miss equal to, or ending in "/" followed by, a folder prefix of an
// entry (the entry without its file name, or a shorter leading part of it).
// A miss whose parent holds an entry of the same name in another case is not
// one: the loader resolved that entry, so the folder exists under its own case.
func missingFolders(overlay fs.FS, missed map[string]bool, entries []string) []string {
	var folders []string
	for _, entry := range entries {
		parts := strings.Split(strings.ReplaceAll(entry, `\`, "/"), "/")
		for n := 1; n < len(parts); n++ {
			prefix := strings.Join(parts[:n], "/")
			for miss := range missed {
				if !endsLikeIgnoringCase(miss, prefix) {
					continue
				}
				if hasEntryIgnoringCase(overlay, miss) {
					continue
				}
				folders = append(folders, miss)
			}
		}
	}
	return folders
}

// endsLikeIgnoringCase reports whether miss is prefix, or ends in "/" followed
// by prefix, comparing component by component in any case: the loader spells a
// miss with the real-case folders it resolved before the exact missing one.
func endsLikeIgnoringCase(miss, prefix string) bool {
	missParts := strings.Split(miss, "/")
	prefixParts := strings.Split(prefix, "/")
	if len(missParts) < len(prefixParts) {
		return false
	}
	tail := missParts[len(missParts)-len(prefixParts):]
	for i, part := range prefixParts {
		if !strings.EqualFold(tail[i], part) {
			return false
		}
	}
	return true
}

// foundUnderAnotherCase reports whether name, or a folder on the way to it, is
// missing under its exact spelling but mounted under another case. The loader
// asked for the exact path first and then resolved the real one, so the exact
// path is not a file to fetch.
func foundUnderAnotherCase(fsys fs.FS, name string) bool {
	parts := strings.Split(name, "/")
	for n := 1; n <= len(parts); n++ {
		prefix := strings.Join(parts[:n], "/")
		if _, err := fs.Stat(fsys, prefix); err == nil {
			continue
		}
		if hasEntryIgnoringCase(fsys, prefix) {
			return true
		}
	}
	return false
}

// hasEntryIgnoringCase reports whether the parent folder of name holds an entry
// named like its last component, in any case. A missing parent holds none.
func hasEntryIgnoringCase(fsys fs.FS, name string) bool {
	entries, err := fs.ReadDir(fsys, path.Dir(name))
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), path.Base(name)) {
			return true
		}
	}
	return false
}

// matchLoader is the loader a match builds characters with, so the probe and
// the match search the same folders.
func matchLoader(fsys fs.FS) game.Loader {
	return game.DefaultLoader(fsys, game.CommonFolder(fsys))
}
