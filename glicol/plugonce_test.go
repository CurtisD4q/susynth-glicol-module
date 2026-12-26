package glicol

import (
	"strings"
	"testing"
)

// The first line that names a plug-in has it; a later one is left out, and
// said to be. A plug-in a bus has is the bus's.
func TestAPlugInIsTheFirstLinesOnly(t *testing.T) {
	code := `// a plays Nekobi
// b plays Nekobi
// bus hall through ZamDelay
// c through ZamDelay
a: seq 45 _ _ _ >> sawsynth 0.01 0.2
b: seq 57 _ _ _ >> sawsynth 0.01 0.2
c: seq 60 _ _ _ >> sawsynth 0.01 0.2
`
	r := RepeatedPlugs(code)
	if len(r) != 2 || r[RepeatKey{Line: 2, Name: "b"}].First != 1 || r[RepeatKey{Line: 4, Name: "c"}].First != 3 || !r[RepeatKey{Line: 4, Name: "c"}].Effect {
		t.Fatalf("repeats %+v", r)
	}
	var said []int
	for _, m := range Mistakes(code) {
		if strings.Contains(m.Text, "for one more") {
			said = append(said, m.Line)
		}
	}
	if len(said) != 2 || said[0] != 2 || said[1] != 4 {
		t.Errorf("the repeats should be said, on lines 2 and 4: %v", said)
	}
	if !strings.Contains(Mistakes(code)[1].Text, "send to hall") {
		t.Errorf("a chain whose effect a bus has should be told to send to it: %q", Mistakes(code)[1].Text)
	}
}

// Hints say what follows an instrument's synth is not the plug-in's, and
// that a level past the fader's top plays at the top, and are not
// mistakes.
func TestHints(t *testing.T) {
	code := `// a plays Nekobi
// move 0 level a 3
a: seq 45 _ _ _ >> sawsynth 0.01 0.2 >> lpf 800.0 1.0 >> mul 0.4
b: seq 60 _ _ _ >> sawsynth 0.01 0.2 >> mul 0.4
`
	h := Hints(code)
	if len(h) != 2 || h[0].Line != 1 || !strings.Contains(h[0].Text, "lpf 800.0 1.0 >> mul 0.4") || h[1].Line != 2 || !strings.Contains(h[1].Text, "up to 1.5") {
		t.Fatalf("hints %+v", h)
	}
	if len(Mistakes(code)) != 0 {
		t.Errorf("hints are not mistakes: %+v", Mistakes(code))
	}
	if len(Hints("// a plays Nekobi\na: seq 45 _ _ _ >> sawsynth 0.01 0.2\n")) != 0 {
		t.Error("nothing after the synth: nothing to say")
	}
	if len(Hints("// a plays Nekobi\na: seq 45 _ _ _ >> sawsynth 0.01 0.2 >> mul 0.5\n")) != 0 {
		t.Error("only the usual mul after the synth: nothing to say")
	}
}
