package glicol

import (
	"strings"
	"testing"
)

// An lfo line is read with its shape, cycle and depth; of two for one
// control the later is the one; a line that begins as one and is not one
// is a mistake that says how it is written.
func TestLFOLines(t *testing.T) {
	code := `// lead plays Kars
// lfo "Kars" "Release" sine 4 beats depth 0.3
// lfo "kars" "release" Square 1 beat depth 1
// lfo "Kars" "Volume" random 0.5 beats depth 0
lead: seq 60 >> sawsynth 0.01 0.1
`
	got := LFOs(code)
	if len(got) != 2 {
		t.Fatalf("lfos read: %+v", got)
	}
	if l := got[0]; l.Control != "release" || l.Shape != "square" || l.Beats != 1 || l.Depth != 1 || l.Line != 3 {
		t.Errorf("the later line for a control is not the one read: %+v", l)
	}
	if l := got[1]; l.Shape != "random" || l.Beats != 0.5 || l.Depth != 0 {
		t.Errorf("read %+v", l)
	}
	if ms := Mistakes(code); len(ms) != 0 {
		t.Errorf("mistakes in good lines: %v", ms)
	}
	if again := LFOs(LFOLine(got[1])); len(again) != 1 || again[0].Shape != "random" || again[0].Beats != 0.5 {
		t.Errorf("LFOLine does not read back: %q", LFOLine(got[1]))
	}
	for line, want := range map[string]string{
		`// lfo "Kars" "Release" wobble 4 beats depth 0.3`: "wobble is not a shape",
		`// lfo "Kars" "Release" sine 0 beats depth 0.3`:   "0 beats",
		`// lfo "Kars" "Release" sine 4 beats depth 2`:     "depth 2",
		`// lfo "Kars" "Release" sine 4 beats depth NaN`:   "depth NaN",
		`// lfo "Kars" "Release" sine 4`:                   "SHAPE N beats depth D",
		`// lfo Kars Release sine 4 beats depth 0.3`:       "SHAPE N beats depth D",
	} {
		c := "// lead plays Kars\n" + line + "\nlead: seq 60 >> sawsynth 0.01 0.1\n"
		ms := Mistakes(c)
		if len(LFOs(c)) != 0 || len(ms) != 1 || ms[0].Line != 2 || !strings.Contains(ms[0].Text, want) {
			t.Errorf("%s: lfos %v, mistakes %v", line, LFOs(c), ms)
		}
	}
	// words about an lfo are not a line for one
	if ms := Mistakes("// lfo on the filter would be nice here\nlead: seq 60 >> sawsynth 0.01 0.1\n"); len(ms) != 0 {
		t.Errorf("a sentence was taken for an lfo line: %v", ms)
	}
	// an lfo on a plug-in no line plays is hinted, as a set line is
	hints := Hints("// lfo \"Kars\" \"Release\" sine 4 beats depth 0.3\nlead: seq 60 >> sawsynth 0.01 0.1\n")
	if len(hints) != 1 || !strings.HasPrefix(hints[0].Text, `lfo "Kars": the set has no plug-in`) {
		t.Errorf("hints: %v", hints)
	}
}
