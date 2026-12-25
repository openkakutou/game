package game

import (
	"bytes"
	"io/fs"
	"log"
	"path"
	"strings"

	"github.com/openkakutou/stage"
)

// A scene's bg.name names a background in the storyboard file itself, in the
// stage format: [<name>Def], [<name> ...] elements, [<name>CtrlDef] and
// [<name>Ctrl] controllers, using the storyboard's sprite sheet and its own
// [Begin Action N] blocks (loadBGDef, bgdef.go:46-150 @ 54d4148a).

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
		parsed, err := stage.ParseBackground(bytes.NewReader(text), bg)
		if err != nil || len(parsed.Elements) == 0 {
			if err != nil {
				log.Printf("storyboard %s: background %q not read: %v", p.File.File, bg, err)
			}
			continue
		}
		p.backgrounds[bg] = &parsed
	}
}
