package glicol

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/CurtisD4q/susynth/kit/score"
	"github.com/CurtisD4q/susynth/kit/voice"
)

// What package score needs of a language, for Glicol: the notes a chain is
// written with, as a Part (part); a Part written as a seq (writeSeq); and
// a set with the parts its score lines shape written in their place, for
// Glicol to play (ScoreFor). Only Glicol is given that: the set keeps its
// lines, and each line of the code keeps its number.
//
//	// chords Am F
//	// pad follows chords
//	pad: seq 60 >> sawsynth 0.1 1 >> lpf 900 1
//
// is given as
//
//	pad: ~pad__s0v0 >> add ~pad__s0v1 >> add ~pad__s0v2 >> mul 0.577 >> lpf 900 1
//	~pad__s0v0: speed 0.5 >> seq 57 57 >> sawsynth 0.1 1
//	…
//
// A chain has the same voices all through a song, as many as its fullest
// chord in any section, so that Glicol's seqs go on from the start and stay
// on its clock to the sample: a section gives them other notes, turned so
// that their first is on the section's bar. The number after __s goes up
// when the set is run again with other voices: those are new to Glicol,
// and a seq new to it begins where it is taken in.

// written is a chain's notes, the synth they start, and what is after it.
// A ~chain that is a seq alone, for others to be struck by (~kt: seq 60 _),
// has no synth: a lower note of it strikes them softer.
type written struct {
	part  score.Part
	synth string
	after []string
}

// part reads the notes of the chain called name: one written seq … >>
// synth …, with speed before it or not. It is the one way a chain's notes
// are read to be worked on. What is given is shared: change nothing in it.
func (s *Set) part(name string) (written, error) {
	s.keep.Lock()
	defer s.keep.Unlock()
	got, had := s.kept.parts[name]
	if !had {
		got.w, got.err = s.readPart(name)
		got.said = partSaid(got.w.part)
		if s.kept.parts == nil {
			s.kept.parts = map[string]partRead{}
		}
		s.kept.parts[name] = got
	}
	return got.w, got.err
}

func (s *Set) readPart(name string) (written, error) {
	const how = "its line should start seq … >> sawsynth … (or another synth, a drum or sp), with speed before it or not"
	c, ok := s.Chain(name)
	if !ok {
		return written{}, fmt.Errorf("there is no chain called %s", name)
	}
	var body []string
	for _, l := range s.Lines[c.First-1 : c.Last] {
		body = append(body, stripComment(l))
	}
	_, nodes, _ := strings.Cut(strings.Join(body, " "), ":")
	speed, w := 1.0, written{}
	var steps []string
	for _, n := range strings.Split(nodes, ">>") {
		n = strings.Join(strings.Fields(strings.NewReplacer("|", " ", ";", " ").Replace(n)), " ")
		f := strings.Fields(n)
		switch {
		case len(f) == 0:
		case w.synth != "":
			w.after = append(w.after, n)
		case len(f) == 2 && f[0] == "speed" && steps == nil:
			v, err := Number(f[1])
			if err != nil || v <= 0 {
				return w, fmt.Errorf("its speed (%s) is not a number", f[1])
			}
			speed = v
		case len(f) > 1 && f[0] == "seq" && steps == nil:
			steps = f[1:]
		case steps != nil && playable[f[0]]:
			w.synth = n
		default:
			return w, fmt.Errorf("%s (%q is neither)", how, n)
		}
	}
	if w.synth == "" && (steps == nil || !strings.HasPrefix(name, "~")) {
		return w, fmt.Errorf("%s", how)
	}
	p, err := score.Steps(steps, s.Bar()/speed)
	if err != nil {
		return w, err
	}
	w.part = p
	return w, nil
}

// seqTidy is the most words a bar of a seq is written with before its
// notes are placed inside words instead.
const seqTidy = 32

// writeSeq is p as the nodes that play it: speed, if it is not a bar long,
// and a seq. It is the one way notes become Glicol. A seq plays one note
// at a time, so p is one voice. bar is a bar's beats.
func writeSeq(p score.Part, bar float64) string {
	head := ""
	if p.Beats != bar {
		sp := strconv.FormatFloat(bar/p.Beats, 'f', -1, 64)
		if !strings.Contains(sp, ".") {
			sp += ".0"
		}
		head = "speed " + sp + " >> "
	}
	if len(p.Notes) == 0 {
		return head + "seq _"
	}
	bars := p.Beats / bar
	steps, at := make([]Step, len(p.Notes)), make([]float64, len(p.Notes))
	for i, n := range p.Notes {
		text := n.Ref
		if text == "" {
			text = strconv.Itoa(n.Pitch)
		}
		steps[i] = Step{At: n.At / p.Beats, Note: n.Pitch, Span: Span{Text: text}}
		at[i] = steps[i].At
	}
	// the fewest words that have every note at the start of its own, or
	// sixteenths with the notes placed in them
	words := max(1, int(math.Round(4*p.Beats)))
	most := int(seqTidy * max(1, bars))
	used := make([]int, most+1) // the last n each word was used for
	for n := 1; n <= most; n++ {
		if !slices.ContainsFunc(at, func(a float64) bool {
			x := a * float64(n)
			k := int(math.Round(x))
			if math.Abs(x-float64(k)) > 1e-6*float64(n) || k >= n || k < 0 || used[k] == n {
				return true
			}
			used[k] = n
			return false
		}) {
			words = n
			break
		}
	}
	ws, _ := seqWords(steps, at, words)
	return head + "seq " + strings.Join(ws, " ")
}

// writeSped is writeSeq with its speed said even when it is 1: a seq that
// had another keeps it in Glicol when the speed node before it goes.
func writeSped(p score.Part, bar float64) string {
	if p.Beats == bar {
		return "speed 1.0 >> " + writeSeq(p, bar)
	}
	return writeSeq(p, bar)
}

var (
	scoredName = regexp.MustCompile(`^~([a-z][a-z0-9_]*?)__s[0-9]+v[0-9]+[a-z]?$`)
	// slidName is a chain slidVoice makes: its seqs move together or not
	// at all.
	slidName = regexp.MustCompile(`__s[0-9]+v[0-9]+[a-z]$`)
)

// scoredFor is the chain that name plays a voice of, where the score made
// it, or name.
func scoredFor(name string) string {
	if m := scoredName.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return name
}

// drumBy finds which drum the chain called name is to a score line
// (score.Rule.Drum). To a line that names no drums it is what its name
// says, found once.
func drumBy(name string) func(r *score.Rule) (role string, said bool) {
	plain, _ := score.Rule{Kind: score.KindDrummer}.Drum(name)
	return func(r *score.Rule) (string, bool) {
		if r.Kind == score.KindDrummer && len(r.Drums) == 0 {
			return plain, false
		}
		return r.Drum(name)
	}
}

// slid reports whether a slide line is about the chain called name.
func (s *Set) slid(name string) bool {
	return slices.ContainsFunc(s.about(name), func(r *score.Rule) bool { return r.Kind == score.KindSlide })
}

// playsInstrument reports whether a plug-in, a sampled instrument or the
// voice plays the chain's notes.
func (s *Set) playsInstrument(name string) bool {
	return slices.ContainsFunc(s.Plugs, func(u PlugUse) bool { return u.Part == name && !u.Effect })
}

// standsAside reports whether the chain called name is only a drummer's by
// its name, and is not one he can play: its sound is made some other way
// (~kick is mixed from others), or it is called drums and is no kit.
func (s *Set) standsAside(name string, about []*score.Rule) bool {
	kit, drum := false, drumBy(name)
	for _, r := range about {
		role, said := drum(r)
		if role == "" || said {
			return false
		}
		kit = role == "kit"
	}
	if _, err := s.part(name); err != nil {
		return true
	}
	return kit && !slices.ContainsFunc(s.Plugs, func(u PlugUse) bool { return u.Part == name && !u.Effect && !u.Voice })
}

// struck is p for a chain with no synth: how hard each note is played is
// how high it is, an octave for half.
func struck(p score.Part) score.Part {
	out := score.Part{Beats: p.Beats}
	for _, n := range p.Notes {
		if n.Level > 0 && n.Ref == "" {
			n.Pitch = max(1, n.Pitch+int(math.Round(12*math.Log2(n.Level))))
		}
		out.Notes = append(out.Notes, n)
	}
	return out
}

// slidVoice is one voice of a chain whose notes slide, in nodes of its own.
// Glicol's synths cannot bend a note, so the voice is what a synth is made
// of, an oscillator and an envelope, with its pitch worked out beside it:
//
//	~xn: seq …                        the notes
//	~xe: ~xn >> envperc A D           how loud
//	~xu, ~xd: seq … >> envperc 0.001 G   how far above and below the note
//	                                  a slide begins, falling to nothing
//	~xh: seq … >> mul 261.63          the note, said again as it slides
//	~xp: ~xh >> mul ~xr               and bent; ~xr is 1 + ~xu - ~xd
//	~x: saw ~xp >> mul ~xe
//
// An oscillator keeps the last pitch it was given, so a note that slides is
// first said a moment after it begins: until then it has the one before.
func (s *Set) slidVoice(nm string, p score.Part, synth, section string) []string {
	bar := s.Bar()
	f := strings.Fields(synth)
	attack, decay := 0.01, 0.1
	if len(f) == 3 {
		attack, _ = Number(f[1])
		decay, _ = Number(f[2])
	}
	base := middleC
	if !s.Fixed { // as sharp, and as short, as Glicol's synths are
		base *= sharp
		attack, decay = attack/sharp, decay/sharp
	}
	key := 0
	if i := s.Song.Index(section); i >= 0 {
		key = s.Song.Sections[i].Key
	}
	const every = 1.0 / 48 // beats between one saying of the pitch and the next
	glide := 0.1
	up, down, held := score.Part{Beats: p.Beats}, score.Part{Beats: p.Beats}, score.Part{Beats: p.Beats}
	for i, n := range p.Notes {
		if n.From == 0 || n.Glide <= 0 {
			held.Notes = append(held.Notes, score.Note{At: n.At, Pitch: n.Pitch})
			continue
		}
		next := n.At + p.Beats
		if i+1 < len(p.Notes) {
			next = p.Notes[i+1].At
		} else if len(p.Notes) > 0 {
			next = p.Notes[0].At + p.Beats
		}
		glide = n.Glide
		// the ratio the slide begins at is a height an envelope starts
		// from: the seq's note nearest it, near enough to a few cents
		r := math.Pow(2, float64(n.From-n.Pitch)/12) - 1
		at := score.Note{At: n.At, Pitch: max(1, min(127, 60+int(math.Round(12*math.Log2(math.Abs(r))))-key))}
		if r > 0 {
			up.Notes = append(up.Notes, at)
		} else {
			down.Notes = append(down.Notes, at)
		}
		for t := n.At + every; ; t += every {
			end := t >= n.At+n.Glide+every
			if t >= next-every/2 {
				break
			}
			held.Notes = append(held.Notes, score.Note{At: math.Mod(t, p.Beats), Pitch: n.Pitch})
			if end {
				break
			}
		}
	}
	sort.SliceStable(held.Notes, func(i, j int) bool { return held.Notes[i].At < held.Notes[j].At })
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', 5, 64) }
	sec := num(glide * 60 / max(1, s.slideBPM(section)))
	return []string{
		nm + "n: " + writeSped(p, bar),
		nm + "e: " + nm + "n >> envperc " + num(attack) + " " + num(decay),
		nm + "u: " + writeSped(up, bar) + " >> envperc 0.001 " + sec,
		nm + "d: " + writeSped(down, bar) + " >> envperc 0.001 " + sec + " >> mul -1.0",
		nm + "r: " + nm + "u >> add " + nm + "d >> add 1.0",
		nm + "h: " + writeSped(held, bar) + " >> mul " + num(base),
		nm + "p: " + nm + "h >> mul " + nm + "r",
		nm + ": " + map[string]string{"sawsynth": "saw", "squsynth": "squ", "trisynth": "tri"}[f[0]] + " " + nm + "p >> mul " + nm + "e",
	}
}

// sharp is how much sharp Glicol's synths play at the engine's rate: they
// count 44100 samples to a second (// glicol: fixed puts them right).
const sharp = 48000.0 / 44100

// slideBPM is the tempo slides are timed at in a section.
func (s *Set) slideBPM(section string) float64 {
	if i := s.Song.Index(section); i >= 0 && s.Song.Sections[i].Tempo > 0 {
		return s.Song.Sections[i].Tempo
	}
	if s.Tempo > 0 {
		return s.Tempo
	}
	return 120
}

// keyless reports whether a section's key leaves what synth plays as it is.
func keyless(synth string) bool {
	node, _, _ := strings.Cut(synth, " ")
	return node == "bd" || node == "sn" || node == "hh" || node == "sp"
}

// Scored is a set as Glicol plays it in a section.
type Scored struct {
	Code    string
	Section string
	// At is the beat the section begins on, for its parts to begin there.
	At float64
	// Key is how many semitones the section moves the notes, once they are
	// Glicol's (Keyed).
	Key    int
	chains map[string]scoredChain
	set    string // the set as it is written, and the tempo: what the chains' parts are found from
	bpm    float64
}

type scoredChain struct {
	fresh int      // the number its voices are named with
	born  float64  // the beat its seqs began on
	turn  float64  // how many beats part is turned by, for its first note to be on the section's bar
	names []string // the chain each voice is on, in order
	seqs  []string // the chain whose seq has each voice's notes
	still bool     // what plays it has no key: a drum of Glicol's, or a sample
	part  score.Part
}

// ScoreFor is code with every chain its score lines shape written as it
// plays in section ("": the set has none, or none plays) from beat at, at
// bpm. was is what Glicol plays now, whose seqs go on (nil: they all begin
// on beat at). now is the beat from which a chain with other voices than
// it had begins.
func ScoreFor(code, section string, bpm, at float64, was *Scored, now float64) *Scored {
	s := Parse(code)
	out := &Scored{Code: code, Section: section, At: at, set: code, bpm: bpm}
	shaped := s.ShapedChains()
	if len(shaped) == 0 {
		return out
	}
	out.chains = map[string]scoredChain{}
	r := s.Rewrite()
	var added []string
	for _, name := range shaped {
		w, err := s.part(name)
		if err != nil {
			continue // said by scoreMistakes; it plays as it is written
		}
		slid := s.slid(name) && synthNode.MatchString(w.synth) && !strings.HasPrefix(w.synth, "psynth")
		p, _ := s.playIn(name, w, section, bpm)
		n := s.voices(name, w, bpm)
		sc := scoredChain{born: at, still: keyless(w.synth)}
		stem := "~" + strings.TrimPrefix(name, "~") + "__s"
		nameThem := func() {
			sc.names = nil
			for v := range n {
				sc.names = append(sc.names, stem+strconv.Itoa(sc.fresh)+"v"+strconv.Itoa(v))
			}
			if n == 1 && !slid {
				sc.names = []string{name} // the chain itself
			}
			sc.seqs = sc.names
			if slid {
				sc.seqs = nil
				for _, nm := range sc.names {
					sc.seqs = append(sc.seqs, nm+"n")
				}
			}
		}
		if was != nil {
			sc.born = now
			b, had := was.chains[name]
			if had {
				sc.fresh = b.fresh
			}
			nameThem()
			switch {
			case had && slices.Equal(b.names, sc.names):
				sc.born = b.born
			case had:
				sc.fresh++
			}
		}
		nameThem()
		sc.turn = at - sc.born
		sc.part = turned(p, sc.turn)
		voice := voicesOf(sc.part, n)
		line := name + ": "
		if n == 1 && !slid {
			line += writeSped(voice[0], s.Bar())
			if w.synth != "" {
				line += " >> " + w.synth
			}
		} else {
			for v, nm := range sc.names {
				if slid {
					added = append(added, s.slidVoice(nm, voice[v], w.synth, section)...)
				} else {
					added = append(added, nm+": "+writeSped(voice[v], s.Bar())+" >> "+w.synth)
				}
				if v > 0 {
					line += " >> add "
				}
				line += nm
			}
			// a chord as loud as a note
			if n > 1 {
				line += " >> mul " + strconv.FormatFloat(1/math.Sqrt(float64(max(1, p.Voices()))), 'f', 3, 64)
			}
		}
		for _, a := range w.after {
			line += " >> " + a
		}
		c, _ := s.Chain(name)
		r.SetLine(c.First, line)
		for l := c.First + 1; l <= c.Last; l++ {
			r.SetLine(l, "")
		}
		out.chains[name] = sc
	}
	for _, c := range s.Said(KindScore) {
		r.SetLine(c.Line, "//") // done: not to be done again
	}
	if len(added) > 0 {
		r.Append(false, strings.Join(added, "\n"))
	}
	out.Code = r.Text()
	return out
}

// scoreFor is ScoreFor, or what it gave the last time it was asked the
// same: change nothing in it.
func scoreFor(code, section string, bpm, at float64, was *Scored, now float64) *Scored {
	return scoredFors.of(scoreAsked{code, section, bpm, at, now, was}, func() *Scored { return ScoreFor(code, section, bpm, at, was, now) })
}

type scoreAsked struct {
	code, section string
	bpm, at, now  float64
	was           *Scored
}

var scoredFors = memo[scoreAsked, *Scored]{most: 4}

// Begun is the scored set with the beat everything of it began on, for one
// made before that was known. It is a copy: what plays may be reading c.
func (c *Scored) Begun(beat float64) *Scored {
	out := *c
	out.At, out.chains = beat, maps.Clone(c.chains)
	for name, sc := range out.chains {
		sc.born = beat
		out.chains[name] = sc
	}
	return &out
}

// Fresh reports whether the scored set has chains with other voices than
// was gives them, so that Glicol should take it in on a bar line for them
// to begin there.
func (c *Scored) Fresh(was *Scored) bool {
	for name, sc := range c.chains {
		if b, had := was.chains[name]; !had && len(sc.names) > 1 || had && !slices.Equal(b.names, sc.names) {
			return true
		}
	}
	return false
}

// Steps are the steps of the set's chains as Set.steps gives them, and
// for a chain the score shapes the notes of all its voices, each with what
// the set says of its hit: the notes of a chord are one note to vel and
// len. They light the chain's name, as no one place is where they are
// written.
func (c *Scored) Steps(bpm float64) map[string]Steps {
	s := Parse(c.Code)
	all := s.steps(bpm)
	if c.Key != 0 {
		// the notes as the section's key has them, where they are written
		if keyed, why := Keyed(c.Code, c.Key); why == "" {
			moved := Parse(keyed).steps(bpm)
			for name, st := range all {
				to := moved[name].Steps
				if len(to) != len(st.Steps) {
					continue
				}
				st.Steps = slices.Clone(st.Steps)
				for i := range to {
					st.Steps[i].Note = to[i].Note
				}
				all[name] = st
			}
		}
	}
	if len(c.chains) == 0 {
		return all
	}
	seqs := map[string]seqNode{}
	for _, q := range s.seqs() {
		seqs[q.chain] = q
	}
	note := func(n score.Note, still bool) int {
		if n.Pitch == 0 || still {
			return n.Pitch // 0: picked as it plays
		}
		return n.Pitch + c.Key
	}
	for name, sc := range c.chains {
		if strings.HasPrefix(name, "~") {
			continue // not heard by itself: what it strikes has its steps
		}
		st := Steps{Name: all[name].Name, Speed: s.Bar() / sc.part.Beats, Fresh: sc.fresh + 1}
		vel, length, g := s.Vels[name], s.Lens[name], s.GrooveOf(name)
		st.Steps = make([]Step, 0, len(sc.part.Notes))
		voice := voicesOf(sc.part, len(sc.seqs))
		for v, on := range sc.seqs {
			q, ok := seqs[on]
			notes := voice[v].Notes
			if !ok || len(q.steps) != len(notes) {
				continue
			}
			_, at, _ := s.played(q, bpm)
			for i, n := range notes {
				x := Step{At: at[i], Note: note(n, sc.still), Span: st.Name, Beats: n.Len, Level: n.Level, Word: n.Word, Glide: n.Glide}
				if n.From > 0 {
					x.From = n.From + x.Note - n.Pitch
				}
				if len(vel) > 0 {
					x.Level = vel[n.Hit%len(vel)]
				}
				if g.HumanLevel > 0 {
					if x.Level == 0 {
						x.Level = 1
					}
					x.Level *= 1 - g.HumanLevel/100*chance(name, n.Hit, "level")
				}
				if len(length) > 0 {
					x.Beats = length[n.Hit%len(length)]
				}
				st.Steps = append(st.Steps, x)
			}
		}
		if len(st.Steps) == 0 {
			st.Steps = nil
		}
		slices.SortStableFunc(st.Steps, func(a, b Step) int { return cmp.Compare(a.At, b.At) })
		all[name] = st
	}
	return all
}

// turned is score.Part.Turned, but p itself where nothing of it is moved: a
// long part is then kept once, and not again for each time it is asked for.
func turned(p score.Part, beats float64) score.Part {
	if beats == 0 && !slices.ContainsFunc(p.Notes, func(n score.Note) bool {
		return math.Mod(math.Mod(n.At, p.Beats)+p.Beats, p.Beats) != n.At || p.Beats-n.At < 1e-9
	}) {
		return p
	}
	return p.Turned(beats)
}

// voicesOf is p in its first n voices, each as score.Part.Voice has it. It
// may share p's notes: change nothing in it.
func voicesOf(p score.Part, n int) []score.Part {
	early := func(a, b score.Note) int { return cmp.Compare(a.At, b.At) }
	if n == 1 && slices.IsSortedFunc(p.Notes, early) && !slices.ContainsFunc(p.Notes, func(n score.Note) bool { return n.Voice > 0 }) {
		return []score.Part{p}
	}
	out := make([]score.Part, n)
	for v := range out {
		out[v].Beats = p.Beats
	}
	if n == 1 {
		out[0].Notes = make([]score.Note, 0, len(p.Notes))
	}
	for _, x := range p.Notes {
		if x.Voice < n {
			out[x.Voice].Notes = append(out[x.Voice].Notes, x)
		}
	}
	for v := range out {
		slices.SortStableFunc(out[v].Notes, early)
	}
	return out
}

// pitchNotes is how many notes are worked out to find a chain's pitches: they
// are asked for so that a voice has sung them before they are played.
const pitchNotes = 1 << 16

// Pitches are the notes chain name plays in any section of code, each
// once: those it is written with, or those the score gives it.
func Pitches(code, name string) []int {
	s := Parse(code)
	w, err := s.part(name)
	if err != nil || len(s.about(name)) == 0 {
		return SeqNotes(code, name)
	}
	var out []int
	kinds, _ := s.askings(name)
	tried := 0
	for _, a := range kinds {
		if tried += int(s.asks(name, w, a).notes) + 16; tried > pitchNotes {
			break
		}
		for _, n := range s.play(name, w, a, 120).pitches {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

// sectionNames are the song's sections, or one of no name for a set with
// none.
func (s *Set) sectionNames() []string {
	if len(s.Song.Sections) == 0 {
		return []string{""}
	}
	var out []string
	for _, sec := range s.Song.Sections {
		out = append(out, sec.Name)
	}
	return out
}

// Sings are the words the set gives chain to sing, one a note, or none.
func Sings(code, chain string) []string {
	var out []string
	for _, r := range Parse(code).about(chain) {
		if r.Kind == score.KindSings {
			out = score.Sung(r.Words)
		}
	}
	return out
}

// scoreMistakes are the score lines that cannot be done: only those about
// chains the set has, as the rest may be someone's own words.
func (s *Set) scoreMistakes() []Mistake {
	var out []Mistake
	say := func(line int, format string, a ...any) {
		out = append(out, Mistake{line, fmt.Sprintf(format, a...)})
	}
	used := false
	if x := s.shaping(); x.tooMuch != "" {
		return []Mistake{{x.at, x.tooMuch}}
	}
	shaped := s.ShapedChains()
	for _, name := range shaped {
		if w, err := s.part(name); err == nil && s.slid(name) && !synthNode.MatchString(w.synth) && !s.playsInstrument(name) {
			for _, r := range s.about(name) {
				if r.Kind == score.KindSlide {
					say(r.Line, "// %s: %s has no pitch to slide (a synth has, a plug-in, a sampled instrument or the voice; not a drum or sp)", r.Text, name)
				}
			}
		}
	}
	patterns := map[string]bool{}
	for _, r := range s.Score.Rules {
		if r.Kind == score.KindPattern && r.Err == "" {
			patterns[r.Names[0]] = true
		}
	}
	for _, r := range s.Score.Rules {
		known := 0
		for _, n := range r.Names {
			if s.has(n) {
				known++
			}
		}
		about := r.Kind == score.KindPattern || r.Kind == score.KindAbout || r.Kind == score.KindChords || r.Kind == score.KindDrummer || known > 0
		if !about || r.Kind == score.KindSings && !s.sings(r.Names[0]) {
			continue
		}
		if (r.Kind == score.KindChords || r.Kind == score.KindDrummer) && len(r.Sections) > 0 && r.Err != "" && s.Song.Index(r.Sections[0]) < 0 {
			continue // // the chords come in late
		}
		if r.Err != "" {
			say(r.Line, "// %s is not read: %s", r.Text, r.Err)
			continue
		}
		if r.Kind == score.KindAbout {
			if !patterns[r.Names[0]] {
				say(r.Line, "// %s: there is no pattern called %s", r.Text, r.Names[0])
			}
			continue
		}
		if r.Kind != score.KindPattern && r.Kind != score.KindChords {
			used = true
			for _, n := range r.Names {
				if !s.has(n) {
					say(r.Line, "// %s: there is no chain called %s", r.Text, n)
				}
			}
		}
		for _, sec := range r.Sections {
			if s.Song.Index(sec) < 0 {
				say(r.Line, "// %s: the song has no section called %s", r.Text, sec)
			}
		}
		if r.Kind == score.KindDrummer {
			none := true
			for _, name := range shaped {
				if role, _ := r.Drum(name); role != "" {
					none = false
					break
				}
			}
			for name := range r.Drums {
				if !s.has(name) {
					say(r.Line, "// %s: there is no chain called %s", r.Text, name)
				}
			}
			if none {
				say(r.Line, "// %s: the drummer finds no drums: a chain is one by its name (kick, snare, clap, hat, openhat, perc, or drums for a kit an instrument plays) and starts seq … >> a synth, a drum or sp; or name its seq, as in kick ~kt", r.Text)
			}
		}
		if r.Kind == score.KindSings {
			for _, w := range r.Words {
				if w != "-" && !voice.IsVowel(w) {
					say(r.Line, "// %s: %s is not a vowel the voice sings (ah eh ee oh oo, or - to hold the one before)", r.Text, w)
				}
			}
		}
	}
	if !used {
		return out
	}
	for _, name := range shaped {
		about := s.about(name)
		if len(about) == 0 {
			continue
		}
		line := about[0].Line
		w, err := s.part(name)
		if err != nil {
			say(line, "%s cannot be shaped by the score, so it plays as it is written: %v", name, err)
			continue
		}
		said := map[string]bool{}
		kinds, first := s.askings(name)
		tried := 0
		for i, a := range kinds {
			if s.surely(name, w, a) || tried > tryNotes {
				continue
			}
			tried += int(s.asks(name, w, a).notes) + 16
			err, sec := s.play(name, w, a, 120).err, first[i]
			if err != nil && !said[err.Error()] {
				said[err.Error()] = true
				in := ""
				if sec != "" {
					in = " in " + sec
				}
				say(line, "%s plays as it is written%s: %v", name, in, err)
			}
		}
	}
	return out
}

// sings reports whether chain plays the built-in voice.
func (s *Set) sings(chain string) bool {
	return slices.ContainsFunc(s.Plugs, func(u PlugUse) bool { return u.Voice && u.Part == chain })
}

// SlideNotes has the notes written on line from column from to column to
// (in runes, from 0) slide, or, where they all do already, not: it writes
// the chain's slide line that names them (// bass slide 0.1 notes 2 3). With
// no note there, it is the whole chain that slides, or not. said is what
// it did.
func (r *Rewrite) SlideNotes(line, from, to int) (said string, ok bool) {
	s := r.set
	c, in := s.ChainAt(line)
	if !in {
		return "put the cursor on a chain, or select notes in it, for them to slide", false
	}
	var picked []int
	for i, st := range s.steps(0)[c.Name].Steps {
		if st.Span.Line == line && st.Span.From <= to && st.Span.To >= from && (from == to || st.Span.From < to && st.Span.To > from) {
			picked = append(picked, i+1)
		}
	}
	// the slide line this writes: one about this chain alone, everywhere,
	// that names notes as asked for, or none
	var line0 *score.Rule
	for i, x := range s.Score.Rules {
		if x.Kind == score.KindSlide && x.Err == "" && slices.Equal(x.Names, []string{c.Name}) && len(x.Sections) == 0 && x.ToBar == 0 && (len(x.Notes) > 0) == (len(picked) > 0) {
			line0 = &s.Score.Rules[i]
		}
	}
	glide, notes := 0.1, picked
	if line0 != nil {
		glide = line0.Glide
		had := 0
		for _, n := range picked {
			if slices.Contains(line0.Notes, n) {
				had++
			}
		}
		notes = slices.Clone(line0.Notes)
		if had == len(picked) { // they slide already: no longer
			notes = slices.DeleteFunc(notes, func(n int) bool { return slices.Contains(picked, n) })
			if len(notes) == 0 {
				r.Delete(line0.Line)
				return c.Name + ": no slide", true
			}
		} else {
			notes = append(notes, picked...)
			slices.Sort(notes)
			notes = slices.Compact(notes)
		}
	}
	text := "// " + c.Name + " slide " + strconv.FormatFloat(glide, 'f', -1, 64)
	if len(notes) > 0 {
		text += " notes"
		for _, n := range notes {
			text += " " + strconv.Itoa(n)
		}
	}
	if line0 != nil {
		r.SetLine(line0.Line, text)
	} else {
		r.AboveChain(c.Name, text)
	}
	if len(notes) == 0 {
		return c.Name + ": every note slides from the one before", true
	}
	return c.Name + ": " + strings.TrimPrefix(text[strings.Index(text, " notes"):], " ") + " slide from the one before", true
}
