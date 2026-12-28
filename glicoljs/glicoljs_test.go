package glicoljs

import (
	"strings"
	"testing"
	"time"
)

var samples = []string{"808bd", "808sd", "blip", "guitar", "sid", "tink"}

func TestRunsAsGlicolOrgDoes(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"o: sin 440", "o: sin 440"},
		// an expression: its value in its place
		{"o: sin ##Math.pow(2, (60-69)/12) * 440#", "o: sin 261.6255653005986"},
		{"o: sin ##220*2# >> mul ##1/10#", "o: sin 440 >> mul 0.1"},
		{"o: sin ##1e-7#", "o: sin 1e-7"},
		// with ; it is a function body: no return, no value
		{"o: sin 440 >> mul ##let a = 1; a#", "o: sin 440 >> mul "},
		{"o: sin 440 >> mul ##let a = 1; return a/2#", "o: sin 440 >> mul 0.5"},
		// it runs in comments too (an assignment's value is what it set), and a
		// value set there is read further down
		{"// ##window.mix=0.1#\no: sin 440 >> mul ##mix# >> add ##1-mix#", "// 0.1\no: sin 440 >> mul 0.1 >> add 0.9"},
		// one that fails is left out
		{"o: sin 440 >> mul ##nosuch()#", "o: sin 440 >> mul "},
		// a script that writes the code
		{"##\nvar s = \"\"\nfor (let i=0; i<2; i++) { s += `t${i}: sin ${(i+1)*100}\\n` }\nreturn s\n#",
			"t0: sin 100\nt1: sin 200\n"},
		// ## with no closing # is not JavaScript yet: left for Glicol to refuse
		{"o: sin ##440", "o: sin ##440"},
	} {
		if got := Run(c.in, samples).Code; got != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

// glicol.org's "mix js 2", as written: ten random sine waves.
func TestMixJS2(t *testing.T) {
	code := "##\n// generate 10 random sine wave oscillators\nvar s = \"\"\nfor (let i=0; i<10; i++) {\n    s += `track${i}: sin ${Math.random()*1000+200}\n    >> mul ${Math.random()/100};\\n`\n}\nconsole.log(s)\nreturn s\n#"
	r := Run(code, samples)
	if n := strings.Count(r.Code, ">> mul"); n != 10 {
		t.Fatalf("%d chains:\n%s", n, r.Code)
	}
	if !strings.HasPrefix(r.Code, "track0: sin ") || strings.Contains(r.Code, "#") {
		t.Fatalf("%q", r.Code)
	}
	if again := Run(code, samples).Code; again == r.Code {
		t.Error("the same random numbers twice: each run is fresh, as on glicol.org")
	}
}

func TestSetBPM(t *testing.T) {
	r := Run("// ##setBPM(66)#\no: sin 440", samples)
	if r.BPM != 66 || !strings.HasSuffix(r.Code, "\n// bpm 66\n") || !strings.HasPrefix(r.Code, "// \no: sin 440") {
		t.Fatalf("%v %q", r.BPM, r.Code)
	}
	if r := Run("##setBPM('fast')#\no: sin 440", samples); r.BPM != 0 || len(r.Notes) == 0 || !r.Notes[0].Warn {
		t.Fatalf("%+v", r)
	}
	// 0/0 is not a number, so no tempo: it was taken, and // bpm NaN written
	if r := Run("##setBPM(0/0)#\no: sin 440", samples); r.BPM != 0 || strings.Contains(r.Code, "NaN") || len(r.Notes) == 0 || !r.Notes[0].Warn {
		t.Fatalf("%+v", r)
	}
	if r := Run("##setBPM(90)#\n##setBPM(100)#", samples); r.BPM != 100 {
		t.Fatalf("%v", r.BPM)
	}
}

func TestPickSample(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`sp \##s(0)#`, `sp \808bd`},
		{`sp \##s(8)#`, `sp \blip`}, // wraps round, as % does: 8 % 6
		{`sp \##s("gui")#`, `sp \guitar`},
		{`sp \##s("i", "d")#`, `sp \sid`},
		{`sp \##s("nosuch")#`, `sp \no_sample_nosuch`},
		{`sp \##s("No such!", "gui")#`, `sp \no_sample_nosuch_gui`},
	} {
		if got := Run(c.in, samples).Code; got != c.want {
			t.Errorf("%s: %q, want %q", c.in, got, c.want)
		}
	}
	for range 20 {
		got := strings.TrimPrefix(Run(`\##s()#`, samples).Code, `\`)
		ok := false
		for _, s := range samples {
			ok = ok || s == got
		}
		if !ok {
			t.Fatalf("s() gave %q", got)
		}
		r := strings.TrimPrefix(Run(`\##s(2, 3)#`, samples).Code, `\`)
		if r != "blip" && r != "guitar" {
			t.Fatalf("s(2, 3) gave %q", r)
		}
	}
}

// Where there is no sample for s() to pick, the set still has a name there, one
// that no sample has, and the person is told.
func TestNoSampleToPick(t *testing.T) {
	for in, want := range map[string]string{
		`s()`: "no_sample", `s(3)`: "no_sample", `s(1, 4)`: "no_sample", `s("in")`: "no_sample_in",
	} {
		r := Run("a: seq 60 >> sp \\##"+in+"#", nil)
		if r.Code != "a: seq 60 >> sp \\"+want {
			t.Errorf("%s: %q", in, r.Code)
		}
		if len(r.Notes) != 1 || !r.Notes[0].Warn || r.Notes[0].Line != 1 || !strings.HasSuffix(r.Notes[0].Text, "it is silent there") {
			t.Errorf("%s: %+v", in, r.Notes)
		}
	}
}

// A block that has chains in it and returns nothing is said to give nothing; one
// that sets things up, or returns, is not.
func TestABlockThatGivesNothing(t *testing.T) {
	for code, want := range map[string]int{
		"o: sin 440\n##\nvar t = \"\";\nfor (var i = 0; i < 3; i++) t += \"c\" + i + \": sin 110 >> mul 0.1\";\nt;\n#": 2,
		"##var t = \"a: sin 110 >> mul 0.1\"; return t#":                                                               0,
		"##var base = 110; window.base = base;#\na: sin 440":                                                           0,
		"##setBPM(100)#\na: sin 440":                                                                                   0,
		"##[1].map(i => \"a: sin 110 >> mul 0.1\").join()#":                                                            0,
	} {
		line := 0
		for _, n := range Run(code, samples).Notes {
			if n.Warn {
				line = n.Line
			}
		}
		if line != want {
			t.Errorf("%s\nis warned of on line %d, want %d", code, line, want)
		}
	}
}

func TestWarnsWithTheLine(t *testing.T) {
	r := Run("o: sin 440\n\np: sin ##nosuch#", samples)
	if len(r.Notes) != 1 || !r.Notes[0].Warn || r.Notes[0].Line != 3 || !strings.Contains(r.Notes[0].Text, "nosuch") {
		t.Fatalf("%+v", r.Notes)
	}
}

func TestALoopIsStopped(t *testing.T) {
	start := time.Now()
	r := Run("o: sin ##while(true){};#\np: sin ##440#", samples)
	if took := time.Since(start); took > Limit+2*time.Second {
		t.Fatalf("took %v", took)
	}
	if len(r.Notes) == 0 || !strings.Contains(r.Notes[0].Text, "stopped") {
		t.Fatalf("%+v", r.Notes)
	}
}

// The JavaScript makes code and nothing else.
func TestNoWayOut(t *testing.T) {
	for _, js := range []string{"require('fs')", "fetch('https://example.com')", "process.exit(1)", "new XMLHttpRequest()"} {
		if got := Run("o: ##"+js+"#", samples).Code; got != "o: " {
			t.Errorf("%s gave %q", js, got)
		}
	}
}

// What lights up, and the line an error names, is where it was written.
func TestMapTakesPlacesBack(t *testing.T) {
	code := "// bpm 120\n##\nwindow.n = 60;\nreturn \"\"\n#\nkick: seq ##n# _ ##n# _ >> sp \\808bd\nbass: speed ##400/120# >> seq 36\n"
	res := Run(code, nil)
	out := strings.Split(res.Code, "\n")
	if out[2] != "kick: seq 60 _ 60 _ >> sp \\808bd" {
		t.Fatalf("code: %q", res.Code)
	}
	m := res.Map
	if m.Line(1) != 1 || m.Line(3) != 6 || m.Line(4) != 7 {
		t.Errorf("lines: 1→%d 3→%d 4→%d, want 1 6 7", m.Line(1), m.Line(3), m.Line(4))
	}
	// the first 60 is ##n# at 10-14; the second at 17-21; sp after them moved
	for _, c := range []struct {
		from, to   int
		text       string
		wl, wf, wt int
		wtext      string
	}{
		{10, 12, "60", 6, 10, 14, "##n#"},
		{15, 17, "60", 6, 17, 21, "##n#"},
		{0, 4, "kick", 6, 0, 4, "kick"},
		{18, 19, "_", 6, 22, 23, "_"},
	} {
		l, f, to, text := m.Span(3, c.from, c.to, c.text)
		if l != c.wl || f != c.wf || to != c.wt || text != c.wtext {
			t.Errorf("%d-%d %q: %d:%d-%d %q, want %d:%d-%d %q", c.from, c.to, c.text, l, f, to, text, c.wl, c.wf, c.wt, c.wtext)
		}
	}
	// after a longer value on the same line, a step is still where it was written
	line := out[3]
	at := strings.Index(line, "36")
	l, f, to, _ := m.Span(4, at, at+2, "36")
	if l != 7 || code[strings.Index(code, "bass"):][f:to] != "36" {
		t.Errorf("36 is at %d:%d-%d", l, f, to)
	}
	var none *Map
	if none.Line(5) != 5 {
		t.Error("a nil Map moves lines")
	}
}

// JavaScript that would take the computer's memory, or call itself without
// end, is stopped, and the code plays without it.
func TestJavaScriptCannotTakeTheComputer(t *testing.T) {
	for _, js := range []string{
		`##let a = []; for (;;) { a.push("x".repeat(1 << 20)) }#`,
		`##function f() { return f() }; return f()#`,
		`##return "x".repeat(1 << 20)#`,
	} {
		res := Run("o: sin 220 >> mul 0.1\n// "+js+"\n", nil)
		if !strings.HasPrefix(res.Code, "o: sin 220") || len(res.Code) > 100 || len(res.Notes) == 0 {
			t.Errorf("%s: %d bytes, %v", js, len(res.Code), res.Notes)
		}
	}
}

// The rest of glicol.org's helpers: the samples and nodes there are, adding
// a sample from the web (it is asked for, not fetched here), and the page's
// own, which do nothing and stop nothing.
func TestHelpers(t *testing.T) {
	samples := []string{"808bd", "808ch", "zebra", "aardvark"} // Glicol's, then a bank: not sorted together
	res := Run(strings.Join([]string{
		`// ##addSampleFiles("kick", "https://example.com/k.wav")#`,
		`a: seq 60 >> sp \##allSamples().length + "_" + Object.keys(sampleBuffers).length#`,
		`b: seq 60 >> sp \##s(2)# // ##allNodes().filter.join("-")#`,
		`// ##help(); h(); v(); table([1]); clearConsole(); loadSamples(); trackAmp(0.5)#`,
		`// ##showAllSamples()# ##d()#`,
	}, "\n"), samples)
	lines := strings.Split(res.Code, "\n")
	if lines[1] != `a: seq 60 >> sp \5_5` {
		t.Errorf("the samples, with the one asked for: %q", lines[1])
	}
	if lines[2] != `b: seq 60 >> sp \zebra // lpf-hpf-onepole-apfgain` {
		t.Errorf("s(2) and allNodes: %q", lines[2])
	}
	if len(res.Wants) != 1 || res.Wants[0] != (Want{Name: "kick", URL: "https://example.com/k.wav", Line: 1}) {
		t.Errorf("wants: %+v", res.Wants)
	}
	for _, n := range res.Notes {
		if n.Warn {
			t.Errorf("a warning: %+v", n)
		}
	}
	for js, why := range map[string]string{
		`addSampleFiles()`:                                 "put the files in your samples folder",
		`addSampleFiles("kick")`:                           "takes a name and where it is",
		`addSampleFiles("my kick", "https://e.com/k.wav")`: "lower-case letters, digits and _",
		`addSampleFolder()`:                                "put the folder in your samples folder",
	} {
		res := Run("// ##"+js+"#\no: sin 440", nil)
		if len(res.Notes) != 1 || !res.Notes[0].Warn || !strings.Contains(res.Notes[0].Text, why) || len(res.Wants) != 0 {
			t.Errorf("%s: %+v %+v", js, res.Notes, res.Wants)
		}
	}
}
