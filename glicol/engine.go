package glicol

import (
	"regexp"
	"slices"
	"strings"
)

// A set says how Glicol's engine should play it in a comment:
//
//	// glicol: fixed
//	// glicol: 0.13.5
//
// "fixed" has hpf and lpf filter as Glicol's fix of December 2026 has them.
// Without it they filter as every release up to 0.13.5 does (hpf lets the
// bass through, and louder), which is how code written before then was
// heard. It also has sawsynth, squsynth and trisynth in tune: as released
// they play 147 cents sharp at 48 kHz.
//
// A number is the Glicol release that plays the set (Versions): each is
// that release's own engine, so the set sounds as it does there. Without
// one it is DefaultVersion, the release glicol.org runs.
//
// One line may say both: // glicol: 0.13.4 fixed
var engineLine = regexp.MustCompile(`^glicol:[ \t]*(.*?)[ \t]*$`)

// engineFields are what follows glicol: in a comment that is an engine
// line; nil for any other.
func engineFields(text string) []string { return engineLine.FindStringSubmatch(text) }

// DefaultVersion is the Glicol that plays a set that names none: the
// release glicol.org runs, with the changes glicol/vendor/PATCHES.md lists.
const DefaultVersion = "0.13.4"

// Versions are the Glicol releases a set can ask for. 0.13.5 is as
// crates.io has it, unchanged: what it cannot play, it cannot play here.
var Versions = []string{DefaultVersion, "0.13.5"}

// engineWords are the words of every "// glicol: ..." line, in order, each
// with its line (from 1).
func (s *Set) engineWords() (words []string, lines []int) {
	for _, c := range s.Said(KindEngine) {
		for _, w := range strings.FieldsFunc(c.Fields[1], func(r rune) bool { return r == ' ' || r == '\t' || r == ',' }) {
			words = append(words, strings.ToLower(strings.TrimPrefix(strings.ToLower(w), "v")))
			lines = append(lines, c.Line)
		}
	}
	return
}

// FixedFilters reports whether the code asks for Glicol's fixed filters.
func FixedFilters(code string) bool { return Parse(code).Fixed }

// Version is the Glicol release the code asks to be played by: the last
// it names of Versions, or DefaultVersion.
func Version(code string) string { return Parse(code).Version }

func (s *Set) readEngine() {
	s.Version = DefaultVersion
	words, _ := s.engineWords()
	for _, w := range words {
		if slices.Contains(Versions, w) {
			s.Version = w
		}
	}
	s.Fixed = slices.Contains(words, "fixed")
}

// looksLikeVersion: a word that is a release's number (0.14.0, 0.13.5-dev).
var looksLikeVersion = regexp.MustCompile(`^[0-9]+(\.[0-9]+)+([-+.][0-9a-z]+)*$`)

// engineMistakes are the "// glicol: ..." lines that ask for what there
// is not.
func (s *Set) engineMistakes() []Mistake {
	var out []Mistake
	words, lines := s.engineWords()
	fixedAt := 0
	for i, w := range words {
		switch {
		case w == "fixed":
			fixedAt = lines[i]
		case slices.Contains(Versions, w):
		case w == "next" || w == "main" || w == "dev" || looksLikeVersion.MatchString(w):
			out = append(out, Mistake{lines[i], "Glicol " + w + " is not here: name " + strings.Join(Versions, " or ") + ", or take the line out for " + DefaultVersion})
		default:
			out = append(out, Mistake{lines[i], "glicol: " + w + " is not known: write // glicol: fixed, or // glicol: 0.13.5"})
		}
	}
	if v := s.Version; fixedAt > 0 && v != DefaultVersion {
		out = append(out, Mistake{fixedAt, "fixed is for Glicol " + DefaultVersion + ", so " + v + " plays without it: take one of the two out"})
	}
	return out
}
