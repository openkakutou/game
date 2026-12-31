package glcount

import "testing"

func TestSince_IsWhatWasSentAfterTheSnapshot(t *testing.T) {
	before := Sent
	Sent.Draws += 3
	Sent.BufferBytes += 100
	Sent.TexturesMade += 2
	Sent.TexturesDeleted++
	got := Sent.Since(before)
	want := Counts{Draws: 3, BufferBytes: 100, TexturesMade: 2, TexturesDeleted: 1}
	if got != want {
		t.Errorf("Since = %+v, want %+v", got, want)
	}
}

func TestAlive_IsWhatWasMadeLessWhatWasDeleted(t *testing.T) {
	c := Counts{TexturesMade: 5, TexturesDeleted: 2, BuffersMade: 4, BuffersDeleted: 4}
	if c.TexturesAlive() != 3 || c.BuffersAlive() != 0 {
		t.Errorf("alive: %d textures, %d buffers, want 3 and 0", c.TexturesAlive(), c.BuffersAlive())
	}
}
