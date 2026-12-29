package glicol

import (
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/score"
)

// What is found of a line's steps without placing them is what score.Steps
// has.
func TestStepsAreCountedAsTheyAreRead(t *testing.T) {
	for _, steps := range []string{"60", "_", "60 _ 62", "60_62 _60 60__", "60+64+67 _ 48+52", "_60+64_67 1 127", "~a ~b~c _~a 60", "~a~b_60+61+62", "7 77+8_9"} {
		p, err := score.Steps(strings.Fields(steps), 4)
		if err != nil {
			t.Fatal(steps, err)
		}
		want := stepsRead{voices: p.Voices(), notes: len(p.Notes), low: 127, high: 1}
		for _, n := range p.Notes {
			want.ref = want.ref || n.Ref != ""
			want.low, want.high = min(want.low, n.Pitch), max(want.high, n.Pitch)
		}
		if got := readSteps(&score.Rule{Steps: strings.Fields(steps)}); got != want {
			t.Errorf("%s: %+v, want %+v", steps, got, want)
		}
	}
}
