package game

import (
	"fmt"

	"github.com/openkakutou/engine/v2/round"
)

// BannerText is the call the game itself draws over a match whose lifebar
// draws none (or that has no lifebar): "Round 2", "Fight!", then the round's
// outcome; "" for none. Both builds draw it.
func (m *Match) BannerText() string {
	return roundBanner(m.LastRound.Outcome, m.Setup.Training, m.RoundState(), m.State.Round, m.State.RoundTimer, m.Setup.RoundTimerTicks())
}

// roundBanner is the text for a round decided with outcome (OutcomeNone while
// fought) at RoundState state, round number roundNo, timer ticks left of
// total.
func roundBanner(outcome round.Outcome, training bool, state, roundNo, timer, total int) string {
	switch {
	case outcome != round.OutcomeNone:
		return outcomeBanner(outcome)
	case training:
		return ""
	case state < 2:
		return fmt.Sprintf("Round %d", roundNo)
	case total > 0 && timer > total-TickRateHz:
		return "Fight!"
	}
	return ""
}

func outcomeBanner(outcome round.Outcome) string {
	switch outcome {
	case round.OutcomeKO:
		return "KO"
	case round.OutcomeDoubleKO:
		return "Double KO"
	case round.OutcomeTimeout:
		return "Time over"
	default:
		return "Draw"
	}
}
