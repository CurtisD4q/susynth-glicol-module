package glicol

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// A loop longer than a bar goes on from where it was, as its set is mixed
// out: its seq begins with the word due then.
func TestASeqBegunPartWayThrough(t *testing.T) {
	for _, c := range []struct {
		name, code, want string
		on               map[string]float64
		turned           string
	}{
		{"half way", "pad: speed 0.5 >> seq 48 55 >> sawsynth 0.1 0.1", "pad: speed 0.5 >> seq 55 48 >> sawsynth 0.1 0.1", map[string]float64{"pad": 4}, "pad 0.5"},
		{"many times round", "pad: speed 0.5 >> seq 48 55 >> sawsynth 0.1 0.1", "pad: speed 0.5 >> seq 55 48 >> sawsynth 0.1 0.1", map[string]float64{"pad": 44}, "pad 0.5"},
		{"at its top", "pad: speed 0.5 >> seq 48 55 >> sawsynth 0.1 0.1", "", map[string]float64{"pad": 8}, ""},
		{"a loop of a bar", "pad: seq 48 55 >> sawsynth 0.1 0.1", "", map[string]float64{"pad": 12}, ""},
		{"words of several notes, and rests", "a: speed 0.25 >> seq 48_50 _ ~n _60 >> bd 0.1 // a comment\n~n: choose 60", "a: speed 0.25 >> seq _60 48_50 _ ~n >> bd 0.1 // a comment\n~n: choose 60", map[string]float64{"a": 12, "~n": 12}, "a 0.75"},
		{"an odd number of words", "a: speed 0.5 >> seq 1 2 3 >> bd 0.1", "a: speed 0.5 >> seq _3 _1 _2 >> bd 0.1", map[string]float64{"a": 4}, "a 0.5"},
		{"each chain from where it is", "a: speed 0.5 >> seq 1 2 >> bd 0.1\nb: speed 0.5 >> seq 3 4 >> bd 0.1", "a: speed 0.5 >> seq 2 1 >> bd 0.1\nb: speed 0.5 >> seq 3 4 >> bd 0.1", map[string]float64{"a": 12, "b": 8}, "a 0.5"},
		{"a chain that is not heard by itself", "~a: speed 0.5 >> seq 1 2\nb: ~a >> bd 0.1", "~a: speed 0.5 >> seq 2 1\nb: ~a >> bd 0.1", map[string]float64{"~a": 4, "b": 4}, "b 0.5"},
		{"one that nothing is known of", "a: speed 0.5 >> seq 1 2 >> bd 0.1", "", map[string]float64{"b": 4}, ""},
		{"a speed that is no number", "a: speed ~s >> seq 1 2 >> bd 0.1\n~s: sig 0.5", "", map[string]float64{"a": 4}, ""},
		{"three-four time", "// time 3/4\na: speed 0.5 >> seq 1 2 >> bd 0.1", "// time 3/4\na: speed 0.5 >> seq 2 1 >> bd 0.1", map[string]float64{"a": 3}, "a 0.5"},
	} {
		if c.want == "" {
			c.want = c.code
		}
		var parts []string
		var on []float64
		for n, b := range c.on {
			parts, on = append(parts, n), append(on, b)
		}
		got, heard, by := Turned(&Scored{}, c.code, parts, on)
		said := ""
		for i := range heard {
			said += fmt.Sprintf(" %s %g", heard[i], by[i])
		}
		said = strings.TrimSpace(said)
		if got != c.want || said != c.turned {
			t.Errorf("%s:\n%s\nwant:\n%s\nturned %q, want %q", c.name, got, c.want, said, c.turned)
		}
	}
}

// Wherever in a loop its set goes out, each note comes when it would have,
// to within a two-hundredth of a word.
func TestASeqBegunInsideAWord(t *testing.T) {
	const code = "a: speed 0.29167 >> seq 66 _ 73 76_78 69 _ _71 ~n 70 >> bd 0.1\n~n: choose 60"
	q := Parse(code).seqs()[0]
	loop := 4 / q.speed
	for bars := 1; bars < 40; bars++ {
		out, _, by := Turned(&Scored{}, code, []string{"a"}, []float64{float64(bars) * 4})
		if len(by) != 1 && out != code { // 24 bars are seven times round, near enough
			t.Fatalf("after %d bars nothing is said of it:\n%s", bars, out)
		}
		was, now := []string{}, map[string]float64{}
		for _, s := range Parse(out).seqs()[0].steps {
			now[s.Span.Text] = s.At
		}
		for _, s := range q.steps {
			was = append(was, s.Span.Text)
			want := s.At - math.Mod(float64(bars)*4, loop)/loop
			want -= math.Floor(want)
			off := math.Abs(now[s.Span.Text] - want)
			if off = min(off, 1-off); off > 1.0/192/float64(q.words)+1e-9 {
				t.Errorf("after %d bars %s is %.4f round, not %.4f\n%s", bars, s.Span.Text, now[s.Span.Text], want, out)
			}
		}
		if len(now) != len(was) || slices.Contains(was, "") {
			t.Errorf("after %d bars it has %d notes of %d\n%s", bars, len(now), len(was), out)
		}
	}
}

// A chain the score shapes is turned by the score, and not twice.
func TestAShapedChainIsNotTurnedTwice(t *testing.T) {
	const code = "// chords C F G Am\n// bass follows roots\nbass: seq 36 >> sawsynth 0.1 0.1\npad: speed 0.5 >> seq 48 55 >> sawsynth 0.1 0.1"
	sc := ScoreFor(code, "", 120, 0, &Scored{}, 4)
	got, heard, _ := Turned(sc, sc.Code, []string{"bass", "pad"}, []float64{4, 4})
	want := strings.Replace(sc.Code, "seq 48 55", "seq 55 48", 1)
	if got != want || !slices.Equal(heard, []string{"pad"}) {
		t.Errorf("turned %v:\n%s\nwant:\n%s", heard, got, want)
	}
}
