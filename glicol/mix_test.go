package glicol

import (
	"strings"
	"testing"
)

func TestMixOut(t *testing.T) {
	code := "// bpm 100\n// lead plays Surge XT\nlead: seq 60 >> sawsynth 0.01 0.2 >> mul ~amp // ~amp is the level\n~amp: sig 0.3\nin: ~input >> mul ~amp\n// move 1 level lead 0.5\n  >> lpf 800.0 1.0"
	want := "// lead plays " + "Surge XT"
	got := MixOut(code, "")
	exp := want[:3] + OldPrefix + "lead plays Surge XT\n" +
		OldPrefix + "lead: seq 60 >> sawsynth 0.01 0.2 >> mul ~" + OldPrefix + "amp // ~amp is the level\n" +
		"~" + OldPrefix + "amp: sig 0.3\n" +
		OldPrefix + "in: ~input >> mul ~" + OldPrefix + "amp\n" +
		"  >> lpf 800.0 1.0"
	if got != exp {
		t.Errorf("got:\n%s\nwant:\n%s", got, exp)
	}
	if h := Heard(got + "\n" + code); len(h) != 4 {
		t.Errorf("the old set's chains and the new one's are apart: %v", h)
	}
}

// A seq names a chain of one letter, so the old set's ~m becomes a letter
// that neither set uses, and the two sets still play together.
func TestMixOutKeepsSeqLetters(t *testing.T) {
	old := "melody: seq ~m _ ~m ~b >> squsynth 0.01 0.1\n~m: choose 76 79\n~b: choose 60\n~cut: sin 0.2\nbass: saw 40 >> lpf ~cut 1.0"
	beside := "hat: seq ~a ~h >> hh 0.02\n~a: choose 60\n~h: choose 60"
	got := MixOut(old, beside)
	want := OldPrefix + "melody: seq ~c _ ~c ~d >> squsynth 0.01 0.1\n~c: choose 76 79\n~d: choose 60\n~" + OldPrefix + "cut: sin 0.2\n" + OldPrefix + "bass: saw 40 >> lpf ~" + OldPrefix + "cut 1.0"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// The old set's buses, sends and ducks follow its chains' new names; a bus
// the new set also makes is the new set's.
func TestMixOutMixing(t *testing.T) {
	old := "// section a 4 bars: pad\n// song repeat\n// bus space reverb\n// bus hall reverb room 1\n// pad sends 0.3 to space\n// pad ducks under kick 0.5\n// pad through compressor sidechain kick\nkick: seq 60 >> bd 0.1\npad: saw 110"
	got := MixOut(old, "// bus space echo\nlead: saw 220")
	want := "// bus hall reverb room 1\n// " + OldPrefix + "pad sends 0.3 to space\n// " + OldPrefix + "pad ducks under " + OldPrefix + "kick 0.5\n// " + OldPrefix + "pad through compressor sidechain " + OldPrefix + "kick\n" + OldPrefix + "kick: seq 60 >> bd 0.1\n" + OldPrefix + "pad: saw 110"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A step of a seq can go on after a chain's letter, as a swung one does:
// the letter is the chain, and is given the letter it plays as.
func TestMixOutKeepsWhatFollowsALetter(t *testing.T) {
	old := "melody: speed 2.0 >> seq ~m_60 _~m____ ~m~m >> squsynth 0.01 0.1\n~m: choose 76 79\n~m_a: sin 1.0\nbass: saw 40 >> mul ~m_a"
	got := MixOut(old, "hat: seq ~a >> hh 0.02\n~a: choose 60")
	want := OldPrefix + "melody: speed 2.0 >> seq ~b_60 _~b____ ~b~b >> squsynth 0.01 0.1\n~b: choose 76 79\n~" + OldPrefix + "m_a: sin 1.0\n" + OldPrefix + "bass: saw 40 >> mul ~" + OldPrefix + "m_a"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	// and as it is given with its swing
	set := "// swing 56\nlead: speed 2.0 >> seq ~n _ ~n ~n >> squsynth 0.005 0.15\n~n: choose 72 75"
	code := MixOut(Grooved(set, 120), "beat: seq 60 >> bd 0.2")
	if s := Parse(code); len(s.Chains) != 2 || strings.Contains(code, "~n") {
		t.Errorf("a swung set still names ~n:\n%s", code)
	}
}
