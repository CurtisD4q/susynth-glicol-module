package glicol

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/CurtisD4q/susynth/kit/plan"
	"github.com/CurtisD4q/susynth/kit/score"
)

// A set from a plan (plan.Plan): its notes as patterns, one for each part in
// each section that plays them, and a chain for each part with the sound the
// plan gives it. Everything the plan says is a line of the set, to be read
// and changed there; nothing is in the set that the plan does not say but
// what a set cannot be without, the level of each part, which is left for
// its job to say.

// FromPlan is p as a set, and the part of the plan each of its chains is: a
// part that sounds otherwise in some section has a chain more for it there.
// p has to be whole: read with no errors.
func FromPlan(p *plan.Plan) (string, map[string]*plan.Part, error) {
	w := &planWriter{p: p, bar: score.BarBeats(p.Num, p.Den), rooms: map[float64]string{}}
	code, err := w.set()
	parts := map[string]*plan.Part{}
	for _, c := range w.chains {
		parts[c.name] = c.part
	}
	return code, parts, err
}

// planChain is a chain of the set: a part, as it sounds in some sections.
type planChain struct {
	name string
	part *plan.Part
	in   map[string]bool // the playings it is heard in
}

type planWriter struct {
	p      *plan.Plan
	bar    float64
	lines  []string // the set's comments
	rooms  map[float64]string
	chains []planChain
}

func (w *planWriter) say(format string, a ...any) {
	w.lines = append(w.lines, CommentMark+" "+fmt.Sprintf(format, a...))
}

// played is one playing of a section: a section played twice is two, as a
// set's sections each have a name.
type played struct {
	*plan.Section
	as string
}

// plainly is a person's text in a comment: one line, with nothing in it that
// is run (##...# is JavaScript to Glicol).
func plainly(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "#", "")), " ")
}

func (w *planWriter) set() (string, error) {
	w.head()
	if p := w.p; p.Drummer != "" {
		w.say("drummer %s", p.Drummer)
	}
	song := w.playings()
	w.split(song)
	w.lines = append(w.lines, "")
	for _, s := range song {
		var in []string
		for _, c := range w.chains {
			if c.in[s.as] {
				in = append(in, c.name)
			}
		}
		w.say("section %s %s: %s", s.as, barsSaid(s.Bars), strings.Join(in, " "))
	}
	for _, s := range song {
		if s.Level != nil && *s.Level != 0 {
			w.say("%s level %+g dB", s.as, *s.Level)
		}
		if len(s.Chords) > 0 {
			w.say("%s chords %s", s.as, strings.Join(s.Chords, " "))
		}
	}
	for _, s := range song {
		if s.Drummer != "" {
			w.say("%s drummer %s", s.as, s.Drummer)
		}
	}
	var chains []string
	for _, c := range w.chains {
		w.lines = append(w.lines, "")
		middle, err := w.notes(c, song)
		if err != nil {
			return "", err
		}
		code, err := w.sound(c, middle)
		if err != nil {
			return "", err
		}
		chains = append(chains, code)
	}
	return strings.Join(w.lines, "\n") + "\n\n" + strings.Join(chains, "\n") + "\n", nil
}

// split makes the chains: one for each part, and one more for each other way
// it sounds.
func (w *planWriter) split(song []played) {
	taken := map[string]bool{}
	for _, o := range w.p.Parts {
		taken[o.Name] = true
	}
	for _, o := range w.p.Parts {
		first := len(w.chains)
		for _, s := range song {
			if !slices.Contains(s.Parts, o.Name) {
				continue
			}
			in, _ := w.p.For(s.Section, o.Name)
			i := slices.IndexFunc(w.chains[first:], func(c planChain) bool {
				return same(c.part.Sound, in.Sound) && c.part.Slide == in.Slide && c.part.Level == in.Level
			})
			if i < 0 {
				i = len(w.chains) - first
				name := o.Name
				if i > 0 {
					for name = o.Name + "_" + s.Name; taken[name]; name += "b" {
					}
					taken[name] = true
				}
				w.chains = append(w.chains, planChain{name, in, map[string]bool{}})
			}
			w.chains[first+i].in[s.as] = true
		}
	}
}

// playings are the sections in the order they are played, each with a name
// of its own that no chain has.
func (w *planWriter) playings() []played {
	used := map[string]bool{}
	for _, o := range w.p.Parts {
		used[o.Name] = true
	}
	for _, s := range w.p.Sections {
		used[s.Name] = true
	}
	var out []played
	times := map[string]int{}
	for _, n := range w.p.Order {
		i := slices.IndexFunc(w.p.Sections, func(s *plan.Section) bool { return s.Name == n })
		if i < 0 {
			continue
		}
		as := n
		chain := slices.ContainsFunc(w.p.Parts, func(o *plan.Part) bool { return o.Name == n })
		if times[n]++; times[n] > 1 || chain {
			for k := max(times[n], 2); ; k++ {
				if as = n + strconv.Itoa(k); strings.IndexByte("0123456789", n[len(n)-1]) >= 0 {
					as = n + "_" + strconv.Itoa(k)
				}
				if !used[as] {
					break
				}
			}
		}
		used[as] = true
		out = append(out, played{w.p.Sections[i], as})
	}
	return out
}

// notes writes what a part plays, a pattern for each different thing, and
// gives back its middle note.
func (w *planWriter) notes(c planChain, song []played) (int, error) {
	o := c.part
	type pat struct {
		name  string
		lines []string
	}
	var pats []pat
	type use struct { // what the chain plays, and the sections it does in
		how string
		in  []string
	}
	var uses []use
	var pitches []int
	for _, s := range song {
		if !c.in[s.as] {
			continue
		}
		notes, err := w.p.Uncut(s.Section, o.Name)
		if err != nil {
			return 0, err
		}
		for _, n := range notes.Notes {
			pitches = append(pitches, n.Pitch)
		}
		var how []string
		if !w.p.Drummed(s.Section, o.Name) { // else the drummer's line says it
			body, err := score.Written("@", notes, w.bar)
			if err != nil {
				return 0, fmt.Errorf("part %s in section %s: %w", o.Name, s.Name, err)
			}
			i := slices.IndexFunc(pats, func(x pat) bool { return slices.Equal(x.lines, body) })
			if i < 0 {
				i = len(pats)
				name := o.Name + "_" + s.Name
				for slices.ContainsFunc(pats, func(y pat) bool { return y.name == name }) {
					name += "b"
				}
				pats = append(pats, pat{name, body})
				for _, l := range body {
					w.say("%s", strings.Replace(l, "pattern @", "pattern "+name, 1))
				}
			}
			how = append(how, pats[i].name)
		}
		if from, early := s.Cut(o.Name); from > 1 || early > 0 {
			if from > 1 {
				how = append(how, fmt.Sprintf("from bar %d", from))
			}
			if early > 0 {
				how = append(how, fmt.Sprintf("stop %s beats early", num(early)))
			}
		}
		if len(how) == 0 {
			continue
		}
		said := strings.Join(how, ", ")
		if i := slices.IndexFunc(uses, func(u use) bool { return u.how == said }); i >= 0 {
			uses[i].in = append(uses[i].in, s.as)
		} else {
			uses = append(uses, use{said, []string{s.as}})
		}
	}
	for _, u := range uses {
		w.say("%s in %s: %s", c.name, strings.Join(u.in, " "), u.how)
	}
	if len(pitches) == 0 {
		return 60, nil
	}
	slices.Sort(pitches)
	return pitches[len(pitches)/2], nil
}

// sound writes what a chain sounds like: its code, and the lines about it.
func (w *planWriter) sound(c planChain, middle int) (string, error) {
	o, name := c.part, c.name
	s := o.Sound
	set := s.Set
	attack, decay := set["attack"], set["decay"]
	if _, ok := set["attack"]; !ok {
		attack = 5
	}
	chain := ""
	synth := map[string]string{"saw": "sawsynth", "square": "squsynth", "triangle": "trisynth"}[s.Name]
	switch {
	case s.Source == "sample":
		chain = fmt.Sprintf(`seq %d >> sp \%s`, middle, s.Name)
	case s.Source == "drum":
		node, ok := planDrums[s.Name]
		if !ok {
			return "", fmt.Errorf("part %s sounds %s, and Glicol has no %s of its own", o.Name, s.Name, s.Name)
		}
		if decay == 0 {
			decay = node.decay
		}
		chain = fmt.Sprintf("seq %d >> %s %s", middle, node.name, num(decay/1000))
	case s.Source == "synth" && synth != "" && decay > 0 && set["detune"] == 0:
		chain = fmt.Sprintf("seq %d >> %s %s %s", middle, synth, num(attack/1000), num(decay/1000))
	default:
		how := ""
		hold := decay
		switch s.Source {
		case "synth": // what Glicol has no synth for, or cannot hold
			how = "tone " + s.Name + " attack " + num(attack)
			if decay > 0 {
				how += " decay " + num(decay)
			}
			if d := set["detune"]; d > 0 {
				how += " detune " + num(d)
			}
			synth = map[string]string{"saw": "sawsynth", "square": "squsynth", "noise": "sawsynth"}[s.Name]
		case "voice":
			how = strings.TrimSpace("voice " + s.Name)
		case "instrument":
			how = "sfz " + s.Name
		case "plugin":
			how = s.Name
			if s.Preset != "" {
				how += " preset " + s.Preset
			}
		default:
			return "", fmt.Errorf("part %s has a sound this does not know: %s", o.Name, s.Source)
		}
		if synth == "" {
			synth = "trisynth"
		}
		if hold == 0 {
			hold = 500
		}
		w.say("%s plays %s", name, how)
		chain = fmt.Sprintf("seq %d >> %s %s %s", middle, synth, num(attack/1000), num(hold/1000))
	}
	if d := set["drive"]; d > 0 {
		w.say("%s through distortion distort %s", name, num(d/100))
	}
	// the cuts come after the distortion, which makes highs of its own
	if lo, hi := set["low cut"], set["high cut"]; lo > 0 || hi > 0 {
		l := name + " through filter"
		if lo > 0 {
			l += " low_cut " + num(lo)
		}
		if hi > 0 {
			l += " high_cut " + num(hi)
			if r := set["resonance"]; r > 0 {
				l += " res " + num(r/100)
			}
		}
		w.say("%s", l)
	}
	if e, t := set["echo"], set["echo time"]; e > 0 {
		w.say("%s through echo phase %s decay %s mix %s", name, num(t), num(6*t), num(e/100))
	}
	if v := set["pan"]; v != 0 {
		w.say("%s through pan pan %s", name, num(v/100))
	}
	if r := set["reverb"]; r > 0 {
		w.say("%s sends %s to %s", name, num(r/100), w.room(set["room"]))
	}
	if o.Slide > 0 {
		w.say("%s slide %s", name, num(o.Slide))
	}
	return name + ": " + chain + " >> mul 0.3", nil
}

func same(a, b plan.Sound) bool {
	if a.Source != b.Source || a.Name != b.Name || a.Preset != b.Preset || len(a.Set) != len(b.Set) {
		return false
	}
	for k, v := range a.Set {
		if x, ok := b.Set[k]; !ok || math.Abs(x-v) > 1e-9 {
			return false
		}
	}
	return true
}

// roomName is what a reverb of that size (%) is called.
func roomName(size float64) string { return "room" + strings.ReplaceAll(num(size), ".", "_") }

// room is the bus with a reverb of that size (%), made the first time.
func (w *planWriter) room(size float64) string {
	if n := w.rooms[size]; n != "" {
		return n
	}
	n := roomName(size)
	for slices.ContainsFunc(w.p.Parts, func(o *plan.Part) bool { return o.Name == n }) {
		n += "r"
	}
	w.rooms[size] = n
	w.say("bus %s reverb room %s", n, num(size/100))
	return n
}
