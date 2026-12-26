package glicol

import (
	"strings"
	"testing"
)

func TestWhatAChainUses(t *testing.T) {
	s := Parse("~lfo: sin 2 >> mul ~depth\n~depth: sig 0.5\n~t1: sin 110\n~t2: sin 220 >> mul ~lfo\n~other: sin 1\nlead: saw 110 >> lpf ~lfo 1.0 // not ~other\nmixed: mix ~t.. >> mul 0.1\nplain: sin 440")
	for name, want := range map[string]string{
		"lead":  "~lfo ~depth",
		"mixed": "~lfo ~depth ~t1 ~t2",
		"plain": "",
		"~lfo":  "~depth",
		"nope":  "",
	} {
		if got := strings.Join(s.Uses(name), " "); got != want {
			t.Errorf("%s uses %q, want %q", name, got, want)
		}
	}
	// a chain that uses itself, and two that use each other, end
	loop := Parse("~a: sin ~b\n~b: sin ~a\n~c: delayms 10 >> mul ~c")
	if got := strings.Join(loop.Uses("~a"), " "); got != "~b" {
		t.Errorf("~a uses %q", got)
	}
	if got := loop.Uses("~c"); len(got) != 0 {
		t.Errorf("~c uses %q", got)
	}
}

func TestOneChainRunAlone(t *testing.T) {
	before := "// bpm 120\nkick: seq 60 60 >> bd 0.3\nbass: seq 36 _ >> sawsynth 0.01 0.2\n  >> lpf ~cut 1.0\n  >> mul 0.3\n~cut: sig 600\ngone: sin 440 >> mul 0.1\n"
	now := "// bpm 130\nkick: seq 60 60 60 60 >> bd 0.3\nbass: seq 36 _ 39 _ >> sawsynth 0.01 0.2 >> lpf ~cut 1.0 >> mul 0.3\n\n\n~cut: sig 900\nnew: sin 880 >> mul 0.1\n"

	// the kick alone: the bass and ~cut as they were, new not begun, gone still there
	code, with, ok := Alone(now, before, "kick")
	want := "// bpm 130\nkick: seq 60 60 60 60 >> bd 0.3\nbass: seq 36 _ >> sawsynth 0.01 0.2 >> lpf ~cut 1.0 >> mul 0.3\n\n\n~cut: sig 600\n\n\ngone: sin 440 >> mul 0.1"
	if !ok || len(with) != 0 || code != want {
		t.Errorf("the kick alone, with %v:\n%s\nwant\n%s", with, code, want)
	}

	// the bass alone takes ~cut, which it uses, as it is now
	code, with, ok = Alone(now, before, "bass")
	want = "// bpm 130\nkick: seq 60 60 >> bd 0.3\nbass: seq 36 _ 39 _ >> sawsynth 0.01 0.2 >> lpf ~cut 1.0 >> mul 0.3\n\n\n~cut: sig 900\n\n\ngone: sin 440 >> mul 0.1"
	if !ok || strings.Join(with, " ") != "~cut" || code != want {
		t.Errorf("the bass alone, with %v:\n%s\nwant\n%s", with, code, want)
	}

	// a chain with fewer lines before than now leaves the rest of them empty
	code, _, ok = Alone(before, now, "kick")
	want = "// bpm 120\nkick: seq 60 60 >> bd 0.3\nbass: seq 36 _ 39 _ >> sawsynth 0.01 0.2 >> lpf ~cut 1.0 >> mul 0.3\n\n\n~cut: sig 900\n\n\nnew: sin 880 >> mul 0.1"
	if !ok || code != want {
		t.Errorf("fewer lines before:\n%s\nwant\n%s", code, want)
	}

	// with nothing playing, the chain and what it uses are all there is
	code, with, ok = Alone(now, "", "bass")
	want = "// bpm 130\n\nbass: seq 36 _ 39 _ >> sawsynth 0.01 0.2 >> lpf ~cut 1.0 >> mul 0.3\n\n\n~cut: sig 900\n\n"
	if !ok || strings.Join(with, " ") != "~cut" || code != want {
		t.Errorf("from silence, with %v:\n%q\nwant\n%q", with, code, want)
	}

	// every line of now keeps its number, whatever was before
	for _, name := range []string{"kick", "bass", "~cut", "new"} {
		code, _, _ := Alone(now, before, name)
		got, lines := strings.Split(code, "\n"), strings.Split(now, "\n")
		c, _ := Parse(now).Chain(name)
		for n := c.First; n <= c.Last; n++ {
			if got[n-1] != lines[n-1] {
				t.Errorf("%s alone: line %d is %q, and the editor has %q", name, n, got[n-1], lines[n-1])
			}
		}
		if len(Parse(code).Mistakes()) != 0 {
			t.Errorf("%s alone: %+v", name, Parse(code).Mistakes())
		}
	}

	// nothing changed since: the code given is the code that plays
	if code, _, ok := Alone(before, before, "kick"); !ok || code != before {
		t.Errorf("nothing changed:\n%q", code)
	}
}

func TestWhatCannotBeRunAlone(t *testing.T) {
	for _, c := range []struct{ now, before, name string }{
		{"a: sin 440", "", "b"},
		{"a: sin 440; b: sin 220", "", "a"},
		{"a: sin 440\nb: sin 220", "a: sin 1; c: sin 2", "a"},
		{"a: meta `\noutput.pad(128, 0.0);\noutput\n`\nb: sin 220", "", "b"},
		{"", "", ""},
	} {
		if code, _, ok := Alone(c.now, c.before, c.name); ok {
			t.Errorf("%q, %s alone: %q", c.now, c.name, code)
		}
	}
}
