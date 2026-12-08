package game

import (
	"io/fs"
	"log"
	"path"
	"strings"

	"github.com/openkakutou/stage"
)

// A scene's bg.name names a background in the storyboard file itself, in the
// stage format: [<name>Def], [<name> ...] elements, [<name>CtrlDef] and
// [<name>Ctrl] controllers, using the storyboard's sprite sheet and its own
// [Begin Action N] blocks (loadBGDef, bgdef.go:46-150 @ 54d4148a). The stage
// library only parses the prefix "BG", so the sections are renamed to it
// before parsing.
// shortcut: the rewrite of the section names stands in for a stage library
// function that takes the prefix; replace it when the library has one.

// Background is the background the scenes call name, drawn with the camera at
// 0,0 and scale 1 (storyboard.go:1095-1099), nil when the storyboard has no
// section of that name or could not be read.
func (p *StoryboardPlayer) Background(name string) *stage.Stage {
	return p.backgrounds[strings.ToLower(name)]
}

// loadBackgrounds parses the background of every scene that names one, once
// per name. A storyboard file that cannot be read, or a name it has no
// section of, plays without that background (one warning for the file).
func (p *StoryboardPlayer) loadBackgrounds() {
	var names []string
	for i := range p.File.Storyboard.Scenes {
		name := strings.ToLower(p.File.Storyboard.Scenes[i].BackgroundName)
		if name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return
	}
	name := p.find(path.Base(strings.ReplaceAll(p.File.File, `\`, "/")), "")
	text, err := fs.ReadFile(p.fsys, name)
	if err != nil {
		log.Printf("storyboard %s: background not read: %v", p.File.File, err)
		return
	}
	p.backgrounds = map[string]*stage.Stage{}
	for _, bg := range names {
		if _, done := p.backgrounds[bg]; done {
			continue
		}
		parsed, err := stage.Parse(strings.NewReader(renameBackground(string(text), bg)))
		if err != nil || len(parsed.Elements) == 0 {
			if err != nil {
				log.Printf("storyboard %s: background %q not read: %v", p.File.File, bg, err)
			}
			continue
		}
		p.backgrounds[bg] = &parsed
	}
}

// renameBackground returns text with the sections of the background name
// (lower case) renamed to the stage format's: [name] and [name ...] become
// [BG name ...], [namedef] [BGdef], [namectrldef] and [namectrl]
// [BGCtrlDef name] and [BGCtrl name]. Comments after a header are dropped, as
// the library would. Other sections are left as they are.
func renameBackground(text, name string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		header, ok := sectionName(line)
		if !ok {
			continue
		}
		lines[i] = renamedHeader(header, name, line)
	}
	return strings.Join(lines, "\n")
}

// sectionName is the text between the brackets of a section header line, the
// comment after it dropped.
func sectionName(line string) (string, bool) {
	line, _, _ = strings.Cut(line, ";")
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
		return "", false
	}
	return strings.TrimSpace(line[1 : len(line)-1]), true
}

// renamedHeader is the stage-format header of the section header of the
// background name, or line itself when the section is not one of it. Only an
// element's header may carry more than the name (bgdef.go:55-64).
func renamedHeader(header, name, line string) string {
	lower := strings.ToLower(header)
	switch lower {
	case name:
		return "[BG " + name + "]"
	case name + "def":
		return "[BGdef]"
	case name + "ctrldef":
		return "[BGCtrlDef " + name + "]"
	case name + "ctrl":
		return "[BGCtrl " + name + "]"
	}
	space := strings.IndexAny(lower, " \t")
	if space < 0 || lower[:space] != name {
		return line
	}
	return "[BG " + strings.TrimSpace(lower[space+1:]) + "]"
}
