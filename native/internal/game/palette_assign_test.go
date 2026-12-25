package game

import (
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/character"
)

// A fighter takes the first of its default palettes no other fighter of its
// character wears (start.f_selectPal without a button, start.lua:631-635);
// when all of them are worn, a random one of the character's palettes still
// free, and when none is free, a random one of them (start.lua:640-651).
func TestPickPalette_TakesTheFirstFreeDefaultThenARandomFreeOne(t *testing.T) {
	last := func(n int) int { return n - 1 }
	for _, c := range []struct {
		name                      string
		defaults, available, worn []int
		want                      int
	}{
		{"first default", []int{1, 2, 3, 4}, []int{1, 2, 3, 4, 5, 6}, nil, 1},
		{"second default when the first is worn", []int{1, 2, 3, 4}, []int{1, 2, 3, 4, 5, 6}, []int{1}, 2},
		{"a default after the worn ones", []int{3, 1}, []int{1, 2, 3}, []int{3}, 1},
		{"the last free palette when every default is worn", []int{1}, []int{1, 2, 3, 4}, []int{1}, 4},
		{"the last palette when none is free", []int{1}, []int{1, 2}, []int{1, 2}, 2},
		{"palette 1 for a character with a single palette", []int{1}, []int{1}, []int{1}, 1},
	} {
		worn := map[int]bool{}
		for _, n := range c.worn {
			worn[n] = true
		}
		if got := pickPalette(c.defaults, c.available, worn, last); got != c.want {
			t.Errorf("%s: pickPalette = %d, want %d", c.name, got, c.want)
		}
	}
}

// The defaults Ikemen GO hands the select screen keep the ones that are at most
// as many as the palettes the character has, in the order written, and fall
// back to palette 1 (getCharInfo, script.go:3475-3486).
func TestDefaultPalettes_KeepsTheOnesWithinTheCharactersPaletteCount(t *testing.T) {
	for _, c := range []struct {
		name               string
		written, available []int
		want               []int
	}{
		{"all within", []int{1, 2, 3, 4}, []int{1, 2, 3, 4, 5, 6}, []int{1, 2, 3, 4}},
		{"one beyond the count", []int{2, 9}, []int{1, 2}, []int{2}},
		{"zero and negative dropped", []int{0, -1, 2}, []int{1, 2, 3}, []int{2}},
		{"none written", nil, []int{1, 2}, []int{1}},
		{"none within", []int{7}, []int{1, 2}, []int{1}},
	} {
		if got := defaultPalettes(c.written, len(c.available)); !slices.Equal(got, c.want) {
			t.Errorf("%s: defaultPalettes = %v, want %v", c.name, got, c.want)
		}
	}
}

// Quick versus gives a character's players the palettes 1, 2, 3 and so on in
// player order, the first one free of 1 to 12 for the name as it was typed
// (main.f_commandLine, main.lua:1056-1066), and -pN.color wins.
func TestCommandLinePalettes_TakeTheFirstFreeOneForTheSameName(t *testing.T) {
	for _, c := range []struct {
		name   string
		decls  [2]string
		colors [2]int
		want   [2]int
	}{
		{"the same name twice", [2]string{"kfm", "kfm"}, [2]int{}, [2]int{1, 2}},
		{"two names", [2]string{"kfm", "ken"}, [2]int{}, [2]int{1, 1}},
		{"the same character by two spellings", [2]string{"kfm", "kfm/kfm.def"}, [2]int{}, [2]int{1, 1}},
		{"player 2 asks for 5", [2]string{"kfm", "kfm"}, [2]int{0, 5}, [2]int{1, 5}},
		{"player 1 asks for 1 and player 2 for nothing", [2]string{"kfm", "kfm"}, [2]int{1, 0}, [2]int{1, 2}},
		{"player 1 asks for 2 and player 2 for nothing", [2]string{"kfm", "kfm"}, [2]int{2, 0}, [2]int{2, 1}},
	} {
		if got := commandLinePalettes(c.decls, c.colors); got != c.want {
			t.Errorf("%s: palettes = %v, want %v", c.name, got, c.want)
		}
	}
}

// KFM (the reference character) has SFF v2 palettes 1 to 12 and writes
// pal.defaults 1,2,3,4: two of them in one match wear 1 and 2.
func TestLoadFighter_ReadsThePalettesAndTheDefaultsOfTheDef(t *testing.T) {
	f, err := LoadFighter(os.DirFS(reference), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 2, 3, 4}; !slices.Equal(f.PalDefaults, want) {
		t.Errorf("PalDefaults = %v, want %v", f.PalDefaults, want)
	}
	if got := f.AvailablePalettes(os.DirFS(reference)); !slices.Equal(got, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}) {
		t.Errorf("AvailablePalettes = %v, want 1 to 12", got)
	}
}

// Two fighters of one character in a match started from the menus wear its
// first two default palettes, a third its third, and another character's
// palettes are its own.
func TestPaletteTable_GivesTheSameCharacterItsDefaultsInOrder(t *testing.T) {
	fsys := os.DirFS(reference)
	kfm, err := LoadFighter(fsys, "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	table := newPaletteTable(fsys, nil)
	var got []int
	for range 3 {
		got = append(got, table.pick("chars/kfm/kfm.def", kfm))
	}
	got = append(got, table.pick("chars/other/other.def", kfm))
	if want := []int{1, 2, 3, 1}; !slices.Equal(got, want) {
		t.Errorf("palettes = %v, want %v", got, want)
	}
}

// Kung Fu Man's [Palette Keymap]: buttons a, b, c, x, y, z are palettes 4, 5,
// 6, 1, 2, 3 and start with them 10, 11, 12, 7, 8, 9.
var kfmKeymap = [PaletteMax]int{4, 5, 6, 1, 2, 3, 10, 11, 12, 7, 8, 9}

func wornSet(palettes ...int) map[int]bool {
	worn := map[int]bool{}
	for _, n := range palettes {
		worn[n] = true
	}
	return worn
}

func allPalettes() []int { return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12} }

// The cases marked "real" were seen in the real Ikemen GO select screen (nightly
// @ 54d4148a, Kung Fu Man alone on the grid, paletteselect = 0, Docker): buttons
// a then a gave 4 then 5; x then x gave 1 then 2; c then c gave 6 then 1;
// y then x gave 2 then 1; start+x gave 7 and start+a gave 10; four a's in a
// team of two against a team of two gave 4, 5, 6 and 1.
func TestPickPaletteByButton_FollowsTheKeymapAndTheNextFreePalette(t *testing.T) {
	for _, c := range []struct {
		name   string
		button int
		worn   []int
		want   int
	}{
		{"real: button a is palette 4", 1, nil, 4},
		{"real: a again takes the next, 5", 1, []int{4}, 5},
		{"real: a a a gives 6 to the third", 1, []int{4, 5}, 6},
		{"real: a four times wraps to 1", 1, []int{4, 5, 6}, 1},
		{"real: x is palette 1", 4, nil, 1},
		{"real: x when 1 is worn gives 2", 4, []int{1}, 2},
		{"real: c is palette 6", 3, nil, 6},
		{"real: c when 6 is worn wraps to 1", 3, []int{6}, 1},
		{"real: y is palette 2", 5, nil, 2},
		{"real: start and x is palette 7", 10, nil, 7},
		{"real: start and a is palette 10", 7, nil, 10},
		{"a palette above 6 that is worn cycles over all 12", 10, []int{7}, 8},
		{"every palette of the cycle worn: the first free one above, 7", 1, []int{1, 2, 3, 4, 5, 6}, 7},
	} {
		got := pickPaletteByButton(c.button, kfmKeymap, nil, allPalettes(), wornSet(c.worn...))
		if got != c.want {
			t.Errorf("%s: palette = %d, want %d", c.name, got, c.want)
		}
	}
}

// Without a [Palette Keymap] a button is its own number (a = 1 ... z = 6,
// start and a = 7); a palette the character lacks becomes the next one it has
// (validatePal, system.go:5322-5342), and one worn the next free one of 1 to
// 12 from there, then from 1 (resolvePalConflict, start.lua:3624-3653).
func TestPickPaletteByButton_GivesACharacterWithFewPalettesItsNextOne(t *testing.T) {
	for _, c := range []struct {
		name      string
		button    int
		available []int
		worn      []int
		want      int
	}{
		{"no keymap: button b is 2", 2, []int{1, 2, 3}, nil, 2},
		{"a palette it lacks becomes the next it has", 2, []int{1, 3}, nil, 3},
		{"beyond its last it comes back to its first", 5, []int{1, 3}, nil, 1},
		{"a single palette is kept by both fighters", 3, []int{1}, []int{1}, 1},
		{"worn: the next free one after the cycle", 1, []int{1, 3}, []int{1}, 3},
	} {
		got := pickPaletteByButton(c.button, [PaletteMax]int{}, nil, c.available, wornSet(c.worn...))
		if got != c.want {
			t.Errorf("%s: palette = %d, want %d", c.name, got, c.want)
		}
	}
}

// The cycle a worn palette moves along is 1 to 6, with the defaults above 6 the
// character writes added in order (start.lua:575-598).
func TestPickPaletteByButton_CyclesOverTheDefaultsAboveSix(t *testing.T) {
	got := pickPaletteByButton(1, [PaletteMax]int{}, []int{1, 8}, allPalettes(), wornSet(1))
	if got != 2 {
		t.Errorf("1 worn, defaults 1 and 8: palette = %d, want 2", got)
	}
	got = pickPaletteByButton(6, [PaletteMax]int{}, []int{1, 8}, allPalettes(), wornSet(6))
	if got != 8 {
		t.Errorf("6 worn, defaults 1 and 8: palette = %d, want 8 (the cycle is 1 to 6 then 8)", got)
	}
}

func TestLoadFighter_ReadsThePaletteKeymapOfTheDef(t *testing.T) {
	f, err := LoadFighter(os.DirFS(reference), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	if f.PalKeymap != kfmKeymap {
		t.Errorf("PalKeymap = %v, want %v", f.PalKeymap, kfmKeymap)
	}
}

func TestLifebarName_IsLifebarnameThenDisplaynameThenName(t *testing.T) {
	for _, c := range []struct {
		name string
		char character.Character
		want string
	}{
		{"lifebarname first", character.Character{Name: "Phoenix", DisplayName: "Dark Phoenix", LifebarName: "DP"}, "DP"},
		{"displayname when there is no lifebarname", character.Character{Name: "Phoenix", DisplayName: "Dark Phoenix"}, "Dark Phoenix"},
		{"name when there is neither", character.Character{Name: "Phoenix"}, "Phoenix"},
		{"nothing when the .def names nothing", character.Character{Author: "x"}, ""},
	} {
		if got := lifebarName(&c.char); got != c.want {
			t.Errorf("%s: lifebarName() = %q, want %q", c.name, got, c.want)
		}
	}
}

// A palette number a [Palette Keymap] writes that no character has plays as
// palette 1 (char.go:4302-4306); a key left out keeps the button's own number.
func TestButtonPalettes_AWrittenNumberThatIsNoPaletteIsPalette1(t *testing.T) {
	got := buttonPalettes(map[string]int{"a": 0, "b": 13, "x": 5, "z2": -1})
	if want := [PaletteMax]int{0: 1, 1: 1, 3: 5, 11: 1}; got != want {
		t.Errorf("palettes = %v, want %v", got, want)
	}
	if pal := keymapped(3, got); pal != 3 {
		t.Errorf("button c, left out = palette %d, want its own number 3", pal)
	}
}

func TestLoadFighter_HasTheNameTheLifebarShows(t *testing.T) {
	f, err := LoadFighter(os.DirFS(reference), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	if f.LifebarName != "Kung Fu Man" {
		t.Errorf("LifebarName = %q, want the .def's", f.LifebarName)
	}
}
