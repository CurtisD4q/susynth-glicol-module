package glicol

import (
	"regexp"
	"strings"
)

// Glicol's engine runs on one core. To play more chains at once than one
// core can, the program runs several engines side by side, each on a core
// of its own with some of the set's chains, and adds up what they play.
//
// Chains that use one another (a: sin 440 >> mul ~amp) must be in the same
// engine, so the set is cut along those lines: a group is the chains that
// reach one another by name. Nothing else passes between chains in Glicol,
// so each group sounds in its own engine as it does in one with the rest.

// SplitBudget is how much one engine is given before the next is used:
// about a sixth of a core on an ordinary computer (ChainCost says what a
// chain counts for). A set under it plays in one engine, as it always did.
var SplitBudget = 24

// chainRef is a chain named in another: ~amp, or ~t.. (every chain whose
// name begins ~t, as mix takes them).
var chainRef = regexp.MustCompile(`~[a-z][a-z0-9_]*(?:\.\.)?`)

// seqBefore is the part of a text before a word that a seq takes.
var seqBefore = regexp.MustCompile(`\bseq\b[^>\n]*$`)

// chainRefs are the places in text, a start and an end each, where a chain
// is named. In a seq a name is one letter, and what follows it is the rest
// of the step: ~n_60, and the ~n______ a swung step is given as, name ~n.
// is says whether a chain has a name.
func chainRefs(text string, is func(name string) bool) [][]int {
	refs := chainRef.FindAllStringIndex(text, -1)
	for _, r := range refs {
		if r[1]-r[0] > 2 && !strings.HasSuffix(text[r[0]:r[1]], "..") && !is(text[r[0]:r[1]]) && seqBefore.MatchString(text[:r[0]]) {
			r[1] = r[0] + 2
		}
	}
	return refs
}

// costly are the nodes that cost several times what others do.
var costly = regexp.MustCompile(`\b(plate|reverb)\b`)

// ChainCost is about how much work a chain's text is to play, where an
// ordinary chain (a seq, a synth, a filter) is 1.
func ChainCost(text string) int {
	if !strings.Contains(text, "plate") && !strings.Contains(text, "reverb") {
		return 1
	}
	return 1 + 4*len(costly.FindAllString(text, -1))
}

// splittable reports whether the code's chains can be told apart by their
// lines: not when two share a line (a;b), and not when code between
// backticks (meta, psynth) runs over lines, where a line may only look like
// a chain's first.
func splittable(code string) bool {
	ticks := 0
	for _, line := range strings.Split(code, "\n") {
		l := stripComment(line)
		if strings.Contains(l, ";") {
			return false
		}
		ticks += strings.Count(l, "`")
		if ticks%2 != 0 {
			return false
		}
	}
	return true
}

// Split shares the code's chains among n engines. parts[i] is the code
// engine i plays, "" for none: the whole code with the lines of the other
// engines' chains left empty, so every line keeps its number and the
// comments that say how to play the set (// glicol: fixed) reach each.
//
// home is where chains were put by the Split before, while the set plays
// (nil when it starts): a chain stays in its engine, so it plays on
// unbroken, and only what is new is placed: in the first engine with room
// under SplitBudget, or the least laden when none has. Groups that an edit
// joins go to the engine that held the most of them. homes is home for the
// next Split.
//
// Code that cannot be cut safely goes whole to the first engine.
func Split(code string, n int, home map[string]int) (parts []string, homes map[string]int) {
	parts, homes = make([]string, max(n, 1)), map[string]int{}
	chains := chainsIn(code)
	whole := func() ([]string, map[string]int) {
		parts[0] = code
		for _, c := range chains {
			homes[c.Name] = 0
		}
		return parts, homes
	}
	if n <= 1 || len(chains) == 0 || !splittable(code) {
		return whole()
	}
	lines := strings.Split(code, "\n")
	// each chain's text, without comments
	text := make([]string, len(chains))
	for i, c := range chains {
		var b strings.Builder
		for _, l := range lines[c.First-1 : c.Last] {
			b.WriteString(stripComment(l))
			b.WriteByte('\n')
		}
		text[i] = b.String()
	}
	// the groups: chains joined by the names they use
	group := make([]int, len(chains))
	for i := range group {
		group[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if group[i] != i {
			group[i] = find(group[i])
		}
		return group[i]
	}
	join := func(a, b int) { group[find(a)] = find(b) }
	usesInput := make([]bool, len(chains))
	named := map[string]bool{}
	for _, c := range chains {
		named[c.Name] = true
	}
	is := func(name string) bool { return named[name] }
	first := map[string]int{}
	meant := map[string]int{} // one of the chains each name in the text stands for, -1 for none
	for i := range chains {
		for _, at := range chainRefs(text[i], is) {
			ref := text[i][at[0]:at[1]]
			if ref == "~input" {
				usesInput[i] = true
			}
			prefix, all := strings.CutSuffix(ref, "..")
			if j, had := meant[ref]; had { // those it names are joined already
				if j >= 0 {
					join(i, j)
				}
				continue
			}
			meant[ref] = -1
			if !all && !named[ref] {
				continue
			}
			for j, d := range chains {
				if d.Name == ref || all && strings.HasPrefix(d.Name, prefix) {
					join(i, j)
					meant[ref] = j
				}
			}
		}
		if j, twice := first[chains[i].Name]; twice { // one name written twice is one chain
			join(i, j)
		} else {
			first[chains[i].Name] = i
		}
	}
	type set struct {
		chains []int
		cost   int
		pinned bool // plays the audio input, which the first engine is given
	}
	sets := map[int]*set{}
	var order []int // by each group's first chain
	for i := range chains {
		g := find(i)
		if sets[g] == nil {
			sets[g] = &set{}
			order = append(order, g)
		}
		s := sets[g]
		s.chains, s.cost, s.pinned = append(s.chains, i), s.cost+ChainCost(text[i]), s.pinned || usesInput[i]
	}
	load := make([]int, n)
	where := map[int]int{}
	// what plays stays where it is
	for _, g := range order {
		s := sets[g]
		held := make([]int, n)
		was := false
		for _, i := range s.chains {
			if e, ok := home[chains[i].Name]; ok && e >= 0 && e < n {
				held[e] += ChainCost(text[i])
				was = true
			}
		}
		switch {
		case s.pinned:
			where[g] = 0
		case was:
			best := 0
			for e := range held {
				if held[e] > held[best] {
					best = e
				}
			}
			where[g] = best
		default:
			continue
		}
		load[where[g]] += s.cost
	}
	// what is new: the first engine with room, or the least laden
	for _, g := range order {
		if _, placed := where[g]; placed {
			continue
		}
		s := sets[g]
		e := n // none yet
		for c := range load {
			if load[c]+s.cost <= SplitBudget {
				e = c
				break
			}
		}
		if e == n {
			e = 0
			for c := range load {
				if load[c] < load[e] {
					e = c
				}
			}
		}
		where[g] = e
		load[e] += s.cost
	}
	engine := make([]int, len(chains))
	used := make([]bool, n)
	for i, c := range chains {
		engine[i] = where[find(i)]
		homes[c.Name] = engine[i]
		used[engine[i]] = true
	}
	for e := range parts {
		if !used[e] {
			continue
		}
		out := append([]string(nil), lines...)
		for i, c := range chains {
			if engine[i] != e {
				for l := c.First - 1; l < c.Last; l++ {
					// a comment keeps its line: it may say how to play the set
					if code, comment, has := strings.Cut(out[l], "//"); has && strings.TrimSpace(code) == "" {
						out[l] = "//" + comment
					} else {
						out[l] = ""
					}
				}
			}
		}
		parts[e] = strings.Join(out, "\n")
	}
	return parts, homes
}
