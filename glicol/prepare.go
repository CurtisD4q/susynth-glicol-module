package glicol

import "strings"

// A set is not given to Glicol as it is written. Its chords and patterns
// become notes, a section's key moves them, the set's swing and humanise
// place them, and the chains that play what comes in by MIDI are given
// voices for it. This file is that road, from the code a person wrote to
// the code Glicol plays; whoever runs the engines walks it by asking here.

// Asked is what a set is to be prepared for.
type Asked struct {
	Set     string  // the set as it is written: its comments say the time, the groove and who plays what comes in
	Code    string  // its code as Glicol is to have it, its JavaScript run
	Section string  // the section playing, "" in a set with none
	Key     int     // the section's key, in semitones
	BPM     float64 // the tempo it plays at
	// At is the beat the section's patterns count from, Before what was
	// playing (nil: nothing), and NextBar the beat a chain that changes
	// its voices begins on: what ScoreFor is given.
	At, NextBar float64
	Before      *Scored
	// Buses is how many notes played by hand Glicol can take at once (0:
	// this Glicol takes none).
	Buses int
}

// Prepared is a set as Glicol is to play it.
type Prepared struct {
	Scored *Scored  // the code with its chords and patterns as notes, and the key it is in
	Played string   // that code in its key, with its groove and its voices: what the engines are given
	Voices []string // the chains given voices for the notes played by hand
}

// Prepare makes a set ready for Glicol. Each step is tried before it is
// kept (try plays a moment of the code on an engine no one hears, and
// gives what Glicol says against it): a step Glicol refuses is left out,
// and say is told what the set plays without (warn: it is worth a
// warning).
func Prepare(a Asked, try func(code string) error, say func(text string, warn bool)) Prepared {
	scored := scoreFor(a.Code, a.Section, a.BPM, a.At, a.Before, a.NextBar)
	if scored.Code != a.Code {
		if err := try(scored.Code); err != nil {
			say("the chords and patterns could not be given to Glicol, so the set plays as it is written: "+firstLine(err.Error()), true)
			scored = &Scored{Code: a.Code}
		}
	}
	key := a.Key
	keyed := scored.Code
	if key != 0 {
		if k, why := Keyed(keyed, key); why == "" && try(k) == nil {
			keyed = k
		} else {
			key = 0
			if why != "" {
				why = ": " + why
			}
			say("the section's key could not be given to Glicol, so it plays as written"+why, true)
		}
	}
	if scored.Key != key { // scoreFor's is not to be changed
		in := *scored
		in.Key = key
		scored = &in
	}
	played := Grooved(keyed, GlicolBPM(a.Set, a.BPM))
	if played != keyed {
		if err := try(played); err != nil {
			say("the swing and humanise could not be given to Glicol, so the set plays straight: "+firstLine(err.Error()), true)
			played = keyed
		}
	}
	// the chains that play the notes that come in by MIDI, on Glicol's own
	// synths, are given voices for them
	var voices []string
	if mine := PlayedByGlicol(a.Set); len(mine) > 0 && a.Buses > 0 {
		v, skipped := Voiced(played, mine, a.Buses)
		for _, name := range mine {
			if why, no := skipped[name]; no {
				say("midi: the notes played are not heard on "+name+": "+why, false)
			} else {
				voices = append(voices, name)
			}
		}
		if v != played {
			if err := try(v); err != nil {
				say("midi: Glicol would not take the voices for the notes played, so they are not heard: "+firstLine(err.Error()), true)
				voices = nil
			} else {
				played = v
			}
		}
	} else if len(mine) > 0 {
		say("midi: this Glicol takes no notes played by hand, so they are heard only on chains that play a plug-in or an sfz instrument", false)
	}
	return Prepared{Scored: scored, Played: played, Voices: voices}
}

// Variant is a prepared set as a section in another key, or at another
// tempo, has Glicol play it: scored's notes moved, then the set's swing
// and humanise at that tempo, and the voices it was given.
func Variant(set string, scored *Scored, key int, bpm float64, voices []string, buses int) string {
	code, _ := Keyed(scored.Code, key)
	code, _ = Voiced(Grooved(code, GlicolBPM(set, bpm)), voices, buses)
	return code
}

// WithOld is code with the set going out beside it, as one code: old is
// that set with its chords and patterns as notes, which keeps its own
// swing, at the tempo it plays at.
func WithOld(code, old string, oldBPM float64) string {
	return code + "\n\n" + MixOut(Grooved(old, oldBPM), code)
}

// OldNames are the names the chains of a set going out play under, by the
// names they had.
func OldNames(heard []string) map[string]string {
	rename := map[string]string{}
	for _, n := range heard {
		rename[n] = OldPrefix + n
	}
	return rename
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
