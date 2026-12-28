package ui

import "testing"

func TestShownLine_TypesANewLineInTwoCharacters(t *testing.T) {
	const line = `This...\nI don't trust yóu.`
	for _, c := range []struct{ typed, shown int }{{0, 0}, {7, 7}, {9, 8}, {10, 9}, {100, 26}} {
		text, shown := shownLine(line, c.typed)
		if text != "This...\nI don't trust yóu." || shown != c.shown {
			t.Errorf("typed %d: %q shows %d characters, want %d", c.typed, text, shown, c.shown)
		}
	}
	if text, shown := shownLine("plain", 3); text != "plain" || shown != 3 {
		t.Errorf("a line without a new line: %q, %d", text, shown)
	}
}

// The pictures hold the fighters of their match: they go with the dialogue, and a number never names another one.
func TestDialoguePictures_ForgetKeepsTheNumbersGoing(t *testing.T) {
	var p dialoguePictures
	first := p.number(facePicture{group: 9000, image: 1})
	p.forget()
	if len(p.pictures) != 0 || len(p.numbers) != 0 {
		t.Error("a picture is still held")
	}
	if again := p.number(facePicture{group: 9000, image: 1}); again == first {
		t.Errorf("number %d given twice", again)
	}
}
