package glicol

import (
	"math"
	"regexp"
	"strings"
	"testing"
)

const eighths = "hat: seq 60 61 62 63 64 65 66 67 >> hh 0.03\n"

func TestWhatASetSaysOfItsGroove(t *testing.T) {
	s := Parse("// swing 60\n// hat swing 66.7 16\n// humanise 8 level 20\n// pad humanize 0\n// kick swing 50\n" +
		"// lead vel 127 - 64\n// lead len 0.5 - 2\n" + eighths + "pad: seq 60 >> sawsynth 0.1 0.1\nkick: seq 60 60 >> bd 0.1\nlead: seq 60 62 64 65 >> sawsynth 0.1 0.1\n")
	if len(s.Mistakes()) != 0 {
		t.Fatalf("mistakes: %+v", s.Mistakes())
	}
	for name, want := range map[string]Groove{
		"hat":  {Swing: 66.7, Unit: 16, Human: 8, HumanLevel: 20},
		"pad":  {Swing: 60, Unit: 8, Human: 0, HumanLevel: 0},
		"kick": {Swing: 50, Unit: 8, Human: 8, HumanLevel: 20},
		"lead": {Swing: 60, Unit: 8, Human: 8, HumanLevel: 20},
		"nope": {Swing: 60, Unit: 8, Human: 8, HumanLevel: 20},
	} {
		if got := s.GrooveOf(name); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	if v := s.Vels["lead"]; len(v) != 3 || v[0] != 1 || v[1] != 0 || math.Abs(v[2]-64.0/127) > 1e-9 {
		t.Errorf("vel: %v", v)
	}
	if l := s.Lens["lead"]; len(l) != 3 || l[0] != 0.5 || l[1] != 0 || l[2] != 2 {
		t.Errorf("len: %v", l)
	}
	if g := Parse(eighths).GrooveOf("hat"); !g.Straight() || g.Swing != 50 {
		t.Errorf("a set that says nothing: %+v", g)
	}
	for line, why := range map[string]string{
		"// swing 40":                   "swing is from 50",
		"// swing 80":                   "swing is from 50",
		"// swing 60 12":                "swing reads // swing 58",
		"// nope swing 60":              "swing: the code has no chain called nope",
		"// humanise 80":                "up to 50 ms off",
		"// humanise 8 level 90":        "up to 50% quieter",
		"// hat vel 127 200":            "a level is from 1 to 127",
		"// hat vel 0":                  "a level is from 1 to 127",
		"// hat vel loud":               "", // only words
		"// hat vel 12o":                "a chain's levels read",
		"// hat len 0":                  "a length is from 1/64",
		"// hat len 100":                "a length is from 1/64",
		"// nope vel 100":               "vel: the code has no chain called nope",
		"// ~lfo vel 100":               "is not heard by itself",
		"// pad vel 100":                "pad has no one seq",
		"// hat swign 60":               "did you mean // hat swing 60?",
		"// swnig 60":                   "did you mean // swing 60?",
		"// Humanise 5":                 "did you mean // humanise 5?",
		"// hat swing gently, as it is": "",
		"// swing low, sweet chariot":   "",
	} {
		ms := Parse(line + "\n" + eighths + "pad: saw 110\n~lfo: sin 1\n").Mistakes()
		if why == "" && len(ms) != 0 || why != "" && (len(ms) != 1 || !strings.Contains(ms[0].Text, why)) {
			t.Errorf("%q: %+v, want %q", line, ms, why)
		}
	}
}

func at(t *testing.T, code string, bpm float64, chain string) []float64 {
	t.Helper()
	st, ok := SeqStepsAt(code, bpm)[chain]
	if !ok {
		t.Fatalf("no chain %s", chain)
	}
	var out []float64
	for _, s := range st.Steps {
		out = append(out, s.At)
	}
	return out
}

// Swing moves the second of each pair late, by the share asked for, and
// leaves the first where it is.
func TestSwingMovesTheOffBeats(t *testing.T) {
	got := at(t, "// swing 75\n"+eighths, 120, "hat")
	for i, a := range got {
		want := float64(i) / 8
		if i%2 == 1 {
			want = (float64(i-1) + 1.5) / 8
		}
		if math.Abs(a-want) > 1e-9 {
			t.Errorf("eighth %d is at %.4f, want %.4f", i, a, want)
		}
	}
	// 66.67: a triplet's shuffle, to within what a step can be cut to
	got = at(t, "// swing 66.67\n"+eighths, 120, "hat")
	if math.Abs(got[1]-(4.0/3)/8) > 1.0/256/8+1e-9 || got[0] != 0 || got[2] != 0.25 {
		t.Errorf("a shuffle: %v", got)
	}
	// sixteenths swung: eighths are all on the first of a pair, and stay
	got = at(t, "// swing 70 16\n"+eighths, 120, "hat")
	for i, a := range got {
		if math.Abs(a-float64(i)/8) > 1e-9 {
			t.Errorf("eighths under a swing of sixteenths: %v", got)
		}
	}
	// a seq of sixteen, at twice the speed, with notes that share a step
	code := "// swing 60 16\nhat: speed 2.0 >> seq 60 61 60_61 _62 60 61 60 61 >> hh 0.03\n"
	got = at(t, code, 120, "hat")
	want := []float64{0, 0.15, 0.25, 0.35, 0.45, 0.5, 0.65, 0.75, 0.9}
	for i := range want {
		if len(got) != len(want) || math.Abs(got[i]-want[i]) > 1e-9 {
			t.Fatalf("at twice the speed: %v, want %v", got, want)
		}
	}
	// what cannot be swung plays straight, and says why
	for code, why := range map[string]string{
		"// swing 60\nhat: speed 8.0 >> seq 60 61 >> hh 0.03\n":             "does not hold a whole number of pairs of 8ths",
		"// swing 60\nhat: speed 3.0 >> seq 60 61 >> hh 0.03\n":             "does not hold a whole number",
		"// swing 60\nhat: speed ~s >> seq 60 61 >> hh 0.03\n~s: sig 1.0\n": "a speed that is not a number",
	} {
		s := Parse(code)
		if len(s.Mistakes()) != 1 || !strings.Contains(s.Mistakes()[0].Text, why) || Grooved(code, 120) != code {
			t.Errorf("%q: %+v", code, s.Mistakes())
		}
	}
}

var grooveComment = regexp.MustCompile(`(?m)^// .*(swing|humani[sz]e).*\n`)

// What is given to Glicol plays each note where the steps say it is: the
// seq written anew, read as Glicol reads it, has the same notes at the
// same places; and every line keeps its number.
func TestTheSeqGivenToGlicolIsTheStepsPlayed(t *testing.T) {
	for _, code := range []string{
		"// swing 58\n" + eighths,
		"// swing 66.67 16\nhat: seq 60 61 62 63 64 65 66 67 60 61 62 63 64 65 66 67 >> hh 0.03\n",
		"// swing 62\n// humanise 12\n" + eighths + "bass: seq 36 _ _36 ~a 39 _ 34_36 _ >> sawsynth 0.01 0.2\n  >> mul 0.3\n~a: choose 41 43\n",
		"// humanise 30\nhat: seq 60 60 60 60 60 60 60 60 60 60 60 60 60 60 60 60 >> hh 0.03\n",
		"// lead humanise 20\nlead: speed 0.5 >> seq 60_62_64 65 >> sawsynth 0.01 0.1\nkick: seq 60 60 60 60 >> bd 0.1\n",
		"// swing 70\nx: seq 60 >> sawsynth 0.01 0.1 // one note\ny: seq 60 61 // a comment\n  >> hh 0.1\n",
	} {
		for _, bpm := range []float64{60, 120, 174} {
			given := Grooved(code, bpm)
			if strings.Count(given, "\n") != strings.Count(code, "\n") {
				t.Fatalf("%q: the lines are not the lines written:\n%s", code, given)
			}
			want := SeqStepsAt(code, bpm)
			got := SeqSteps(grooveComment.ReplaceAllString(given, "//\n"))
			for name, w := range want {
				g := got[name]
				if len(g.Steps) != len(w.Steps) {
					t.Fatalf("%q at %v, %s: %d notes given, %d written\n%s", code, bpm, name, len(g.Steps), len(w.Steps), given)
				}
				// given, they are in the order they are played; written, as written
				for _, ws := range w.Steps {
					found := false
					for _, gs := range g.Steps {
						if gs.Span.Text == ws.Span.Text && math.Abs(gs.At-ws.At) < 1e-9 {
							found = true
						}
					}
					if !found {
						t.Errorf("%q at %v, %s: %s is to be at %.5f, and is not given there:\n%s", code, bpm, name, ws.Span.Text, ws.At, given)
					}
				}
			}
			if ms := Parse(given).Mistakes(); len(ms) != 0 {
				t.Errorf("%q: what is given has mistakes: %+v", code, ms)
			}
		}
	}
	// a set that moves nothing is given as it is, to the letter
	for _, code := range []string{band, eighths, "// swing 50\n" + eighths, "// humanise 0\n" + eighths, "// kick swing 60\n" + eighths + "kick: saw 1\n"} {
		if Grooved(code, 120) != code {
			t.Errorf("%q was changed", code)
		}
	}
}

// A humanised note is a little off, never more than asked, and off by the
// same each time; in milliseconds, whatever the tempo.
func TestHumanisedNotesAreALittleOff(t *testing.T) {
	code := "// humanise 10\n" + eighths
	for _, bpm := range []float64{60, 120, 180} {
		got := at(t, code, bpm, "hat")
		bar := 240 / bpm * 1000 // ms
		moved := 0
		for i, a := range got {
			d := a - float64(i)/8
			if d > 0.5 {
				d--
			}
			if math.Abs(d*bar) > 10+bar/8/256+0.01 {
				t.Errorf("at %v, note %d is %.2f ms off", bpm, i, d*bar)
			}
			if math.Abs(d*bar) > 0.5 {
				moved++
			}
		}
		if moved < 5 {
			t.Errorf("at %v only %d of 8 notes are moved: %v", bpm, moved, got)
		}
		again := at(t, code, bpm, "hat")
		for i := range got {
			if got[i] != again[i] {
				t.Error("not the same each time")
			}
		}
	}
}

// vel and len go with the chain's notes in turn, round again, and
// humanise makes each a little quieter.
func TestEachNoteHasItsLevelAndLength(t *testing.T) {
	st := SeqSteps("// lead vel 127 - 64\n// lead len 0.5 2\nlead: seq 60 _ 62 64 65 67 >> sawsynth 0.01 0.1\nplain: seq 60 62 >> sawsynth 0.01 0.1\n")
	lead := st["lead"].Steps
	wantLevel := []float64{1, 0, 64.0 / 127, 1, 0}
	wantBeats := []float64{0.5, 2, 0.5, 2, 0.5}
	for i := range wantLevel {
		if len(lead) != 5 || math.Abs(lead[i].Level-wantLevel[i]) > 1e-9 || lead[i].Beats != wantBeats[i] {
			t.Fatalf("lead: %+v", lead)
		}
	}
	for _, p := range st["plain"].Steps {
		if p.Level != 0 || p.Beats != 0 {
			t.Errorf("a chain nothing is said of: %+v", p)
		}
	}
	// a ~chain's seq played by two chains: each has its own levels
	st = SeqSteps("// a vel 127\n// b vel 64\n// humanise 0 level 30\na: ~n >> sawsynth 0.01 0.1\nb: ~n >> squsynth 0.01 0.1\nc: ~n >> trisynth 0.01 0.1\n~n: seq 60 62 64 65\n")
	for i := 0; i < 4; i++ {
		a, b, c := st["a"].Steps[i].Level, st["b"].Steps[i].Level, st["c"].Steps[i].Level
		if a > 1 || a < 0.7 || b > 64.0/127 || b < 0.7*64/127 || c > 1 || c < 0.7 {
			t.Errorf("note %d: levels %.3f %.3f %.3f", i, a, b, c)
		}
	}
	if st["a"].Steps[0].Level == st["a"].Steps[1].Level {
		t.Error("every note is quieter by the same")
	}
}

// A set going out keeps the groove and the key it had: the new set's
// swing and a section's key are not put on its seqs again.
func TestASetGoingOutKeepsItsGrooveAndKey(t *testing.T) {
	old := "// swing 60\nlead: seq 60 62 64 65 67 69 71 72 >> sawsynth 0.01 0.1\n"
	now := "// swing 66\nbass: seq 36 36 36 36 36 36 36 36 >> sawsynth 0.01 0.1\n"
	both := now + "\n" + MixOut(Grooved(old, 120), now)
	oldLine := func(code string) string {
		for _, l := range strings.Split(code, "\n") {
			if strings.HasPrefix(l, OldPrefix+"lead:") {
				return l
			}
		}
		return ""
	}
	before := oldLine(both)
	g := Grooved(both, 120)
	if oldLine(g) != before {
		t.Errorf("the old set was swung again:\n%s\n%s", before, oldLine(g))
	}
	if g == both {
		t.Error("the new set was not swung")
	}
	k, why := Keyed(both, 3)
	if why != "" || oldLine(k) != before || !strings.Contains(k, "bass: seq 39") {
		t.Errorf("keyed: %s\n%s", why, k)
	}
}

// In a song the first note of a seq is played no earlier than its bar: the
// end of the time round before it can be another section's, with other
// chords, or with the chain left out. A set with no sections is as it was.
func TestTheFirstNoteOfASongIsNotEarly(t *testing.T) {
	const chains = "// humanise 40\nkick: seq 60 60 60 60 >> bd 0.1\nhat: seq 60 60 60 60 >> hh 0.1\nsnare: seq 60 60 60 60 >> sn 0.1\nbass: seq 36 40 43 48 >> sawsynth 0.01 0.1\n"
	first := func(code string) (early, others int) {
		s := Parse(code)
		for _, q := range s.seqs() {
			at := s.moved(q, 120)
			if at[0] > 0.5 {
				early++
			}
			for i := range at[1:] {
				if at[i+1] < q.steps[i+1].At {
					others++
				}
			}
		}
		return early, others
	}
	if early, others := first(chains); early == 0 || others == 0 {
		t.Fatalf("no sections: %d of four first notes are early, and %d others, which shows nothing", early, others)
	}
	if early, others := first("// section a 2 bars: all\n" + chains); early != 0 || others == 0 {
		t.Errorf("a song: %d of four first notes are early, and %d others", early, others)
	}
}
