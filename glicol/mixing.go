package glicol

import (
	"cmp"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/songmodel"
	"github.com/CurtisD4q/susynth/kit/voice"
)

// Effects that do not belong to one chain, and sounds that steer another
// chain's, are said in comments too:
//
//	// bus space reverb room 0.8               a bus, on a built-in effect
//	// bus hall through Dragonfly Hall Reverb  or on an effect plug-in
//	// keys sends 0.3 to space                 30% of a chain's sound goes there
//	// keys through echo phase 0.25 mix 0.3    a built-in effect on one chain
//	// pad ducks under kick 0.6                turned down as the kick plays
//	// pad through compressor sidechain kick threshold 0.05
//	// pad through Sidechain Compressor Stereo sidechain kick
//
// A built-in effect is one of susynth's own (FXNames), for what
// Glicol has no node for, named in lower case with its options as words
// and numbers; a plug-in is named as the Plug-ins page lists it.
// "sidechain CHAIN" has an effect listen to another chain in place of its
// own input. Times are in beats, frequencies (cutoff, centre, freq) in Hz
// as Glicol's lpf takes them, and notes are MIDI notes as a seq's are.

// glicolHas are effects Glicol has a node for: the node to use instead.
var glicolHas = map[string]string{
	"lpf": "lpf 1000.0 1.0", "rlpf": "lpf 1000.0 1.0", "nlpf": "lpf 1000.0 1.0", "nrlpf": "lpf 1000.0 1.0",
	"hpf": "hpf 300.0 1.0", "rhpf": "hpf 300.0 1.0", "nhpf": "hpf 300.0 1.0", "nrhpf": "hpf 300.0 1.0",
	"level": "mul 0.5", "mono": "mono_sum",
}

// notEffects are effects the engine has that a comment cannot name: a
// node of Glicol's does it (glicolHas), it records or sends the sound
// elsewhere, or another effect here does it in plain words.
var notEffects = map[string]bool{
	"record": true, "sound_out": true, "sound_out_stereo": true, "scope_out": true,
	"nbpf": true, "rbpf": true, "nrbpf": true, // bpf, with res
	"ixi_techno": true, // wobble
}

// FXNames are the built-in effects a comment can name.
func FXNames() []string {
	var out []string
	if songmodel.EffectNames == nil {
		return nil // no program to say which effects there are: none
	}
	for _, n := range songmodel.EffectNames() { // the program's, with what modules bring
		if notEffects[n] || glicolHas[n] != "" {
			continue
		}
		out = append(out, n)
	}
	return out
}

// takesInstead is what to write for each of notEffects that a set may name by
// mistake.
var takesInstead = map[string]string{
	"nbpf": "bpf with res does the same here", "rbpf": "bpf with res does the same here", "nrbpf": "bpf with res does the same here",
	"ixi_techno": "wobble does the same here",
}

// TakesEffects says of each of names whether a comment can name that effect, though
// the module that brings it be not here, and what to write where it cannot
// (lang.EffectTaker).
func TakesEffects(names []string) []lang.Taken {
	out := make([]lang.Taken, 0, len(names))
	for _, n := range names {
		t := lang.Taken{Name: n, Taken: !notEffects[n] && glicolHas[n] == ""}
		if node := glicolHas[n]; node != "" {
			t.Instead = n + " is Glicol's own node: put >> " + node + " on the chain"
		} else if !t.Taken {
			t.Instead = takesInstead[n]
		}
		out = append(out, t)
	}
	return out
}

// IsFX reports whether name is a built-in effect.
func IsFX(name string) bool { return slices.Contains(FXNames(), name) }

// FXOpts reads an effect's options, "room 0.8 mix 0.4", and the chain it
// listens to ("sidechain kick", which may come anywhere among them). A word
// without a number after it is a mistake, given back as bad.
func FXOpts(s string) (opts map[string]float64, key, bad string) { return songmodel.FXOpts(s) }

// Buses, sends and ducks are read by kit/songmodel, the same for
// every language: a Send's and a Duck's Part is the chain. Which names are
// built-in effects is Glicol's to say (IsFX), for it has nodes of its own
// for some of the program's.

// Bus is one bus a set makes.
type Bus = songmodel.Bus

// Send is a share of a chain's sound that goes to a bus.
type Send = songmodel.Send

// Duck is a chain turned down as another plays: by Amount (0 to 1) at
// the other's loudest, coming back up over Release seconds.
type Duck = songmodel.Duck

// Buses are the buses the code makes, in the order of their lines. A name
// made twice is the later line's.
func Buses(code string) []Bus { return slices.Clone(Parse(code).Buses) }

// Sends are the sends the code makes, in the order of their lines.
func Sends(code string) []Send { return slices.Clone(Parse(code).Sends) }

// Ducks are the ducks the code makes, in the order of their lines.
func Ducks(code string) []Duck { return slices.Clone(Parse(code).Ducks) }

// Mistake is a comment that says something the set cannot do, and why.
type Mistake struct {
	Line int
	Text string
}

// Mistakes are the comments of code that name what is not there: a bus
// sent to that the set does not make, a chain that is not heard, an
// effect that is not one, an option without its number.
func Mistakes(code string) []Mistake { return slices.Clone(Parse(code).Mistakes()) }

func (s *Set) mistakes() []Mistake {
	out := s.engineMistakes()
	heard := map[string]bool{}
	for _, n := range s.Heard {
		heard[n] = true
	}
	buses := map[string]bool{}
	for _, b := range s.Buses {
		buses[b.Name] = true
		switch {
		case heard[b.Name]:
			out = append(out, Mistake{b.Line, "bus " + b.Name + ": a chain has that name already; give the bus another"})
		case b.Bad != "" && b.FX == b.Bad && glicolHas[b.FX] != "":
			out = append(out, Mistake{b.Line, "bus " + b.Name + ": " + b.FX + " is Glicol's own node: put >> " + glicolHas[b.FX] + " on the chains instead"})
		case b.Bad != "" && b.FX == b.Bad:
			out = append(out, Mistake{b.Line, "bus " + b.Name + ": there is no effect called " + b.Bad + cmp.Or(nearFX(b.Bad), "; for a plug-in: // bus "+b.Name+" through NAME")})
		case b.Bad != "":
			out = append(out, Mistake{b.Line, "bus " + b.Name + ": " + b.Bad + " needs a number after it"})
		case b.Key != "" && !heard[b.Key]:
			out = append(out, Mistake{b.Line, "bus " + b.Name + ": no chain called " + b.Key + " for it to listen to"})
		}
	}
	for _, sd := range s.Sends {
		switch {
		case !heard[sd.Part]:
			out = append(out, Mistake{sd.Line, chainMissing(sd.Part)})
		case !buses[sd.Bus]:
			out = append(out, Mistake{sd.Line, sd.Part + " sends to " + sd.Bus + ", but no bus is called that: // bus " + sd.Bus + " reverb makes one"})
		}
	}
	for _, d := range s.Ducks {
		switch {
		case !heard[d.Part]:
			out = append(out, Mistake{d.Line, chainMissing(d.Part)})
		case !heard[d.Key]:
			out = append(out, Mistake{d.Line, d.Part + " ducks under " + d.Key + ", but no chain is called that"})
		case d.Key == d.Part:
			out = append(out, Mistake{d.Line, d.Part + " cannot duck under itself: name another chain"})
		}
	}
	for _, u := range s.Plugs {
		if f := strings.Fields(u.Name); u.Effect && !u.Builtin && len(f) > 0 && glicolHas[f[0]] != "" {
			out = append(out, Mistake{u.Line, f[0] + " is Glicol's own node: put >> " + glicolHas[f[0]] + " on the chain " + u.Part})
			continue
		}
		if !u.Effect || !u.Builtin {
			if u.Effect && u.Key != "" && !heard[u.Key] {
				out = append(out, Mistake{u.Line, u.Name + ": no chain called " + u.Key + " for it to listen to"})
			}
			continue
		}
		switch {
		case u.Bad != "":
			out = append(out, Mistake{u.Line, u.Name + ": " + u.Bad + " needs a number after it"})
		case u.Key != "" && !heard[u.Key]:
			out = append(out, Mistake{u.Line, u.Name + ": no chain called " + u.Key + " for it to listen to"})
		}
	}
	out = append(out, s.songMistakes()...)
	out = append(out, s.takeMistakes()...)
	out = append(out, s.controlMistakes()...)
	out = append(out, s.masterMistakes()...)
	out = append(out, s.grooveMistakes()...)
	out = append(out, s.nearlySaid()...)
	out = append(out, s.repeatMistakes()...)
	out = append(out, s.groupMistakes()...)
	out = append(out, s.proseMistakes()...)
	out = append(out, s.lfoMistakes()...)
	out = append(out, s.gainMistakes()...)
	out = append(out, s.scoreMistakes()...)
	out = append(out, s.timeMistakes()...)
	for _, u := range s.Plugs { // a tone's words, then a voice's: vowels and voices only
		if f := strings.Fields(u.Name); u.Tone {
			if _, err := voice.ParseTone(strings.Join(f[1:], " ")); err != nil {
				out = append(out, Mistake{u.Line, err.Error()})
			}
		}
		if f := strings.Fields(u.Name); u.Voice && len(f) > 0 {
			if _, err := voice.Parse(strings.Join(f[1:], " ")); err != nil {
				out = append(out, Mistake{u.Line, err.Error()})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Mistake) int { return a.Line - b.Line })
	return out
}

func chainMissing(c string) string {
	if strings.HasPrefix(c, "~") {
		return c + " is not heard by itself: name a chain without ~"
	}
	return "the code has no chain called " + c
}

// nearFX is ", did you mean reverb?" for a name close to an effect's.
func nearFX(w string) string {
	best, bd := "", 3
	for _, n := range FXNames() {
		if d := editDistance(w, n); d < bd {
			best, bd = n, d
		}
	}
	if best == "" {
		return ""
	}
	return " (did you mean " + best + "?)"
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// UsesPlugins reports whether code names a plug-in (or an SFZ instrument):
// as an instrument, an effect on a chain, or a bus's effect.
func UsesPlugins(code string) bool {
	s := Parse(code)
	for _, u := range s.Plugs {
		if !u.Builtin {
			return true
		}
	}
	for _, b := range s.Buses {
		if b.Plugin != "" {
			return true
		}
	}
	return false
}
