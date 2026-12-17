package game

// aiRampTable is one of Ikemen GO's AI level ramps, as configured: the
// "match, difficulty offset" pair of its start and of its end. extendAIRamp
// says at which matches the levels apply.
type aiRampTable struct {
	startMatch, startDiff, endMatch, endDiff int
}

// Ikemen GO's default ramps (src/resources/defaultConfig.ini:362-373 @ 54d4148a).
var (
	arcadeRamp   = aiRampTable{startMatch: 2, startDiff: 0, endMatch: 4, endDiff: 2}
	teamRamp     = aiRampTable{startMatch: 1, startDiff: 0, endMatch: 3, endDiff: 2}
	survivalRamp = aiRampTable{startMatch: 0, startDiff: -3, endMatch: 16, endDiff: 4}
)

// extendAIRamp is a literal port of Ikemen GO's start.f_aiRamp
// (start.lua:203-234 @ 54d4148a): it appends to levels the level of the
// matches up to the larger of rosterLen and currentMatch, and returns them.
// The level of match m is levels[m-1].
//
// Two quirks of the port are kept: the first call's loop starts at 0, so the
// levels come one match later than the comments of Ikemen GO's config say, and
// a later call appends again, which repeats one level per survival refill.
// The reset of the table at currentMatch 1 is kept for parity too.
func extendAIRamp(levels []float64, difficulty float64, currentMatch, rosterLen int, r aiRampTable) []float64 {
	if currentMatch == 1 {
		levels = nil
	}
	start := min(max(difficulty+float64(r.startDiff), 1), 8)
	end := min(max(difficulty+float64(r.endDiff), 1), 8)
	for i := min(len(levels), currentMatch); i <= max(rosterLen, currentMatch); i++ {
		switch {
		case i-1 <= r.startMatch:
			levels = append(levels, start)
		case i-1 <= r.endMatch:
			step := float64(i - (r.startMatch + 1))
			levels = append(levels, step*(end-start)/float64(r.endMatch-r.startMatch)+start)
		default:
			levels = append(levels, end)
		}
	}
	return levels
}
