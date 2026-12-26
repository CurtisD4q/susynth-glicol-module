package glicol

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestExplain(t *testing.T) {
	for _, c := range []struct {
		msg, line string
		col       int
		want      string
	}{
		{"expected [EOI, reference]", "b: sin 220 >> wat 3", 15,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “wat”. There is no node called wat"},
		{"expected [node]", "o: sin 440 >> lfp 300.0 1.0", 15,
			"Glicol expected a node (such as sin, seq or mul), and found “lfp”. There is no node called lfp; did you mean lpf?"},
		{"expected [node]", "o: sin 440 >> plat 0.2", 15,
			"Glicol expected a node (such as sin, seq or mul), and found “plat”. There is no node called plat; did you mean plate?"},
		{"expected [line]", "# drums", 1,
			"Glicol expected a chain's name and a colon (such as o:), and found “#”. Comments in Glicol start with //"},
		{"expected [line]", "live_loop :drums do", 1,
			"Glicol expected a chain's name and a colon (such as o:), and found “live_loop”. That is Sonic Pi; a Glicol chain is a name, a colon and nodes joined by >>"},
		{"expected [EOI]", "o: sin 440 ", 12, "Glicol expected the end of the line"},
		{"expected [EOI, reference]", "o: sin 440 >> lfp 300.0 1.0", 19,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “300.0”. There is no node called lfp; did you mean lpf?"},
		{"expected [EOI, reference]", "o: sin 440 >> mul ~lfo 2", 24,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “2”"},
		{"expected [block]", "# drums", 1,
			"Glicol expected a chain's name and a colon (such as o:), and found “#”. Comments in Glicol start with //"},
		{"there is no chain called ~lfo", "", 0, "there is no chain called ~lfo"},

		// .. may follow any name, which Glicol calls loose_match: never what was meant
		{"expected [loose_match]", "template-house", 9,
			"Glicol expected a colon after the chain's name “template”, and found “-house”. A name has small letters, digits and _ in it, and no more"},
		{"expected [loose_match]", "b", 2, "Glicol expected a colon after the chain's name “b”, and found the end of the line"},
		{"expected [loose_match]", "sin 440 >> mul 0.1", 4,
			"Glicol expected a colon after the chain's name “sin”, and found “440”. A line begins with a name for the chain and a colon (such as o: sin …)"},
		{"expected [loose_match]", "live_loop :drums do", 10,
			"Glicol expected a colon after the chain's name “live_loop”, and found “:drums”. That is Sonic Pi; a Glicol chain is a name, a colon and nodes joined by >>"},
		{"expected [loose_match]", "~osc1: sa ~pitch >> mul 0.4", 17,
			"Glicol cannot read “~pitch” here. There is no node called sa; did you mean saw?"},
		{"expected [loose_match]", "l: seq 60 >> lp ~lf 1.0 >> mul 0.4", 20,
			"Glicol cannot read “~lf” here. There is no node called lp; did you mean lpf?"},
		{"expected [loose_match]", "kick: seq 60 60x 60 60", 17, "Glicol cannot read “60x” here"},
		{"expected [EOI, reference, loose_match]", "a: ~b)", 6,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “)”"},
		{"expected [EOI, math_expression, is_looping, reference]", "a: [0=>1.0](", 12,
			"Glicol expected / or * and a number, ! to play it round and round, a chain's name (such as ~lfo) or the end of the line, and found “(”"},
		{"expected [ms, second]", "a: [1/4- 0.1", 13, "Glicol expected a time in milliseconds (such as 10_ms) or a time in seconds (such as 0.1_s), and found the end of the line"},
		{"expected [a_rule_of_its_own]", "a: 1", 4, "Glicol cannot read this, and found “1”"},

		{"expected [node]", "a: ## foo( # >> mul 0.1", 4,
			"Glicol expected a node (such as sin, seq or mul), and found “##”. This is JavaScript (##...#), and it was not run: Glicol does not read it"},
		{"expected [node]", "a: ##3 >> mul 0.1", 4,
			"Glicol expected a node (such as sin, seq or mul), and found “##3”. This is JavaScript (##...#) with no closing #: glicol.org runs it from ## to the next #"},
	} {
		if got := Explain(c.msg, c.line, c.col); got != c.want {
			t.Errorf("Explain(%q, %q, %d)\n got %s\nwant %s", c.msg, c.line, c.col, got, c.want)
		}
	}
}

// The closing # of a set's JavaScript may be on a later line.
func TestJavaScriptIsClosedFurtherDown(t *testing.T) {
	const open = "a: ##let x = 1\nx\n"
	c := conductor{}
	if got := c.Explain(open+"# >> mul 0.1", 1, 4, "expected [node]"); !strings.Contains(got, "it was not run") || strings.Contains(got, "no closing") {
		t.Error("closed two lines down:", got)
	}
	if got := c.Explain(open+"b: sin 1", 1, 4, "expected [node]"); !strings.Contains(got, "no closing #") {
		t.Error("not closed:", got)
	}
}

// No name of a rule of Glicol's grammar reaches a person: each has words,
// and one that has none is left out.
func TestEveryRuleHasWords(t *testing.T) {
	b, err := os.ReadFile("../engine/vendor/glicol_parser/src/glicol.pest")
	if err != nil {
		t.Fatal(err)
	}
	rules := regexp.MustCompile(`(?m)^([a-z_]+) *= *[$@]?\{`).FindAllStringSubmatch(string(b), -1)
	if len(rules) < 60 {
		t.Fatalf("%d rules found in the grammar", len(rules))
	}
	for _, m := range rules {
		rule := m[1]
		if ruleWords[rule] == "" && !Nodes[rule] {
			t.Errorf("%s has no words", rule)
		}
		if got := Explain("expected ["+rule+"]", "a: 1", 4); !Nodes[rule] && strings.Contains(rule, "_") && strings.Contains(got, rule) {
			t.Errorf("%s is said as it is: %s", rule, got)
		}
	}
}

func TestAdvise(t *testing.T) {
	for from, want := range map[string]string{
		`expr: "n * 0.2" cannot be worked out (Undefined("n")); a script has in, phase`:  `expr: "n * 0.2" cannot be worked out: nothing in it is called n; a script has in, phase`,
		`eval: "2  sr" does not read as arithmetic (UnparsedTokensRemaining("sr"))`:      `eval: "2  sr" does not read as arithmetic: it makes no sense from “sr” on`,
		`expr: "in * (0.2" does not read as arithmetic (EofWhileParsing("parentheses"))`: `expr: "in * (0.2" does not read as arithmetic: a ( in it is not closed`,
		`expr: "sin(x@)" does not read as arithmetic (Expected("',' or ';'"))`:           `expr: "sin(x@)" does not read as arithmetic: a comma or a ) is missing in it`,
		`expr: "in * : 1" does not read as arithmetic (InvalidValue)`:                    `expr: "in * : 1" does not read as arithmetic: a number or a name is missing in it, or is not one`,
		`expr: "x" does not read as arithmetic (SomethingNew("y"))`:                      `expr: "x" does not read as arithmetic (SomethingNew("y"))`,
	} {
		if got := Advise(from); got != want {
			t.Errorf("%s\n got %s\nwant %s", from, got, want)
		}
	}
	if got := Advise("sendpass: no release of Glicol has made it"); !strings.HasSuffix(got, "Instead: use the ~chain itself where it is wanted, or mix ~a ~b") {
		t.Error(got)
	}
	if got := Advise("expr: \"q\" cannot be worked out"); got != "expr: \"q\" cannot be worked out" {
		t.Error(got)
	}
}

func TestVersion(t *testing.T) {
	for code, want := range map[string]string{
		"o: sin 440":                             "0.13.4",
		"// glicol: 0.13.5\no: sin 440":          "0.13.5",
		"//glicol: v0.13.5":                      "0.13.5",
		"// glicol: 0.13.4 fixed":                "0.13.4",
		"// glicol: fixed\n// glicol: 0.13.5":    "0.13.5",
		"// glicol: 0.14.0":                      "0.13.4",
		"o: sin 440 // glicol: 0.13.5":           "0.13.4",
		"// glicol: 0.13.5\n// glicol: 0.13.4\n": "0.13.4",
	} {
		if got := Version(code); got != want {
			t.Errorf("%q: %s, want %s", code, got, want)
		}
	}
	if !FixedFilters("// glicol: 0.13.4, fixed") {
		t.Error("fixed beside a version is not read")
	}
	for code, why := range map[string]string{
		"// glicol: 0.14.0\no: sin 440":       "not here: name 0.13.4 or 0.13.5",
		"// glicol: next\no: sin 440":         "not here: name",
		"// glicol: loud\no: sin 440":         "is not known",
		"// glicol: 0.13.5 fixed\no: sin 440": "fixed is for Glicol 0.13.4",
		"// glicol: 0.13.5\no: sin 440":       "",
		"// glicol: 0.13.4 fixed\no: sin 440": "",
	} {
		ms := Parse(code).engineMistakes()
		if why == "" && len(ms) != 0 || why != "" && (len(ms) != 1 || ms[0].Line != 1 || !strings.Contains(ms[0].Text, why)) {
			t.Errorf("%q: %+v, want %q", code, ms, why)
		}
	}
}

func TestFixedFilters(t *testing.T) {
	if !FixedFilters("// bpm 120\n  // glicol: fixed\no: sin 440") || !FixedFilters("//glicol:Fixed") {
		t.Error("// glicol: fixed is not read")
	}
	if FixedFilters("o: sin 440 // glicol: fixed") || FixedFilters("// glicol fixed") || FixedFilters("o: sin 440") {
		t.Error("fixed filters with no // glicol: fixed line")
	}
	m := Mistakes("// glicol: 0.14\no: sin 440")
	if len(m) != 1 || m[0].Line != 1 || !strings.Contains(m[0].Text, "0.14 is not here: name 0.13.4 or 0.13.5") {
		t.Errorf("%v", m)
	}
}
