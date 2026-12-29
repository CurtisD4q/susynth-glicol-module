package glicol

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/CurtisD4q/susynth/kit/score"
)

// Which of the set's score lines say what a chain plays in a section, and
// how much work that is. A song asks it of every chain in every section, so
// the lines are sorted once, by what they are about (shapes), and what
// several sections ask alike is worked out once (play).

// shapes are the score's lines, by their place in Score.Rules, and the
// chains they shape.
type shapes struct {
	of      map[string]*chainLines // what shapes each chain
	shaped  []string               // the chains that are shaped, in the order of the code
	chords  holds                  // the chords line of each section
	drummer holds                  // and the drummer's
	pattern map[string][3]int      // the lines that make each pattern: its notes, their levels, their lengths; 0: none, else its place and one
	same    []int                  // for each line, the first that asks the same

	// a score that asks too much is left out: why, and the line that asks
	// the most
	tooMuch string
	at      int
}

// holds is which line holds in a section: one that names it before one for
// everywhere, and of two such the later; 0 for none, else its place and one.
type holds struct {
	all int
	in  map[string]int
}

func (h holds) at(section string) int {
	if i, had := h.in[section]; had && section != "" {
		return i
	}
	return h.all
}

// chainLines are the lines about one chain.
type chainLines struct {
	about   []*score.Rule
	all     lineSet            // for everywhere
	in      map[string]lineSet // and for the sections named
	drumAll bool               // a drummer plays it everywhere
	drumIn  map[string]bool

	kinds []asking       // what the song's sections ask of it, each once
	of    map[string]int // and which of them each section asks
	first []string       // and the first section that does
}

// lineSet is the one line there is of each kind (0: none; else its place
// and one), and the slide lines, which hold together.
type lineSet struct {
	in, follow, arp, strum, sings int
	slides                        []int
}

// asking is what a section asks of a chain: the lines that say what it
// plays there, and what else of the section it hangs on.
type asking struct {
	rules []*score.Rule
	bars  int    // the section's, where they count; else 0
	name  string // its name, where it is said
	key   int    // what a drummer's notes are moved back by, for the section's key to leave them
}

// askingKey is the same for two sections that ask the same.
type askingKey struct {
	drummer, in, chords, follow, arp, strum, sings, bars, key int
	name                                                      string // of the section, where it has slides of its own or its name is said
}

// shaping are the set's score lines, sorted. They are sorted when they are
// first asked for: a set that is typed in is read at every key, and not
// played.
func (s *Set) shaping() *shapes {
	s.shapes.once.Do(func() {
		x := &shapes{of: map[string]*chainLines{}, chords: holds{in: map[string]int{}}, drummer: holds{in: map[string]int{}}, pattern: map[string][3]int{}}
		if len(s.Score.Rules) > 0 {
			if !s.sortRules(x) {
				x.tooMuch, x.at = tooManyLines, s.Score.Rules[0].Line
			} else {
				x.tooMuch, x.at = s.weigh(x)
			}
			if x.tooMuch != "" {
				x = &shapes{tooMuch: x.tooMuch, at: x.at}
			}
		}
		s.shapes.lines = x
	})
	return s.shapes.lines
}

// ShapedChains are the chains the set's score lines shape, in the order of
// the code.
func (s *Set) ShapedChains() []string { return slices.Clone(s.shaping().shaped) }

// about are the score lines that shape the chain called name, whatever the
// section: score.About's, and not copies of them.
func (s *Set) about(name string) []*score.Rule {
	if of := s.shaping().of[name]; of != nil {
		return of.about
	}
	return nil
}

// maxLines is how many times a line is about a chain in a section it names.
const maxLines = 1 << 17

// sortRules sorts the set's score lines. It is not ok where they are more
// than maxLines.
func (s *Set) sortRules(x *shapes) (ok bool) {
	lines := 0
	drumOf := map[string]func(*score.Rule) (string, bool){}
	for _, c := range s.Chains {
		if x.of[c.Name] == nil {
			x.of[c.Name] = &chainLines{in: map[string]lineSet{}, drumIn: map[string]bool{}}
			drumOf[c.Name] = drumBy(c.Name)
		}
	}
	first := map[string]int{}
	x.same = make([]int, len(s.Score.Rules)+1)
	hold := func(h *holds, r *score.Rule, i int) {
		if len(r.Sections) == 0 {
			h.all = i
		}
		for _, sec := range r.Sections {
			h.in[sec] = i
		}
	}
	for n := range s.Score.Rules {
		r, i := &s.Score.Rules[n], n+1
		x.same[i] = i
		if r.Err != "" {
			continue
		}
		if like := asksLike(r); like != "" {
			if _, had := first[like]; !had {
				first[like] = i
			}
			x.same[i] = first[like]
		}
		if lines += max(1, len(r.Sections)) * max(1, len(r.Names)); lines > maxLines {
			return false
		}
		switch r.Kind {
		case score.KindChords:
			hold(&x.chords, r, i)
		case score.KindPattern, score.KindAbout:
			p := x.pattern[r.Names[0]]
			switch {
			case r.Kind == score.KindPattern:
				p[0] = i
			case r.How == "vel":
				p[1] = i
			default:
				p[2] = i
			}
			x.pattern[r.Names[0]] = p
		case score.KindDrummer:
			hold(&x.drummer, r, i)
			if lines += len(x.of) * (1 + len(r.Drums)); lines > maxLines {
				return false
			}
			for name, l := range x.of {
				if role, _ := drumOf[name](r); role == "" {
					continue
				}
				l.about = append(l.about, r)
				l.drumAll = l.drumAll || len(r.Sections) == 0
				for _, sec := range r.Sections {
					l.drumIn[sec] = true
				}
			}
		default:
			for k, name := range r.Names {
				l := x.of[name]
				if l == nil || slices.Contains(r.Names[:k], name) {
					continue
				}
				l.about = append(l.about, r)
				if len(r.Sections) == 0 {
					l.all.take(r.Kind, i)
				}
				for k, sec := range r.Sections {
					if !slices.Contains(r.Sections[:k], sec) {
						in := l.in[sec]
						in.take(r.Kind, i)
						l.in[sec] = in
					}
				}
			}
		}
	}
	for _, c := range s.Chains {
		if about := x.of[c.Name].about; len(about) > 0 && !s.standsAside(c.Name, about) {
			x.shaped = append(x.shaped, c.Name)
		}
	}
	return true
}

func (l *lineSet) take(kind score.Kind, i int) {
	switch kind {
	case score.KindIn:
		l.in = i
	case score.KindFollow:
		l.follow = i
	case score.KindArp:
		l.arp = i
	case score.KindStrum:
		l.strum = i
	case score.KindSings:
		l.sings = i
	case score.KindSlide:
		l.slides = append(l.slides, i)
	}
}

// asksLike is the same for two lines that ask the same in the sections they
// are for, as a song's choruses do of their chords; "" where that is not
// looked for.
func asksLike(r *score.Rule) string {
	switch r.Kind {
	case score.KindChords:
		if _, chords, ok := strings.Cut(r.Text, "chords"); ok {
			return "chords" + chords
		}
	case score.KindIn:
		if _, asked, ok := strings.Cut(r.Text, ":"); ok {
			return "in" + asked
		}
	case score.KindDrummer:
		if _, asked, ok := strings.Cut(r.Text, "drummer"); ok {
			return "drummer" + asked
		}
	}
	return ""
}

// asked is what section asks of the chain that of is about, and a key that
// is the same for two sections that ask the same.
func (s *Set) asked(x *shapes, of *chainLines, section string) (askingKey, func() asking) {
	got, here := of.all, of.in[section]
	if section == "" {
		here = lineSet{}
	}
	for _, p := range [...][2]*int{{&got.in, &here.in}, {&got.follow, &here.follow}, {&got.arp, &here.arp}, {&got.strum, &here.strum}, {&got.sings, &here.sings}} {
		if *p[1] > 0 {
			*p[0] = *p[1]
		}
	}
	k := askingKey{in: x.same[got.in], follow: got.follow, arp: got.arp, strum: got.strum, sings: got.sings}
	drummer, chords := 0, 0
	if of.drumAll || of.drumIn[section] && section != "" {
		drummer = x.drummer.at(section)
		k.drummer = x.same[drummer]
		if i := s.Song.Index(section); i >= 0 {
			k.key = s.Song.Sections[i].Key
		}
	}
	if got.follow > 0 || got.arp > 0 || got.strum > 0 {
		chords = x.chords.at(section)
		k.chords = x.same[chords]
	}
	counted := false // the bars are the section's
	if got.in > 0 {
		in := &s.Score.Rules[got.in-1]
		counted = in.FromBar > 1 || in.Early > 0
	}
	slides := got.slides
	if len(here.slides) > 0 {
		slides = slices.Concat(got.slides, here.slides)
		slices.Sort(slides)
		k.name = section
	}
	for _, i := range slides {
		counted = counted || s.Score.Rules[i-1].ToBar > 0
	}
	if counted {
		if k.bars = max(0, s.Score.Bars[section]); k.bars > score.MaxBars { // it is said of which
			k.name = section
		}
	}
	return k, func() asking {
		a := asking{bars: k.bars, name: k.name, key: k.key}
		add := func(i int) {
			if i > 0 {
				a.rules = append(a.rules, &s.Score.Rules[i-1])
			}
		}
		add(drummer)
		add(got.in)
		if got.in > 0 {
			if use := s.Score.Rules[got.in-1].Use; use != "" {
				p := x.pattern[use]
				add(p[0])
				add(p[1])
				add(p[2])
			}
		}
		for _, i := range []int{chords, got.follow, got.arp, got.strum, got.sings} {
			add(i)
		}
		for _, i := range slides {
			add(i)
		}
		return a
	}
}

// askings are what the song's sections ask of the chain called name, each
// once, with the first section that does.
func (s *Set) askings(name string) (kinds []asking, first []string) {
	x := s.shaping()
	of := x.of[name]
	if of == nil {
		return []asking{{}}, []string{""}
	}
	if of.kinds != nil {
		return of.kinds, of.first
	}
	seen := map[askingKey]bool{} // it is not shaped, so it was not weighed
	for _, sec := range s.sectionNames() {
		if k, ask := s.asked(x, of, sec); !seen[k] {
			seen[k] = true
			kinds, first = append(kinds, ask()), append(first, sec)
		}
	}
	return kinds, first
}

// lines is what is asked of the chain called name in section.
func (s *Set) lines(name, section string) asking {
	x := s.shaping()
	of := x.of[name]
	if of == nil {
		return asking{}
	}
	if i, had := of.of[section]; had {
		return of.kinds[i]
	}
	_, a := s.asked(x, of, section) // no section of the song's
	return a()
}

// drummers reports whether a drummer plays the chain called name in section.
func (s *Set) drummers(name, section string) bool {
	of := s.shaping().of[name]
	return of != nil && (of.drumAll || section != "" && of.drumIn[section])
}

// kept is what a set has worked out, to be asked again.
type kept struct {
	parts    map[string]partRead
	steps    map[*score.Rule]stepsRead
	patterns map[*score.Rule]score.Part
	drums    map[string]score.Part // what a drummer plays, by the line and the notes the chain is written with
}

type partRead struct {
	w    written
	said string // its notes, as playsLike has them
	err  error
}

type playRead struct {
	part    score.Part
	voices  int
	pitches []int // each once, in the order they come
	err     error
}

// playsRead are what chains play, worked out last, whatever set they are in:
// from one text of a set to the next most chains play the same. The older
// half goes when there are more than playsKept notes of the newer.
var playsRead struct {
	sync.Mutex
	now, was map[string]playRead
	notes    int
}

const playsKept = 1 << 16

// playIn is what the chain called name, written as w, plays in section.
// What is given is shared: change nothing in it.
func (s *Set) playIn(name string, w written, section string, bpm float64) (score.Part, error) {
	a := s.lines(name, section)
	if of := s.shaping().of[name]; of != nil {
		if _, had := of.of[section]; !had && s.asks(name, w, a).notes > maxPlay { // no section of the song's: it was not weighed with them
			return w.part, errors.New(tooManyNotes)
		}
	}
	got := s.play(name, w, a, bpm)
	return got.part, got.err
}

func (s *Set) play(name string, w written, a asking, bpm float64) playRead {
	s.keep.Lock()
	defer s.keep.Unlock()
	like := s.playsLike(name, w, a, bpm)
	x := &playsRead
	x.Lock()
	defer x.Unlock()
	got, had := x.now[like]
	if had {
		return got
	}
	if got, had = x.was[like]; !had {
		got.part, got.err = s.playBy(name, w, a, bpm)
		got.voices = got.part.Voices()
		var seen [128]bool
		for _, n := range got.part.Notes {
			if n.Pitch > 0 && n.Pitch < len(seen) && !seen[n.Pitch] {
				seen[n.Pitch] = true
				got.pitches = append(got.pitches, n.Pitch)
			}
		}
	}
	if x.now == nil || x.notes > playsKept {
		x.now, x.was, x.notes = map[string]playRead{}, x.now, 0
	}
	x.now[like] = got
	x.notes += len(got.part.Notes) + 8
	return got
}

// playsLike is all that what a chain plays is found from, in any set.
// s.keep is held.
func (s *Set) playsLike(name string, w written, a asking, bpm float64) string {
	b := make([]byte, 0, 256)
	for _, n := range []int{s.Score.Num, s.Score.Den, a.bars, a.key} {
		b = binary.AppendVarint(b, int64(n))
	}
	node, _, _ := strings.Cut(w.synth, " ")
	b = append(append(b, node...), 0)
	b = append(append(b, s.kept.parts[name].said...), 0)
	for _, r := range a.rules {
		switch r.Kind {
		case score.KindDrummer:
			role, _ := r.Drum(name)
			b = append(append(b, role...), 0)
		case score.KindStrum:
			b = append(strconv.AppendFloat(b, bpm, 'g', -1, 64), 0)
		}
		like := asksLike(r)
		if like == "" {
			like = r.Text
		}
		b = append(append(b, like...), 0)
	}
	return string(append(b, a.name...))
}

// partSaid is p's notes, as playsLike has them.
func partSaid(p score.Part) string {
	b := binary.LittleEndian.AppendUint64(nil, math.Float64bits(p.Beats))
	for _, n := range p.Notes {
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(n.At))
		b = binary.AppendVarint(b, int64(n.Pitch))
		b = binary.AppendVarint(b, int64(n.Voice))
		b = append(append(b, n.Ref...), 0)
	}
	return string(b)
}

// playBy is what the lines have the chain play. s.keep is held.
func (s *Set) playBy(name string, w written, a asking, bpm float64) (score.Part, error) {
	sc := score.Score{Num: s.Score.Num, Den: s.Score.Den, Bars: map[string]int{a.name: a.bars}, Rules: make([]score.Rule, 0, len(a.rules))}
	own, drummed := w.part, false
	pattern := slices.IndexFunc(a.rules, func(r *score.Rule) bool { return r.Kind == score.KindPattern })
	for _, r := range a.rules {
		one := *r
		one.Sections = nil // they hold: that is found
		switch r.Kind {
		case score.KindIn:
			if r.Use != "" && pattern >= 0 {
				one.Use = "" // it plays what it is given
				own = s.patternPart(a.rules[pattern:])
			}
		case score.KindPattern, score.KindAbout:
			continue
		case score.KindDrummer:
			own, drummed = s.drummed(name, w, one), true
			continue
		case score.KindSings: // each note is given its word where it is
			own.Notes = slices.Clone(own.Notes)
		}
		sc.Rules = append(sc.Rules, one)
	}
	p, err := sc.Play(name, own, a.name, bpm)
	if err != nil {
		return w.part, err
	}
	for _, n := range p.Notes {
		if n.Voice > 0 && n.Ref != "" {
			return w.part, fmt.Errorf("a chord's notes are numbers")
		}
	}
	if w.synth == "" {
		if p.Voices() > 1 {
			return w.part, fmt.Errorf("it has no synth of its own, so it plays one note at a time")
		}
		p = struck(p)
	}
	// Glicol's own drums have no pitch, and a low note strikes them softly:
	// they are struck by the note the chain is written with
	if node, _, _ := strings.Cut(w.synth, " "); node == "bd" || node == "sn" || node == "hh" {
		p.Notes = slices.Clone(p.Notes)
		for i := range p.Notes {
			if len(w.part.Notes) > 0 && w.part.Notes[0].Ref == "" {
				p.Notes[i].Pitch = w.part.Notes[0].Pitch
			}
		}
	}
	// drums stay as they are in a section's key: moved back by what Keyed
	// will move them, where it will
	if drummed && a.key != 0 && !keyless(w.synth) {
		if back, err := p.Moved(-a.key); err == nil {
			p = back
		}
	}
	return p, nil
}

// drummed is what the drummer of line r has the chain called name play,
// before any other line. It is made once for chains that are the same drum
// and are written with the same notes, as the parts of a kit are. s.keep is
// held.
func (s *Set) drummed(name string, w written, r score.Rule) score.Part {
	role, _ := r.Drum(name)
	if role == "" {
		return w.part
	}
	r.Sections = nil
	key := fmt.Sprint(role, " ", r.How, " ", r.Busy, " ", r.Fill, " ", r.Take)
	if role != "kit" { // a kit's drums have pitches of their own
		key += s.kept.parts[name].said
	}
	if p, had := s.kept.drums[key]; had {
		return p
	}
	p, _ := score.Score{Num: s.Score.Num, Den: s.Score.Den, Rules: []score.Rule{r}}.Play(name, w.part, "", 120)
	if s.kept.drums == nil {
		s.kept.drums = map[string]score.Part{}
	}
	s.kept.drums[key] = p
	return p
}

// tryNotes is how many notes are worked out to know what could be known only
// so: how many voices a chain has, and whether what is asked can be done.
const tryNotes = 1 << 14

// voices is how many notes at once the chain called name plays at the most,
// in any section. Only a section that could have more than are found already
// is worked out.
func (s *Set) voices(name string, w written, bpm float64) int {
	kinds, _ := s.askings(name)
	type could struct {
		a    asking
		most int
	}
	all := make([]could, len(kinds))
	for i, a := range kinds {
		all[i] = could{a, s.voicesUpTo(name, w, a)}
	}
	slices.SortStableFunc(all, func(a, b could) int { return b.most - a.most })
	n, tried := 1, 0
	for _, c := range all {
		if c.most <= n {
			break
		}
		if tried > tryNotes { // one that is not there after all is silent
			return c.most
		}
		tried += int(s.asks(name, w, c.a).notes) + 16
		n = max(n, s.play(name, w, c.a, bpm).voices)
	}
	return n
}

// voicesUpTo is the most voices the lines can have the chain play.
func (s *Set) voicesUpTo(name string, w written, a asking) int {
	own := w.part.Voices()
	n, whole, follow, arp := own, false, false, false
	var chords *score.Rule
	for i, r := range a.rules {
		switch r.Kind {
		case score.KindDrummer:
			s.keep.Lock()
			n = s.drummed(name, w, *r).Voices()
			s.keep.Unlock()
		case score.KindIn:
			if p, ok := s.stepsOf(r); ok {
				n = p.voices
			}
		case score.KindPattern:
			p, _ := s.stepsOf(r)
			n = p.voices
			if slices.ContainsFunc(a.rules, func(r *score.Rule) bool { return r.Kind == score.KindAbout && r.How == "len" }) {
				s.keep.Lock()
				n = s.patternPart(a.rules[i:]).Voices() // a note that is held while others are struck is a voice more
				s.keep.Unlock()
			}
		case score.KindChords:
			chords = r
		case score.KindFollow:
			follow, whole = true, r.How == "chords"
		case score.KindStrum:
			whole = whole || !follow
		case score.KindArp:
			arp = true
			if r.Step > 0 {
				n = 1
			}
		}
	}
	if whole && !arp && chords != nil {
		n = 0
		for _, c := range chords.Chords {
			notes := c.Chord.Notes
			if strings.Contains(c.Chord.Name, "/") { // the note under a slash is the bass's
				notes = notes[1:]
			}
			var pcs [12]bool
			k := 0
			for _, p := range notes {
				if !pcs[p%12] {
					pcs[p%12] = true
					k++
				}
			}
			n = max(n, k)
		}
	}
	return max(n, own)
}

// patternPart is the pattern whose lines rules begin with, made once. s.keep
// is held.
func (s *Set) patternPart(rules []*score.Rule) score.Part {
	if p, had := s.kept.patterns[rules[0]]; had {
		return p
	}
	sc := score.Score{Num: s.Score.Num, Den: s.Score.Den}
	for _, r := range rules {
		if r.Kind == score.KindPattern || r.Kind == score.KindAbout {
			sc.Rules = append(sc.Rules, *r)
		}
	}
	p, _ := sc.Pattern(rules[0].Names[0])
	if s.kept.patterns == nil {
		s.kept.patterns = map[*score.Rule]score.Part{}
	}
	s.kept.patterns[rules[0]] = p
	return p
}

// surely reports whether what the lines ask can be done, found without doing
// it. Where it is not, it may be all the same.
func (s *Set) surely(name string, w written, a asking) bool {
	low, high, beats, notes := 127, 1, w.part.Beats, len(w.part.Notes)
	for _, n := range w.part.Notes {
		if n.Ref != "" {
			return false
		}
		low, high = min(low, n.Pitch), max(high, n.Pitch)
	}
	if w.synth == "" {
		return false
	}
	bar := s.Bar()
	var in, chords, arp *score.Rule
	follows, pattern := false, false
	for _, r := range a.rules {
		switch r.Kind {
		case score.KindDrummer:
			switch role, _ := r.Drum(name); role {
			case "":
				continue
			case "kit":
				low, high = 1, 60 // about what a kit's drums are
			default:
				low = high // of its own notes, the highest
				if len(w.part.Notes) == 0 {
					low, high = 60, 60
				}
			}
			notes, beats = 0, float64(drummerBars(r))*bar
		case score.KindIn, score.KindPattern:
			if r.Kind == score.KindIn {
				in = r
				if (r.FromBar > 1 || r.Early > 0) && a.bars > score.MaxBars {
					return false
				}
				if r.Use != "" || r.Steps == nil {
					continue
				}
			}
			pattern = pattern || r.Kind == score.KindPattern
			p, ok := s.stepsOf(r)
			if !ok || p.ref {
				return false
			}
			low, high, notes, beats = p.low, p.high, p.notes, float64(max(1, r.Bars))*bar
		case score.KindChords:
			chords = r
		case score.KindFollow, score.KindStrum:
			follows = true
		case score.KindArp:
			follows, arp = true, r
		case score.KindSlide:
			if r.ToBar > 0 {
				return false
			}
		}
	}
	if in != nil {
		if in.Use != "" && !pattern || low <= high && (low+in.Up < 1 || high+in.Up > 127) {
			return false
		}
		beats /= in.Speed
	}
	if !follows {
		return true
	}
	if chords == nil || arp != nil && notes == 0 {
		return false
	}
	round := 0.0
	for _, c := range chords.Chords {
		round += c.Beats * bar
	}
	if arp != nil && arp.Step > 0 {
		beats = round
	}
	return roundTogether(beats, round) > 0
}

// stepsRead is what is written in a line's steps.
type stepsRead struct {
	voices, notes, low, high int
	ref                      bool // a note is picked as it plays
}

func (s *Set) stepsOf(r *score.Rule) (got stepsRead, ok bool) {
	if r.Steps == nil {
		return got, false
	}
	s.keep.Lock()
	defer s.keep.Unlock()
	got, had := s.kept.steps[r]
	if !had {
		got = readSteps(r)
		if s.kept.steps == nil {
			s.kept.steps = map[*score.Rule]stepsRead{}
		}
		s.kept.steps[r] = got
	}
	return got, true
}

// readSteps reads the steps of a line that was read, and so has steps that
// score.Steps takes.
func readSteps(r *score.Rule) stepsRead {
	got := stepsRead{low: 127, high: 1}
	for _, w := range r.Steps {
		voice := 0
		for i := 0; i < len(w); i++ {
			switch c := w[i]; {
			case c == '+':
				voice++
				continue
			case c == '~':
				got.ref = true
				i++ // its letter
				got.low = 0
			case c >= '0' && c <= '9':
				n := 0
				for ; i < len(w) && w[i] >= '0' && w[i] <= '9'; i++ {
					n = min(10*n+int(w[i]-'0'), 1000)
				}
				i--
				got.low, got.high = min(got.low, n), max(got.high, n)
			default:
				voice = 0
				continue
			}
			got.notes++
			got.voices = max(got.voices, voice+1)
			if i+1 >= len(w) || w[i+1] != '+' {
				voice = 0
			}
		}
	}
	return got
}

// The most a set's score may ask. A song of 128 sections and 34 chains, no
// two of its sections alike, is under each.
const (
	maxAsked = 7_000   // what the sections ask of the chains, each thing once
	maxPairs = 1 << 17 // and the chains, each in each section
	maxRuled = 1 << 16 // and the lines of each thing asked
	maxHeard = 12_000  // the notes that play in the fullest section
	maxPlay  = 1 << 13 // and those of one chain there
)

// What a set whose score is past them is told, by what there is too much of.
const (
	tooManyLines = "too many lines for so many sections, so every chain plays as it is written: use fewer"
	tooManyNotes = "the chords and patterns make too many notes, so every chain plays as it is written: shorten them"
	tooManyDrums = "the drummer makes too many notes, so every chain plays as it is written: fill every 8, or fewer drums"
)

// weigh finds what each section asks of each chain, and whether that is too
// much, before any note is worked out: why, and the line that asks the most
// ("": it is not).
func (s *Set) weigh(x *shapes) (why string, line int) {
	var sections []string // each name once
	seen := map[string]bool{}
	for _, sec := range s.sectionNames() {
		if !seen[sec] {
			seen[sec] = true
			sections = append(sections, sec)
		}
	}
	if len(x.shaped) == 0 {
		return "", 0
	}
	if len(x.shaped)*len(sections) > maxPairs {
		return tooManyLines, x.of[x.shaped[0]].about[0].Line
	}
	kinds, ruled, heard, drums := 0, 0, make([]float64, len(sections)), make([]float64, len(sections))
	for _, name := range x.shaped {
		of := x.of[name]
		w, err := s.part(name)
		which := map[askingKey]int{}
		var notes []asked
		of.kinds, of.first, of.of = nil, nil, make(map[string]int, len(sections))
		for i, sec := range sections {
			k, ask := s.asked(x, of, sec)
			n, had := which[k]
			if !had {
				if kinds++; kinds > maxAsked {
					return tooManyLines, of.about[0].Line
				}
				n = len(of.kinds)
				which[k] = n
				a := ask()
				if ruled += len(a.rules); ruled > maxRuled {
					return tooManyLines, of.about[0].Line
				}
				of.kinds, of.first = append(of.kinds, a), append(of.first, sec)
				if err == nil {
					notes = append(notes, s.asks(name, w, a))
				} else {
					notes = append(notes, asked{})
				}
			}
			of.of[sec] = n
			heard[i] += notes[n].notes
			if notes[n].drums {
				drums[i] += notes[n].notes
			}
			if notes[n].notes <= maxPlay && heard[i] <= maxHeard {
				continue
			}
			line = of.about[0].Line
			if len(of.kinds[n].rules) > 0 {
				line = of.kinds[n].rules[0].Line
			}
			if notes[n].drums && notes[n].notes > maxPlay || drums[i] > heard[i]/2 {
				return tooManyDrums, line
			}
			return tooManyNotes, line
		}
	}
	return "", 0
}

// asked is how much a chain plays in a section, before it is found.
type asked struct {
	notes float64 // the most it is at any step on the way
	drums bool    // it is a drummer's
}

// A drummer plays up to so many notes a beat: one drum, and a kit of them,
// which is counted for half as much again as it can play, since each of its
// drums is a voice of its own to be written.
const (
	drumNotes = 5
	kitNotes  = 12
)

// drummerBars is how many bars a drummer's part goes on for before it comes
// round.
func drummerBars(r *score.Rule) int {
	if r.Fill <= 0 {
		return 4
	}
	bars := r.Fill
	for bars < 4 {
		bars *= 2
	}
	return bars
}

// asks is how much the lines ask of the chain called name, written as w.
func (s *Set) asks(name string, w written, a asking) (out asked) {
	bar := s.Bar()
	notes, beats, most := float64(len(w.part.Notes)), max(w.part.Beats, 1e-6), 0.0
	over := func(long float64) { // gone round until so many beats have gone by
		if long > beats {
			notes, beats = notes*math.Ceil(long/beats), long
		}
	}
	defer func() { out.notes = max(most, notes, float64(len(w.part.Notes))) }()
	var in, arp, follow, strum, line *score.Rule
	chords, slides, toBar := 0.0, 0, 0
	for _, r := range a.rules {
		switch r.Kind {
		case score.KindDrummer:
			switch role, _ := r.Drum(name); role {
			case "":
				continue
			case "kit":
				notes = kitNotes
			default:
				notes = drumNotes
			}
			beats, out.drums = float64(drummerBars(r))*bar, true
			notes *= beats
		case score.KindIn:
			in = r
			if r.Use == "" && r.Steps != nil {
				p, _ := s.stepsOf(r)
				notes, beats, out.drums = float64(p.notes), bar, false
			}
		case score.KindPattern:
			p, _ := s.stepsOf(r)
			notes, beats, out.drums = float64(p.notes), float64(max(1, r.Bars))*bar, false
		case score.KindChords:
			line = r
			for _, c := range r.Chords {
				chords += c.Beats * bar
			}
		case score.KindFollow:
			follow = r
		case score.KindArp:
			arp = r
		case score.KindStrum:
			strum = r
		case score.KindSlide:
			slides, toBar = slides+1, max(toBar, r.ToBar)
		}
	}
	most = notes
	if in != nil && in.Speed > 0 {
		beats /= in.Speed
	}
	if (follow != nil || arp != nil || strum != nil) && line != nil {
		if arp != nil && arp.Step > 0 {
			notes, beats = chords/arp.Step, chords
		}
		together := roundTogether(beats, chords)
		if together == 0 { // they are not played (score.Play says so)
			return out
		}
		over(together)
		if arp == nil && (follow == nil || follow.How == "chords") {
			voices := 1
			for _, c := range line.Chords {
				voices = max(voices, len(c.Chord.Notes))
			}
			notes *= float64(voices)
		}
	}
	if toBar > 0 { // it is played out to the section's end, or to that bar
		if a.bars > 0 {
			toBar = a.bars
		}
		over(math.Ceil(float64(min(toBar, score.MaxBars))*bar/beats) * beats)
	}
	most = max(most, notes*float64(1+slides/4)) // each slide line is asked of each note
	if in != nil && (in.FromBar > 1 || in.Early > 0) && a.bars > 0 && a.bars <= score.MaxBars {
		over(float64(a.bars) * bar)
	}
	return out
}

// roundTogether is how many beats it takes parts of a and b beats to come
// round together, or 0 where that is longer than a part may be: as package
// score finds it.
func roundTogether(a, b float64) float64 {
	const tick = 48
	x, y := int(math.Round(a*tick)), int(math.Round(b*tick))
	if x <= 0 || y <= 0 {
		return 0
	}
	g, h := x, y
	for h > 0 {
		g, h = h, g%h
	}
	if n := float64(x/g*y) / tick; n <= score.MaxBars*score.BeatsPerBar {
		return n
	}
	return 0
}
