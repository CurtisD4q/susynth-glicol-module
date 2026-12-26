package glicol

import (
	"fmt"
	"strconv"
	"strings"
)

// Written is a note as the code writes it: a number of a seq or a choose.
type Written struct {
	Span  Span
	Note  int
	Chain string
}

// chainNotes are the notes a chain writes, and what plays them: drum is
// one of Glicol's drums (bd, sn, hh), whose pitch a note does not set, and
// sample is sp.
func (s *Set) chainNotes(c Chain) (notes []Written, drum, sample bool) {
	var words []word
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
			case "bd", "sn", "hh":
				drum = true
			case "sp":
				sample = true
			case "seq":
				for _, st := range seqSteps(line, ln, words[1:]) {
					if !strings.HasPrefix(st.Span.Text, "~") {
						notes = append(notes, Written{st.Span, st.Note, c.Name})
					}
				}
			case "choose":
				for _, w := range words[1:] {
					if v, err := strconv.Atoi(w.text); err == nil && v >= 0 {
						notes = append(notes, Written{Span{Line: ln, From: runeCol(line, w.from), To: runeCol(line, w.to), Text: w.text}, v, c.Name})
					}
				}
			}
		}
	}
	return notes, drum, sample
}

// InSeq reports whether column col (in runes, from 0) of line is among the
// notes of a seq: where notes typed are notes played.
func (s *Set) InSeq(line, col int) bool {
	c, ok := s.ChainAt(line)
	if !ok {
		return false
	}
	text := stripComment(s.Lines[line-1])
	start := 0
	if line == c.First {
		start = strings.Index(text, ":") + 1
	}
	for _, node := range splitNodes(text, start) {
		words := fieldsAt(text, node.from, node.to)
		if len(words) > 0 && words[0].text == "seq" && col >= runeCol(text, words[0].to)+1 && col <= runeCol(text, node.to) {
			return true
		}
	}
	return false
}

// Transpose moves the notes written in lines first to last up by semitones
// (down, below 0): every number of a seq or a choose in the chains that
// have lines there. It gives the change and how many notes it moves.
//
// Glicol's drums (bd, sn, hh) are left as they are, as their notes do not
// set their pitch. A chain that plays a sample (sp) is moved only when it
// is the one chain asked for: among others, it is taken for a drum.
func (s *Set) Transpose(first, last, semitones int) (*Rewrite, int, error) {
	var in []Chain
	for _, c := range s.Chains {
		if c.Last >= first && c.First <= last {
			in = append(in, c)
		}
	}
	if len(in) == 0 {
		return nil, 0, fmt.Errorf("no chain here to transpose: put the cursor in one, or select some")
	}
	r := s.Rewrite()
	n, drums := 0, 0
	for _, c := range in {
		notes, drum, sample := s.chainNotes(c)
		if drum || sample && len(in) > 1 {
			drums++
			continue
		}
		for _, w := range notes {
			to := w.Note + semitones
			if to < 0 || to > 127 {
				return nil, 0, fmt.Errorf("%s: %d cannot go to %d: a note is from 0 to 127", c.Name, w.Note, to)
			}
			r.SetSpan(w.Span.Line, w.Span.From, w.Span.To, strconv.Itoa(to))
			n++
		}
	}
	switch {
	case n == 0 && drums == len(in) && len(in) == 1:
		return nil, 0, fmt.Errorf("%s plays a drum, whose pitch its notes do not set", in[0].Name)
	case n == 0 && drums > 0:
		return nil, 0, fmt.Errorf("only drums and samples here: their notes are left as they are (a sample's chain alone is transposed)")
	case n == 0:
		return nil, 0, fmt.Errorf("no notes here to transpose: the numbers of a seq or a choose are")
	}
	return r, n, nil
}

// FreeName is base, or base with a letter after it (leadb, leadc…), such
// that no chain of the set, heard or not, has that name or begins with it
// and a v: the chains ~NAMEv1, ~NAMEv2… are then free too.
func (s *Set) FreeName(base string) string {
	free := func(name string) bool {
		for _, c := range s.Chains {
			n := strings.TrimPrefix(c.Name, "~")
			if n == name || strings.HasPrefix(n, name+"v") {
				return false
			}
		}
		return true
	}
	if free(base) {
		return base
	}
	for l := 'b'; l <= 'z'; l++ {
		if n := base + string(l); free(n) {
			return n
		}
	}
	for i := 2; ; i++ {
		if n := base + "z" + strconv.Itoa(i); free(n) {
			return n
		}
	}
}

// ChordsCode is Glicol code that plays chords, a bar each, one after
// another and round again: Glicol's seq plays one note at a time, so each
// voice of the chords is a ~chain of its own and a chain called name (see
// FreeName) mixes them. label is said in a comment above. A chord with
// fewer notes than the fullest has its lowest notes again an octave up.
func ChordsCode(name, label string, chords [][]int) string {
	voices := 0
	for _, c := range chords {
		voices = max(voices, len(c))
	}
	if voices == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n", label)
	speed := ""
	if len(chords) > 1 {
		speed = "speed " + strconv.FormatFloat(1/float64(len(chords)), 'f', 4, 64) + " >> "
	}
	var mix []string
	for v := 0; v < voices; v++ {
		var notes []string
		for _, c := range chords {
			n := 0
			if len(c) > 0 {
				n = c[v%len(c)] + 12*(v/len(c))
			}
			notes = append(notes, strconv.Itoa(min(n, 127)))
		}
		voice := fmt.Sprintf("~%sv%d", name, v+1)
		mix = append(mix, voice)
		fmt.Fprintf(&b, "%s: %sseq %s >> sawsynth 0.02 1.2\n", voice, speed, strings.Join(notes, " "))
	}
	fmt.Fprintf(&b, "%s: mix %s >> lpf 1800.0 1.0 >> mul %s", name, strings.Join(mix, " "), strconv.FormatFloat(0.5/float64(voices+1), 'f', 2, 64))
	return b.String()
}

// ChordsFor is ChordsCode for an instrument (plays: "sfz piano", "Kars"
// preset ...): each voice is a chain that is heard, since an instrument
// plays the chains that name it, and one comment gives them all to it.
// hits is the rhythm of a bar, x where the chord is struck and _ where
// not ("x _ _ x _ _ x _"; "" is once a bar). One line names every voice,
// so each voice of a plug-in gets its own copy of it (Kars, Kars#2, ...).
func ChordsFor(name, label, plays, hits string, chords [][]int) string {
	voices := 0
	for _, c := range chords {
		voices = max(voices, len(c))
	}
	if voices == 0 {
		return ""
	}
	steps := strings.Fields(hits)
	if len(steps) == 0 {
		steps = []string{"x"}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n", label)
	speed := ""
	if len(chords) > 1 {
		speed = "speed " + strconv.FormatFloat(1/float64(len(chords)), 'f', 4, 64) + " >> "
	}
	var names []string
	var lines []string
	for v := 0; v < voices; v++ {
		var notes []string
		for _, c := range chords {
			n := 0
			if len(c) > 0 {
				n = c[v%len(c)] + 12*(v/len(c))
			}
			for _, st := range steps {
				if st == "x" {
					notes = append(notes, strconv.Itoa(min(n, 127)))
				} else {
					notes = append(notes, "_")
				}
			}
		}
		voice := name + strconv.Itoa(v+1)
		names = append(names, voice)
		lines = append(lines, fmt.Sprintf("%s: %sseq %s >> sawsynth 0.02 1.2 >> mul %s", voice, speed, strings.Join(notes, " "), strconv.FormatFloat(0.5/float64(voices+1), 'f', 2, 64)))
	}
	if plays != "" {
		fmt.Fprintf(&b, "// %s plays %s\n", strings.Join(names, " "), plays)
	}
	b.WriteString(strings.Join(lines, "\n"))
	return b.String()
}

// ScaleCode is Glicol code that plays notes one after another in a bar,
// in a chain called name, with label in a comment above.
func ScaleCode(name, label string, notes []int) string {
	return fmt.Sprintf("// %s\n%s: seq %s >> sawsynth 0.01 0.2 >> mul 0.2", label, name, joinNotes(notes))
}

// joinNotes writes notes as a seq has them.
func joinNotes(notes []int) string {
	w := make([]string, len(notes))
	for i, n := range notes {
		w[i] = strconv.Itoa(n)
	}
	return strings.Join(w, " ")
}

// TypeNotes puts notes among a seq's, at column col (in runes) of line,
// with a space either side where there is none. It reports false where
// that is not among a seq's notes (InSeq).
func (r *Rewrite) TypeNotes(line, col int, notes []int) bool {
	if !r.set.InSeq(line, col) {
		return false
	}
	text := []rune(r.set.Lines[line-1])
	col = min(col, len(text))
	w := joinNotes(notes)
	if col > 0 && text[col-1] != ' ' {
		w = " " + w
	}
	if col < len(text) && text[col] != ' ' {
		w += " "
	}
	return r.SetSpan(line, col, col, w)
}
