package game

// WavChannels is Ikemen GO's default sound channel count
// (src/resources/defaultConfig.ini WavChannels = 32): the size of the
// effect pool, and the bound of a PlaySnd channel number.
const WavChannels = 32

// SoundSlot is one mixer channel of the fighters' effect pool.
type SoundSlot struct {
	Owner int // the Cue.Owner that plays it
	// ChannelNo is the PlaySnd channel the slot plays, -1 for none.
	ChannelNo int
	Playing   bool
	// Priority is the sound's, which one of a lower priority does not cut if it has a channel.
	Priority int
	// Started orders the sounds by start, oldest lowest.
	Started int64
}

// RequestSlot returns the slot a fighter's sound plays on, -1 when it is
// dropped, after Ikemen GO's SoundChannels.Request (v1.0.0, sound.go:1142-1250):
// the owner's own slot on that channel is reused, cutting its sound unless
// lowPriority or a higher priority; else a free slot; else, unless lowPriority,
// the oldest unnumbered sound is cut, then the oldest numbered one, those of a
// higher priority left out.
// shortcut: Ikemen GO has WavChannels slots for each player, here they are shared.
func RequestSlot(slots []SoundSlot, owner, channelNo, priority int, lowPriority bool) int {
	if channelNo < 0 || channelNo >= WavChannels {
		channelNo = -1
	}
	if channelNo >= 0 {
		for i, s := range slots {
			if s.Owner != owner || s.ChannelNo != channelNo {
				continue
			}
			if s.Playing && (lowPriority || priority < s.Priority) {
				return -1
			}
			return i
		}
	}
	for i, s := range slots {
		if !s.Playing {
			return i
		}
	}
	if lowPriority {
		return -1
	}
	oldest, oldestNumbered := -1, -1
	for i, s := range slots {
		if s.ChannelNo >= 0 && priority < s.Priority {
			continue
		}
		if s.ChannelNo < 0 {
			if oldest < 0 || s.Started < slots[oldest].Started {
				oldest = i
			}
			continue
		}
		if oldestNumbered < 0 || s.Started < slots[oldestNumbered].Started {
			oldestNumbered = i
		}
	}
	if oldest >= 0 {
		return oldest
	}
	return oldestNumbered
}
