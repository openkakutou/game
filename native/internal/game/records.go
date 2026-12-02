package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// RecordsFile is the file of the best run times, relative to the game folder:
// a save, not a setting, as Ikemen GO keeps its rankings in save/stats.json.
const RecordsFile = "save/records.json"

// recordsFormat is the version of the records file's format.
const recordsFormat = 1

// recordsJSON is the records file: the best time of each character in each
// mode that records time, in ticks.
type recordsJSON struct {
	FormatVersion int                       `json:"formatVersion"`
	BestTimes     map[string]map[string]int `json:"bestTimes"`
}

// Records are the best run times of the game, read once and written through
// the host each time one is beaten.
type Records struct {
	best  map[string]map[string]int
	write WriteFunc
	warn  func(string)
}

// NewRecords returns empty records kept in memory only.
func NewRecords() *Records { return &Records{best: map[string]map[string]int{}} }

// LoadRecords reads RecordsFile from fsys. A missing file means no record; an
// unreadable or invalid one is ignored, with a call of warn, and replaced
// when a record is beaten. A record that cannot be written stays in memory,
// with a call of warn. write or warn may be nil.
func LoadRecords(fsys fs.FS, write WriteFunc, warn func(string)) *Records {
	r := NewRecords()
	r.write, r.warn = write, warn
	data, err := fs.ReadFile(fsys, RecordsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return r
	}
	var file recordsJSON
	if err == nil {
		err = json.Unmarshal(data, &file)
	}
	if err == nil && file.FormatVersion != recordsFormat {
		err = fmt.Errorf("formatVersion %d, want %d", file.FormatVersion, recordsFormat)
	}
	if err != nil {
		r.warnf("%s ignored: %v", RecordsFile, err)
		return r
	}
	for mode, times := range file.BestTimes {
		for char, ticks := range times {
			if ticks > 0 {
				r.set(mode, char, ticks)
			}
		}
	}
	return r
}

// CharacterKey is the name a character's records are kept under: its .def
// file name, lower case, without the extension, as Ikemen GO keys its
// rankings (hiscore_rank.go defKey @ 54d4148a).
func CharacterKey(defPath string) string {
	base := path.Base(strings.ReplaceAll(defPath, "\\", "/"))
	return strings.ToLower(strings.TrimSuffix(base, path.Ext(base)))
}

// BestTime is the best time, in ticks, of the character in the mode.
func (r *Records) BestTime(mode, char string) (int, bool) {
	ticks, ok := r.best[mode][char]
	return ticks, ok
}

// OfferTime keeps ticks as the character's best time in the mode when there
// is none or it is faster, saves the records, and reports whether it did.
func (r *Records) OfferTime(mode, char string, ticks int) bool {
	if best, ok := r.BestTime(mode, char); ok && best <= ticks {
		return false
	}
	r.set(mode, char, ticks)
	r.save()
	return true
}

func (r *Records) set(mode, char string, ticks int) {
	if r.best[mode] == nil {
		r.best[mode] = map[string]int{}
	}
	r.best[mode][char] = ticks
}

// save writes the records through the host; a failure leaves them in memory.
func (r *Records) save() {
	if r.write == nil {
		return
	}
	data, err := json.MarshalIndent(recordsJSON{FormatVersion: recordsFormat, BestTimes: r.best}, "", "  ")
	if err == nil {
		err = r.write(RecordsFile, append(data, '\n'))
	}
	if err != nil {
		r.warnf("cannot write %s: %v", RecordsFile, err)
	}
}

func (r *Records) warnf(format string, args ...any) {
	if r.warn != nil {
		r.warn(fmt.Sprintf(format, args...))
	}
}

// FormatRunTime writes ticks as minutes, seconds and hundredths, "01:23.45",
// as Ikemen GO's time attack shows a time ("%m:%s.%x", motif.go
// formatTimeText @ 54d4148a), the minutes not wrapping at an hour.
func FormatRunTime(ticks int) string {
	seconds := ticks / TickRateHz
	hundredths := ticks % TickRateHz * 100 / TickRateHz
	return fmt.Sprintf("%02d:%02d.%02d", seconds/60, seconds%60, hundredths)
}
