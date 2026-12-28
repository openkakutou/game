package main

import (
	"bytes"
	"image/color"
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/snd"
)

func buildFromCensus(t *testing.T) (*Census, *Files) {
	t.Helper()
	census, err := ReadCensus("CENSUS.md")
	if err != nil {
		t.Fatal(err)
	}
	files, err := Build(census)
	if err != nil {
		t.Fatal(err)
	}
	return census, files
}

func TestCensusIsRead(t *testing.T) {
	census, _ := buildFromCensus(t)
	if len(census.Sparks) == 0 || len(census.Anims) == 0 || len(census.Sounds) == 0 {
		t.Fatalf("empty census: %d sparks, %d anims, %d sounds", len(census.Sparks), len(census.Anims), len(census.Sounds))
	}
}

func TestEveryCensusActionPlaysASprite(t *testing.T) {
	census, files := buildFromCensus(t)
	groups, err := sff.Load(bytes.NewReader(files.Sff))
	if err != nil {
		t.Fatal(err)
	}
	sprites := map[[2]int]sff.Sprite{}
	for _, group := range groups {
		for _, sprite := range group.Sprites {
			sprites[[2]int{sprite.Group, sprite.Image}] = sprite
		}
	}
	animations, err := air.Parse(bytes.NewReader(files.Air))
	if err != nil {
		t.Fatal(err)
	}
	actions := map[int]air.Animation{}
	for _, animation := range animations {
		actions[animation.Number] = animation
	}

	var wanted []int
	wanted = append(wanted, census.Sparks...)
	wanted = append(wanted, census.Anims...)
	wanted = append(wanted, requiredActions...)
	for _, number := range wanted {
		animation, ok := actions[number]
		if !ok {
			t.Errorf("action %d is missing from fightfx.air", number)
			continue
		}
		if len(animation.Frames) == 0 {
			t.Errorf("action %d has no frame", number)
		}
		for _, frame := range animation.Frames {
			sprite, ok := sprites[[2]int{frame.Group, frame.Image}]
			if !ok {
				t.Errorf("action %d shows sprite %d,%d, absent from fightfx.sff", number, frame.Group, frame.Image)
				continue
			}
			if sprite.AxisX != sprite.Width/2 || sprite.AxisY != sprite.Height/2 {
				t.Errorf("sprite %d,%d axis (%d,%d) is not the centre of %dx%d", frame.Group, frame.Image, sprite.AxisX, sprite.AxisY, sprite.Width, sprite.Height)
			}
		}
	}
}

func TestEveryCensusSoundDecodes(t *testing.T) {
	census, files := buildFromCensus(t)
	wanted := append([][2]int{}, census.Sounds...)
	wanted = append(wanted, requiredSounds...)
	for _, key := range wanted {
		if key[0] < 0 || key[1] < 0 {
			continue
		}
		sound, err := snd.DecodeSound(bytes.NewReader(files.Snd), key[0], key[1], nil)
		if err != nil {
			t.Errorf("sound %d,%d: %v", key[0], key[1], err)
			continue
		}
		if sound.Channels != 1 || sound.SampleRate != sampleRate || len(sound.PCM) == 0 {
			t.Errorf("sound %d,%d: %d channel(s) at %d Hz with %d samples, want mono at %d Hz and not empty", key[0], key[1], sound.Channels, sound.SampleRate, len(sound.PCM), sampleRate)
		}
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	_, first := buildFromCensus(t)
	_, second := buildFromCensus(t)
	if !bytes.Equal(first.Sff, second.Sff) || !bytes.Equal(first.Air, second.Air) || !bytes.Equal(first.Snd, second.Snd) {
		t.Error("two runs produced different bytes")
	}
}

// drawnPixels are the pixels sprite of the generator is meant to show: its
// indices through its palette, index 0 transparent.
func drawnPixels(t *testing.T, sprite sff.V1WriteSprite) []color.RGBA {
	t.Helper()
	pcx, err := sff.DecodePCX(sprite.PixelData)
	if err != nil {
		t.Fatal(err)
	}
	pixels := make([]color.RGBA, len(pcx.Pixels))
	for i, index := range pcx.Pixels {
		if index == 0 {
			continue
		}
		pixels[i] = color.RGBA{sprite.Palette[3*int(index)], sprite.Palette[3*int(index)+1], sprite.Palette[3*int(index)+2], 255}
	}
	return pixels
}

// Ikemen GO finds a sprite's palette after the 0x0C marker that ends its
// pixels (image.go, readSpriteV1); a committed file without the marker would
// show every sprite in colours read from the middle of its pixels.
func TestCommittedFightFxIsReadAsGenerated(t *testing.T) {
	data, err := os.ReadFile("../../common/fightfx.sff")
	if err != nil {
		t.Fatal(err)
	}
	reader := bytes.NewReader(data)
	for group, e := range effects {
		for frame := 0; frame < e.frames; frame++ {
			sprite, err := spriteFor(group, frame)
			if err != nil {
				t.Fatal(err)
			}
			got, _, _, err := sff.ResolveSpritePixels(reader, group, frame, nil)
			if err != nil {
				t.Errorf("sprite %d,%d: %v", group, frame, err)
				continue
			}
			if !slices.Equal(got, drawnPixels(t, sprite)) {
				t.Errorf("sprite %d,%d is not drawn in the colours the generator gave it", group, frame)
			}
		}
	}
}

// A dust lasts what Ikemen GO v1.0.0's does (data/fightfx.air, action 120).
func TestGroundDustLastsAsInIkemenGo(t *testing.T) {
	_, files := buildFromCensus(t)
	animations, err := air.Parse(bytes.NewReader(files.Air))
	if err != nil {
		t.Fatal(err)
	}
	dust := slices.IndexFunc(animations, func(a air.Animation) bool { return a.Number == 120 })
	ticks := 0
	for _, frame := range animations[dust].Frames {
		ticks += frame.Time
	}
	if ticks != 27 {
		t.Errorf("the dust lasts %d ticks, want 27", ticks)
	}
}
