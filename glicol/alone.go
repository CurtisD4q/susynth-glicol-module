package glicol

import (
	"slices"
	"strings"
)

// Uses are the chains the chain called name takes its sound or its
// numbers from, and those that they do, in the order of the code: ~lfo for
// a chain with "mul ~lfo", every ~t… for one with "mix ~t..". The chain
// itself is not among them.
func (s *Set) Uses(name string) []string {
	seen := map[string]bool{name: true}
	todo := []string{name}
	for len(todo) > 0 {
		c, ok := s.Chain(todo[0])
		todo = todo[1:]
		if !ok {
			continue
		}
		for _, line := range s.Lines[c.First-1 : c.Last] {
			line = stripComment(line)
			for _, at := range chainRefs(line, func(n string) bool { _, ok := s.Chain(n); return ok }) {
				ref := line[at[0]:at[1]]
				prefix, all := strings.CutSuffix(ref, "..")
				for _, o := range s.Chains {
					if !seen[o.Name] && (o.Name == ref || all && strings.HasPrefix(o.Name, prefix)) {
						seen[o.Name] = true
						todo = append(todo, o.Name)
					}
				}
			}
		}
	}
	var out []string
	for _, c := range s.Chains {
		if seen[c.Name] && c.Name != name {
			out = append(out, c.Name)
		}
	}
	return out
}

// Alone is the code that runs one chain of now alone: the chain called
// name and the chains it uses (with) are as now has them, and every other
// chain is as before has it, the code that is playing: one changed since
// plays on as it was, one that is new does not start, one taken out plays
// on. With before empty (nothing is playing) the chain and what it uses are
// all that plays. Comments are as now has them.
//
// Every line of now keeps its number in the code given, so what Glicol
// says of a line is said of the line the editor has: a chain as it was
// before is fitted into the lines it has now, and those taken out of now
// come after its last line.
//
// It is not ok when now has no such chain, or when the chains of now or
// before cannot be told apart by their lines (splittable).
func Alone(now, before, name string) (code string, with []string, ok bool) {
	set, was := Parse(now), Parse(before)
	if !set.has(name) || !splittable(now) || !splittable(before) {
		return "", nil, false
	}
	with = set.Uses(name)
	lines := slices.Clone(set.Lines)
	for _, c := range set.Chains {
		if c.Name == name || slices.Contains(with, c.Name) {
			continue
		}
		var old []string
		if o, had := was.Chain(c.Name); had {
			old = was.Lines[o.First-1 : o.Last]
		}
		if slices.Equal(old, lines[c.First-1:c.Last]) {
			continue
		}
		copy(lines[c.First-1:c.Last], fitLines(old, c.Last-c.First+1))
	}
	for _, o := range was.Chains {
		if !set.has(o.Name) {
			lines = append(lines, was.Lines[o.First-1:o.Last]...)
		}
	}
	return strings.Join(lines, "\n"), with, true
}

// fitLines gives a chain's lines as n lines: empty lines after them when
// they are fewer, and the last of them on one line when they are more.
func fitLines(chain []string, n int) []string {
	out := make([]string, n)
	if len(chain) <= n {
		copy(out, chain)
		return out
	}
	copy(out, chain[:n-1])
	var rest []string
	for _, l := range chain[n-1:] {
		if l = strings.TrimSpace(stripComment(l)); l != "" {
			rest = append(rest, l)
		}
	}
	out[n-1] = strings.Join(rest, " ")
	return out
}
