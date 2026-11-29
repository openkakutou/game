package game

import "testing"

func TestTicks_RunsWholeStepsAndKeepsTheRemainder(t *testing.T) {
	var acc float64
	// A step is 1000/60 ms: 40 ms is two steps and 6.67 ms left over.
	if n := Ticks(&acc, 40); n != 2 {
		t.Fatalf("40 ms = %d ticks, want 2", n)
	}
	if acc < 6.6 || acc > 6.7 {
		t.Errorf("remainder = %v ms, want about 6.67", acc)
	}
	// 6.67 + 11 = 17.67: one more step, 1 ms left.
	if n := Ticks(&acc, 11); n != 1 {
		t.Errorf("then 11 ms = %d ticks, want 1", n)
	}
	if acc < 0.9 || acc > 1.1 {
		t.Errorf("remainder = %v ms, want about 1", acc)
	}
}

func TestTicks_UnderOneStepRunsNothingAndAccumulates(t *testing.T) {
	var acc float64
	if n := Ticks(&acc, 10); n != 0 {
		t.Fatalf("10 ms = %d ticks, want 0", n)
	}
	if n := Ticks(&acc, 10); n != 1 {
		t.Errorf("10 ms more = %d ticks, want 1 (20 ms in all)", n)
	}
}

func TestTicks_AStallRunsAtMostFiveTicksAndDropsTheRest(t *testing.T) {
	var acc float64
	n := Ticks(&acc, 10000)
	if n != 5 {
		t.Fatalf("a 10 s stall = %d ticks, want the cap of 5", n)
	}
	if acc >= 1000.0/TickRateHz {
		t.Errorf("remainder = %v ms, the backlog beyond the cap must be dropped", acc)
	}
	if n := Ticks(&acc, 0); n > 1 {
		t.Errorf("the frame after a stall ran %d ticks, want no burst", n)
	}
}
