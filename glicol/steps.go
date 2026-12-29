package glicol

import (
	"github.com/CurtisD4q/susynth/kit/lang"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Span is a stretch of one line of the code, Step one note a seq plays in
// its bar, and Steps what lights up when a heard chain's notes play (the
// interface has them: a sequencer lights any language's notes by them).
type (
	Span  = lang.Span
	Step  = lang.Step
	Steps = lang.Steps
)

// steps reads, for each heard chain of the set, the seq that plays its
// notes: one in the chain itself, or else the one ~chain with a seq that it
// takes its sound from. A seq's steps are timed as Glicol times them: the
// bar is shared out among its words, and a word of several notes (_60,
// 60_62) among those.
//
// The steps are where the set's swing and humanise have them played, and
// each has the level and the length the set's vel and len comments give
// it. The code is played at bpm: humanised notes are off by milliseconds,
// which are more of a bar the faster it goes.
func (s *Set) steps(bpm float64) map[string]Steps {
	lines := s.Lines
	placed := map[[2]int][]Step{} // each seq's steps as they are played, by its line and place
	for _, q := range s.seqs() {
		steps := q.steps
		if _, at, moved := s.played(q, bpm); moved && len(at) == len(steps) {
			steps = slices.Clone(steps) // those the set keeps are where they are written
			for i := range steps {
				steps[i].At = at[i]
			}
		}
		placed[[2]int{q.line, q.from}] = steps
	}
	type body struct {
		seq   []Step
		seqs  int
		speed float64
		refs  []string
		name  Span
	}
	bodies := map[string]*body{}
	var words []word
	var order []string
	for _, c := range s.Chains {
		b := &body{speed: 1}
		bodies[c.Name] = b
		order = append(order, c.Name)
		for ln := c.First; ln <= c.Last; ln++ {
			line := stripComment(lines[ln-1])
			start := 0
			if ln == c.First {
				i := strings.Index(line, ":")
				nameAt := strings.Index(line, c.Name)
				b.name = Span{Line: ln, From: runeCol(line, nameAt), To: runeCol(line, nameAt+len(c.Name)), Text: c.Name}
				start = i + 1
			}
			for _, node := range splitNodes(line, start) {
				words = appendFields(words[:0], line, node.from, node.to)
				if len(words) == 0 {
					continue
				}
				switch words[0].text {
				case "seq":
					b.seqs++
					b.seq = nil
					if len(words) > 1 {
						b.seq = placed[[2]int{ln, words[1].from}]
					}
				case "speed":
					if len(words) > 1 {
						if v, err := Number(words[1].text); err == nil && v > 0 {
							b.speed = v
						}
					}
				}
				for _, w := range words {
					if strings.HasPrefix(w.text, "~") && len(w.text) > 1 {
						b.refs = append(b.refs, w.text)
					}
				}
			}
		}
	}
	out := map[string]Steps{}
	for _, name := range order {
		if strings.HasPrefix(name, "~") {
			continue
		}
		b := bodies[name]
		st := Steps{Name: b.name, Speed: b.speed}
		switch {
		case b.seqs == 1:
			st.Steps = b.seq
		case b.seqs == 0:
			// the notes come from a ~chain with a seq: if just one is reached
			var found *body
			n := 0
			seen := map[string]bool{}
			var walk func(refs []string)
			walk = func(refs []string) {
				for _, r := range refs {
					rb := bodies[r]
					if rb == nil || seen[r] {
						continue
					}
					seen[r] = true
					if rb.seqs > 0 {
						n += rb.seqs
						found = rb
						continue
					}
					walk(rb.refs)
				}
			}
			walk(b.refs)
			if n == 1 {
				st.Steps, st.Speed = found.seq, found.speed
			}
		}
		// what the set says of each of the chain's notes, in turn
		vel, length, g := s.Vels[name], s.Lens[name], s.GrooveOf(name)
		if len(st.Steps) > 0 && (len(vel) > 0 || len(length) > 0 || g.HumanLevel > 0) {
			st.Steps = slices.Clone(st.Steps) // another chain may play the same seq
			for i := range st.Steps {
				p := &st.Steps[i]
				if len(vel) > 0 {
					p.Level = vel[i%len(vel)]
				}
				if g.HumanLevel > 0 {
					if p.Level == 0 {
						p.Level = 1
					}
					p.Level *= 1 - g.HumanLevel/100*chance(name, i, "level")
				}
				if len(length) > 0 {
					p.Beats = length[i%len(length)]
				}
			}
		}
		out[name] = st
	}
	return out
}

type word struct {
	text     string
	from, to int // bytes
}

type nodeRange struct{ from, to int }

// splitNodes cuts line, from byte start on, at each >>.
func splitNodes(line string, start int) []nodeRange {
	var out []nodeRange
	from := start
	for {
		i := strings.Index(line[from:], ">>")
		if i < 0 {
			out = append(out, nodeRange{from, len(line)})
			return out
		}
		out = append(out, nodeRange{from, from + i})
		from += i + 2
	}
}

func fieldsAt(line string, from, to int) []word { return appendFields(nil, line, from, to) }

// appendFields is fieldsAt, put after out: what goes through a set's nodes
// one after another uses one list for them all.
func appendFields(out []word, line string, from, to int) []word {
	i := from
	for i < to {
		for i < to && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		j := i
		for j < to && line[j] != ' ' && line[j] != '\t' {
			j++
		}
		if j > i {
			out = append(out, word{line[i:j], i, j})
		}
		i = j
	}
	return out
}

// seqSteps times the words of a seq as Glicol does.
func seqSteps(line string, ln int, words []word) []Step {
	out := make([]Step, 0, len(words))
	n := float64(len(words))
	// how many characters are before a byte of the line, counted on from
	// the last one asked for: the words come in order
	atByte, atRune := 0, 0
	col := func(byteAt int) int {
		if byteAt < atByte {
			atByte, atRune = 0, 0
		}
		atRune += utf8.RuneCountInString(line[atByte:byteAt])
		atByte = byteAt
		return atRune
	}
	var parts []word
	for i, w := range words {
		if w.text == "_" {
			continue
		}
		parts = appendCompound(parts[:0], w.text)
		for j, p := range parts {
			if p.text == "_" {
				continue
			}
			note := 0
			if !strings.HasPrefix(p.text, "~") {
				v, err := strconv.Atoi(p.text)
				if err != nil {
					continue
				}
				note = v
			}
			at := (float64(j)/float64(len(parts)) + float64(i)) / n
			from := w.from + p.from
			out = append(out, Step{At: at, Note: note, Span: Span{
				Line: ln, From: col(from), To: col(from + len(p.text)), Text: p.text,
			}})
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// splitCompound cuts a seq word into its notes: "_60" is _ and 60, "~a~b"
// is ~a and ~b, "60_62" is 60, _ and 62.
func splitCompound(s string) []word { return appendCompound(nil, s) }

func appendCompound(out []word, s string) []word {
	i := 0
	for i < len(s) {
		switch {
		case s[i] == '_':
			out = append(out, word{"_", i, i + 1})
			i++
		case s[i] == '~':
			j := i + 1
			if j < len(s) && s[j] >= 'a' && s[j] <= 'z' {
				j++ // a seq names a chain of one letter
			}
			out = append(out, word{s[i:j], i, j})
			i = j
		default:
			j := i
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			if j == i {
				j = i + 1
			}
			out = append(out, word{s[i:j], i, j})
			i = j
		}
	}
	return out
}

func runeCol(line string, byteAt int) int {
	if byteAt < 0 {
		return 0
	}
	if byteAt > len(line) {
		byteAt = len(line)
	}
	return utf8.RuneCountInString(line[:byteAt])
}
