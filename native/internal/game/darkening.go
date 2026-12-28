package game

// Brightness is how bright a SuperPause leaves what it darkens in the tick shown, 1 when none does (System.draw,
// v1.0.0, system.go:3636-3641). The SuperPause starts and ends the tick after the state says so: the tick in which it is
// asked for is drawn bright (supertimebuffer, system.go:2837-2851).
func (m *Match) Brightness() float64 {
	if !m.inSuperPause || !m.State.SuperDarken {
		return 1
	}
	return m.State.SuperBrightness
}

// Undarkened reports that the darkening of a SuperPause leaves d out: the fighter or the helper that asked for it, those
// that share its palette, and their explods, projectiles, sparks and afterimages (undarken, v1.0.0, char.go:2259, 2978,
// 12980).
// shortcut: a spark or a projectile is its player's, not its helper's; upgrade when the engine tells whose it is.
func (m *Match) Undarkened(d Drawn) bool {
	switch d.Kind {
	case DrawHelper:
		return m.Helpers(d.Slot)[d.Index].Context.UndarkenedTime > 0
	case DrawExplod:
		return m.undarkened(d.Slot, m.Explods(d.Slot)[d.Index].Owner)
	case DrawProjectile:
		return m.undarkened(d.Slot, 0)
	case DrawGhost:
		return m.GhostOf(d).Undarkened
	}
	return m.FighterContext(d.Slot).UndarkenedTime > 0
}

// undarkened tells it of the helper of serial of slot, of the fighter itself for 0; false for one that is gone.
func (m *Match) undarkened(slot, serial int) bool {
	if serial == 0 {
		return m.FighterContext(slot).UndarkenedTime > 0
	}
	helpers := m.Helpers(slot)
	for i := range helpers {
		if helpers[i].Serial == serial {
			return helpers[i].Context.UndarkenedTime > 0
		}
	}
	return false
}
