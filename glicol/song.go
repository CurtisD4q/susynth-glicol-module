package glicol

import (
	"slices"
	"strconv"

	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// A set can be a song of sections, played one after another (// section
// verse 8 bars: drums pad bass, // song repeat), each with a tempo, a key
// and a level of its own if it says so (// chorus key +3). internal/
// songmodel reads them, the same for every language. Glicol plays every
// chain all along; a section silences the chains it does not name, so
// nothing restarts and every seq stays in step. The key is how many
// semitones every note of a seq or a choose is moved while the section
// plays (Keyed); drums and samples stay as they are. This file is Glicol's
// side, and keeps the names the program still asks this package for.

// Section is one section of a song: its Parts are the chains that play.
type Section = songmodel.Section

// The most a section's key moves the notes, and the tempos it can have.
const (
	MaxKey      = songmodel.MaxKey
	MinSecTempo = songmodel.MinSecTempo
	MaxSecTempo = songmodel.MaxSecTempo
	MinSecLevel = songmodel.MinSecLevel // and how far its level goes, in dB
	MaxSecLevel = songmodel.MaxSecLevel
)

// Song is the sections of a set, in order; none for a set that is not a
// song.
type Song = songmodel.Song

// SongOf reads the song code makes.
func SongOf(code string) Song {
	s := Parse(code).Song
	return Song{Sections: slices.Clone(s.Sections), Repeat: s.Repeat, Bar: s.Bar}
}

// Keyed is code with every note of a seq or a choose moved by semitones,
// as a section in another key plays it: each line keeps its number and its
// length in lines. Glicol's drums and the chains that play samples are left
// as they are. It is not ok, and code is given back as it is, when a note
// would leave 0 to 127; why says which.
func Keyed(code string, semitones int) (keyed string, why string) {
	if semitones == 0 {
		return code, ""
	}
	got := keyeds.of(keyAsked{code, semitones}, func() keyGiven {
		r, why := Parse(code).keyed(semitones)
		if why != "" || !r.Changed() {
			return keyGiven{code, why}
		}
		return keyGiven{r.Text(), ""}
	})
	return got.code, got.why
}

type keyAsked struct {
	code      string
	semitones int
}

type keyGiven struct{ code, why string }

var keyeds = memo[keyAsked, keyGiven]{most: 4}

// keyed is Keyed's change to the set, or why there cannot be one.
func (s *Set) keyed(semitones int) (*Rewrite, string) {
	r, old := s.Rewrite(), s.goesOut()
	var spans []Span
	for _, c := range s.Chains {
		notes, drum, sample := s.chainNotes(c)
		if drum || sample || old[c.Name] { // a set going out is in its own key
			continue
		}
		for _, w := range notes {
			to := w.Note + semitones
			if to < 0 || to > 127 {
				return nil, c.Name + ": " + strconv.Itoa(w.Note) + " cannot go to " + strconv.Itoa(to) + " (a note is from 0 to 127)"
			}
			spans = append(spans, Span{Line: w.Span.Line, From: w.Span.From, To: w.Span.To, Text: strconv.Itoa(to)})
		}
		r.setSpans(spans)
		spans = spans[:0]
	}
	return r, ""
}

// cannotKey is why the set's notes cannot be moved by semitones, or "".
func (s *Set) cannotKey(semitones int) string {
	s.keys.once.Do(func() {
		old := s.goesOut()
		for _, c := range s.Chains {
			if notes, drum, sample := s.chainNotes(c); !drum && !sample && !old[c.Name] {
				for _, w := range notes {
					s.keys.notes = append(s.keys.notes, keyNote{c.Name, w.Note})
				}
			}
		}
	})
	for _, n := range s.keys.notes {
		if to := n.note + semitones; to < 0 || to > 127 {
			return n.chain + ": " + strconv.Itoa(n.note) + " cannot go to " + strconv.Itoa(to) + " (a note is from 0 to 127)"
		}
	}
	return ""
}

type keyNote struct {
	chain string
	note  int
}

func (s *Set) songMistakes() []Mistake {
	missing := func(chain string) string {
		if s.Hears(chain) {
			return ""
		}
		return chainMissing(chain)
	}
	keyed := func(sec Section) string { return s.cannotKey(sec.Key) }
	var out []Mistake
	for _, m := range songmodel.SongMistakes(s.Song, s.saidOf(KindSecTempo, KindSecLevel, KindSecKey), inGlicol, missing, keyed) {
		out = append(out, Mistake{m.Line, m.Text})
	}
	return out
}
