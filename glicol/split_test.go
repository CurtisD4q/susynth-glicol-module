package glicol

import (
	"fmt"
	"strings"
	"testing"
)

func many(n int, chain string) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		b.WriteString(strings.ReplaceAll(chain, "N", fmt.Sprint(i)))
	}
	return b.String()
}

func TestASmallSetPlaysInOneEngine(t *testing.T) {
	code := "// bpm 120\na: sin 440 >> mul ~amp\n~amp: sig 0.1\nb: saw 110 >> mul 0.1\n"
	parts, homes := Split(code, 4, nil)
	if parts[0] != code || parts[1] != "" || parts[2] != "" || parts[3] != "" {
		t.Errorf("parts: %q", parts)
	}
	if len(homes) != 3 || homes["a"] != 0 || homes["~amp"] != 0 || homes["b"] != 0 {
		t.Errorf("homes: %v", homes)
	}
	// and with one engine, or code that cannot be cut by its lines, any set does
	big := many(100, "cN: saw 110 >> mul 0.01\n")
	for name, c := range map[string]struct {
		code string
		n    int
	}{
		"one engine":          {big, 1},
		"two on a line":       {big + "x: sin 1; y: sin 2\n", 4},
		"a script over lines": {big + "m: meta `\n  output\n`\n", 4},
	} {
		parts, _ := Split(c.code, c.n, nil)
		if parts[0] != c.code || strings.Join(parts[1:], "") != "" {
			t.Errorf("%s: it was cut", name)
		}
	}
}

func TestABigSetIsCutAlongWhatItsChainsUse(t *testing.T) {
	// 30 pairs: each heard chain with the chain it uses, written apart
	code := "// glicol: fixed\n" + many(30, "cN: saw 110 >> mul ~aN\n  >> lpf 300 1 // its filter\n") + "\n" + many(30, "~aN: sig 0.01\n") +
		"mixed: mix ~t.. >> mul 0.1\n~t1: sin 1\n~t2: sin 2\nin: ~input >> mul 0.5\n"
	parts, homes := Split(code, 3, nil)
	lines := strings.Count(code, "\n")
	seen := map[string]int{}
	for e, p := range parts {
		if p == "" {
			t.Fatalf("engine %d has nothing", e)
		}
		if strings.Count(p, "\n") != lines || !strings.HasPrefix(p, "// glicol: fixed\n") {
			t.Errorf("engine %d: the lines moved, or the comment that says how to play is gone", e)
		}
		for _, c := range Chains(p) {
			seen[c.Name]++
			if homes[c.Name] != e {
				t.Errorf("%s is in engine %d, its home is %d", c.Name, e, homes[c.Name])
			}
		}
	}
	if len(seen) != 64 {
		t.Errorf("%d chains in the parts, want 64", len(seen))
	}
	for name, n := range seen {
		if n != 1 {
			t.Errorf("%s is in %d engines", name, n)
		}
	}
	for i := 1; i <= 30; i++ {
		if homes[fmt.Sprint("c", i)] != homes[fmt.Sprint("~a", i)] {
			t.Errorf("c%d and the chain it uses are apart", i)
		}
	}
	if homes["mixed"] != homes["~t1"] || homes["mixed"] != homes["~t2"] {
		t.Error("mix ~t.. and its chains are apart")
	}
	if homes["in"] != 0 {
		t.Error("the chain that plays the input is not in the first engine")
	}
	// the first engine is filled to its budget before the next is used
	load := make([]int, 3)
	for _, c := range Chains(code) {
		load[homes[c.Name]]++
	}
	if load[0] < SplitBudget-1 || load[1] < SplitBudget-1 { // a pair does not fit in room for one
		t.Errorf("loads %v: an engine was left with room", load)
	}
}

func TestWhatPlaysStaysInItsEngine(t *testing.T) {
	code := many(60, "cN: saw 110 >> mul 0.01\n")
	_, homes := Split(code, 4, nil)
	// chains taken out at the top, new ones at the end, and one edited
	next := strings.Replace(strings.Join(strings.Split(code, "\n")[10:], "\n"), "c30: saw 110", "c30: squ 220", 1) + many(8, "newN: sin 440 >> mul 0.01\n")
	_, after := Split(next, 4, homes)
	for name, e := range after {
		if was, had := homes[name]; had && was != e {
			t.Errorf("%s moved from engine %d to %d", name, was, e)
		}
	}
	if len(after) != 58 {
		t.Errorf("%d chains, want 58", len(after))
	}
	// two groups an edit joins go where most of them was
	homes = map[string]int{"a": 0, "~x": 0, "b": 2, "~y": 2, "~z": 2}
	_, after = Split("a: sin 1 >> mul ~x >> mul ~y\n~x: sig 1\nb: sin 2 >> mul ~y >> mul ~z\n~y: sig 1\n~z: sig 1\n", 4, homes)
	for name, e := range after {
		if e != 2 {
			t.Errorf("%s is in engine %d, want 2", name, e)
		}
	}
}

// A swung step names a chain and goes on: the chain that is named plays in
// the engine of the one that names it.
func TestSplitKeepsAChainNamedInASwungStep(t *testing.T) {
	code := "lead: seq ~n_60 ~n____ >> squsynth 0.005 0.15\n~n: choose 72 75\npad: saw 110 >> plate 0.2\npads: saw 220 >> plate 0.2\nwash: saw 330 >> plate 0.2"
	was := SplitBudget
	SplitBudget = 1
	defer func() { SplitBudget = was }()
	parts, _ := Split(code, 4, nil)
	if len(parts) < 2 {
		t.Fatalf("not split: %q", parts)
	}
	for _, p := range parts {
		if strings.Contains(p, "lead:") != strings.Contains(p, "~n:") {
			t.Errorf("lead and ~n are apart:\n%s", p)
		}
	}
}
