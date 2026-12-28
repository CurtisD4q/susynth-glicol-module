package glicol

import (
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/plan"
)

// Each drum Glicol says it has for a plan makes a part that plays its node, as
// long as the plan says it rings; a word it has none for is refused, and no
// other drum is written for it.
func TestAPlansDrums(t *testing.T) {
	made := func(sound string) (string, error) {
		p, problems := plan.Read("idea: x\ntempo: 120\nkey: A minor\nsection a 1 bar\n  parts: beat\npart beat\n  job: perc\n  sound: " + sound + "\n  rhythm: x _ x _\n")
		if plan.Failed(problems) {
			t.Fatal(sound, problems)
		}
		code, _, err := FromPlan(p)
		return code, err
	}
	own, others := asLang{}.PlanDrums()
	if len(own) != len(planDrums) || !strings.HasPrefix(others, "https://") {
		t.Errorf("%+v, %q", own, others)
	}
	for _, e := range own {
		code, err := made(e.Name)
		if err != nil || !strings.Contains(code, " >> "+e.Desc+" >> mul") {
			t.Errorf("%s: %v\n%s", e.Name, err, code)
		}
		if m := Mistakes(e.Example); len(m) > 0 {
			t.Errorf("%s: %+v", e.Example, m)
		}
	}
	if code, err := made("open hat, decay 400 ms"); err != nil || !strings.Contains(code, ">> hh 0.4 >>") {
		t.Errorf("%v\n%s", err, code)
	}
	for _, w := range plan.Words("sound") {
		word, drum := strings.CutPrefix(w.Means, "drum ")
		if !drum || slices.ContainsFunc(own, func(e lang.Entry) bool { return e.Name == word }) {
			continue
		}
		if code, err := made(word); err == nil || !strings.Contains(err.Error(), "Glicol has no "+word+" of its own") {
			t.Errorf("%s: %v\n%s", word, err, code)
		}
	}
}
