package game

import (
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
)

// A storyboard file with the stage-format sections of two backgrounds, "sheet"
// and "other", written as the corpus does (Marvel/Thor/intro.def): the section
// names carry the background's name, in any case, and the [Begin Action]
// blocks are the storyboard's own.
const backgroundDef = `[SceneDef]
spr = intro.sff
[Scene 0]
bg.name = Sheet
end.time = 10

[sheetdef]
[sheet]; back
type = normal
spriteno = 15,0
start = -160,0
layerno = 1
[Sheet hand]
type = anim
actionno = 30
start = 0,270

[SHEETCTRLDEF]
looptime = 100
[sheetctrl]
type = velset
x = 0
y = -5

[otherdef]
[other]
type = normal
spriteno = 99,0

[Begin Action 30]
30,1, 0,0, 4
`

func TestStoryboardPlayer_BackgroundIsTheStageFormatSectionsOfItsName(t *testing.T) {
	file := sbFile(storyboard.SceneDef{}, nil, sbScene(10, sbSprite(1)))
	file.Storyboard.Scenes[0].BackgroundName = "Sheet"
	file.File, file.Dir = `back\intro.def`, "chars/k/back"
	fsys := fstest.MapFS{"chars/k/back/intro.def": {Data: []byte(backgroundDef)}}
	p := NewStoryboardPlayer(file, character.StoryboardFiles{}, fsys, func(int) int { return 0 })

	bg := p.Background("Sheet")
	if bg == nil {
		t.Fatal("no background for the name the scene gave")
	}
	if len(bg.Elements) != 2 {
		t.Fatalf("elements = %d, want the 2 [sheet] ones and not [other]'s", len(bg.Elements))
	}
	back, hand := bg.Elements[0], bg.Elements[1]
	if back.Sprite.Group != 15 || back.LayerNo != 1 || back.StartX != -160 {
		t.Errorf("first element = %+v, want sprite 15, layerno 1, start -160", back)
	}
	if hand.ActionNumber != 30 || len(bg.Animations[30].Frames) != 1 {
		t.Errorf("second element action %d with %d frames, want action 30 with its [Begin Action] frame", hand.ActionNumber, len(bg.Animations[30].Frames))
	}
	if len(bg.BGCtrlDefs) != 1 || bg.BGCtrlDefs[0].LoopTime != 100 || len(bg.BGCtrlDefs[0].Controllers) != 1 {
		t.Errorf("controllers = %+v, want the one group of the name, with its controller", bg.BGCtrlDefs)
	}
}

// A storyboard may hold another background, one called "BG" among them: it is
// not the one the scene names.
func TestStoryboardPlayer_BackgroundLeavesOutABackgroundNamedBG(t *testing.T) {
	file := sbFile(storyboard.SceneDef{}, nil, sbScene(10, sbSprite(1)))
	file.Storyboard.Scenes[0].BackgroundName = "sheet"
	fsys := fstest.MapFS{"intro.def": {Data: []byte(backgroundDef + "\n[BGdef]\n[BG far]\ntype = normal\nspriteno = 7,0\n")}}
	bg := NewStoryboardPlayer(file, character.StoryboardFiles{}, fsys, func(int) int { return 0 }).Background("sheet")
	if bg == nil || len(bg.Elements) != 2 {
		t.Errorf("background %+v, want the two [sheet] elements only", bg)
	}
}

func TestStoryboardPlayer_BackgroundIsNilWithoutSectionsOrFile(t *testing.T) {
	file := sbFile(storyboard.SceneDef{}, nil, sbScene(10, sbSprite(1)))
	file.Storyboard.Scenes[0].BackgroundName = "nothere"
	fsys := fstest.MapFS{"intro.def": {Data: []byte(backgroundDef)}}
	if bg := NewStoryboardPlayer(file, character.StoryboardFiles{}, fsys, func(int) int { return 0 }).Background("nothere"); bg != nil {
		t.Errorf("background of a name with no section = %+v, want none", bg)
	}
	file.Storyboard.Scenes[0].BackgroundName = "sheet"
	if bg := NewStoryboardPlayer(file, character.StoryboardFiles{}, fstest.MapFS{}, func(int) int { return 0 }).Background("sheet"); bg != nil {
		t.Errorf("background of an unreadable storyboard = %+v, want none", bg)
	}
}

func TestStoryboardPlayer_ViewCarriesTheLayerNumbers(t *testing.T) {
	layer := sbSprite(1)
	layer.LayerNo = 1
	scene := sbScene(5, layer)
	scene.ClearColor = [3]int{1, 2, 3}
	scene.ClearLayerNo = 2
	p := newSB(sbFile(storyboard.SceneDef{}, nil, scene))
	p.Tick()
	v := p.View()
	if v.ClearLayerNo != 2 || v.Layers[0].LayerNo != 1 {
		t.Errorf("clear layer %d, layer number %d; want 2 and 1", v.ClearLayerNo, v.Layers[0].LayerNo)
	}
}
