package glicol

import (
	"errors"
	"strings"
	"testing"
)

// A set is made ready for Glicol a step at a time, and a step Glicol
// refuses is left out and said: the set still plays.
func TestPrepareLeavesOutWhatGlicolRefuses(t *testing.T) {
	set := "// bpm 120\n// swing 62\n// section verse 4 bars: all\n// verse key +2\nlead: seq 60 62 64 65 60 62 64 65 >> sawsynth 0.01 0.1\n"
	ask := Asked{Set: set, Code: set, Section: "verse", Key: 2, BPM: 120}
	var said []string
	say := func(text string, warn bool) { said = append(said, text) }

	all := Prepare(ask, func(string) error { return nil }, say)
	if len(said) != 0 || all.Scored.Key != 2 || !strings.Contains(all.Played, "62") || all.Played == set {
		t.Fatalf("all taken: said %v, key %d, played:\n%s", said, all.Scored.Key, all.Played)
	}
	if got := Variant(set, all.Scored, 2, 120, all.Voices, 0); got != all.Played {
		t.Errorf("the variant in the same key at the same tempo is another code:\n%s\nnot\n%s", got, all.Played)
	}

	keyed, _ := Keyed(set, 2)
	none := Prepare(ask, func(code string) error {
		if code == keyed {
			return errors.New("no\nmore")
		}
		return nil
	}, say)
	if none.Scored.Key != 0 || len(said) != 1 || !strings.Contains(said[0], "the section plays in the key it is written in") {
		t.Errorf("the key refused: key %d, said %v", none.Scored.Key, said)
	}

	said = nil
	straight := Prepare(Asked{Set: set, Code: set, BPM: 120}, func(code string) error {
		if code != set {
			return errors.New("refused\nand why")
		}
		return nil
	}, say)
	if straight.Played != set || len(said) != 1 || !strings.HasSuffix(said[0], "refuses its swing and humanise: refused") {
		t.Errorf("the groove refused: said %v, played:\n%s", said, straight.Played)
	}
}

func TestWithOldAndOldNames(t *testing.T) {
	names := OldNames([]string{"lead", "hat"})
	if len(names) != 2 || names["lead"] != OldPrefix+"lead" {
		t.Errorf("names %v", names)
	}
	code := "lead: seq 60 >> sawsynth 0.01 0.1\n"
	if got := WithOld(code, "bass: seq 36 >> sawsynth 0.01 0.1\n", 120); !strings.HasPrefix(got, code+"\n\n") || !strings.Contains(got, OldPrefix+"bass") {
		t.Errorf("with the old set:\n%s", got)
	}
}
