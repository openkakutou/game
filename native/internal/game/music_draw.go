package game

import "github.com/openkakutou/engine/v2/evaluator"

// drawForMusic takes, before the first tick of each round, the number Ikemen GO draws as it chooses
// the round's music on a stage that names one, the file found or not (Music.act and tryPlay, v1.0.0,
// music.go:390-466, called by Stage.action before the fighters act, system.go:2810). The fighters
// share that sequence (Random): without it every later draw of the match is another number.
// shortcut: a stage with several musics to choose from draws once more, and the musics of the last
// round, of low life and of the victory draw when they start; the stage library reads one music only.
func (m *Match) drawForMusic() {
	if m.stage.MusicFile == "" {
		return
	}
	seed := &m.State.RandSeed
	if m.team != nil {
		seed = &m.team.Match.State.RandSeed
	}
	draw := evaluator.Context{RandSeed: *seed}
	evaluator.RandomRange(&draw, 0, 0)
	*seed = draw.RandSeed
}
