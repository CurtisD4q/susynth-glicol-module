package glicol

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/CurtisD4q/susynth/kit/score"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// CommentMark starts a comment in Glicol: what a set's sound file lines
// are given to be read as the set's own comments.
const CommentMark = "//"

// Glicol's language has no words for a tempo, a plug-in, a bus or a song,
// so a set says them in comments, each on a line of its own. This file is
// the one place that reads them: a new kind of comment is a new Kind and
// its line in commentKinds, and every reader of it asks Set.Said.

// Kind is what a comment says.
type Kind = songmodel.Kind

// The kinds of comment: the song model's, and Glicol's own engine line.
const (
	KindBPM             = songmodel.KindBPM
	KindBPMLink         = songmodel.KindBPMLink
	KindLinkBPM         = songmodel.KindLinkBPM
	KindTime            = songmodel.KindTime
	KindEngine     Kind = "glicol" // engine.go
	KindSection         = songmodel.KindSection
	KindSongRepeat      = songmodel.KindSongRepeat
	KindBus             = songmodel.KindBus
	KindSend            = songmodel.KindSend
	KindDuck            = songmodel.KindDuck
	KindPlug            = songmodel.KindPlug
	KindPlugSet         = songmodel.KindPlugSet
	KindMove            = songmodel.KindMove
	KindRecord          = songmodel.KindRecord
	KindFit             = songmodel.KindFit
	KindMidi            = songmodel.KindMidi
	KindMaster          = songmodel.KindMaster
	KindSwing           = songmodel.KindSwing
	KindHumanise        = songmodel.KindHumanise
	KindVel             = songmodel.KindVel
	KindLen             = songmodel.KindLen
	KindSecTempo        = songmodel.KindSecTempo
	KindMidiPlay        = songmodel.KindMidiPlay
	KindTag             = songmodel.KindTag
	KindSecKey          = songmodel.KindSecKey
	KindSecLevel        = songmodel.KindSecLevel
	KindLevel           = songmodel.KindLevel
	KindLFO             = songmodel.KindLFO
	KindGain            = songmodel.KindGain
	KindScore           = songmodel.KindScore
)

// Comment is one whole-line comment.
type Comment = songmodel.Said

// spaces are what a line's pattern takes for space (\s), which is what
// may stand about a comment's // and its text.
const spaces = " \t\n\f\r"

// commentOf is what a line says after its //, and whether it is a comment
// with the line to itself.
func commentOf(line string) (text string, ok bool) {
	text, ok = strings.CutPrefix(strings.Trim(line, spaces), CommentMark)
	return strings.Trim(text, spaces), ok
}

// commentKinds are the kinds a Glicol set's comment is tried against, in
// order: the song model's, with the engine line after the time line.
var commentKinds = func() []songmodel.KindOf {
	kinds := songmodel.Kinds()
	at := slices.IndexFunc(kinds, func(k songmodel.KindOf) bool { return k.Kind == KindTime }) + 1
	return slices.Insert(kinds, at, songmodel.KindOf{Kind: KindEngine, Find: engineFields})
}()

// readComments reads every whole-line comment of lines: said are those
// that say something, one for each kind a line reads as; words are the
// rest. mark is what the lines' comments start with; names are the chains
// and buses a line for several chains may name.
func readComments(lines []string, mark string, names map[string]bool) (said, words []Comment) {
	for _, l := range score.Comments(lines, mark) {
		got := lineSaid(l.Text)
		if got.group { // what it says is for the names there are
			s, w := songmodel.Sort([]score.Line{l}, commentKinds, names, IsFX)
			said, words = append(said, s...), append(words, w...)
			continue
		}
		for _, c := range got.said {
			c.Line = l.No
			said = append(said, c)
		}
		if len(got.said) == 0 {
			words = append(words, Comment{Line: l.No, Text: l.Text})
		}
	}
	return said, words
}

// lineRead is what one comment says, whatever set it is in: its fields are
// shared, so change nothing in them.
type lineRead struct {
	said  []Comment
	group bool // it may be a line for each of several names
	bus   string
	rule  score.Rule // what it says to the score
	ruled bool
}

// linesRead are the comments read last, by their text: from one text of a
// set to the next, or from one question to the next, most are the same.
var linesRead struct {
	sync.Mutex
	at map[string]*lineRead
}

const linesKept = 1 << 13

func lineSaid(text string) *lineRead {
	linesRead.Lock()
	defer linesRead.Unlock()
	if got, had := linesRead.at[text]; had {
		return got
	}
	text = strings.Clone(text) // and not the whole set it is a part of
	got := &lineRead{}
	got.said, _ = songmodel.Sort([]score.Line{{Text: text}}, commentKinds, nil, IsFX)
	if len(got.said) == 0 {
		names, _ := songmodel.GroupNames(text)
		got.group = len(names) > 1
	}
	if m := songmodel.BusFields(text); m != nil {
		got.bus = m[1]
	}
	got.rule, got.ruled = score.ReadLine(score.Line{Text: text})
	if linesRead.at == nil || len(linesRead.at) >= linesKept {
		linesRead.at = map[string]*lineRead{}
	}
	linesRead.at[text] = got
	return got
}

// scoreRules are the lines for the score among the comments of lines, as
// score.Read has them.
func scoreRules(lines []score.Line) []score.Rule {
	var out []score.Rule
	for _, l := range lines {
		if got := lineSaid(l.Text); got.ruled {
			r := got.rule
			r.Line = l.No
			out = append(out, r)
		}
	}
	return out
}

// groupNames are the names a comment gives before what it says of each,
// and the rest of it; none for a line that is not written so. line is a
// line of code.
func groupNames(line string) (group []string, rest string) {
	body, ok := strings.CutPrefix(strings.TrimLeft(line, spaces), CommentMark)
	if !ok {
		return nil, ""
	}
	return songmodel.GroupNames(strings.TrimLeft(body, spaces))
}

// ungroup is a comment that names several chains as a comment for each
// (// c1 c2 sends 0.3 to hall: // c1 sends 0.3 to hall, // c2 sends 0.3
// to hall), or nil for one that is not such a line. Every name has to be
// one of names: a line of words (// the bass plays loud) is left as it is.
func ungroup(line string, names map[string]bool) []string {
	body, ok := strings.CutPrefix(strings.TrimLeft(line, spaces), CommentMark)
	if !ok {
		return nil
	}
	each := songmodel.Ungroup(strings.TrimLeft(body, spaces), names, IsFX)
	for i, one := range each {
		each[i] = CommentMark + " " + one
	}
	return each
}

// groupMistakes say a line that names several chains, all but one of
// which the code has: the one it has not is most likely misspelt, and the
// line says nothing as it is.
func (s *Set) groupMistakes() []Mistake {
	names := s.names()
	var out []Mistake
	for _, c := range s.Words {
		group, _ := groupNames("// " + c.Text)
		var missing []string
		for _, n := range group {
			if !names[n] {
				missing = append(missing, n)
			}
		}
		if len(group) >= 3 && len(missing) == 1 || len(group) == 2 && len(missing) == 1 && names[group[0]] && strings.ContainsAny(missing[0], "0123456789_") {
			out = append(out, Mistake{c.Line, "// " + c.Text + " is not read: the code has no chain called " + missing[0]})
		}
	}
	return out
}

// names are the chains and buses a comment may name.
func (s *Set) names() map[string]bool {
	names := map[string]bool{}
	for _, c := range s.Chains {
		names[c.Name] = true
	}
	for _, line := range s.Lines {
		if text, ok := commentOf(line); ok {
			if bus := lineSaid(text).bus; bus != "" {
				names[bus] = true
			}
		}
	}
	return names
}

// kindsOf are the kinds text, a comment without its //, reads as.
func kindsOf(text string) []Comment {
	said, _ := readComments([]string{CommentMark + " " + text}, CommentMark, nil)
	return said
}

// understood reports whether text, a comment without its //, says
// something this set can take up: it reads as one of the kinds, and as more
// than the loosest of them would let pass (any "x plays y" reads as a
// plug-in's line, so x has to be a chain).
func (s *Set) understood(text string) bool {
	for _, c := range kindsOf(text) {
		switch c.Kind {
		case KindBPM, KindLinkBPM:
			if _, ok := tempo(c.Fields[1]); ok {
				return true
			}
		case KindBus:
			if f := strings.Fields(c.Fields[2]); f[0] == "through" || IsFX(f[0]) {
				return true
			}
		case KindSend, KindDuck, KindPlug:
			if s.has(c.Fields[1]) {
				return true
			}
		case KindMove:
			if _, ok := readMove(c); ok {
				return true
			}
		case KindMaster:
			if _, why := readMaster(c); why == "" {
				return true
			}
		case KindSwing:
			if _, _, ok := readSwing(c); ok && (c.Fields[1] == "" || s.has(c.Fields[1])) {
				return true
			}
		case KindHumanise:
			if _, _, ok := readHumanise(c); ok && (c.Fields[1] == "" || s.has(c.Fields[1])) {
				return true
			}
		case KindVel, KindLen:
			if s.has(c.Fields[1]) {
				return true
			}
		case KindMidiPlay:
			if s.Hears(c.Fields[1]) {
				return true
			}
		case KindSecTempo, KindSecKey, KindSecLevel:
			if s.Song.Index(c.Fields[1]) >= 0 {
				return true
			}
		case KindEngine:
			// every word one that such a line can have
			f := strings.Fields(strings.ToLower(c.Fields[1]))
			if len(f) > 0 && !slices.ContainsFunc(f, func(w string) bool {
				return w != "fixed" && !looksLikeVersion.MatchString(strings.TrimPrefix(w, "v"))
			}) {
				return true
			}
		default:
			return true
		}
	}
	return false
}

// The words a comment that says something begins with, and the words that
// come after a chain's name in one.
var (
	firstWords  = []string{"bpm", "bpm:", "time", "link", "glicol:", "section", "song", "bus", "move", "set", "record", "fit", "midi", "master", "swing", "humanise", "humanize"}
	secondWords = []string{"sends", "ducks", "plays", "through", "swing", "humanise", "humanize", "vel", "len", "tempo", "key", "level", "gain", "follows", "arp", "strum", "slide"}
)

// How each kind of comment is written, for one that begins as it and does
// not go on as it.
var (
	nearBPM      = regexp.MustCompile(`^bpm:?\s*[-+.0-9]\S*$`)
	nearLink     = regexp.MustCompile(`^link\s+bpm\b`)
	nearSection  = regexp.MustCompile(`^section\s+\S+\s+\S*[0-9]`)
	nearMove     = regexp.MustCompile(`^move\s+[-+.0-9]`)
	nearSet      = regexp.MustCompile(`^set\s+"`)
	nearTake     = regexp.MustCompile(`^(record|fit)\s+\\`)
	nearMidi     = regexp.MustCompile(`^midi\s+(?:(?:cc|note)\b|\S+\s+[0-9])`)
	nearSwing    = regexp.MustCompile(`^swing\s+[-+.0-9]`)
	nearHumanise = regexp.MustCompile(`^humani[sz]e\s+[-+.0-9]`)
	nearMaster   = regexp.MustCompile(`^master\s+[-+.0-9]`)
	nearEngine   = regexp.MustCompile(`^glicol\s+(?:fixed|v?[0-9]+(?:\.[0-9]+)+)\b`)
)

const (
	howBPM     = "a tempo is a number from 20 to 999: // bpm 120 (or // bpm link)"
	howSection = "a section reads // section NAME 8 bars: CHAINS (or all), its name in small letters"
	howMove    = "a move reads // move BEAT level|filter|mute|mixer NAME VALUE, then over BEATS if it glides (mute: on or off), or // move BEAT snapshot NAME"
	howSet     = "a control is set by // set \"PLUG-IN\" \"CONTROL\" NUMBER"
	howTake    = "// record \\NAME 4 beats (from CHAIN, for a chain's own sound), and // fit \\NAME 4 beats (tones, for a melody)"
	howMidi    = "// midi cc NUMBER or // midi note NUMBER (then channel 1 to 16, if only one), then sets ~chain FROM TO, level CHAIN, filter CHAIN, master, plugin \"PLUG-IN\" \"CONTROL\", next section, previous section, section NAME, hold, or toggles CHAIN · // midi notes play CHAIN"
)

// nearlySaid are the comments that begin as one that says something and
// do not read as one, so say nothing: a word misspelt, in capitals, or
// what follows it not as it should be. A comment that is only words is
// left alone.
func (s *Set) nearlySaid() []Mistake {
	var out []Mistake
	said := func(line int, format string, a ...any) {
		out = append(out, Mistake{line, fmt.Sprintf(format, a...)})
	}
	// those that read as their kind, with a number no set can have
	for _, c := range s.Comments {
		switch c.Kind {
		case KindBPM, KindLinkBPM:
			if _, ok := tempo(c.Fields[1]); !ok {
				said(c.Line, "// %s: %s", c.Text, howBPM)
			}
		case KindMove:
			if _, ok := readMove(c); !ok {
				said(c.Line, "// %s is not read: %s", c.Text, howMove)
			}
		}
	}
	for _, c := range s.Words {
		f := strings.Fields(c.Text)
		if len(f) < 2 {
			continue
		}
		low := strings.ToLower(f[0])
		switch {
		case nearBPM.MatchString(c.Text):
			said(c.Line, "// %s: %s", c.Text, howBPM)
			continue
		case nearLink.MatchString(c.Text):
			said(c.Line, "// %s: // link bpm 128 gives the Link session a tempo, from 20 to 999", c.Text)
			continue
		case len(f) == 2 && f[0] == "bpm" && f[1] != "link" && distance(strings.ToLower(f[1]), "link") <= 1:
			said(c.Line, "// %s is not read: did you mean // bpm link?", c.Text)
			continue
		case len(f) == 2 && f[0] == "song" && f[1] != "repeat" && distance(strings.ToLower(f[1]), "repeat") <= 2:
			said(c.Line, "// %s is not read: did you mean // song repeat?", c.Text)
			continue
		case nearSection.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howSection)
			continue
		case nearMove.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howMove)
			continue
		case nearSet.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howSet)
			continue
		case nearTake.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howTake)
			continue
		case nearMidi.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howMidi)
			continue
		case nearSwing.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howSwing)
			continue
		case nearHumanise.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howHumanise)
			continue
		case s.has(f[0]) && f[1] == "swing" && numbered(f):
			said(c.Line, "// %s is not read: %s", c.Text, howSwing)
			continue
		case s.has(f[0]) && (f[1] == "humanise" || f[1] == "humanize") && numbered(f):
			said(c.Line, "// %s is not read: %s", c.Text, howHumanise)
			continue
		case s.has(f[0]) && f[1] == "gain":
			said(c.Line, "// %s is not read: %s", c.Text, howGain)
			continue
		case s.has(f[0]) && f[1] == "vel" && numbered(f):
			said(c.Line, "// %s is not read: %s", c.Text, howVel)
			continue
		case s.has(f[0]) && f[1] == "len" && numbered(f):
			said(c.Line, "// %s is not read: %s", c.Text, howLen)
			continue
		case nearMaster.MatchString(c.Text):
			said(c.Line, "// %s is not read: %s", c.Text, howMaster)
			continue
		case nearEngine.MatchString(c.Text):
			said(c.Line, "// %s is not read: put a colon after glicol, // glicol: %s", c.Text, strings.Join(f[1:], " "))
			continue
		case s.has(f[0]) && f[1] == "sends":
			said(c.Line, "// %s is not read: a send reads // %s sends 0.3 to BUS", c.Text, f[0])
			continue
		case s.has(f[0]) && f[1] == "ducks":
			said(c.Line, "// %s is not read: a duck reads // %s ducks under CHAIN 0.7 (and release 0.3)", c.Text, f[0])
			continue
		}
		// a first word in capitals or a letter out, that would say
		// something were it right
		if w, ok := s.meant(low, f[0], firstWords, func(w string) string {
			return w + " " + strings.Join(f[1:], " ")
		}); ok {
			said(c.Line, "// %s is not read: did you mean // %s?", c.Text, w)
			continue
		}
		// and the word after a chain's name
		if s.has(f[0]) {
			if w, ok := s.meant(strings.ToLower(f[1]), f[1], secondWords, func(w string) string {
				return f[0] + " " + w + " " + strings.Join(f[2:], " ")
			}); ok {
				said(c.Line, "// %s is not read: did you mean // %s?", c.Text, strings.TrimSpace(w))
			}
		}
	}
	return out
}

// meant finds what a word of a comment was meant to be: low (the word in
// small letters), or one of words a letter away from it, whichever makes
// the comment (as with gives it, the word put right) one that is understood.
func (s *Set) meant(low, was string, words []string, with func(string) string) (string, bool) {
	try := func(w string) (string, bool) {
		text := strings.TrimSpace(with(w))
		return text, w != was && s.understood(text)
	}
	if text, ok := try(low); ok {
		return text, true
	}
	for _, w := range words {
		if d := distance(low, w); d == 1 || (d == 2 && len(w) >= 6) {
			if text, ok := try(w); ok {
				return text, true
			}
		}
	}
	return "", false
}

// numbered reports whether the third word of a comment begins as a number
// does: "pad swing 5x" was meant to say something, "pad swing gently" not.
func numbered(f []string) bool {
	return len(f) > 2 && strings.ContainsAny(f[2][:1], "-+.0123456789")
}
