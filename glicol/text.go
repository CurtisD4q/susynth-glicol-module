// Package glicol reads Glicol code as text: which chains it has and where
// each one is. It runs nothing; Glicol's own parser, in the engine, decides
// what is right.
package glicol

import (
	"regexp"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/score"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// A chain begins on a line that opens with its name and a colon:
// "bass: saw 55" or "~lfo: sin 2".
var chainStart = regexp.MustCompile(`^\s*(~?[a-z][a-z0-9_]*)\s*:`)

// Chain is one chain of the code.
type Chain struct {
	Name        string
	First, Last int // its lines, from 1
}

// Chains lists the chains in the order they are written. A chain runs to
// the line before the next one; blank lines and comments between two chains
// belong to neither.
func Chains(code string) []Chain { return slices.Clone(Parse(code).Chains) }

// chainsIn is Chains, for code of which nothing else will be asked.
func chainsIn(code string) []Chain {
	if s := parsedBefore(code); s != nil {
		return slices.Clone(s.Chains)
	}
	s := &Set{}
	s.Lines = linesOf(code)
	s.readChains()
	return s.Chains
}

func linesOf(code string) []string {
	lines := strings.Split(code, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, "\r")
	}
	return lines
}

func (s *Set) readChains() {
	for i, line := range s.Lines {
		if m := chainStart.FindStringSubmatch(stripComment(line)); m != nil {
			s.Chains = append(s.Chains, Chain{Name: m[1], First: i + 1, Last: i + 1})
			continue
		}
		if len(s.Chains) > 0 && strings.TrimSpace(stripComment(line)) != "" {
			s.Chains[len(s.Chains)-1].Last = i + 1
		}
	}
	for _, c := range s.Chains {
		if !strings.HasPrefix(c.Name, "~") {
			s.Heard = append(s.Heard, c.Name)
		}
	}
}

// Heard is the names of the chains that reach the output: those whose
// names do not begin with ~.
func Heard(code string) []string { return slices.Clone(Parse(code).Heard) }

// HeardSet is Heard as a set.
func HeardSet(code string) map[string]bool {
	out := map[string]bool{}
	for _, n := range Parse(code).Heard {
		out[n] = true
	}
	return out
}

// BlockRange is the chain the cursor's line is in: its first and last
// lines, from 1.
func BlockRange(code string, cursorLine int) (first, last int, ok bool) {
	c, ok := Parse(code).ChainAt(cursorLine)
	return c.First, c.Last, ok
}

func stripComment(line string) string {
	if i := strings.Index(line, "//"); i >= 0 {
		return line[:i]
	}
	return line
}

// Bar is how many beats (quarter notes) a bar of the set has.
func (s *Set) Bar() float64 { return score.BarBeats(s.Num, s.Den) }

// TimeOf is the time signature of code.
func TimeOf(code string) (num, den int) { s := Parse(code); return s.Num, s.Den }

// GlicolBPM is the tempo Glicol is given for code to play at bpm. Glicol
// knows bars of four beats alone, and times all it plays by them; in 3/4 it
// is given a tempo that makes its bar three beats long.
func GlicolBPM(code string, bpm float64) float64 { return bpm * 4 / Parse(code).Bar() }

func (s *Set) timeMistakes() []Mistake {
	var out []Mistake
	for _, m := range songmodel.TimeMistakes(s.saidOf(KindTime), inGlicol) {
		out = append(out, Mistake{m.Line, m.Text})
	}
	return out
}

// The tempos a set can ask for.
const minBPM, maxBPM = songmodel.MinBPM, songmodel.MaxBPM

// BPM is the tempo the code asks for in a "// bpm 140" comment, if it
// does.
func BPM(code string) (bpm float64, ok bool) {
	s := Parse(code)
	return s.Tempo, s.Tempo != 0
}

// tempo reads a tempo a set may ask for.
func tempo(w string) (float64, bool) { return songmodel.ReadBPM(w) }

// A sample's name in code: sp \kick.
var sampleName = regexp.MustCompile(`\\([A-Za-z0-9_-]+)`)

// SampleUse is one sample the code names, and the first line it is on.
type SampleUse struct {
	Name string
	Line int
}

// Samples lists the samples the code names, each once, in the order they
// first appear. Comments are passed over.
func Samples(code string) []SampleUse { return slices.Clone(Parse(code).Samples) }

func (s *Set) readSamples() {
	seen := map[string]bool{}
	for i, line := range s.Lines {
		body := stripComment(line)
		for _, m := range sampleName.FindAllStringSubmatch(body, -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				s.Samples = append(s.Samples, SampleUse{m[1], i + 1})
			}
		}
		if inputRef.MatchString(body) {
			s.Input = true
		}
	}
}

var inputRef = regexp.MustCompile(`~input\b`)

// UsesInput says whether code plays the audio input (~input), outside
// comments.
func UsesInput(code string) bool { return Parse(code).Input }
