package glicol

import (
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// OwnSound is what a chain's sound is called while Glicol's own nodes make
// it, and nothing has yet said what it plays.
const OwnSound = "glicol"

// drumNames are the voices of Glicol's engine that are drums or samples
// (the node after a seq: bd, sn and hh, and sp:NAME for the sample NAME).
// A voice that plays pitches (sawsynth) is none.
//
// This is Glicol's answer to a question the engine asks of every language:
// the engine itself knows no voice by name (lang.DrumNamer).
var drumNames = lang.DrumNames{
	Names:    []string{"bd", "sn", "hh"},
	Prefixes: []lang.DrumPrefix{{Prefix: "sp:", Shown: "@sp."}},
}

func (asLang) DrumNames() lang.DrumNames {
	return lang.DrumNames{Names: slices.Clone(drumNames.Names), Prefixes: slices.Clone(drumNames.Prefixes)}
}

// planDrum is one of Glicol's drums as a plan's word for it: its node, and how
// long it rings, in ms, where the plan does not say.
type planDrum struct {
	name  string
	decay float64
}

// planDrums are the drums Glicol has for the words of a plan. A hat is hh, noise
// through a high-pass: closed and open are how long it rings, as they
// are on a cymbal. For a clap, a crash, a ride, a cowbell, a tom or a rim it has
// nothing, and none of these is given out as one.
var planDrums = map[string]planDrum{
	"kick":       {"bd", 200},
	"snare":      {"sn", 120},
	"hat":        {"hh", 30},
	"closed hat": {"hh", 30},
	"open hat":   {"hh", 150},
}

// CommunitySounds is where the sounds by others are.
const CommunitySounds = "https://github.com/CurtisD4q/susynth-glicol-module/tree/main/addons/community-sounds"

// PlanDrums are Glicol's drums for a plan (lang.PlanDrummer).
func (asLang) PlanDrums() ([]lang.Entry, string) {
	var out []lang.Entry
	for _, word := range []string{"kick", "snare", "hat", "closed hat", "open hat"} {
		p := planDrums[word]
		code := p.name + " " + num(p.decay/1000)
		out = append(out, lang.Entry{Name: word, Desc: code, Example: strings.ReplaceAll(word, " ", "_") + ": seq 60 60 60 60 >> " + code + " >> mul 0.5"})
	}
	return out, CommunitySounds
}

// Drum is the drum or sample a voice strikes, as the roll and MIDI files
// name it, and what the Tracks pane says a track that played it last
// played; "" and "" for a voice that plays pitches.
func Drum(voice string) (drum, shown string) { return drumNames.Drum(voice) }
