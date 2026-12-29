package glicol

import (
	"strings"
	"testing"
)

// A number a set holds is a finite one. Go reads NaN and Inf as numbers,
// and one NaN in a move silenced every track while check said nothing.
func TestNoNumberInASetIsNaNOrEndless(t *testing.T) {
	for _, w := range []string{"NaN", "nan", "Inf", "+Inf", "-inf", "infinity"} {
		if _, err := Number(w); err == nil {
			t.Errorf("Number(%q) read a number", w)
		}
		set := Parse("o: sin 220\n// move 0 level o " + w + "\n// move 0 level o 0.5 over " + w + "\n")
		if len(set.Moves) != 0 {
			t.Errorf("%s: moves %+v", w, set.Moves)
		}
		said := false
		for _, m := range set.Mistakes() {
			said = said || strings.Contains(m.Text, "write // move") && m.Line > 1
		}
		if !said {
			t.Errorf("%s: the move is not said to be wrong", w)
		}
	}
	if v, err := Number("0.5"); err != nil || v != 0.5 {
		t.Fatalf("Number(0.5) = %v, %v", v, err)
	}
}
