package glicol

import (
	"strings"
	"unicode/utf8"

	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// Rewrite is a change to a set's text, made of changes to its lines. Every
// command that writes into a set (a plug-in's comment, the live moves, a
// number nudged, an example added) makes one, so all of them agree on
// where things go, and the editor takes each as one edit to undo.
//
// Lines are numbered from 1, as the set had them before the change,
// whatever else the Rewrite does: a line put above line 3 does not make
// line 3 line 4 to the next call. kit/songmodel has the lines'
// changes; what is here knows Glicol's chains and seqs.
type Rewrite struct {
	*songmodel.Rewrite
	set *Set
}

// Rewrite begins a change to the set. The Set itself is not changed:
// Text is the code after it.
func (s *Set) Rewrite() *Rewrite { return &Rewrite{s.Set.Rewrite(), s} }

// rewritten is a change the song model made to the set, as the set's own.
func (s *Set) rewritten(r *songmodel.Rewrite, err error) (*Rewrite, error) {
	if err != nil {
		return nil, err
	}
	return &Rewrite{r, s}, nil
}

// Set is the set as it was before the change.
func (r *Rewrite) Set() *Set { return r.set }

// AboveChain puts a comment about the chain called name above its first
// line, under the comments already there. It reports whether the set has
// the chain.
func (r *Rewrite) AboveChain(name, line string) bool { return r.AbovePart(name, line) }

// setSpans puts the text of each of spans in its place, as SetSpan does one:
// in the order they are written, and none over another. A line's are put
// all at once, as a long seq has many.
func (r *Rewrite) setSpans(spans []Span) {
	for len(spans) > 0 {
		n := 1
		for n < len(spans) && spans[n].Line == spans[0].Line {
			n++
		}
		line, at := r.set.Lines[spans[0].Line-1], 0
		var b strings.Builder
		rune := 0 // at is this many characters in
		to := func(col int) int {
			i := at
			for ; rune < col && i < len(line); rune++ {
				_, size := utf8.DecodeRuneInString(line[i:])
				i += size
			}
			return i
		}
		for _, sp := range spans[:n] {
			from := to(sp.From)
			b.WriteString(line[at:from])
			b.WriteString(sp.Text)
			at = from
			at = to(sp.To)
		}
		b.WriteString(line[at:])
		r.SetLine(spans[0].Line, b.String())
		spans = spans[n:]
	}
}

// after puts lines under line n of the set.
func (r *Rewrite) after(n int, lines ...string) { r.After(n, lines...) }

// ChainComments are the lines of the whole-line comments directly above
// the chain called name: where what is said about a chain is written.
func (s *Set) ChainComments(name string) []int {
	c, ok := s.Chain(name)
	if !ok {
		return nil
	}
	top := c.First
	for top > 1 && strings.HasPrefix(strings.TrimSpace(s.Lines[top-2]), "//") {
		top--
	}
	var out []int
	for n := top; n < c.First; n++ {
		out = append(out, n)
	}
	return out
}

// NoteAt is the note of a heard chain written at column col (in runes,
// from 0) of line: the chains that play it, and which of each chain's
// notes it is, from 0. A seq in a ~chain may be played by several.
func (s *Set) NoteAt(line, col int) (chains []string, index int, note Step, ok bool) {
	steps := s.steps(0)
	for _, name := range s.Heard {
		for i, st := range steps[name].Steps {
			if st.Span.Line == line && col >= st.Span.From && col <= st.Span.To {
				chains, index, note, ok = append(chains, name), i, st, true
			}
		}
	}
	return chains, index, note, ok
}

// NoteCount is how many notes the heard chain called name plays in one
// time round its seq.
func (s *Set) NoteCount(name string) int { return len(s.steps(0)[name].Steps) }
