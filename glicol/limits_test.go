package glicol

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/plan"
)

const fourChains = "bass: seq 36 >> sawsynth 0.1 0.1\nkick: seq 60 >> bd 0.1\nsnare: seq 60 >> sn 0.1\nhat: seq 60 >> hh 0.1\n"

// lines is each, written so many times with %d the number of it, from 1.
func lines(n int, each string) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(strings.ReplaceAll(each, "%d", strconv.Itoa(i+1)))
	}
	return b.String()
}

// allThrough is a song with no two sections alike: each has chords of its
// own, and some of its chains notes of their own.
func allThrough(sections, chains int) string {
	r := rand.New(rand.NewPCG(1, 2))
	roots, kinds := strings.Fields("C Db D Eb E F Gb G Ab A Bb B"), []string{"", "m", "7", "m7", "maj7", "sus4", "m9"}
	notes := func() string {
		var w []string
		for range 16 {
			if r.IntN(5) < 3 {
				w = append(w, strconv.Itoa(48+r.IntN(36)))
			} else {
				w = append(w, "_")
			}
		}
		return strings.Join(w, " ")
	}
	var b strings.Builder
	b.WriteString("// swing 56\n// drummer house, busy 0.7, fill every 8\n")
	for s := range sections {
		fmt.Fprintf(&b, "// section s%d 8 bars: all\n// s%[1]d chords", s)
		for range 8 {
			b.WriteString(" " + roots[r.IntN(len(roots))] + kinds[r.IntN(len(kinds))])
		}
		b.WriteString("\n")
		for range 4 {
			fmt.Fprintf(&b, "// c%d in s%d: %s\n", r.IntN(chains-4), s, notes())
		}
	}
	for c := range chains - 4 {
		fmt.Fprintf(&b, "// c%d %s\nc%[1]d: seq %[3]s >> sawsynth 0.01 0.2\n", c, []string{"follows roots", "follows chords", "arp up 16ths 2 octaves", "follows tones", "slide 0.1 notes 2"}[c%5], notes())
	}
	return b.String() + "kick: seq 60 >> bd 0.1\nsnare: seq 60 >> sn 0.1\nhat: seq 60 >> hh 0.1\nperc: seq 60 >> hh 0.1\n"
}

// A song anyone would make is played with its chords, its patterns and its
// drummer, and what is too much is left out before it is worked out, with
// what there is too much of.
func TestLimitsForSections(t *testing.T) {
	long := "// pattern long: " + strings.Repeat("60 ", 3000) + "\n"
	follows := "// chords C F\n// bass follows chords\n"
	kits := "drums%d: seq 60 >> sp \\808bd\n// drums%d plays sfz drums\n"
	for name, c := range map[string]struct{ set, why string }{
		"a drummer in each section":        {fourChains + lines(1100, "// section s%d 1 bar: all\n// s%d drummer rock\n"), ""},
		"a pattern for each section":       {fourChains + lines(600, "// section s%d 1 bar: all\n// pattern p%d: 60\n// bass in s%d: p%d\n"), ""},
		"one long pattern in each section": {fourChains + long + lines(800, "// section s%d 1 bar: all\n// bass in s%d: long\n"), ""},
		"a pattern said again and again":   {fourChains + follows + "// section a 1 bar: all\n" + lines(700, "// pattern p: 60\n// pattern p vel 100\n// pattern p len 1\n// bass in a: p\n"), ""},
		"128 sections, 34 chains":          {allThrough(128, 34), ""},
		"a kit":                            {lines(1, kits) + "// drummer house, busy 1, fill every 32\n// section a 64 bars: all\n", ""},
		"six kits":                         {lines(6, kits) + "// drummer house, busy 1, fill every 32\n// section a 64 bars: all\n", ""},
		"twenty kits":                      {lines(20, kits) + "// drummer house, busy 1, fill every 32\n" + lines(16, "// section s%d 64 bars: all\n"), tooManyDrums},
		"a long pattern, played out":       {fourChains + long + lines(800, "// section s%d 64 bars: all\n// bass in s%d: long, from bar 2\n"), tooManyNotes},
		"notes that cannot come round":     {fourChains + long + "// chords C Am F G\n// bass follows chords\n" + lines(300, "// section s%d 1 bar: all\n// bass slide 0.1 in s%d\n// bass in s%d: long, speed 1.01\n"), ""},
		"slides on slides":                 {fourChains + follows + strings.Repeat("// bass slide 0.1 bars 1 to 64\n", 1500), tooManyNotes},
		"a drummer for each of the chains": {lines(700, "kick_%d: seq 60 >> bd 0.1\n// section s%d 1 bar: all\n// s%d drummer rock\n"), tooManyLines},
		"400 sections, 60 chains":          {allThrough(400, 60), tooManyLines},
	} {
		var was, now runtime.MemStats
		runtime.ReadMemStats(&was)
		s := read(c.set)
		why, line := s.shaping().tooMuch, s.shaping().at
		if why != c.why {
			t.Errorf("%s: %q, want %q", name, why, c.why)
		}
		if said := s.scoreMistakes(); c.why != "" && !reflect.DeepEqual(said, []Mistake{{line, c.why}}) || c.why != "" && (line < 1 || line > len(s.Lines) || !strings.HasPrefix(s.Lines[line-1], "//")) {
			t.Errorf("%s: it says %.300v", name, said)
		}
		if got := ScoreFor(c.set, s.sectionNames()[0], 120, 0, nil, 0).Code; (got == c.set) != (c.why != "") {
			t.Errorf("%s: its chains are shaped: %v", name, got != c.set)
		}
		runtime.ReadMemStats(&now)
		if mb := (now.TotalAlloc - was.TotalAlloc) >> 20; mb > 120 {
			t.Errorf("%s: working it out took %d MB", name, mb)
		}
	}
}

// longPlan is a plan of so many sections and parts.
func longPlan(sections, parts int) string {
	var b strings.Builder
	b.WriteString("title: Long\ntempo: 124\nkey: G minor\nswing: 54%\ndrummer: rock, busy 50%, fill every 8\n")
	chords := []string{"Gm Eb Cm D", "Bb F [Gm F] D", "Cm Ab Eb Bb", "Gm7 Cm9 F7 Bbmaj7"}
	for s := range sections {
		fmt.Fprintf(&b, "\nsection s%d %d bars\n  chords: %s\n  parts: kick snare hat clap", s, 4+4*(s%2), chords[s%4])
		for p := range parts - 4 {
			if (p+s)%4 > 0 {
				fmt.Fprintf(&b, " p%d", p)
			}
		}
		fmt.Fprintf(&b, "\n  p%d rhythm: x _ x _ x x _ x\n", (4-s%4)%4+1)
	}
	for i, drum := range []string{"kick", "snare", "hat", "clap"} {
		fmt.Fprintf(&b, "\npart %s\n  sound: sample %s\n", drum, []string{"808bd", "808sd", "808ch", "808clap"}[i])
	}
	for p := range parts - 4 {
		fmt.Fprintf(&b, "\npart p%d\n  job: %s\n  sound: %s\n  range: C3 to C6\n  notes: %s\n  length: 80%%\n  rhythm: x _ x _ _ x _ x | x _ _ x _ _ x _\n",
			p, []string{"bass", "pad", "keys", "lead"}[p%4], []string{"saw", "square", "triangle", "sine"}[p%4], []string{"roots", "chords", "arp up", "tones"}[p%4])
	}
	return b.String()
}

// The song a plan of 48 sections and 24 parts makes is played whole.
func TestALongPlanIsPlayedWhole(t *testing.T) {
	p, problems := plan.Read(longPlan(48, 24))
	if plan.Failed(problems) {
		t.Fatal(problems)
	}
	code, _, err := FromPlan(p)
	if err != nil {
		t.Fatal(err)
	}
	s := Parse(code)
	if why := s.shaping().tooMuch; why != "" || len(s.ShapedChains()) < 20 || len(s.Song.Sections) != 48 {
		t.Errorf("%d sections, %d chains shaped: %q", len(s.Song.Sections), len(s.ShapedChains()), why)
	}
}

// What a set made ready asks for is worked out once, and what a change to
// the set leaves as it was is not worked out again.
func TestASetIsWorkedOutOnce(t *testing.T) {
	code := allThrough(12, 14)
	ready := func(code string) lang.Readied {
		var tried []lang.Tried
		for {
			got := Conductor.Ready(lang.Asked{Set: code, Code: code, Section: "s0", BPM: 120}, tried)
			if got.Try == "" {
				return got.Readied
			}
			tried = append(tried, lang.Tried{Code: got.Try})
		}
	}
	playsRead.now, playsRead.was, playsRead.notes = nil, nil, 0
	r := ready(code)
	first := playsRead.notes
	if first == 0 {
		t.Fatal("nothing is counted")
	}
	Conductor.Steps(Conductor.Begun(r, 4), 120)
	Conductor.Variant(code, r, 2, 120, nil, 0)
	ready(code + "\n// and a word more")
	if playsRead.notes != first {
		t.Errorf("%d notes, and then %d more for the same", first, playsRead.notes-first)
	}
	// and a reader that was started again since gives the same
	was := Conductor.Steps(r, 120)
	scoreds = memo[lang.Readied, *Scored]{most: 6}
	if got := Conductor.Steps(r, 120); len(was) == 0 || !reflect.DeepEqual(got, was) {
		t.Error("a set made ready has other steps once what was kept of it is gone")
	}
}

// someLines is a small set with lines for the score of every kind, by
// chance.
func someLines(r *rand.Rand) string {
	var b strings.Builder
	pick := func(from ...string) string { return from[r.IntN(len(from))] }
	word := func() string { return pick("60", "_", "63", "67", "_55", "60_62", "72", "_", "48", "61+64", "120") }
	steps := func() string {
		w := []string{pick("60", "72")}
		for range r.IntN(8) {
			w = append(w, word())
		}
		return strings.Join(w, " ")
	}
	chords := func() string {
		return pick("Gm Eb Cm D", "Am F", "[Gm F] D C/E Bb", "Cmaj7*2 G7", "Dm", "Fm Db Ab Eb Bbm C", "C5 Cmaj9")
	}
	line := func(format string, a ...any) { fmt.Fprintf(&b, "// "+format+"\n", a...) }
	line(pick("time 4/4", "time 3/4", "time 6/8", "time 4/4"))
	if r.IntN(5) > 0 {
		line("chords %s", chords())
	}
	names := []string{"bass", "pad", "keys", "kick", "hat", "drums", "~kt", "choir"}
	var sections []string
	for i := range r.IntN(6) {
		sections = append(sections, fmt.Sprintf("s%d", i))
	}
	for i := range 2 {
		line("pattern p%d%s: %s", i, pick("", " 2 bars", " 3 bars"), steps())
		if r.IntN(2) == 0 {
			line("pattern p%d vel 100 %d", i, 1+r.IntN(120))
		}
		if r.IntN(2) == 0 {
			line("pattern p%d len 0.5 %s", i, pick("1", "2", "0.25"))
		}
	}
	drummer := func() string {
		return "drummer " + pick("house", "trap", "funk", "lofi") + pick("", ", busy 1", ", busy 0.6, fill every 4", ", fill every 8, take 2", ", kick ~kt")
	}
	if r.IntN(3) > 0 {
		line(drummer())
	}
	for _, sec := range sections {
		line("section %s %s bars: all", sec, pick("1", "2", "3", "8", "70"))
		if r.IntN(2) == 0 {
			line("%s chords %s", sec, chords())
		}
		if r.IntN(3) == 0 {
			line("%s key %+d", sec, r.IntN(12)-6)
		}
		if r.IntN(4) == 0 {
			line("%s %s", sec, drummer())
		}
	}
	in := func() string {
		if len(sections) == 0 || r.IntN(4) == 0 {
			return "all"
		}
		return strings.Join(sections[r.IntN(len(sections)):], " ")
	}
	for range 2 + r.IntN(9) {
		who := pick(names...) + pick("", "", " pad", " keys bass")
		switch r.IntN(8) {
		case 0:
			line("%s follows %s", who, pick("roots", "chords", "tones"))
		case 1:
			line("%s arp %s", who, pick("up", "down 16ths", "updown triplets", "up 8ths 2 octaves"))
		case 2:
			line("%s strum %s", who, pick("10ms", "30ms down", "20ms alternate"))
		case 3:
			line("%s slide %s", who, pick("0.1", "0.5 notes 1 3", "0.2 bars 2 to 3"))
		case 4:
			line("%s slide 0.3 in %s", who, pick(append(sections, "nowhere")...))
		default:
			line("%s in %s: %s%s", who, in(), pick("p0", "p1", "p2", steps(), steps()), pick("", ", up 5", ", down 12", ", up 12, double speed", ", half speed", ", from bar 2", ", stop 1 beats early"))
		}
	}
	b.WriteString("// drums plays sfz drums\n// choir plays voice\n// choir sings ah - oh\n")
	for _, name := range names {
		synth := " >> " + pick("bd 0.2", "sp \\808bd", "sawsynth 0.01 0.2", "sawsynth 0.01 0.2", "squsynth 0.1 0.4 >> lpf 800 1.0")
		if name == "~kt" {
			synth = ""
		}
		fmt.Fprintf(&b, "%s: %sseq %s%s\n", name, pick("", "", "speed 0.5 >> ", "speed 2.0 >> "), strings.ReplaceAll(steps(), "61+64", pick("61", "~a")), synth)
	}
	return b.String() + "~a: choose 60 63\n"
}

// What a chain plays in a section, how many voices it has in all of them,
// whether it can be done and how much it is are found without looking at
// every line, and most of them without working out the notes. They are what
// all the lines say, in every section.
func TestEverySectionPlaysWhatAllTheLinesSay(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	sure, plays, refused := 0, 0, 0
	for range 300 {
		code := someLines(r)
		s := Parse(code)
		if why := s.shaping().tooMuch; why != "" {
			t.Fatalf("%s\n%s", why, code)
		}
		for _, name := range s.ShapedChains() {
			w, err := s.part(name)
			if err != nil {
				t.Fatal(err)
			}
			most := 1
			for _, sec := range s.sectionNames() {
				own := w.part
				own.Notes = slices.Clone(own.Notes)
				want, why := s.Score.Play(name, own, sec, 97)
				got, whyNot := s.playIn(name, w, sec, 97)
				a := s.lines(name, sec)
				most = max(most, got.Voices())
				plays++
				if s.surely(name, w, a) {
					if sure++; whyNot != nil {
						t.Errorf("%s in %q surely can be played, and cannot: %v\n%s", name, sec, whyNot, code)
					}
				}
				if whyNot != nil {
					refused++
				}
				if n := s.asks(name, w, a).notes; float64(len(got.Notes)) > n {
					t.Errorf("%s in %q plays %d notes, and %g are counted\n%s", name, sec, len(got.Notes), n, code)
				}
				if s.drummers(name, sec) || w.synth == "" || strings.HasPrefix(w.synth, "bd") || whyNot != nil && why == nil {
					continue // they are struck, or moved, after the score has said what they play
				}
				if fmt.Sprint(why) != fmt.Sprint(whyNot) || why == nil && !reflect.DeepEqual(got, want) {
					t.Errorf("%s in %q: %v %v\nwant %v %v\n%s", name, sec, got, whyNot, want, why, code)
				}
			}
			if n := s.voices(name, w, 97); n != most {
				t.Errorf("%s has %d voices, and plays %d\n%s", name, n, most, code)
			}
		}
	}
	if sure < plays/2 || refused == 0 {
		t.Errorf("of %d, %d are sure and %d cannot be played: nothing much is tried", plays, sure, refused)
	}
}

// The lines that hold in a section shape a chain as all the set's lines do.
func TestTheLinesOfASectionShapeAsAllDo(t *testing.T) {
	code := fourChains + `keys: seq 60 _ 64 67 >> sawsynth 0.1 0.1
// section a 2 bars: all
// section b 4 bars: all
// section a 1 bar: all
// section c 8 bars: all
// a key +2
// chords C F
// b chords Gm7 | Dm
// keys follows chords
// keys arp up 16ths
// bass follows roots
// pattern hook: 60 62 _ 65
// pattern hook vel 100 50
// pattern hook: 48 _ 50
// keys in b c: hook, up 12
// keys in all: 60 61
// keys in c: hook, double speed, from bar 3
// drummer rock, fill every 2
// b drummer techno
// bass slide 0.1
// bass slide 0.3 notes 1 in b
// keys strum 30ms down
// bass in zzz: hook
// keys chords [
`
	s := Parse(code)
	for _, sec := range append(s.sectionNames(), "", "zzz", "none") {
		for _, name := range []string{"bass", "kick", "snare", "hat", "keys"} {
			w, err := s.part(name)
			if err != nil {
				t.Fatal(err)
			}
			all, whyAll := s.Score.Play(name, w.part, sec, 120)
			few := s.Score
			few.Rules = nil
			for _, r := range s.lines(name, sec).rules {
				one := *r
				one.Sections = nil
				few.Rules = append(few.Rules, one)
			}
			got, why := few.Play(name, w.part, sec, 120)
			if !reflect.DeepEqual(got, all) || fmt.Sprint(why) != fmt.Sprint(whyAll) {
				t.Errorf("%s in %q: %v %v\nwant %v %v", name, sec, got, why, all, whyAll)
			}
		}
	}
	if rules := s.lines("keys", "a").rules; len(rules) >= len(s.Score.Rules) {
		t.Errorf("%d lines shape keys in a, of %d: none is left out, and nothing is tried", len(rules), len(s.Score.Rules))
	}
}
