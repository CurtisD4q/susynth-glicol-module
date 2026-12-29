package glicol

import (
	"regexp"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// OldPrefix starts the names of a set's chains while another set is mixed
// in beside it (MixOut): Glicol has one set of names, so the set going out
// gives way.
const OldPrefix = "mixedout_"

// hiddenPrefixes start the names of the chains of a set going out that are
// not heard by themselves (~amp): the first that no ~name.. of the new set
// (every chain whose name begins so) would take for its own.
var hiddenPrefixes = []string{OldPrefix, "set" + OldPrefix, "was" + OldPrefix, "once" + OldPrefix}

var refName = regexp.MustCompile(`~([a-z][a-z0-9_]*)(\.\.)?`)

// mixBefore is the part of a line before a ~name.. that mix takes.
var mixBefore = regexp.MustCompile(`\bmix\b[^>]*$`)

// isOld reports whether a chain is one of a set going out (MixOut), but for
// one of a letter (goesOut).
func isOld(name string) bool {
	if n, hidden := strings.CutPrefix(name, "~"); hidden {
		return slices.ContainsFunc(hiddenPrefixes, func(p string) bool { return strings.HasPrefix(n, p) })
	}
	return strings.HasPrefix(name, OldPrefix)
}

// goesOut are the set's chains that are a set's going out: those named so,
// and those of a letter that only they take.
func (s *Set) goesOut() map[string]bool {
	out := map[string]bool{}
	for _, c := range s.Chains {
		if isOld(c.Name) {
			out[c.Name] = true
		}
	}
	if len(out) == 0 {
		return out
	}
	others := map[string]bool{} // what the new set's chains take
	taken := map[string]bool{}
	for _, c := range s.Chains {
		for _, line := range s.Lines[c.First-1 : c.Last] {
			line = stripComment(line)
			for _, at := range chainRefs(line, func(n string) bool { _, ok := s.Chain(n); return ok }) {
				ref := line[at[0]:at[1]]
				if out[c.Name] {
					taken[ref] = true
				} else if ref != c.Name {
					others[ref] = true
				}
			}
		}
	}
	for _, c := range s.Chains {
		if len(c.Name) == 2 && c.Name[0] == '~' && taken[c.Name] && !others[c.Name] {
			out[c.Name] = true
		}
	}
	return out
}

// MixOut is code as it plays beside a set being mixed in, the code
// beside: each chain's name, and each ~reference to one, starts with
// OldPrefix, and the comments that name a plug-in say the new names. Its
// tempo and move comments are left out: the new set has the tempo, and the
// moves were made once.
//
// A seq can only name a chain of one letter (~a), so a chain of one letter
// is given another letter instead, one neither set uses.
func MixOut(code, beside string) string {
	names := map[string]bool{}
	taken := map[string]bool{}
	chains := Chains(code)
	for _, c := range chains {
		names[strings.TrimPrefix(c.Name, "~")] = true
		taken[c.Name] = true
	}
	for _, c := range Chains(beside) {
		taken[c.Name] = true
	}
	// the new set's ~name.. takes every chain that begins so: none of these
	var wide []string
	for _, line := range Parse(beside).Lines {
		for _, m := range refName.FindAllStringSubmatch(stripComment(line), -1) {
			if m[2] != "" {
				wide = append(wide, m[1])
			}
		}
	}
	caught := func(name string) bool {
		return slices.ContainsFunc(wide, func(w string) bool { return strings.HasPrefix(name, w) })
	}
	hidden := OldPrefix
	if i := slices.IndexFunc(hiddenPrefixes, func(p string) bool { return !caught(p) }); i >= 0 {
		hidden = hiddenPrefixes[i]
	}
	besideBuses := map[string]bool{}
	for _, b := range Buses(beside) {
		besideBuses[b.Name] = true
	}
	letters := map[string]string{} // ~a: the letter it plays as
	free := 'a'
	rename := func(name string) string {
		n, ref := strings.CutPrefix(name, "~")
		if !ref {
			return OldPrefix + name
		}
		if len(n) != 1 {
			return "~" + hidden + n
		}
		if l, ok := letters[n]; ok {
			return l
		}
		for ; free <= 'z'; free++ {
			if l := "~" + string(free); !taken[l] && !caught(string(free)) {
				taken[l], letters[n] = true, l
				return l
			}
		}
		letters[n] = name // all 26 taken: it keeps its name
		return name
	}
	var out, lines []string
	all := Parse(code).names()
	for _, line := range strings.Split(code, "\n") {
		if each := ungroup(line, all); each != nil {
			lines = append(lines, each...) // a line for each chain it names
			continue
		}
		lines = append(lines, line)
	}
	for _, line := range lines {
		switch {
		case fieldsOf(line, songmodel.BPMFields) != nil, fieldsOf(line, songmodel.MoveFields) != nil, fieldsOf(line, songmodel.SectionFields) != nil, fieldsOf(line, songmodel.SongRepeatFields) != nil, isMasterLine(line), fieldsOf(line, songmodel.SecTempoFields) != nil, fieldsOf(line, songmodel.SecKeyFields) != nil, fieldsOf(line, songmodel.SecLevelFields) != nil:
			continue // the new set's tempo and song are the ones
		case fieldsOf(line, songmodel.SwingFields) != nil, fieldsOf(line, songmodel.HumaniseFields) != nil:
			continue // the old set's groove is in its seqs already (Grooved), as it is given
		case isLevelLine(line):
			continue // the old set's faders are where they stand, as its moves are left out
		case fieldsOf(line, songmodel.VelFields) != nil, fieldsOf(line, songmodel.LenFields) != nil:
			f := fieldsOf(line, songmodel.VelFields)
			if f == nil {
				f = fieldsOf(line, songmodel.LenFields)
			}
			// the chain it names is the first word after its //
			at := strings.Index(line, CommentMark) + len(CommentMark)
			for strings.ContainsRune(spaces, rune(line[at])) {
				at++
			}
			if name := f[1]; names[name] {
				line = line[:at] + rename(name) + line[at+len(name):]
			}
			out = append(out, line)
			continue
		case fieldsOf(line, songmodel.BusFields) != nil:
			b := fieldsOf(line, songmodel.BusFields)
			if besideBuses[b[1]] {
				continue // the new set's bus of that name is the one
			}
			out = append(out, renameKey(line, names, rename))
			continue
		case fieldsOf(line, songmodel.PlugFields) != nil, fieldsOf(line, songmodel.SendFields) != nil, fieldsOf(line, songmodel.DuckFields) != nil:
			// where the line's fields stand in it: a send's, else a duck's, else a plug-in line's
			m, duck := whereOf(line, songmodel.SendAt), false
			if m == nil {
				if m = whereOf(line, songmodel.DuckAt); m != nil {
					duck = true
				} else {
					m = whereOf(line, songmodel.PlugAt)
				}
			}
			name := line[m[2]:m[3]]
			if names[strings.TrimPrefix(name, "~")] {
				line = line[:m[2]] + rename(name) + line[m[3]:]
			}
			if duck {
				if k := whereOf(line, songmodel.DuckAt); k != nil && names[line[k[4]:k[5]]] {
					line = line[:k[4]] + rename(line[k[4]:k[5]]) + line[k[5]:]
				}
			}
			out = append(out, renameKey(line, names, rename))
			continue
		case strings.HasPrefix(strings.TrimSpace(line), "//"):
			out = append(out, line)
			continue
		}
		body, comment := line, ""
		if i := strings.Index(line, "//"); i >= 0 {
			body, comment = line[:i], line[i:]
		}
		if m := chainStart.FindStringSubmatchIndex(body); m != nil {
			body = body[:m[2]] + rename(body[m[2]:m[3]]) + body[m[3]:]
		}
		var done strings.Builder
		last := 0
		for _, m := range chainRefs(body, func(n string) bool { return names[strings.TrimPrefix(n, "~")] }) {
			ref := body[m[0]:m[1]]
			switch prefix, all := strings.CutSuffix(ref, ".."); {
			case all:
				ref = everyNamed(prefix, chains, hidden, rename, mixBefore.MatchString(body[:m[0]]))
			case names[ref[1:]]:
				ref = rename(ref)
			} // else ~input, and a name this code does not have
			done.WriteString(body[last:m[0]] + ref)
			last = m[1]
		}
		body = done.String() + body[last:]
		out = append(out, body+comment)
	}
	return strings.Join(out, "\n")
}

// everyNamed is prefix.. (every chain whose name begins with prefix) as it
// is of chains renamed by rename: those of a letter have lost their first
// letters, and are named one by one, which only mix can do.
func everyNamed(prefix string, chains []Chain, hidden string, rename func(string) string, mix bool) string {
	var refs []string
	for _, c := range chains {
		if !strings.HasPrefix(c.Name, prefix) {
			continue
		}
		if len(c.Name) == 2 {
			refs = append(refs, rename(c.Name))
		} else if all := "~" + hidden + prefix[1:] + ".."; !slices.Contains(refs, all) {
			refs = append(refs, all)
		}
	}
	slices.SortStableFunc(refs, func(a, b string) int { return len(b) - len(a) }) // the many first
	switch {
	case len(refs) == 0:
		return prefix + ".." // Glicol says it names none
	case !mix:
		return refs[0]
	}
	return strings.Join(refs, " ")
}

var keyWord = regexp.MustCompile(`\bsidechain\s+([a-z][a-z0-9_]*)`)

// renameKey renames the chain a comment's effect listens to (sidechain
// CHAIN), when it is one of the set's.
func renameKey(line string, names map[string]bool, rename func(string) string) string {
	m := keyWord.FindStringSubmatchIndex(line)
	if m == nil || !names[line[m[2]:m[3]]] {
		return line
	}
	return line[:m[2]] + rename(line[m[2]:m[3]]) + line[m[3]:]
}

// isMasterLine reports whether a line of code is a // master comment.
func isMasterLine(line string) bool {
	text, ok := commentOf(line)
	return ok && songmodel.IsMaster(text)
}

// isLevelLine reports whether a line of code is a // CHAIN level comment.
func isLevelLine(line string) bool {
	text, ok := commentOf(line)
	return ok && songmodel.IsLevel(text)
}

// fieldsOf is what find finds in a line of code that is a comment (a
// songmodel Fields), or nil for a line that is none, or not that kind.
func fieldsOf(line string, find func(text string) []string) []string {
	if text, ok := commentOf(line); ok {
		return find(text)
	}
	return nil
}

// whereOf is where at finds a comment's fields, in a line of code that is
// a comment: pairs of a start and an end in the line (a songmodel At), or
// nil for a line that is no comment, or not that kind.
func whereOf(line string, at func(text string) []int) []int {
	rest := strings.TrimLeft(line, spaces)
	body, ok := strings.CutPrefix(rest, CommentMark)
	if !ok {
		return nil
	}
	text := strings.TrimLeft(body, spaces)
	off := len(line) - len(text)
	m := at(strings.TrimRight(text, spaces))
	for i := range m {
		if m[i] >= 0 {
			m[i] += off
		}
	}
	return m
}
