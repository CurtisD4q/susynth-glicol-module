package glicol

import (
	"fmt"
	"github.com/CurtisD4q/susynth/kit/songmodel"
	"slices"
	"strconv"
	"strings"

	"github.com/CurtisD4q/susynth/kit/score"
)

// A chain's grid is its seq as steps to edit (kit/songmodel has the
// grid and the changes to it; reading a seq into one is Glicol's).

// GridCell is one step.
type GridCell = songmodel.GridCell

// Grid is a chain's steps.
type Grid = songmodel.Grid

// Grid is the steps of the chain called name.
func (s *Set) Grid(name string) Grid {
	g := Grid{Part: name, Speed: 1}
	c, ok := s.Chain(name)
	if !ok {
		g.Why = "it is not in the code"
		return g
	}
	_, g.Drum, _ = s.chainNotes(c)
	var own []seqNode
	for _, q := range s.seqs() {
		if q.chain == name {
			own = append(own, q)
		}
	}
	switch {
	case len(own) == 0:
		g.Why = "it has no seq of its own: its notes come from another chain, or it has none"
		return g
	case len(own) > 1:
		g.Why = "it has more than one seq: change them in the code"
		return g
	}
	q := own[0]
	g.Speed = q.speed
	line := stripComment(s.Lines[q.line-1])
	played := s.steps(0)[name].Steps
	n := 0
	for _, w := range fieldsAt(line, q.from, q.to) {
		cell := GridCell{Text: w.text, Index: -1, Line: q.line, From: runeCol(line, w.from), To: runeCol(line, w.to)}
		parts := splitCompound(w.text)
		notes := 0
		for _, p := range parts {
			if p.text != "_" {
				notes++
			}
		}
		v, err := strconv.Atoi(w.text)
		switch {
		case w.text == "_":
		case err == nil && len(parts) == 1:
			cell.Note, cell.Index = v, n
			if n < len(played) && len(played) > 0 {
				cell.Level, cell.Beats = played[n].Level, played[n].Beats
			}
		default:
			cell.Locked = true
		}
		n += notes
		g.Cells = append(g.Cells, cell)
	}
	for _, r := range s.Score.Rules { // the notes Alt+G has slide, or all of them
		if r.Kind != score.KindSlide || r.Err != "" || len(r.Sections) > 0 || r.ToBar > 0 || !slices.Contains(r.Names, name) {
			continue
		}
		for i := range g.Cells {
			if k := g.Cells[i].Index; k >= 0 && (len(r.Notes) == 0 || slices.Contains(r.Notes, k+1)) {
				g.Cells[i].Slides = true
			}
		}
	}
	if n != len(played) { // its notes are not these alone: nothing is said of each
		for i := range g.Cells {
			g.Cells[i].Level, g.Cells[i].Beats = 0, 0
		}
	}
	if !s.standsAside(name, s.about(name)) {
		for _, r := range s.about(name) {
			switch r.Kind {
			case score.KindIn, score.KindFollow, score.KindArp, score.KindDrummer:
				g.Why = fmt.Sprintf("line %d (// %s) says what it plays: its seq is not what is heard", r.Line, r.Text)
			}
		}
	}
	return g
}

// GridDoubled is the grid with twice the steps, each note where it was: a
// rest after every step, and a word of several notes made two.
func GridDoubled(g Grid) []string {
	var out []string
	for _, c := range g.Cells {
		var long []string // its parts, a rest after each
		parts := splitCompound(c.Text)
		for _, p := range parts {
			long = append(long, p.text, "_")
		}
		out = append(out, strings.Join(long[:len(parts)], ""), strings.Join(long[len(parts):], ""))
	}
	return out
}

// GridHalved is the grid with half the steps, each note where it was: Doubled
// undone. false where two steps cannot be one: a note would go, or two
// would stand side by side in a word, which Glicol plays as one.
func GridHalved(g Grid) ([]string, bool) {
	if len(g.Cells) < 2 || len(g.Cells)%2 != 0 {
		return nil, false
	}
	rest := func(ps []word) bool {
		return !slices.ContainsFunc(ps, func(p word) bool { return p.text != "_" })
	}
	var out []string
	for i := 0; i < len(g.Cells); i += 2 {
		a, b := splitCompound(g.Cells[i].Text), splitCompound(g.Cells[i+1].Text)
		if len(b) == 1 && rest(b) {
			b = slices.Repeat(b, len(a)) // as long as the first, in parts of its length
		}
		if len(a) == 1 && rest(a) {
			a = slices.Repeat(a, len(b))
		}
		if len(a) != len(b) {
			return nil, false
		}
		both := append(slices.Clone(a), b...)
		for len(both)%2 == 0 { // the fewest parts that say it
			var odd, even []word
			for k, p := range both {
				if k%2 == 0 {
					even = append(even, p)
				} else {
					odd = append(odd, p)
				}
			}
			if !rest(odd) {
				break
			}
			both = even
		}
		text := ""
		for k, p := range both {
			if k > 0 && p.text != "_" && both[k-1].text != "_" {
				return nil, false
			}
			text += p.text
		}
		out = append(out, text)
	}
	return out, true
}

// GridNotesBefore is how many of the chain's notes come before cell i, and
// how many it has in all.
func GridNotesBefore(g Grid, i int) (before, all int) {
	for j, c := range g.Cells {
		n := 0
		for _, p := range splitCompound(c.Text) {
			if p.text != "_" {
				n++
			}
		}
		if j < i {
			before += n
		}
		all += n
	}
	return before, all
}
