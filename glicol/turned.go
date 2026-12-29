package glicol

import (
	"math"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// A set going out plays under new names, and Glicol begins a seq new to it
// from its first word. Of a seq that goes round in a bar no one hears it,
// as a mix comes in on the bar line; one of two bars would play its first
// bar twice. So its seqs are written from where they are then.

// Turned is lang.Turner's: code is the set p as Glicol is given it, and
// each seq of a chain of parts begins on beats on from its first. The
// chains the score shapes are turned already (ScoreFor), and a seq whose
// words are not all notes and rests is left as it is.
func Turned(p *Scored, code string, parts []string, on []float64) (out string, turned []string, by []float64) {
	s := Parse(code)
	r, share := s.Rewrite(), map[string][]float64{} // by the chain, for each of its seqs
	for _, q := range s.seqs() {
		i := slices.Index(parts, q.chain)
		_, shaped := p.chains[q.chain]
		x := 0.0
		if i >= 0 && i < len(on) && !shaped && q.whole && q.speed > 0 && q.words > 0 {
			x = on[i] / (s.Bar() / q.speed)
			x -= math.Floor(x)
		}
		line := s.Lines[q.line-1]
		if words, ok := q.begun(strings.Fields(line[q.from:q.to]), x); ok {
			r.SetSpan(q.line, runeCol(line, q.from), runeCol(line, q.to), strings.Join(words, " "))
		} else {
			x = 0
		}
		share[q.chain] = append(share[q.chain], x)
	}
	if !r.Changed() {
		return code, nil, nil
	}
	// what each heard chain plays is one seq, its own or one it takes from
	for _, c := range s.Heard {
		seqs := share[c]
		if len(seqs) == 0 {
			for _, u := range s.Uses(c) {
				seqs = append(seqs, share[u]...)
			}
		}
		if len(seqs) == 1 && seqs[0] > 0 {
			turned, by = append(turned, c), append(by, seqs[0])
		}
	}
	return r.Text(), turned, by
}

// begun is the seq's words, was, begun x, from 0 up to 1, of its time round
// after its first: the words themselves in another order where x is
// between two, and else each with its notes as far into it as they then
// are, as a swung one is written. Not ok: they are as they are.
func (q seqNode) begun(was []string, x float64) (words []string, ok bool) {
	n := len(was)
	at := x * float64(n)
	k := int(math.Round(at))
	switch {
	case math.Abs(at-float64(k)) > 1e-6:
	case k%n == 0:
		return nil, false
	default:
		for i := range n {
			words = append(words, was[(i+k)%n])
		}
		return words, true
	}
	steps, places := slices.Clone(q.steps), make([]float64, len(q.steps))
	place := func(s Step) float64 {
		p := s.At - x
		p -= math.Floor(p)
		// a hair before a word is that word's: the last part a word is cut
		// into begins further from it
		if w := math.Ceil(p * float64(n)); w-p*float64(n) < 1.0/(2*maxCut) {
			p = math.Mod(w/float64(n), 1)
		}
		return p
	}
	slices.SortStableFunc(steps, func(a, b Step) int {
		switch pa, pb := place(a), place(b); {
		case pa < pb:
			return -1
		case pa > pb:
			return 1
		}
		return 0
	})
	for i, s := range steps {
		places[i] = place(s)
	}
	words, _ = seqWords(steps, places, n)
	return words, true
}

func (asLang) Turned(p lang.Readied, code string, parts []string, on []float64) (string, []string, []float64) {
	scored := ScoredOf(p)
	if scored == nil {
		scored = &Scored{}
	}
	return Turned(scored, code, parts, on)
}
