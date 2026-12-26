package glicol

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/CurtisD4q/susynth/kit/score"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// How a set's notes are played beyond what Glicol's seq can say (// swing
// 58, // humanise 8, // lead vel 127 80, // lead len 0.5 1) is read by
// kit/songmodel, the same for every language. On glicol.org these
// are only comments: the set plays straight, every note at one level.
// Here the timing is given to Glicol in the seq itself (Grooved), and the
// levels and lengths go with each note (steps). This file is Glicol's
// side of that, and keeps the names the program still asks it for.

// What a set may ask for.
const (
	MinSwing, MaxSwing = songmodel.MinSwing, songmodel.MaxSwing // percent
	MaxHumanise        = songmodel.MaxHumanise                  // milliseconds
	MaxHumaniseLevel   = songmodel.MaxHumaniseLevel             // percent
	MaxVel             = songmodel.MaxVel
	MinLen, MaxLen     = songmodel.MinLen, songmodel.MaxLen // beats
)

// Groove is how a chain's notes are moved from where its seq writes them.
type Groove = songmodel.Groove

const (
	howSwing    = "swing reads // swing 58 (50 straight to 75, the off-beat eighths late; // swing 58 16 for sixteenths), or // CHAIN swing 58 for one chain"
	howHumanise = "humanise reads // humanise 8 (each note up to that many ms off, to 50; level 20 after it, up to that many percent quieter), or // CHAIN humanise 8"
	howVel      = "a chain's levels read // CHAIN vel 127 80 100 (1 to 127 for each note in turn, - to leave one)"
	howLen      = "a chain's lengths read // CHAIN len 0.5 1 0.25 (beats for each note in turn, - to leave one)"
)

// saidOf are the comments of kinds, in the order of their lines, as
// songmodel takes them.
func (s *Set) saidOf(kinds ...Kind) []score.Line {
	var out []score.Line
	for _, c := range s.Comments {
		if slices.Contains(kinds, c.Kind) {
			out = append(out, score.Line{No: c.Line, Text: c.Text})
		}
	}
	return out
}

func readSwing(c Comment) (swing float64, unit int, ok bool) {
	_, swing, unit, ok = songmodel.ReadSwing(c.Text)
	return swing, unit, ok
}

func readHumanise(c Comment) (ms, level float64, ok bool) {
	_, ms, level, ok = songmodel.ReadHumanise(c.Text)
	return ms, level, ok
}

// GrooveOf is how the notes of the chain called name are moved: what the
// set says for every chain, but for what it says of this one.
func (s *Set) GrooveOf(name string) (out Groove) {
	if isOld(name) { // a set going out: its own groove is in its seqs already (MixOut)
		return Groove{Swing: MinSwing, Unit: 8}
	}
	defer func() {
		if slidName.MatchString(name) {
			out.Human = 0 // its seqs move together
		}
	}()
	if name == "" {
		return s.Grooves.Of("")
	}
	return s.Grooves.Of(scoredFor(name))
}

func (s *Set) grooveMistakes() []Mistake {
	var out []Mistake
	for _, m := range songmodel.SwingMistakes(s.saidOf(KindSwing, KindHumanise), inGlicol, s.has) {
		out = append(out, Mistake{m.Line, m.Text})
	}
	steps := s.steps(0)
	one := func(c Comment, what string) {
		name := c.Fields[1]
		switch st, heard := steps[name]; {
		case strings.HasPrefix(name, "~"):
			out = append(out, Mistake{c.Line, what + " is said of a chain that is heard, as it is its sound that is turned up and down: " + name + " is not heard by itself"})
		case !heard:
			out = append(out, Mistake{c.Line, what + ": the code has no chain called " + name})
		case len(st.Steps) == 0:
			out = append(out, Mistake{c.Line, what + ": " + name + " has no one seq whose notes these could be (none, or more than one)"})
		}
	}
	for _, c := range s.Said(KindVel) {
		if why := songmodel.VelMistake(score.Line{No: c.Line, Text: c.Text}, inGlicol); why != "" {
			out = append(out, Mistake{c.Line, why})
		} else {
			one(c, "vel")
		}
	}
	for _, c := range s.Said(KindLen) {
		if why := songmodel.LenMistake(score.Line{No: c.Line, Text: c.Text}, inGlicol); why != "" {
			out = append(out, Mistake{c.Line, why})
		} else {
			one(c, "len")
		}
	}
	// a swing a seq cannot be given: its bar does not come round on the beat swung
	for _, q := range s.seqs() {
		if g := s.GrooveOf(q.chain); g.Swing > MinSwing && !q.swings(g, s.Bar()) {
			line := q.line
			for _, c := range s.Said(KindSwing) {
				if c.Fields[1] == q.chain {
					line = c.Line
				}
			}
			out = append(out, Mistake{line, "swing: the seq of " + q.chain + " " + q.why(g) + ", so it plays straight"})
		}
	}
	return out
}

// seqNode is one seq of the code: where its words are, and how fast it
// goes round.
type seqNode struct {
	chain    string
	line     int
	from, to int     // its words, in bytes of the line
	words    int     // how many they are
	speed    float64 // of the chain, 0 when it is not a number
	steps    []Step
	whole    bool // every part of every word is a note, a ~chain or a rest
	n        int  // which of the set's seqs it is
}

// swings reports whether the seq can be swung by g: it goes round in a
// whole number of the pairs of notes swung.
func (q seqNode) swings(g Groove, bar float64) bool {
	if q.speed <= 0 || !q.whole || q.words == 0 {
		return false
	}
	pairs := float64(g.Unit) / 2 * bar / 4 / q.speed // in one time round
	return pairs >= 1-1e-9 && math.Abs(pairs-math.Round(pairs)) < 1e-9
}

func (q seqNode) why(g Groove) string {
	switch {
	case q.speed <= 0:
		return "goes at a speed that is not a number"
	case !q.whole:
		return "has a word that is not notes and rests"
	}
	return fmt.Sprintf("goes round %s times a bar, which does not hold a whole number of pairs of %dths", strconv.FormatFloat(q.speed, 'g', 4, 64), g.Unit)
}

// seqs finds every seq of the code. They are found once and kept: a set's
// steps are asked for several times as it is read and as it is run, and in
// a long set taking its seqs apart is most of the work. What is given is
// shared: change nothing in it.
func (s *Set) seqs() []seqNode {
	s.taken.once.Do(func() {
		s.taken.seqs = s.readSeqs()
		n := 0
		for _, q := range s.taken.seqs {
			n += len(q.steps)
		}
		s.taken.steps.Store(int64(n))
	})
	return s.taken.seqs
}

func (s *Set) readSeqs() []seqNode {
	var out []seqNode
	var words, parts []word
	for _, c := range s.Chains {
		speed := 1.0
		for ln := c.First; ln <= c.Last; ln++ {
			line := stripComment(s.Lines[ln-1])
			start := 0
			if ln == c.First {
				start = strings.Index(line, ":") + 1
			}
			for _, node := range splitNodes(line, start) {
				words = appendFields(words[:0], line, node.from, node.to)
				if len(words) == 0 {
					continue
				}
				switch words[0].text {
				case "speed":
					speed = 0
					if len(words) > 1 {
						if v, err := Number(words[1].text); err == nil && v > 0 {
							speed = v
						}
					}
				case "seq":
					if len(words) < 2 {
						continue
					}
					q := seqNode{chain: c.Name, line: ln, from: words[1].from, to: words[len(words)-1].to, words: len(words) - 1, speed: speed, whole: true}
					q.steps = seqSteps(line, ln, words[1:])
					notes := 0
					for _, w := range words[1:] {
						if w.text == "_" {
							continue
						}
						parts = appendCompound(parts[:0], w.text)
						for _, p := range parts {
							if p.text != "_" {
								notes++
							}
						}
					}
					q.whole, q.n = notes == len(q.steps), len(out)
					out = append(out, q)
				}
			}
		}
	}
	return out
}

// chance is a number from 0 up to 1 that is always the same for the same
// chain, note and purpose: what "by chance" is, for a part that repeats.
func chance(chain string, note int, purpose string) float64 {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%s/%d/%s", chain, note, purpose) // a hash takes every write
	return float64(h.Sum64()>>11) / (1 << 53)
}

// moved is where each step of a seq is played, from 0 up to 1 of its time
// round, under the chain's groove at a tempo: swung, then humanised.
func (s *Set) moved(q seqNode, bpm float64) []float64 {
	g := s.GrooveOf(q.chain)
	out := make([]float64, len(q.steps))
	swing := g.Swing > MinSwing && q.swings(g, s.Bar())
	for i, st := range q.steps {
		t := st.At
		if swing {
			pair := 2 / float64(g.Unit) * 4 / s.Bar() * q.speed // of the time round
			x := t / pair
			n := math.Floor(x)
			f, share := x-n, g.Swing/100
			if f < 0.5 {
				f = f * share / 0.5
			} else {
				f = share + (f-0.5)*(1-share)/0.5
			}
			t = (n + f) * pair
		}
		if g.Human > 0 && bpm > 0 && q.speed > 0 && q.whole {
			round := 240 / bpm / q.speed // seconds
			t += (2*chance(q.chain, i, "time") - 1) * g.Human / 1000 / round
			if t < 0 && len(s.Song.Sections) > 0 {
				// before the seq begins is the end of the time round before it, and
				// in a song that can be another section's: its chords, or silence
				t = 0
			}
		}
		t -= math.Floor(t)
		out[i] = t
	}
	return out
}

// played is a seq as it is given to Glicol under the chain's groove at a
// tempo: its words written anew, and where each of its steps is then
// played, from 0 up to 1 of its time round. Not moved: the seq is left as
// it is written, and its steps are where it writes them. It is found once
// for a tempo, and what is given is shared: change nothing in it.
func (s *Set) played(q seqNode, bpm float64) (words []string, at []float64, moved bool) {
	k, p := placedAt{q.n, bpm}, &s.placed
	p.Lock()
	defer p.Unlock()
	got, had := p.at[k]
	if !had {
		got.words, got.at, got.moved = s.place(q, bpm)
		if p.at == nil || len(p.at) > 4*len(s.seqs()) {
			p.at = map[placedAt]placedSeq{}
		}
		p.at[k] = got
	}
	return got.words, got.at, got.moved
}

type placedAt struct {
	seq int
	bpm float64
}

type placedSeq struct {
	words []string
	at    []float64
	moved bool
}

func (s *Set) place(q seqNode, bpm float64) (words []string, at []float64, moved bool) {
	at = make([]float64, len(q.steps))
	for i, st := range q.steps {
		at[i] = st.At
	}
	if !q.whole || q.speed <= 0 || s.GrooveOf(q.chain).Straight() {
		return nil, at, false
	}
	want := s.moved(q, bpm)
	for i := range want {
		if math.Abs(want[i]-at[i]) > 1e-12 {
			moved = true
		}
	}
	if !moved {
		return nil, at, false
	}
	words, at = seqWords(q.steps, want, q.words)
	return words, at, true
}

// Grooved is code as it is given to Glicol to play with the set's swing
// and humanise, at a tempo: each seq that is moved is written anew, its
// notes where they are to be played (a note a third of the way through its
// step is _60_), and the comments that asked for it are left empty, so
// that what is given is moved no further if it is given again. Every line
// keeps its number, and a set that moves nothing is given as it is.
func Grooved(code string, bpm float64) string {
	return grooveds.of(grooveAsked{code, bpm}, func() string { return grooved(code, bpm) })
}

type grooveAsked struct {
	code string
	bpm  float64
}

var grooveds = memo[grooveAsked, string]{most: 4}

func grooved(code string, bpm float64) string {
	s := Parse(code)
	if len(s.Said(KindSwing))+len(s.Said(KindHumanise)) == 0 {
		return code
	}
	r := s.Rewrite()
	var spans []Span
	for _, q := range s.seqs() {
		if !q.whole || q.speed <= 0 || s.GrooveOf(q.chain).Straight() {
			continue
		}
		words, _, moved := s.played(q, bpm)
		if !moved {
			continue
		}
		line := s.Lines[q.line-1]
		spans = append(spans, Span{Line: q.line, From: runeCol(line, q.from), To: runeCol(line, q.to), Text: strings.Join(words, " ")})
	}
	r.setSpans(spans)
	if !r.Changed() {
		return code
	}
	// what was asked is done: the comments that asked are taken out, so
	// that code given twice is not moved twice
	for _, c := range s.Comments {
		if c.Kind == KindSwing || c.Kind == KindHumanise {
			r.SetLine(c.Line, "//")
		}
	}
	return r.Text()
}

// The finest a step is cut to place a note in it, and how near its place a
// note must be to be put on a coarser cut.
const (
	maxCut   = 96
	cutSlack = 1.0 / 256
)

// seqWords writes a seq of n words whose notes are played at at, from 0 up
// to 1 of its time round, and says where each then is: a word with notes
// off its start is cut into as many parts as place them (60 a third of the
// way in is _60_), and a note is on the part nearest its place.
func seqWords(steps []Step, at []float64, n int) (words []string, placed []float64) {
	type note struct {
		f    float64 // from 0 up to 1 of its word
		text string
		step int
	}
	placed = make([]float64, len(steps))
	// which notes are in each word: the first, and after each the next (each
	// is its place and one, 0 is none)
	list := make([]int32, 2*n+len(steps))
	first, last, next := list[:n], list[n:2*n], list[2*n:]
	in := func(i int) (word int, f float64) {
		x := at[i] * float64(n)
		w := int(math.Floor(x + 1e-9))
		if w >= n {
			w = n - 1
		}
		return w, math.Max(0, x-float64(w))
	}
	for i := range steps {
		w, _ := in(i)
		if first[w] == 0 {
			first[w] = int32(i) + 1
		} else {
			next[last[w]-1] = int32(i) + 1
		}
		last[w] = int32(i) + 1
	}
	out := make([]string, n)
	single := map[float64][2]int{} // the cut, and the part of it, of a note alone in its word: a swung seq has many alike
	var notes []note
	for w := range out {
		if first[w] == 0 {
			out[w] = "_"
			continue
		}
		notes = notes[:0]
		for i := first[w]; i > 0; i = next[i-1] {
			_, f := in(int(i) - 1)
			notes = append(notes, note{f, steps[i-1].Span.Text, int(i) - 1})
		}
		if len(notes) == 1 {
			nt := notes[0]
			at, had := single[nt.f]
			for q := 1; q <= maxCut && !had; q++ {
				p := int(math.Round(nt.f * float64(q)))
				if had = p < q && (q == maxCut || math.Abs(float64(p)/float64(q)-nt.f) <= cutSlack); had {
					at = [2]int{q, p}
					single[nt.f] = at
				}
			}
			if had {
				out[w] = nt.text
				if at[0] > 1 {
					out[w] = strings.Repeat("_", at[1]) + nt.text + strings.Repeat("_", at[0]-1-at[1])
				}
				placed[nt.step] = (float64(w) + float64(at[1])/float64(at[0])) / float64(n)
				continue
			}
		}
		// the coarsest cut that has every note near its place, each on a part of its own
		cut, parts := maxCut, []int(nil)
		at := make([]int, len(notes))
		for q := 1; q <= maxCut; q++ {
			used, fits := [maxCut + 1]bool{}, true
			for i, nt := range notes {
				p := int(math.Round(nt.f * float64(q)))
				if p >= q || used[p] || (q < maxCut && math.Abs(float64(p)/float64(q)-nt.f) > cutSlack) {
					fits = false
					break
				}
				at[i], used[p] = p, true
			}
			if fits {
				cut, parts = q, at
				break
			}
		}
		if parts == nil { // too many notes too close: each on the next part free
			used := map[int]bool{}
			for _, nt := range notes {
				p := min(cut-1, int(nt.f*float64(cut)))
				for used[p] && p < cut-1 {
					p++
				}
				for used[p] && p > 0 {
					p--
				}
				parts, used[p] = append(parts, p), true
			}
		}
		cells := make([]string, cut)
		for i := range cells {
			cells[i] = "_"
		}
		for i, nt := range notes {
			cells[parts[i]] = nt.text
		}
		var b strings.Builder
		for i, c := range cells {
			// two numbers side by side would read as one: 60 then 62 is 60_62 only with a rest between
			if i > 0 && c != "_" && cells[i-1] != "_" && !(strings.HasPrefix(c, "~") && strings.HasPrefix(cells[i-1], "~")) {
				cells = nil
				break
			}
			b.WriteString(c)
		}
		for i, nt := range notes {
			placed[nt.step] = (float64(w) + float64(parts[i])/float64(cut)) / float64(n)
		}
		if cells == nil { // cut twice as fine, so a rest lies between them
			fine := make([]string, 2*cut)
			for i := range fine {
				fine[i] = "_"
			}
			for i, nt := range notes {
				fine[2*parts[i]] = nt.text
			}
			b.Reset()
			for _, c := range fine {
				b.WriteString(c)
			}
		}
		out[w] = b.String()
	}
	return out, placed
}
