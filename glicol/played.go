package glicol

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// What is played by hand can be written into the set as notes: a take.
// The chain it was played on is given the take's notes, and every take is
// kept in a comment above the chain, with the notes the chain had before
// the first (take 0), so any can be gone back to:
//
//	// lead take 0: seq 60 _ 62 _
//	// lead take 1: speed 0.5 >> seq 60 _ _ _ 64 _ _ _ …
//	// lead take 1 vel 100 80 127
//	// lead vel 100 80 127
//	lead: speed 0.5 >> seq 60 _ _ _ 64 _ _ _ … >> sawsynth 0.01 0.2 >> mul 0.3
//
// The notes stay in the chain itself, before its synth: Glicol says which
// notes a chain plays, for the piano roll and each note's level, only of a
// seq with its synth after it.
//
// A seq plays one note at a time, so a chord (notes played on one step)
// is written as the chord helper writes one: the chain keeps the first
// note of each step, and each further note is in a ~chain of its own with
// the chain's synth, added to the chain after its synth:
//
//	// lead take 2: seq 60 _ 62 _ | seq 64 _ _ _ | seq 67 _ _ _
//	lead: seq 60 _ 62 _ >> sawsynth 0.01 0.2 >> add ~leadv2 >> add ~leadv3 >> mul 0.3
//	~leadv2: seq 64 _ _ _ >> sawsynth 0.01 0.2
//	~leadv3: seq 67 _ _ _ >> sawsynth 0.01 0.2
//
// The take's comment has its voices with | between them. What is said of
// levels and lengths (vel, len) is said of the chain's own notes, the
// first of each step: Glicol turns up and down what is heard, and a
// ~chain is not heard by itself.

var (
	keptTake = regexp.MustCompile(`^\s*//\s*([a-z][a-z0-9_]*)\s+take\s+([0-9]+)\s*:\s*(\S.*?)\s*$`)
	keptSaid = regexp.MustCompile(`^\s*//\s*([a-z][a-z0-9_]*)\s+take\s+([0-9]+)\s+(vel|len)\s+(\S.*?)\s*$`)
)

// HandNote is a note played by hand.
type HandNote = songmodel.HandNote

// TakeSteps is how many steps a bar of a take has in 4/4: sixteenths.
const TakeSteps = 16

// MaxTakeBars is the most bars a take has.
const MaxTakeBars = 8

// TakeBars is how many bars, of bar beats, a take of so many beats is written as: 1, 2,
// 4 or 8, the least that holds it.
func TakeBars(beats, bar float64) int {
	bars := 1
	for bars < MaxTakeBars && float64(bars)*bar < beats-0.125 {
		bars *= 2
	}
	return bars
}

// TakeVoices is the most notes of one step a take keeps: a chord of four.
const TakeVoices = 4

// voiceSep parts a take's voices where its notes are written on one line.
const voiceSep = " | "

// TakeSeq writes notes played over so many bars as a seq, each note on
// the nearest sixteenth: the code after a chain's name, and the velocity
// of each note of that seq in its order. Glicol's seq plays one note at a
// time, so notes that fall on one step are a chord: the first played is
// the seq's, and each further one goes in a seq of its own, written after
// the first with | between (AddTake makes a ~chain of each). A take with
// no two notes on a step is one seq, as it always was. lost says how many
// notes went: a note played twice on a step, and those past a chord of
// TakeVoices.
func TakeSeq(notes []HandNote, bars int, bar float64) (code string, vel []int, lost int) {
	steps := int(math.Round(4*bar)) * bars
	at := make([][]*HandNote, steps)
	voices := 1
	for i := range notes {
		n := &notes[i]
		if n.Note < 0 || n.Note > 127 {
			continue
		}
		k := int(math.Round(n.Beat*TakeSteps/4)) % steps
		if k < 0 {
			k += steps
		}
		if len(at[k]) >= TakeVoices || slices.ContainsFunc(at[k], func(o *HandNote) bool { return o.Note == n.Note }) {
			lost++
			continue
		}
		at[k] = append(at[k], n)
		voices = max(voices, len(at[k]))
	}
	speed := ""
	if bars > 1 {
		speed = "speed " + strconv.FormatFloat(1/float64(bars), 'f', -1, 64) + " >> "
	}
	var out []string
	for v := 0; v < voices; v++ {
		words := make([]string, steps)
		for k, ns := range at {
			words[k] = "_"
			if v < len(ns) {
				words[k] = strconv.Itoa(ns[v].Note)
				if v == 0 {
					vel = append(vel, max(1, min(ns[v].Velocity, 127)))
				}
			}
		}
		out = append(out, speed+"seq "+strings.Join(words, " "))
	}
	return strings.Join(out, voiceSep), vel, lost
}

// TakeNotes is how many notes a take's code (TakeSeq's) plays in all.
func TakeNotes(code string) int {
	n := 0
	for _, w := range strings.Fields(code) {
		if _, err := strconv.Atoi(w); err == nil {
			n++
		}
	}
	return n
}

// played is a chain as takes see it: the nodes that give it notes, the
// synth they start, and where on its first line the synth begins.
type playedChain struct {
	c      Chain
	source []string // the nodes before the synth
	rest   string   // the first line from its synth on, with its comment
	whole  bool     // the source is all on the first line
	synth  string   // its synth, as written
	after  []string // the nodes after the synth, but for the chord voices added there
	tail   string   // the first line's comment, with the space before it
	voices []string // the chord voices added after the synth (~leadv2 …), in order
}

// voiceName is the ~chain of voice v (from 2) of a chord in the chain
// called name.
func voiceName(name string, v int) string { return "~" + name + "v" + strconv.Itoa(v) }

// voiceAdd is the chain a node adds, if the node is a chord voice of the
// chain called name being added (add ~leadv2).
func voiceAdd(name, node string) (string, bool) {
	f := strings.Fields(node)
	if len(f) != 2 || f[0] != "add" || !strings.HasPrefix(f[1], "~"+name+"v") {
		return "", false
	}
	if _, err := strconv.Atoi(f[1][len(name)+2:]); err != nil {
		return "", false
	}
	return f[1], true
}

func (s *Set) playedChain(name string) (playedChain, error) {
	c, ok := s.Chain(name)
	if !ok || !s.Hears(name) {
		return playedChain{}, fmt.Errorf("%s", chainMissing(name))
	}
	first := s.Lines[c.First-1]
	body := stripComment(first)
	colon := strings.Index(body, ":")
	parts := strings.Split(body[colon+1:], ">>")
	p := playedChain{c: c}
	for i, n := range parts {
		f := strings.Fields(n)
		if len(f) == 0 {
			continue
		}
		if playable[f[0]] {
			if len(p.source) == 0 {
				return p, fmt.Errorf("%s: its %s has nothing before it to give it notes", name, f[0])
			}
			p.rest = strings.TrimLeft(strings.Join(parts[i:], ">>"), " \t") + first[len(body):]
			p.whole = true
			p.synth, p.tail = strings.TrimSpace(n), first[len(body):]
			if t := strings.TrimRight(body, " \t"); len(t) < len(body) {
				p.tail = body[len(t):] + p.tail
			}
			for _, o := range parts[i+1:] {
				if v, is := voiceAdd(name, o); is {
					p.voices = append(p.voices, v)
				} else if strings.TrimSpace(o) != "" {
					p.after = append(p.after, strings.TrimSpace(o))
				}
			}
			return p, nil
		}
		p.source = append(p.source, strings.TrimSpace(n))
	}
	return p, fmt.Errorf("%s: for a take, its first line should start seq … >> and a synth, a drum or sp", name)
}

// KeptTake is a take kept in the set.
type KeptTake = songmodel.KeptTake

// PlayedTakes are the takes kept for the chain called name, in the order
// of their numbers, and the number of the one whose notes the chain has
// now (-1: none of them, as when the notes were changed by hand since).
func (s *Set) PlayedTakes(name string) (takes []KeptTake, now int) {
	byN := map[int]*KeptTake{}
	var order []int
	for i, line := range s.Lines {
		if m := keptTake.FindStringSubmatch(line); m != nil && m[1] == name {
			n, _ := strconv.Atoi(m[2])
			if byN[n] == nil {
				byN[n] = &KeptTake{N: n, Notes: m[3], Line: i + 1}
				order = append(order, n)
			}
		}
	}
	for i, line := range s.Lines {
		if m := keptSaid.FindStringSubmatch(line); m != nil && m[1] == name {
			n, _ := strconv.Atoi(m[2])
			if t := byN[n]; t != nil && m[3] == "vel" && t.VelLine == 0 {
				t.Vel, t.VelLine = m[4], i+1
			} else if t != nil && m[3] == "len" && t.LenLine == 0 {
				t.Len, t.LenLine = m[4], i+1
			}
		}
	}
	slices.Sort(order)
	now = -1
	has := ""
	if p, err := s.playedChain(name); err == nil {
		has = s.notesNow(p)
	}
	for _, n := range order {
		takes = append(takes, *byN[n])
		if has != "" && strings.Join(strings.Fields(byN[n].Notes), " ") == strings.Join(strings.Fields(has), " ") {
			now = n
		}
	}
	return takes, now
}

// notesNow is the notes the chain has, as a take keeps them: what is
// before its synth, and after it, with | between, what is before the
// synth of each chord voice added to it.
func (s *Set) notesNow(p playedChain) string {
	out := []string{strings.Join(p.source, " >> ")}
	for _, v := range p.voices {
		c, ok := s.Chain(v)
		if !ok {
			continue
		}
		body := stripComment(s.Lines[c.First-1])
		nodes := strings.Split(body[strings.Index(body, ":")+1:], ">>")
		var src []string
		for _, n := range nodes {
			if f := strings.Fields(n); len(f) > 0 && playable[f[0]] {
				break
			}
			src = append(src, strings.TrimSpace(n))
		}
		out = append(out, strings.Join(src, " >> "))
	}
	return strings.Join(out, voiceSep)
}

// said is what the set says of the levels (KindVel) or lengths (KindLen)
// of the chain's notes, as written after the word, "" for nothing.
func (s *Set) said(kind Kind, name string) string {
	out := ""
	for _, c := range s.Said(kind) {
		if c.Fields[1] == name {
			out = c.Fields[2]
		}
	}
	return out
}

// giveNotes has the chain play notes, with what is said of their levels
// and lengths ("" for nothing).
func (r *Rewrite) giveNotes(p playedChain, name, notes, vel, length string) {
	voices := strings.Split(notes, voiceSep)
	if len(voices) == 1 && len(p.voices) == 0 {
		r.SetLine(p.c.First, name+": "+notes+" >> "+p.rest) // no chord, before or now: the line as it was but for its notes
	} else {
		// the chain keeps the first voice; each other is a ~chain with the
		// chain's synth, added to it after its synth, so what follows the
		// synth shapes the whole chord
		line := name + ": " + strings.TrimSpace(voices[0]) + " >> " + p.synth
		var chains []string
		for i, v := range voices[1:] {
			vn := voiceName(name, i+2)
			line += " >> add " + vn
			chains = append(chains, vn+": "+strings.TrimSpace(v)+" >> "+p.synth)
		}
		for _, a := range p.after {
			line += " >> " + a
		}
		r.SetLine(p.c.First, line+p.tail)
		// the voices' own chains: those there are written over or taken
		// out, the rest go under the chain
		var add []string
		for i, text := range chains {
			if c, ok := r.set.Chain(voiceName(name, i+2)); ok {
				r.SetLine(c.First, text)
				for n := c.First + 1; n <= c.Last; n++ {
					r.Delete(n)
				}
			} else {
				add = append(add, text)
			}
		}
		for i := len(chains) + 2; ; i++ {
			c, ok := r.set.Chain(voiceName(name, i))
			if !ok {
				break
			}
			for n := c.First; n <= c.Last; n++ {
				r.Delete(n)
			}
		}
		if len(add) > 0 {
			r.after(p.c.Last, add...)
		}
	}
	for _, say := range []struct {
		kind Kind
		text string
	}{{KindVel, vel}, {KindLen, length}} {
		text := say.text
		if text != "" {
			text = name + " " + string(say.kind) + " " + text
		}
		r.Comment(say.kind, name, text)
	}
}

// AddTake writes a take for the chain called name and has the chain play
// it: seq is its notes (TakeSeq), vel each note's velocity, and lenSteps
// how many steps each is held (0: not said). The first time, the notes the
// chain had are kept too, as take 0, with what the set said of their
// levels and lengths. It gives the take's number.
func (s *Set) AddTake(name, seq string, vel []int, lenSteps float64) (*Rewrite, int, error) {
	p, err := s.playedChain(name)
	if err != nil {
		return nil, 0, err
	}
	takes, _ := s.PlayedTakes(name)
	r := s.Rewrite()
	keep := func(n int, notes, vel, length string) {
		tag := "// " + name + " take " + strconv.Itoa(n)
		r.AboveChain(name, tag+": "+notes)
		if vel != "" {
			r.AboveChain(name, tag+" vel "+vel)
		}
		if length != "" {
			r.AboveChain(name, tag+" len "+length)
		}
	}
	n := 1
	if len(takes) == 0 {
		keep(0, s.notesNow(p), s.said(KindVel, name), s.said(KindLen, name))
	} else {
		n = takes[len(takes)-1].N + 1
	}
	words := make([]string, len(vel))
	for i, v := range vel {
		words[i] = strconv.Itoa(v)
	}
	velText, lenText := strings.Join(words, " "), ""
	if lenSteps > 0 {
		lenText = strconv.FormatFloat(lenSteps, 'f', -1, 64)
	}
	keep(n, seq, velText, lenText)
	r.giveNotes(p, name, seq, velText, lenText)
	return r, n, nil
}

// UseTake has the chain called name play take n of those kept for it.
func (s *Set) UseTake(name string, n int) (*Rewrite, error) {
	p, err := s.playedChain(name)
	if err != nil {
		return nil, err
	}
	takes, _ := s.PlayedTakes(name)
	for _, t := range takes {
		if t.N == n {
			r := s.Rewrite()
			r.giveNotes(p, name, t.Notes, t.Vel, t.Len)
			return r, nil
		}
	}
	return nil, fmt.Errorf("%s has no take %d", name, n)
}
