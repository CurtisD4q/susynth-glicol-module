package glicol

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// A part that plays one bar over and over can play another on every Nth
// bar, so a song's loops do not all go round together:
//
//	// bass every 4: 36 _ 48 _ 46 _ 43 _
//	bass: seq 33 _ 45 _ 33 _ 45 _ >> sawsynth 0.01 0.2 >> mul 0.3
//
// Vary writes that as plain Glicol: a seq of N bars, at speed 1/N, whose
// last bar is the line's and the others the chain's own. What plays is
// then what the code says, in the editor and on glicol.org alike. Vary can
// be run again: a chain it has written keeps its first bar as its own.

var everyLine = regexp.MustCompile(`^\s*//\s*(~?[a-z][a-z0-9_]*)\s+every\s+(\d+)(?:\s+bars?)?\s*:\s*(\S.*?)\s*$`)

// varySeq is a chain's seq, with the speed before it if it has one.
var varySeq = regexp.MustCompile(`(?:speed\s+([0-9]*\.?[0-9]+(?:[eE][-+]?[0-9]+)?)\s*>>\s*)?seq\s+([^>]*?)\s*(?:>>|$)`)

// Every is one such line.
type Every struct {
	Chain string
	Bars  int
	Steps []string
	Line  int
}

// Everys are the code's every lines, in the order of their lines.
func Everys(code string) []Every {
	var out []Every
	for i, l := range strings.Split(code, "\n") {
		if m := everyLine.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[2])
			out = append(out, Every{Chain: m[1], Bars: n, Steps: strings.Fields(m[3]), Line: i + 1})
		}
	}
	return out
}

// Vary is code with each chain that an every line names written as that
// line says, and what could not be (a Mistake at the every line).
func Vary(code string) (string, []Mistake) {
	lines := strings.Split(code, "\n")
	s := Parse(code)
	var bad []Mistake
	done := map[string]int{}
	for _, ev := range Everys(code) {
		if l, twice := done[ev.Chain]; twice {
			bad = append(bad, Mistake{ev.Line, fmt.Sprintf("%s has an every line already (line %d); a chain has one", ev.Chain, l)})
			continue
		}
		done[ev.Chain] = ev.Line
		if ev.Bars < 2 || ev.Bars > 16 {
			bad = append(bad, Mistake{ev.Line, "every takes 2 to 16 bars"})
			continue
		}
		var ch *Chain
		for i := range s.Chains {
			if s.Chains[i].Name == ev.Chain {
				ch = &s.Chains[i]
			}
		}
		if ch == nil {
			bad = append(bad, Mistake{ev.Line, "no chain called " + ev.Chain})
			continue
		}
		if ch.First != ch.Last {
			bad = append(bad, Mistake{ev.Line, ev.Chain + " is written over several lines; every works on a chain of one line"})
			continue
		}
		line := lines[ch.First-1]
		at := strings.Index(line, ":") + 1
		loc := varySeq.FindStringSubmatchIndex(line[at:])
		if loc == nil {
			bad = append(bad, Mistake{ev.Line, ev.Chain + " has no seq to vary"})
			continue
		}
		steps := strings.Fields(line[at+loc[4] : at+loc[5]])
		speed := 1.0
		if loc[2] >= 0 {
			speed, _ = strconv.ParseFloat(line[at+loc[2]:at+loc[3]], 64)
		}
		var bar []string
		switch {
		case speed == 1:
			bar = steps
		case math.Abs(speed*float64(ev.Bars)-1) < 1e-6 && len(steps)%ev.Bars == 0:
			bar = steps[:len(steps)/ev.Bars] // written by Vary before: its first bar is the chain's own
		default:
			bad = append(bad, Mistake{ev.Line, fmt.Sprintf("every is for a seq of one bar, and %s's has several (speed %g)", ev.Chain, speed)})
			continue
		}
		if len(ev.Steps) != len(bar) {
			bad = append(bad, Mistake{ev.Line, fmt.Sprintf("every: the bar has %d steps and %s's seq %d: write as many", len(ev.Steps), ev.Chain, len(bar))})
			continue
		}
		var all []string
		for i := 1; i < ev.Bars; i++ {
			all = append(all, bar...)
		}
		all = append(all, ev.Steps...)
		node := "speed " + strconv.FormatFloat(1/float64(ev.Bars), 'g', -1, 64) + " >> seq " + strings.Join(all, " ")
		end := at + loc[1]
		tail := line[end:]
		if strings.HasSuffix(line[at+loc[0]:end], ">>") {
			node += " >>"
		}
		if tail != "" && !strings.HasPrefix(tail, " ") && strings.HasSuffix(node, ">>") {
			node += " "
		}
		lines[ch.First-1] = line[:at+loc[0]] + node + tail
	}
	return strings.Join(lines, "\n"), bad
}

// varyHints say the every lines whose chain does not play as they say
// yet: it is written so by susynth vary -w.
func (s *Set) varyHints() []Mistake {
	evs := Everys(strings.Join(s.Lines, "\n"))
	if len(evs) == 0 {
		return nil
	}
	code := strings.Join(s.Lines, "\n")
	varied, bad := Vary(code)
	out := append([]Mistake(nil), bad...)
	if varied != code {
		was, now := strings.Split(code, "\n"), strings.Split(varied, "\n")
		for _, ev := range evs {
			for _, c := range s.Chains {
				if c.Name == ev.Chain && c.First == c.Last && was[c.First-1] != now[c.First-1] {
					out = append(out, Mistake{ev.Line, fmt.Sprintf("%s does not play this bar yet: susynth vary -w writes it into the chain", ev.Chain)})
				}
			}
		}
	}
	return out
}
