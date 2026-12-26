package glicol

import (
	"fmt"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// A set can follow and steer a Link session, and be steered from a MIDI
// controller, by comments:
//
//	// bpm link                            the session's tempo, whatever it is
//	// link bpm 128                        the tempo for everyone, when this runs
//	// midi cc 74 sets ~cut 200 4000       a knob moves a number in the code
//	// midi cc 1 channel 2 sets ~f 1 0 0 1 node 1, its number 0, from 0 to 1
//	// midi note 36 next section           a pad moves the song on
//	// midi note 37 toggles pad            a pad mutes and unmutes a chain
//	// midi cc 20 level drums              a fader is a chain's level (100: as it is)
//	// midi cc 21 filter bass              a fader opens and closes a chain's filter
//	// midi cc 7 master                    a fader is the master volume (127: full)
//	// midi cc 74 plugin "Surge XT" "Cutoff"  a knob moves a plug-in's control, end to end
//	// midi notes play lead                the notes played are the chain's

// FollowsLink reports whether code says // bpm link: its tempo is the Link
// session's, and it sets none of its own.
func FollowsLink(code string) bool { return Parse(code).FollowsLink }

// LinkBPM is the tempo code sets for a Link session (// link bpm 128).
func LinkBPM(code string) (float64, bool) {
	s := Parse(code)
	return s.LinkTempo, s.LinkTempo != 0
}

// MidiMap is what one MIDI control change or note does.
type MidiMap = songmodel.MidiMap

// MidiMaps are what code has MIDI do.
func MidiMaps(code string) []MidiMap { return slices.Clone(Parse(code).MidiMaps) }

// MidiPlay is a chain that plays the notes that come in by MIDI.
type MidiPlay = songmodel.MidiPlay

func (s *Set) controlMistakes() []Mistake {
	var out []Mistake
	for _, m := range s.MidiMaps {
		if why := s.MidiMistake(m); why != "" {
			out = append(out, Mistake{m.Line, why})
		}
	}
	for _, p := range s.MidiPlays {
		if !s.Hears(p.Part) {
			out = append(out, Mistake{p.Line, "midi: " + chainMissing(p.Part)})
		}
	}
	return out
}

// MidiAimless are the midi lines that are read, and aimed at nothing the
// set has: a plug-in no line of the set plays or goes through, and a move
// between sections in a set with none. The set plays all the same, so
// these are for a warning. (A chain or a named section the set lacks is a
// mistake, said with the others; a control its plug-in lacks is for
// whoever can ask the plug-in.)
func MidiAimless(code string) []Mistake { return Parse(code).midiAimless() }

func (s *Set) midiAimless() []Mistake {
	named := map[string]bool{}
	var names []string
	for _, u := range s.Plugs {
		if k := strings.ToLower(strings.TrimSpace(u.Name)); !u.Builtin && !u.SFZ && !named[k] {
			named[k] = true
			names = append(names, u.Name)
		}
	}
	for _, b := range s.Buses {
		if k := strings.ToLower(strings.TrimSpace(b.Plugin)); b.Plugin != "" && !named[k] {
			named[k] = true
			names = append(names, b.Plugin)
		}
	}
	var out []Mistake
	for _, m := range s.MidiMaps {
		switch {
		case m.Bad != "":
		case m.Do == "plugin" && !named[strings.ToLower(strings.TrimSpace(m.Plug))]:
			text := fmt.Sprintf("midi: the set has no plug-in called %q", m.Plug)
			if near := nearestName(m.Plug, names); near != "" {
				text += fmt.Sprintf("; did you mean %q?", near)
			} else if len(names) > 0 {
				text += "; it has " + strings.Join(names, ", ")
			}
			out = append(out, Mistake{m.Line, text})
		case (m.Do == "next" || m.Do == "previous" || m.Do == "hold") && len(s.Song.Sections) == 0:
			out = append(out, Mistake{m.Line, fmt.Sprintf("midi: %s does nothing without sections: write // section verse 8 bars: all", m.Text())})
		}
	}
	return out
}

// SetMidi has a MIDI note or control do something, in a line of its own:
// "level drums", "next section", "sets ~cut 200 4000" and so on, as a
// // midi line has it. what "" takes the line out.
func (s *Set) SetMidi(cc bool, number int, what string) (*Rewrite, error) {
	return s.rewritten(s.Set.SetMidi(cc, number, what))
}

// SetMidiPlay has the chain called name play the notes that come in by
// MIDI, in a line above it; on false it takes that line out.
func (s *Set) SetMidiPlay(name string, on bool) (*Rewrite, error) {
	return s.rewritten(s.Set.SetMidiPlay(name, on))
}
