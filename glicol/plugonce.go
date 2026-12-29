package glicol

import (
	"cmp"
	"fmt"
	"github.com/CurtisD4q/susynth/kit/songmodel"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A set has one of each plug-in: the first line that names one has it,
// and a later line that names it again is left out, and said to be
// (kit/songmodel finds them; what is said of each is Glicol's).

// Repeat is a line that names a plug-in an earlier line has.
type Repeat = songmodel.Repeat

// RepeatKey is a line and the chain or bus it is read for.
type RepeatKey = songmodel.RepeatKey

// RepeatedPlugs are the lines that name a plug-in an earlier line has,
// by line.
func RepeatedPlugs(code string) map[RepeatKey]Repeat { return Parse(code).Repeats() }

// freeCopy is a name for another copy of plug-in that no line of the set
// uses yet: plug-in#2, or the next number free.
func (s *Set) freeCopy(plugin string) string {
	used := map[string]bool{}
	for _, u := range s.Plugs {
		used[strings.ToLower(u.Name)] = true
	}
	for k := 2; ; k++ {
		if n := plugin + "#" + strconv.Itoa(k); !used[strings.ToLower(n)] {
			return n
		}
	}
}

// repeatMistakes say each repeated line, and what is heard in its place.
func (s *Set) repeatMistakes() []Mistake {
	var out []Mistake
	repeats := s.Repeats()
	keys := make([]RepeatKey, 0, len(repeats))
	for k := range repeats {
		keys = append(keys, k)
	}
	// by line, then by name: a line for several chains says them in one order every time
	slices.SortFunc(keys, func(a, b RepeatKey) int { return cmp.Or(a.Line-b.Line, strings.Compare(a.Name, b.Name)) })
	for _, k := range keys {
		r := repeats[k]
		share := ""
		if bus, ok := strings.CutPrefix(r.Owner, "bus "); ok {
			first, _, _ := strings.Cut(strings.TrimSpace(bus), " ")
			share = ", or send to " + first
		} else if r.Effect {
			share = ", or put it on a bus"
		}
		copyName := s.freeCopy(r.Plugin)
		out = append(out, Mistake{r.Line, fmt.Sprintf("%s is on line %d already, so this line is left out: name it %s for one more%s", r.Plugin, r.First, copyName, share)})
	}
	sortMistakes(out)
	return out
}

func sortMistakes(ms []Mistake) {
	for i := 1; i < len(ms); i++ {
		for j := i; j > 0 && ms[j].Line < ms[j-1].Line; j-- {
			ms[j], ms[j-1] = ms[j-1], ms[j]
		}
	}
}

// Hints are what a set says that is done, but not as it may seem: unlike
// Mistakes, nothing is left out.
func Hints(code string) []Mistake { return Parse(code).hints() }

// maxLevel is the top of a track's fader (the engine's too).
const maxLevel = 1.5

// loneMul is what follows a synth that is only a level (mul 0.5): what
// most chains end with, and which the README says is the stand-in's.
var loneMul = regexp.MustCompile(`^mul\s+[-0-9.]+$`)

var synthNode = regexp.MustCompile(`^(sawsynth|squsynth|trisynth|psynth)\b`)

func (s *Set) hints() []Mistake {
	var out []Mistake
	repeats := s.Repeats()
	heard := map[string]bool{}
	for _, n := range s.Heard {
		heard[n] = true
	}
	// An instrument plays in place of the chain's sound from its synth on:
	// what follows the synth (mul, lpf, ...) shapes only Glicol's own sound,
	// heard while the plug-in loads or if it will not.
	for _, u := range s.Plugs {
		if u.Effect || u.Builtin || u.SFZ || !heard[u.Part] {
			continue
		}
		if _, rep := repeats[RepeatKey{Line: u.Line, Name: u.Part}]; rep {
			continue
		}
		synth, after := s.afterSynth(u.Part)
		if synth == "" || after == "" || loneMul.MatchString(after) {
			continue // nothing after the synth, or only the usual mul: nothing to say
		}
		out = append(out, Mistake{u.Line, fmt.Sprintf("%s does not go through the chain's %s: use its fader, or // %s gain +6 dB", u.Name, after, u.Part)})
	}
	out = append(out, s.unmatchedSets()...)
	out = append(out, s.varyHints()...)
	for _, m := range s.Moves {
		if m.Kind == "level" && m.Value > maxLevel {
			out = append(out, Mistake{m.Line, fmt.Sprintf("level %s %g: a fader goes up to %g: write // %s gain +6 dB for more", m.Name, m.Value, maxLevel, m.Name)})
		}
	}
	sortMistakes(out)
	return out
}

// unmatchedSets say the set and move-set lines whose plug-in is not one the
// set plays or goes through, by the name a line gives it: such a line
// reaches no plug-in, and nothing else says so. The name has to be the
// one the plays or through line gives (Surge XT, not clap:Surge XT).
func (s *Set) unmatchedSets() []Mistake {
	named := map[string]string{} // as written, by the name lowered
	var names []string
	for _, u := range s.Plugs {
		if u.Builtin || u.SFZ {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(u.Name))
		if _, ok := named[k]; !ok {
			named[k] = u.Name
			names = append(names, u.Name)
		}
	}
	say := func(line int, plug string) Mistake {
		text := fmt.Sprintf("set %q: the set has no plug-in called that", plug)
		if near := nearestName(plug, names); near != "" {
			text += fmt.Sprintf("; did you mean %q?", near)
		} else if len(names) > 0 {
			text += "; it has " + strings.Join(names, ", ")
		}
		return Mistake{line, text}
	}
	var out []Mistake
	for _, ps := range s.PlugSets {
		if _, ok := named[strings.ToLower(strings.TrimSpace(ps.Plug))]; !ok {
			out = append(out, say(ps.Line, ps.Plug))
		}
	}
	for _, m := range s.Moves {
		if m.Kind == "set" {
			if _, ok := named[strings.ToLower(strings.TrimSpace(m.Name))]; !ok {
				out = append(out, say(m.Line, m.Name))
			}
		}
	}
	for _, l := range s.LFOs {
		if _, ok := named[strings.ToLower(strings.TrimSpace(l.Plug))]; !ok {
			m := say(l.Line, l.Plug)
			m.Text = "lfo" + strings.TrimPrefix(m.Text, "set")
			out = append(out, m)
		}
	}
	return out
}

// nearestName is the one of names that plug most likely means: the same
// once a format (clap:, vst3:) is taken off, or one that contains the
// other, or one a letter or two away; "" for none.
func nearestName(plug string, names []string) string {
	p := strings.ToLower(plug)
	if _, rest, ok := strings.Cut(p, ":"); ok {
		p = strings.TrimSpace(rest)
	}
	best, bestD := "", 3
	for _, n := range names {
		l := strings.ToLower(n)
		if l == p || strings.Contains(l, p) || strings.Contains(p, l) {
			return n
		}
		if d := editDistance(l, p); d < bestD {
			best, bestD = n, d
		}
	}
	return best
}

// afterSynth is chain's synth node and what follows it, as written, or ""
// where it has no synth.
func (s *Set) afterSynth(chain string) (synth, after string) {
	for _, c := range s.Chains {
		if c.Name != chain {
			continue
		}
		var text []string
		for l := c.First; l <= c.Last && l <= len(s.Lines); l++ {
			text = append(text, stripComment(s.Lines[l-1]))
		}
		body := strings.Join(text, " ")
		if i := strings.Index(body, ":"); i >= 0 {
			body = body[i+1:]
		}
		nodes := strings.Split(body, ">>")
		for i, n := range nodes {
			n = strings.Join(strings.Fields(n), " ")
			if m := synthNode.FindString(n); m != "" {
				var rest []string
				for _, r := range nodes[i+1:] {
					if r = strings.Join(strings.Fields(r), " "); r != "" {
						rest = append(rest, r)
					}
				}
				return m, strings.Join(rest, " >> ")
			}
		}
	}
	return "", ""
}
