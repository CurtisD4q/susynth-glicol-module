package glicol

import (
	"strings"
	"testing"
)

const band = "// bpm 120\nkick: seq 60 _ 60 _60 >> bd 0.3\nbass: seq 36 _ _39 36_41 // 99 here is no note\n  >> sawsynth 0.01 0.2 >> lpf 600.0 1.0\nlead: seq ~a 72 ~b _ >> squsynth 0.01 0.1\n~a: choose 60 63 67\n~b: choose 72 1\nclap: seq _ 60 >> sp \\808clap\npad: saw 110 >> mul 0.1\n"

func TestTransposeMovesTheNotesAndNothingElse(t *testing.T) {
	s := Parse(band)
	r, n, err := s.Transpose(3, 3, 2)
	if err != nil || n != 4 {
		t.Fatalf("the bass: %d notes, %v", n, err)
	}
	want := strings.Replace(band, "seq 36 _ _39 36_41", "seq 38 _ _41 38_43", 1)
	if r.Text() != want {
		t.Errorf("the bass up two:\n%s", r.Text())
	}
	// a choose
	r, n, err = s.Transpose(7, 7, 12)
	if err != nil || n != 2 || !strings.Contains(r.Text(), "~b: choose 84 13\n") {
		t.Errorf("~b: %d notes, %v", n, err)
	}
	// everything: the drum and the sample among the others stay
	r, n, err = s.Transpose(1, 99, -1)
	if err != nil || n != 10 {
		t.Fatalf("all: %d notes, %v", n, err)
	}
	for _, w := range []string{"kick: seq 60 _ 60 _60 >> bd", "seq 35 _ _38 35_40 // 99 here", "lead: seq ~a 71 ~b _", "~a: choose 59 62 66", "clap: seq _ 60 >> sp", "lpf 600.0 1.0", "squsynth 0.01 0.1", "// bpm 120"} {
		if !strings.Contains(r.Text(), w) {
			t.Errorf("all down one: no %q in\n%s", w, r.Text())
		}
	}
	// a sample's chain alone is moved
	r, n, err = s.Transpose(8, 8, 5)
	if err != nil || n != 1 || !strings.Contains(r.Text(), "clap: seq _ 65 >> sp") {
		t.Errorf("the clap alone: %d notes, %v", n, err)
	}
	for _, c := range []struct {
		first, last, by int
		why             string
	}{
		{2, 2, 1, "kick plays a drum"},
		{9, 9, 1, "no notes here"},
		{1, 1, 1, "no chain here"},
		{2, 8, -37, "cannot go to -1"},
		{5, 5, 56, "cannot go to 128"},
		{7, 7, -2, "cannot go to -1"},
	} {
		if _, _, err := s.Transpose(c.first, c.last, c.by); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("lines %d-%d by %d: %v, want %q", c.first, c.last, c.by, err, c.why)
		}
	}
	if _, _, err := Parse("kick: seq 60 >> bd 0.3\nclap: seq 60 >> sp \\808clap").Transpose(1, 2, 1); err == nil || !strings.Contains(err.Error(), "only drums and samples") {
		t.Errorf("drums only: %v", err)
	}
	// up then down is where it began
	up, _, _ := s.Transpose(1, 99, 7)
	back, _, _ := Parse(up.Text()).Transpose(1, 99, -7)
	if back.Text() != band {
		t.Errorf("up and down again:\n%s", back.Text())
	}
}

func TestWhereASeqsNotesAre(t *testing.T) {
	s := Parse(band)
	for _, c := range []struct {
		line, col int
		in        bool
	}{
		{3, 9, false}, {3, 10, true}, {3, 14, true}, {3, 25, true}, {3, 28, false},
		{4, 5, false}, {2, 0, false}, {1, 5, false}, {6, 12, false}, {9, 9, false}, {5, 10, true},
	} {
		if got := s.InSeq(c.line, c.col); got != c.in {
			t.Errorf("line %d col %d: in a seq %v, want %v", c.line, c.col, got, c.in)
		}
	}
	for at, want := range map[int]string{
		10: "bass: seq 48 52 55 36 _ _39 36_41 //",
		12: "bass: seq 36 48 52 55 _ _39 36_41 //",
		13: "bass: seq 36 48 52 55 _ _39 36_41 //",
		25: "bass: seq 36 _ _39 36_41 48 52 55 //",
	} {
		r := s.Rewrite()
		if !r.TypeNotes(3, at, []int{48, 52, 55}) || !strings.Contains(r.Text(), want) {
			t.Errorf("typed at %d:\n%s", at, strings.Split(r.Text(), "\n")[2])
		}
	}
	if s.Rewrite().TypeNotes(4, 5, []int{48}) {
		t.Error("typed where no seq is")
	}
}

func TestChordsAndScalesAsCode(t *testing.T) {
	s := Parse(band + "chords: sin 1\n~chordsbv1: sin 1\n")
	if got := s.FreeName("chords"); got != "chordsc" {
		t.Errorf("a free name: %s", got)
	}
	if got := s.FreeName("scale"); got != "scale" {
		t.Errorf("a free name: %s", got)
	}
	one := ChordsCode("chords", "Cm7", [][]int{{48, 51, 55, 58}})
	want := "// Cm7\n~chordsv1: seq 48 >> sawsynth 0.02 1.2\n~chordsv2: seq 51 >> sawsynth 0.02 1.2\n~chordsv3: seq 55 >> sawsynth 0.02 1.2\n~chordsv4: seq 58 >> sawsynth 0.02 1.2\nchords: mix ~chordsv1 ~chordsv2 ~chordsv3 ~chordsv4 >> lpf 1800.0 1.0 >> mul 0.10"
	if one != want {
		t.Errorf("one chord:\n%s", one)
	}
	// a triad among sevenths has its root again above; three chords, a bar each
	three := ChordsCode("keys", "Am7 F Cmaj7", [][]int{{57, 60, 64, 67}, {53, 57, 60}, {48, 52, 55, 59}})
	for _, w := range []string{"~keysv1: speed 0.3333 >> seq 57 53 48 >>", "~keysv4: speed 0.3333 >> seq 67 65 59 >>", "keys: mix ~keysv1 ~keysv2 ~keysv3 ~keysv4 >>"} {
		if !strings.Contains(three, w) {
			t.Errorf("three chords: no %q in\n%s", w, three)
		}
	}
	for _, code := range []string{one, three, ScaleCode("scale", "D dorian: D E F G A B C", []int{62, 64, 65, 67, 69, 71, 72, 74})} {
		p := Parse(code)
		if len(p.Heard) != 1 || len(p.Mistakes()) != 0 {
			t.Errorf("heard %v, mistakes %+v in\n%s", p.Heard, p.Mistakes(), code)
		}
	}
	if ChordsCode("x", "none", nil) != "" {
		t.Error("no chords, and code")
	}
}
