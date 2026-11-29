package game

// Ticks returns how many simulation ticks to run for elapsedMs of real time,
// carrying the remainder in *acc (a fixed 60Hz timestep, capped so a stall
// cannot trigger a long catch-up burst).
func Ticks(acc *float64, elapsedMs float64) int {
	const step = 1000.0 / TickRateHz
	const maxTicks = 5
	*acc += elapsedMs
	n := 0
	for *acc >= step {
		*acc -= step
		n++
	}
	if n > maxTicks {
		n = maxTicks
	}
	return n
}
