package glicol

import (
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// Glicol's road from the code a person wrote to the code its engine
// plays (prepare.go), as plain data: what whoever runs the engines asks,
// whether Glicol is compiled into the program or a module of it
// (lang.Conductor).

type conductor struct{}

// Conductor is Glicol as its sets are made ready for an engine.
var Conductor lang.Conductor = conductor{}

// Abilities are what Glicol answers with a value of its own.
func (asLang) Abilities() []any { return []any{Conductor, teller{}} }

// scoredState is what a Scored keeps of its chains, as it crosses: not
// their notes, which are worked out again from the set, or are still at
// hand (scoreds).
type scoredState struct {
	Set    string        `json:"set"`
	BPM    float64       `json:"bpm"`
	Chains []chainsState `json:"chains"`
}

type chainsState struct {
	Chain string   `json:"chain"`
	Fresh int      `json:"fresh,omitempty"`
	Born  float64  `json:"born,omitempty"`
	Turn  float64  `json:"turn,omitempty"`
	Names []string `json:"names,omitempty"`
	Seqs  []string `json:"seqs,omitempty"`
	Still bool     `json:"still,omitempty"`
}

// scoreds are the scored sets given last, by the data they were given as.
var scoreds = memo[lang.Readied, *Scored]{most: 6}

// Readied is a scored set as plain data, and ScoredOf the scored set of
// that data (nil for the zero Readied: none).
func Readied(c *Scored) lang.Readied {
	if c == nil {
		return lang.Readied{}
	}
	out := lang.Readied{Made: true, Code: c.Code, Section: c.Section, At: c.At, Key: c.Key}
	if len(c.chains) > 0 {
		state := scoredState{Set: c.set, BPM: c.bpm}
		for name, sc := range c.chains {
			state.Chains = append(state.Chains, chainsState{Chain: name, Fresh: sc.fresh, Born: sc.born, Turn: sc.turn, Names: sc.names, Seqs: sc.seqs, Still: sc.still})
		}
		sort.Slice(state.Chains, func(i, j int) bool { return state.Chains[i].Chain < state.Chains[j].Chain })
		b, _ := json.Marshal(state)
		out.State = string(b)
	}
	if _, had := scoreds.had(out); !had {
		scoreds.keep(out, c)
	}
	return out
}

func ScoredOf(r lang.Readied) *Scored {
	if !r.Made {
		return nil
	}
	return scoreds.of(r, func() *Scored {
		out := &Scored{Code: r.Code, Section: r.Section, At: r.At, Key: r.Key}
		var state scoredState
		if r.State != "" && json.Unmarshal([]byte(r.State), &state) == nil && len(state.Chains) > 0 {
			out.set, out.bpm, out.chains = state.Set, state.BPM, map[string]scoredChain{}
			set := Parse(state.Set)
			for _, c := range state.Chains {
				sc := scoredChain{fresh: c.Fresh, born: c.Born, turn: c.Turn, names: c.Names, seqs: c.Seqs, still: c.Still}
				if w, err := set.part(c.Chain); err == nil {
					p, _ := set.playIn(c.Chain, w, r.Section, state.BPM)
					sc.part = turned(p, c.Turn)
				}
				out.chains[c.Chain] = sc
			}
		}
		return out
	})
}

func (conductor) VersionOf(code string) string { return Version(code) }
func (conductor) OwnSound() string             { return OwnSound }

func (conductor) Explain(code string, line, col int, said string) string {
	if lines := strings.Split(code, "\n"); line >= 1 && line <= len(lines) {
		said = explain(said, lines[line-1], strings.Join(lines[line:], "\n"), col)
	}
	return Advise(said)
}

func (conductor) Failed(version, said string) string {
	if v := version; v != "" && v != DefaultVersion {
		// a release as it was published: the fixes are in the default one
		return "Glicol " + v + " cannot play this: it fails on it (" + said + "). Without the // glicol: " + v + " line, Glicol " + DefaultVersion + " plays the set, and it has fixes for what the releases fail on (reverb, expr, meta scripts, patterns)"
	}
	return "Glicol cannot play this: it fails on it (" + said + ")"
}

// untried is code Ready has not been told the trying of.
type untried string

// Ready is Prepare, asked as often as it has code to try: each time it
// walks the road again with what is known of the tries so far, and stops
// at the first it does not know of.
func (conductor) Ready(a lang.Asked, tried []lang.Tried) (out lang.Ready) {
	defer func() {
		if p := recover(); p != nil {
			code, is := p.(untried)
			if !is {
				panic(p)
			}
			out = lang.Ready{Try: string(code)}
		}
	}()
	try := func(code string) error {
		for _, t := range tried {
			if t.Code == code {
				if t.Refused != "" {
					return errors.New(t.Refused)
				}
				return nil
			}
		}
		panic(untried(code))
	}
	var said []lang.Remark
	say := func(text string, warn bool) { said = append(said, lang.Remark{Text: text, Warn: warn}) }
	p := Prepare(Asked{Set: a.Set, Code: a.Code, Section: a.Section, Key: a.Key, BPM: a.BPM, At: a.At, NextBar: a.NextBar, Before: ScoredOf(a.Before), Buses: a.Buses}, try, say)
	return lang.Ready{Readied: Readied(p.Scored), Played: p.Played, Voices: p.Voices, Said: said}
}

func (conductor) Rescore(set, section string, key int, bpm, at float64, was lang.Readied, nextBar float64) lang.Readied {
	s := *scoreFor(set, section, bpm, at, ScoredOf(was), nextBar)
	s.Key = key
	return Readied(&s)
}

func (conductor) Fresh(p, was lang.Readied) bool {
	s := ScoredOf(p)
	return s != nil && s.Fresh(ScoredOf(was))
}

func (conductor) Begun(p lang.Readied, beat float64) lang.Readied {
	s := ScoredOf(p)
	if s == nil {
		return p
	}
	return Readied(s.Begun(beat))
}

func (conductor) Steps(p lang.Readied, bpm float64) []lang.PartSteps {
	s := ScoredOf(p)
	if s == nil {
		return nil
	}
	steps := s.Steps(bpm)
	out := make([]lang.PartSteps, 0, len(steps))
	for name, st := range steps {
		out = append(out, lang.PartSteps{Part: name, Steps: st})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Part < out[j].Part })
	return out
}

func (conductor) Variant(set string, p lang.Readied, key int, bpm float64, voices []string, buses int) string {
	s := ScoredOf(p)
	if s == nil {
		s = &Scored{Code: p.Code}
	}
	return Variant(set, s, key, bpm, voices, buses)
}

func (conductor) WithOld(code, old string, oldBPM float64) string { return WithOld(code, old, oldBPM) }

func (conductor) OldNames(heard []string) []string {
	out := make([]string, len(heard))
	for i, n := range heard {
		out[i] = OldPrefix + n
	}
	return out
}

func (conductor) OldPart(part string) (string, bool) { return strings.CutPrefix(part, OldPrefix) }

func (conductor) Split(code string, engines int, homeParts []string, homeIn []int) ([]string, []string, []int) {
	var home map[string]int
	if homeParts != nil {
		home = map[string]int{}
		for i, name := range homeParts {
			if i < len(homeIn) {
				home[name] = homeIn[i]
			}
		}
	}
	parts, homes := Split(code, engines, home)
	names := make([]string, 0, len(homes))
	for name := range homes {
		names = append(names, name)
	}
	slices.Sort(names)
	in := make([]int, len(names))
	for i, name := range names {
		in[i] = homes[name]
	}
	return parts, names, in
}

func (conductor) Samples(code string) []lang.SampleUse {
	var out []lang.SampleUse
	for _, u := range Samples(code) {
		out = append(out, lang.SampleUse{Name: u.Name, Line: u.Line})
	}
	return out
}

func (conductor) RenameSamples(code string, from, to []string) string {
	names := map[string]string{}
	for i, f := range from {
		if i < len(to) {
			names[f] = to[i]
		}
	}
	return RenameSamples(code, names)
}

func (conductor) Sings(code, part string) []string { return Sings(code, part) }
func (conductor) Pitches(code, part string) []int  { return Pitches(code, part) }

// Expands reports whether code has JavaScript to run before it is read
// (between ## and #): running it is not this package's (lang.Expander).
func (conductor) Expands(code string) bool { return strings.Contains(code, "##") }
