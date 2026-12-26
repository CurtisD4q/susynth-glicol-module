package glicol

import (
	"strconv"
	"strings"
)

// A chain that plays the notes that come in by MIDI (// midi notes play
// CHAIN) is given voices for them in the code Glicol takes, and only
// there: the set keeps its one comment. A chain written
//
//	lead: seq 60 _ 62 _ >> sawsynth 0.01 0.2 >> lpf 1500.0 1.0 >> mul 0.3
//
// is given to Glicol as its own notes and four more voices of the same
// synth, each on one of the engine's buses for notes played by hand, all
// through the chain's effects:
//
//	lead: mix ~lead__v0 ~lead__v1 ~lead__v2 ~lead__v3 ~lead__v4 >> lpf 1500.0 1.0 >> mul 0.3
//	~lead__v0: seq 60 _ 62 _ >> sawsynth 0.01 0.2
//	~lead__v1: ~midi_note1 >> sawsynth 0.01 0.2 >> mul ~midi_level1
//	…

// PlayedByGlicol are the chains of code that play the notes that come in
// by MIDI on Glicol's own synths: those the set says play them, but for
// the ones that play a plug-in or an SFZ instrument, whose notes the
// engine plays itself.
func PlayedByGlicol(code string) []string {
	s := Parse(code)
	var out []string
	for _, p := range s.MidiPlays {
		theirs := false
		for _, pl := range s.Plugs {
			if pl.Part == p.Part && !pl.Effect {
				theirs = true
			}
		}
		if !theirs && s.Hears(p.Part) {
			out = append(out, p.Part)
		}
	}
	return out
}

// playable are the nodes a note starts: Glicol's synths and drums, and sp.
var playable = map[string]bool{"sawsynth": true, "squsynth": true, "trisynth": true, "bd": true, "sn": true, "hh": true, "sp": true}

// voiceMark is in the name of every chain Voiced adds.
const voiceMark = "__v"

// Voiced is code with voices for the notes played by hand, buses of them
// to a chain, for each chain of names that Glicol's own synth plays. Each
// line of code keeps its number; the voices are lines after the last.
// skipped are the chains of names that could not be given voices, each
// with why.
func Voiced(code string, names []string, buses int) (voiced string, skipped map[string]string) {
	if len(names) == 0 || buses <= 0 {
		return code, nil
	}
	s := Parse(code)
	r := s.Rewrite()
	skipped = map[string]string{}
	var added []string
	for _, name := range names {
		c, ok := s.Chain(name)
		if !ok || !s.Hears(name) {
			skipped[name] = "it is not a chain that is heard"
			continue
		}
		var body []string
		for n := c.First; n <= c.Last; n++ {
			line := stripComment(s.Lines[n-1])
			if n == c.First {
				line = line[strings.Index(line, ":")+1:]
			}
			body = append(body, line)
		}
		var nodes []string
		for _, n := range strings.Split(strings.Join(body, " "), ">>") {
			if n = strings.TrimSpace(n); n != "" {
				nodes = append(nodes, n)
			}
		}
		at := -1
		for i, n := range nodes {
			if f := strings.Fields(n); len(f) > 0 && playable[f[0]] {
				at = i
				break
			}
		}
		switch {
		case at < 0:
			skipped[name] = "it has no synth, drum or sp for a note to start"
			continue
		case at == 0:
			skipped[name] = "its " + strings.Fields(nodes[0])[0] + " has nothing before it to give it notes"
			continue
		case s.has("~" + name + voiceMark + "0"):
			skipped[name] = "the set has chains of its voices' names already"
			continue
		}
		synth := nodes[at]
		mix := name + ": mix"
		for k := 0; k <= buses; k++ {
			mix += " ~" + name + voiceMark + strconv.Itoa(k)
		}
		if rest := nodes[at+1:]; len(rest) > 0 {
			mix += " >> " + strings.Join(rest, " >> ")
		}
		r.SetLine(c.First, mix)
		for n := c.First + 1; n <= c.Last; n++ {
			r.SetLine(n, "")
		}
		added = append(added, "~"+name+voiceMark+"0: "+strings.Join(nodes[:at+1], " >> "))
		for k := 1; k <= buses; k++ {
			added = append(added, "~"+name+voiceMark+strconv.Itoa(k)+": ~midi_note"+strconv.Itoa(k)+" >> "+synth+" >> mul ~midi_level"+strconv.Itoa(k))
		}
	}
	if len(added) == 0 {
		return code, skipped
	}
	r.Append(false, strings.Join(added, "\n"))
	return r.Text(), skipped
}
