package game

import (
	"os"
	"slices"
	"testing"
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
